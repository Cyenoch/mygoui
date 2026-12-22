package gallery

import (
	"context"
	"encoding/json"
	"fmt"
	"iter"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygostack/ai"
	kit "github.com/Cyenoch/mygoui/uiarc"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type copilotPatchInput struct {
	Filename string `json:"filename"`
	Note     string `json:"note"`
	Snippet  string `json:"snippet"`
}

func (copilotPatchInput) ToolMetadata() (string, string) {
	return "propose_patch", "Propose a bounded Go source patch for operator approval."
}

func (copilotPatchInput) ToolSchema() json.RawMessage {
	return json.RawMessage(`{"type":"object","properties":{"filename":{"type":"string"},"note":{"type":"string"},"snippet":{"type":"string"}},"required":["filename","snippet"],"additionalProperties":false}`)
}

type copilotPatchOutput struct {
	Filename string `json:"filename"`
	Applied  bool   `json:"applied"`
}

const (
	copilotBaseHealthCode = `func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
}`
	copilotInitialHealthCode = `func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
}`
	copilotCandidatePatchCode = `func healthHandler(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 50*time.Millisecond)
	defer cancel()
	w.Header().Set("Cache-Control", "no-store")
	if err := probePool(ctx); err != nil {
		http.Error(w, "degraded", http.StatusServiceUnavailable)
		return
	}
	w.WriteHeader(http.StatusOK)
}`
	copilotTestSnippetCode = `func TestPoolTimeout(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	if err := probePool(ctx); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}`
)

func buildCopilotSSEChunks(req ai.Request, delay time.Duration) []gallerySSEChunk {
	var chunks []gallerySSEChunk
	push := func(seq int, ev ai.Event, d time.Duration) {
		chunks = append(chunks, gallerySSEChunk{
			raw:   encodeGallerySSEEvent(fmt.Sprintf("cp-%d-%d", req.Step, seq), ev),
			delay: d,
		})
	}

	var lastMsg ai.Message
	if len(req.Messages) > 0 {
		lastMsg = req.Messages[len(req.Messages)-1]
	}

	if req.Step >= 2 {
		denied := false
		for _, p := range lastMsg.Parts {
			if p.Kind == ai.PartToolResult && p.ToolName == "propose_patch" && p.Outcome == ai.OutcomeDenied {
				denied = true
			}
		}
		push(1, ai.RunStart(req.RunID, ""), 0)
		if denied {
			push(2, ai.TextDelta("Discarded proposed patch; keeping current health.go handler unchanged."), delay)
		} else {
			push(2, ai.TextDelta("Applied bounded 50ms probe timeout and explicit Cache-Control: no-store guard to health.go."), delay)
		}
		push(3, ai.RunFinish(ai.FinishStop, ai.Usage{InputTokens: 42, OutputTokens: 24, TotalTokens: 66}), 0)
		chunks = append(chunks, gallerySSEChunk{raw: []byte("data: [DONE]\n\n")})
		return chunks
	}

	curMode, _ := req.Params["mode"].(string)
	if curMode == "" {
		curMode = "Ask"
	}
	modelName := req.Model
	if modelName == "" {
		modelName = "Hydrogen 4"
	}
	prompt := strings.TrimSpace(lastMsg.Text())

	push(1, ai.RunStart(req.RunID, ""), 0)
	switch curMode {
	case "Patch":
		argsRaw, _ := json.Marshal(copilotPatchInput{
			Filename: "health.go",
			Note:     "**Patch proposal:** Added bounded 50ms request timeout and explicit `Cache-Control: no-store` guard.",
			Snippet:  copilotCandidatePatchCode,
		})
		push(2, ai.ReasoningDelta("1. Parsed healthHandler AST.\n2. Bounded probePool call with 50ms context deadline.\n3. Staging propose_patch for operator approval."), 0)
		push(3, ai.ReasoningDone("sig-patch", false), 0)
		push(4, ai.TextDelta(fmt.Sprintf("[%s · Patch] Staged a candidate diff for %q on health.go — approve below to apply.", modelName, prompt)), delay)
		callID := "patch-" + req.RunID
		push(5, ai.ToolCallStart(callID, "propose_patch"), delay)
		push(6, ai.ToolCallDone(callID, argsRaw), 0)
		push(7, ai.RunFinish(ai.FinishToolCalls, ai.Usage{InputTokens: 36, OutputTokens: 48, ReasoningTokens: 20, TotalTokens: 104}), 0)
	case "Review":
		push(2, ai.ReasoningDelta("Auditing lock scope, context cancellation propagation, and HTTP 503 fallback path."), 0)
		push(3, ai.ReasoningDone("sig-review", false), 0)
		push(4, ai.TextDelta(fmt.Sprintf("[%s · Review] Checked %q: 0 concurrency hazards found; verify error propagation on upstream timeouts.", modelName, prompt)), delay)
		push(5, ai.RunFinish(ai.FinishStop, ai.Usage{InputTokens: 30, OutputTokens: 32, ReasoningTokens: 14, TotalTokens: 76}), 0)
	default:
		reply := fmt.Sprintf("[%s · Ask] Analyzed %q: suggested guarding the worker pool with a bounded context timeout.", modelName, prompt)
		if strings.Contains(strings.ToLower(prompt), "test") {
			reply = fmt.Sprintf("[%s · Ask] Generated a deterministic Go test covering nominal and timeout paths.", modelName)
		} else if strings.Contains(strings.ToLower(prompt), "diff") {
			reply = fmt.Sprintf("[%s · Ask] Summarized 2 modified files: reduced lock contention in scheduler.go and eliminated a redundant slice copy.", modelName)
		}
		push(2, ai.ReasoningDelta("Correlating 14:20 rollout diff against edge-router connection pool metrics."), 0)
		push(3, ai.ReasoningDone("sig-ask", false), 0)
		push(4, ai.TextDelta(reply), delay)
		push(5, ai.RunFinish(ai.FinishStop, ai.Usage{InputTokens: 28, OutputTokens: 34, ReasoningTokens: 12, TotalTokens: 74}), 0)
	}
	chunks = append(chunks, gallerySSEChunk{raw: []byte("data: [DONE]\n\n")})
	return chunks
}

func renderAICopilotBlock() {
	tokens := kit.CurrentTokens()
	win := ui.Current()
	streamMode := captureGalleryStreamMode()
	var closed atomic.Bool
	ui.OnCleanup(func() { closed.Store(true) })

	model := ui.NewSignal("Hydrogen 4")
	mode := ui.NewSignal(0) // 0=Ask, 1=Patch, 2=Review
	appliedSnippet := ui.NewSignal(copilotInitialHealthCode)
	latestNote := ui.NewSignal("**Diagnosis:** Edge cache misses jumped after the 14:20 deploy because `/health` responses lacked explicit `Cache-Control` headers.")

	patchTool := ai.DefineTool(ai.ToolSpec[copilotPatchInput, copilotPatchOutput]{
		Approval: ai.RequireApproval,
		Execute: func(_ context.Context, in copilotPatchInput) (copilotPatchOutput, error) {
			win.Post(func() {
				if closed.Load() {
					return
				}
				if in.Snippet != "" {
					appliedSnippet.Set(in.Snippet)
				}
				if in.Note != "" {
					latestNote.Set(in.Note)
				}
			})
			return copilotPatchOutput{Filename: in.Filename, Applied: true}, nil
		},
	})

	transport := ai.TransportFunc(func(ctx context.Context, req ai.Request) iter.Seq2[ai.Event, error] {
		return streamGallerySSE(ctx, buildCopilotSSEChunks(req, streamMode.stepDelay))
	})

	modeNames := []string{"Ask", "Patch", "Review"}
	chat := ai.UseChat(transport, ai.SessionOptions{
		ThreadID: "copilot-health",
		Model:    model.Peek(),
		Params:   map[string]any{"mode": modeNames[0]},
		Tools:    []ai.Tool{patchTool},
		Clock:    ai.ContextClock(win),
		InitialMessages: []ai.Message{
			{
				ID:    "c-1",
				Rev:   1,
				Role:  ai.RoleUser,
				Parts: []ai.Part{ai.TextPart("Why did p95 latency rise on api-prod after the 14:20 rollout?")},
			},
			{
				ID:    "c-2",
				Rev:   1,
				Role:  ai.RoleAssistant,
				Model: "Hydrogen 4",
				Parts: []ai.Part{
					ai.ReasoningPart("1. Inspected edge-router cache-control rules.\n2. Correlated 14:20 deploy diff with connection pool saturation.\n3. Synthesized 50ms context timeout + no-store header."),
					ai.TextPart("P95 climbed from 38 ms to 94 ms after health-check probes bypassed edge pooling. Adding Cache-Control: no-store isolates probe traffic and restores steady worker reuse."),
				},
				Usage: ai.Usage{InputTokens: 18, OutputTokens: 32, ReasoningTokens: 16, TotalTokens: 66},
			},
		},
	})

	ui.Watch(model.Get, func(m, _ string) {
		chat.Session().SetModel(m)
	})
	ui.Watch(mode.Get, func(idx, _ int) {
		chat.Session().SetParam("mode", modeNames[max(0, min(len(modeNames)-1, idx))])
	})

	pendingPatch := func() (ai.ApprovalRequest, copilotPatchInput, bool) {
		for _, req := range chat.PendingApprovals().Get() {
			if req.ToolName == "propose_patch" {
				var in copilotPatchInput
				_ = json.Unmarshal(req.Args, &in)
				return req, in, true
			}
		}
		return ai.ApprovalRequest{}, copilotPatchInput{}, false
	}

	peekPendingPatch := func() (ai.ApprovalRequest, bool) {
		for _, req := range chat.PendingApprovals().Peek() {
			if req.ToolName == "propose_patch" {
				return req, true
			}
		}
		return ai.ApprovalRequest{}, false
	}

	lastPatchOutcome := func() ai.ToolOutcome {
		msgs := chat.Committed()
		for i := len(msgs) - 1; i >= 0; i-- {
			for j := len(msgs[i].Parts) - 1; j >= 0; j-- {
				p := msgs[i].Parts[j]
				if p.Kind == ai.PartToolCall && p.ToolName == "propose_patch" {
					return p.Outcome
				}
			}
		}
		return ai.OutcomePending
	}

	approvePending := func(notify bool) {
		req, ok := peekPendingPatch()
		if !ok {
			return
		}
		if err := chat.ApproveTool(req.CallID); err == nil {
			streamMode.settle(chat.Session())
			if notify {
				win.AddToast(ui.Toast{Title: "Applied patch to health.go", Type: "success"})
			}
		}
	}

	denyPending := func(notify bool) {
		req, ok := peekPendingPatch()
		if !ok {
			return
		}
		if err := chat.DenyTool(req.CallID, "Discarded proposed patch"); err == nil {
			latestNote.Set("**Patch discarded:** Retained current `health.go` handler without timeout changes.")
			streamMode.settle(chat.Session())
			if notify {
				win.AddToast(ui.Toast{Title: "Discarded proposed patch"})
			}
		}
	}

	sendPrompt := func(prompt string) {
		trimmed := strings.TrimSpace(prompt)
		if trimmed == "" {
			return
		}
		if chat.PeekStatus().CanStop() {
			chat.Stop()
		}
		curMode := modeNames[max(0, min(len(modeNames)-1, mode.Peek()))]
		chat.Session().SetModel(model.Peek())
		chat.Session().SetParam("mode", curMode)

		switch curMode {
		case "Patch":
			latestNote.Set("**Patch proposal:** Staged bounded 50ms request timeout and `Cache-Control: no-store` guard — awaiting approval.")
		case "Review":
			latestNote.Set("**Review findings:** Zero blocking issues in handler path; recommend asserting `503` fallback under timeout.")
		default:
			lower := strings.ToLower(trimmed)
			if strings.Contains(lower, "test") {
				latestNote.Set("**Test note:** Added `TestPoolTimeout` using deterministic clock advancement.")
				appliedSnippet.Set(copilotTestSnippetCode)
			} else if strings.Contains(lower, "diff") {
				latestNote.Set("**Diff summary:** `-24 / +11` lines across `scheduler.go` and `pool_test.go`. Zero API changes.")
			}
		}
		if err := chat.Send(trimmed); err == nil {
			streamMode.settle(chat.Session())
		}
	}

	showDiffSection := func() bool {
		_, _, hasPending := pendingPatch()
		return mode.Get() == 1 || hasPending
	}

	diffBadgeLabel := func() string {
		if _, _, ok := pendingPatch(); ok {
			return "Needs approval"
		}
		switch lastPatchOutcome() {
		case ai.OutcomeOK:
			return "Applied"
		case ai.OutcomeDenied:
			return "Rejected"
		default:
			return "Ready"
		}
	}

	activeDiffSnippet := func() string {
		if _, in, ok := pendingPatch(); ok && in.Snippet != "" {
			return in.Snippet
		}
		if mode.Get() == 1 && lastPatchOutcome() == ai.OutcomePending {
			return copilotCandidatePatchCode
		}
		return appliedSnippet.Get()
	}

	blockFrame(func() {
		blockHeaderBar("AI Copilot", "Model-aware assistant thread with prompt chips, tool approval gates, and code context", func() {
			kit.Select(model, []string{"Hydrogen 4", "Neon 4", "Flash Lite"}, kit.SelectOptions{
				Label:   "Copilot model",
				Trigger: kit.Override{Style: []s.Attr{s.MinWidth(136)}},
			})
			blockSegmentedControl(mode, "Copilot mode", "Ask", "Patch", "Review")
			kit.Button("Clear chat", kit.ButtonOptions{Variant: kit.Ghost, Size: kit.Small}).OnClick(func() {
				chat.Clear()
				win.AddToast(ui.Toast{Title: "Cleared Copilot conversation"})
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
		})

		kit.AIChatThread(chat, kit.AIChatOptions{
			Label:           "Copilot chat thread",
			AssistantAuthor: "Copilot",
			Placeholder:     "Ask about logs, traces, or code...",
			Height:          268,
			OnSend:          sendPrompt,
			OnApprove: func(_ ai.ApprovalRequest) {
				streamMode.settle(chat.Session())
				win.AddToast(ui.Toast{Title: "Applied patch to health.go", Type: "success"})
			},
			OnDeny: func(_ ai.ApprovalRequest) {
				latestNote.Set("**Patch discarded:** Retained current `health.go` handler without timeout changes.")
				streamMode.settle(chat.Session())
				win.AddToast(ui.Toast{Title: "Discarded proposed patch"})
			},
		})

		kit.SurfaceMuted(func() {
			ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill), s.Wrap(true), s.Gap(8)).Children(func() {
				ui.Text("Context artifact · health.go").BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontWeight(kit.TypeScale.LabelWeight)).
					Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
				ui.Show(showDiffSection, func() {
					hasPending := func() bool {
						_, _, ok := pendingPatch()
						return ok
					}
					ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6)).Children(func() {
						kit.BadgeWith(diffBadgeLabel, kit.BadgeOptions{Tone: kit.BadgeInfo, Size: kit.Small, Pill: true})
						kit.Button("Apply patch", kit.ButtonOptions{Variant: kit.Primary, Size: kit.Small}).
							Disabled(func() bool { return !hasPending() }).
							OnClick(func() { approvePending(true) })
						kit.Button("Reject", kit.ButtonOptions{Variant: kit.Ghost, Size: kit.Small}).
							Disabled(func() bool { return !hasPending() }).
							OnClick(func() { denyPending(true) })
					})
				})
			})
			kit.MarkdownView(latestNote, kit.MarkdownOptions{})
			ui.Show(showDiffSection, func() {
				galleryKeyedView(activeDiffSnippet, func(cur string) {
					kit.DiffViewer(copilotBaseHealthCode, cur, kit.DiffViewerOptions{
						Filename:  "health.go",
						Language:  "go",
						MaxHeight: 190,
					})
				})
			}, func() {
				kit.CodeBlock(appliedSnippet, kit.CodeBlockOptions{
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
					}, func(sidebar *kit.SidebarItems) {
						sidebar.Item("Overview", "Overview", kit.SidebarItemOptions{Icon: lucide.LayoutGrid()})
						sidebar.Item("Nodes", "Nodes", kit.SidebarItemOptions{Icon: lucide.Server()})
						sidebar.Item("Metrics", "Metrics", kit.SidebarItemOptions{Icon: lucide.Activity()})
						sidebar.Item("Security", "Security", kit.SidebarItemOptions{Icon: lucide.ShieldCheck()})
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

func buildPromptStudioSSEChunks(req ai.Request) []gallerySSEChunk {
	temp, _ := req.Params["temperature"].(float64)
	maxTok, _ := req.Params["max_tokens"].(int)
	if maxTok <= 0 {
		maxTok = 1024
	}
	modelName := req.Model
	if modelName == "" {
		modelName = "Hydrogen 4"
	}
	var userText string
	if len(req.Messages) > 0 {
		userText = req.Messages[len(req.Messages)-1].Text()
	}

	segments := []string{
		fmt.Sprintf("[%s · temp=%.1f · max=%d] ", modelName, temp, maxTok),
		fmt.Sprintf("Response for %q: ", userText),
		"Root cause traced to unpooled health probes bypassing the edge cache. ",
		"Immediate mitigation: restore connection reuse, apply Cache-Control: no-store, ",
		"and verify p95 returns below 40ms. ",
		fmt.Sprintf("System rule applied: %s", req.System),
	}

	var chunks []gallerySSEChunk
	chunks = append(chunks, gallerySSEChunk{
		raw: encodeGallerySSEEvent("ps-0", ai.RunStart(req.RunID, "")),
	})
	outTok := 0
	for i, seg := range segments {
		stepTok := max(4, (len(seg)+3)/4)
		if outTok+stepTok > maxTok {
			break
		}
		outTok += stepTok
		d := 18 * time.Millisecond
		if i == 0 {
			d = 0
		}
		chunks = append(chunks,
			gallerySSEChunk{
				raw:   encodeGallerySSEEvent(fmt.Sprintf("ps-t-%d", i+1), ai.TextDelta(seg)),
				delay: d,
			},
			gallerySSEChunk{
				raw: encodeGallerySSEEvent(fmt.Sprintf("ps-u-%d", i+1), ai.UsageEvent(ai.Usage{
					InputTokens:  24,
					OutputTokens: outTok,
					TotalTokens:  24 + outTok,
				})),
			},
		)
	}
	chunks = append(chunks,
		gallerySSEChunk{
			raw: encodeGallerySSEEvent("ps-end", ai.RunFinish(ai.FinishStop, ai.Usage{
				InputTokens:  24,
				OutputTokens: outTok,
				TotalTokens:  24 + outTok,
			})),
		},
		gallerySSEChunk{raw: []byte("data: [DONE]\n\n")},
	)
	return chunks
}

func renderPromptStudioBlock() {
	tokens := kit.CurrentTokens()
	model := ui.NewSignal("Hydrogen 4")
	temperature := ui.NewSignal(0.3)
	maxTokens := ui.NewSignal(1024.0)
	versionTab := ui.NewSignal(1) // 0=v1 (Prod), 1=v2 (Draft), 2=Diff
	prodVer := ui.NewSignal("v1")

	v1System := "You are a concise incident responder. Summarize root cause and mitigation in bullet points."
	v2System := ui.NewSignal("You are a senior reliability engineer. Cite exact latency numbers, identify root cause, and list concrete rollback steps.")
	userPrompt := ui.NewSignal("Draft a {{tone}} postmortem note about {{topic}}.")
	varTopic := ui.NewSignal("checkout p95 spike")
	varTone := ui.NewSignal("calm")

	transport := ai.TransportFunc(func(ctx context.Context, req ai.Request) iter.Seq2[ai.Event, error] {
		return streamGallerySSE(ctx, buildPromptStudioSSEChunks(req))
	})
	chat := ai.UseChat(transport, ai.SessionOptions{
		ThreadID: "prompt-studio",
		Model:    model.Peek(),
		System:   v2System.Peek(),
		Params: map[string]any{
			"temperature": temperature.Peek(),
			"max_tokens":  int(maxTokens.Peek()),
		},
		Clock: ai.ContextClock(ui.Current()),
	})

	interpolatedPrompt := func() string {
		p := strings.ReplaceAll(userPrompt.Get(), "{{topic}}", varTopic.Get())
		return strings.ReplaceAll(p, "{{tone}}", varTone.Get())
	}
	peekInterpolatedPrompt := func() string {
		p := strings.ReplaceAll(userPrompt.Peek(), "{{topic}}", varTopic.Peek())
		return strings.ReplaceAll(p, "{{tone}}", varTone.Peek())
	}

	runPrompt := func() {
		if chat.PeekStatus().CanStop() {
			chat.Stop()
			return
		}
		sys := v1System
		if versionTab.Peek() != 0 {
			sys = v2System.Peek()
		}
		chat.Clear()
		chat.Session().SetModel(model.Peek())
		chat.Session().SetSystem(sys)
		chat.Session().SetParam("temperature", temperature.Peek())
		chat.Session().SetParam("max_tokens", int(maxTokens.Peek()))
		_ = chat.Send(peekInterpolatedPrompt())
	}

	outputText := func() string {
		if live := chat.StreamingText().Get(); live != "" {
			return live
		}
		refs := chat.CommittedRefs().Get()
		for i := len(refs) - 1; i >= 0; i-- {
			if refs[i].Role == ai.RoleAssistant {
				if msg, ok := chat.Message(refs[i].ID); ok && msg.Text() != "" {
					return msg.Text()
				}
			}
		}
		if chat.Status().Busy() {
			return ""
		}
		return "Click Run prompt to stream a simulated response using the interpolated template and model parameters."
	}

	blockFrame(func() {
		blockHeaderBar("Prompt studio", "Tune model parameters, interpolate template variables, diff versions, and stream outputs", func() {
			kit.Select(model, []string{"Hydrogen 4", "Neon 4", "Flash Lite"}, kit.SelectOptions{
				Label:   "Model",
				Trigger: kit.Override{Style: []s.Attr{s.MinWidth(136), s.Height(30), s.MinHeight(30)}},
			})
			blockSegmentedControl(versionTab, "Prompt version", "v1 (Prod)", "v2 (Draft)", "Diff")
		})

		kit.SurfaceMuted(func() {
			ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Wrap(true), s.Gap(16), s.Width(s.Fill), s.Align(s.Center)).Children(func() {
				ui.Column().BaseStyle(s.Grow(1), s.Basis(200), s.MinWidth(160), s.Gap(4)).Children(func() {
					ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Justify(s.SpaceBetween), s.Width(s.Fill)).Children(func() {
						ui.Text("Temperature").BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontWeight(kit.TypeScale.LabelWeight)).
							Style(s.TextColor(func() s.Color { return tokens().Foreground }))
						ui.Text(func() string { return fmt.Sprintf("%.1f", temperature.Get()) }).
							BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontFeatures("tnum")).
							Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
					})
					kit.Slider(temperature, kit.NumberOptions{Label: "Temperature", Min: 0, Max: 1, Step: 0.1})
				})
				ui.Column().BaseStyle(s.Basis(176), s.NoShrink(true), s.Gap(4)).Children(func() {
					ui.Text("Max tokens").BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontWeight(kit.TypeScale.LabelWeight)).
						Style(s.TextColor(func() s.Color { return tokens().Foreground }))
					kit.NumberInput(maxTokens, kit.NumberOptions{Label: "Max tokens", Min: 256, Max: 4096, Step: 256})
				})
				ui.Column().BaseStyle(s.Grow(1), s.Basis(220), s.MinWidth(160), s.Gap(4)).Children(func() {
					ui.Text("Variables").BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontWeight(kit.TypeScale.LabelWeight)).
						Style(s.TextColor(func() s.Color { return tokens().Foreground }))
					ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Gap(8), s.Width(s.Fill)).Children(func() {
						kit.TextInput(varTopic, kit.InputOptions{Label: "Topic variable", Placeholder: "topic", Style: []s.Attr{s.Grow(1), s.Basis(0), s.MinWidth(70)}})
						kit.TextInput(varTone, kit.InputOptions{Label: "Tone variable", Placeholder: "tone", Style: []s.Attr{s.Grow(1), s.Basis(0), s.MinWidth(60)}})
					})
				})
			})
		}, s.Width(s.Fill), s.Padding(12), s.Radius(12))

		galleryKeyedView(func() string {
			return fmt.Sprintf("ver:%d", versionTab.Get())
		}, func(_ string) {
			switch versionTab.Peek() {
			case 0:
				kit.SurfaceMuted(func() {
					ui.Text("v1 System prompt (Production)").BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontWeight(kit.TypeScale.LabelWeight)).
						Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
					ui.Text(v1System).BaseStyle(s.FontSize(kit.TypeScale.SM), s.LineHeight(1.45)).
						Style(s.TextColor(func() s.Color { return tokens().Foreground }))
				}, s.Width(s.Fill), s.Padding(12), s.Gap(6), s.Radius(10))
			case 2:
				kit.DiffViewer(v1System, v2System.Peek(), kit.DiffViewerOptions{
					Filename:  "system_prompt.txt",
					Layout:    kit.DiffUnified,
					MaxHeight: 150,
					Label:     "System prompt diff v1 to v2",
				})
			default:
				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Wrap(true), s.Gap(12), s.Width(s.Fill)).Children(func() {
					ui.Column().BaseStyle(s.Grow(1), s.Basis(260), s.MinWidth(200), s.Gap(6)).Children(func() {
						kit.Field("System prompt (v2 Draft)", kit.FieldOptions{}, func() {
							kit.TextArea(v2System, kit.InputOptions{Label: "System prompt", Placeholder: "System instructions..."})
						})
					})
					ui.Column().BaseStyle(s.Grow(1), s.Basis(260), s.MinWidth(200), s.Gap(6)).Children(func() {
						kit.Field("User prompt template", kit.FieldOptions{}, func() {
							kit.TextArea(userPrompt, kit.InputOptions{Label: "User prompt", Placeholder: "Prompt with {{variables}}..."})
						})
					})
				})
			}
		})

		kit.SurfaceMuted(func() {
			ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill), s.Wrap(true), s.Gap(8)).Children(func() {
				ui.Column().BaseStyle(s.Gap(2), s.Grow(1), s.MinWidth(0)).Children(func() {
					ui.Text("Compiled user prompt & output").BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontWeight(kit.TypeScale.LabelWeight)).
						Style(s.TextColor(func() s.Color { return tokens().Foreground }))
					ui.Text(interpolatedPrompt).BaseStyle(s.FontSize(11.5), s.SingleLine(true)).
						Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
				})
				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.NoShrink(true)).Children(func() {
					kit.BadgeWith(func() string {
						return fmt.Sprintf("Prod: %s · %d tok", prodVer.Get(), chat.Usage().OutputTokens)
					}, kit.BadgeOptions{Tone: kit.BadgeNeutral, Size: kit.Small, Pill: true})
					kit.Button("Promote v2", kit.ButtonOptions{Variant: kit.Secondary, Size: kit.Small}).
						Disabled(func() bool { return prodVer.Get() == "v2" }).
						OnClick(func() {
							prodVer.Set("v2")
							ui.Current().AddToast(ui.Toast{Title: "Promoted v2 prompt to production", Type: "success"})
						})
					kit.Button(func() string {
						if chat.Status().CanStop() {
							return "Stop"
						}
						return "Run prompt"
					}, kit.ButtonOptions{Variant: kit.Primary, Size: kit.Small}).OnClick(runPrompt)
				})
			})
			kit.Separator()
			ui.Text(outputText).BaseStyle(s.FontSize(kit.TypeScale.SM), s.LineHeight(1.5)).
				Style(s.TextColor(func() s.Color { return tokens().Foreground }))
		}, s.Width(s.Fill), s.Padding(12), s.Gap(10), s.Radius(12))
	})
}

