package overlay

import (
	"testing"

	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestFloatingPanelLeavesContentUsableAndClosesFromInside(t *testing.T) {
	open := ui.NewSignal(true)
	pressed, dismissed := 0, 0
	pos := ui.NewSignal(ui.Point{X: 200, Y: 40})
	tt := ui.NewTester(func() {
		theme.Apply()
		mygoui.Button(mygoui.ButtonOptions{Label: "Beneath", OnClick: func() { pressed++ }})
		FloatingPanel(open, FloatingPanelOptions{
			Title: "Inspector", Position: pos, Width: 200,
			Body:      func() { mygoui.Button(mygoui.ButtonOptions{Label: "Inside"}) },
			OnDismiss: func() { dismissed++ },
		})
	}, 480, 320)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	tt.Frame()

	if err := tt.Click("Beneath"); err != nil {
		t.Fatal(err)
	}
	if !tt.Focused("Beneath") {
		t.Fatal("clicking beneath button did not focus it")
	}
	// The panel takes no focus, so Escape outside it does not close it (though
	// unhandled Escape clears window focus in MyGo 1.0).
	tt.Key(0, ui.KeyEscape)
	if pressed != 1 || !open.Peek() {
		t.Fatalf("content beneath: pressed %d, panel open %v", pressed, open.Peek())
	}
	if err := tt.Click("Inside"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEscape)
	if open.Peek() || dismissed != 1 {
		t.Fatalf("Escape inside the panel: open %v, dismissed %d", open.Peek(), dismissed)
	}
}

func TestFloatingPanelDragsByTitleWithinTheWindow(t *testing.T) {
	open := ui.NewSignal(true)
	pos := ui.NewSignal(ui.Point{X: 100, Y: 40})
	tt := ui.NewTester(func() {
		theme.Apply()
		FloatingPanel(open, FloatingPanelOptions{
			Title: "Inspector", Position: pos, Width: 200,
			Body: func() { ui.Text("Body") },
		})
	}, 480, 320)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	tt.Frame()
	// A point on the title bar, beside the title.
	p0 := pos.Peek()
	x, y := p0.X+100, p0.Y+20
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.MoveTo(ui.Point{X: x + 30, Y: y + 20})
	tt.Frame()
	if got := pos.Peek(); got != (ui.Point{X: 130, Y: 60}) {
		t.Fatalf("dragged position %+v, want {130 60}", got)
	}
	tt.MoveTo(ui.Point{X: x + 900, Y: y - 900})
	tt.Release(ui.Point{X: x + 900, Y: y - 900})
	tt.Frame()
	if got := pos.Peek(); got != (ui.Point{X: 280, Y: 0}) {
		t.Fatalf("position past the window %+v, want {280 0}", got)
	}
}

func TestFloatingSheetResizesWithinLimitsAndStaysNonModal(t *testing.T) {
	open := ui.NewSignal(true)
	pressed := 0
	height := ui.NewSignal(float32(200))
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			mygoui.Button(mygoui.ButtonOptions{Label: "Beneath", OnClick: func() { pressed++ }})
			FloatingSheet(open, FloatingSheetOptions{
				Title: "Details", Height: height, MinHeight: 120, MaxHeight: 240,
				Body: func() { ui.Text("Body") },
			})
		})
	}, 480, 400)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	tt.Frame()

	if err := tt.Click("Beneath"); err != nil {
		t.Fatal(err)
	}
	if pressed != 1 || !open.Peek() {
		t.Fatalf("content beneath: pressed %d, sheet open %v", pressed, open.Peek())
	}
	grip, ok := tt.Find("Resize")
	if !ok {
		t.Fatal("handle missing")
	}
	if sheet, _ := tt.AccessByRole(ui.RoleDialog, "Details"); sheet.Bounds != (ui.Rect{X: 0, Y: 200, W: 480, H: 200}) {
		t.Fatalf("sheet at %+v, want the bottom 200 DIPs", sheet.Bounds)
	}
	x, y := grip.X+grip.W/2, grip.Y+grip.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.MoveTo(ui.Point{X: x, Y: y - 30})
	tt.Frame()
	if height.Peek() != 230 {
		t.Fatalf("dragged height %v, want 230", height.Peek())
	}
	tt.MoveTo(ui.Point{X: x, Y: y - 300})
	tt.Release(ui.Point{X: x, Y: y - 300})
	tt.Frame()
	if height.Peek() != 240 {
		t.Fatalf("height past the maximum %v, want 240", height.Peek())
	}
	for range 8 {
		tt.Key(0, ui.KeyDown)
	}
	if height.Peek() != 120 {
		t.Fatalf("height below the minimum %v, want 120", height.Peek())
	}
	if err := tt.Click("Close"); err != nil {
		t.Fatal(err)
	}
	if open.Peek() || tt.HasText("Details") {
		t.Fatalf("after close: open %v, shown %v", open.Peek(), tt.HasText("Details"))
	}
}
