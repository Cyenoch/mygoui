package mygoui_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	kit "github.com/Cyenoch/mygoui"
	style "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestToastStackReplacesAndRevealsQueuedMessages(test *testing.T) {
	var window *ui.Context
	tester := ui.NewTesterWith(func() {
		window = ui.Current()
		kit.ToastStack(kit.ToastOptions{Style: []style.Attr{style.Width(300)}})
	}, 520, 480, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)
	for _, title := range []string{"First", "Second", "Third", "Fourth"} {
		window.AddToast(ui.Toast{ID: title, Title: title, Timeout: -1})
	}
	tester.Frame()
	if tester.HasExactText("First") || !tester.HasExactText("Second") || !tester.HasExactText("Third") || !tester.HasExactText("Fourth") {
		test.Fatalf("visible stack: %v", tester.Texts())
	}
	window.AddToast(ui.Toast{ID: "Third", Title: "Updated", Timeout: -1})
	window.CloseToast("Fourth")
	tester.Frame()
	if !tester.HasExactText("First") || !tester.HasExactText("Updated") || tester.HasExactText("Third") {
		test.Fatalf("replacement or reveal failed: %v", tester.Texts())
	}
}

func TestToastActionKeepsFocusPauseAndAnnouncement(test *testing.T) {
	var window *ui.Context
	var events []string
	tester := ui.NewTesterWith(func() {
		window = ui.Current()
		kit.ToastStack(kit.ToastOptions{Action: kit.Override{Content: kit.Slot{
			Render: func() ui.Element { return ui.Text("Restore") },
		}}})
	}, 560, 320, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)
	window.AddToast(ui.Toast{
		Title: "Archived", Description: "One file", Timeout: time.Second, Action: "Undo",
		OnAction: func() { events = append(events, "action") },
		OnClose:  func() { events = append(events, "closed") },
	})
	tester.Frame()
	if notices := tester.Announcements(); !slices.Equal(notices, []string{"Archived. One file"}) {
		test.Fatalf("announcements: %v", notices)
	}
	if err := tester.Focus("Undo"); err != nil {
		test.Fatal(err)
	}
	tester.Advance(2 * time.Second)
	if !tester.HasExactText("Restore") || !tester.Focused("Undo") {
		test.Fatal("focused toast timed out or lost custom action")
	}
	tester.Key(0, ui.KeyEnter)
	if !slices.Equal(events, []string{"closed", "action"}) || tester.HasExactText("Archived") {
		test.Fatalf("unexpected action lifecycle: %v", events)
	}
}

func TestToastHoverExpiryAndEscape(test *testing.T) {
	var window *ui.Context
	tester := ui.NewTesterWith(func() {
		window = ui.Current()
		kit.ToastStack(kit.ToastOptions{CloseLabel: "Dismiss"})
	}, 480, 300, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)
	window.AddToast(ui.Toast{Title: "Saved", Timeout: time.Second})
	tester.Frame()
	if err := tester.Hover("Saved"); err != nil {
		test.Fatal(err)
	}
	tester.Advance(2 * time.Second)
	if !tester.HasExactText("Saved") {
		test.Fatal("hover did not pause expiry")
	}
	tester.MoveTo(ui.Point{X: 1, Y: 1})
	tester.Advance(2 * time.Second)
	if tester.HasExactText("Saved") {
		test.Fatal("timeout did not resume")
	}
	window.AddToast(ui.Toast{Title: "Offline", Timeout: -1, Type: "error"})
	tester.Frame()
	if err := tester.Focus("Dismiss"); err != nil {
		test.Fatal(err)
	}
	tester.Key(0, ui.KeyEscape)
	if tester.HasExactText("Offline") {
		test.Fatal("Escape left the focused toast open")
	}
}

