package gallery

import (
	"context"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/Cyenoch/mygostack/db"
	"github.com/Cyenoch/mygostack/db/persist"
	"github.com/Cyenoch/mygostack/router"
	"github.com/Cyenoch/mygoui/internal/iconcatalog"
	kit "github.com/Cyenoch/mygoui/uiarc"
	"github.com/egoist/mygo/ui"
)

type spyPrefsBackend struct {
	db.Backend
	mu       sync.Mutex
	saves    atomic.Int32
	loadErr  error
	saveErr  error
	rawRead  []byte
	useRaw   bool
	loadGate <-chan struct{}
}

func (b *spyPrefsBackend) Load(ctx context.Context, key string) ([]byte, error) {
	b.mu.Lock()
	gate := b.loadGate
	err := b.loadErr
	useRaw := b.useRaw
	raw := append([]byte(nil), b.rawRead...)
	b.mu.Unlock()
	if gate != nil {
		<-gate
	}
	if err != nil {
		return nil, err
	}
	if useRaw {
		return raw, nil
	}
	return b.Backend.Load(ctx, key)
}

func (b *spyPrefsBackend) Save(ctx context.Context, key string, data []byte) error {
	b.mu.Lock()
	err := b.saveErr
	b.mu.Unlock()
	if err != nil {
		return err
	}
	b.saves.Add(1)
	return b.Backend.Save(ctx, key, data)
}

func (b *spyPrefsBackend) setLoadErr(err error) {
	b.mu.Lock()
	b.loadErr = err
	b.mu.Unlock()
}

func (b *spyPrefsBackend) setSaveErr(err error) {
	b.mu.Lock()
	b.saveErr = err
	b.mu.Unlock()
}

func (b *spyPrefsBackend) setRaw(data []byte) {
	b.mu.Lock()
	b.rawRead = append([]byte(nil), data...)
	b.useRaw = true
	b.mu.Unlock()
}

func (b *spyPrefsBackend) setLoadGate(gate <-chan struct{}) {
	b.mu.Lock()
	b.loadGate = gate
	b.mu.Unlock()
}

func TestIconSearchCodecAndRouteEdgeCases(t *testing.T) {
	c := buildCatalog()

	// Malformed percent encoding in query falls back safely before QueryReader.
	if got := c.parseHash("#/icons?%ZZ"); got != (route{section: "Headless", id: "HeadlessButton"}) {
		t.Fatalf("malformed query resolved to %+v", got)
	}
	if got := c.parseHash("#/icons/collections/tabler/home?%ZZ"); got != (route{section: "Headless", id: "HeadlessButton"}) {
		t.Fatalf("malformed collection query resolved to %+v", got)
	}

	// Empty and invalid query/category normalization.
	for input, want := range map[string]string{
		"#/icons?q=&cat=":                                     "#/icons",
		"#/icons?q=a,b%26c&cat=b,a&cat=c":                     "#/icons?q=a%2Cb%26c&cat=a,b",
		"#/icons?q=arrow&cat=invalid_slug,arrows,,ui,arrows":  "#/icons?q=arrow&cat=arrows,ui",
		"#/icons/collections/tabler/home?q=arrow+up&cat=b,a":  "#/icons/collections/tabler/home?q=arrow+up&cat=a,b",
		"#/icons/collections/lucide/home?q=mail&cat=ui,comms": "#/icons/house?q=mail&cat=comms,ui",
		"#/icons/collections/?q=arrow&cat=ui":                 "#/icons/collections/?q=arrow",
	} {
		r := c.parseHash(input)
		got := r.hash()
		if got != want {
			t.Errorf("%s -> %s (want %s)", input, got, want)
		}
		if rt := c.parseHash(got).hash(); rt != got {
			t.Errorf("round-trip %s -> %s", got, rt)
		}
	}

	// 160-rune cap and invalid UTF-8 truncation via QueryReader + iconSearchCodec.
	longQ := strings.Repeat("图", maxQueryRunes+25)
	longRoute := c.parseHash("#/icons?q=" + longQ + "&cat=ui,arrows")
	if longRoute.query != strings.Repeat("图", maxQueryRunes) || longRoute.cats != "arrows,ui" {
		t.Fatalf("unexpected long query route: %+v", longRoute)
	}
	if got := c.parseHash("#/icons?q=abc%ffdef").query; got != "abc" {
		t.Fatalf("expected invalid UTF-8 truncation at rune error, got %q", got)
	}
	idx := newIndex([]iconcatalog.Item{{ID: "mail"}}, "lucide", "", "")
	if ids := idx.filter(strings.Repeat("mail ", maxTerms)+"!mail", "", nil).ids; len(ids) == 0 || ids[0] != "mail" {
		t.Fatalf("16-term limit regression: %v", ids)
	}

	// Codec equality & QueryWriter encoding omit defaults cleanly.
	a := iconSearchCodec.Decode(router.NewQueryReader(map[string][]string{"q": {"arrow"}, "cat": {"ui,arrows,ui"}}))
	b := iconSearchCodec.Decode(router.NewQueryReader(map[string][]string{"q": {"arrow"}, "cat": {"arrows,invalid_cat,ui"}}))
	if !iconSearchCodec.Equal(a, b) {
		t.Fatalf("expected normalized codecs to be equal: %+v vs %+v", a, b)
	}
	if got := iconSearchCodec.EncodeQuery(iconSearch{}); got != "" {
		t.Fatalf("empty search encoded as %q", got)
	}
}

