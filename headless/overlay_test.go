package headless

import (
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func boolPtr(v bool) *bool { return &v }

func TestDialogDefaultBehaviorAndCancel(t *testing.T) {
	open := ui.NewSignal(false)
	bgClicks := 0
	var reasons []ChangeReason
	cancelClose := false

	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(400), s.Height(300), s.Padding(12), s.Gap(8)).Children(func() {
			ui.ButtonBase().Label("Background").Style(s.Width(100), s.Height(32)).
				OnClick(func() { bgClicks++ })

			d := Dialog(open, DialogOptions{
				OnOpenChange: func(next bool, details *ChangeDetails) {
					reasons = append(reasons, details.Reason)
					if !next && cancelClose {
						details.Cancel()
					}
				},
			})
			d.Trigger("Open Dialog").Style(s.Width(120), s.Height(32))
			d.Portal(func(backdrop, popup ui.Element) {
				popup.Style(s.Width(200), s.Height(140), s.Padding(12), s.Gap(8))
				d.Title("Settings")
				d.Description("Update preferences")
				d.Close("Done").Style(s.Width(80), s.Height(32))
			})
		})
	}, 400, 300)
	tt.Frame()

	trig, ok := tt.AccessByRole(ui.RoleButton, "Open Dialog")
	if !ok {
		t.Fatal("missing dialog trigger")
	}
	if trig.HasPopup != ui.PopupDialog || trig.Expanded {
		t.Fatalf("unexpected trigger state before open: hasPopup=%v expanded=%v", trig.HasPopup, trig.Expanded)
	}

	if err := tt.Click("Open Dialog"); err != nil {
		t.Fatal(err)
	}
	if !open.Peek() {
		t.Fatal("expected dialog open")
	}
	if trig, ok = tt.AccessByRole(ui.RoleButton, "Open Dialog"); ok && !trig.Expanded {
		t.Fatal("expected trigger Expanded=true while open")
	}
	dlg, ok := tt.AccessByRole(ui.RoleDialog, "Settings")
	if !ok {
		t.Fatalf("expected RoleDialog named Settings, got %+v", tt.AccessAll())
	}
	if !slices.Contains(dlg.DescribedBy, "Update preferences") {
		t.Fatalf("expected dialog DescribedBy description, got %+v", dlg.DescribedBy)
	}
	if !tt.Focused("Done") {
		t.Fatal("expected initial focus on Done button inside modal dialog")
	}

	// Background click should be blocked and dismiss dialog (outside click via DialogBase).
	bgRect, ok := tt.Find("Background")
	if !ok {
		t.Fatal("missing Background button")
	}

	// Cancel dismissal keeps DialogBase mounted.
	cancelClose = true
	tt.Key(0, ui.KeyEscape)
	if !open.Peek() {
		t.Fatal("expected canceled Escape to keep dialog open")
	}
	if !tt.HasText("Settings") {
		t.Fatal("expected dialog to remain mounted after canceled close")
	}

	// Allow dismissal via Escape.
	cancelClose = false
	tt.Key(0, ui.KeyEscape)
	if open.Peek() {
		t.Fatal("expected Escape to close dialog")
	}
	if !tt.Focused("Open Dialog") {
		t.Fatal("expected focus returned to trigger on close")
	}

	// Outside press closes dialog without activating background button.
	if err := tt.Click("Open Dialog"); err != nil {
		t.Fatal(err)
	}
	tt.ClickAt(bgRect.Center())
	if open.Peek() {
		t.Fatal("expected outside click to close dialog")
	}
	if bgClicks != 0 {
		t.Fatalf("expected modal dialog to block background click, got %d", bgClicks)
	}
	if !slices.Contains(reasons, ReasonTriggerPress) || !slices.Contains(reasons, ReasonDismiss) {
		t.Fatalf("unexpected reasons: %v", reasons)
	}
}

func TestDialogOptionsAndNested(t *testing.T) {
	open := ui.NewSignal(false)
	nested := ui.NewSignal(false)
	nonModal := ui.NewSignal(false)
	bgClicks := 0
	var reasons []ChangeReason

	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(400), s.Height(300), s.Padding(12), s.Gap(8)).Children(func() {
			ui.ButtonBase().Label("BG").Style(s.Width(80), s.Height(32)).OnClick(func() { bgClicks++ })

			d := Dialog(open, DialogOptions{
				DisablePointerDismissal: true,
				OnOpenChange: func(_ bool, details *ChangeDetails) {
					reasons = append(reasons, details.Reason)
				},
			})
			d.Trigger("Open Parent").Style(s.Width(100), s.Height(32))
			d.Portal(func(backdrop, popup ui.Element) {
				popup.Style(s.Width(240), s.Height(160))
				d.Title("Parent")
				n := Dialog(nested)
				n.Trigger("Open Child").Style(s.Width(100), s.Height(32))
				n.Portal(func(backdrop, popup ui.Element) {
					popup.Style(s.Width(160), s.Height(100))
					n.Title("Child")
					n.Close("Close Child").Style(s.Width(80), s.Height(32))
				})
				d.Close("Close Parent").Style(s.Width(80), s.Height(32))
			})

			nm := Dialog(nonModal, DialogOptions{Modal: boolPtr(false)})
			nm.Trigger("Open NonModal").Style(s.Width(120), s.Height(32))
			nm.Portal(func(backdrop, popup ui.Element) {
				popup.Style(s.Width(160), s.Height(80))
				nm.Title("Floating")
			})
		})
	}, 400, 300)
	tt.Frame()

	// DisablePointerDismissal ignores backdrop click.
	if err := tt.Click("Open Parent"); err != nil {
		t.Fatal(err)
	}
	tt.ClickAt(ui.Point{X: 390, Y: 290})
	if !open.Peek() {
		t.Fatal("expected DisablePointerDismissal to ignore backdrop click")
	}

	// Nested dialog: Escape closes child first, then parent.
	if err := tt.Click("Open Child"); err != nil {
		t.Fatal(err)
	}
	if !nested.Peek() {
		t.Fatal("expected child dialog open")
	}
	tt.Key(0, ui.KeyEscape)
	if nested.Peek() || !open.Peek() {
		t.Fatalf("expected first Escape to close only child: child=%v parent=%v", nested.Peek(), open.Peek())
	}
	tt.Key(0, ui.KeyEscape)
	if open.Peek() {
		t.Fatal("expected second Escape to close parent")
	}
	if !slices.Contains(reasons, ReasonEscapeKey) {
		t.Fatalf("expected ReasonEscapeKey on parent close, got %v", reasons)
	}

	// Non-modal dialog leaves background clickable.
	if err := tt.Click("Open NonModal"); err != nil {
		t.Fatal(err)
	}
	if !nonModal.Peek() {
		t.Fatal("expected non-modal dialog open")
	}
	if err := tt.Click("BG"); err != nil {
		t.Fatal(err)
	}
	if bgClicks != 1 {
		t.Fatalf("expected background click to pass through non-modal dialog, got %d", bgClicks)
	}
}

