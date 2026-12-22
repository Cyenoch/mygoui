package headless

import (
	"slices"
	"testing"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type fakeFlyoutWindow struct {
	destroyed      bool
	visible        bool
	anchors        []mygo.Rectangle
	showCount      int
	showInactCount int
	hideCount      int
	closeCount     int

	onClose []func(*mygo.CloseEvent)
	onBlur  []func()
}

func (f *fakeFlyoutWindow) IsDestroyed() bool          { return f.destroyed }
func (f *fakeFlyoutWindow) IsVisible() bool            { return f.visible }
func (f *fakeFlyoutWindow) SetAnchor(r mygo.Rectangle) { f.anchors = append(f.anchors, r) }
func (f *fakeFlyoutWindow) Show()                      { f.visible = true; f.showCount++ }
func (f *fakeFlyoutWindow) ShowInactive()              { f.visible = true; f.showInactCount++ }
func (f *fakeFlyoutWindow) Hide()                      { f.visible = false; f.hideCount++ }
func (f *fakeFlyoutWindow) Close() {
	f.closeCount++
	ev := &mygo.CloseEvent{}
	for _, fn := range slices.Clone(f.onClose) {
		if fn != nil {
			fn(ev)
		}
	}
	if !ev.DefaultPrevented() {
		f.destroyed = true
		f.visible = false

	}
}

func (f *fakeFlyoutWindow) OnClose(fn func(*mygo.CloseEvent)) func() {
	idx := len(f.onClose)
	f.onClose = append(f.onClose, fn)
	return func() { f.onClose[idx] = nil }
}

func (f *fakeFlyoutWindow) OnBlur(fn func()) func() {
	idx := len(f.onBlur)
	f.onBlur = append(f.onBlur, fn)
	return func() { f.onBlur[idx] = nil }
}

func (f *fakeFlyoutWindow) fireBlur() {
	for _, fn := range f.onBlur {
		if fn != nil {
			fn()
		}
	}
}

func TestValidateFlyoutOptions(t *testing.T) {
	if err := ValidateFlyoutOptions(FlyoutOptions{Parent: &mygo.Window{}, Width: 200, Height: 200}); err != nil {
		t.Errorf("parent-only flyout: %v", err)
	}
	if err := ValidateFlyoutOptions(FlyoutOptions{Tray: &mygo.Tray{}, Width: 200, Height: 200}); err != nil {
		t.Errorf("tray-only flyout: %v", err)
	}
	if err := ValidateFlyoutOptions(FlyoutOptions{Panel: true, Parent: &mygo.Window{}, Tray: &mygo.Tray{}, Width: 200, Height: 200}); err == nil {
		t.Fatal("Panel cannot bypass the native anchor constraint")
	}
	if err := ValidateFlyoutOptions(FlyoutOptions{Panel: true, FitContent: true, Content: ui.View(func() {})}); err == nil {
		t.Fatal("native panel windows do not measure content")
	}
	if err := ValidateFlyoutOptions(FlyoutOptions{Width: 200, Height: 200}); err == nil {
		t.Fatal("expected error when neither Parent, Tray, nor Panel is set")
	}
	if err := ValidateFlyoutOptions(FlyoutOptions{Parent: &mygo.Window{}, Tray: &mygo.Tray{}, Width: 200, Height: 200}); err == nil {
		t.Fatal("expected error when both Parent and Tray are set")
	}
	if err := ValidateFlyoutOptions(FlyoutOptions{Panel: true, Width: 0, Height: 200}); err == nil {
		t.Fatal("expected error for non-positive width without FitContent")
	}
	if err := ValidateFlyoutOptions(FlyoutOptions{Panel: true, Width: 200, Height: 200, Placement: mygo.Placement("bogus")}); err == nil {
		t.Fatal("expected error for unknown placement")
	}
	if err := ValidateFlyoutOptions(FlyoutOptions{Panel: true, FitContent: true, Placement: mygo.PlacementBottomEnd}); err != nil {
		t.Fatalf("unexpected validation error: %v", err)
	}
}

func TestFlyoutHostAnchorRepositionToggleAndTray(t *testing.T) {
	win := &fakeFlyoutWindow{}
	anchor := mygo.Rectangle{X: 10, Y: 20, Width: 40, Height: 24}
	host := attachFlyoutHost(win, FlyoutOptions{
		Anchor: anchor,
		AnchorFunc: func() mygo.Rectangle {
			return anchor
		},
	})

	host.Show()
	if len(win.anchors) != 1 || win.anchors[0] != anchor || !win.visible {
		t.Fatalf("Show did not apply initial anchor: anchors=%v visible=%v", win.anchors, win.visible)
	}

	// Simulate moving window/anchor across monitors.
	anchor = mygo.Rectangle{X: 1400, Y: 80, Width: 40, Height: 24}
	host.Toggle()
	if win.visible || win.hideCount != 1 {
		t.Fatalf("Toggle from visible should hide: visible=%v hideCount=%d", win.visible, win.hideCount)
	}
	host.ShowInactive()
	if len(win.anchors) != 2 || win.anchors[1] != anchor || win.showInactCount != 1 {
		t.Fatalf("ShowInactive did not refresh anchor: anchors=%v showInact=%d", win.anchors, win.showInactCount)
	}

	// Tray-anchored flyout resets anchor to zero rectangle when AnchorFunc returns empty.
	trayWin := &fakeFlyoutWindow{}
	trayHost := attachFlyoutHost(trayWin, FlyoutOptions{Tray: &mygo.Tray{}})
	trayHost.Reposition()
	if len(trayWin.anchors) != 1 || trayWin.anchors[0] != (mygo.Rectangle{}) {
		t.Fatalf("expected tray Reposition to pass zero rectangle, got %v", trayWin.anchors)
	}
}

func TestFlyoutHostDismissOnBlurAndExplicitClose(t *testing.T) {
	win := &fakeFlyoutWindow{}
	host := attachFlyoutHost(win, FlyoutOptions{
		Focusable:     true,
		DismissOnBlur: true,
	})
	host.Show()

	// OS blur/outside press triggers Close on focusable flyout: should prevent destroy and hide.
	win.Close()
	if win.destroyed || win.visible || win.hideCount != 1 {
		t.Fatalf("expected blur Close to hide without destroying: destroyed=%v visible=%v hides=%d", win.destroyed, win.visible, win.hideCount)
	}

	// Disabling DismissOnBlur keeps flyout open on blur Close.
	host.Show()
	host.SetDismissOnBlur(false)
	win.Close()
	if win.destroyed || !win.visible {
		t.Fatalf("expected DismissOnBlur=false to keep flyout open: destroyed=%v visible=%v", win.destroyed, win.visible)
	}

	host.Close()
	if !win.destroyed {
		t.Fatal("expected explicit Close to destroy flyout")
	}

	// Quitting event bypasses DismissOnBlur guard.
	quitWin := &fakeFlyoutWindow{}
	attachFlyoutHost(quitWin, FlyoutOptions{Focusable: true, DismissOnBlur: false})
	ev := &mygo.CloseEvent{Quitting: true}
	for _, fn := range quitWin.onClose {
		fn(ev)
	}
	if ev.DefaultPrevented() {
		t.Fatal("expected Quitting CloseEvent not to be prevented")
	}

	// Standalone panel hides on blur until explicit Close.
	panelWin := &fakeFlyoutWindow{}
	panelHost := attachFlyoutHost(panelWin, FlyoutOptions{Panel: true, DismissOnBlur: true})
	panelHost.Show()
	panelWin.fireBlur()
	if panelWin.visible {
		t.Fatal("expected panel to hide on blur")
	}
	panelHost.Close()
	if !panelWin.destroyed {
		t.Fatal("expected explicit panel Close to destroy panel")
	}
}

func TestScaleAnchorRectAndFlyoutAnchor(t *testing.T) {
	got := scaleAnchorRect(ui.Rect{X: 10.2, Y: 20.7, W: 30.1, H: 15.2}, 1.5)
	if got != (mygo.Rectangle{X: 15, Y: 31, Width: 46, Height: 23}) {
		t.Fatalf("unexpected scaled anchor rect: %+v", got)
	}
	// Very small zoom clamps to 0.25.
	clamped := scaleAnchorRect(ui.Rect{X: 40, Y: 80, W: 20, H: 20}, 0.05)
	if clamped != (mygo.Rectangle{X: 10, Y: 20, Width: 5, Height: 5}) {
		t.Fatalf("unexpected clamped anchor rect: %+v", clamped)
	}

	var el ui.Element
	var rect mygo.Rectangle
	tester := ui.NewTesterWith(func() {
		ui.Box().Style(s.Padding(12)).Children(func() {
			Button("Anchor").Ref(&el).Style(s.Size(80, 28)).OnClick(func() {
				rect = FlyoutAnchor(el)
			}).Children(func() { ui.Text("Anchor") })
		})
	}, 240, 120, ui.TesterOptions{ReduceMotion: true})
	tester.SetZoom(2)
	tester.Click("Anchor")
	b := el.Bounds()
	if rect.X != int(b.X)*2 || rect.Width < int(b.W)*2 {
		t.Fatalf("expected FlyoutAnchor to scale %+v by 2x, got %+v", b, rect)
	}
	if (FlyoutAnchor(ui.Element{})) != (mygo.Rectangle{}) {
		t.Fatal("invalid element should produce empty anchor rectangle")
	}
}

func TestFlyoutAnchorUnavailableAndExplicitOrigin(t *testing.T) {
	static := mygo.Rectangle{X: 12, Y: 31, Width: 80, Height: 20}
	var current mygo.Rectangle
	read := func() mygo.Rectangle { return current }
	resolve := KeepLastFlyoutAnchor(static, read)
	if got := resolve(); got != static {
		t.Fatalf("initial anchor %v", got)
	}
	win := &fakeFlyoutWindow{}
	host := attachFlyoutHost(win, FlyoutOptions{Anchor: static, AnchorFunc: resolve})
	moved := mygo.Rectangle{X: 122, Y: 75}
	current = moved
	host.Show()
	current = mygo.Rectangle{}
	host.ShowInactive()
	attachFlyoutHost(win, FlyoutOptions{Anchor: static, AnchorFunc: read}).Reposition()
	attachFlyoutHost(win, FlyoutOptions{Tray: &mygo.Tray{}, AnchorFunc: resolve}).Reposition()
	if !slices.Equal(win.anchors, []mygo.Rectangle{moved, moved, {}, {}}) {
		t.Fatalf("anchors: %v", win.anchors)
	}
}
