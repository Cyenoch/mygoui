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
	inspectorTab := ui.NewSignal(0) // 0=Tool trace, 1=Token budget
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

	type traceKey struct {
		ThreadID string
		MsgCount int
		Model    string
	}
	traceMemo := ui.NewMemoFunc(func() []traceKey {
		th := currentThread()
		return []traceKey{{ThreadID: th.ID, MsgCount: len(th.Messages), Model: model.Get()}}
	}, nil)
	codeKeyMemo := ui.NewMemoFunc(func() []string {
		return []string{activeThreadID.Get()}
	}, slices.Equal[[]string])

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
		win.AddToast(ui.Toast{Title: "Started " + newTh.Title})
	}

	screenWindowFrame(680, func() {
		kit.Scaffold(kit.ScaffoldOptions{
			Embedded:          true,
			FullWidthTitleBar: true,
			SidebarWidth:      ui.NewSignal[float32](216),
			SidebarLimits:     ui.SplitLimits{FirstMin: 170, FirstMax: 260, SecondMin: 260},
			SidebarCollapsed:  collapsed,
			CompactWidth:      900,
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
				screenEmbeddedSidebar(activeThreadID, "AI sessions", nil, func() {
					ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Padding(10, 12)).Children(func() {
						ui.Text(func() string { return fmt.Sprintf("%d sessions", len(threads.Get())) }).
							BaseStyle(s.FontSize(11), s.FontFeatures("tnum")).
							Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
						kit.BadgeWith("Local", kit.BadgeOptions{Tone: kit.BadgeSuccess, Size: kit.Small, Pill: true})
					})
				}, func() {
					screenSidebarHeading("Sessions")
					ui.For(threads, func(th aiThread) string { return th.ID }, func(th aiThread) {
						t := th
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
			},
			Content: func() {
				kit.ScrollArea(kit.ScrollAreaOptions{
					FadeEdges: true,
					FadeColor: s.Palette.Background,
					Label:     "AI workbench body",
					Style:     []s.Attr{s.Grow(1), s.Width(s.Fill), s.MinHeight(0)},
				}, func() {
					ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Wrap(true), s.Align(s.Start), s.Width(s.Fill), s.Padding(14), s.Gap(14), s.MinWidth(0)).Children(func() {
						// Center conversation + code artifact
						ui.Column().BaseStyle(s.Grow(1), s.Basis(380), s.MinWidth(260), s.Gap(12)).Children(func() {
							ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Wrap(true), s.Width(s.Fill), s.Gap(8)).Children(func() {
								ui.Text(func() string { return currentThread().Title }).
									BaseStyle(s.FontSize(15), s.FontWeight(kit.TypeScale.HeadingWeight)).
									Style(s.TextColor(func() s.Color { return tokens().Foreground }))
								ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Gap(6), s.Wrap(true)).Children(func() {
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
								})
							})

							kit.ChatThread(activeMessages, kit.ChatThreadOptions{
								Label:       "Workbench conversation",
								Placeholder: "Ask about traces, diffs, or benchmarks...",
								Height:      292,
								OnSend:      sendPrompt,
							})

							kit.SurfaceMuted(func() {
								kit.MarkdownView(func() string { return currentThread().ContextMD }, kit.MarkdownOptions{})
								ui.For(codeKeyMemo, func(id string) string { return id }, func(_ string) {
									th := peekThread()
									kit.CodeBlock(th.Snippet, kit.CodeBlockOptions{
										Filename:    th.Filename,
										LineNumbers: true,
										Wrap:        true,
										NotifyToast: true,
									})
								})
							}, s.Width(s.Fill), s.Padding(12), s.Gap(8), s.Radius(12))
						})

						// Right inspector: Tool trace (JSONViewer) | Token budget (UsageMeter)
						ui.Column().BaseStyle(s.Grow(1), s.Basis(248), s.MinWidth(220), s.MaxWidth(340), s.Gap(12)).Children(func() {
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
									ui.For(traceMemo, func(k traceKey) string {
										return fmt.Sprintf("%s:%d:%s", k.ThreadID, k.MsgCount, k.Model)
									}, func(k traceKey) {
										th := peekThread()
										payload := map[string]any{
											"thread": th.ID,
											"model":  k.Model,
											"steps":  th.TraceSteps,
										}
										rawTrace, _ := json.Marshal(payload)
										kit.JSONViewer(rawTrace, kit.JSONViewerOptions{
											RootName:           "trace",
											DefaultExpandDepth: 2,
											MaxHeight:          360,
											Label:              "Tool call trace",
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
						})
					})
				})
			},
		})
	})
}

type settingsSnapshot struct {
	WorkspaceName      string
	Region             string
	LaunchAtLogin      bool
	AutoUpdate         bool
	Domains            []string
	Density            int
	FontScale          string
	TranslucentSidebar bool
	ReduceMotion       bool
	CmdPaletteKey      ui.KeyShortcut
	InspectorKey       ui.KeyShortcut
	NewWindowKey       ui.KeyShortcut
	DesktopBanners     bool
	SoundAlerts        bool
	DigestFreq         string
	DNDSchedule        bool
	Telemetry          bool
	CrashReports       bool
	AuditRetention     string
}

func (a settingsSnapshot) equals(b settingsSnapshot) bool {
	return a.WorkspaceName == b.WorkspaceName &&
		a.Region == b.Region &&
		a.LaunchAtLogin == b.LaunchAtLogin &&
		a.AutoUpdate == b.AutoUpdate &&
		slices.Equal(a.Domains, b.Domains) &&
		a.Density == b.Density &&
		a.FontScale == b.FontScale &&
		a.TranslucentSidebar == b.TranslucentSidebar &&
		a.ReduceMotion == b.ReduceMotion &&
		a.CmdPaletteKey == b.CmdPaletteKey &&
		a.InspectorKey == b.InspectorKey &&
		a.NewWindowKey == b.NewWindowKey &&
		a.DesktopBanners == b.DesktopBanners &&
		a.SoundAlerts == b.SoundAlerts &&
		a.DigestFreq == b.DigestFreq &&
		a.DNDSchedule == b.DNDSchedule &&
		a.Telemetry == b.Telemetry &&
		a.CrashReports == b.CrashReports &&
		a.AuditRetention == b.AuditRetention
}

func renderDesktopSettingsScreen() {
	tokens := kit.CurrentTokens()
	win := ui.Current()

	collapsed := ui.NewSignal(false)
	category := ui.NewSignal("General")
	query := ui.NewSignal("")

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

	readSnapshot := func(peek bool) settingsSnapshot {
		readStr := func(sig *ui.Signal[string]) string {
			if peek {
				return sig.Peek()
			}
			return sig.Get()
		}
		readBool := func(sig *ui.Signal[bool]) bool {
			if peek {
				return sig.Peek()
			}
			return sig.Get()
		}
		readInt := func(sig *ui.Signal[int]) int {
			if peek {
				return sig.Peek()
			}
			return sig.Get()
		}
		readKey := func(sig *ui.Signal[ui.KeyShortcut]) ui.KeyShortcut {
			if peek {
				return sig.Peek()
			}
			return sig.Get()
		}
		dom := domains.Peek()
		if !peek {
			dom = domains.Get()
		}
		return settingsSnapshot{
			WorkspaceName:      readStr(workspaceName),
			Region:             readStr(region),
			LaunchAtLogin:      readBool(launchAtLogin),
			AutoUpdate:         readBool(autoUpdate),
			Domains:            slices.Clone(dom),
			Density:            readInt(density),
			FontScale:          readStr(fontScale),
			TranslucentSidebar: readBool(translucentSidebar),
			ReduceMotion:       readBool(reduceMotion),
			CmdPaletteKey:      readKey(cmdPaletteKey),
			InspectorKey:       readKey(inspectorKey),
			NewWindowKey:       readKey(newWindowKey),
			DesktopBanners:     readBool(desktopBanners),
			SoundAlerts:        readBool(soundAlerts),
			DigestFreq:         readStr(digestFreq),
			DNDSchedule:        readBool(dndSchedule),
			Telemetry:          readBool(telemetry),
			CrashReports:       readBool(crashReports),
			AuditRetention:     readStr(auditRetention),
		}
	}

	saved := ui.NewSignalFunc(readSnapshot(true), (settingsSnapshot).equals)

	isDirty := ui.NewMemo(func() bool {
		return !readSnapshot(false).equals(saved.Get())
	})

	resetPrefs := func() {
		s := saved.Peek()
		workspaceName.Set(s.WorkspaceName)
		region.Set(s.Region)
		launchAtLogin.Set(s.LaunchAtLogin)
		autoUpdate.Set(s.AutoUpdate)
		domains.Set(slices.Clone(s.Domains))
		density.Set(s.Density)
		fontScale.Set(s.FontScale)
		translucentSidebar.Set(s.TranslucentSidebar)
		reduceMotion.Set(s.ReduceMotion)
		cmdPaletteKey.Set(s.CmdPaletteKey)
		inspectorKey.Set(s.InspectorKey)
		newWindowKey.Set(s.NewWindowKey)
		desktopBanners.Set(s.DesktopBanners)
		soundAlerts.Set(s.SoundAlerts)
		digestFreq.Set(s.DigestFreq)
		dndSchedule.Set(s.DNDSchedule)
		telemetry.Set(s.Telemetry)
		crashReports.Set(s.CrashReports)
		auditRetention.Set(s.AuditRetention)
	}

	savePrefs := func() {
		saved.Set(readSnapshot(true))
		win.AddToast(ui.Toast{Title: "Preferences saved", Type: "success"})
	}

	settingRow := func(title, desc string, control func()) {
		ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Wrap(true), s.Width(s.Fill), s.Gap(12)).Children(func() {
			ui.Column().BaseStyle(s.Grow(1), s.Basis(220), s.MinWidth(180), s.Gap(2)).Children(func() {
				ui.Text(title).BaseStyle(s.FontSize(13), s.FontWeight(kit.TypeScale.LabelWeight)).
					Style(s.TextColor(func() s.Color { return tokens().Foreground }))
				if desc != "" {
					ui.Text(desc).BaseStyle(s.FontSize(11.5), s.LineHeight(1.4)).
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

	screenWindowFrame(680, func() {
		kit.Scaffold(kit.ScaffoldOptions{
			Embedded:          true,
			FullWidthTitleBar: true,
			SidebarWidth:      ui.NewSignal[float32](184),
			SidebarLimits:     ui.SplitLimits{FirstMin: 150, FirstMax: 220, SecondMin: 260},
			SidebarCollapsed:  collapsed,
			CompactWidth:      900,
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
				},
			},
			Sidebar: func() {
				screenEmbeddedSidebar(category, "Preferences categories", nil, nil, func() {
					kit.SidebarItem("General", "General", kit.SidebarItemOptions{Icon: lucide.SlidersHorizontal()})
					kit.SidebarItem("Appearance", "Appearance", kit.SidebarItemOptions{Icon: lucide.Palette()})
					kit.SidebarItem("Shortcuts", "Shortcuts", kit.SidebarItemOptions{Icon: lucide.Keyboard()})
					kit.SidebarItem("Notifications", "Notifications", kit.SidebarItemOptions{Icon: lucide.Bell()})
					kit.SidebarItem("Privacy", "Privacy", kit.SidebarItemOptions{Icon: lucide.ShieldCheck()})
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
						ui.Column().BaseStyle(s.Width(s.Fill), s.Padding(18), s.Gap(16), s.MinWidth(0)).Children(func() {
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
									settingRow("Cached build previews", "Clear local preview thumbnails (142 MB)", func() {
										kit.Button("Clear cache", kit.ButtonOptions{
											Variant: kit.Secondary,
											Size:    kit.Small,
										}).OnClick(notifyAction("Cleared 142 MB local cache"))
									})
								})
							})
						})
					})

					// Persistent dirty-state Save / Reset bar
					ui.Row().
						BaseStyle(
							s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween),
							s.Width(s.Fill), s.Padding(10, 16), s.BorderWidth(1, 0, 0, 0), s.Gap(10), s.NoShrink(true),
						).
						Style(s.Dynamic(func() s.Attr {
							t := tokens()
							return s.Of(s.Background(t.Surface), s.BorderColor(t.Border))
						})).
						Children(func() {
							ui.Show(isDirty, func() {
								kit.BadgeWith("Unsaved changes", kit.BadgeOptions{Tone: kit.BadgeWarning, Pill: true, Dot: true})
							}, func() {
								kit.BadgeWith("All preferences saved", kit.BadgeOptions{Tone: kit.BadgeSuccess, Pill: true})
							})
							ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.NoShrink(true)).Children(func() {
								kit.Button("Reset", kit.ButtonOptions{
									Variant: kit.Ghost,
									Size:    kit.Small,
								}).Label("Reset preferences").Disabled(func() bool { return !isDirty.Get() }).OnClick(resetPrefs)
								kit.Button("Save changes", kit.ButtonOptions{
									Variant: kit.Primary,
									Size:    kit.Small,
								}).Disabled(func() bool { return !isDirty.Get() }).OnClick(savePrefs)
							})
						})
				})
			},
		})
	})
}