func TestAlertDialogNeverDismissesOutside(t *testing.T) {
	open := ui.NewSignal(false)
	strictOpen := ui.NewSignal(false)
	bgClicks := 0
	var reasons []ChangeReason

	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(400), s.Height(300), s.Padding(12), s.Gap(8)).Children(func() {
			ui.ButtonBase().Label("Danger BG").Style(s.Width(100), s.Height(32)).OnClick(func() { bgClicks++ })

			a := AlertDialog(open, AlertDialogOptions{
				OnOpenChange: func(_ bool, details *ChangeDetails) {
					reasons = append(reasons, details.Reason)
				},
			})
			a.Trigger("Delete").Style(s.Width(100), s.Height(32))
			a.Portal(func(backdrop, popup ui.Element) {
				popup.Style(s.Width(240), s.Height(140))
				a.Title("Delete item?")
				a.Description("This cannot be undone.")
				a.Close("Cancel").Style(s.Width(80), s.Height(32))
			})

			sa := AlertDialog(strictOpen, AlertDialogOptions{DisableEscapeDismissal: true})
			sa.Trigger("Strict").Style(s.Width(100), s.Height(32))
			sa.Portal(func(backdrop, popup ui.Element) {
				popup.Style(s.Width(220), s.Height(120))
				sa.Title("Confirm")
				sa.Close("OK").Style(s.Width(80), s.Height(32))
			})
		})
	}, 400, 300)
	tt.Frame()

	bgRect, _ := tt.Find("Danger BG")
	if err := tt.Click("Delete"); err != nil {
		t.Fatal(err)
	}
	dlg, ok := tt.AccessByRole(ui.RoleAlertDialog, "Delete item?")
	if !ok {
		t.Fatalf("expected RoleAlertDialog, got %+v", tt.AccessAll())
	}
	if !slices.Contains(dlg.DescribedBy, "This cannot be undone.") {
		t.Fatalf("expected AlertDialog DescribedBy, got %+v", dlg.DescribedBy)
	}

	// Clicking backdrop or over background button must NOT close AlertDialog or click through.
	tt.ClickAt(bgRect.Center())
	tt.ClickAt(ui.Point{X: 390, Y: 290})
	if !open.Peek() {
		t.Fatal("AlertDialog must not close on outside/backdrop click")
	}
	if bgClicks != 0 {
		t.Fatalf("AlertDialog must block background clicks, got %d", bgClicks)
	}

	// Explicit Close button dismisses.
	if err := tt.Click("Cancel"); err != nil {
		t.Fatal(err)
	}
	if open.Peek() {
		t.Fatal("expected Close button to dismiss AlertDialog")
	}
	if !slices.Contains(reasons, ReasonClosePress) {
		t.Fatalf("expected ReasonClosePress, got %v", reasons)
	}

	// DisableEscapeDismissal ignores Escape completely.
	if err := tt.Click("Strict"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEscape)
	tt.ClickAt(ui.Point{X: 390, Y: 290})
	if !strictOpen.Peek() {
		t.Fatal("strict AlertDialog must ignore Escape and backdrop clicks")
	}
	if err := tt.Click("OK"); err != nil {
		t.Fatal(err)
	}
	if strictOpen.Peek() {
		t.Fatal("expected OK to close strict AlertDialog")
	}
}

func TestAlertActionAndEscapeRefusal(t *testing.T) {
	open := ui.NewSignal(true)
	refuse := true
	var reasons []ChangeReason
	actions := 0
	tt := ui.NewTester(func() {
		alert := AlertDialog(open, AlertDialogOptions{OnOpenChange: func(_ bool, details *ChangeDetails) {
			reasons = append(reasons, details.Reason)
			if refuse {
				details.Cancel()
			}
		}})
		alert.Portal(func(_, panel ui.Element) {
			panel.Style(s.Width(200), s.Height(120))
			button := ui.ButtonBase().Label("Proceed").Style(s.Width(100), s.Height(32))
			alert.Action(button, func() {
				if open.Peek() {
					t.Error("action ran before closing")
				}
				actions++
			})
		})
	}, 400, 300)
	defer tt.Close()
	tt.Frame()
	tt.ClickAt(ui.Point{X: 4, Y: 4})
	if err := tt.Click("Proceed"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEscape)
	if !open.Peek() || actions != 0 || !slices.Equal(reasons, []ChangeReason{ReasonClosePress, ReasonEscapeKey}) {
		t.Fatalf("refused alert: open=%v actions=%d reasons=%v", open.Peek(), actions, reasons)
	}
	refuse = false
	if err := tt.Click("Proceed"); err != nil {
		t.Fatal(err)
	}
	if open.Peek() || actions != 1 {
		t.Fatalf("accepted action: open=%v actions=%d", open.Peek(), actions)
	}
}

func TestDrawerAnimatedDismissThresholdAndRefusal(t *testing.T) {
	open := ui.NewSignal(true)
	var drawer DrawerParts
	requests := 0
	tt := ui.NewTesterWith(func() {
		drawer = Drawer(open, DrawerOptions{
			SwipeDismiss: &SwipeDismissOptions{
				MinDistance: 72, Fraction: .28, Overshoot: 32,
				Animation: ui.Animation{Duration: 200 * time.Millisecond},
			},
			OnOpenChange: func(_ bool, details *ChangeDetails) {
				requests++
				if details.Reason != ReasonSwipe {
					t.Errorf("unexpected reason %v", details.Reason)
				}
				if requests == 1 {
					details.Cancel()
				}
			},
		})
		drawer.Portal(func(backdrop, panel ui.Element) {
			backdrop.Style(s.Justify(s.End))
			panel.Style(s.Height(200), s.Width(400))
		})
	}, 400, 400, ui.TesterOptions{ReduceMotion: false})
	defer tt.Close()
	tt.Frame()
	start := ui.Point{X: 200, Y: 220}
	drag := func(distance float32) {
		end := ui.Point{X: start.X, Y: start.Y + distance}
		tt.Press(start, 0)
		tt.MoveTo(end)
		tt.Advance(200 * time.Millisecond)
		tt.Release(end)
	}
	drag(71)
	tt.Advance(time.Second)
	if requests != 0 || drawer.SwipeOffset().Peek() != 0 {
		t.Fatalf("short drag: requests=%d offset=%v", requests, drawer.SwipeOffset().Peek())
	}
	// Catch the outgoing panel, then cancel the second press.
	drag(72)
	tt.Advance(32 * time.Millisecond)
	caught := ui.Point{X: 200, Y: start.Y + drawer.SwipeOffset().Peek()}
	tt.Press(caught, 0)
	tt.CancelPress()
	tt.Advance(time.Second)
	if requests != 0 || drawer.SwipeOffset().Peek() != 0 {
		t.Fatalf("interrupted dismissal: requests=%d offset=%v", requests, drawer.SwipeOffset().Peek())
	}
	drag(72)
	if requests != 0 {
		t.Fatal("dismissal requested before settling")
	}
	tt.Advance(2 * time.Second)
	if requests != 1 || !open.Peek() || drawer.SwipeOffset().Peek() != 0 {
		t.Fatalf("refusal: requests=%d open=%v offset=%v", requests, open.Peek(), drawer.SwipeOffset().Peek())
	}
	drag(72)
	tt.Advance(time.Second)
	if requests != 2 || open.Peek() {
		t.Fatalf("second swipe: requests=%d open=%v", requests, open.Peek())
	}
}

