package gallery

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/Cyenoch/mygoicons/lucide"
	kit "github.com/Cyenoch/mygoui"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func renderAICopilotBlock() {
	tokens := kit.CurrentTokens()
	model := ui.NewSignal("Hydrogen 4")
	mode := ui.NewSignal(0) // 0=Ask, 1=Patch, 2=Review
	msgSeq := 3
	latestSnippet := ui.NewSignal(`func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
}`)
	latestNote := ui.NewSignal("**Diagnosis:** Edge cache misses jumped after the 14:20 deploy because `/health` responses lacked explicit `Cache-Control` headers.")

	messages := ui.NewSignalFunc([]kit.ChatMessage{
		{
			ID: "c-1", Author: "You", Role: kit.ChatUser, Timestamp: "14:22",
			Text: "Why did p95 latency rise on api-prod after the 14:20 rollout?",
		},
		{
			ID: "c-2", Author: "Copilot", Role: kit.ChatAssistant, Timestamp: "14:22",
			Text: "P95 climbed from 38 ms to 94 ms after health-check probes bypassed edge pooling. Adding Cache-Control: no-store isolates probe traffic and restores steady worker reuse.",
		},
	}, nil)

	modeNames := []string{"Ask", "Patch", "Review"}
	sendPrompt := func(prompt string) {
		trimmed := strings.TrimSpace(prompt)
		if trimmed == "" {
			return
		}
		curMode := modeNames[max(0, min(len(modeNames)-1, mode.Peek()))]
		cur := slices.Clone(messages.Peek())
		msgSeq++
		cur = append(cur, kit.ChatMessage{
			ID: fmt.Sprintf("c-%d", msgSeq), Author: "You", Role: kit.ChatUser, Timestamp: "Now", Text: trimmed,
		})
		replyText := fmt.Sprintf("[%s · %s] Analyzed %q: suggested guarding the worker pool with a bounded context timeout.", model.Peek(), curMode, trimmed)
		switch curMode {
		case "Patch":
			replyText = fmt.Sprintf("[%s · Patch] Generated a candidate diff for %q and updated health.go below.", model.Peek(), trimmed)
			latestNote.Set("**Patch proposal:** Added bounded request timeout and explicit `Cache-Control: no-store` guard.")
			latestSnippet.Set(`func healthHandler(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 50*time.Millisecond)
	defer cancel()
	w.Header().Set("Cache-Control", "no-store")
	if err := probePool(ctx); err != nil {
		http.Error(w, "degraded", http.StatusServiceUnavailable)
		return
	}
	w.WriteHeader(http.StatusOK)
}`)
		case "Review":
			replyText = fmt.Sprintf("[%s · Review] Checked %q: 0 concurrency hazards found; verify error propagation on upstream timeouts.", model.Peek(), trimmed)
			latestNote.Set("**Review findings:** Zero blocking issues in handler path; recommend asserting `503` fallback under timeout.")
		default:
			if strings.Contains(strings.ToLower(trimmed), "test") {
				replyText = fmt.Sprintf("[%s · Ask] Generated a table-driven Go test covering nominal and timeout paths.", model.Peek())
				latestNote.Set("**Test note:** Added `TestPoolTimeout` using deterministic `ui.Tester` clock advancement.")
				latestSnippet.Set(`func TestPoolTimeout(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	if err := probePool(ctx); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}`)
			} else if strings.Contains(strings.ToLower(trimmed), "diff") {
				replyText = fmt.Sprintf("[%s · Ask] Summarized 2 modified files: reduced lock contention in `scheduler.go` and eliminated a redundant slice copy.", model.Peek())
				latestNote.Set("**Diff summary:** `-24 / +11` lines across `scheduler.go` and `pool_test.go`. Zero API changes.")
			}
		}
		msgSeq++
		cur = append(cur, kit.ChatMessage{
			ID: fmt.Sprintf("c-%d", msgSeq), Author: "Copilot", Role: kit.ChatAssistant, Timestamp: "Now", Text: replyText,
		})
		messages.Set(cur)
	}

	blockFrame(func() {
		blockHeaderBar("AI Copilot", "Model-aware assistant thread with prompt chips and Markdown/code context", func() {
			kit.Select(model, []string{"Hydrogen 4", "Neon 4", "Flash Lite"}, kit.SelectOptions{
				Label:   "Copilot model",
				Trigger: kit.Override{Style: []s.Attr{s.MinWidth(136)}},
			})
			blockSegmentedControl(mode, "Copilot mode", "Ask", "Patch", "Review")
		})

		ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Wrap(true)).Children(func() {
			for _, prompt := range []string{"Explain latency spike", "Draft Go test", "Summarize diff"} {
				p := prompt
				kit.Button(p, kit.ButtonOptions{
					Variant: kit.Secondary,
					Size:    kit.Small,
					Override: kit.Override{
						Leading: func() { ui.Icon(lucide.Sparkles()).BaseStyle(s.Size(13)).AccessHidden(true) },
						Style:   []s.Attr{s.MinHeight(28), s.Height(28), s.Radius(999), s.Padding(0, 10)},
					},
				}).OnClick(func() { sendPrompt(p) })
			}
		})

		kit.ChatThread(messages, kit.ChatThreadOptions{
			Label:       "Copilot chat thread",
			Placeholder: "Ask about logs, traces, or code...",
			Height:      250,
			OnSend:      sendPrompt,
		})

		kit.SurfaceMuted(func() {
			ui.Text("Context artifact").BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontWeight(kit.TypeScale.LabelWeight)).
				Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
			kit.MarkdownView(latestNote, kit.MarkdownOptions{})
			kit.CodeBlock(latestSnippet, kit.CodeBlockOptions{
				Filename:    "health.go",
				Language:    "go",
				LineNumbers: true,
				NotifyToast: true,
			})
		}, s.Width(s.Fill), s.Padding(14), s.Gap(10), s.Radius(12))
	})
}

