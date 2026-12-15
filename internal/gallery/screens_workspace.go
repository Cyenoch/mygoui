package gallery

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/Cyenoch/mygoicons/lucide"
	kit "github.com/Cyenoch/mygoui"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func workspaceScreens() []*docPage {
	return []*docPage{
		{
			ID:       "AIWorkbench",
			Title:    "AI Workbench",
			Summary:  "Three-pane AI engineering studio with session history, ChatThread, code artifacts, and Tool trace / Token budget.",
			Keywords: "ai workbench assistant chatthread jsonviewer usagemeter markdown codeblock trace",
			Filename: "ai_workbench.go",
			WhenToUse: []string{
				"Deliver desktop AI engineering workflows combining multi-session chat, structured tool traces, and token budget observability.",
			},
			Code: `kit.Scaffold(kit.ScaffoldOptions{
	Embedded:          true,
	FullWidthTitleBar: true,
	SidebarWidth:      ui.NewSignal[float32](190),
	Sidebar:           func() { kit.SidebarWith(threadID, "AI sessions", kit.SidebarOptions{Borderless: true}, threadsFn) },
	TitleBar:          kit.TitleBarOptions{Embedded: true, Title: "AI Workbench", Trailing: modelSelectFn},
	Content:           func() { kit.ChatThread(messages, kit.ChatThreadOptions{Height: 260, OnSend: sendFn}) },
})`,
			Preview: func(_ int) { renderAIWorkbenchScreen() },
		},
		{
			ID:       "DesktopSettings",
			Title:    "Desktop Settings App",
			Summary:  "Native desktop preferences app with searchable categories, ShortcutRecorder bindings, TagInput, and Save bar.",
			Keywords: "desktop settings preferences scaffold shortcutrecorder switch select taginput save reset",
			Filename: "desktop_settings.go",
			WhenToUse: []string{
				"Organize rich desktop application preferences across categories with live shortcut capture and explicit dirty-state persistence.",
			},
			Code: `kit.Scaffold(kit.ScaffoldOptions{
	Embedded:          true,
	FullWidthTitleBar: true,
	SidebarWidth:      ui.NewSignal[float32](184),
	Sidebar:           func() { kit.SidebarWith(category, "Preferences categories", kit.SidebarOptions{Borderless: true}, catsFn) },
	TitleBar:          kit.TitleBarOptions{Embedded: true, Title: "Preferences", Trailing: searchInputFn},
	Content:           func() { kit.SettingsSection("Shortcuts", kit.CardOptions{}, shortcutsFn); kit.ShortcutRecorder(cmdKey, kit.ShortcutRecorderOptions{}) },
})`,
			Preview: func(_ int) { renderDesktopSettingsScreen() },
		},
	}
}

type aiThread struct {
	ID         string
	Title      string
	Time       string
	ContextMD  string
	Snippet    string
	Filename   string
	TokensUsed float64
	Messages   []kit.ChatMessage
	TraceSteps []map[string]any
}