func TestDrawerSwipeDirectionsAndVelocity(t *testing.T) {
	open := ui.NewSignal(false)
	var panel ui.Element
	var reasons []ChangeReason
	var progress float32

	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(400), s.Height(400)).Children(func() {
			d := Drawer(open, DrawerOptions{
				SwipeDirection: SwipeDown,
				OnOpenChange: func(_ bool, details *ChangeDetails) {
					reasons = append(reasons, details.Reason)
				},
			})
			d.Trigger("Open Drawer").Style(s.Width(120), s.Height(32))
			d.SwipeArea().Style(s.Width(400), s.Height(40))
			d.Portal(func(backdrop, popup ui.Element) {
				backdrop.Style(s.Justify(s.End))
				panel = popup.Style(s.Width(400), s.Height(200))
				d.Title("Bottom Sheet")
				d.Close("Close").Style(s.Width(80), s.Height(32))
				ui.Effect(func() { progress = d.SwipeProgress().Get() })
			})
		})
	}, 400, 400)
	tt.Frame()

	// SwipeArea opens the drawer when swiped up (opposite of SwipeDown).
	tt.Drag(ui.Point{X: 200, Y: 36}, ui.Point{X: 200, Y: -20})
	if !open.Peek() {
		t.Fatal("expected SwipeArea upward drag to open drawer")
	}
	tt.Advance(48 * time.Millisecond)
	if y := panel.Bounds().Y; y <= 200 || y >= 400 {
		t.Fatalf("drawer entering at y=%v", y)
	}
	tt.Advance(time.Second)

	// Short slow drag snaps back and stays open.
	tt.Press(ui.Point{X: 200, Y: 250}, 0)
	tt.MoveTo(ui.Point{X: 200, Y: 310})
	if y := panel.Bounds().Y; y != 260 {
		t.Fatalf("drawer should track drag immediately, y=%v", y)
	}
	if progress <= 0 || progress >= 0.5 {
		t.Fatalf("expected intermediate swipe progress, got %v", progress)
	}
	tt.Advance(150 * time.Millisecond)
	tt.Release(ui.Point{X: 200, Y: 310})
	if !open.Peek() {
		t.Fatal("expected short slow drag to keep drawer open")
	}
	if progress != 0 {
		t.Fatalf("expected swipe progress reset to 0 after snap-back, got %v", progress)
	}

	tt.Press(ui.Point{X: 200, Y: 250}, 0)
	tt.MoveTo(ui.Point{X: 200, Y: 390})
	if progress <= 0.5 {
		t.Fatal("drawer did not cross dismissal threshold")
	}
	tt.CancelPress()
	if !open.Peek() || progress != 0 || len(reasons) != 1 {
		t.Fatalf("canceled drawer swipe: open=%v progress=%v reasons=%v", open.Peek(), progress, reasons)
	}

	// Drag past half height dismisses.
	tt.Drag(ui.Point{X: 200, Y: 250}, ui.Point{X: 200, Y: 380})
	if open.Peek() {
		t.Fatal("expected drag past half height to dismiss drawer")
	}
	if !slices.Contains(reasons, ReasonSwipe) {
		t.Fatalf("expected ReasonSwipe, got %v", reasons)
	}

	// Fast flick dismisses even below half height.
	open.Set(true)
	tt.Advance(time.Second)
	tt.Press(ui.Point{X: 200, Y: 250}, 0)
	tt.Advance(20 * time.Millisecond)
	tt.MoveTo(ui.Point{X: 200, Y: 290})
	tt.Advance(20 * time.Millisecond)
	tt.Release(ui.Point{X: 200, Y: 320})
	if open.Peek() {
		t.Fatal("expected fast downward flick to dismiss drawer")
	}
}

func TestDrawerHorizontalAndSnapPoints(t *testing.T) {
	rightOpen := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		ui.Box().Style(s.Width(400), s.Height(300)).Children(func() {
			d := Drawer(rightOpen, DrawerOptions{SwipeDirection: SwipeRight})
			d.Portal(func(backdrop, popup ui.Element) {
				backdrop.Style(s.Align(s.End))
				popup.Style(s.Width(200), s.Height(300))
				d.Title("Side Drawer")
			})
		})
	}, 400, 300)
	tt.Frame()

	// Swiping left (opposite of SwipeRight) must NOT dismiss.
	tt.Drag(ui.Point{X: 300, Y: 150}, ui.Point{X: 120, Y: 150})
	if !rightOpen.Peek() {
		t.Fatal("expected opposite swipe not to dismiss right drawer")
	}
	// Swiping right past half width dismisses.
	tt.Drag(ui.Point{X: 250, Y: 150}, ui.Point{X: 380, Y: 150})
	if rightOpen.Peek() {
		t.Fatal("expected right swipe to dismiss right drawer")
	}

	// SnapPoints: drag from snap 0 (0.5 -> 200px) up to snap 1 (0.9 -> 360px).
	snapOpen := ui.NewSignal(true)
	snap := ui.NewSignal(0)
	var snapReasons []ChangeReason
	var sheet ui.Element
	tt2 := ui.NewTester(func() {
		ui.Box().Style(s.Width(400), s.Height(400)).Children(func() {
			d := Drawer(snapOpen, DrawerOptions{
				SwipeDirection: SwipeDown,
				SnapPoints:     []float32{0.5, 0.9},
				SnapPoint:      snap,
				OnSnapPointChange: func(_ int, details *ChangeDetails) {
					snapReasons = append(snapReasons, details.Reason)
				},
			})
			d.Portal(func(backdrop, popup ui.Element) {
				backdrop.Style(s.Justify(s.End))
				popup.Style(s.Width(400), s.Height(s.Percent(90)))
				sheet = popup
				d.Title("Snapping")
			})
		})
	}, 400, 400)
	tt2.Frame()

	tt2.Frame()
	if y := sheet.Bounds().Y; y != 200 {
		t.Fatalf("initial drawer Y = %v, want 200", y)
	}
	tt2.Resize(400, 500)
	tt2.Frame()
	if y := sheet.Bounds().Y; y != 250 {
		t.Fatalf("resized drawer Y = %v, want 250", y)
	}
	tt2.Resize(400, 400)
	tt2.Frame()
	tt2.Drag(ui.Point{X: 200, Y: 250}, ui.Point{X: 200, Y: 90})
	if snap.Peek() != 1 {
		t.Fatalf("expected snap point 1 after dragging up, got %d", snap.Peek())
	}
	if !slices.Contains(snapReasons, ReasonSwipe) {
		t.Fatalf("expected ReasonSwipe for snap change, got %v", snapReasons)
	}
	// Drag far down past both detents to dismiss.
	tt2.Drag(ui.Point{X: 200, Y: 100}, ui.Point{X: 200, Y: 480})
	if snapOpen.Peek() {
		t.Fatal("expected drag past smallest snap point to dismiss drawer")
	}
}