func TestAppearancePrefsCleanStartDoesNotWriteFallback(t *testing.T) {
	darkOpt := true
	accentOpt := kit.Rose

	for _, tc := range []struct {
		name string
		opts Options
	}{
		{name: "DefaultOptions", opts: Options{Page: "Button"}},
		{name: "ExplicitOptions", opts: Options{Page: "Button", Dark: &darkOpt, Accent: &accentOpt}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				backend := &spyPrefsBackend{Backend: persist.NewMemory()}
				store := db.NewStore(backend)
				var gs *galleryState
				var status db.Status

				tester := ui.NewTesterWith(func() {
					gs = viewWithOptions(tc.opts, nil, stackServicesOptions{prefs: store})
					ui.Effect(func() { status = gs.appearanceStatus.Get() })
				}, 1280, 800, ui.TesterOptions{ReduceMotion: true})

				synctest.Wait()
				tester.Advance(250 * time.Millisecond)
				synctest.Wait()
				tester.Frame()

				if status.State != db.Ready || status.Err != nil || status.Revision != 0 {
					tester.Close()
					t.Fatalf("expected Ready rev=0 status on clean start, got %+v", status)
				}
				if got := backend.saves.Load(); got != 0 {
					tester.Close()
					t.Fatalf("expected 0 writes on clean start, got %d", got)
				}
				assertCleanDiagnostics(t, tester)
				tester.Close()
				if got := backend.saves.Load(); got != 0 {
					t.Fatalf("expected 0 writes on clean unmount, got %d", got)
				}
				raw, err := backend.Load(t.Context(), appearancePrefsKey)
				if err != nil || raw != nil {
					t.Fatalf("expected clean storage with no persisted record, got raw=%q err=%v", raw, err)
				}
			})
		})
	}
}