type deploymentItem struct {
	ID     string
	Env    string
	Commit string
	Status string
	Time   string
}

func renderDeploymentsLogsBlock() {
	tokens := kit.CurrentTokens()
	win := ui.Current()
	inspectorTab := ui.NewSignal(0) // 0=Runtime logs, 1=Config diff

	deployments := ui.NewSignalFunc([]deploymentItem{
		{"dep-1", "prod-us-east", "git checkout a4c91f2", "Healthy", "4m ago"},
		{"dep-2", "prod-eu-west", "git checkout a4c91f2", "Healthy", "5m ago"},
		{"dep-3", "canary", "git checkout 9d20e4b", "Degraded", "12m ago"},
	}, nil)

	logs := ui.NewSignalFunc([]kit.LogEntry{
		{ID: "l-1", Timestamp: "14:20:01", Level: kit.LogInfo, Message: "worker pool warmed 12 replicas in prod-us-east"},
		{ID: "l-2", Timestamp: "14:20:09", Level: kit.LogDebug, Message: "edge-router refreshed 24 PoP route tables"},
		{ID: "l-3", Timestamp: "14:21:14", Level: kit.LogWarn, Message: "canary replica #3 exceeded 180ms p95 budget"},
		{ID: "l-4", Timestamp: "14:22:02", Level: kit.LogError, Message: "webhook sink returned HTTP 502; retry scheduled in 2s"},
		{ID: "l-5", Timestamp: "14:22:18", Level: kit.LogInfo, Message: "retry succeeded; delivery queue drained"},
	}, nil)
	logSeq := 5

	markRolledBack := func(id string) {
		list := slices.Clone(deployments.Peek())
		for i := range list {
			if list[i].ID == id {
				list[i].Status = "Rolled back"
				break
			}
		}
		deployments.Set(list)
		logSeq++
		curLogs := slices.Clone(logs.Peek())
		curLogs = append(curLogs, kit.LogEntry{
			ID:        fmt.Sprintf("l-%d", logSeq),
			Timestamp: "14:23:00",
			Level:     kit.LogWarn,
			Message:   "manual rollback executed for " + id,
		})
		logs.Set(curLogs)
		win.AddToast(ui.Toast{Title: "Rolled back deployment " + id})
	}

	oldCfg := `replicas: 12
timeout_ms: 250
cache_control: "public, max-age=30"
canary_weight: 25`
	newCfg := `replicas: 16
timeout_ms: 150
cache_control: "no-store"
canary_weight: 5`

	blockFrame(func() {
		blockHeaderBar("Deployments & stream", "Roll back releases in-place and inspect live logs or config diffs", func() {
			kit.Button("Emit log event", kit.ButtonOptions{
				Variant: kit.Secondary,
				Size:    kit.Small,
				Override: kit.Override{
					Leading: func() { ui.Icon(lucide.Terminal()).BaseStyle(s.Size(13)).AccessHidden(true) },
				},
			}).OnClick(func() {
				logSeq++
				cur := slices.Clone(logs.Peek())
				cur = append(cur, kit.LogEntry{
					ID:        fmt.Sprintf("l-%d", logSeq),
					Timestamp: fmt.Sprintf("14:23:%02d", logSeq%60),
					Level:     kit.LogInfo,
					Message:   fmt.Sprintf("health probe #0%d passed (28 ms)", logSeq),
				})
				logs.Set(cur)
			})
		})

		depMemo := ui.NewMemoFunc(deployments.Get, nil)
		ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(8)).Children(func() {
			ui.For(depMemo, func(d deploymentItem) string { return d.ID }, func(initial deploymentItem) {
				id := initial.ID
				live := func() deploymentItem {
					for _, it := range depMemo.Get() {
						if it.ID == id {
							return it
						}
					}
					return initial
				}
				kit.SurfaceMuted(func() {
					ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill), s.Wrap(true), s.Gap(10)).Children(func() {
						ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Wrap(true)).Children(func() {
							ui.Text(initial.Env).BaseStyle(s.FontSize(kit.TypeScale.SM), s.FontWeight(kit.TypeScale.LabelWeight)).
								Style(s.TextColor(func() s.Color { return tokens().Foreground }))
							kit.BadgeWith(func() string { return live().Status }, kit.BadgeOptions{
								Tone: kit.BadgeNeutral,
								Size: kit.Small,
								Pill: true,
							})
							kit.Snippet(initial.Commit, kit.SnippetOptions{
								Label:       "Commit " + initial.ID,
								NotifyToast: true,
								Style:       []s.Attr{s.MinHeight(28), s.Height(28)},
							})
						})
						ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8)).Children(func() {
							ui.Text(initial.Time).BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontFeatures("tnum")).
								Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
							kit.ConfirmMorph("Rollback", func(_ context.Context) error {
								win.Post(func() {
									markRolledBack(id)
								})
								return nil
							}, kit.ConfirmMorphOptions{
								Prompt:       "Revert?",
								ConfirmLabel: "Revert",
								DoneLabel:    "Reverted",
								Destructive:  true,
								Size:         kit.Small,
							})
						})
					})
				}, s.Width(s.Fill), s.Padding(10, 12), s.Radius(12))
			})
		})

		kit.TabsUnderline(inspectorTab, kit.Choices{
			Label: "Deployment inspector tabs",
			Items: []kit.Choice{
				{Label: "Runtime logs"},
				{Label: "Config diff"},
			},
		})

		ui.Show(func() bool { return inspectorTab.Get() == 0 }, func() {
			kit.LogViewer(logs, kit.LogViewerOptions{
				Label:     "Runtime log viewer",
				MaxHeight: 220,
			})
		}, func() {
			kit.DiffViewer(oldCfg, newCfg, kit.DiffViewerOptions{
				Filename:  "deploy.yaml",
				Language:  "yaml",
				MaxHeight: 220,
			})
		})
	})
}