func TestPopoverBehaviorAndHover(t *testing.T) {
	open := ui.NewSignal(false)
	cancelClose := false
	var placed ui.Placement
	var reasons []ChangeReason

	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(400), s.Height(300), s.Padding(20)).Children(func() {
			p := Popover(open, PopoverOptions{
				Placement: ui.Placement{Side: ui.SideBottom, Align: s.Start, Offset: 6},
				OnOpenChange: func(next bool, details *ChangeDetails) {
					reasons = append(reasons, details.Reason)
					if !next && cancelClose {
						details.Cancel()
					}
				},
			})
			trig := p.Trigger("More").Style(s.Width(80), s.Height(32))
			p.Attach(trig, func(popup ui.Element) {
				popup.Style(s.Width(140), s.Height(80))
				p.Title("Actions")
				p.Description("Quick controls")
				p.Close("Hide").Style(s.Width(60), s.Height(28))
				ui.Effect(func() { placed = p.Placed() })
			})
		})
	}, 400, 300)
	tt.Frame()

	if err := tt.Click("More"); err != nil {
		t.Fatal(err)
	}
	if !open.Peek() {
		t.Fatal("expected popover open")
	}
	if placed.Side == 0 {
		t.Fatal("expected Placed() to report resolved Side")
	}
	pop, ok := tt.AccessByRole(ui.RolePopup, "Actions")
	if !ok {
		t.Fatalf("expected RolePopup named Actions, got %+v", tt.AccessAll())
	}
	if !slices.Contains(pop.DescribedBy, "Quick controls") {
		t.Fatalf("expected popover DescribedBy, got %+v", pop.DescribedBy)
	}

	// Cancel dismissal keeps popover open.
	cancelClose = true
	tt.Key(0, ui.KeyEscape)
	if !open.Peek() {
		t.Fatal("expected canceled Escape to keep popover open")
	}

	// Outside click dismisses when not canceled.
	cancelClose = false
	tt.ClickAt(ui.Point{X: 350, Y: 250})
	if open.Peek() {
		t.Fatal("expected outside click to close popover")
	}
	if !slices.Contains(reasons, ReasonDismiss) {
		t.Fatalf("expected ReasonDismiss, got %v", reasons)
	}

	// OpenOnHover with Delay/CloseDelay.
	hoverOpen := ui.NewSignal(false)
	tt2 := ui.NewTester(func() {
		ui.Box().Style(s.Width(400), s.Height(300), s.Padding(20)).Children(func() {
			p := Popover(hoverOpen, PopoverOptions{
				OpenOnHover: true,
				Delay:       100 * time.Millisecond,
				CloseDelay:  100 * time.Millisecond,
			})
			trig := p.Trigger("Hover Me").Style(s.Width(100), s.Height(32))
			p.Attach(trig, func(popup ui.Element) {
				popup.Style(s.Width(120), s.Height(60))
				ui.Text("Hover content")
			})
		})
	}, 400, 300)
	tt2.Frame()

	if err := tt2.Hover("Hover Me"); err != nil {
		t.Fatal(err)
	}
	tt2.Advance(50 * time.Millisecond)
	if hoverOpen.Peek() {
		t.Fatal("expected popover to wait for hover Delay")
	}
	tt2.Advance(60 * time.Millisecond)
	if !hoverOpen.Peek() {
		t.Fatal("expected popover to open after hover Delay")
	}
	// Move away and wait past CloseDelay.
	tt2.MoveTo(ui.Point{X: 350, Y: 250})
	tt2.Advance(110 * time.Millisecond)
	if hoverOpen.Peek() {
		t.Fatal("expected popover to close after CloseDelay")
	}
}

func TestTooltipBaseAndControlled(t *testing.T) {
	disabled := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ui.Box().Style(s.Width(400), s.Height(300), s.Padding(60)).Children(func() {
			btn := ui.ButtonBase().Label("Save").Style(s.Width(80), s.Height(32))
			Tooltip(btn, "Save file", func(tip ui.Element) {
				ui.Text("Save (Ctrl+S)")
			}, TooltipOptions{Disabled: disabled.Get})
		})
	}, 400, 300)
	tt.Frame()

	if err := tt.Hover("Save"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(650 * time.Millisecond)
	if !tt.HasText("Save (Ctrl+S)") {
		t.Fatal("expected TooltipBase content after hover delay")
	}
	if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); !ok {
		t.Fatal("expected RoleTooltip in access tree")
	}
	tt.Key(0, ui.KeyEscape)
	if tt.HasText("Save (Ctrl+S)") {
		t.Fatal("expected Escape to dismiss tooltip")
	}

	// Disabled suppresses tooltip.
	disabled.Set(true)
	tt.MoveTo(ui.Point{X: 350, Y: 250})
	tt.Hover("Save")
	tt.Advance(700 * time.Millisecond)
	if tt.HasText("Save (Ctrl+S)") {
		t.Fatal("expected disabled tooltip not to open")
	}

	// Controlled tooltip preserves anchor's OnClick.
	tipOpen := ui.NewSignal(false)
	clicks := 0
	tt2 := ui.NewTester(func() {
		ui.Box().Style(s.Width(400), s.Height(300), s.Padding(60)).Children(func() {
			btn := ui.ButtonBase().Label("Run").Style(s.Width(80), s.Height(32)).OnClick(func() { clicks++ })
			Tooltip(btn, "Run task", func(tip ui.Element) {
				ui.Text("Tip Open")
			}, TooltipOptions{Open: tipOpen, Delay: 100 * time.Millisecond})
		})
	}, 400, 300)
	tt2.Frame()

	if err := tt2.Hover("Run"); err != nil {
		t.Fatal(err)
	}
	tt2.Advance(120 * time.Millisecond)
	if !tipOpen.Peek() || !tt2.HasText("Tip Open") {
		t.Fatal("expected controlled tooltip to open after delay")
	}
	if err := tt2.Click("Run"); err != nil {
		t.Fatal(err)
	}
	if clicks != 1 {
		t.Fatalf("expected anchor OnClick preserved, got %d clicks", clicks)
	}
	if tipOpen.Peek() {
		t.Fatal("expected clicking anchor to close controlled tooltip")
	}
}

