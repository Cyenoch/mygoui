package uiarc_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	kit "github.com/Cyenoch/mygoui/uiarc"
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

func TestToastDeckStackingHoverExpandF6AndNoErrorBorder(test *testing.T) {
	var window *ui.Context
	tokens := kit.Palette(false, kit.Neutral)
	tester := ui.NewTesterWith(func() {
		kit.ThemeScope(tokens.Theme(), func() {
			window = ui.Current()
			ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(tokens.Background))
			kit.ToastStack(kit.ToastOptions{Position: kit.ToastBottomRight})
		})
	}, 640, 480, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)

	window.AddToast(ui.Toast{ID: "t1", Title: "Oldest note", Description: "Hidden when collapsed", Type: "info", Timeout: -1})
	window.AddToast(ui.Toast{ID: "t2", Title: "Middle note", Description: "Also tucked", Type: "warning", Timeout: -1})
	window.AddToast(ui.Toast{ID: "t3", Title: "Critical error", Description: "Front card", Type: "error", Timeout: -1, Action: "Retry"})
	tester.Frame()

	// Collapsed: front card is below older tucked cards, and error card uses neutral Border (no red border).
	frontRect, okFront := tester.Find("Critical error")
	if !okFront {
		test.Fatal("missing front toast")
	}
	panel, okPanel := tester.AccessByRole(ui.RoleStatus, "Critical error")
	if !okPanel {
		test.Fatal("missing front toast access node")
	}
	// Error card outer border must be neutral gray (R == G == B), never a red danger border.
	frontCard := panel.Bounds
	borderPixel := tester.Image().RGBAAt(int(frontCard.X+frontCard.W/2), int(frontCard.Y))
	if borderPixel.R != borderPixel.G || borderPixel.G != borderPixel.B {
		test.Fatalf("error toast border is tinted instead of neutral gray: %+v", borderPixel)
	}

	// Hovering front card expands the stack, separating tucked cards vertically.
	if err := tester.Hover("Critical error"); err != nil {
		test.Fatal(err)
	}
	tester.Frame()
	midExpanded, okMid := tester.Find("Middle note")
	if !okMid || midExpanded.Y >= frontRect.Y-20 {
		test.Fatalf("expected expanded Middle note above front card: mid=%v front=%v", midExpanded, frontRect)
	}

	// Move pointer away to collapse, then F6 focuses the newest toast's action button.
	tester.MoveTo(ui.Point{X: 10, Y: 10})
	tester.Frame()
	tester.Key(0, ui.KeyF6)
	if !tester.Focused("Retry") {
		test.Fatal("F6 did not focus newest toast action")
	}
	// Closing newest toast via Escape hands focus to Middle note's Dismiss button.
	tester.Key(0, ui.KeyEscape)
	if tester.HasExactText("Critical error") {
		test.Fatal("Escape did not close front toast")
	}
	if !tester.Focused("Dismiss") {
		test.Fatal("closing focused toast did not hand focus to next toast")
	}
}

func TestToastSwipeToDismissAndTopPosition(test *testing.T) {
	var window *ui.Context
	closed := false
	tester := ui.NewTesterWith(func() {
		window = ui.Current()
		kit.ToastStack(kit.ToastOptions{Position: kit.ToastTopCenter})
	}, 600, 400, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)

	window.AddToast(ui.Toast{ID: "top1", Title: "Top notice", Timeout: -1, OnClose: func() { closed = true }})
	tester.Frame()
	r, ok := tester.Find("Top notice")
	if !ok || r.Y > 80 || r.Center().X < 200 || r.Center().X > 400 {
		test.Fatalf("TopCenter toast placed unexpectedly: %v", r)
	}
	// Drag horizontally past threshold to dismiss.
	start := ui.Point{X: r.Center().X, Y: r.Center().Y}
	tester.Drag(start, ui.Point{X: start.X + 180, Y: start.Y})
	tester.Advance(400 * time.Millisecond)
	if !closed || tester.HasExactText("Top notice") {
		test.Fatalf("horizontal swipe did not dismiss toast: closed=%v texts=%v", closed, tester.Texts())
	}
}

func TestToastSwipeUsesCardWidthAndWaitsForSettle(test *testing.T) {
	var window *ui.Context
	closed := 0
	tester := ui.NewTesterWith(func() {
		window = ui.Current()
		kit.ToastStack(kit.ToastOptions{})
	}, 640, 480, ui.TesterOptions{ReduceMotion: false})
	checkRetained(test, tester)
	window.AddToast(ui.Toast{Title: "Saved", Timeout: -1, OnClose: func() { closed++ }})
	tester.Advance(time.Second)
	status, ok := tester.AccessByRole(ui.RoleStatus, "Saved")
	if !ok || status.Bounds.W != 380 {
		test.Fatalf("expected a 380 DIP toast, got %v", status.Bounds)
	}
	start := status.Bounds.Center()
	// 28% of the card width is 106.4 DIPs. Hold before release to remove velocity.
	drag := func(dx float32) {
		end := ui.Point{X: start.X + dx, Y: start.Y}
		tester.Press(start, 0)
		tester.MoveTo(end)
		tester.Advance(200 * time.Millisecond)
		tester.Release(end)
	}
	drag(106)
	tester.Advance(time.Second)
	if closed != 0 || !tester.HasExactText("Saved") {
		test.Fatal("toast closed below threshold")
	}
	drag(-107)
	if closed != 0 {
		test.Fatal("toast closed before settling")
	}
	tester.Advance(time.Second)
	if closed != 1 || tester.HasExactText("Saved") {
		test.Fatalf("expected one dismissal after settling, got %d", closed)
	}
}

