package gallery

import (
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/Cyenoch/mygostack/db"
	"github.com/Cyenoch/mygostack/db/persist"
	"github.com/egoist/mygo/ui"
)

func clickGalleryTarget(t *testing.T, tester *ui.Tester, label string) {
	t.Helper()
	if err := tester.Click(label); err == nil {
		return
	}
	for _, dy := range []float32{240, 240, 240, -480, -480} {
		tester.Scroll(ui.Point{X: 720, Y: 450}, 0, dy)
		tester.Frame()
		if err := tester.Click(label); err == nil {
			return
		}
	}
	if err := tester.Click(label); err != nil {
		t.Fatalf("click %q failed: %v (texts=%v)", label, err, tester.Texts())
	}
}

func TestAICopilotPanelToolApprovalAndDenialFlow(t *testing.T) {
	tester := ui.NewTesterWith(func() {
		viewWithOptions(Options{Section: "Blocks", Page: "AICopilotPanel"}, nil, stackServicesOptions{memoryPrefs: true})
	}, 1440, 1080, ui.TesterOptions{ReduceMotion: true})
	defer func() {
		tester.Close()
		assertCleanDiagnostics(t, tester)
	}()
	tester.Frame()

	// Switch to Patch mode and request a patch.
	clickGalleryTarget(t, tester, "Patch")
	clickGalleryTarget(t, tester, "Explain latency spike")
	tester.Frame()

	for _, want := range []string{"[Hydrogen 4 · Patch]", "Needs approval", "Approval required", "propose_patch"} {
		if !tester.HasText(want) {
			t.Fatalf("missing %q while propose_patch awaits approval, texts=%v", want, tester.Texts())
		}
	}

	// Reject first proposal via the DiffViewer approval bar.
	clickGalleryTarget(t, tester, "Reject")
	tester.Frame()
	if !tester.HasExactText("Rejected") || !tester.HasExactText("Denied") {
		t.Fatalf("expected Rejected diff badge and Denied tool pill after Reject, texts=%v", tester.Texts())
	}
	if !tester.HasText("Discarded proposed patch; keeping current health.go handler unchanged.") {
		t.Fatalf("expected assistant continuation after Reject, texts=%v", tester.Texts())
	}

	// Request a second patch and approve via inline Approve button inside AIChatThread.
	clickGalleryTarget(t, tester, "Explain latency spike")
	tester.Frame()
	clickGalleryTarget(t, tester, "Approve")
	tester.Frame()

	if !tester.HasExactText("Applied") || !tester.HasExactText("Done") {
		t.Fatalf("expected Applied diff badge and Done tool pill after Approve, texts=%v", tester.Texts())
	}
	if !tester.HasText("Applied bounded 50ms probe timeout") {
		t.Fatalf("expected assistant continuation after Approve, texts=%v", tester.Texts())
	}

	// Switch back to Ask mode and confirm CodeBlock now holds the committed patched handler.
	clickGalleryTarget(t, tester, "Ask")
	tester.Frame()
	if !tester.HasText("probePool(ctx)") {
		t.Fatalf("expected committed health.go CodeBlock to contain approved probePool(ctx) patch, texts=%v", tester.Texts())
	}

	// Verify zero raw Go API identifiers in any clickable UI button.
	for _, info := range tester.AccessAll() {
		if info.Role == ui.RoleButton && (strings.Contains(info.Name, "ApproveTool") || strings.Contains(info.Name, "DenyTool") || strings.Contains(info.Name, "UseChat")) {
			t.Fatalf("clickable button exposed raw Go API symbol: %q", info.Name)
		}
	}
}

