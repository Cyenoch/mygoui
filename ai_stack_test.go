package mygoui_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"iter"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
	"unicode/utf8"

	"github.com/Cyenoch/mygostack/ai"
	kit "github.com/Cyenoch/mygoui"
	"github.com/egoist/mygo/ui"
)

func encodeTestSSEFrame(ev ai.Event) []byte {
	raw, err := json.Marshal(ev)
	if err != nil {
		panic(err)
	}
	var buf bytes.Buffer
	buf.WriteString("data: ")
	buf.Write(raw)
	buf.WriteString("\n\n")
	return buf.Bytes()
}

type channelSSEReader struct {
	ctx context.Context
	ch  <-chan []byte
	buf []byte
}

func (r *channelSSEReader) Read(p []byte) (int, error) {
	for len(r.buf) == 0 {
		select {
		case <-r.ctx.Done():
			return 0, r.ctx.Err()
		case next, ok := <-r.ch:
			if !ok {
				return 0, io.EOF
			}
			r.buf = next
		}
	}
	n := copy(p, r.buf)
	r.buf = r.buf[n:]
	return n, nil
}

func TestAIChatThreadTwoLaneStreamingZeroCommittedRemounts(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		framesCh := make(chan []byte, 4)
		transport := ai.TransportFunc(func(ctx context.Context, _ ai.Request) iter.Seq2[ai.Event, error] {
			return ai.DecodeSSEEvents(ai.ReadSSE(ctx, &channelSSEReader{ctx: ctx, ch: framesCh}))
		})

		var committedMounts atomic.Int64
		var committedUnmounts atomic.Int64
		var chat *ai.ChatView

		tester := ui.NewTesterWith(func() {
			chat = ai.UseChat(transport, ai.SessionOptions{
				ThreadID: "two-lane-test",
				Model:    "Hydrogen 4",
				InitialMessages: []ai.Message{
					{
						ID:    "u-1",
						Rev:   1,
						Role:  ai.RoleUser,
						Parts: []ai.Part{ai.TextPart("Why did tail latency climb?")},
					},
					{
						ID:    "a-2",
						Rev:   1,
						Role:  ai.RoleAssistant,
						Model: "Hydrogen 4",
						Parts: []ai.Part{
							ai.ReasoningPart("Seed reasoning trace that stays expanded"),
							ai.TextPart("Health probes bypassed connection pooling."),
						},
					},
				},
			})
			kit.AIChatThreadWithRowHook(chat, kit.AIChatOptions{
				Label:  "Copilot thread",
				Height: 360,
			}, func(_ ai.MessageRef) {
				committedMounts.Add(1)
				ui.OnCleanup(func() {
					committedUnmounts.Add(1)
				})
			})
		}, 680, 460, ui.TesterOptions{ReduceMotion: true})
		checkRetained(t, tester)
		tester.Frame()

		if got := committedMounts.Load(); got != 2 {
			t.Fatalf("expected 2 initial committed row mounts, got %d", got)
		}
		if tester.HasExactText("Seed reasoning trace that stays expanded") {
			t.Fatal("expected reasoning disclosure to start collapsed by default")
		}

		// Expand a-2's local reasoning disclosure. Any committed row remount during
		// subsequent streaming would reset this local disclosure back to collapsed.
		if err := tester.Click("Toggle reasoning"); err != nil {
			t.Fatal(err)
		}
		tester.Frame()
		if !tester.HasExactText("Seed reasoning trace that stays expanded") {
			t.Fatal("expected clicking Toggle reasoning to reveal seed reasoning text")
		}

		// Submit a new prompt through the composer via Enter.
		if err := tester.Click("Chat message"); err != nil {
			t.Fatal(err)
		}
		tester.Type("Stream 20 tokens")
		tester.Key(0, ui.KeyEnter)
		synctest.Wait()
		tester.Frame()

		// User message u-3 committed once; zero existing rows unmounted.
		if mounts, unmounts := committedMounts.Load(), committedUnmounts.Load(); mounts != 3 || unmounts != 0 {
			t.Fatalf("after user send: mounts=%d (want 3), unmounts=%d (want 0)", mounts, unmounts)
		}

		framesCh <- encodeTestSSEFrame(ai.RunStart("run-1", "a-4"))
		framesCh <- encodeTestSSEFrame(ai.ReasoningDelta("Analyzing pool metrics..."))
		synctest.Wait()
		tester.Frame()

		var built strings.Builder
		for i := 1; i <= 20; i++ {
			chunk := fmt.Sprintf("tok%d ", i)
			built.WriteString(chunk)
			framesCh <- encodeTestSSEFrame(ai.TextDelta(chunk))
			synctest.Wait()
			tester.Frame()

			if mounts, unmounts := committedMounts.Load(), committedUnmounts.Load(); mounts != 3 || unmounts != 0 {
				t.Fatalf("token %d caused committed row churn: mounts=%d (want 3), unmounts=%d (want 0)", i, mounts, unmounts)
			}
			if !tester.HasExactText("Seed reasoning trace that stays expanded") {
				t.Fatalf("token %d reset earlier committed row's local disclosure state", i)
			}
			if !tester.HasText(strings.TrimSpace(built.String())) {
				t.Fatalf("token %d missing streamed active text %q in %v", i, built.String(), tester.Texts())
			}
		}

		// Settle the stream: active lane closes and exactly 1 assistant row commits.
		framesCh <- encodeTestSSEFrame(ai.RunFinish(ai.FinishStop, ai.Usage{InputTokens: 14, OutputTokens: 20, TotalTokens: 34}))
		framesCh <- []byte("data: [DONE]\n\n")
		close(framesCh)
		synctest.Wait()
		tester.Frame()

		if mounts, unmounts := committedMounts.Load(), committedUnmounts.Load(); mounts != 4 || unmounts != 0 {
			t.Fatalf("after turn commit: mounts=%d (want 4), unmounts=%d (want 0)", mounts, unmounts)
		}
		if !tester.HasExactText("Seed reasoning trace that stays expanded") {
			t.Fatal("turn commit collapsed earlier committed row's reasoning disclosure")
		}
		if !tester.HasExactText("20 tok") || !tester.HasText("tok20") {
			t.Fatalf("expected committed assistant output and 20 tok usage, got %v", tester.Texts())
		}
	})
}