func renderAIWorkbenchScreen() {
	tokens := kit.CurrentTokens()
	win := ui.Current()

	collapsed := ui.NewSignal(false)
	model := ui.NewSignal("Hydrogen 4")
	inspectorTab := ui.NewSignal(0)  // 0=Tool trace, 1=Token budget
	traceViewMode := ui.NewSignal(0) // 0=Steps, 1=Raw JSON
	sessionQuery := ui.NewSignal("")
	patchApplied := ui.NewSignal(false)
	showDiff := ui.NewSignal(false)
	renameOpen := ui.NewSignal(false)
	renameDraft := ui.NewSignal("")
	activeThreadID := ui.NewSignal("th-1")
	threadSeq := 4
	msgSeq := 10

	threads := ui.NewSignalFunc([]aiThread{
		{
			ID: "th-1", Title: "Checkout latency trace", Time: "2m",
			Filename: "pool_guard.go", TokensUsed: 42.6,
			ContextMD: "**Root cause:** Health probes bypassed the shared connection pool after `Cache-Control` was omitted.",
			Snippet: `func probePool(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 50*time.Millisecond)
	defer cancel()
	return db.PingContext(ctx)
}`,
			Messages: []kit.ChatMessage{
				{ID: "m-1", Author: "You", Role: kit.ChatUser, Timestamp: "14:20", Text: "Why did p95 latency jump to 94ms on api-prod?"},
				{ID: "m-2", Author: "Hydrogen 4", Role: kit.ChatAssistant, Timestamp: "14:20", Text: "Health-check probes bypassed edge pooling. Adding Cache-Control: no-store and a 50ms context timeout restores steady p95 at 34ms."},
			},
			TraceSteps: []map[string]any{
				{"tool": "trace_query", "duration_ms": 42, "status": "ok", "service": "api-prod"},
				{"tool": "read_file", "duration_ms": 14, "status": "ok", "path": "pool_guard.go"},
			},
		},
		{
			ID: "th-2", Title: "SQLite WAL lock audit", Time: "1h",
			Filename: "store.go", TokensUsed: 28.4,
			ContextMD: "**Recommendation:** Set `PRAGMA busy_timeout = 5000` and serialize writer goroutines through one channel.",
			Snippet: `db.SetMaxOpenConns(1)
_, err := db.Exec("PRAGMA journal_mode=WAL; PRAGMA busy_timeout=5000;")`,
			Messages: []kit.ChatMessage{
				{ID: "m-3", Author: "You", Role: kit.ChatUser, Timestamp: "13:12", Text: "Audit SQLITE_BUSY spikes during concurrent telemetry ingestion."},
				{ID: "m-4", Author: "Hydrogen 4", Role: kit.ChatAssistant, Timestamp: "13:12", Text: "Multiple pooled connections raced on WAL checkpointing. Pinning MaxOpenConns(1) for the write DB eliminates SQLITE_BUSY."},
			},
			TraceSteps: []map[string]any{
				{"tool": "grep_search", "duration_ms": 19, "status": "ok", "pattern": "SQLITE_BUSY"},
				{"tool": "inspect_schema", "duration_ms": 23, "status": "ok", "tables": 4},
			},
		},
		{
			ID: "th-3", Title: "Wasm bundle size pass", Time: "3h",
			Filename: "build.sh", TokensUsed: 19.2,
			ContextMD: "**Result:** Switching icons to lazy tree-shaken imports trims 380 KB gzipped from the Wasm binary.",
			Snippet:   `GOOS=js GOARCH=wasm go build -ldflags="-s -w" -o dist/app.wasm ./cmd/gallery`,
			Messages: []kit.ChatMessage{
				{ID: "m-5", Author: "You", Role: kit.ChatUser, Timestamp: "11:05", Text: "How can we trim the gallery Wasm output size?"},
				{ID: "m-6", Author: "Hydrogen 4", Role: kit.ChatAssistant, Timestamp: "11:05", Text: "Strip DWARF tables with -ldflags=\"-s -w\" and pre-compress with Brotli level 11 for a 62% transfer reduction."},
			},
			TraceSteps: []map[string]any{
				{"tool": "size_profile", "duration_ms": 61, "status": "ok", "saved_kb": 380},
			},
		},
		{
			ID: "th-4", Title: "Sidebar focus ring fix", Time: "1d",
			Filename: "sidebar.go", TokensUsed: 15.8,
			ContextMD: "**Fix:** Keep `FocusWithin` border on container while suppressing duplicate inner text ring.",
			Snippet: `ed.FocusRing(false)
shell.Style(s.FocusWithin(s.BorderColor(t.Foreground)))`,
			Messages: []kit.ChatMessage{
				{ID: "m-7", Author: "You", Role: kit.ChatUser, Timestamp: "1d", Text: "Sidebar search input draws a double focus outline on Tab."},
				{ID: "m-8", Author: "Hydrogen 4", Role: kit.ChatAssistant, Timestamp: "1d", Text: "Disable the inner TextInputBase ring with ed.FocusRing(false) and paint focus on the outer pill shell."},
			},
			TraceSteps: []map[string]any{
				{"tool": "ui_inspect", "duration_ms": 12, "status": "ok", "node": "SearchInput"},
			},
		},
	}, nil)

	filteredThreads := ui.NewMemoFunc(func() []aiThread {
		q := strings.ToLower(strings.TrimSpace(sessionQuery.Get()))
		all := threads.Get()
		if q == "" {
			return all
		}
		var out []aiThread
		for _, th := range all {
			if strings.Contains(strings.ToLower(th.Title+" "+th.Filename), q) {
				out = append(out, th)
			}
		}
		return out
	}, nil)

	peekThread := func() aiThread {
		id := activeThreadID.Peek()
		list := threads.Peek()
		for _, th := range list {
			if th.ID == id {
				return th
			}
		}
		if len(list) > 0 {
			return list[0]
		}
		return aiThread{}
	}

	currentThread := func() aiThread {
		id := activeThreadID.Get()
		for _, th := range threads.Get() {
			if th.ID == id {
				return th
			}
		}
		list := threads.Get()
		if len(list) > 0 {
			return list[0]
		}
		return aiThread{}
	}

	activeMessages := ui.NewMemoFunc(func() []kit.ChatMessage {
		return currentThread().Messages
	}, nil)

	sendPrompt := func(prompt string) {
		trimmed := strings.TrimSpace(prompt)
		if trimmed == "" {
			return
		}
		cur := slices.Clone(threads.Peek())
		targetID := activeThreadID.Peek()
		for i := range cur {
			if cur[i].ID != targetID {
				continue
			}
			msgSeq++
			userMsg := kit.ChatMessage{
				ID: fmt.Sprintf("m-%d", msgSeq), Author: "You", Role: kit.ChatUser, Timestamp: "Now", Text: trimmed,
			}
			msgSeq++
			reply := fmt.Sprintf("[%s] Verified %q against workspace context: added bounded timeout and re-checked trace latency.", model.Peek(), trimmed)
			botMsg := kit.ChatMessage{
				ID: fmt.Sprintf("m-%d", msgSeq), Author: model.Peek(), Role: kit.ChatAssistant, Timestamp: "Now", Text: reply,
			}
			cur[i].Messages = append(slices.Clone(cur[i].Messages), userMsg, botMsg)
			cur[i].Time = "Now"
			cur[i].TokensUsed = min(128, cur[i].TokensUsed+4.2)
			cur[i].TraceSteps = append(slices.Clone(cur[i].TraceSteps), map[string]any{
				"tool":        "verify_patch",
				"duration_ms": 27,
				"status":      "ok",
				"model":       model.Peek(),
			})
			threads.Set(cur)
			return
		}
	}

	createNewThread := func() {
		threadSeq++
		id := fmt.Sprintf("th-%d", threadSeq)
		msgSeq++
		newTh := aiThread{
			ID:         id,
			Title:      fmt.Sprintf("New session #%d", threadSeq-4),
			Time:       "Now",
			Filename:   "notes.go",
			TokensUsed: 2.4,
			ContextMD:  "**Fresh session:** Ask a question or run a workspace diagnostic below.",
			Snippet:    "// Ready for code context or patch generation.",
			Messages: []kit.ChatMessage{
				{ID: fmt.Sprintf("m-%d", msgSeq), Author: model.Peek(), Role: kit.ChatAssistant, Timestamp: "Now", Text: "New workbench session ready. Share a file path, error log, or design question."},
			},
			TraceSteps: []map[string]any{
				{"tool": "session_init", "duration_ms": 6, "status": "ok"},
			},
		}
		cur := slices.Clone(threads.Peek())
		cur = append([]aiThread{newTh}, cur...)
		threads.Set(cur)
		activeThreadID.Set(id)
		patchApplied.Set(false)
		win.AddToast(ui.Toast{Title: "Started " + newTh.Title})
	}

	deleteActiveThread := func() {
		id := activeThreadID.Peek()
		cur := slices.DeleteFunc(slices.Clone(threads.Peek()), func(t aiThread) bool { return t.ID == id })
		threads.Set(cur)
		if len(cur) > 0 {
			activeThreadID.Set(cur[0].ID)
		} else {
			activeThreadID.Set("")
		}
		win.AddToast(ui.Toast{Title: "Deleted session"})
	}

	screenAppScaffold(screenScaffoldConfig{
		Height:            680,
		FullWidthTitleBar: true,
		SidebarWidth:      ui.NewSignal[float32](216),
		SidebarLimits:     ui.SplitLimits{FirstMin: 170, FirstMax: 260, SecondMin: 260},
		SidebarCollapsed:  collapsed,
		ScrollContent:     true,
		ScrollLabel:       "AI workbench body",
		TitleBar: kit.TitleBarOptions{
			Style:     []s.Attr{s.When(phone, s.Wrap(true), s.Padding(8), s.Gap(6))},
			Embedded:  true,
			MinHeight: 46,
			Leading: func() {
				kit.SidebarToggle(collapsed, "Toggle AI workbench sidebar", kit.Override{})
				ui.Text("AI Workbench").BaseStyle(s.FontSize(13.5), s.FontWeight(kit.TypeScale.HeadingWeight), s.SingleLine(true)).
					Style(s.TextColor(func() s.Color { return tokens().Foreground }))
			},
			Trailing: func() {
				kit.Select(model, []string{"Hydrogen 4", "Neon 4", "Flash Lite"}, kit.SelectOptions{
					Label:   "Workbench model",
					Trigger: kit.Override{Style: []s.Attr{s.MinWidth(124), s.MinHeight(30), s.Height(30)}},
				})
				kit.Button("New thread", kit.ButtonOptions{
					Variant: kit.Secondary,
					Size:    kit.Small,
					Override: kit.Override{
						Leading: func() { ui.Icon(lucide.Plus()).BaseStyle(s.Size(13)).AccessHidden(true) },
						Style:   []s.Attr{s.MinHeight(30), s.Height(30), s.Radius(9)},
					},
				}).OnClick(createNewThread)
			},
		},
		Sidebar: func() {
			screenEmbeddedSidebar(activeThreadID, "AI sessions", func() {
				ui.Box().BaseStyle(s.Width(s.Fill), s.Padding(8, 10, 4, 10)).Children(func() {
					kit.SearchInput(sessionQuery, kit.InputOptions{
						Label:       "Search sessions",
						Placeholder: "Search sessions...",
						Style:       []s.Attr{s.Width(s.Fill), s.MinHeight(30), s.Height(30)},
					})
				})
			}, func() {
				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Padding(10, 12)).Children(func() {
					ui.Text(func() string { return fmt.Sprintf("%d sessions", len(threads.Get())) }).
						BaseStyle(s.FontSize(11), s.FontFeatures("tnum")).
						Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
					kit.BadgeWith("Local", kit.BadgeOptions{Tone: kit.BadgeSuccess, Size: kit.Small, Pill: true})
				})
			}, func() {
				screenSidebarHeading("Sessions")
				ui.Show(func() bool { return len(filteredThreads.Get()) == 0 }, func() {
					ui.Text("No matching sessions").BaseStyle(s.FontSize(12), s.Padding(8, 10)).
						Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
				}, func() {
					filteredThreadIDs := ui.NewMemoFunc(func() []string {
						rows := filteredThreads.Get()
						out := make([]string, len(rows))
						for i, th := range rows {
							out[i] = th.ID
						}
						return out
					}, slices.Equal[[]string])
					galleryIDList(filteredThreadIDs, func(threadID string) {
						var t aiThread
						for _, th := range filteredThreads.Peek() {
							if th.ID == threadID {
								t = th
								break
							}
						}
						kit.SidebarItem(t.ID, t.Title, kit.SidebarItemOptions{
							Icon: lucide.MessageSquare(),
							Trailing: func() {
								ui.Text(func() string {
									for _, item := range threads.Get() {
										if item.ID == t.ID {
											return item.Time
										}
									}
									return t.Time
								}).BaseStyle(s.FontSize(10.5), s.NoShrink(true)).
									Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
							},
						})
					})
				})
			})
		},
		Content: func() {
			ui.Show(func() bool { return len(threads.Get()) == 0 }, func() {
				ui.Box().BaseStyle(s.Width(s.Fill), s.Padding(32)).Children(func() {
					kit.EmptyState("No active sessions", kit.NoticeOptions{
						Description: "Start a new AI workbench thread to inspect traces and code artifacts.",
						Override: kit.Override{Trailing: func() {
							kit.Button("New thread", kit.ButtonOptions{Variant: kit.Primary}).OnClick(createNewThread)
						}},
					})
				})
			}, func() {
				screenSplitLayout(func() {
					// Center conversation + code artifact
					ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Wrap(true), s.Width(s.Fill), s.Gap(8)).Children(func() {
						ui.Text(func() string { return currentThread().Title }).
							BaseStyle(s.FontSize(15), s.FontWeight(kit.TypeScale.HeadingWeight)).
							Style(s.TextColor(func() s.Color { return tokens().Foreground }))
						ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Gap(6), s.Wrap(true), s.Align(s.Center)).Children(func() {
							for _, prompt := range []string{"Run benchmark", "Explain trace"} {
								p := prompt
								kit.Button(p, kit.ButtonOptions{
									Variant: kit.Secondary,
									Size:    kit.Small,
									Override: kit.Override{
										Leading: func() { ui.Icon(lucide.Sparkles()).BaseStyle(s.Size(12)).AccessHidden(true) },
										Style:   []s.Attr{s.MinHeight(26), s.Height(26), s.Radius(999), s.Padding(0, 10)},
									},
								}).OnClick(func() { sendPrompt(p) })
							}
							kit.Button("Rename", kit.ButtonOptions{Variant: kit.Ghost, Size: kit.Small}).OnClick(func() {
								renameDraft.Set(peekThread().Title)
								renameOpen.Set(true)
							})
							kit.Button("Delete", kit.ButtonOptions{Variant: kit.Ghost, Size: kit.Small}).OnClick(deleteActiveThread)
						})
					})

					kit.ChatThread(activeMessages, kit.ChatThreadOptions{
						Label:       "Workbench conversation",
						Placeholder: "Ask about traces, diffs, or benchmarks...",
						Height:      292,
						OnSend:      sendPrompt,
					})

					kit.SurfaceMuted(func() {
						ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill), s.Wrap(true), s.Gap(8)).Children(func() {
							kit.MarkdownView(func() string { return currentThread().ContextMD }, kit.MarkdownOptions{})
							ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Gap(6), s.NoShrink(true)).Children(func() {
								galleryTogglePill(showDiff, "Diff", lucide.GitCompareArrows, s.Height(26), s.MinHeight(26))
								kit.Button(func() string {
									if patchApplied.Get() {
										return "Applied"
									}
									return "Apply patch"
								}, kit.ButtonOptions{Variant: kit.Primary, Size: kit.Small}).
									Disabled(patchApplied.Get).
									OnClick(func() {
										patchApplied.Set(true)
										cur := slices.Clone(threads.Peek())
										for i := range cur {
											if cur[i].ID == activeThreadID.Peek() {
												cur[i].TokensUsed = min(128, cur[i].TokensUsed+1.8)
												break
											}
										}
										threads.Set(cur)
										win.AddToast(ui.Toast{Title: "Applied patch to " + peekThread().Filename, Type: "success"})
									})
							})
						})
						galleryKeyedView(func() string {
							return fmt.Sprintf("%s:%v", activeThreadID.Get(), showDiff.Get())
						}, func(_ string) {
							th := peekThread()
							if showDiff.Peek() {
								kit.DiffViewer("// before\nfunc init() {}", th.Snippet, kit.DiffViewerOptions{
									Filename:  th.Filename,
									Language:  "go",
									MaxHeight: 200,
								})
								return
							}
							kit.CodeBlock(th.Snippet, kit.CodeBlockOptions{
								Filename:    th.Filename,
								LineNumbers: true,
								Wrap:        true,
								NotifyToast: true,
							})
						})
					}, s.Width(s.Fill), s.Padding(12), s.Gap(8), s.Radius(12))
				}, func() {
					// Right inspector: Tool trace (Steps / Raw JSON) | Token budget (UsageMeter)
					kit.Surface(func() {
						kit.TabsUnderline(inspectorTab, kit.Choices{
							Label: "Workbench inspector tabs",
							Style: []s.Attr{s.Width(s.Fill), s.Gap(14)},
							Items: []kit.Choice{
								{Label: "Tool trace", Override: kit.Override{Style: []s.Attr{s.MinHeight(32), s.Height(32), s.Padding(0, 2, 6, 2), s.FontSize(12.5)}}},
								{Label: "Token budget", Override: kit.Override{Style: []s.Attr{s.MinHeight(32), s.Height(32), s.Padding(0, 2, 6, 2), s.FontSize(12.5)}}},
							},
						})

						ui.Show(func() bool { return inspectorTab.Get() == 0 }, func() {
							blockSegmentedControl(traceViewMode, "Trace view mode", "Steps", "Raw JSON")
							ui.Show(func() bool { return traceViewMode.Get() == 0 }, func() {
								stepIDs := ui.NewMemoFunc(func() []string {
									steps := currentThread().TraceSteps
									out := make([]string, len(steps))
									for i, st := range steps {
										out[i] = fmt.Sprintf("%s:%v:%v", currentThread().ID, st["tool"], st["duration_ms"])
									}
									return out
								}, slices.Equal[[]string])
								ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(8)).Children(func() {
									galleryIDList(stepIDs, func(key string) {
										var st map[string]any
										th := peekThread()
										for _, cand := range th.TraceSteps {
											if fmt.Sprintf("%s:%v:%v", th.ID, cand["tool"], cand["duration_ms"]) == key {
												st = cand
												break
											}
										}
										if st == nil {
											return
										}
										kit.SurfaceMuted(func() {
											ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill)).Children(func() {
												ui.Text(fmt.Sprintf("%v", st["tool"])).BaseStyle(s.Font("monospace"), s.FontSize(12), s.FontWeight(kit.TypeScale.LabelWeight)).
													Style(s.TextColor(func() s.Color { return tokens().Foreground }))
												kit.BadgeWith(fmt.Sprintf("%vms", st["duration_ms"]), kit.BadgeOptions{Tone: kit.BadgeSuccess, Size: kit.Small, Pill: true})
											})
										}, s.Width(s.Fill), s.Padding(8, 10), s.Radius(9))
									})
								})
							}, func() {
								galleryKeyedView(func() string {
									th := currentThread()
									return fmt.Sprintf("%s:%d:%s", th.ID, len(th.TraceSteps), model.Get())
								}, func(_ string) {
									th := peekThread()
									payload := map[string]any{
										"thread": th.ID,
										"model":  model.Peek(),
										"steps":  th.TraceSteps,
									}
									rawTrace, _ := json.Marshal(payload)
									kit.JSONViewer(rawTrace, kit.JSONViewerOptions{
										RootName:           "trace",
										DefaultExpandDepth: 2,
										MaxHeight:          320,
										Label:              "Tool call trace",
									})
								})
							})
						}, func() {
							ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(14)).Children(func() {
								kit.UsageMeter(func() float64 { return currentThread().TokensUsed }, kit.UsageMeterOptions{
									Label:    "Context window",
									Max:      128,
									Unit:     "K",
									WarnAt:   0.75,
									DangerAt: 0.92,
								})
								kit.UsageMeter(func() float64 { return float64(len(currentThread().TraceSteps)) * 12 }, kit.UsageMeterOptions{
									Label:    "Tool call budget",
									Max:      100,
									Unit:     "calls",
									WarnAt:   0.80,
									DangerAt: 0.95,
								})
								kit.PropertyList(func() {
									kit.KeyValue("Active model", model, kit.Override{})
									kit.Separator()
									kit.KeyValue("Trace steps", func() string {
										return fmt.Sprintf("%d", len(currentThread().TraceSteps))
									}, kit.Override{})
									kit.Separator()
									kit.KeyValue("Cache hit", "84.2%", kit.Override{})
									kit.Separator()
									kit.KeyValue("Latency p50", "38 ms", kit.Override{})
								}, s.Padding(10, 12), s.Gap(8), s.Radius(10))
							})
						})
					}, s.Width(s.Fill), s.Padding(14), s.Gap(12), s.Radius(12))
				}, 380, 248)
			})
		},
	})

	kit.Dialog(renameOpen, kit.ModalOptions{
		Title: "Rename session",
		Label: "Rename session dialog",
		Style: []s.Attr{s.Width(360)},
		Footer: func() {
			kit.Button("Cancel", kit.ButtonOptions{Variant: kit.Secondary}).OnClick(func() { renameOpen.Set(false) })
			kit.Button("Save title", kit.ButtonOptions{Variant: kit.Primary}).OnClick(func() {
				t := strings.TrimSpace(renameDraft.Peek())
				if t == "" {
					return
				}
				cur := slices.Clone(threads.Peek())
				for i := range cur {
					if cur[i].ID == activeThreadID.Peek() {
						cur[i].Title = t
						break
					}
				}
				threads.Set(cur)
				renameOpen.Set(false)
			})
		},
	}, func() {
		kit.TextInput(renameDraft, kit.InputOptions{Label: "Session title"})
	})
}