func TestPreviewCardBehavior(t *testing.T) {
	open := ui.NewSignal(false)
	var seen []bool
	tt := ui.NewTester(func() {
		ui.Box().Style(s.Width(400), s.Height(300), s.Padding(40)).Children(func() {
			trig := ui.ButtonBase().Label("@ada").Style(s.Width(80), s.Height(32))
			PreviewCard(trig, func(panel ui.Element) {
				panel.Style(s.Width(160), s.Height(80))
				ui.Text("Ada Lovelace")
			}, PreviewCardOptions{
				Open:         open,
				Delay:        100 * time.Millisecond,
				CloseDelay:   100 * time.Millisecond,
				OnOpenChange: func(on bool) { seen = append(seen, on) },
			})
		})
	}, 400, 300)
	tt.Frame()

	if err := tt.Hover("@ada"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(120 * time.Millisecond)
	if !open.Peek() || !tt.HasText("Ada Lovelace") {
		t.Fatal("expected preview card open after delay")
	}
	tt.MoveTo(ui.Point{X: 350, Y: 250})
	tt.Advance(120 * time.Millisecond)
	if open.Peek() {
		t.Fatal("expected preview card closed after closeDelay")
	}
	if !slices.Equal(seen, []bool{true, false}) {
		t.Fatalf("expected OnOpenChange [true false], got %v", seen)
	}
}

func TestToastViewportAndSwipe(t *testing.T) {
	var ctx *ui.Context
	actions := 0
	closed := 0

	tt := ui.NewTester(func() {
		ctx = ui.Current()
		ToastViewport(func(v ui.Element) {
			v.Style(s.Position(s.Absolute), s.Top(16), s.Left(16), s.Gap(8))
		}, func(tp ToastParts) {
			tp.Root.Style(s.Width(200), s.Height(48))
			ui.Text(tp.Title)
			if tp.Action != "" {
				tp.ActionButton().Style(s.Width(60), s.Height(28)).Children(func() { ui.Text(tp.Action) })
			}
			tp.CloseButton().Label("Dismiss").Style(s.Width(60), s.Height(28))
		}, ToastOptions{SwipeDirection: SwipeRight})
	}, 400, 300)
	tt.Frame()

	// Action button invokes OnAction and closes toast.
	ctx.AddToast(ui.Toast{
		ID:       "t1",
		Title:    "Deleted",
		Action:   "Undo",
		Timeout:  2 * time.Second,
		OnAction: func() { actions++ },
		OnClose:  func() { closed++ },
	})
	tt.Frame()
	if !tt.HasText("Deleted") {
		t.Fatal("expected toast visible")
	}
	if _, ok := tt.AccessByRole(ui.RoleStatus, "Deleted"); !ok {
		t.Fatal("expected RoleStatus for toast")
	}
	if err := tt.Click("Undo"); err != nil {
		t.Fatal(err)
	}
	if actions != 1 || closed != 1 || tt.HasText("Deleted") {
		t.Fatalf("unexpected toast action state: actions=%d closed=%d visible=%v", actions, closed, tt.HasText("Deleted"))
	}

	// Swipe right dismisses toast.
	ctx.AddToast(ui.Toast{
		ID:      "t2",
		Title:   "Saved",
		Timeout: -1,
		OnClose: func() { closed++ },
	})
	tt.Frame()
	r, ok := tt.Find("Saved")
	if !ok {
		t.Fatal("missing Saved toast")
	}
	tt.Press(r.Center(), 0)
	tt.MoveTo(ui.Point{X: r.Center().X + 150, Y: r.Center().Y})
	tt.CancelPress()
	if !tt.HasText("Saved") || closed != 1 {
		t.Fatalf("canceled toast swipe: closed=%d", closed)
	}
	tt.Drag(r.Center(), ui.Point{X: r.Center().X + 150, Y: r.Center().Y})
	if tt.HasText("Saved") || closed != 2 {
		t.Fatalf("expected swipe right to dismiss toast: visible=%v closed=%d", tt.HasText("Saved"), closed)
	}

	// Auto-dismiss timeout fires after advancing clock.
	ctx.AddToast(ui.Toast{
		ID:      "t3",
		Title:   "Synced",
		Timeout: time.Second,
	})
	tt.Frame()
	tt.Advance(1100 * time.Millisecond)
	if tt.HasText("Synced") {
		t.Fatal("expected toast to auto-dismiss after timeout")
	}
}

func TestNonModalDismissal(t *testing.T) {
	for _, kind := range []string{"dialog", "drawer"} {
		for _, locked := range []bool{false, true} {
			name := kind
			if locked {
				name += "/locked"
			}
			t.Run(name, func(t *testing.T) {
				open := ui.NewSignal(true)
				var reasons []ChangeReason
				cancel := false
				clicks := 0
				change := func(_ bool, d *ChangeDetails) {
					reasons = append(reasons, d.Reason)
					if cancel {
						d.Cancel()
					}
				}
				tt := ui.NewTester(func() {
					ui.ButtonBase().Label("Background").Style(fillStyle()).OnClick(func() { clicks++ })
					content := func(backdrop, popup ui.Element) {
						backdrop.Style(s.Align(s.Center), s.Justify(s.Center))
						popup.Style(s.Width(180), s.Height(100))
						ui.Text("Inside")
						ui.ButtonBase().Label("Field").Style(s.Width(70), s.Height(26))
					}
					if kind == "drawer" {
						d := Drawer(open, DrawerOptions{Modal: boolPtr(false), DisableSwipe: true, DisablePointerDismissal: locked, OnOpenChange: change})
						d.Trigger("Toggle").Style(s.Width(80), s.Height(32))
						d.Portal(content)
					} else {
						d := Dialog(open, DialogOptions{Modal: boolPtr(false), DisablePointerDismissal: locked, OnOpenChange: change})
						d.Trigger("Toggle").Style(s.Width(80), s.Height(32))
						d.Portal(content)
					}
				}, 400, 300)
				tt.Frame()
				focus := func(label string) {
					t.Helper()
					if err := tt.Focus(label); err != nil {
						t.Fatal(err)
					}
				}
				focus("Field")
				inside, ok := tt.Find("Inside")
				if !ok {
					t.Fatal("missing popup text")
				}
				tt.ClickAt(inside.Center())
				if clicks != 0 || !open.Peek() || len(reasons) != 0 {
					t.Fatalf("inside click: background=%d open=%v reasons=%v", clicks, open.Peek(), reasons)
				}
				focus("Field")
				cancel = true
				out := ui.Point{X: 380, Y: 270}
				tt.ClickAt(out)
				var want []ChangeReason
				if !locked {
					want = []ChangeReason{ReasonOutsidePress}
				}
				if clicks != 1 || !open.Peek() || !slices.Equal(reasons, want) {
					t.Fatalf("canceled press: clicks=%d open=%v reasons=%v", clicks, open.Peek(), reasons)
				}
				cancel = false
				reasons = nil
				tt.ClickAt(out)
				if clicks != 2 || open.Peek() != locked || !slices.Equal(reasons, want) {
					t.Fatalf("outside press: clicks=%d open=%v reasons=%v", clicks, open.Peek(), reasons)
				}
				open.Set(true)
				tt.Frame()
				focus("Field")
				focus("Background")
				if open.Peek() != locked {
					t.Fatalf("focus leave: open=%v", open.Peek())
				}
				open.Set(true)
				tt.Frame()
				focus("Field")
				reasons = nil
				if err := tt.Click("Toggle"); err != nil {
					t.Fatal(err)
				}
				if open.Peek() || !slices.Equal(reasons, []ChangeReason{ReasonTriggerPress}) {
					t.Fatalf("trigger: open=%v reasons=%v", open.Peek(), reasons)
				}
			})
		}
	}
}

func TestPopoverHoverLifetimeAndPlacement(t *testing.T) {
	open, mounted := ui.NewSignal(false), ui.NewSignal(true)
	var p PopoverParts
	var panel ui.Element
	var placed ui.Placement
	tt := ui.NewTester(func() {
		p = Popover(open, PopoverOptions{OpenOnHover: true, Placement: ui.Placement{Side: ui.SideBottom}})
		ui.Show(mounted.Get, func() {
			el := p.Trigger("More").Style(s.Position(s.Absolute), s.Left(60), s.Top(250), s.Width(100), s.Height(32))
			p.Attach(el, func(box ui.Element) {
				panel = box.Style(s.Width(120), s.Height(70))
				ui.Text("Panel")
			})
		})
		ui.Effect(func() { placed = p.Placed() })
	}, 400, 300)
	tt.Frame()
	hover := func() {
		t.Helper()
		if err := tt.Hover("More"); err != nil {
			t.Fatal(err)
		}
	}
	hover()
	mounted.Set(false)
	tt.Advance(400 * time.Millisecond)
	if open.Peek() {
		t.Error("unmounted trigger opened popover")
		open.Set(false)
	}
	tt.MoveTo(ui.Point{X: 350, Y: 20})
	mounted.Set(true)
	tt.Frame()
	for i := range 2 {
		hover()
		tt.Advance(400 * time.Millisecond)
		if !open.Peek() || !panel.Valid() {
			t.Fatal("hover failed to open panel")
		}
		if placed.Side != ui.SideTop || p.Placed() != panel.AttachedPlacement() {
			t.Errorf("resolved placement: effect=%v current=%v native=%v", placed, p.Placed(), panel.AttachedPlacement())
		}
		if i == 0 {
			tt.Resize(400, 450)
			tt.Frame()
			if placed.Side != ui.SideBottom || p.Placed() != panel.AttachedPlacement() {
				t.Fatalf("placement after resize: effect=%v native=%v", placed, panel.AttachedPlacement())
			}
			tt.Resize(400, 300)
			tt.Frame()
			tt.MoveTo(panel.Bounds().Center())
			if !open.Peek() {
				t.Fatal("moving into panel closed it")
			}
			tt.Key(0, ui.KeyEscape)
		} else {
			tt.MoveTo(ui.Point{X: 350, Y: 20})
			tt.Advance(400 * time.Millisecond)
		}
		if open.Peek() || placed != (ui.Placement{}) || p.Placed() != (ui.Placement{}) {
			t.Fatalf("after close %d: open=%v placement=%v", i, open.Peek(), placed)
		}
	}
}

func TestTooltipControlledComposition(t *testing.T) {
	open, pop := ui.NewSignal(false), ui.NewSignal(false)
	hovered := ui.NewSignal(false)
	var hovers, focuses int
	tt := ui.NewTester(func() {
		btn := ui.ButtonBase().Label("Save").Style(s.Width(100), s.Height(32)).
			OnHover(func(in bool) {
				hovers++
				hovered.Set(in)
			}).OnFocus(func(bool) { focuses++ })
		attach := func(el ui.Element, open *ui.Signal[bool], hover func() bool) {
			Tooltip(el, "Help", func(tip ui.Element) { ui.Text("Hint") }, TooltipOptions{Open: open, Hovered: hover, Delay: 50 * time.Millisecond})
		}
		attach(btn, open, hovered.Get)
		p := Popover(pop, PopoverOptions{OpenOnHover: true})
		trig := p.Trigger("More").Style(s.Width(100), s.Height(32))
		attach(trig, ui.NewSignal(false), p.TriggerHovered)
		p.Attach(trig, func(panel ui.Element) { ui.Text("Choices") })
	}, 400, 300)
	tt.Frame()
	if err := tt.Hover("Save"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(80 * time.Millisecond)
	if !open.Peek() || hovers != 1 {
		t.Errorf("hover: open=%v callbacks=%d", open.Peek(), hovers)
	}
	tt.MoveTo(ui.Point{X: 350, Y: 250})
	if open.Peek() {
		t.Error("tooltip stayed open after hover exit")
	}
	if err := tt.Focus("Save"); err != nil {
		t.Fatal(err)
	}
	if !open.Peek() || focuses != 1 {
		t.Errorf("focus: open=%v callbacks=%d", open.Peek(), focuses)
	}
	if err := tt.Hover("More"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(400 * time.Millisecond)
	if !pop.Peek() {
		t.Error("tooltip suppressed popover hover")
	}
	if len(tt.Untracked()) != 0 || len(tt.StaticEffects()) != 0 {
		t.Fatalf("untracked=%v static=%v", tt.Untracked(), tt.StaticEffects())
	}
}

func TestTooltipControlledPointerThroughPanel(t *testing.T) {
	open := ui.NewSignal(false)
	var tip, target ui.Element
	var hovered, clicked bool
	tt := ui.NewTester(func() {
		anchor := ui.ButtonBase().Label("Save").Style(s.Width(100), s.Height(32))
		Tooltip(anchor, "Help", func(el ui.Element) {
			tip = el.Style(s.Width(80), s.Height(24))
			ui.Text("Hint")
		}, TooltipOptions{Open: open})
		target = ui.ButtonBase().Label("More").Style(s.Width(100), s.Height(32)).
			OnHover(func(in bool) { hovered = in }).
			OnClick(func() { clicked = true })
	}, 400, 300)
	defer tt.Close()
	tt.Frame()
	if err := tt.Focus("Save"); err != nil {
		t.Fatal(err)
	}
	center := target.Bounds().Center()
	if !open.Peek() || !tip.Bounds().Contains(center) {
		t.Fatalf("expected focused tooltip %v over target center %v", tip.Bounds(), center)
	}
	tt.MoveTo(center)
	if !hovered || !open.Peek() {
		t.Errorf("hover through tooltip: hovered=%v open=%v", hovered, open.Peek())
	}
	tt.ClickAt(center)
	if !clicked {
		t.Error("tooltip blocked the underlying button press")
	}
}

func TestTooltipControlledPlacement(t *testing.T) {
	open := ui.NewSignal(true)
	var tip ui.Element
	tt := ui.NewTester(func() {
		anchor := ui.Box().Style(s.Position(s.Absolute), s.Left(90), s.Top(40), s.Width(60), s.Height(20))
		Tooltip(anchor, "Help", func(el ui.Element) {
			tip = el.BaseStyle(s.Height(24), s.Background(s.RGB(255, 0, 0)))
			ui.Text("Hint")
		}, TooltipOptions{Open: open, Placement: ui.Placement{
			Side: ui.SideRight, Offset: 6, EdgeMargin: 8, MatchWidth: true,
		}})
	}, 220, 100)
	defer tt.Close()
	tt.Frame()
	if got := tip.LayoutBounds(); got != (ui.Rect{X: 24, Y: 38, W: 60, H: 24}) {
		t.Fatalf("expected tip flipped to left: %v", got)
	}
	if color := tt.Image().RGBAAt(80, 55); color.R != 255 || color.G != 0 || color.B != 0 {
		t.Fatalf("tooltip lost its base background: %v", color)
	}
	tt.Resize(240, 64)
	tt.Frame()
	if got := tip.LayoutBounds(); got != (ui.Rect{X: 156, Y: 32, W: 60, H: 24}) {
		t.Fatalf("expected tip on right within bottom margin: %v", got)
	}
	tt.Key(0, ui.KeyEscape)
	if open.Peek() {
		t.Fatal("Escape left tooltip open")
	}
}

func TestTooltipControlledMotion(t *testing.T) {
	for _, instant := range []bool{false, true} {
		open := ui.NewSignal(false)
		tt := ui.NewTester(func() {
			ui.Box().Style(s.Size(240), s.Background(s.RGB(0, 0, 0)))
			anchor := ui.Box().Style(s.Position(s.Absolute), s.Left(80), s.Top(120), s.Size(20))
			Tooltip(anchor, "Hint", func(el ui.Element) {
				el.Style(s.Size(60), s.Background(s.RGB(255, 0, 0)))
				if instant {
					el.Style(ui.Animate(nil))
				}
			}, TooltipOptions{Open: open})
		}, 240, 240)
		tt.Frame()
		var prev uint8
		for _, show := range []bool{true, false, true, false, true} {
			open.Set(show)
			tt.Frame()
			next := tt.Image().RGBAAt(90, 90).R
			if instant {
				if show && next != 255 || !show && next != 0 {
					t.Errorf("instant open=%v: red=%d", show, next)
				}
			} else if show && (next <= prev || next == 255) || !show && next > prev {
				t.Errorf("open=%v: red=%d -> %d", show, prev, next)
			}
			prev = next
		}
		tt.Close()
	}
}

func TestTooltipControlledNarrowWindow(t *testing.T) {
	var tip, text ui.Element
	tt := ui.NewTester(func() {
		anchor := ui.Box().Style(s.Position(s.Absolute), s.Left(70), s.Top(80), s.Width(100), s.Height(20))
		Tooltip(anchor, "Help", func(el ui.Element) {
			tip = el
			text = ui.Text("A long message that wraps across several lines")
		}, TooltipOptions{Open: ui.NewSignal(true), Placement: ui.Placement{Side: ui.SideRight, MatchWidth: true}})
	}, 240, 200)
	defer tt.Close()
	tt.Frame()
	if r := tip.LayoutBounds(); r.W != 100 || r.H < text.LayoutBounds().H {
		t.Fatalf("matched tip %v does not fit text %v", r, text.LayoutBounds())
	}
}

func TestTooltipControlledAnchorDirectionAndScroll(t *testing.T) {
	var viewport, anchor, tip ui.Element
	tt := ui.NewTester(func() {
		viewport = ui.Column().Style(s.Width(240), s.Height(160), s.Overflow(s.Scroll))
		viewport.Children(func() {
			ui.Box().Style(s.Height(340), s.Width(240)).Children(func() {
				anchor = ui.Box().Direction(ui.RightToLeft).Style(s.Position(s.Absolute), s.Left(70), s.Top(80), s.Width(100), s.Height(20))
				Tooltip(anchor, "Help", func(el ui.Element) {
					tip = el.Style(s.Width(40), s.Height(24))
					ui.Text("Hint")
				}, TooltipOptions{Open: ui.NewSignal(true), Placement: ui.Placement{Side: ui.SideTop, Align: s.Start}})
			})
		})
	}, 240, 160)
	defer tt.Close()
	tt.Frame()
	if r := tip.LayoutBounds(); r.X != 130 {
		t.Errorf("RTL start should align right: %v", r)
	}
	viewport.ScrollTo(0, 30)
	tt.Frame()
	if a, r := anchor.Bounds(), tip.LayoutBounds(); a.Y != 50 || r.Y+r.H != a.Y {
		t.Errorf("first scrolled frame: anchor %v tip %v", a, r)
	}
}

func TestTooltipControlledFollowAxes(t *testing.T) {
	for _, tc := range []struct {
		name   string
		axes   []s.Axis
		dx, dy float32
	}{
		{"horizontal", []s.Axis{s.Horizontal}, 150, 0},
		{"vertical", []s.Axis{s.Vertical}, 0, 60},
		{"both", []s.Axis{s.Horizontal, s.Vertical}, 150, 60},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(false)
			var tip ui.Element
			var moved ui.Point
			tt := ui.NewTester(func() {
				btn := ui.ButtonBase().Label("Target").Style(s.Position(s.Absolute), s.Left(40), s.Top(80), s.Width(260), s.Height(140))
				Tooltip(btn, "Hint", func(el ui.Element) {
					tip = el.Style(s.Width(60), s.Height(24))
					ui.Text("Tip")
				}, TooltipOptions{Open: open, Delay: -1, FollowAxes: tc.axes, OnAnchorMove: func(x, y float32) {
					moved = ui.Point{X: x, Y: y}
				}})
			}, 400, 300)
			tt.Frame()
			tt.MoveTo(ui.Point{X: 80, Y: 110})
			first := tip.Bounds()
			tt.MoveTo(ui.Point{X: 230, Y: 170})
			last := tip.Bounds()
			if moved != (ui.Point{X: 190, Y: 90}) {
				t.Fatalf("anchor move = %v", moved)
			}
			if !open.Peek() || last.X-first.X != tc.dx || last.Y-first.Y != tc.dy {
				t.Fatalf("pointer tracking: first=%v last=%v", first, last)
			}
		})
	}
}

func TestTooltipControlledAnchor(t *testing.T) {
	open := ui.NewSignal(false)
	var tip, btn ui.Element
	tt := ui.NewTester(func() {
		btn = ui.ButtonBase().Label("Button").Style(s.Position(s.Absolute), s.Left(60), s.Top(90), s.Width(200), s.Height(40))
		Tooltip(btn, "Hint", func(el ui.Element) { tip = el.Style(s.Width(60), s.Height(24)) }, TooltipOptions{Open: open, FollowAxes: []s.Axis{s.Horizontal}})
	}, 400, 300)
	tt.Frame()
	if err := tt.Focus("Button"); err != nil {
		t.Fatal(err)
	}
	if !open.Peek() || tip.Bounds().Center().X != btn.Bounds().Center().X {
		t.Fatalf("focus placement %v for %v", tip.Bounds(), btn.Bounds())
	}
}

func TestTooltipControlledText(t *testing.T) {
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		txt := ui.Text("Text anchor")
		Tooltip(txt, "Hint", func(el ui.Element) { ui.Text("More info") }, TooltipOptions{Open: open, Delay: -1})
	}, 400, 300)
	tt.Frame()
	if err := tt.Hover("Text anchor"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("More info") {
		t.Fatal("missing text tooltip")
	}
}