func TestAppearancePrefsPersistReloadAndDebounce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		backend := &spyPrefsBackend{Backend: persist.NewMemory()}

		// Mount 1: change theme and accent, verify 200ms debounce and persistence.
		store1 := db.NewStore(backend)
		var gs1 *galleryState
		var status1 db.Status
		tester1 := ui.NewTesterWith(func() {
			gs1 = viewWithOptions(Options{Page: "Button"}, nil, stackServicesOptions{prefs: store1})
			ui.Effect(func() { status1 = gs1.appearanceStatus.Get() })
		}, 1280, 800, ui.TesterOptions{ReduceMotion: true})

		synctest.Wait()
		tester1.Frame()
		if status1.State != db.Ready {
			tester1.Close()
			t.Fatalf("expected initial Ready status, got %+v", status1)
		}

		gs1.window.Post(func() {
			gs1.appearance.Dark.Set(true)
			gs1.appearance.Accent.Set(kit.Violet)
		})
		tester1.Frame()
		tester1.Advance(100 * time.Millisecond)
		if status1.State != db.Dirty {
			tester1.Close()
			t.Fatalf("expected Dirty status before 200ms debounce expires, got %+v", status1)
		}
		if got := backend.saves.Load(); got != 0 {
			tester1.Close()
			t.Fatalf("expected 0 saves before debounce expires, got %d", got)
		}

		tester1.Advance(150 * time.Millisecond)
		synctest.Wait()
		tester1.Frame()
		if got := backend.saves.Load(); got != 1 {
			tester1.Close()
			t.Fatalf("expected 1 coalesced save after 200ms debounce, got %d", got)
		}
		if status1.State != db.Ready || status1.Revision != 1 || status1.Err != nil {
			tester1.Close()
			t.Fatalf("expected Ready rev=1 after debounced save, got %+v", status1)
		}
		assertCleanDiagnostics(t, tester1)
		tester1.Close()

		// Mount 2: new Store on the same backend reloads saved theme & accent without rewriting.
		store2 := db.NewStore(backend)
		var gs2 *galleryState
		var status2 db.Status
		tester2 := ui.NewTesterWith(func() {
			gs2 = viewWithOptions(Options{Page: "Button"}, nil, stackServicesOptions{prefs: store2})
			ui.Effect(func() { status2 = gs2.appearanceStatus.Get() })
		}, 1280, 800, ui.TesterOptions{ReduceMotion: true})

		synctest.Wait()
		tester2.Frame()
		if status2.State != db.Ready || status2.Revision != 1 {
			tester2.Close()
			t.Fatalf("expected Ready rev=1 on reload, got %+v", status2)
		}
		if !gs2.appearance.Dark.Peek() || gs2.appearance.Accent.Peek() != kit.Violet {
			tester2.Close()
			t.Fatalf("expected reloaded Dark=true Accent=Violet, got Dark=%v Accent=%v",
				gs2.appearance.Dark.Peek(), gs2.appearance.Accent.Peek())
		}
		if got := backend.saves.Load(); got != 1 {
			tester2.Close()
			t.Fatalf("expected hydration not to trigger redundant save, got %d", got)
		}
		assertCleanDiagnostics(t, tester2)
		tester2.Close()
	})
}

func TestAppearancePrefsOptionsPrecedenceAndPartialJSON(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		backend := &spyPrefsBackend{Backend: persist.NewMemory()}

		// Seed saved prefs: Dark=false ("light"), Accent=Violet.
		seedStore := db.NewStore(backend)
		var seedGS *galleryState
		seedTester := ui.NewTesterWith(func() {
			seedGS = viewWithOptions(Options{Page: "Button"}, nil, stackServicesOptions{prefs: seedStore})
		}, 400, 300, ui.TesterOptions{ReduceMotion: true})
		seedGS.window.Post(func() {
			seedGS.appearance.Accent.Set(kit.Violet)
		})
		seedTester.Frame()
		seedTester.Close()
		savesAfterSeed := backend.saves.Load()

		// Explicit Options.Dark=true overrides saved "light", while Accent inherits saved Violet.
		darkTrue := true
		store := db.NewStore(backend)
		var gs *galleryState
		tester := ui.NewTesterWith(func() {
			gs = viewWithOptions(Options{Page: "Button", Dark: &darkTrue}, nil, stackServicesOptions{prefs: store})
		}, 1280, 800, ui.TesterOptions{ReduceMotion: true})

		if !gs.appearance.Dark.Peek() {
			tester.Close()
			t.Fatal("expected Options.Dark=true immediately on frame 0")
		}
		synctest.Wait()
		tester.Frame()
		if !gs.appearance.Dark.Peek() || gs.appearance.Accent.Peek() != kit.Violet {
			tester.Close()
			t.Fatalf("expected Dark=true (from Options) and Accent=Violet (from prefs), got Dark=%v Accent=%v",
				gs.appearance.Dark.Peek(), gs.appearance.Accent.Peek())
		}
		if got := backend.saves.Load(); got != savesAfterSeed {
			tester.Close()
			t.Fatalf("expected Options precedence mount not to write prefs, saves=%d want=%d", got, savesAfterSeed)
		}
		assertCleanDiagnostics(t, tester)
		tester.Close()

		// Unknown Accent in stored payload falls back cleanly per-field while valid Theme applies.
		seed2 := db.NewStore(persist.NewMemory())
		rawBackend := &spyPrefsBackend{Backend: persist.NewMemory()}
		// Write a valid checksum envelope with unknown accent via db.Persist on rawBackend.
		wSeed := ui.NewTesterWith(func() {
			_ = db.Persist(seed2, appearancePrefsKey, galleryAppearancePrefs{})
		}, 100, 100, ui.TesterOptions{ReduceMotion: true})
		wSeed.Close()

		rawStore := db.NewStore(rawBackend)
		wRaw := ui.NewTesterWith(func() {
			sig := db.Persist(rawStore, appearancePrefsKey, galleryAppearancePrefs{})
			sig.Set(galleryAppearancePrefs{Theme: "dark", Accent: "UnknownAccent"})
		}, 100, 100, ui.TesterOptions{ReduceMotion: true})
		wRaw.Close()

		checkStore := db.NewStore(rawBackend)
		var gsPartial *galleryState
		testerPartial := ui.NewTesterWith(func() {
			gsPartial = viewWithOptions(Options{Page: "Button"}, nil, stackServicesOptions{prefs: checkStore})
		}, 800, 600, ui.TesterOptions{ReduceMotion: true})
		synctest.Wait()
		testerPartial.Frame()
		if !gsPartial.appearance.Dark.Peek() || gsPartial.appearance.Accent.Peek() != kit.Neutral {
			testerPartial.Close()
			t.Fatalf("expected Dark=true Accent=Neutral fallback on unknown accent, got Dark=%v Accent=%v",
				gsPartial.appearance.Dark.Peek(), gsPartial.appearance.Accent.Peek())
		}
		assertCleanDiagnostics(t, testerPartial)
		testerPartial.Close()
	})
}

