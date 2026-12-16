package gallery

import (
	"context"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/Cyenoch/mygoui/internal/iconcatalog"
	"github.com/egoist/mygo/ui"
)

func TestIconOnlineSubscribers(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		old := remote.get
		defer func() { remote.get = old }()
		requests := make(chan context.Context, 2)
		remote.get = func(ctx context.Context, _ string, _ int) (webResponse, error) {
			requests <- ctx
			<-ctx.Done()
			return webResponse{}, ctx.Err()
		}
		var inputs [2]*ui.Signal[string]
		tt := ui.NewTester(func() {
			stack := newStackServices(stackServicesOptions{memoryPrefs: true})
			for i := range inputs {
				inputs[i] = ui.NewSignal("  ice cream ")
				g := &galleryState{stack: stack, iconQuery: inputs[i]}
				v := &iconStudio{state: g, window: ui.Current(), iconIndex: newIndex(nil, "lucide", "", "")}
				v.allText(ui.NewSignal((*semanticIndex)(nil)))
			}
		}, 320, 240)
		defer tt.Close()
		tt.Advance(200 * time.Millisecond)
		synctest.Wait()
		if len(requests) != 0 {
			t.Fatal("unsettled search reached transport")
		}
		tt.Advance(60 * time.Millisecond)
		synctest.Wait()
		if len(requests) != 1 {
			t.Fatalf("shared search made %d requests", len(requests))
		}
		flight := <-requests
		inputs[0].Set("")
		tt.Frame()
		synctest.Wait()
		if flight.Err() != nil {
			t.Fatal("clearing one search canceled the other")
		}
		inputs[1].Set("冰淇淋")
		tt.Frame()
		synctest.Wait()
		if flight.Err() != context.Canceled {
			t.Fatal("last subscription did not release search")
		}
		assertCleanDiagnostics(t, tt)
	})
}

func TestIconOnlineSettledResults(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		old := remote.get
		defer func() { remote.get = old }()
		remote.get = func(context.Context, string, int) (webResponse, error) {
			return webResponse{status: 200, body: []byte(`{"icons":["mdi:ice"]}`)}, nil
		}
		var input *ui.Signal[string]
		var results *ui.Memo[textResults]
		tt := ui.NewTester(func() {
			input = ui.NewSignal("ice")
			g := &galleryState{stack: newStackServices(stackServicesOptions{memoryPrefs: true}), iconQuery: input}
			v := &iconStudio{state: g, iconIndex: newIndex(nil, "lucide", "", "")}
			results = v.allText(ui.NewSignal((*semanticIndex)(nil)))
		}, 320, 240)
		defer tt.Close()
		for _, next := range []string{"冰", ""} {
			input.Set("ice")
			tt.Frame()
			if len(results.Peek().keys) != 0 {
				t.Fatal("showed cached hits before settling")
			}
			tt.Advance(250 * time.Millisecond)
			synctest.Wait()
			tt.Frame()
			if got := results.Peek().keys; !slices.Equal(got, []string{"mdi:ice"}) {
				t.Fatalf("settled search: %v", got)
			}
			input.Set(next)
			tt.Frame()
			if len(results.Peek().keys) != 0 {
				t.Fatalf("showed online hits for %q", next)
			}
		}
		assertCleanDiagnostics(t, tt)
	})
}

func TestHybridCategoryCounts(t *testing.T) {
	c := newIndex([]iconcatalog.Item{
		{ID: "arrow-left", Categories: []string{"navigation"}},
		{ID: "arrow-expand", Categories: []string{"layout"}},
		{ID: "resize", Categories: []string{"layout"}},
	}, "test", "", "")
	got := c.hybrid("arrow", "layout", nil, []string{"test:resize"})
	slices.Sort(got.ids)
	if got.counts["navigation"] != 1 || got.counts["layout"] != 2 || !slices.Equal(got.ids, []string{"arrow-expand", "resize"}) {
		t.Fatalf("selected layout: ids %v, counts %v", got.ids, got.counts)
	}
}

func TestHybridDraw(t *testing.T) {
	text := []string{"mdi:clock", "tabler:clock", "lucide:clock"}
	sketch := []string{"tabler:clock", "mdi:circle", "mdi:clock"}
	if got := fuse(text, sketch); got[0] != "tabler:clock" || len(got) != 4 {
		t.Fatal(got)
	}
	if got := jointMatches(sketch, text); !slices.Equal(got, []string{"tabler:clock", "mdi:clock", "lucide:clock"}) {
		t.Fatal(got)
	}
}