func TestNonModalNestedDialog(t *testing.T) {
	outer, inner := ui.NewSignal(true), ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ui.ButtonBase().Label("Background").Style(fillStyle())
		parent := Dialog(outer, DialogOptions{Modal: boolPtr(false)})
		parent.Portal(func(_, p ui.Element) {
			p.Style(s.Width(240), s.Height(180))
			child := Dialog(inner)
			child.Trigger("Child").Style(s.Width(80), s.Height(32))
			child.Portal(func(_, box ui.Element) {
				box.Style(s.Width(100), s.Height(80))
				child.Close("Done").Style(s.Width(80), s.Height(30))
			})
		})
	}, 400, 300)
	tt.Frame()
	if err := tt.Click("Child"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Done"); err != nil {
		t.Fatal(err)
	}
	if !outer.Peek() || inner.Peek() {
		t.Fatalf("nested close outer=%v inner=%v", outer.Peek(), inner.Peek())
	}
	if err := tt.Focus("Child"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Focus("Background"); err != nil {
		t.Fatal(err)
	}
	if outer.Peek() {
		t.Fatal("unmounted modal still suppressed focus dismissal")
	}
}

func TestNonModalInsideModal(t *testing.T) {
	outer, inner := ui.NewSignal(true), ui.NewSignal(false)
	var reasons []ChangeReason
	clicks := 0
	tt := ui.NewTester(func() {
		Dialog(outer).Portal(func(_, panel ui.Element) {
			panel.Style(s.Width(340), s.Height(240))
			ui.ButtonBase().Label("Parent").Style(s.Width(80), s.Height(30)).OnClick(func() { clicks++ })
			child := Dialog(inner, DialogOptions{Modal: boolPtr(false), OnOpenChange: func(_ bool, d *ChangeDetails) {
				reasons = append(reasons, d.Reason)
			}})
			child.Portal(func(_, box ui.Element) {
				box.Style(s.Width(100), s.Height(80))
				ui.ButtonBase().Label("Child").Style(s.Width(80), s.Height(30))
			})
		})
	}, 400, 300)
	tt.Frame()
	for _, reason := range []ChangeReason{ReasonDismiss, ReasonOutsidePress} {
		reasons = nil
		inner.Set(true)
		tt.Frame()
		if err := tt.Focus("Child"); err != nil {
			t.Fatal(err)
		}
		if reason == ReasonDismiss {
			if err := tt.Focus("Parent"); err != nil {
				t.Fatal(err)
			}
		} else if err := tt.Click("Parent"); err != nil {
			t.Fatal(err)
		}
		if inner.Peek() || !outer.Peek() || !slices.Equal(reasons, []ChangeReason{reason}) {
			t.Errorf("%v: parent=%v child=%v reasons=%v", reason, outer.Peek(), inner.Peek(), reasons)
		}
	}
	if clicks != 1 {
		t.Errorf("parent clicks=%d", clicks)
	}
}