type apiKeyItem struct {
	ID       string
	Name     string
	Masked   string
	Full     string
	LastUsed string
	Scopes   string
}

func renderAPIKeysWebhooksBlock() {
	tokens := kit.CurrentTokens()
	keys := ui.NewSignalFunc([]apiKeyItem{
		{"k-1", "CI / GitHub Actions", "mgo_live_••••8f2a", "mgo_live_91f0c3a2b8f2a", "2m ago", "read, deploy"},
		{"k-2", "Telemetry Ingest", "mgo_live_••••4d91", "mgo_live_77e1b0a1a4d91", "18m ago", "write"},
		{"k-3", "Read-only Billing Sync", "mgo_live_••••1c07", "mgo_live_22a8d4e0b1c07", "3d ago", "read"},
	}, nil)

	createOpen := ui.NewSignal(false)
	newKeyName := ui.NewSignal("")
	scopeRead := ui.NewSignal(true)
	scopeWrite := ui.NewSignal(false)
	scopeDeploy := ui.NewSignal(false)
	keyErr := ui.NewSignal("")
	keySeq := 4

	hookBilling := ui.NewSignal(true)
	hookDeploys := ui.NewSignal(true)
	hookAudit := ui.NewSignal(false)

	revokeKey := func(id, name string) {
		list := slices.DeleteFunc(slices.Clone(keys.Peek()), func(k apiKeyItem) bool { return k.ID == id })
		keys.Set(list)
		ui.Current().AddToast(ui.Toast{Title: "Revoked API key " + name})
	}

	keysMemo := ui.NewMemoFunc(keys.Get, nil)

	blockFrame(func() {
		blockHeaderBar("API keys", "Scoped credentials with masked display, one-click copy, and guarded revocation", func() {
			kit.Button("Create key", kit.ButtonOptions{
				Variant: kit.Primary,
				Size:    kit.Small,
				Override: kit.Override{
					Leading: func() { ui.Icon(lucide.Plus()).BaseStyle(s.Size(14)).AccessHidden(true) },
				},
			}).OnClick(func() {
				newKeyName.Set("")
				scopeRead.Set(true)
				scopeWrite.Set(false)
				scopeDeploy.Set(false)
				keyErr.Set("")
				createOpen.Set(true)
			})
		})

		ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(8)).Children(func() {
			ui.For(keysMemo, func(k apiKeyItem) string { return k.ID }, func(item apiKeyItem) {
				k := item
				kit.SurfaceMuted(func() {
					ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill), s.Wrap(true), s.Gap(10)).Children(func() {
						ui.Column().BaseStyle(s.Gap(3), s.Grow(1), s.MinWidth(180)).Children(func() {
							ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Wrap(true)).Children(func() {
								ui.Text(k.Name).BaseStyle(s.FontSize(kit.TypeScale.SM), s.FontWeight(kit.TypeScale.LabelWeight)).
									Style(s.TextColor(func() s.Color { return tokens().Foreground }))
								kit.BadgeWith(k.Scopes, kit.BadgeOptions{Tone: kit.BadgeNeutral, Size: kit.Small, Pill: true})
							})
							ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8)).Children(func() {
								ui.Text(k.Masked).BaseStyle(s.Font("monospace"), s.FontSize(12)).
									Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
								ui.Text("Last used "+k.LastUsed).BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontFeatures("tnum")).
									Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
							})
						})

						ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6), s.NoShrink(true)).Children(func() {
							kit.CopyButton("Copy", func() string { return k.Full }, kit.CopyOptions{
								NotifyToast: true,
								Button: kit.ButtonOptions{
									Variant: kit.Secondary,
									Size:    kit.Small,
								},
							})
							popOpen := ui.NewSignal(false)
							revBtn := kit.Button("Revoke", kit.ButtonOptions{
								Variant: kit.Ghost,
								Size:    kit.Small,
							}).OnClick(func() { popOpen.Set(true) })
							kit.Popconfirm(revBtn, popOpen, kit.PopconfirmOptions{
								Title:        "Revoke " + k.Name + "?",
								Description:  "Clients using this key will receive HTTP 401 immediately.",
								ConfirmLabel: "Revoke",
								Destructive:  true,
								OnConfirm:    func() { revokeKey(k.ID, k.Name) },
							})
						})
					})
				}, s.Width(s.Fill), s.Padding(12, 14), s.Radius(12))
			})
		})

		kit.Separator()

		ui.Text("Webhook endpoints").BaseStyle(s.FontSize(kit.TypeScale.SM), s.FontWeight(kit.TypeScale.HeadingWeight)).
			Style(s.TextColor(func() s.Color { return tokens().Foreground }))
		ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(8)).Children(func() {
			hooks := []struct {
				Name   string
				URL    string
				Status string
				Tone   kit.BadgeTone
				Lat    string
				Sig    *ui.Signal[bool]
			}{
				{"Billing webhook", "https://hooks.acme.dev/billing", "99.9% delivered", kit.BadgeSuccess, "41 ms", hookBilling},
				{"Deploys webhook", "https://hooks.acme.dev/deploys", "98.4% delivered", kit.BadgeWarning, "112 ms", hookDeploys},
				{"Audit webhook", "https://hooks.acme.dev/audit", "99.7% delivered", kit.BadgeSuccess, "36 ms", hookAudit},
			}
			for _, hk := range hooks {
				h := hk
				kit.Surface(func() {
					ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill), s.Wrap(true), s.Gap(8)).Children(func() {
						ui.Column().BaseStyle(s.Gap(2), s.Grow(1), s.MinWidth(180)).Children(func() {
							ui.Text(h.URL).BaseStyle(s.Font("monospace"), s.FontSize(12), s.SingleLine(true)).
								Style(s.TextColor(func() s.Color { return tokens().Foreground }))
							ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8)).Children(func() {
								ui.Show(h.Sig.Get, func() {
									kit.BadgeWith(h.Status, kit.BadgeOptions{Tone: h.Tone, Size: kit.Small, Pill: true})
								}, func() {
									kit.BadgeWith("Paused", kit.BadgeOptions{Tone: kit.BadgeNeutral, Size: kit.Small, Pill: true})
								})
								ui.Text(func() string {
									if !h.Sig.Get() {
										return "—"
									}
									return h.Lat
								}).BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontFeatures("tnum")).
									Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
							})
						})
						kit.Switch(h.Sig, "Enabled", kit.CheckOptions{
							Override: kit.Override{Style: []s.Attr{}},
						}).Label("Enable " + h.Name)
					})
				}, s.Width(s.Fill), s.Padding(10, 14), s.Radius(12))
			}
		})

		kit.Dialog(createOpen, kit.ModalOptions{
			Title:       "Create API key",
			Description: "Generate a scoped token with explicit capability permissions.",
			Label:       "Create API key dialog",
			Style:       []s.Attr{s.Width(420), s.MaxWidth(s.Percent(92))},
		}, func() {
			ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(12)).Children(func() {
				kit.Field("Key label", kit.FieldOptions{}, func() {
					kit.TextInput(newKeyName, kit.InputOptions{Label: "Key label", Placeholder: "e.g. Staging Worker"})
				})
				renderFieldError(keyErr)
				ui.Column().BaseStyle(s.Gap(6)).Children(func() {
					ui.Text("Permissions").BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontWeight(kit.TypeScale.LabelWeight)).
						Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
					kit.Checkbox(scopeRead, "Read metrics & audit logs", kit.CheckOptions{})
					kit.Checkbox(scopeWrite, "Ingest events & webhooks", kit.CheckOptions{})
					kit.Checkbox(scopeDeploy, "Trigger & rollback deployments", kit.CheckOptions{})
				})
				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Justify(s.End), s.Gap(8), s.Width(s.Fill)).Children(func() {
					kit.Button("Cancel", kit.ButtonOptions{Variant: kit.Secondary}).OnClick(func() {
						createOpen.Set(false)
					})
					kit.Button("Generate key", kit.ButtonOptions{Variant: kit.Primary}).OnClick(func() {
						lbl := strings.TrimSpace(newKeyName.Peek())
						if lbl == "" {
							keyErr.Set("Enter a descriptive key label.")
							return
						}
						var scopes []string
						if scopeRead.Peek() {
							scopes = append(scopes, "read")
						}
						if scopeWrite.Peek() {
							scopes = append(scopes, "write")
						}
						if scopeDeploy.Peek() {
							scopes = append(scopes, "deploy")
						}
						if len(scopes) == 0 {
							keyErr.Set("Select at least one permission scope.")
							return
						}
						keyErr.Set("")
						keySeq++
						suffix := fmt.Sprintf("%04x", 0x3a00+keySeq*37)
						cur := slices.Clone(keys.Peek())
						cur = append([]apiKeyItem{{
							ID:       fmt.Sprintf("k-%d", keySeq),
							Name:     lbl,
							Masked:   "mgo_live_••••" + suffix,
							Full:     "mgo_live_generated_" + suffix,
							LastUsed: "Just now",
							Scopes:   strings.Join(scopes, ", "),
						}}, cur...)
						keys.Set(cur)
						createOpen.Set(false)
						ui.Current().AddToast(ui.Toast{Title: "Created API key " + lbl})
					})
				})
			})
		})
	})
}

