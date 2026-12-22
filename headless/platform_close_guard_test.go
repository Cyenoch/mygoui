package headless

import (
	"errors"
	"io"
	"os"
	"os/exec"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/apptest"
)

// App.Quit ends the process-wide MyGo loop. Run each scenario in its own
// test process with the document listeners installed before App.Run.
var quitDocs *mygo.Documents[[]byte]
var backupWrites atomic.Int32
var beforeDocuments func(*mygo.QuitEvent)

func TestMain(m *testing.M) {
	if dir := os.Getenv("MYGOUI_QUIT_TEST_DIR"); dir != "" {
		mygo.App.SetPath(mygo.PathUserData, dir)
		if os.Getenv("MYGOUI_QUIT_SCENARIO") == "guard-first" {
			mygo.App.OnBeforeQuit(func(e *mygo.QuitEvent) { beforeDocuments(e) })
		}
		quitDocs = mygo.NewDocuments(mygo.DocumentsOptions[[]byte]{
			Types:      []mygo.DocumentType{{Extensions: []string{"draft"}}},
			NoUntitled: true,
			Read:       io.ReadAll,
			Write: func(w io.Writer, b []byte) error {
				_, err := w.Write(b)
				if err == nil {
					backupWrites.Add(1)
				}
				return err
			},
			Window: func(*mygo.Document[[]byte]) *mygo.Window { return mygo.NewWindow(mygo.WindowOptions{}) },
		})
		os.Exit(apptest.Run(m))
	}
	os.Exit(m.Run())
}

func TestCloseGuardDocumentQuit(t *testing.T) {
	if quitDocs == nil {
		for _, scenario := range []string{"discard", "veto", "edit", "early-veto", "guard-first"} {
			t.Run(scenario, func(t *testing.T) {
				cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestCloseGuardDocumentQuit$", "-test.timeout=15s", "-test.v")
				cmd.Env = append(os.Environ(), "MYGOUI_QUIT_TEST_DIR="+t.TempDir(), "MYGOUI_QUIT_SCENARIO="+scenario)
				if out, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("%v\n%s", err, out)
				}
			})
		}
		return
	}
	scenario := os.Getenv("MYGOUI_QUIT_SCENARIO")
	want := 2
	if scenario != "discard" && scenario != "early-veto" {
		want = 4
	}
	if scenario != "early-veto" {
		quitDocs.New().Set([]byte("unsaved"))
	}
	ended := make(chan struct{})
	var prompts, closed, attempts int
	var first *CloseGuard
	mygo.App.OnBeforeQuit(func(e *mygo.QuitEvent) {
		attempts++
		if scenario == "early-veto" && (attempts == 1 || attempts == 2) {
			e.PreventDefault()
			mygo.App.Quit()
		}
	})
	var guards []*CloseGuard
	for range 2 {
		w := mygo.NewWindow(mygo.WindowOptions{})
		g := NewCloseGuard(CloseGuardOptions{IsDirty: func() bool { return true }})
		if first == nil {
			first = g
		}
		w.OnClose(func(e *mygo.CloseEvent) { g.HandleWindowClose(e, w.Close) })
		w.OnClosed(func() { closed++ })
		guards = append(guards, g)
		mygo.App.OnQuitCanceled(g.HandleQuitCanceled)
	}
	check := func(e *mygo.QuitEvent) {
		for _, g := range guards {
			g.HandleBeforeQuit(e, func(LeavePrompt) LeaveChoice { prompts++; return LeaveDiscard })
		}
	}
	if scenario == "guard-first" {
		beforeDocuments = check
	} else {
		mygo.App.OnBeforeQuit(check)
	}
	if scenario == "veto" || scenario == "edit" {
		mygo.App.OnBeforeQuit(func(e *mygo.QuitEvent) {
			if prompts == 2 && !e.DefaultPrevented() {
				if scenario == "edit" {
					first.MarkEdited()
				}
				e.PreventDefault()
				mygo.App.Quit()
			}
		})
	}
	mygo.App.OnQuit(func() { close(ended) })
	mygo.App.Quit()
	select {
	case <-ended:
		if prompts != want || closed != 2 || (scenario != "early-veto" && backupWrites.Load() == 0) {
			t.Fatalf("prompts=%d closed=%d backups=%d", prompts, closed, backupWrites.Load())
		}
	case <-time.After(5 * time.Second):
		t.Fatal("quit stalled")
	}
}