func TestToastNarrowViewportSwipeLeft(test *testing.T) {
	var window *ui.Context
	closed := 0
	tester := ui.NewTesterWith(func() {
		window = ui.Current()
		kit.ToastStack(kit.ToastOptions{})
	}, 320, 480, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)
	window.AddToast(ui.Toast{Title: "Saved", Timeout: -1, OnClose: func() { closed++ }})
	tester.Frame()
	status, ok := tester.AccessByRole(ui.RoleStatus, "Saved")
	r := status.Bounds
	if !ok || r.X < 0 || r.X+r.W > 320 || r.Y < 0 || r.Y+r.H > 480 {
		test.Fatalf("toast outside compact viewport: %v", r)
	}
	start := r.Center()
	tester.Drag(start, ui.Point{X: start.X - 128, Y: start.Y})
	tester.Advance(time.Second)
	if closed != 1 || tester.HasExactText("Saved") {
		test.Fatalf("swipe left should dismiss once, got %d closes", closed)
	}
}

func TestToastVisibleCountAndMotionExit(test *testing.T) {
	var window *ui.Context
	tester := ui.NewTesterWith(func() {
		window = ui.Current()
		kit.ToastStack(kit.ToastOptions{
			Position:     kit.ToastBottomRight,
			VisibleCount: 2,
		})
	}, 640, 440, ui.TesterOptions{ReduceMotion: false})
	checkRetained(test, tester)

	window.AddToast(ui.Toast{ID: "v1", Title: "Hidden third", Timeout: -1})
	window.AddToast(ui.Toast{ID: "v2", Title: "Back card", Timeout: -1})
	window.AddToast(ui.Toast{ID: "v3", Title: "Front card", Timeout: -1, Action: "Ok"})
	tester.Advance(600 * time.Millisecond)

	// VisibleCount=2 keeps "Hidden third" hidden instead of jumping on top of "Front card".
	if tester.HasExactText("Hidden third") {
		test.Fatalf("VisibleCount=2 rendered 3rd overflowing toast: %v", tester.Texts())
	}
	frontRect, okFront := tester.Find("Front card")
	backStatus, okBack := tester.AccessByRole(ui.RoleStatus, "Back card")
	if !okFront || !okBack {
		test.Fatalf("expected Front and Back cards visible: front=%v back=%v", okFront, okBack)
	}
	if backStatus.Bounds.Y >= frontRect.Y {
		test.Fatalf("tucked Back card did not stack behind Front card: back=%v front=%v", backStatus.Bounds, frontRect)
	}

	// Hover expands deck so "Back card" separates cleanly above "Front card".
	if err := tester.Hover("Front card"); err != nil {
		test.Fatal(err)
	}
	tester.Advance(400 * time.Millisecond)
	backExp, okBackExp := tester.Find("Back card")
	if !okBackExp || backExp.Y >= frontRect.Y-20 {
		test.Fatalf("hover did not expand Back card cleanly: back=%v front=%v", backExp, frontRect)
	}

	// Dismissing the back card mid-motion preserves its lower depth (never jumps to front Y during exit frames).
	backDismiss, _ := tester.Find("Back card")
	// Click Back card's Dismiss button on the right edge of its row.
	tester.ClickAt(ui.Point{X: backDismiss.X + backDismiss.W - 18, Y: backDismiss.Center().Y})
	tester.Advance(60 * time.Millisecond)
	if midBack, stillVisible := tester.Find("Back card"); stillVisible && midBack.Y > frontRect.Y+4 {
		test.Fatalf("exiting back card jumped in front of Front card mid-exit: midBack=%v front=%v", midBack, frontRect)
	}
	tester.Advance(500 * time.Millisecond)

	// Re-add a back toast, hover-expand -> collapse past 80ms grace -> left swipe Front card to promote "Hidden third".
	frontNow, _ := tester.Find("Front card")
	start := frontNow.Center()
	tester.Drag(start, ui.Point{X: start.X - 180, Y: start.Y})
	tester.Advance(600 * time.Millisecond)
	if tester.HasExactText("Front card") || !tester.HasExactText("Hidden third") {
		test.Fatalf("left swipe did not dismiss Front card and promote Hidden third: %v", tester.Texts())
	}
}