type clusterNodeRow struct {
	ID     string
	Name   string
	Region string
	Role   string
	CPU    float64
	Mem    string
	Status string
}

func renderDesktopShellInspectorBlock() {
	tokens := kit.CurrentTokens()
	collapsed := ui.NewSignal(false)
	nav := ui.NewSignal("Nodes")
	splitWidth := ui.NewSignal[float32](200)
	selectedID := ui.NewSignal("n-1")

	nodes := []clusterNodeRow{
		{"n-1", "api-prod-01", "us-east-1", "Gateway", 42, "11.2 / 32 GB", "Healthy"},
		{"n-2", "api-prod-02", "us-east-1", "Gateway", 38, "10.4 / 32 GB", "Healthy"},
		{"n-3", "infer-gpu-04", "eu-west-1", "Inference", 86, "54.8 / 64 GB", "Busy"},
		{"n-4", "pg-primary", "us-east-1", "Database", 51, "24.0 / 64 GB", "Healthy"},
		{"n-5", "redis-edge-02", "ap-northeast-1", "Cache", 24, "6.1 / 16 GB", "Healthy"},
	}

	selectedNode := func() clusterNodeRow {
		id := selectedID.Get()
		for _, n := range nodes {
			if n.ID == id {
				return n
			}
		}
		return nodes[0]
	}

	ui.Box().BaseStyle(s.Width(s.Fill), s.Height(460), s.Radius(16), s.BorderWidth(1), s.Overflow(s.Clip)).
		Style(s.Dynamic(func() s.Attr { return s.BorderColor(tokens().Border) })).
		Children(func() {
			kit.Scaffold(kit.ScaffoldOptions{
				Embedded:          true,
				FullWidthTitleBar: true,
				SidebarWidth:      ui.NewSignal[float32](164),
				SidebarLimits:     ui.SplitLimits{FirstMin: 140, FirstMax: 220, SecondMin: 320},
				SidebarCollapsed:  collapsed,
				CompactWidth:      900,
				TitleBar: kit.TitleBarOptions{
					Style:     []s.Attr{s.When(phone, s.Wrap(true), s.Padding(8), s.Gap(6))},
					Embedded:  true,
					Title:     "Cluster Studio",
					MinHeight: 44,
					Leading: func() {
						kit.SidebarToggle(collapsed, "Toggle cluster sidebar", kit.Override{})
					},
					Trailing: func() {
						kit.BadgeWith("5 nodes", kit.BadgeOptions{Tone: kit.BadgeNeutral, Size: kit.Small, Pill: true})
					},
				},
				Sidebar: func() {
					kit.SidebarWith(nav, "Cluster sections", kit.SidebarOptions{
						Borderless: true,
						Style:      []s.Attr{s.Width(s.Fill), s.Grow(1), s.MinHeight(0)},
					}, func() {
						kit.SidebarItem("Overview", "Overview", kit.SidebarItemOptions{Icon: lucide.LayoutGrid()})
						kit.SidebarItem("Nodes", "Nodes", kit.SidebarItemOptions{Icon: lucide.Server()})
						kit.SidebarItem("Metrics", "Metrics", kit.SidebarItemOptions{Icon: lucide.Activity()})
						kit.SidebarItem("Security", "Security", kit.SidebarItemOptions{Icon: lucide.ShieldCheck()})
					})
				},
				Content: func() {
					ui.DynamicOn(compact, func(vertical bool) {
						minTable := float32(240)
						if vertical {
							minTable = 120
						}
						kit.SplitPane(splitWidth, kit.SplitOptions{
							Vertical: vertical,
							Second:   true,
							Limits:   ui.SplitLimits{FirstMin: minTable, SecondMin: 180},
							Style:    []s.Attr{s.Grow(1), s.Height(s.Fill), s.MinHeight(0)},
						}, func() {
							cols := []ui.TableColumn{
								{Title: "Node", MinWidth: 112},
								{Title: "Region", Width: 116},
								{Title: "Status", Width: 74, Align: s.End},
							}
							tbl := kit.DataTable(nodes, func(n clusterNodeRow) string { return n.ID }, cols, func(n clusterNodeRow, col int) {
								switch col {
								case 0:
									ui.Text(n.Name).BaseStyle(s.FontSize(kit.TypeScale.SM), s.FontWeight(kit.TypeScale.LabelWeight), s.SingleLine(true)).
										Style(s.TextColor(func() s.Color { return tokens().Foreground }))
								case 1:
									ui.Text(n.Region).BaseStyle(s.FontSize(kit.TypeScale.XS), s.SingleLine(true)).
										Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
								case 2:
									tone := kit.BadgeSuccess
									if n.Status == "Busy" {
										tone = kit.BadgeWarning
									}
									kit.BadgeWith(n.Status, kit.BadgeOptions{Tone: tone, Size: kit.Small, Pill: true})
								}
							}, kit.TableOptions{
								Label:      "Cluster nodes",
								RowHeight:  42,
								Borderless: true,
								Style:      []s.Attr{s.Width(s.Fill), s.Height(s.Fill)},
							})
							tbl.Select(selectedID)
						}, func() {
							ui.Column().BaseStyle(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Gap(12), s.MinWidth(0), s.Overflow(s.Scroll)).Children(func() {
								ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill)).Children(func() {
									ui.Text("Inspector").BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontWeight(kit.TypeScale.LabelWeight)).
										Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
									ui.Text(func() string { return nav.Get() }).BaseStyle(s.FontSize(11)).
										Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
								})
								ui.Text(func() string { return selectedNode().Name }).
									BaseStyle(s.FontSize(16), s.FontWeight(kit.TypeScale.HeadingWeight)).
									Style(s.TextColor(func() s.Color { return tokens().Foreground }))

								kit.UsageMeter(func() float64 { return selectedNode().CPU }, kit.UsageMeterOptions{
									Label:    "CPU utilization",
									Max:      100,
									WarnAt:   0.80,
									DangerAt: 0.95,
								})

								kit.PropertyList(func() {
									kit.KeyValue("Role", func() string { return selectedNode().Role }, kit.Override{})
									kit.Separator()
									kit.KeyValue("Region", func() string { return selectedNode().Region }, kit.Override{})
									kit.Separator()
									kit.KeyValue("Memory", func() string { return selectedNode().Mem }, kit.Override{})
								})

								kit.Button("Drain node", kit.ButtonOptions{
									Variant:  kit.Secondary,
									Size:     kit.Small,
									Override: kit.Override{Style: []s.Attr{s.Width(s.Fill)}},
								}).OnClick(func() {
									ui.Current().AddToast(ui.Toast{Title: "Draining " + selectedNode().Name})
								})
							})
						})
					})
				},
				StatusBar: func() {
					kit.StatusBar("Cluster status bar", func() {
						ui.Text(func() string { return "Section: " + nav.Get() })
						ui.Spacer()
						ui.Text(func() string { return "Selected: " + selectedNode().Name })
					})
				},
			})
		})
}