func renderEnvSecretsManagerBlock() {
	tokens := kit.CurrentTokens()
	win := ui.Current()
	envTab := ui.NewSignal(2) // 0=Dev, 1=Staging, 2=Prod
	query := ui.NewSignal("")
	revealed := ui.NewSignalFunc(map[string]bool{}, nil)
	addOpen := ui.NewSignal(false)
	importOpen := ui.NewSignal(false)
	newKey := ui.NewSignal("")
	newVal := ui.NewSignal("")
	newErr := ui.NewSignal("")
	dotenvRaw := ui.NewSignal("REDIS_URL=redis://cache.internal:6379\nWEBHOOK_SECRET=whsec_9a8f1c2d\nSTRIPE_KEY=sk_live_new_override")

	envNames := []string{"Development", "Staging", "Production"}
	type envVar struct {
		ID      string
		Env     string
		Key     string
		Value   string
		Updated string
	}
	vars := ui.NewSignalFunc([]envVar{
		{"e-1", "Development", "DATABASE_URL", "postgres://localhost:5432/app_dev", "2d ago"},
		{"e-2", "Development", "STRIPE_KEY", "sk_test_51P9xDemoDev", "5d ago"},
		{"e-3", "Development", "LOG_LEVEL", "debug", "1w ago"},
		{"e-4", "Staging", "DATABASE_URL", "postgres://stg-db.internal/app", "1d ago"},
		{"e-5", "Staging", "STRIPE_KEY", "sk_test_51P9xDemoStg", "3d ago"},
		{"e-6", "Staging", "FEATURE_FLAGS_URL", "https://flags.staging.internal", "6h ago"},
		{"e-7", "Production", "DATABASE_URL", "postgres://prod-rw.internal/app", "4h ago"},
		{"e-8", "Production", "STRIPE_KEY", "sk_live_51P9xDemoProd", "12d ago"},
		{"e-9", "Production", "JWT_SIGNING_KEY", "ed25519_prod_key_91b2c", "30d ago"},
	}, nil)
	nextEnvSeq := 10

	filteredIDs := ui.NewMemoFunc(func() []string {
		env := envNames[max(0, min(2, envTab.Get()))]
		q := strings.ToLower(strings.TrimSpace(query.Get()))
		var ids []string
		for _, v := range vars.Get() {
			if v.Env != env {
				continue
			}
			if q != "" && !strings.Contains(strings.ToLower(v.Key), q) {
				continue
			}
			ids = append(ids, v.ID)
		}
		return ids
	}, slices.Equal[[]string])

	findVar := func(id string) envVar {
		for _, v := range vars.Peek() {
			if v.ID == id {
				return v
			}
		}
		return envVar{}
	}
	maskVal := func(val string) string {
		if len(val) <= 6 {
			return "••••••••"
		}
		return val[:4] + "••••••••" + val[len(val)-2:]
	}
	parseDotenv := func(raw string) (parsed []struct{ k, v string }, dups int, invalid int) {
		seen := map[string]bool{}
		for line := range strings.SplitSeq(raw, "\n") {
			t := strings.TrimSpace(line)
			if t == "" || strings.HasPrefix(t, "#") {
				continue
			}
			k, v, ok := strings.Cut(t, "=")
			k = strings.TrimSpace(k)
			if !ok || k == "" || strings.ContainsAny(k, " \t-") {
				invalid++
				continue
			}
			if seen[k] {
				dups++
			}
			seen[k] = true
			parsed = append(parsed, struct{ k, v string }{k, strings.TrimSpace(v)})
		}
		return parsed, dups, invalid
	}

	blockFrame(func() {
		blockHeaderBar("Environment variables", "Manage scoped secrets across Development, Staging, and Production with .env import", func() {
			blockSegmentedControl(envTab, "Target environment", "Development", "Staging", "Production")
		})

		ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Wrap(true), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8), s.Width(s.Fill)).Children(func() {
			kit.SearchInput(query, kit.InputOptions{
				Label:       "Filter variables",
				Placeholder: "Filter by key...",
				Style:       []s.Attr{s.Grow(1), s.Basis(200), s.MinWidth(160)},
			})
			ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.NoShrink(true)).Children(func() {
				kit.Button("Import .env", kit.ButtonOptions{Variant: kit.Secondary, Size: kit.Small}).OnClick(func() { importOpen.Set(true) })
				kit.Button("Add variable", kit.ButtonOptions{Variant: kit.Primary, Size: kit.Small}).OnClick(func() {
					newKey.Set("")
					newVal.Set("")
					newErr.Set("")
					addOpen.Set(true)
				})
			})
		})

		cols := []ui.TableColumn{
			{Title: "Key", MinWidth: 160, Sortable: true},
			{Title: "Value", MinWidth: 180},
			{Title: "Updated", Width: 88, Align: s.End},
			{Title: "Actions", Width: 228, MinWidth: 220, Align: s.End},
		}
		tableViewport(668, func() {
			galleryIDTable(filteredIDs, cols, func(id string, col int) {
				row := findVar(id)
				switch col {
				case 0:
					ui.Text(row.Key).BaseStyle(s.Font("monospace"), s.FontSize(12), s.FontWeight(kit.TypeScale.LabelWeight), s.SingleLine(true)).
						Style(s.TextColor(func() s.Color { return tokens().Foreground }))
				case 1:
					ui.Text(func() string {
						if revealed.Get()[id] {
							return row.Value
						}
						return maskVal(row.Value)
					}).BaseStyle(s.Font("monospace"), s.FontSize(11.5), s.SingleLine(true)).
						Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
				case 2:
					ui.Text(row.Updated).BaseStyle(s.FontSize(kit.TypeScale.XS)).
						Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
				case 3:
					ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.End), s.Gap(4)).Children(func() {
						kit.Button(func() string {
							if revealed.Get()[id] {
								return "Hide"
							}
							return "Show"
						}, kit.ButtonOptions{
							Variant: kit.Ghost,
							Size:    kit.Small,
							Override: kit.Override{
								Style: []s.Attr{s.MinHeight(24), s.Height(24), s.Padding(0, 6)},
							},
						}).Label("Toggle reveal " + row.Key).OnClick(func() {
							next := map[string]bool{}
							for k, v := range revealed.Peek() {
								next[k] = v
							}
							next[id] = !next[id]
							revealed.Set(next)
						})
						kit.CopyButton("Copy", func() string { return row.Value }, kit.CopyOptions{
							NotifyToast: true,
							Button: kit.ButtonOptions{
								Variant:  kit.Ghost,
								Size:     kit.Small,
								Override: kit.Override{Style: []s.Attr{s.MinHeight(24), s.Height(24), s.Padding(0, 6)}},
							},
						})
						kit.Button("Delete", kit.ButtonOptions{
							Variant: kit.Ghost,
							Size:    kit.Small,
							Override: kit.Override{
								Style: []s.Attr{s.MinHeight(24), s.Height(24), s.Padding(0, 6)},
							},
						}).Label("Delete " + row.Key).OnClick(func() {
							prev := slices.Clone(vars.Peek())
							vars.Set(slices.DeleteFunc(slices.Clone(prev), func(v envVar) bool { return v.ID == id }))
							win.AddToast(ui.Toast{
								Title:  "Removed " + row.Key,
								Action: "Undo",
								OnAction: func() {
									vars.Set(prev)
								},
							})
						})
					})
				}
			}, kit.TableOptions{
				Label:     "Environment variables table",
				RowHeight: 44,
				Style:     []s.Attr{s.Width(s.Fill), s.Height(210)},
				Empty: func() {
					kit.EmptyState("No variables in scope", kit.NoticeOptions{
						Description: "Clear your filter or add a new environment secret.",
						Override: kit.Override{Trailing: func() {
							kit.Button("Clear search", kit.ButtonOptions{Size: kit.Small}).OnClick(func() { query.Set("") })
						}},
					})
				},
			})
		})

		kit.Dialog(addOpen, kit.ModalOptions{
			Title: "Add environment variable",
			Label: "Add environment variable dialog",
			Style: []s.Attr{s.Width(400), s.MaxWidth(s.Percent(92))},
		}, func() {
			ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(10)).Children(func() {
				kit.Field("Key", kit.FieldOptions{}, func() {
					kit.TextInput(newKey, kit.InputOptions{Label: "Variable key", Placeholder: "API_SECRET"})
				})
				kit.Field("Value", kit.FieldOptions{}, func() {
					kit.TextInput(newVal, kit.InputOptions{Label: "Variable value", Placeholder: "sk_live_..."})
				})
				renderFieldError(newErr)
				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Justify(s.End), s.Gap(8), s.Width(s.Fill)).Children(func() {
					kit.Button("Cancel", kit.ButtonOptions{Variant: kit.Ghost, Size: kit.Small}).OnClick(func() { addOpen.Set(false) })
					kit.Button("Save variable", kit.ButtonOptions{Variant: kit.Primary, Size: kit.Small}).OnClick(func() {
						k := strings.ToUpper(strings.TrimSpace(newKey.Peek()))
						if k == "" || strings.ContainsAny(k, " \t-") {
							newErr.Set("Enter a valid UPPER_SNAKE_CASE key.")
							return
						}
						nextEnvSeq++
						env := envNames[max(0, min(2, envTab.Peek()))]
						cur := slices.Clone(vars.Peek())
						cur = append([]envVar{{
							ID: fmt.Sprintf("e-%d", nextEnvSeq), Env: env, Key: k, Value: newVal.Peek(), Updated: "Just now",
						}}, cur...)
						vars.Set(cur)
						addOpen.Set(false)
						win.AddToast(ui.Toast{Title: fmt.Sprintf("Added %s to %s", k, env), Type: "success"})
					})
				})
			})
		})

		kit.Dialog(importOpen, kit.ModalOptions{
			Title: "Import .env snippet",
			Label: "Import dotenv dialog",
			Style: []s.Attr{s.Width(440), s.MaxWidth(s.Percent(92))},
		}, func() {
			ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(10)).Children(func() {
				kit.Field("Paste KEY=VALUE lines", kit.FieldOptions{}, func() {
					kit.TextArea(dotenvRaw, kit.InputOptions{Label: "Dotenv paste input"})
				})
				ui.Text(func() string {
					parsed, dups, inv := parseDotenv(dotenvRaw.Get())
					return fmt.Sprintf("Preview: %d valid keys · %d duplicates · %d invalid lines", len(parsed), dups, inv)
				}).BaseStyle(s.FontSize(kit.TypeScale.XS)).Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Justify(s.End), s.Gap(8), s.Width(s.Fill)).Children(func() {
					kit.Button("Cancel", kit.ButtonOptions{Variant: kit.Ghost, Size: kit.Small}).OnClick(func() { importOpen.Set(false) })
					kit.Button("Import into environment", kit.ButtonOptions{Variant: kit.Primary, Size: kit.Small}).OnClick(func() {
						parsed, _, _ := parseDotenv(dotenvRaw.Peek())
						if len(parsed) == 0 {
							return
						}
						env := envNames[max(0, min(2, envTab.Peek()))]
						cur := slices.Clone(vars.Peek())
						for _, kv := range parsed {
							replaced := false
							for i := range cur {
								if cur[i].Env == env && cur[i].Key == kv.k {
									cur[i].Value = kv.v
									cur[i].Updated = "Just now"
									replaced = true
									break
								}
							}
							if !replaced {
								nextEnvSeq++
								cur = append(cur, envVar{
									ID: fmt.Sprintf("e-%d", nextEnvSeq), Env: env, Key: kv.k, Value: kv.v, Updated: "Just now",
								})
							}
						}
						vars.Set(cur)
						importOpen.Set(false)
						win.AddToast(ui.Toast{Title: fmt.Sprintf("Imported %d keys into %s", len(parsed), env), Type: "success"})
					})
				})
			})
		})
	})
}