func TestSaveDialogButtonsAndMapping(t *testing.T) {
	macBtns, saveIdx, discardIdx, cancelIdx := SaveDialogButtons("darwin", "", "", "")
	if !slices.Equal(macBtns, []string{"Save", "Cancel", "Don't Save"}) {
		t.Fatalf("unexpected macOS button order: %v", macBtns)
	}
	if MapSaveDialogButton(saveIdx, saveIdx, discardIdx, cancelIdx) != LeaveSave ||
		MapSaveDialogButton(discardIdx, saveIdx, discardIdx, cancelIdx) != LeaveDiscard ||
		MapSaveDialogButton(cancelIdx, saveIdx, discardIdx, cancelIdx) != LeaveCancel ||
		MapSaveDialogButton(-1, saveIdx, discardIdx, cancelIdx) != LeaveCancel {
		t.Fatal("unexpected macOS button mapping")
	}

	otherBtns, saveIdx, discardIdx, cancelIdx := SaveDialogButtons("windows", "Keep", "Drop", "Abort")
	if !slices.Equal(otherBtns, []string{"Keep", "Drop", "Abort"}) {
		t.Fatalf("unexpected non-macOS button order: %v", otherBtns)
	}
	if MapSaveDialogButton(discardIdx, saveIdx, discardIdx, cancelIdx) != LeaveDiscard {
		t.Fatal("unexpected non-macOS discard mapping")
	}
}

func TestCloseGuardWindowCloseLifecycle(t *testing.T) {
	dirty := false
	var editedMarks []bool
	var saveErr error
	var gotSaveErr error
	var pendingDone func(LeaveChoice)
	confirmCalls := 0
	closedCount := 0

	guard := NewCloseGuard(CloseGuardOptions{
		IsDirty:           func() bool { return dirty },
		SetDirty:          func(v bool) { dirty = v },
		Save:              func() error { return saveErr },
		SetDocumentEdited: func(v bool) { editedMarks = append(editedMarks, v) },
		OnSaveError:       func(err error) { gotSaveErr = err },
		Confirm: func(_ LeavePrompt, done func(LeaveChoice)) {
			confirmCalls++
			pendingDone = done
		},
	})

	fireClose := func() *mygo.CloseEvent {
		ev := &mygo.CloseEvent{}
		guard.HandleWindowClose(ev, func() {
			next := &mygo.CloseEvent{}
			guard.HandleWindowClose(next, nil)
			if !next.DefaultPrevented() {
				closedCount++
			}
		})
		return ev
	}

	// Clean window closes immediately without prompting.
	if ev := fireClose(); ev.DefaultPrevented() || confirmCalls != 0 {
		t.Fatalf("clean close should proceed immediately: prevented=%v confirms=%d", ev.DefaultPrevented(), confirmCalls)
	}

	// Dirty window prevents close and ignores duplicate close while prompt is pending.
	dirty = true
	guard.MarkEdited()
	ev := fireClose()
	if !ev.DefaultPrevented() || !guard.IsPending() || confirmCalls != 1 {
		t.Fatalf("expected prevented pending close: prevented=%v pending=%v confirms=%d", ev.DefaultPrevented(), guard.IsPending(), confirmCalls)
	}
	ev2 := fireClose()
	if !ev2.DefaultPrevented() || confirmCalls != 1 {
		t.Fatal("duplicate close while pending must not stack prompts")
	}

	// Cancel keeps window open and clears pending.
	pendingDone(LeaveCancel)
	pendingDone(LeaveDiscard) // second call must be ignored
	if guard.IsPending() || closedCount != 0 {
		t.Fatalf("cancel should abort close and ignore duplicate done: pending=%v closed=%d", guard.IsPending(), closedCount)
	}

	// Save failure keeps window open and reports error.
	saveErr = errors.New("disk full")
	fireClose()
	pendingDone(LeaveSave)
	if !errors.Is(gotSaveErr, saveErr) || closedCount != 0 || !dirty {
		t.Fatalf("save failure must keep window open: err=%v closed=%d dirty=%v", gotSaveErr, closedCount, dirty)
	}

	// Edit during async Save prevents clearing dirty flag even after Save succeeds.
	saveErr = nil
	fireClose()
	guard.MarkEdited()
	pendingDone(LeaveSave)
	if !dirty || closedCount != 0 {
		t.Fatalf("expected edit during save to keep dirty=true and keep the window open: dirty=%v closed=%d", dirty, closedCount)
	}

	// Normal Save clears dirty and closes.
	fireClose()
	pendingDone(LeaveSave)
	if dirty || closedCount != 1 {
		t.Fatalf("expected successful save to clear dirty and close: dirty=%v closed=%d", dirty, closedCount)
	}
	if len(editedMarks) == 0 || editedMarks[len(editedMarks)-1] != false {
		t.Fatalf("expected final document-edited mark to be false, got %v", editedMarks)
	}
}