func renderCommandNotificationsBlock() {
	tokens := kit.CurrentTokens()
	shortcut := ui.NewSignal(ui.KeyShortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyP})
	notifOpen := ui.NewSignal(false)
	navStatus := ui.NewSignal("Workspace ready")
	pushSeq := 4

	notifications := ui.NewSignalFunc([]kit.NotificationItem{
		{ID: "n-1", Title: "Release v0.5.1 published", Description: "All 3 target builds passed verification.", Time: "2m", Tone: kit.SuccessTone},
		{ID: "n-2", Title: "Inference Pool scaled", Description: "Added 2 GPU workers in us-east-1.", Time: "14m", Tone: kit.InfoTone},
		{ID: "n-3", Title: "Webhook latency spike", Description: "eu-west-1 endpoint averaged 240 ms.", Time: "1h", Read: true, Tone: kit.WarningTone},
	}, nil)

	unreadCount := func() int {
		n := 0
		for _, it := range notifications.Get() {
			if !it.Read {
				n++
			}
		}
		return n
	}

	blockFrame(func() {
		ui.Box().BaseStyle(s.Width(s.Fill), s.Radius(12), s.BorderWidth(1), s.Overflow(s.Clip)).
			Style(s.Dynamic(func() s.Attr { return s.BorderColor(tokens().Border) })).
			Children(func() {
				kit.Toolbar("Desktop command toolbar", func() {
					kit.ButtonGroup([]kit.ButtonGroupItem{
						{Label: "Back", Icon: lucide.ChevronLeft(), IconOnly: true, OnClick: func() { navStatus.Set("Navigated back") }},
						{Label: "Forward", Icon: lucide.ChevronRight(), IconOnly: true, OnClick: func() { navStatus.Set("Navigated forward") }},
						{Label: "Sync", Icon: lucide.RefreshCw(), IconOnly: true, OnClick: func() {
							navStatus.Set("Synced workspace")
							ui.Current().AddToast(ui.Toast{Title: "Workspace synchronized"})
						}},
					}, kit.ButtonGroupOptions{Label: "History controls", Size: kit.Small})

					ui.Spacer()

					kit.ShortcutRecorder(shortcut, kit.ShortcutRecorderOptions{
						Label:       "Command shortcut",
						Placeholder: "Record shortcut",
						Style:       []s.Attr{s.MinWidth(175), s.Height(32), s.MinHeight(32)},
					})

					kit.NotificationCenter(notifications, kit.NotificationCenterOptions{
						Label: "Activity inbox",
						Open:  notifOpen,
					})
				})
			})

		ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Wrap(true), s.Gap(8), s.Width(s.Fill)).Children(func() {
			kit.Button("Info toast", kit.ButtonOptions{Variant: kit.Secondary, Size: kit.Small}).OnClick(func() {
				ui.Current().AddToast(ui.Toast{Title: "Indexing workspace symbols", Description: "Background worker active", Type: "info"})
			})
			kit.Button("Success toast", kit.ButtonOptions{Variant: kit.Secondary, Size: kit.Small}).OnClick(func() {
				ui.Current().AddToast(ui.Toast{Title: "Artifact signed and cached", Type: "success"})
			})
			kit.Button("Warning toast", kit.ButtonOptions{Variant: kit.Secondary, Size: kit.Small}).OnClick(func() {
				ui.Current().AddToast(ui.Toast{Title: "Cache reached 85% capacity", Type: "warning"})
			})
			kit.Button("Danger toast", kit.ButtonOptions{Variant: kit.Secondary, Size: kit.Small}).OnClick(func() {
				ui.Current().AddToast(ui.Toast{Title: "Deployment probe timed out", Description: "Retrying in 5s", Type: "error"})
			})
			kit.Button("Push notification", kit.ButtonOptions{
				Variant: kit.Primary,
				Size:    kit.Small,
				Override: kit.Override{
					Leading: func() { ui.Icon(lucide.Bell()).BaseStyle(s.Size(13)).AccessHidden(true) },
				},
			}).OnClick(func() {
				pushSeq++
				cur := slices.Clone(notifications.Peek())
				cur = append([]kit.NotificationItem{{
					ID:          fmt.Sprintf("n-%d", pushSeq),
					Title:       fmt.Sprintf("Build #%d completed", 140+pushSeq),
					Description: "macOS, Linux, and Wasm artifacts verified.",
					Time:        "Just now",
					Tone:        kit.SuccessTone,
				}}, cur...)
				notifications.Set(cur)
			})
		})

		kit.PropertyList(func() {
			kit.KeyValue("Toolbar state", navStatus, kit.Override{})
			kit.Separator()
			kit.KeyValue("Recorded shortcut", func() string { return shortcut.Get().String() }, kit.Override{})
			kit.Separator()
			kit.KeyValue("Unread notifications", func() string { return fmt.Sprintf("%d", unreadCount()) }, kit.Override{})
		})
	})
}