func TestAIChatThreadReasoningDisclosureToolLatencyAndApprovals(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		type metricArgs struct {
			Service string `json:"service"`
		}
		type patchArgs struct {
			File string `json:"file"`
		}

		clock := ai.NewManualClock(time.Date(2026, 12, 17, 2, 0, 0, 0, time.UTC))
		var patchExecutions atomic.Int32

		metricsTool := ai.DefineTool(ai.ToolSpec[metricArgs, map[string]int]{
			Name:     "query_metrics",
			Approval: ai.AutoApprove,
			Execute: func(_ context.Context, _ metricArgs) (map[string]int, error) {
				clock.Advance(37 * time.Millisecond)
				return map[string]int{"p95_ms": 94}, nil
			},
		})
		patchTool := ai.DefineTool(ai.ToolSpec[patchArgs, map[string]bool]{
			Name:     "propose_patch",
			Approval: ai.RequireApproval,
			Execute: func(_ context.Context, _ patchArgs) (map[string]bool, error) {
				clock.Advance(19 * time.Millisecond)
				patchExecutions.Add(1)
				return map[string]bool{"applied": true}, nil
			},
		})

		transport := ai.TransportFunc(func(ctx context.Context, req ai.Request) iter.Seq2[ai.Event, error] {
			var buf bytes.Buffer
			write := func(ev ai.Event) { buf.Write(encodeTestSSEFrame(ev)) }
			if req.Step == 1 {
				write(ai.ReasoningDelta("Checking service metrics first."))
				write(ai.ReasoningDone("sig-1", false))
				write(ai.TextDelta("Inspecting api-prod latency."))
				write(ai.ToolCallStart("c-metrics", "query_metrics"))
				write(ai.ToolCallDone("c-metrics", json.RawMessage(`{"service":"api-prod"}`)))
				write(ai.RunFinish(ai.FinishToolCalls, ai.Usage{InputTokens: 12, OutputTokens: 8}))
			} else if req.Step == 2 {
				write(ai.TextDelta("Staging fix for health.go."))
				write(ai.ToolCallStart("c-patch", "propose_patch"))
				write(ai.ToolCallDone("c-patch", json.RawMessage(`{"file":"health.go"}`)))
				write(ai.RunFinish(ai.FinishToolCalls, ai.Usage{InputTokens: 20, OutputTokens: 16}))
			} else {
				last := req.Messages[len(req.Messages)-1]
				denied := false
				for _, p := range last.Parts {
					if p.Kind == ai.PartToolResult && p.ID == "c-patch" && p.Outcome == ai.OutcomeDenied {
						denied = true
					}
				}
				if denied {
					write(ai.TextDelta("Patch was declined; kept existing handler."))
				} else {
					write(ai.TextDelta("Applied patch to health.go cleanly."))
				}
				write(ai.RunFinish(ai.FinishStop, ai.Usage{InputTokens: 30, OutputTokens: 12}))
			}
			buf.WriteString("data: [DONE]\n\n")
			return ai.DecodeSSEEvents(ai.ReadSSE(ctx, bytes.NewReader(buf.Bytes())))
		})

		var chat *ai.ChatView
		var approvedIDs, deniedIDs []string
		tester := ui.NewTesterWith(func() {
			chat = ai.UseChat(transport, ai.SessionOptions{
				ThreadID:          "approval-test",
				Model:             "Hydrogen 4",
				Clock:             clock,
				Tools:             []ai.Tool{metricsTool, patchTool},
			})
			kit.AIChatThread(chat, kit.AIChatOptions{
				Label:             "Approval thread",
				ReasoningExpanded: true,
				Height:            440,
				OnApprove:         func(req ai.ApprovalRequest) { approvedIDs = append(approvedIDs, req.CallID) },
				OnDeny:            func(req ai.ApprovalRequest) { deniedIDs = append(deniedIDs, req.CallID) },
			})
		}, 720, 540, ui.TesterOptions{ReduceMotion: true})
		checkRetained(t, tester)
		tester.Frame()

		if err := chat.Send("Fix latency spike"); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		tester.Frame()

		if chat.Status().Phase != ai.PhaseAwaitingApproval {
			t.Fatalf("expected PhaseAwaitingApproval, got %+v", chat.Status())
		}
		for _, want := range []string{"Awaiting approval", "Needs approval", "Approval required", "propose_patch", "Approve", "Deny"} {
			if !tester.HasText(want) {
				t.Fatalf("missing %q while awaiting approval, texts=%v", want, tester.Texts())
			}
		}
		// Ensure clickable buttons contain zero raw Go API identifiers.
		for _, info := range tester.AccessAll() {
			if info.Role == ui.RoleButton && (strings.Contains(info.Name, "ApproveTool") || strings.Contains(info.Name, "DenyTool") || strings.Contains(info.Name, "()")) {
				t.Fatalf("clickable button exposed raw Go API symbol: %q", info.Name)
			}
		}

		// Approve tool -> executes both tools with measured ManualClock durations and completes Step 2.
		if err := tester.Click("Approve"); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		tester.Frame()

		if chat.Status().Phase != ai.PhaseIdle || patchExecutions.Load() != 1 || len(approvedIDs) != 1 {
			t.Fatalf("unexpected post-approve state: status=%+v execs=%d approved=%v", chat.Status(), patchExecutions.Load(), approvedIDs)
		}
		for _, want := range []string{"Done", "37 ms", "19 ms", "Applied patch to health.go cleanly."} {
			if !tester.HasText(want) {
				t.Fatalf("missing %q after tool approval, texts=%v", want, tester.Texts())
			}
		}

		// Second turn: Deny tool -> records Denied pill without executing propose_patch again.
		if err := chat.Send("Try another patch"); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		tester.Frame()

		if err := tester.Click("Deny"); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		tester.Frame()

		if patchExecutions.Load() != 1 || len(deniedIDs) != 1 {
			t.Fatalf("Deny should not execute tool: execs=%d denied=%v", patchExecutions.Load(), deniedIDs)
		}
		if !tester.HasExactText("Denied") || !tester.HasText("Patch was declined; kept existing handler.") {
			t.Fatalf("missing Denied pill or fallback reply after Deny, texts=%v", tester.Texts())
		}
	})
}