func TestTooltipControlledSiblingOrder(t *testing.T) {
	open := ui.NewSignal(false)
	var first, second ui.Element
	tt := ui.NewTester(func() {
		ui.Column().Children(func() {
			first = ui.Text("first")
			second = ui.Text("second")
			Tooltip(first, "Hint", func(ui.Element) { ui.Text("Details") }, TooltipOptions{Open: open, Delay: -1})
		})
	}, 400, 300)
	tt.Frame()
	if first.Bounds().Y >= second.Bounds().Y {
		t.Fatalf("first=%v second=%v", first.Bounds(), second.Bounds())
	}
	if err := tt.Hover("first"); err != nil {
		t.Fatal(err)
	}
	if !open.Peek() {
		t.Fatal("first did not open tooltip")
	}
	if err := tt.Hover("second"); err != nil {
		t.Fatal(err)
	}
	if open.Peek() {
		t.Fatal("tooltip stayed open over sibling")
	}
}

func TestTooltipControlledSubtree(t *testing.T) {
	for _, shared := range []bool{false, true} {
		name := "default"
		if shared {
			name = "shared"
		}
		t.Run(name, func(t *testing.T) { testTooltipSubtree(t, shared) })
	}
}

func testTooltipSubtree(t *testing.T, shared bool) {
	open := ui.NewSignal(false)
	clicks := 0
	hovered := ui.NewSignal(false)
	var hovers []bool
	tt := ui.NewTester(func() {
		box := ui.Box().Style(s.Width(200), s.Height(60))
		opts := TooltipOptions{Open: open, Delay: -1}
		if shared {
			opts.Hovered = hovered.Get
			box.OnHover(func(in bool) {
				hovered.Set(in)
				hovers = append(hovers, in)
			})
		}
		box.Children(func() {
			ui.ButtonBase().Label("Child").Style(s.Width(80), s.Height(30)).OnClick(func() { clicks++ })
		})
		Tooltip(box, "Hint", func(ui.Element) { ui.Text("Details") }, opts)
	}, 400, 300)
	tt.Frame()
	tt.MoveTo(ui.Point{X: 170, Y: 45})
	if !open.Peek() {
		t.Fatal("missing tooltip over box")
	}
	if err := tt.Hover("Child"); err != nil {
		t.Fatal(err)
	}
	if !open.Peek() || shared && !slices.Equal(hovers, []bool{true}) {
		t.Errorf("over child open=%v hover=%v", open.Peek(), hovers)
	}
	if err := tt.Click("Child"); err != nil {
		t.Fatal(err)
	}
	tt.MoveTo(ui.Point{X: 300, Y: 200})
	if open.Peek() || clicks != 1 || shared && !slices.Equal(hovers, []bool{true, false}) {
		t.Fatalf("open=%v clicks=%d hover=%v", open.Peek(), clicks, hovers)
	}
}