func TestPromptStudioStreamingParametersAndMidStreamStop(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tester := ui.NewTesterWith(func() {
			viewWithOptions(Options{Section: "Blocks", Page: "PromptStudio"}, nil, stackServicesOptions{memoryPrefs: true})
		}, 1440, 1000, ui.TesterOptions{ReduceMotion: true})
		tester.Frame()

		if !tester.HasExactText("Prod: v1 · 0 tok") {
			tester.Close()
			t.Fatalf("expected initial 0 tok readout, texts=%v", tester.Texts())
		}

		// Edit Topic variable and switch to v1 (Prod) system prompt.
		clickGalleryTarget(t, tester, "Topic variable")
		tester.Key(ui.Cmd, ui.KeyA)
		tester.Key(0, ui.KeyBackspace)
		tester.Type("wal lock contention")
		clickGalleryTarget(t, tester, "v1 (Prod)")
		tester.Frame()

		// Start streaming and catch it mid-flight on chunk 1 before 18ms timers fire.
		clickGalleryTarget(t, tester, "Run prompt")
		synctest.Wait()
		tester.Frame()

		if _, ok := tester.AccessByRole(ui.RoleButton, "Stop"); !ok {
			tester.Close()
			t.Fatalf("expected Run prompt button to morph into Stop while streaming, texts=%v", tester.Texts())
		}
		if !tester.HasText("[Hydrogen 4 · temp=0.3 · max=1024]") || tester.HasExactText("Prod: v1 · 0 tok") {
			tester.Close()
			t.Fatalf("expected live streaming header and non-zero OutputTokens mid-stream, texts=%v", tester.Texts())
		}

		// Abort mid-stream via Stop and prove later chunks never arrive.
		clickGalleryTarget(t, tester, "Stop")
		synctest.Wait()
		tester.Frame()

		if _, ok := tester.AccessByRole(ui.RoleButton, "Run prompt"); !ok {
			tester.Close()
			t.Fatalf("expected button to restore Run prompt after Stop, texts=%v", tester.Texts())
		}
		time.Sleep(250 * time.Millisecond)
		synctest.Wait()
		tester.Frame()
		if tester.HasText("System rule applied:") {
			tester.Close()
			t.Fatalf("aborted stream continued emitting trailing segments after Stop: %v", tester.Texts())
		}
		if !tester.HasText("[Hydrogen 4 · temp=0.3 · max=1024]") {
			tester.Close()
			t.Fatalf("partial streamed text was lost after Stop: %v", tester.Texts())
		}

		// Run a second stream all the way to completion.
		clickGalleryTarget(t, tester, "Run prompt")
		time.Sleep(300 * time.Millisecond)
		synctest.Wait()
		tester.Frame()

		if _, ok := tester.AccessByRole(ui.RoleButton, "Run prompt"); !ok {
			tester.Close()
			t.Fatalf("expected stream to settle back to Run prompt, texts=%v", tester.Texts())
		}
		if !tester.HasText("wal lock contention") || !tester.HasText("System rule applied: You are a concise incident responder.") {
			tester.Close()
			t.Fatalf("expected full interpolated prompt and v1 system prompt in settled output, texts=%v", tester.Texts())
		}

		tester.Advance(600 * time.Millisecond)
		tester.Close()
		assertCleanDiagnostics(t, tester)
	})
}

