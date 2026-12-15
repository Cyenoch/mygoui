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
	patchStatus := ui.NewSignal("Pending") // Pending, Applied, Rejected
	showReasoning := ui.NewSignal(false)
	reasoningText := ui.NewSignal("1. Inspected edge-router cache-control rules.\n2. Correlated 14:20 deploy diff with connection pool saturation.\n3. Synthesized 50ms context timeout + no-store header.")
	oldHealthCode := `func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
}`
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
			patchStatus.Set("Pending")
			reasoningText.Set("1. Parsed handler AST.\n2. Bounded probePool call with 50ms context deadline.\n3. Verified HTTP 503 fallback path.")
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
			kit.Button("Clear chat", kit.ButtonOptions{Variant: kit.Ghost, Size: kit.Small}).OnClick(func() {
				messages.Set(nil)
				ui.Current().AddToast(ui.Toast{Title: "Cleared Copilot conversation"})
			})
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
			galleryTogglePill(showReasoning, "Reasoning", lucide.BrainCircuit, s.Height(28), s.MinHeight(28), s.Radius(999))
		})

		ui.Show(showReasoning.Get, func() {
			kit.SurfaceMuted(func() {
				ui.Text("Model reasoning trace").BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontWeight(kit.TypeScale.LabelWeight)).
					Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
				ui.Text(reasoningText).BaseStyle(s.FontSize(kit.TypeScale.XS), s.LineHeight(1.45)).
					Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
			}, s.Width(s.Fill), s.Padding(10, 12), s.Gap(4), s.Radius(10))
		})

		kit.ChatThread(messages, kit.ChatThreadOptions{
			Label:       "Copilot chat thread",
			Placeholder: "Ask about logs, traces, or code...",
			Height:      250,
			OnSend:      sendPrompt,
		})

		kit.SurfaceMuted(func() {
			ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill), s.Wrap(true), s.Gap(8)).Children(func() {
				ui.Text("Context artifact · health.go").BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontWeight(kit.TypeScale.LabelWeight)).
					Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
				ui.Show(func() bool { return mode.Get() == 1 }, func() {
					ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6)).Children(func() {
						kit.BadgeWith(patchStatus, kit.BadgeOptions{Tone: kit.BadgeInfo, Size: kit.Small, Pill: true})
						kit.Button("Apply patch", kit.ButtonOptions{Variant: kit.Primary, Size: kit.Small}).
							Disabled(func() bool { return patchStatus.Get() == "Applied" }).
							OnClick(func() {
								patchStatus.Set("Applied")
								ui.Current().AddToast(ui.Toast{Title: "Applied patch to health.go", Type: "success"})
							})
						kit.Button("Reject", kit.ButtonOptions{Variant: kit.Ghost, Size: kit.Small}).
							Disabled(func() bool { return patchStatus.Get() == "Rejected" }).
							OnClick(func() {
								patchStatus.Set("Rejected")
								ui.Current().AddToast(ui.Toast{Title: "Discarded proposed patch"})
							})
					})
				})
			})
			kit.MarkdownView(latestNote, kit.MarkdownOptions{})
			ui.Show(func() bool { return mode.Get() == 1 }, func() {
				galleryKeyedView(latestSnippet.Get, func(cur string) {
					kit.DiffViewer(oldHealthCode, cur, kit.DiffViewerOptions{
						Filename:  "health.go",
						Language:  "go",
						MaxHeight: 190,
					})
				})
			}, func() {
				kit.CodeBlock(latestSnippet, kit.CodeBlockOptions{
					Filename:    "health.go",
					Language:    "go",
					LineNumbers: true,
					NotifyToast: true,
				})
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
	selectedDep := ui.NewSignal("dep-1")

	deployments := ui.NewSignalFunc([]deploymentItem{
		{"dep-1", "prod-us-east", "git checkout a4c91f2", "Healthy", "4m ago"},
		{"dep-2", "prod-eu-west", "git checkout a4c91f2", "Healthy", "5m ago"},
		{"dep-3", "canary", "git checkout 9d20e4b", "Degraded", "12m ago"},
	}, nil)

	logs := ui.NewSignalFunc([]kit.LogEntry{
		{ID: "l-1", Timestamp: "14:20:01", Level: kit.LogInfo, Message: "[prod-us-east] worker pool warmed 12 replicas"},
		{ID: "l-2", Timestamp: "14:20:09", Level: kit.LogDebug, Message: "[prod-eu-west] edge-router refreshed 24 PoP route tables"},
		{ID: "l-3", Timestamp: "14:21:14", Level: kit.LogWarn, Message: "[canary] replica #3 exceeded 180ms p95 budget"},
		{ID: "l-4", Timestamp: "14:22:02", Level: kit.LogError, Message: "[canary] webhook sink returned HTTP 502; retry scheduled in 2s"},
		{ID: "l-5", Timestamp: "14:22:18", Level: kit.LogInfo, Message: "[prod-us-east] retry succeeded; delivery queue drained"},
	}, nil)
	logSeq := 5

	envForID := func(id string) string {
		for _, d := range deployments.Peek() {
			if d.ID == id {
				return d.Env
			}
		}
		return "prod-us-east"
	}

	filterLogsFor := func(depID string, all []kit.LogEntry) []kit.LogEntry {
		env := envForID(depID)
		var out []kit.LogEntry
		for _, entry := range all {
			if strings.Contains(entry.Message, "["+env+"]") {
				out = append(out, entry)
			}
		}
		if len(out) == 0 {
			return all
		}
		return out
	}

	visibleLogs := ui.NewSignalFunc(filterLogsFor(selectedDep.Peek(), logs.Peek()), nil)
	syncVisibleLogs := func() {
		visibleLogs.Set(filterLogsFor(selectedDep.Peek(), logs.Peek()))
	}

	setDeploymentStatus := func(id, status, logMsg string) {
		list := slices.Clone(deployments.Peek())
		for i := range list {
			if list[i].ID == id {
				list[i].Status = status
				break
			}
		}
		deployments.Set(list)
		logSeq++
		curLogs := slices.Clone(logs.Peek())
		curLogs = append(curLogs, kit.LogEntry{
			ID:        fmt.Sprintf("l-%d", logSeq),
			Timestamp: fmt.Sprintf("14:23:%02d", logSeq%60),
			Level:     kit.LogWarn,
			Message:   "[" + envForID(id) + "] " + logMsg,
		})
		logs.Set(curLogs)
		syncVisibleLogs()
	}

	envConfigs := map[string][2]string{
		"dep-1": {
			"replicas: 12\ntimeout_ms: 250\ncache_control: \"public, max-age=30\"",
			"replicas: 16\ntimeout_ms: 150\ncache_control: \"no-store\"",
		},
		"dep-2": {
			"replicas: 8\ntimeout_ms: 220\nregion: \"eu-west-1\"",
			"replicas: 10\ntimeout_ms: 160\nregion: \"eu-west-1\"",
		},
		"dep-3": {
			"canary_weight: 5\nstrict_tls: true",
			"canary_weight: 25\nstrict_tls: true",
		},
	}

	blockFrame(func() {
		blockHeaderBar("Deployments & stream", "Select an environment to filter logs/config diffs and manage rollbacks", func() {
			kit.Button("Emit log event", kit.ButtonOptions{
				Variant: kit.Secondary,
				Size:    kit.Small,
				Override: kit.Override{
					Leading: func() { ui.Icon(lucide.Terminal()).BaseStyle(s.Size(13)).AccessHidden(true) },
				},
			}).OnClick(func() {
				logSeq++
				env := envForID(selectedDep.Peek())
				cur := slices.Clone(logs.Peek())
				cur = append(cur, kit.LogEntry{
					ID:        fmt.Sprintf("l-%d", logSeq),
					Timestamp: fmt.Sprintf("14:23:%02d", logSeq%60),
					Level:     kit.LogInfo,
					Message:   fmt.Sprintf("[%s] health probe #0%d passed (28 ms)", env, logSeq),
				})
				logs.Set(cur)
				syncVisibleLogs()
			})
		})

		depIDs := ui.NewMemoFunc(func() []string {
			rows := deployments.Get()
			out := make([]string, len(rows))
			for i, d := range rows {
				out[i] = d.ID
			}
			return out
		}, slices.Equal[[]string])
		ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(8)).Children(func() {
			galleryIDList(depIDs, func(id string) {
				var initial deploymentItem
				for _, d := range deployments.Peek() {
					if d.ID == id {
						initial = d
						break
					}
				}
				live := func() deploymentItem {
					for _, it := range deployments.Get() {
						if it.ID == id {
							return it
						}
					}
					return initial
				}
				isSel := func() bool { return selectedDep.Get() == id }
				ui.ButtonBase().Role(ui.RoleRadio).Label("Inspect "+initial.Env).Checked(isSel).
					BaseStyle(s.Width(s.Fill), s.Padding(10, 12), s.Radius(12), s.BorderWidth(1), s.Cursor(s.CursorPointer)).
					Style(s.Dynamic(func() s.Attr {
						t := tokens()
						if isSel() {
							return s.Of(s.Background(t.SurfaceMuted), s.BorderColor(t.Foreground))
						}
						return s.Of(s.Background(t.SurfaceMuted), s.BorderColor(t.BorderSubtle), s.Hover(s.BorderColor(t.BorderStrong)))
					})).
					OnClick(func() {
						selectedDep.Set(id)
						syncVisibleLogs()
					}).
					Children(func() {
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
								ui.Show(func() bool { return live().Status == "Rolled back" }, func() {
									kit.Button("Redeploy", kit.ButtonOptions{Variant: kit.Secondary, Size: kit.Small}).OnClick(func() {
										setDeploymentStatus(id, "Healthy", "redeployed release to "+initial.Env)
										win.AddToast(ui.Toast{Title: "Redeployed " + initial.Env, Type: "success"})
									})
								}, func() {
									kit.ConfirmMorph("Rollback", func(_ context.Context) error {
										win.Post(func() {
											setDeploymentStatus(id, "Rolled back", "manual rollback executed")
											win.AddToast(ui.Toast{Title: "Rolled back deployment " + initial.Env})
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
						})
					})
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
			kit.LogViewer(visibleLogs, kit.LogViewerOptions{
				Label:     "Runtime log viewer",
				MaxHeight: 220,
			})
		}, func() {
			galleryKeyedView(selectedDep.Get, func(depID string) {
				cfg, ok := envConfigs[depID]
				if !ok {
					cfg = envConfigs["dep-1"]
				}
				kit.DiffViewer(cfg[0], cfg[1], kit.DiffViewerOptions{
					Filename:  envForID(depID) + ".yaml",
					Language:  "yaml",
					MaxHeight: 220,
				})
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
	revealedKeyID := ui.NewSignal("")
	freshSecretBanner := ui.NewSignal("")
	deliveries := ui.NewSignalFunc([]string{
		"200 OK · 41 ms · billing.invoice.paid -> https://hooks.acme.dev/billing",
	}, nil)

	revokeKey := func(id, name string) {
		list := slices.DeleteFunc(slices.Clone(keys.Peek()), func(k apiKeyItem) bool { return k.ID == id })
		keys.Set(list)
		ui.Current().AddToast(ui.Toast{Title: "Revoked API key " + name})
	}

	rotateKey := func(id string) {
		keySeq++
		suffix := fmt.Sprintf("%04x", 0x4b00+keySeq*41)
		list := slices.Clone(keys.Peek())
		for i := range list {
			if list[i].ID == id {
				list[i].Masked = "mgo_live_••••" + suffix
				list[i].Full = "mgo_live_rotated_" + suffix
				list[i].LastUsed = "Rotated just now"
				freshSecretBanner.Set(list[i].Full)
				break
			}
		}
		keys.Set(list)
		ui.Current().AddToast(ui.Toast{Title: "Rotated key secret", Type: "success"})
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

		galleryKeyedView(freshSecretBanner.Get, func(sec string) {
			if sec == "" {
				return
			}
			kit.Alert("One-time key secret generated", kit.NoticeOptions{
				Tone:        kit.InfoTone,
				Description: "Copy " + sec + " now; full secret is hidden on reload.",
				OnDismiss:   func() { freshSecretBanner.Set("") },
			})
		})

		ui.Show(func() bool { return len(keys.Get()) == 0 }, func() {
			kit.EmptyState("No active API keys", kit.NoticeOptions{
				Description: "Create a scoped API key to authenticate CI workers or telemetry collectors.",
				Override: kit.Override{Trailing: func() {
					kit.Button("Create key", kit.ButtonOptions{Variant: kit.Primary, Size: kit.Small}).OnClick(func() { createOpen.Set(true) })
				}},
			})
		}, func() {
			keyIDs := ui.NewMemoFunc(func() []string {
				rows := keysMemo.Get()
				out := make([]string, len(rows))
				for i, k := range rows {
					out[i] = k.ID
				}
				return out
			}, slices.Equal[[]string])
			ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(8)).Children(func() {
				galleryIDList(keyIDs, func(keyID string) {
					var k apiKeyItem
					for _, item := range keysMemo.Peek() {
						if item.ID == keyID {
							k = item
							break
						}
					}
					kit.SurfaceMuted(func() {
						ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill), s.Wrap(true), s.Gap(10)).Children(func() {
							ui.Column().BaseStyle(s.Gap(3), s.Grow(1), s.MinWidth(180)).Children(func() {
								ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Wrap(true)).Children(func() {
									ui.Text(k.Name).BaseStyle(s.FontSize(kit.TypeScale.SM), s.FontWeight(kit.TypeScale.LabelWeight)).
										Style(s.TextColor(func() s.Color { return tokens().Foreground }))
									kit.BadgeWith(k.Scopes, kit.BadgeOptions{Tone: kit.BadgeNeutral, Size: kit.Small, Pill: true})
								})
								ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8)).Children(func() {
									ui.Text(func() string {
										if revealedKeyID.Get() == k.ID {
											return k.Full
										}
										return k.Masked
									}).BaseStyle(s.Font("monospace"), s.FontSize(12)).
										Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
									ui.Text("Last used "+k.LastUsed).BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontFeatures("tnum")).
										Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
								})
							})

							ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6), s.NoShrink(true)).Children(func() {
								kit.Button(func() string {
									if revealedKeyID.Get() == k.ID {
										return "Hide"
									}
									return "Reveal"
								}, kit.ButtonOptions{Variant: kit.Ghost, Size: kit.Small}).OnClick(func() {
									if revealedKeyID.Peek() == k.ID {
										revealedKeyID.Set("")
										return
									}
									revealedKeyID.Set(k.ID)
								})
								kit.Button("Rotate", kit.ButtonOptions{Variant: kit.Ghost, Size: kit.Small}).OnClick(func() { rotateKey(k.ID) })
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
						ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8)).Children(func() {
							kit.Button("Test", kit.ButtonOptions{Variant: kit.Secondary, Size: kit.Small}).
								Label("Test " + h.Name).
								Disabled(func() bool { return !h.Sig.Get() }).
								OnClick(func() {
									entry := fmt.Sprintf("200 OK · %s · ping -> %s", h.Lat, h.URL)
									deliveries.Set(append([]string{entry}, deliveries.Peek()...))
									ui.Current().AddToast(ui.Toast{Title: "Delivered test event to " + h.Name, Type: "success"})
								})
							kit.Switch(h.Sig, "Enabled", kit.CheckOptions{
								Override: kit.Override{Style: []s.Attr{}},
							}).Label("Enable " + h.Name)
						})
					})
				}, s.Width(s.Fill), s.Padding(10, 14), s.Radius(12))
			}
		})

		kit.SurfaceMuted(func() {
			ui.Text("Recent webhook deliveries").BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontWeight(kit.TypeScale.LabelWeight)).
				Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
			for i := range 3 {
				idx := i
				ui.Show(func() bool { return idx < len(deliveries.Get()) }, func() {
					ui.Text(func() string {
						list := deliveries.Get()
						if idx < len(list) {
							return list[idx]
						}
						return ""
					}).BaseStyle(s.Font("monospace"), s.FontSize(11), s.SingleLine(true)).
						Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
				})
			}
		}, s.Width(s.Fill), s.Padding(10, 14), s.Gap(4), s.Radius(10))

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
						freshSecretBanner.Set("mgo_live_generated_" + suffix)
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
	mtlsEnforced := ui.NewSignal(true)
	rbacAudit := ui.NewSignal(true)

	nodes := ui.NewSignalFunc([]clusterNodeRow{
		{"n-1", "api-prod-01", "us-east-1", "Gateway", 42, "11.2 / 32 GB", "Healthy"},
		{"n-2", "api-prod-02", "us-east-1", "Gateway", 38, "10.4 / 32 GB", "Healthy"},
		{"n-3", "infer-gpu-04", "eu-west-1", "Inference", 86, "54.8 / 64 GB", "Busy"},
		{"n-4", "pg-primary", "us-east-1", "Database", 51, "24.0 / 64 GB", "Healthy"},
		{"n-5", "redis-edge-02", "ap-northeast-1", "Cache", 24, "6.1 / 16 GB", "Healthy"},
	}, nil)

	selectedNode := func() clusterNodeRow {
		id := selectedID.Get()
		list := nodes.Get()
		for _, n := range list {
			if n.ID == id {
				return n
			}
		}
		if len(list) > 0 {
			return list[0]
		}
		return clusterNodeRow{}
	}

	toggleDrain := func(id string) {
		list := slices.Clone(nodes.Peek())
		for i := range list {
			if list[i].ID == id {
				if list[i].Status == "Draining" {
					list[i].Status = "Healthy"
					ui.Current().AddToast(ui.Toast{Title: "Uncordoned " + list[i].Name, Type: "success"})
				} else {
					list[i].Status = "Draining"
					ui.Current().AddToast(ui.Toast{Title: "Draining " + list[i].Name})
				}
				break
			}
		}
		nodes.Set(list)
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
						kit.BadgeWith(func() string {
							healthy := 0
							for _, n := range nodes.Get() {
								if n.Status == "Healthy" {
									healthy++
								}
							}
							return fmt.Sprintf("%d/%d healthy", healthy, len(nodes.Get()))
						}, kit.BadgeOptions{Tone: kit.BadgeNeutral, Size: kit.Small, Pill: true})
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
					ui.Show(func() bool { return nav.Get() == "Nodes" }, func() {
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
									{Title: "Status", Width: 84, Align: s.End},
								}
								nodeIDs := ui.NewMemoFunc(func() []string {
									rows := nodes.Get()
									out := make([]string, len(rows))
									for i, n := range rows {
										out[i] = n.ID
									}
									return out
								}, slices.Equal[[]string])
								tbl := galleryIDTable(nodeIDs, cols, func(nodeID string, col int) {
									var n clusterNodeRow
									for _, row := range nodes.Peek() {
										if row.ID == nodeID {
											n = row
											break
										}
									}
									liveStatus := func() string {
										for _, row := range nodes.Get() {
											if row.ID == nodeID {
												return row.Status
											}
										}
										return n.Status
									}
									switch col {
									case 0:
										ui.Text(n.Name).BaseStyle(s.FontSize(kit.TypeScale.SM), s.FontWeight(kit.TypeScale.LabelWeight), s.SingleLine(true)).
											Style(s.TextColor(func() s.Color { return tokens().Foreground }))
									case 1:
										ui.Text(n.Region).BaseStyle(s.FontSize(kit.TypeScale.XS), s.SingleLine(true)).
											Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
									case 2:
										galleryKeyedView(liveStatus, func(st string) {
											tone := kit.BadgeSuccess
											if st == "Busy" || st == "Draining" {
												tone = kit.BadgeWarning
											}
											kit.BadgeWith(st, kit.BadgeOptions{Tone: tone, Size: kit.Small, Pill: true})
										})
									}
								}, kit.TableOptions{
									Label:      "Cluster nodes",
									RowHeight:  42,
									Borderless: true,
									Style:      []s.Attr{s.Width(s.Fill), s.Height(s.Fill)},
								})
								tbl.Select(selectedID)
							}, func() {
								kit.ScrollArea(kit.ScrollAreaOptions{
									Label:     "Node inspector",
									FadeEdges: true,
									FadeColor: s.Palette.Background,
									Style:     []s.Attr{s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0)},
								}, func() {
									ui.Column().BaseStyle(s.Width(s.Fill), s.Padding(16), s.Gap(12), s.MinWidth(0)).Children(func() {
										ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill)).Children(func() {
											ui.Text("Inspector").BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontWeight(kit.TypeScale.LabelWeight)).
												Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
											ui.Text(func() string { return selectedNode().Status }).BaseStyle(s.FontSize(11)).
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

										kit.Button(func() string {
											if selectedNode().Status == "Draining" {
												return "Uncordon node"
											}
											return "Drain node"
										}, kit.ButtonOptions{
											Variant:  kit.Secondary,
											Size:     kit.Small,
											Override: kit.Override{Style: []s.Attr{s.Width(s.Fill)}},
										}).OnClick(func() {
											toggleDrain(selectedNode().ID)
										})
									})
								})
							})
						})
					})

					ui.Show(func() bool { return nav.Get() == "Overview" }, func() {
						kit.ScrollArea(kit.ScrollAreaOptions{FadeEdges: true, FadeColor: s.Palette.Background, Style: []s.Attr{s.Grow(1), s.Width(s.Fill), s.MinHeight(0)}}, func() {
							ui.Column().BaseStyle(s.Width(s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
								galleryStatStrip([]galleryStatItem{
									{Label: "Total nodes", Value: func() string { return fmt.Sprintf("%d", len(nodes.Get())) }, Caption: "Across 3 regions", Basis: 130},
									{Label: "Fleet CPU", Value: func() string { return "48.2%" }, Caption: "160 vCPU allocated", Basis: 130},
									{Label: "Active pods", Value: func() string { return "128" }, Caption: "99.98% ready", Basis: 130},
								})
								kit.PropertyList(func() {
									kit.KeyValue("Control plane", "v1.31.2 · Healthy", kit.Override{})
									kit.Separator()
									kit.KeyValue("Ingress gateway", "32 PoPs active", kit.Override{})
									kit.Separator()
									kit.KeyValue("Last autoscaler cycle", "14 seconds ago", kit.Override{})
								})
							})
						})
					})

					ui.Show(func() bool { return nav.Get() == "Metrics" }, func() {
						kit.ScrollArea(kit.ScrollAreaOptions{FadeEdges: true, FadeColor: s.Palette.Background, Style: []s.Attr{s.Grow(1), s.Width(s.Fill), s.MinHeight(0)}}, func() {
							ui.Column().BaseStyle(s.Width(s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
								kit.LineChart([]kit.LinePoint{
									{Label: "10m", AxisLabel: "10m", Values: map[string]float64{"cpu": 41, "mem": 62}},
									{Label: "8m", AxisLabel: "8m", Values: map[string]float64{"cpu": 44, "mem": 63}},
									{Label: "6m", AxisLabel: "6m", Values: map[string]float64{"cpu": 53, "mem": 65}},
									{Label: "4m", AxisLabel: "4m", Values: map[string]float64{"cpu": 49, "mem": 64}},
									{Label: "2m", AxisLabel: "2m", Values: map[string]float64{"cpu": 46, "mem": 64}},
									{Label: "Now", AxisLabel: "Now", Values: map[string]float64{"cpu": 48, "mem": 65}},
								}, []kit.LineSeries{
									{Key: "cpu", Label: "Cluster CPU (%)"},
									{Key: "mem", Label: "Memory (%)", Dashed: true},
								}, kit.LineChartOptions{Title: "Cluster utilization", Unit: "%", Height: 220})
							})
						})
					})

					ui.Show(func() bool { return nav.Get() == "Security" }, func() {
						kit.ScrollArea(kit.ScrollAreaOptions{FadeEdges: true, FadeColor: s.Palette.Background, Style: []s.Attr{s.Grow(1), s.Width(s.Fill), s.MinHeight(0)}}, func() {
							ui.Column().BaseStyle(s.Width(s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
								kit.SettingsSection("Cluster security controls", kit.CardOptions{Description: "Mesh encryption and workload admission policies"}, func() {
									kit.Switch(mtlsEnforced, "Enforce strict mTLS between all cluster pods", kit.CheckOptions{})
									kit.Separator()
									kit.Switch(rbacAudit, "Stream Kubernetes RBAC audit logs to collector", kit.CheckOptions{})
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
	views := []string{"Workspace ready", "Recent deployments", "Audit stream", "Shortcut map"}
	histIdx := ui.NewSignal(0)
	unreadOnly := ui.NewSignal(false)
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

	filteredNotifs := ui.NewMemoFunc(func() []kit.NotificationItem {
		all := notifications.Get()
		if !unreadOnly.Get() {
			return all
		}
		var out []kit.NotificationItem
		for _, it := range all {
			if !it.Read {
				out = append(out, it)
			}
		}
		return out
	}, nil)

	blockFrame(func() {
		ui.Box().BaseStyle(s.Width(s.Fill), s.Radius(12), s.BorderWidth(1), s.Overflow(s.Clip)).
			Style(s.Dynamic(func() s.Attr { return s.BorderColor(tokens().Border) })).
			Children(func() {
				kit.Toolbar("Desktop command toolbar", func() {
					ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(4)).Children(func() {
						kit.Button("Back", kit.ButtonOptions{
							Variant: kit.Secondary,
							Size:    kit.Small,
							Override: kit.Override{
								Content: kit.Slot{Render: func() ui.Element {
									return ui.Icon(lucide.ChevronLeft()).BaseStyle(s.Size(14)).AccessHidden(true)
								}},
							},
						}).Disabled(func() bool { return histIdx.Get() <= 0 }).OnClick(func() {
							if idx := histIdx.Peek(); idx > 0 {
								histIdx.Set(idx - 1)
							}
						})
						kit.Button("Forward", kit.ButtonOptions{
							Variant: kit.Secondary,
							Size:    kit.Small,
							Override: kit.Override{
								Content: kit.Slot{Render: func() ui.Element {
									return ui.Icon(lucide.ChevronRight()).BaseStyle(s.Size(14)).AccessHidden(true)
								}},
							},
						}).Disabled(func() bool { return histIdx.Get() >= len(views)-1 }).OnClick(func() {
							if idx := histIdx.Peek(); idx < len(views)-1 {
								histIdx.Set(idx + 1)
							}
						})
						kit.ButtonGroup([]kit.ButtonGroupItem{
							{Label: "Next view", Icon: lucide.ArrowRight(), IconOnly: true, OnClick: func() {
								histIdx.Set((histIdx.Peek() + 1) % len(views))
							}},
							{Label: "Sync", Icon: lucide.RefreshCw(), IconOnly: true, OnClick: func() {
								ui.Current().AddToast(ui.Toast{Title: "Synchronized " + views[histIdx.Peek()]})
							}},
						}, kit.ButtonGroupOptions{Label: "History controls", Size: kit.Small})
					})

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

		ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Wrap(true), s.Gap(8), s.Width(s.Fill), s.Align(s.Center)).Children(func() {
			galleryTogglePill(unreadOnly, "Unread only", lucide.BellDot, s.Height(30), s.MinHeight(30))
			kit.Button("Mark all read", kit.ButtonOptions{Variant: kit.Secondary, Size: kit.Small}).
				Disabled(func() bool { return unreadCount() == 0 }).
				OnClick(func() {
					cur := slices.Clone(notifications.Peek())
					for i := range cur {
						cur[i].Read = true
					}
					notifications.Set(cur)
				})
			kit.Button("Clear read", kit.ButtonOptions{Variant: kit.Ghost, Size: kit.Small}).OnClick(func() {
				cur := slices.DeleteFunc(slices.Clone(notifications.Peek()), func(it kit.NotificationItem) bool { return it.Read })
				notifications.Set(cur)
			})
			kit.Button("Info toast", kit.ButtonOptions{Variant: kit.Secondary, Size: kit.Small}).OnClick(func() {
				ui.Current().AddToast(ui.Toast{Title: "Indexing workspace symbols", Description: "Background worker active", Type: "info"})
			})
			kit.Button("Success toast", kit.ButtonOptions{Variant: kit.Secondary, Size: kit.Small}).OnClick(func() {
				ui.Current().AddToast(ui.Toast{Title: "Artifact signed and cached", Type: "success"})
			})
			kit.Button("Warning toast", kit.ButtonOptions{Variant: kit.Secondary, Size: kit.Small}).OnClick(func() {
				ui.Current().AddToast(ui.Toast{Title: "Cache reached 85% capacity", Type: "warning"})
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

		filteredNotifIDs := ui.NewMemoFunc(func() []string {
			rows := filteredNotifs.Get()
			out := make([]string, len(rows))
			for i, it := range rows {
				out[i] = it.ID
			}
			return out
		}, slices.Equal[[]string])
		ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(6)).Children(func() {
			galleryIDList(filteredNotifIDs, func(notifID string) {
				var initial kit.NotificationItem
				for _, it := range filteredNotifs.Peek() {
					if it.ID == notifID {
						initial = it
						break
					}
				}
				kit.SurfaceMuted(func() {
					ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill), s.Gap(8)).Children(func() {
						ui.Text(initial.Title).BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontWeight(kit.TypeScale.LabelWeight)).
							Style(s.TextColor(func() s.Color { return tokens().Foreground }))
						ui.Text(initial.Time).BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontFeatures("tnum")).
							Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
					})
				}, s.Padding(8, 10), s.Radius(8))
			})
		})

		kit.PropertyList(func() {
			kit.KeyValue("History route", func() string { return fmt.Sprintf("%s (%d/%d)", views[histIdx.Get()], histIdx.Get()+1, len(views)) }, kit.Override{})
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