func TestNonModalNestedStaticPress(t *testing.T) {
	outer, inner := ui.NewSignal(true), ui.NewSignal(true)
	tt := ui.NewTester(func() {
		Dialog(outer, DialogOptions{Modal: boolPtr(false)}).Portal(func(_, p ui.Element) {
			p.Style(s.Width(240), s.Height(180))
			Dialog(inner, DialogOptions{Modal: boolPtr(false)}).Portal(func(_, child ui.Element) {
				child.Style(s.Width(100), s.Height(80))
				ui.Text("Child content")
			})
		})
	}, 400, 300)
	tt.Frame()
	tt.ClickAt(ui.Point{X: 200, Y: 150})
	if !outer.Peek() || !inner.Peek() {
		t.Fatalf("inside press: outer=%v inner=%v", outer.Peek(), inner.Peek())
	}
	tt.ClickAt(ui.Point{X: 100, Y: 90})
	if !outer.Peek() || inner.Peek() {
		t.Fatalf("parent press: outer=%v inner=%v", outer.Peek(), inner.Peek())
	}
}

func TestNonModalParentWithConditionalModal(t *testing.T) {
	outer, inner := ui.NewSignal(true), ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ui.ButtonBase().Label("Background").Style(fillStyle())
		Dialog(outer, DialogOptions{Modal: boolPtr(false)}).Portal(func(_, p ui.Element) {
			p.Style(s.Width(240), s.Height(180))
			ui.ButtonBase().Label("Child").Style(s.Width(80), s.Height(32)).OnClick(func() { inner.Set(true) })
			ui.Show(inner, func() {
				child := Dialog(inner)
				child.Portal(func(_, box ui.Element) {
					box.Style(s.Width(100), s.Height(80))
					child.Close("Done").Style(s.Width(80), s.Height(30))
				})
			})
		})
	}, 400, 300)
	defer tt.Close()
	for range 2 {
		if err := tt.Click("Child"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if !outer.Peek() || !inner.Peek() {
			t.Fatal("opening conditional modal dismissed its parent")
		}
		if err := tt.Click("Done"); err != nil {
			t.Fatal(err)
		}
		if !outer.Peek() || inner.Peek() {
			t.Fatal("wrong layer dismissed")
		}
	}
	if err := tt.Focus("Child"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Focus("Background"); err != nil {
		t.Fatal(err)
	}
	if outer.Peek() {
		t.Fatal("removed child kept its parent open")
	}
}