func TestAIWorkbenchPerThreadIsolationToolTraceUsageAndPersistence(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		sharedBackend := persist.NewMemory()
		store1 := db.NewStore(sharedBackend)

		tester1 := ui.NewTesterWith(func() {
			viewWithOptions(Options{Section: "Screens", Page: "AIWorkbench"}, nil, stackServicesOptions{prefs: store1})
		}, 1440, 1080, ui.TesterOptions{ReduceMotion: true})
		synctest.Wait()
		tester1.Frame()

		// Thread 1 starts with its real PartToolCall trace steps (trace_query 42ms, read_file 14ms).
		for _, want := range []string{"pool_guard.go", "trace_query", "42ms", "read_file", "14ms"} {
			if !tester1.HasText(want) {
				tester1.Close()
				t.Fatalf("missing initial Thread 1 trace/artifact %q, texts=%v", want, tester1.Texts())
			}
		}

		// Stage a patch on Thread 1 so Thread 1 pauses in PhaseAwaitingApproval.
		clickGalleryTarget(t, tester1, "Stage patch")
		synctest.Wait()
		tester1.Frame()

		if !tester1.HasText("Approval required") || !tester1.HasText("apply_workspace_patch") {
			tester1.Close()
			t.Fatalf("expected Thread 1 to pause in PhaseAwaitingApproval for apply_workspace_patch, texts=%v", tester1.Texts())
		}

		// Switch to Thread 2 ("SQLite WAL lock audit") while Thread 1 is paused:
		// zero approval banners, zero Applied bleed, and Thread 2's own tool traces appear.
		clickGalleryTarget(t, tester1, "SQLite WAL lock audit")
		synctest.Wait()
		tester1.Frame()

		for _, want := range []string{"store.go", "grep_search", "19ms", "inspect_schema", "23ms"} {
			if !tester1.HasText(want) {
				tester1.Close()
				t.Fatalf("Thread 2 missing %q, texts=%v", want, tester1.Texts())
			}
		}
		for _, leaked := range []string{"Approval required", "trace_query", "Applied"} {
			if tester1.HasExactText(leaked) {
				tester1.Close()
				t.Fatalf("Thread 1 state %q leaked into Thread 2, texts=%v", leaked, tester1.Texts())
			}
		}

		// Run benchmark on Thread 2 and inspect Raw JSON + Token budget.
		clickGalleryTarget(t, tester1, "Run benchmark")
		synctest.Wait()
		tester1.Frame()
		if !tester1.HasText("run_benchmark") {
			tester1.Close()
			t.Fatalf("expected run_benchmark PartToolCall in Thread 2 Tool trace, texts=%v", tester1.Texts())
		}

		clickGalleryTarget(t, tester1, "Raw JSON")
		tester1.Frame()
		if !tester1.HasText("run_benchmark") {
			tester1.Close()
			t.Fatalf("expected Raw JSON trace viewer to display typed PartToolCall steps, texts=%v", tester1.Texts())
		}
		clickGalleryTarget(t, tester1, "Steps")
		tester1.Frame()

		clickGalleryTarget(t, tester1, "Token budget")
		tester1.Frame()
		if !tester1.HasText("Context window") || !tester1.HasExactText("3") {
			tester1.Close()
			t.Fatalf("expected Token budget UsageMeter and 3 trace steps on Thread 2, texts=%v", tester1.Texts())
		}
		clickGalleryTarget(t, tester1, "Tool trace")
		tester1.Frame()

		// Return to Thread 1: its pending approval survived the thread switch intact.
		clickGalleryTarget(t, tester1, "Checkout latency trace")
		synctest.Wait()
		tester1.Frame()
		if !tester1.HasText("Approval required") {
			tester1.Close()
			t.Fatalf("Thread 1 lost its paused approval state across thread switch, texts=%v", tester1.Texts())
		}

		// Approve Thread 1's patch -> Thread 1 transitions to Applied while Thread 2 remains unapplied.
		clickGalleryTarget(t, tester1, "Approve")
		synctest.Wait()
		tester1.Frame()
		if !tester1.HasExactText("Applied") {
			tester1.Close()
			t.Fatalf("expected Thread 1 artifact button to show Applied after approval, texts=%v", tester1.Texts())
		}

		clickGalleryTarget(t, tester1, "SQLite WAL lock audit")
		synctest.Wait()
		tester1.Frame()
		if tester1.HasExactText("Applied") {
			tester1.Close()
			t.Fatalf("Thread 1 Applied state leaked into Thread 2 after approval, texts=%v", tester1.Texts())
		}

		tester1.Close()
		synctest.Wait()
		assertCleanDiagnostics(t, tester1)

		// Remount AIWorkbench against a second Store sharing the same persistence backend
		// to verify WithStateSignal restores Thread 1's persisted Snapshot.
		store2 := db.NewStore(sharedBackend)
		tester2 := ui.NewTesterWith(func() {
			viewWithOptions(Options{Section: "Screens", Page: "AIWorkbench"}, nil, stackServicesOptions{prefs: store2})
		}, 1440, 1080, ui.TesterOptions{ReduceMotion: true})
		synctest.Wait()
		tester2.Frame()

		if !tester2.HasExactText("Applied") || !tester2.HasText("apply_workspace_patch") {
			tester2.Close()
			t.Fatalf("remounted AIWorkbench did not hydrate persisted Thread 1 Snapshot, texts=%v", tester2.Texts())
		}

		tester2.Close()
		synctest.Wait()
		assertCleanDiagnostics(t, tester2)
	})
}