func renderCodeReviewPanelBlock() {
	tokens := kit.CurrentTokens()
	activeFileIdx := ui.NewSignal(0)
	diffLayout := ui.NewSignal(kit.DiffUnified)
	layoutChoice := ui.NewSignal(0) // 0=Unified, 1=Split
	replyDraft := ui.NewSignal("")
	prApproved := ui.NewSignal(false)
	reviewedFiles := ui.NewSignalFunc(map[string]bool{"router.go": true}, nil)

	type reviewFile struct {
		Name    string
		Added   int
		Removed int
		OldCode string
		NewCode string
	}
	files := []reviewFile{
		{
			Name: "router.go", Added: 6, Removed: 2,
			OldCode: `func routeRequest(ctx context.Context, req *Request) error {
	if req.Path == "" {
		return errors.New("empty path")
	}
	return dispatch(ctx, req)
}`,
			NewCode: `func routeRequest(ctx context.Context, req *Request) error {
	ctx, cancel := context.WithTimeout(ctx, 50*time.Millisecond)
	defer cancel()
	if req.Path == "" {
		return ErrEmptyPath
	}
	return dispatch(ctx, req)
}`,
		},
		{
			Name: "pool.go", Added: 4, Removed: 1,
			OldCode: `func acquireConn(p *Pool) (*Conn, error) {
	return p.idle.Pop()
}`,
			NewCode: `func acquireConn(ctx context.Context, p *Pool) (*Conn, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return p.idle.Pop()
}`,
		},
		{
			Name: "router_test.go", Added: 5, Removed: 0,
			OldCode: `func TestRouteRequest(t *testing.T) {
	err := routeRequest(t.Context(), &Request{Path: "/ok"})
	if err != nil { t.Fatal(err) }
}`,
			NewCode: `func TestRouteRequest(t *testing.T) {
	if err := routeRequest(t.Context(), &Request{Path: "/ok"}); err != nil {
		t.Fatal(err)
	}
	if err := routeRequest(t.Context(), &Request{}); !errors.Is(err, ErrEmptyPath) {
		t.Fatalf("got %v, want ErrEmptyPath", err)
	}
}`,
		},
	}

	type reviewThread struct {
		ID       string
		File     string
		Line     string
		Author   string
		Body     string
		Replies  []string
		Resolved bool
	}
	threads := ui.NewSignalFunc([]reviewThread{
		{
			ID: "th-1", File: "router.go", Line: "L2", Author: "Neon Reviewer",
			Body:    "Should the 50ms timeout be configurable via RequestOptions instead of hardcoded?",
			Replies: []string{"Good catch — kept default 50ms and documented it as fallback."},
		},
		{
			ID: "th-2", File: "pool.go", Line: "L2", Author: "Maya Lin",
			Body:     "Checking ctx.Err() before Pop avoids acquiring a dead connection under cancellation.",
			Resolved: true,
		},
		{
			ID: "th-3", File: "router_test.go", Line: "L5", Author: "Neon Reviewer",
			Body: "Add a canceled-context assertion for acquireConn as well.",
		},
	}, nil)

	openThreadCount := func() int {
		n := 0
		for _, th := range threads.Get() {
			if !th.Resolved {
				n++
			}
		}
		return n
	}
	reviewedCount := func() float64 {
		m := reviewedFiles.Get()
		n := 0
		for _, f := range files {
			if m[f.Name] {
				n++
			}
		}
		return float64(n) * 100 / float64(len(files))
	}
	fileThreadIDs := ui.NewMemoFunc(func() []string {
		fname := files[max(0, min(len(files)-1, activeFileIdx.Get()))].Name
		var ids []string
		for _, th := range threads.Get() {
			if th.File == fname {
				ids = append(ids, th.ID)
			}
		}
		return ids
	}, slices.Equal[[]string])

	findThread := func(id string) reviewThread {
		for _, th := range threads.Peek() {
			if th.ID == id {
				return th
			}
		}
		return reviewThread{}
	}

	blockFrame(func() {
		blockHeaderBar("Code review", "Inspect multi-file diffs, reply inline, resolve review threads, and approve PR #418", func() {
			kit.BadgeWith(func() string {
				if n := openThreadCount(); n > 0 {
					return fmt.Sprintf("%d open threads", n)
				}
				return "All threads resolved"
			}, kit.BadgeOptions{Tone: kit.BadgeWarning, Pill: true})
			kit.Button(func() string {
				if prApproved.Get() {
					return "Approved"
				}
				return "Approve PR"
			}, kit.ButtonOptions{Variant: kit.Primary, Size: kit.Small}).
				Disabled(func() bool { return prApproved.Get() || openThreadCount() > 0 }).
				OnClick(func() {
					prApproved.Set(true)
					ui.Current().AddToast(ui.Toast{Title: "Approved PR #418", Type: "success"})
				})
		})

		kit.ProgressWith(reviewedCount, kit.ProgressOptions{Label: "Files reviewed", ShowValue: true})

		ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Wrap(true), s.Gap(8), s.Width(s.Fill)).Children(func() {
			ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Wrap(true), s.Gap(6), s.Grow(1), s.MinWidth(0)).Children(func() {
				for idx, rf := range files {
					fi, file := idx, rf
					renderPillOption(pillOption{
						Label:   fmt.Sprintf("%s (+%d/-%d)", file.Name, file.Added, file.Removed),
						Active:  func() bool { return activeFileIdx.Get() == fi },
						OnClick: func() { activeFileIdx.Set(fi) },
					})
				}
			})
			ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.NoShrink(true)).Children(func() {
				kit.Button(func() string {
					fname := files[max(0, min(len(files)-1, activeFileIdx.Get()))].Name
					if reviewedFiles.Get()[fname] {
						return "Reviewed ✓"
					}
					return "Mark reviewed"
				}, kit.ButtonOptions{Variant: kit.Secondary, Size: kit.Small}).OnClick(func() {
					fname := files[max(0, min(len(files)-1, activeFileIdx.Peek()))].Name
					next := map[string]bool{}
					for k, v := range reviewedFiles.Peek() {
						next[k] = v
					}
					next[fname] = !next[fname]
					reviewedFiles.Set(next)
				})
				kit.SegmentedControl(layoutChoice, kit.Choices{
					Label: "Diff layout",
					Style: []s.Attr{s.Height(30), s.Padding(2), s.Radius(9)},
					Items: []kit.Choice{
						{Label: "Unified", Override: kit.Override{Style: []s.Attr{s.MinHeight(24), s.Height(24), s.Padding(0, 8), s.FontSize(kit.TypeScale.XS)}}},
						{Label: "Split", Override: kit.Override{Style: []s.Attr{s.MinHeight(24), s.Height(24), s.Padding(0, 8), s.FontSize(kit.TypeScale.XS)}}},
					},
				}).OnChange(func() {
					if layoutChoice.Peek() == 1 {
						diffLayout.Set(kit.DiffSplit)
					} else {
						diffLayout.Set(kit.DiffUnified)
					}
				})
			})
		})

		galleryKeyedView(func() string {
			return fmt.Sprintf("f:%d:%d", activeFileIdx.Get(), layoutChoice.Get())
		}, func(_ string) {
			f := files[max(0, min(len(files)-1, activeFileIdx.Peek()))]
			kit.DiffViewer(f.OldCode, f.NewCode, kit.DiffViewerOptions{
				Filename:         f.Name,
				Language:         "go",
				LayoutSignal:     diffLayout,
				HideLayoutToggle: true,
				MaxHeight:        190,
				Label:            "Diff for " + f.Name,
			})
		})

		ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(8)).Children(func() {
			galleryIDList(fileThreadIDs, func(tid string) {
				initial := findThread(tid)
				live := func() reviewThread {
					for _, th := range threads.Get() {
						if th.ID == tid {
							return th
						}
					}
					return initial
				}
				kit.SurfaceMuted(func() {
					ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill), s.Gap(8)).Children(func() {
						ui.Text(fmt.Sprintf("%s · %s (%s)", initial.Author, initial.File, initial.Line)).
							BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontWeight(kit.TypeScale.LabelWeight)).
							Style(s.TextColor(func() s.Color { return tokens().Foreground }))
						kit.Button(func() string {
							if live().Resolved {
								return "Reopen"
							}
							return "Resolve"
						}, kit.ButtonOptions{Variant: kit.Ghost, Size: kit.Small}).OnClick(func() {
							cur := slices.Clone(threads.Peek())
							for i := range cur {
								if cur[i].ID == tid {
									cur[i].Resolved = !cur[i].Resolved
									break
								}
							}
							threads.Set(cur)
						})
					})
					ui.Text(initial.Body).BaseStyle(s.FontSize(kit.TypeScale.SM), s.LineHeight(1.45)).
						Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
					ui.Text(func() string {
						th := live()
						if len(th.Replies) == 0 {
							return ""
						}
						return "Reply: " + th.Replies[len(th.Replies)-1]
					}).BaseStyle(s.FontSize(kit.TypeScale.XS)).
						Hidden(func() bool { return len(live().Replies) == 0 }).
						Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
				}, s.Width(s.Fill), s.Padding(10, 12), s.Gap(6), s.Radius(10))
			})

			ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Width(s.Fill)).Children(func() {
				kit.TextInput(replyDraft, kit.InputOptions{
					Label:       "Inline comment",
					Placeholder: "Reply to active file thread...",
					Style:       []s.Attr{s.Grow(1), s.MinWidth(0)},
				})
				kit.Button("Post comment", kit.ButtonOptions{Variant: kit.Secondary, Size: kit.Small}).OnClick(func() {
					txt := strings.TrimSpace(replyDraft.Peek())
					if txt == "" {
						return
					}
					ids := fileThreadIDs.Peek()
					if len(ids) == 0 {
						return
					}
					cur := slices.Clone(threads.Peek())
					for i := range cur {
						if cur[i].ID == ids[0] {
							cur[i].Replies = append(slices.Clone(cur[i].Replies), txt)
							break
						}
					}
					threads.Set(cur)
					replyDraft.Set("")
				})
			})
		})
	})
}