func TestAIChatThreadComposerSendStopZeroLayoutShiftAndCleanup(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		framesCh := make(chan []byte, 4)
		canceled := make(chan struct{})
		transport := ai.TransportFunc(func(ctx context.Context, _ ai.Request) iter.Seq2[ai.Event, error] {
			return func(yield func(ai.Event, error) bool) {
				defer close(canceled)
				for ev, err := range ai.DecodeSSEEvents(ai.ReadSSE(ctx, &channelSSEReader{ctx: ctx, ch: framesCh})) {
					if !yield(ev, err) {
						return
					}
					if err != nil {
						return
					}
				}
			}
		})

		mounted := ui.NewSignal(true)
		var chat *ai.ChatView
		tester := ui.NewTesterWith(func() {
			ui.Show(mounted.Get, func() {
				chat = ai.UseChat(transport, ai.SessionOptions{
					ThreadID: "stop-test",
					Model:    "Hydrogen 4",
				})
				kit.AIChatThread(chat, kit.AIChatOptions{
					Label:  "Stop thread",
					Height: 340,
				})
			})
		}, 620, 420, ui.TesterOptions{ReduceMotion: true})
		checkRetained(t, tester)
		tester.Frame()

		sendBtnBefore, ok := tester.AccessByRole(ui.RoleButton, "Send message")
		if !ok {
			t.Fatal("missing initial Send message button")
		}

		if err := tester.Click("Chat message"); err != nil {
			t.Fatal(err)
		}
		tester.Type("Generate long timeline")
		if err := tester.Click("Send message"); err != nil {
			t.Fatal(err)
		}

		framesCh <- encodeTestSSEFrame(ai.TextDelta("Partial step 1 before stop"))
		synctest.Wait()
		tester.Frame()

		stopBtn, ok := tester.AccessByRole(ui.RoleButton, "Stop")
		if !ok {
			t.Fatalf("expected composer button to morph to Stop while streaming, texts=%v", tester.Texts())
		}
		if stopBtn.Bounds != sendBtnBefore.Bounds {
			t.Fatalf("composer Send -> Stop caused layout shift: before=%+v after=%+v", sendBtnBefore.Bounds, stopBtn.Bounds)
		}

		if err := tester.Click("Stop"); err != nil {
			t.Fatal(err)
		}
		<-canceled
		synctest.Wait()
		tester.Frame()

		sendBtnAfter, ok := tester.AccessByRole(ui.RoleButton, "Send message")
		if !ok || sendBtnAfter.Bounds != sendBtnBefore.Bounds {
			t.Fatalf("composer Stop -> Send message layout mismatch: ok=%v before=%+v after=%+v", ok, sendBtnBefore.Bounds, sendBtnAfter.Bounds)
		}
		if !tester.HasExactText("Stopped") || !tester.HasText("Partial step 1 before stop") {
			t.Fatalf("expected partial aborted turn with Stopped badge, texts=%v", tester.Texts())
		}

		// Unmount subtree, let TextInput's 530ms caret blink settle, and verify zero leaked timers or frames.
		mounted.Set(false)
		tester.Advance(600 * time.Millisecond)
		if n := tester.Timers(); n != 0 {
			t.Fatalf("expected 0 active timers after unmount, got %d", n)
		}
		if tester.FrameRequested() {
			t.Fatal("expected idle window (FrameRequested == false) after unmount")
		}
	})
}