func withLiveGalleryStreamMode(t *testing.T, stepDelay time.Duration) {
	t.Helper()
	galleryStreamOverrideMu.Lock()
	galleryStreamOverrideFn = func() (galleryStreamMode, bool) {
		return galleryStreamMode{stepDelay: stepDelay, headless: false}, true
	}
	galleryStreamOverrideMu.Unlock()
	t.Cleanup(func() {
		galleryStreamOverrideMu.Lock()
		galleryStreamOverrideFn = nil
		galleryStreamOverrideMu.Unlock()
	})
}

func TestAICopilotPanelLiveStreamingCadence(t *testing.T) {
	withLiveGalleryStreamMode(t, 14*time.Millisecond)
	synctest.Test(t, func(t *testing.T) {
		tester := ui.NewTesterWith(func() {
			viewWithOptions(Options{Section: "Blocks", Page: "AICopilotPanel"}, nil, stackServicesOptions{memoryPrefs: true})
		}, 1440, 1080, ui.TesterOptions{ReduceMotion: true})
		tester.Frame()

		clickGalleryTarget(t, tester, "Explain latency spike")
		synctest.Wait()
		tester.Frame()

		// Before advancing the 14ms SSE chunk timer, the turn must still be in flight
		// with the composer button morphed to Stop (proving stepDelay was captured on main thread).
		if _, ok := tester.AccessByRole(ui.RoleButton, "Stop"); !ok {
			tester.Close()
			t.Fatalf("expected live 14ms stream to remain in flight before timer fires, texts=%v", tester.Texts())
		}

		time.Sleep(40 * time.Millisecond)
		synctest.Wait()
		tester.Frame()

		if _, ok := tester.AccessByRole(ui.RoleButton, "Send message"); !ok {
			tester.Close()
			t.Fatalf("expected live stream to settle back to Send message after 40ms, texts=%v", tester.Texts())
		}
		if !tester.HasText("[Hydrogen 4 · Ask]") {
			tester.Close()
			t.Fatalf("missing settled Copilot reply after live cadence run, texts=%v", tester.Texts())
		}

		tester.Close()
		synctest.Wait()
		assertCleanDiagnostics(t, tester)
	})
}