func aiDeveloperBlocks() []*docPage {
	return []*docPage{
		{
			ID:       "AICopilotPanel",
			Title:    "AI Copilot panel",
			Summary:  "Model and mode switcher, starter prompt chips, interactive ChatThread, and MarkdownView + CodeBlock context.",
			Keywords: "ai copilot chatthread markdownview codeblock prompt",
			Filename: "ai_copilot.go",
			WhenToUse: []string{
				"Embed an interactive developer assistant with structured code artifacts and one-click diagnostic prompts.",
			},
			Code: `kit.Select(model, models, kit.SelectOptions{Label: "Copilot model"})
kit.ChatThread(messages, kit.ChatThreadOptions{Height: 250, OnSend: sendPrompt})
kit.MarkdownView(latestNote, kit.MarkdownOptions{})`,
			Preview: func(_ int) { renderAICopilotBlock() },
		},
		{
			ID:       "DeploymentsLogs",
			Title:    "Deployments & logs",
			Summary:  "Environment deployment cards with Snippet commit refs, ConfirmMorph rollbacks, LogViewer, and DiffViewer tabs.",
			Keywords: "deployments logs diffviewer logviewer confirmmorph snippet",
			Filename: "deployments_logs.go",
			WhenToUse: []string{
				"Combine release status and guarded rollback controls with live-filterable log streams and config diffs.",
			},
			Code: `kit.ConfirmMorph("Rollback", rollbackFn, kit.ConfirmMorphOptions{Destructive: true})
kit.LogViewer(logs, kit.LogViewerOptions{MaxHeight: 220})
kit.DiffViewer(oldCfg, newCfg, kit.DiffViewerOptions{Filename: "deploy.yaml"})`,
			Preview: func(_ int) { renderDeploymentsLogsBlock() },
		},
		{
			ID:       "APIKeysWebhooks",
			Title:    "API keys & webhooks",
			Summary:  "Masked token list with CopyButton and Popconfirm revocation, scoped Create key Dialog, and webhook toggles.",
			Keywords: "api keys webhooks tokens copybutton popconfirm dialog",
			Filename: "api_keys_webhooks.go",
			WhenToUse: []string{
				"Manage developer credentials with safe masked rendering, explicit permission scopes, and webhook delivery switches.",
			},
			Code: `kit.CopyButton("Copy", fullKeyFn, kit.CopyOptions{NotifyToast: true})
kit.Popconfirm(revBtn, popOpen, kit.PopconfirmOptions{Title: "Revoke key?", Destructive: true})`,
			Preview: func(_ int) { renderAPIKeysWebhooksBlock() },
		},
	}
}