func TestAppearancePrefsUseStatusReactiveErrorHandling(t *testing.T) {
	t.Run("ReadAndWriteFailuresRecover", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			readErr := errors.New("disk offline")
			writeErr := errors.New("disk full")
			backend := &spyPrefsBackend{Backend: persist.NewMemory(), loadErr: readErr}
			store := db.NewStore(backend)
			var gs *galleryState
			var status db.Status

			tester := ui.NewTesterWith(func() {
				gs = viewWithOptions(Options{Page: "Button"}, nil, stackServicesOptions{prefs: store})
				ui.Effect(func() { status = gs.appearanceStatus.Get() })
			}, 1280, 800, ui.TesterOptions{ReduceMotion: true})

			synctest.Wait()
			tester.Frame()
			if status.State != db.Failed || !errors.Is(status.Err, readErr) {
				tester.Close()
				t.Fatalf("expected reactive Failed status on read error, got %+v", status)
			}
			if gs.appearance.Dark.Peek() || gs.appearance.Accent.Peek() != kit.Neutral {
				tester.Close()
				t.Fatalf("expected fallback appearance on read failure, got Dark=%v Accent=%v",
					gs.appearance.Dark.Peek(), gs.appearance.Accent.Peek())
			}

			// Recover read error via Flush.
			backend.setLoadErr(nil)
			if err := store.Flush(t.Context()); err != nil {
				tester.Close()
				t.Fatalf("flush after clearing read error: %v", err)
			}
			tester.Frame()
			if status.State != db.Ready || status.Err != nil {
				tester.Close()
				t.Fatalf("expected Ready after read recovery, got %+v", status)
			}

			// Inject write failure and verify reactive Failed status without panicking.
			backend.setSaveErr(writeErr)
			gs.window.Post(func() {
				gs.appearance.Dark.Set(true)
			})
			tester.Frame()
			tester.Advance(250 * time.Millisecond)
			synctest.Wait()
			tester.Frame()
			if status.State != db.Failed || !errors.Is(status.Err, writeErr) {
				tester.Close()
				t.Fatalf("expected reactive Failed status on write error, got %+v", status)
			}
			if !gs.appearance.Dark.Peek() {
				tester.Close()
				t.Fatal("expected local Dark=true selection to be preserved across write failure")
			}

			// Clear write error and flush -> Ready.
			backend.setSaveErr(nil)
			if err := store.Flush(t.Context()); err != nil {
				tester.Close()
				t.Fatalf("flush after clearing write error: %v", err)
			}
			tester.Frame()
			if status.State != db.Ready || status.Err != nil || status.Revision != 1 {
				tester.Close()
				t.Fatalf("expected Ready rev=1 after write recovery, got %+v", status)
			}
			assertCleanDiagnostics(t, tester)
			tester.Close()
		})
	})

	t.Run("CorruptRecordBlocksSafely", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			backend := &spyPrefsBackend{Backend: persist.NewMemory()}
			backend.setRaw([]byte("{not-json"))
			store := db.NewStore(backend)
			var gs *galleryState
			var status db.Status

			tester := ui.NewTesterWith(func() {
				gs = viewWithOptions(Options{Page: "Button"}, nil, stackServicesOptions{prefs: store})
				ui.Effect(func() { status = gs.appearanceStatus.Get() })
			}, 1280, 800, ui.TesterOptions{ReduceMotion: true})

			synctest.Wait()
			tester.Frame()
			if status.State != db.Blocked || status.Err == nil {
				tester.Close()
				t.Fatalf("expected Blocked status on corrupt record, got %+v", status)
			}
			if gs.appearance.Dark.Peek() || gs.appearance.Accent.Peek() != kit.Neutral {
				tester.Close()
				t.Fatalf("expected fallback appearance on corrupt record, got Dark=%v Accent=%v",
					gs.appearance.Dark.Peek(), gs.appearance.Accent.Peek())
			}
			assertCleanDiagnostics(t, tester)
			tester.Close()
		})
	})
}