func TestAIWorkbenchArtifactStageAndApplyPatchButtonLifecycle(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tester := ui.NewTesterWith(func() {
			viewWithOptions(Options{Section: "Screens", Page: "AIWorkbench"}, nil, stackServicesOptions{memoryPrefs: true})
		}, 1440, 1080, ui.TesterOptions{ReduceMotion: true})
		synctest.Wait()
		tester.Frame()

		// Idle artifact button starts as "Stage patch" (never "Apply patch" from idle).
		if _, ok := tester.AccessByRole(ui.RoleButton, "Stage patch"); !ok {
			tester.Close()
			t.Fatalf("expected idle artifact button labeled Stage patch, texts=%v", tester.Texts())
		}
		if _, ok := tester.AccessByRole(ui.RoleButton, "Apply patch"); ok {
			tester.Close()
			t.Fatal("unexpected Apply patch button while idle with no pending approval")
		}

		// Stage -> Reject -> returns cleanly to Stage patch.
		clickGalleryTarget(t, tester, "Stage patch")
		synctest.Wait()
		tester.Frame()
		if _, ok := tester.AccessByRole(ui.RoleButton, "Apply patch"); !ok {
			tester.Close()
			t.Fatalf("expected artifact button to morph to Apply patch while awaiting approval, texts=%v", tester.Texts())
		}
		clickGalleryTarget(t, tester, "Reject")
		synctest.Wait()
		tester.Frame()
		if _, ok := tester.AccessByRole(ui.RoleButton, "Stage patch"); !ok {
			tester.Close()
			t.Fatalf("expected artifact button to return to Stage patch after Reject, texts=%v", tester.Texts())
		}

		// Stage -> Apply patch via the artifact bar button -> transitions to disabled Applied.
		clickGalleryTarget(t, tester, "Stage patch")
		synctest.Wait()
		tester.Frame()
		clickGalleryTarget(t, tester, "Apply patch")
		synctest.Wait()
		tester.Frame()

		appliedBtn, ok := tester.AccessByRole(ui.RoleButton, "Applied")
		if !ok || !appliedBtn.Disabled {
			tester.Close()
			t.Fatalf("expected disabled Applied artifact button after Apply patch, got ok=%v info=%+v", ok, appliedBtn)
		}

		tester.Close()
		synctest.Wait()
		assertCleanDiagnostics(t, tester)
	})
}

func TestAIWorkbenchLiveConcurrentSendAndThreadMutationsNoRace(t *testing.T) {
	withLiveGalleryStreamMode(t, 14*time.Millisecond)
	synctest.Test(t, func(t *testing.T) {
		tester := ui.NewTesterWith(func() {
			viewWithOptions(Options{Section: "Screens", Page: "AIWorkbench"}, nil, stackServicesOptions{memoryPrefs: true})
		}, 1440, 1080, ui.TesterOptions{ReduceMotion: true})
		synctest.Wait()
		tester.Frame()

		// Start a paced background stream on Thread 1.
		clickGalleryTarget(t, tester, "Explain trace")
		synctest.Wait()
		tester.Frame()
		if _, ok := tester.AccessByRole(ui.RoleButton, "Stop"); !ok {
			tester.Close()
			t.Fatalf("expected Thread 1 stream in flight during live 14ms cadence, texts=%v", tester.Texts())
		}

		// Concurrently mutate threads.Set on the UI main thread while Thread 1's worker goroutine streams:
		// 1) createNewThread + start a second concurrent worker stream
		clickGalleryTarget(t, tester, "New thread")
		tester.Frame()
		clickGalleryTarget(t, tester, "Run benchmark")

		// 2) Rename active thread while both worker goroutines are active
		clickGalleryTarget(t, tester, "Rename")
		tester.Frame()
		clickGalleryTarget(t, tester, "Session title")
		tester.Key(ui.Cmd, ui.KeyA)
		tester.Key(0, ui.KeyBackspace)
		tester.Type("Concurrent diagnostic session")
		clickGalleryTarget(t, tester, "Save title")
		tester.Frame()

		// 3) Switch to Thread 4 and delete it while background streams continue
		clickGalleryTarget(t, tester, "Sidebar focus ring fix")
		tester.Frame()
		clickGalleryTarget(t, tester, "Delete")
		tester.Frame()

		// Advance fake clock so all concurrent background streams finish cleanly.
		time.Sleep(120 * time.Millisecond)
		synctest.Wait()
		tester.Frame()

		clickGalleryTarget(t, tester, "Checkout latency trace")
		synctest.Wait()
		tester.Frame()
		if !tester.HasText("Verified trace spans on pool_guard.go") {
			tester.Close()
			t.Fatalf("expected Thread 1 background stream to finish cleanly without race, texts=%v", tester.Texts())
		}

		tester.Advance(600 * time.Millisecond)
		tester.Close()
		synctest.Wait()
		assertCleanDiagnostics(t, tester)
	})
}