type settingsSnapshot struct {
	strs  [5]string
	bools [8]bool
	dens  int
	doms  []string
	keys  [3]ui.KeyShortcut
}

func (a settingsSnapshot) equals(b settingsSnapshot) bool {
	return a.strs == b.strs && a.bools == b.bools && a.dens == b.dens && a.keys == b.keys && slices.Equal(a.doms, b.doms)
}

func renderDesktopSettingsScreen() {
	tokens := kit.CurrentTokens()
	win := ui.Current()

	collapsed := ui.NewSignal(false)
	category := ui.NewSignal("General")
	query := ui.NewSignal("")
	cacheSizeMB := ui.NewSignal(142)
	cacheNote := ui.NewSignal("Clear local preview thumbnails (142 MB)")

	// Editable preferences signals
	workspaceName := ui.NewSignal("Acme Desktop")
	region := ui.NewSignal("us-east-1 (Virginia)")
	launchAtLogin := ui.NewSignal(true)
	autoUpdate := ui.NewSignal(true)
	domains := ui.NewSignalFunc([]string{"acme.dev", "halden.io"}, slices.Equal[[]string])

	density := ui.NewSignal(1) // 0=Compact, 1=Regular, 2=Relaxed
	fontScale := ui.NewSignal("100% (Default)")
	translucentSidebar := ui.NewSignal(true)
	reduceMotion := ui.NewSignal(false)

	cmdPaletteKey := ui.NewSignal(ui.KeyShortcut{Mods: ui.Cmd, Key: ui.KeyK})
	inspectorKey := ui.NewSignal(ui.KeyShortcut{Mods: ui.Cmd, Key: ui.KeyI})
	newWindowKey := ui.NewSignal(ui.KeyShortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyN})

	desktopBanners := ui.NewSignal(true)
	soundAlerts := ui.NewSignal(false)
	digestFreq := ui.NewSignal("Hourly")
	dndSchedule := ui.NewSignal(true)

	telemetry := ui.NewSignal(false)
	crashReports := ui.NewSignal(true)
	auditRetention := ui.NewSignal("30 days")

	strSigs := [5]*ui.Signal[string]{workspaceName, region, fontScale, digestFreq, auditRetention}
	boolSigs := [8]*ui.Signal[bool]{launchAtLogin, autoUpdate, translucentSidebar, reduceMotion, desktopBanners, soundAlerts, dndSchedule, telemetry}
	keySigs := [3]*ui.Signal[ui.KeyShortcut]{cmdPaletteKey, inspectorKey, newWindowKey}

	readSnapshot := func(peek bool) settingsSnapshot {
		var snap settingsSnapshot
		for i, sig := range strSigs {
			if peek {
				snap.strs[i] = sig.Peek()
			} else {
				snap.strs[i] = sig.Get()
			}
		}
		for i, sig := range boolSigs {
			if peek {
				snap.bools[i] = sig.Peek()
			} else {
				snap.bools[i] = sig.Get()
			}
		}
		// crashReports tracked explicitly alongside boolSigs
		if peek {
			snap.dens = density.Peek()
			snap.doms = slices.Clone(domains.Peek())
		} else {
			snap.dens = density.Get()
			snap.doms = slices.Clone(domains.Get())
		}
		for i, sig := range keySigs {
			if peek {
				snap.keys[i] = sig.Peek()
			} else {
				snap.keys[i] = sig.Get()
			}
		}
		if peek {
			if crashReports.Peek() {
				snap.dens += 10
			}
		} else {
			if crashReports.Get() {
				snap.dens += 10
			}
		}
		return snap
	}

	defaultsSnap := readSnapshot(true)
	saved := ui.NewSignalFunc(defaultsSnap, (settingsSnapshot).equals)

	isDirty := ui.NewMemo(func() bool {
		return !readSnapshot(false).equals(saved.Get())
	})

	applySnapshot := func(s settingsSnapshot) {
		for i, sig := range strSigs {
			sig.Set(s.strs[i])
		}
		for i, sig := range boolSigs {
			sig.Set(s.bools[i])
		}
		crashReports.Set(s.dens >= 10)
		density.Set(s.dens % 10)
		domains.Set(slices.Clone(s.doms))
		for i, sig := range keySigs {
			sig.Set(s.keys[i])
		}
	}

	savePrefs := func() {
		saved.Set(readSnapshot(true))
		win.AddToast(ui.Toast{Title: "Preferences saved", Type: "success"})
	}

	settingRow := func(title string, desc any, control func()) {
		ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Wrap(true), s.Width(s.Fill), s.Gap(12)).Children(func() {
			ui.Column().BaseStyle(s.Grow(1), s.Basis(220), s.MinWidth(180), s.Gap(2)).Children(func() {
				ui.Text(title).BaseStyle(s.FontSize(13), s.FontWeight(kit.TypeScale.LabelWeight)).
					Style(s.TextColor(func() s.Color { return tokens().Foreground }))
				switch d := desc.(type) {
				case string:
					if d != "" {
						ui.Text(d).BaseStyle(s.FontSize(11.5), s.LineHeight(1.4)).
							Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
					}
				case *ui.Signal[string]:
					ui.Text(d).BaseStyle(s.FontSize(11.5), s.LineHeight(1.4)).
						Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
				}
			})
			if control != nil {
				control()
			}
		})
	}

	settingsSectionKeys := []struct {
		Category string
		Keywords string
	}{
		{"General", "workspace name region launch login auto update domains"},
		{"Appearance", "density font scale translucent sidebar motion"},
		{"Shortcuts", "keyboard hotkey command palette inspector window"},
		{"Notifications", "banners alerts digest do not disturb"},
		{"Privacy", "telemetry crash reports audit retention cache"},
	}

	matchesFilter := func(cat string, keywords string) bool {
		q := strings.ToLower(strings.TrimSpace(query.Get()))
		if q == "" {
			return category.Get() == cat
		}
		haystack := strings.ToLower(cat + " " + keywords)
		for _, field := range strings.Fields(q) {
			if !strings.Contains(haystack, field) {
				return false
			}
		}
		return true
	}

	hasAnyMatch := ui.NewMemo(func() bool {
		for _, sec := range settingsSectionKeys {
			if matchesFilter(sec.Category, sec.Keywords) {
				return true
			}
		}
		return false
	})

	screenAppScaffold(screenScaffoldConfig{
		Height:            680,
		FullWidthTitleBar: true,
		SidebarWidth:      ui.NewSignal[float32](184),
		SidebarLimits:     ui.SplitLimits{FirstMin: 150, FirstMax: 220, SecondMin: 260},
		SidebarCollapsed:  collapsed,
		TitleBar: kit.TitleBarOptions{
			Style:     []s.Attr{s.When(phone, s.Wrap(true), s.Padding(8), s.Gap(6))},
			Embedded:  true,
			MinHeight: 46,
			Leading: func() {
				kit.SidebarToggle(collapsed, "Toggle preferences sidebar", kit.Override{})
				ui.Text("Preferences").BaseStyle(s.FontSize(13.5), s.FontWeight(kit.TypeScale.HeadingWeight), s.SingleLine(true)).
					Style(s.TextColor(func() s.Color { return tokens().Foreground }))
			},
			Trailing: func() {
				kit.SearchInput(query, kit.InputOptions{
					Label:       "Filter settings",
					Placeholder: "Search preferences...",
					Style:       []s.Attr{s.Width(190), s.MinHeight(30), s.Height(30)},
				})
				kit.Button("Defaults", kit.ButtonOptions{Variant: kit.Ghost, Size: kit.Small}).OnClick(func() {
					applySnapshot(defaultsSnap)
					win.AddToast(ui.Toast{Title: "Restored default preferences"})
				})
			},
		},
		Sidebar: func() {
			ui.Box().
				BaseStyle(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).
				Style(s.Dynamic(func() s.Attr {
					t := tokens()
					if translucentSidebar.Get() {
						return s.Background(t.SurfaceMuted.Alpha(0.72))
					}
					return s.Background(s.Transparent)
				})).
				Children(func() {
					screenEmbeddedSidebar(category, "Preferences categories", nil, nil, func() {
						kit.SidebarItem("General", "General", kit.SidebarItemOptions{Icon: lucide.SlidersHorizontal()})
						kit.SidebarItem("Appearance", "Appearance", kit.SidebarItemOptions{Icon: lucide.Palette()})
						kit.SidebarItem("Shortcuts", "Shortcuts", kit.SidebarItemOptions{Icon: lucide.Keyboard()})
						kit.SidebarItem("Notifications", "Notifications", kit.SidebarItemOptions{Icon: lucide.Bell()})
						kit.SidebarItem("Privacy", "Privacy", kit.SidebarItemOptions{Icon: lucide.ShieldCheck()})
					})
				})
		},
		Content: func() {
			ui.Column().BaseStyle(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
				kit.ScrollArea(kit.ScrollAreaOptions{
					FadeEdges: true,
					FadeColor: s.Palette.Background,
					Label:     "Preferences form",
					Style:     []s.Attr{s.Width(s.Fill), s.Grow(1), s.MinHeight(0)},
				}, func() {
					ui.Column().
						BaseStyle(s.Width(s.Fill), s.MinWidth(0)).
						Style(s.Dynamic(func() s.Attr {
							switch density.Get() {
							case 0:
								return s.Of(s.Padding(12), s.Gap(10))
							case 2:
								return s.Of(s.Padding(22), s.Gap(20))
							default:
								return s.Of(s.Padding(18), s.Gap(16))
							}
						})).
						Children(func() {
							ui.Show(func() bool { return !hasAnyMatch.Get() }, func() {
								kit.EmptyState("No matching preferences", kit.NoticeOptions{
									Description: "Try a different keyword or clear the search filter.",
									Override: kit.Override{
										Trailing: func() {
											kit.Button("Clear filter", kit.ButtonOptions{Variant: kit.Secondary, Size: kit.Small}).OnClick(func() {
												query.Set("")
											})
										},
									},
								})
							})

							ui.Show(func() bool { return matchesFilter("General", settingsSectionKeys[0].Keywords) }, func() {
								kit.SettingsSection("General", kit.CardOptions{
									Description: "Workspace identity, default region, startup behavior, and allowed SSO domains.",
								}, func() {
									settingRow("Workspace name", "Shown in the window titlebar and shared links", func() {
										kit.TextInput(workspaceName, kit.InputOptions{
											Label: "Workspace name",
											Style: []s.Attr{s.Width(210)},
										})
									})
									kit.Separator()
									settingRow("Default region", "Preferred compute region for new workspaces", func() {
										kit.Select(region, []string{"us-east-1 (Virginia)", "eu-central-1 (Frankfurt)", "ap-northeast-1 (Tokyo)"}, kit.SelectOptions{
											Label:   "Default region",
											Trigger: kit.Override{Style: []s.Attr{s.Width(210)}},
										})
									})
									kit.Separator()
									settingRow("Launch at login", "Open Desktop Studio automatically when macOS starts", func() {
										kit.Switch(launchAtLogin, "Launch at login", kit.CheckOptions{})
									})
									kit.Separator()
									settingRow("Automatic updates", "Download signed updates in the background", func() {
										kit.Switch(autoUpdate, "Automatic updates", kit.CheckOptions{})
									})
									kit.Separator()
									ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(6)).Children(func() {
										ui.Text("Allowed workspace domains").BaseStyle(s.FontSize(13), s.FontWeight(kit.TypeScale.LabelWeight)).
											Style(s.TextColor(func() s.Color { return tokens().Foreground }))
										kit.TagInput(domains, []string{"acme.dev", "halden.io", "tidewater.app", "larkspur.dev"}, kit.InputOptions{
											Label:       "Allowed workspace domains",
											Placeholder: "Add domain...",
											Style:       []s.Attr{s.Width(s.Fill)},
										})
									})
								})
							})

							ui.Show(func() bool { return matchesFilter("Appearance", "density font scale translucent sidebar motion") }, func() {
								kit.SettingsSection("Appearance", kit.CardOptions{
									Description: "Control layout density, typography scale, and window surface effects.",
								}, func() {
									settingRow("Interface density", "Spacing rhythm across tables, sidebars, and cards", func() {
										blockSegmentedControl(density, "Interface density", "Compact", "Regular", "Relaxed")
									})
									kit.Separator()
									settingRow("Font scale", "Adjust UI copy legibility", func() {
										kit.Select(fontScale, []string{"90% (Compact)", "100% (Default)", "110% (Large)"}, kit.SelectOptions{
											Label:   "Font scale",
											Trigger: kit.Override{Style: []s.Attr{s.Width(190)}},
										})
									})
									kit.Separator()
									settingRow("Translucent sidebar", "Blend sidebar backdrop with native desktop vibrancy", func() {
										kit.Switch(translucentSidebar, "Translucent sidebar", kit.CheckOptions{})
									})
									kit.Separator()
									settingRow("Reduce motion", "Replace spring transitions with crisp fades", func() {
										kit.Switch(reduceMotion, "Reduce motion", kit.CheckOptions{})
									})
								})
							})

							ui.Show(func() bool { return matchesFilter("Shortcuts", "keyboard hotkey command palette inspector window") }, func() {
								kit.SettingsSection("Shortcuts", kit.CardOptions{
									Description: "Click any recorder to capture a custom native keyboard shortcut.",
								}, func() {
									settingRow("Open command palette", "Jump to any workspace, screen, or action", func() {
										kit.ShortcutRecorder(cmdPaletteKey, kit.ShortcutRecorderOptions{
											Label: "Command palette shortcut",
											Style: []s.Attr{s.Width(210)},
										})
									})
									kit.Separator()
									settingRow("Toggle inspector", "Show or hide the right-hand inspector drawer", func() {
										kit.ShortcutRecorder(inspectorKey, kit.ShortcutRecorderOptions{
											Label: "Inspector shortcut",
											Style: []s.Attr{s.Width(210)},
										})
									})
									kit.Separator()
									settingRow("New workspace window", "Open a fresh window in the current profile", func() {
										kit.ShortcutRecorder(newWindowKey, kit.ShortcutRecorderOptions{
											Label: "New workspace shortcut",
											Style: []s.Attr{s.Width(210)},
										})
									})
								})
							})

							ui.Show(func() bool { return matchesFilter("Notifications", "banners alerts digest do not disturb") }, func() {
								kit.SettingsSection("Notifications", kit.CardOptions{
									Description: "Choose when desktop alerts and activity digests appear.",
								}, func() {
									settingRow("Desktop banners", "Show system notifications for completed builds and mentions", func() {
										kit.Switch(desktopBanners, "Desktop banners", kit.CheckOptions{})
									})
									kit.Separator()
									settingRow("Play sound effects", "Subtle chime on deployment completion", func() {
										kit.Switch(soundAlerts, "Play sound effects", kit.CheckOptions{})
									})
									kit.Separator()
									settingRow("Activity digest", "Batch non-urgent notifications into summaries", func() {
										kit.Select(digestFreq, []string{"Instant", "Hourly", "Daily"}, kit.SelectOptions{
											Label:   "Activity digest",
											Trigger: kit.Override{Style: []s.Attr{s.Width(170)}},
										})
									})
									kit.Separator()
									settingRow("Quiet hours (22:00 – 08:00)", "Mute non-critical alerts overnight", func() {
										kit.Switch(dndSchedule, "Quiet hours", kit.CheckOptions{})
									})
								})
							})

							ui.Show(func() bool { return matchesFilter("Privacy", "telemetry crash reports audit retention cache") }, func() {
								kit.SettingsSection("Privacy", kit.CardOptions{
									Description: "Manage diagnostics, local audit history, and cached artifacts.",
								}, func() {
									settingRow("Usage telemetry", "Share anonymized performance metrics", func() {
										kit.Switch(telemetry, "Usage telemetry", kit.CheckOptions{})
									})
									kit.Separator()
									settingRow("Automatic crash reports", "Send sanitized stack traces on unexpected exits", func() {
										kit.Switch(crashReports, "Automatic crash reports", kit.CheckOptions{})
									})
									kit.Separator()
									settingRow("Local audit retention", "How long workspace action logs stay on disk", func() {
										kit.Select(auditRetention, []string{"7 days", "30 days", "90 days"}, kit.SelectOptions{
											Label:   "Local audit retention",
											Trigger: kit.Override{Style: []s.Attr{s.Width(170)}},
										})
									})
									kit.Separator()
									settingRow("Cached build previews", cacheNote, func() {
										kit.Button(func() string {
											if cacheSizeMB.Get() == 0 {
												return "Cleared"
											}
											return "Clear cache"
										}, kit.ButtonOptions{
											Variant: kit.Secondary,
											Size:    kit.Small,
										}).Disabled(func() bool { return cacheSizeMB.Get() == 0 }).OnClick(func() {
											cacheSizeMB.Set(0)
											cacheNote.Set("Local preview cache cleared (0 MB · just now)")
											win.AddToast(ui.Toast{Title: "Cleared 142 MB local cache", Type: "success"})
										})
									})
								})
							})
						})
				})

				galleryDirtyBar(galleryDirtyBarConfig{
					IsDirty:      isDirty.Get,
					CleanText:    "All preferences saved",
					DirtyText:    "Unsaved changes",
					DiscardLabel: "Reset",
					SaveLabel:    "Save changes",
					OnDiscard:    func() { applySnapshot(saved.Peek()) },
					OnSave:       savePrefs,
					BottomFooter: true,
				})
			})
		},
	})
}