func TestAIChatThreadNilPanics(t *testing.T) {
	defer func() {
		r := recover()
		if r == nil || !strings.Contains(fmt.Sprint(r), "nil *ai.ChatView") {
			t.Fatalf("expected nil *ai.ChatView panic, got %v", r)
		}
	}()
	_ = kit.AIChatThread(nil)
}

func TestAIChatThreadUTF8JSONPreviewTruncation(t *testing.T) {
	// Exercise every byte-alignment offset (0, 1, 2, 3) across 3-byte CJK and 4-byte emoji payloads.
	for pad := range 6 {
		prefix := strings.Repeat("x", pad)
		for _, body := range []string{
			strings.Repeat("中文测试数据", 16),
			strings.Repeat("🚀🔧🧪📦", 24),
			strings.Repeat("a·—✓中🚀", 18),
			strings.Repeat("界", 24), // 24 runes = 72 bytes (<= 72 runes, no truncation)
			strings.Repeat("界", 72), // exact 72 runes (<= 72 runes, no truncation)
			strings.Repeat("界", 73), // 73 runes -> truncated cleanly to 69 runes + "..."
		} {
			raw := fmt.Sprintf(`{"k":"%s%s"}`, prefix, body)
			got := kit.CompactAIJSONPreview(raw)
			if !utf8.ValidString(got) {
				t.Fatalf("CompactAIJSONPreview(%q) produced invalid UTF-8: %q", raw, got)
			}
			if rc := utf8.RuneCountInString(got); rc > 72 {
				t.Fatalf("CompactAIJSONPreview(%q) rune count = %d, want <= 72 (%q)", raw, rc, got)
			}
		}
	}

	// End-to-end UI check: tool pill and approval card render valid UTF-8 for long multi-byte args.
	synctest.Test(t, func(t *testing.T) {
		type noteArgs struct {
			Note string `json:"note"`
		}
		patchTool := ai.DefineTool(ai.ToolSpec[noteArgs, bool]{
			Name:     "propose_patch",
			Approval: ai.RequireApproval,
			Execute:  func(_ context.Context, _ noteArgs) (bool, error) { return true, nil },
		})
		longUTF8Args, _ := json.Marshal(noteArgs{
			Note: "x" + strings.Repeat("中文诊断🚀—", 18),
		})
		transport := ai.TransportFunc(func(ctx context.Context, _ ai.Request) iter.Seq2[ai.Event, error] {
			var buf bytes.Buffer
			buf.Write(encodeTestSSEFrame(ai.ToolCallStart("c-utf8", "propose_patch")))
			buf.Write(encodeTestSSEFrame(ai.ToolCallDone("c-utf8", longUTF8Args)))
			buf.Write(encodeTestSSEFrame(ai.RunFinish(ai.FinishToolCalls, ai.Usage{})))
			buf.WriteString("data: [DONE]\n\n")
			return ai.DecodeSSEEvents(ai.ReadSSE(ctx, bytes.NewReader(buf.Bytes())))
		})

		var chat *ai.ChatView
		tester := ui.NewTesterWith(func() {
			chat = ai.UseChat(transport, ai.SessionOptions{Tools: []ai.Tool{patchTool}})
			kit.AIChatThread(chat, kit.AIChatOptions{Height: 360})
		}, 680, 420, ui.TesterOptions{ReduceMotion: true})
		checkRetained(t, tester)
		tester.Frame()

		if err := chat.Send("Check UTF-8 preview"); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		tester.Frame()

		for _, txt := range tester.Texts() {
			if !utf8.ValidString(txt) {
				t.Fatalf("rendered invalid UTF-8 text node: %q", txt)
			}
		}
	})
}