func TestCopyButtonReportsActualClipboardResult(test *testing.T) {
	text := ui.NewSignal("First")
	denied := errors.New("clipboard denied")
	var failure error
	tester := ui.NewTesterWith(func() {
		kit.ToastStack(kit.ToastOptions{})
		kit.CopyButton("Copy", text.Peek, kit.CopyOptions{
			Success: "Copied", Failure: "Not copied", OnError: func(err error) { failure = err },
		})
	}, 460, 280, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)
	copyText := func() {
		test.Helper()
		if err := tester.Click("Copy"); err != nil {
			test.Fatal(err)
		}
		tester.Frame()
	}
	copyText()
	if tester.Clipboard() != "First" || !tester.HasExactText("Copied") {
		test.Fatal("successful write missing from clipboard or feedback")
	}
	text.Set("Second")
	tester.FailClipboard(denied)
	copyText()
	if !errors.Is(failure, denied) || !tester.HasExactText("Not copied") || tester.HasExactText("Copied") || tester.Clipboard() != "First" {
		test.Fatal("failed clipboard write was reported as success")
	}
}

func TestCopyButtonRevertsAndCancelsPreviousTimerWithoutToast(test *testing.T) {
	text := ui.NewSignal("alpha")
	tester := ui.NewTesterWith(func() {
		kit.ToastStack(kit.ToastOptions{})
		kit.CopyButton("Copy", text.Peek, kit.CopyOptions{})
	}, 420, 220, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)

	if err := tester.Click("Copy"); err != nil {
		test.Fatal(err)
	}
	tester.Frame()
	if !tester.HasExactText("Copied") || len(tester.Announcements()) != 0 {
		test.Fatalf("expected inline Copied without toast, texts=%v notices=%v", tester.Texts(), tester.Announcements())
	}

	// Repeated click at 1.5s must cancel the first 2s timer and hold Copied past t=2s.
	tester.Advance(1500 * time.Millisecond)
	text.Set("beta")
	if err := tester.Click("Copy"); err != nil {
		test.Fatal(err)
	}
	tester.Frame()
	tester.Advance(1000 * time.Millisecond)
	if !tester.HasExactText("Copied") || tester.Clipboard() != "beta" {
		test.Fatalf("first timer prematurely reset second click: texts=%v clip=%q", tester.Texts(), tester.Clipboard())
	}

	tester.Advance(1200 * time.Millisecond)
	if !tester.HasExactText("Copy") || tester.HasExactText("Copied") {
		test.Fatalf("expected Copy to revert after 2s: texts=%v", tester.Texts())
	}
}

func TestCopyButtonCancelsTimerOnUnmountAndKeepsSmallHeightWithOverride(test *testing.T) {
	show := ui.NewSignal(true)
	tester := ui.NewTesterWith(func() {
		ui.Show(show.Get, func() {
			kit.CopyButton("Copy", func() string { return "payload" }, kit.CopyOptions{
				Button: kit.ButtonOptions{
					Override: kit.Override{Style: []style.Attr{style.MinWidth(96)}},
				},
			})
		})
	}, 320, 140, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)

	btn, found := tester.Find("Copy")
	if !found || btn.H != kit.ControlHeights.Small {
		test.Fatalf("CopyButton with Override.Style height = %v, want %v", btn.H, kit.ControlHeights.Small)
	}
	if err := tester.Click("Copy"); err != nil {
		test.Fatal(err)
	}
	tester.Frame()
	if !tester.HasExactText("Copied") {
		test.Fatal("expected Copied state before unmount")
	}
	show.Set(false)
	tester.Frame()
	tester.Advance(3 * time.Second)
	if tester.HasExactText("Copy") || tester.HasExactText("Copied") {
		test.Fatal("unmounted CopyButton should stay hidden after timer expiry")
	}
}

func BenchmarkToastReplacement(bench *testing.B) {
	var window *ui.Context
	tester := ui.NewTesterWith(func() {
		window = ui.Current()
		kit.ToastStack(kit.ToastOptions{})
	}, 480, 300, ui.TesterOptions{ReduceMotion: true})
	bench.Cleanup(tester.Close)
	bench.ReportAllocs()
	for bench.Loop() {
		window.AddToast(ui.Toast{ID: "sync", Title: "Synced", Timeout: -1})
		tester.Frame()
	}
}