func TestCloseGuardQuitAndSessionEnding(t *testing.T) {
	flushed := false
	g := NewCloseGuard(CloseGuardOptions{IsDirty: func() bool { return true }, EmergencyFlush: func() { flushed = true }})
	discard := func(LeavePrompt) LeaveChoice { return LeaveDiscard }
	for _, choice := range []LeaveChoice{LeaveCancel, LeaveSave, LeaveDiscard} {
		event := &mygo.QuitEvent{}
		g.HandleBeforeQuit(event, func(LeavePrompt) LeaveChoice { return choice })
		if event.DefaultPrevented() != (choice != LeaveDiscard) {
			t.Fatalf("unexpected result for %v", choice)
		}
		g.HandleQuitCanceled()
	}
	g.HandleBeforeQuit(&mygo.QuitEvent{}, discard)
	g.MarkEdited()
	closeEvent := &mygo.CloseEvent{Quitting: true}
	g.HandleWindowClose(closeEvent, nil)
	if !closeEvent.DefaultPrevented() {
		t.Fatal("previous discard covered a newer edit")
	}
	ending := &mygo.QuitEvent{SessionEnding: true}
	g.HandleBeforeQuit(ending, nil)
	if !flushed || ending.DefaultPrevented() {
		t.Fatal("session shutdown must flush immediately")
	}
}

func TestCloseGuardEditsDuringSaveAndMissingSave(t *testing.T) {
	var guard *CloseGuard
	opts := CloseGuardOptions{
		IsDirty:  func() bool { return true },
		Confirm:  func(_ LeavePrompt, done func(LeaveChoice)) { done(LeaveSave) },
		SetDirty: func(bool) { t.Fatal("cleared unsaved edits") },
	}
	leave := func() { t.Fatal("left with unsaved edits") }
	NewCloseGuard(opts).RequestLeave(leave)
	opts.Save = func() error {
		guard.MarkEdited()
		guard.RequestLeave(leave)
		return nil
	}
	guard = NewCloseGuard(opts)
	guard.RequestLeave(leave)
	if guard.IsPending() {
		t.Fatal("save never completed")
	}
}

func TestCloseGuardAsyncReplyAfterEdit(t *testing.T) {
	queue := make(chan func(), 2)
	guard := NewCloseGuard(CloseGuardOptions{
		IsDirty:  func() bool { return true },
		Dispatch: func(f func()) { queue <- f },
		Confirm: func(_ LeavePrompt, done func(LeaveChoice)) {
			go done(LeaveDiscard)
		},
	})
	guard.RequestLeave(func() { t.Fatal("stale approval discarded new edits") })
	finish := <-queue
	guard.MarkEdited()
	finish()
	if guard.IsPending() {
		t.Fatal("stale reply left guard pending")
	}
}