func TestAIChatThreadOnApproveAndOnDenySkipCallbacksOnError(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		patchTool := ai.DefineTool(ai.ToolSpec[struct{}, bool]{
			Name:     "propose_patch",
			Approval: ai.RequireApproval,
			Execute:  func(_ context.Context, _ struct{}) (bool, error) { return true, nil },
		})
		transport := ai.TransportFunc(func(ctx context.Context, req ai.Request) iter.Seq2[ai.Event, error] {
			var buf bytes.Buffer
			if req.Step == 1 {
				buf.Write(encodeTestSSEFrame(ai.ToolCallStart("c-1", "propose_patch")))
				buf.Write(encodeTestSSEFrame(ai.ToolCallDone("c-1", json.RawMessage(`{}`))))
				buf.Write(encodeTestSSEFrame(ai.RunFinish(ai.FinishToolCalls, ai.Usage{})))
			} else {
				buf.Write(encodeTestSSEFrame(ai.TextDelta("settled")))
				buf.Write(encodeTestSSEFrame(ai.RunFinish(ai.FinishStop, ai.Usage{})))
			}
			buf.WriteString("data: [DONE]\n\n")
			return ai.DecodeSSEEvents(ai.ReadSSE(ctx, bytes.NewReader(buf.Bytes())))
		})

		for _, actionBtn := range []string{"Approve", "Deny"} {
			var approveCalls, denyCalls int
			var chat *ai.ChatView
			sess := ai.NewSession(transport, ai.SessionOptions{Tools: []ai.Tool{patchTool}})
			tester := ui.NewTesterWith(func() {
				chat = ai.UseSession(sess)
				kit.AIChatThread(chat, kit.AIChatOptions{
					Height:    360,
					OnApprove: func(ai.ApprovalRequest) { approveCalls++ },
					OnDeny:    func(ai.ApprovalRequest) { denyCalls++ },
				})
			}, 640, 400, ui.TesterOptions{ReduceMotion: true})
			checkRetained(t, tester)
			tester.Frame()

			if err := chat.Send("trigger approval"); err != nil {
				t.Fatal(err)
			}
			synctest.Wait()
			tester.Frame()

			// Close the underlying session before clicking the mounted button so
			// ApproveTool / DenyTool fails with ai.ErrClosed.
			sess.Close()
			if err := tester.Click(actionBtn); err != nil {
				t.Fatalf("click %s failed: %v", actionBtn, err)
			}
			if approveCalls != 0 || denyCalls != 0 {
				t.Fatalf("action %s invoked callback on error: approve=%d deny=%d", actionBtn, approveCalls, denyCalls)
			}
		}
	})
}