func aiDeveloperBlocks() []*docPage {
	return []*docPage{
		{
			ID:       "AICopilotPanel",
			Title:    "AI Copilot panel",
			Summary:  "Model and mode switcher, starter prompt chips, Two-Lane AIChatThread with tool approval gates, and DiffViewer + CodeBlock context.",
			Keywords: "ai copilot aichatthread chatthread markdownview codeblock diffviewer approval prompt",
			Filename: "ai_copilot.go",
			WhenToUse: []string{
				"Embed an interactive developer assistant with human-in-the-loop tool approvals, structured code diffs, and one-click diagnostic prompts.",
			},
			Code: `chat := ai.UseChat(transport, ai.SessionOptions{Model: model.Peek(), Tools: []ai.Tool{patchTool}})
kit.AIChatThread(chat, kit.AIChatOptions{Height: 268, OnSend: sendPrompt})
kit.DiffViewer(baseCode, candidateCode, kit.DiffViewerOptions{Filename: "health.go"})`,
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
		{
			ID:       "PromptStudio",
			Title:    "Prompt studio",
			Summary:  "Interactive prompt template editor with model/temperature controls, variable interpolation, v1/v2 DiffViewer, and UseChat streaming output.",
			Keywords: "prompt studio ai usechat template variables diffviewer streaming temperature",
			Filename: "prompt_studio.go",
			WhenToUse: []string{
				"Iterate on system and user prompt templates with live variable binding, version diffs, and streaming test runs.",
			},
			Code: `chat := ai.UseChat(transport, ai.SessionOptions{Params: map[string]any{"temperature": 0.3, "max_tokens": 1024}})
kit.Slider(temperature, kit.NumberOptions{Label: "Temperature", Min: 0, Max: 1, Step: 0.1})
ui.Text(chat.StreamingText().Get)`,
			Preview: func(_ int) { renderPromptStudioBlock() },
		},
		{
			ID:       "EnvSecretsManager",
			Title:    "Environment variables",
			Summary:  "Scoped Dev/Staging/Prod secret table with masked reveal, clipboard copy, Undo delete, and bulk .env paste importer.",
			Keywords: "environment variables secrets dotenv mask copy table dialog",
			Filename: "env_secrets_manager.go",
			WhenToUse: []string{
				"Manage per-environment runtime configuration secrets safely with masked display and bulk .env onboarding.",
			},
			Code: `kit.SegmentedControl(envTab, kit.Choices{Items: []kit.Choice{{Label: "Development"}, {Label: "Staging"}, {Label: "Production"}}})
kit.CopyButton("Copy", valFn, kit.CopyOptions{NotifyToast: true})`,
			Preview: func(_ int) { renderEnvSecretsManagerBlock() },
		},
		{
			ID:       "CodeReviewPanel",
			Title:    "Code review",
			Summary:  "Multi-file PR review panel with file tabs, Unified/Split DiffViewer, inline comment replies, thread resolution, and approval gate.",
			Keywords: "code review diffviewer pr threads resolve approve comments",
			Filename: "code_review_panel.go",
			WhenToUse: []string{
				"Review multi-file code diffs alongside inline discussion threads and resolution-gated approval controls.",
			},
			Code: `kit.DiffViewer(oldCode, newCode, kit.DiffViewerOptions{Filename: "router.go", LayoutSignal: diffLayout})
kit.ProgressWith(reviewedPct, kit.ProgressOptions{Label: "Files reviewed", ShowValue: true})`,
			Preview: func(_ int) { renderCodeReviewPanelBlock() },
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