func TestAppearancePrefsPreLoadEditPreservesSiblingAndCaseNormalization(t *testing.T) {
	t.Run("PreLoadThemeTogglePreservesSavedAccent", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			backend := &spyPrefsBackend{Backend: persist.NewMemory()}

			seedStore := db.NewStore(backend)
			var seedGS *galleryState
			seedTester := ui.NewTesterWith(func() {
				seedGS = viewWithOptions(Options{Page: "Button"}, nil, stackServicesOptions{prefs: seedStore})
			}, 400, 300, ui.TesterOptions{ReduceMotion: true})
			seedGS.window.Post(func() {
				seedGS.appearance.Accent.Set(kit.Violet)
			})
			seedTester.Frame()
			seedTester.Close()

			gate := make(chan struct{})
			backend.setLoadGate(gate)

			store := db.NewStore(backend)
			var gs *galleryState
			var status db.Status
			tester := ui.NewTesterWith(func() {
				gs = viewWithOptions(Options{Page: "Button"}, nil, stackServicesOptions{prefs: store})
				ui.Effect(func() { status = gs.appearanceStatus.Get() })
			}, 1280, 800, ui.TesterOptions{ReduceMotion: true})

			if status.State != db.Loading {
				close(gate)
				tester.Close()
				t.Fatalf("expected Loading status while load is gated, got %+v", status)
			}

			// Toggle Theme before initial Backend.Load completes.
			gs.window.Post(func() {
				gs.appearance.Dark.Set(true)
			})
			tester.Frame()

			backend.setLoadGate(nil)
			close(gate)
			synctest.Wait()
			tester.Frame()
			tester.Advance(250 * time.Millisecond)
			synctest.Wait()
			tester.Frame()

			if !gs.appearance.Dark.Peek() || gs.appearance.Accent.Peek() != kit.Violet {
				tester.Close()
				t.Fatalf("expected Dark=true and preserved Accent=Violet, got Dark=%v Accent=%v",
					gs.appearance.Dark.Peek(), gs.appearance.Accent.Peek())
			}
			assertCleanDiagnostics(t, tester)
			tester.Close()

			// Verify persisted state on remount preserves both Theme and saved Accent.
			store2 := db.NewStore(backend)
			var gs2 *galleryState
			tester2 := ui.NewTesterWith(func() {
				gs2 = viewWithOptions(Options{Page: "Button"}, nil, stackServicesOptions{prefs: store2})
			}, 800, 600, ui.TesterOptions{ReduceMotion: true})
			synctest.Wait()
			tester2.Frame()
			if !gs2.appearance.Dark.Peek() || gs2.appearance.Accent.Peek() != kit.Violet {
				tester2.Close()
				t.Fatalf("expected remount Dark=true Accent=Violet, got Dark=%v Accent=%v",
					gs2.appearance.Dark.Peek(), gs2.appearance.Accent.Peek())
			}
			assertCleanDiagnostics(t, tester2)
			tester2.Close()
		})
	})

	t.Run("PreLoadAccentTogglePreservesSavedTheme", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			backend := &spyPrefsBackend{Backend: persist.NewMemory()}

			seedStore := db.NewStore(backend)
			var seedGS *galleryState
			seedTester := ui.NewTesterWith(func() {
				seedGS = viewWithOptions(Options{Page: "Button"}, nil, stackServicesOptions{prefs: seedStore})
			}, 400, 300, ui.TesterOptions{ReduceMotion: true})
			seedGS.window.Post(func() {
				seedGS.appearance.Dark.Set(true)
				seedGS.appearance.Accent.Set(kit.Violet)
			})
			seedTester.Frame()
			seedTester.Close()

			gate := make(chan struct{})
			backend.setLoadGate(gate)

			store := db.NewStore(backend)
			var gs *galleryState
			var status db.Status
			tester := ui.NewTesterWith(func() {
				gs = viewWithOptions(Options{Page: "Button"}, nil, stackServicesOptions{prefs: store})
				ui.Effect(func() { status = gs.appearanceStatus.Get() })
			}, 1280, 800, ui.TesterOptions{ReduceMotion: true})

			if status.State != db.Loading {
				close(gate)
				tester.Close()
				t.Fatalf("expected Loading status while load is gated, got %+v", status)
			}

			// Toggle Accent before initial Backend.Load completes.
			gs.window.Post(func() {
				gs.appearance.Accent.Set(kit.Blue)
			})
			tester.Frame()

			backend.setLoadGate(nil)
			close(gate)
			synctest.Wait()
			tester.Frame()
			tester.Advance(250 * time.Millisecond)
			synctest.Wait()
			tester.Frame()

			if !gs.appearance.Dark.Peek() || gs.appearance.Accent.Peek() != kit.Blue {
				tester.Close()
				t.Fatalf("expected preserved Dark=true and Accent=Blue, got Dark=%v Accent=%v",
					gs.appearance.Dark.Peek(), gs.appearance.Accent.Peek())
			}
			assertCleanDiagnostics(t, tester)
			tester.Close()

			// Verify persisted state on remount preserves both saved Theme and new Accent.
			store2 := db.NewStore(backend)
			var gs2 *galleryState
			tester2 := ui.NewTesterWith(func() {
				gs2 = viewWithOptions(Options{Page: "Button"}, nil, stackServicesOptions{prefs: store2})
			}, 800, 600, ui.TesterOptions{ReduceMotion: true})
			synctest.Wait()
			tester2.Frame()
			if !gs2.appearance.Dark.Peek() || gs2.appearance.Accent.Peek() != kit.Blue {
				tester2.Close()
				t.Fatalf("expected remount Dark=true Accent=Blue, got Dark=%v Accent=%v",
					gs2.appearance.Dark.Peek(), gs2.appearance.Accent.Peek())
			}
			assertCleanDiagnostics(t, tester2)
			tester2.Close()
		})
	})

	t.Run("CaseNormalizedHydrationCausesZeroWriteback", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			backend := &spyPrefsBackend{Backend: persist.NewMemory()}
			rawStore := db.NewStore(backend)
			wRaw := ui.NewTesterWith(func() {
				sig := db.Persist(rawStore, appearancePrefsKey, galleryAppearancePrefs{})
				sig.Set(galleryAppearancePrefs{Theme: "DARK", Accent: "violet"})
			}, 100, 100, ui.TesterOptions{ReduceMotion: true})
			wRaw.Close()
			if err := rawStore.Close(t.Context()); err != nil {
				t.Fatalf("close raw seed store: %v", err)
			}

			savesBefore := backend.saves.Load()
			store := db.NewStore(backend)
			var gs *galleryState
			var status db.Status
			tester := ui.NewTesterWith(func() {
				gs = viewWithOptions(Options{Page: "Button"}, nil, stackServicesOptions{prefs: store})
				ui.Effect(func() { status = gs.appearanceStatus.Get() })
			}, 1280, 800, ui.TesterOptions{ReduceMotion: true})

			synctest.Wait()
			tester.Frame()
			tester.Advance(250 * time.Millisecond)
			synctest.Wait()
			tester.Frame()

			if !gs.appearance.Dark.Peek() || gs.appearance.Accent.Peek() != kit.Violet {
				tester.Close()
				t.Fatalf("expected case-insensitive hydration Dark=true Accent=Violet, got Dark=%v Accent=%v",
					gs.appearance.Dark.Peek(), gs.appearance.Accent.Peek())
			}
			if status.State != db.Ready || status.Revision != 1 {
				tester.Close()
				t.Fatalf("expected Ready rev=1 without rewrite, got %+v", status)
			}
			if got := backend.saves.Load(); got != savesBefore {
				tester.Close()
				t.Fatalf("expected 0 writebacks on non-canonical casing hydration, got %d (before=%d)", got, savesBefore)
			}
			assertCleanDiagnostics(t, tester)
			tester.Close()
			if got := backend.saves.Load(); got != savesBefore {
				t.Fatalf("expected 0 writebacks on unmount after non-canonical hydration, got %d (before=%d)", got, savesBefore)
			}
		})
	})
}