func desktopBlocks() []*docPage {
	return []*docPage{
		{
			ID:       "DesktopShellInspector",
			Title:    "Desktop shell & inspector",
			Summary:  "Embedded Scaffold + TitleBar shell with Sidebar, SplitPane DataTable, live-linked PropertyList inspector, and StatusBar.",
			Keywords: "desktop shell scaffold titlebar embedded splitpane inspector statusbar",
			Filename: "desktop_shell_inspector.go",
			WhenToUse: []string{
				"Compose full desktop master-inspector workspaces with embedded TitleBar chrome that ignores outer host traffic lights.",
			},
			Code: `kit.Scaffold(kit.ScaffoldOptions{
	Embedded: true,
	TitleBar: kit.TitleBarOptions{Embedded: true, Title: "Cluster Studio"},
	Sidebar:  sidebarFn,
	Content:  func() { kit.SplitPane(w, opts, tableFn, inspectorFn) },
})`,
			Preview: func(_ int) { renderDesktopShellInspectorBlock() },
		},
		{
			ID:       "CommandNotifications",
			Title:    "Command & notifications",
			Summary:  "Desktop Toolbar with ButtonGroup, live ShortcutRecorder, NotificationCenter inbox, and semantic ToastStack triggers.",
			Keywords: "command toolbar buttongroup shortcutrecorder notificationcenter toast",
			Filename: "command_notifications.go",
			WhenToUse: []string{
				"Wire global desktop actions, customizable keyboard shortcuts, unread notification triage, and toast feedback.",
			},
			Code: `kit.Toolbar("Desktop command toolbar", func() {
	kit.ButtonGroup(items, kit.ButtonGroupOptions{Size: kit.Small})
	kit.ShortcutRecorder(shortcut, kit.ShortcutRecorderOptions{})
	kit.NotificationCenter(notifications, kit.NotificationCenterOptions{})
})`,
			Preview: func(_ int) { renderCommandNotificationsBlock() },
		},
	}
}
