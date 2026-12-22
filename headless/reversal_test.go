package headless_test

import (
	"testing"
	"time"

	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestPanelReopensDuringExit(t *testing.T) {
	open := ui.NewSignal(true)
	var below ui.Element
	tt := ui.NewTester(func() {
		ui.Column().Children(func() {
			c := headless.Collapsible(open, "Details")
			c.Trigger.Style(s.Height(30))
			c.Panel(func(panel ui.Element) {
				panel.Style(s.Height(80))
				ui.Button("Edit")
			})
			below = ui.Box().Style(s.Height(10))
		})
	}, 220, 240)
	defer tt.Close()
	tt.Advance(time.Second)
	full := below.LayoutBounds().Y
	open.Set(false)
	for range 4 {
		tt.Frame()
	}
	partial := below.LayoutBounds().Y
	if partial >= full || partial <= 30 {
		t.Fatalf("expected partial collapse, got %g", partial)
	}
	open.Set(true)
	for frame := range 20 {
		tt.Frame()
		y := below.LayoutBounds().Y
		if y < partial-1 || y > full+0.01 {
			t.Fatalf("frame %d: reopened at %g, expected %g to %g", frame, y, partial, full)
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, "Edit"); !ok {
			t.Fatal("missing reopened button")
		}
	}
	if below.LayoutBounds().Y != full || tt.Animating() {
		t.Fatal("panel did not settle")
	}
}

func TestSlidingAfterReflow(t *testing.T) {
	selected := ui.NewSignal(1)
	width := ui.NewSignal(float32(40))
	var rect ui.Rect
	tt := ui.NewTester(func() {
		row := ui.Row().Style(s.Height(30))
		var items []ui.Element
		row.Children(func() {
			items = []ui.Element{ui.Box().Style(s.Width(width), s.Height(30)), ui.Box().Style(s.Size(40, 30))}
		})
		headless.SlidingIndicator(row, selected, items, headless.PositionMotion().Transition.Animation, func(_ *ui.Painter, _, indicator ui.Rect) { rect = indicator })
	}, 300, 100)
	defer tt.Close()
	width.Set(170)
	tt.Frame()
	if rect.X != 170 {
		t.Fatalf("after reflow: %v", rect)
	}
	selected.Set(0)
	for i := range 64 {
		if i == 3 {
			selected.Set(1)
		}
		if i == 6 {
			selected.Set(0)
		}
		previous := rect.X
		tt.Frame()
		if (selected.Peek() == 0 && rect.X > previous) || (selected.Peek() == 1 && rect.X < previous) {
			t.Fatalf("frame %d moved away from target: %g to %g", i, previous, rect.X)
		}
		if rect.X > 170.01 || rect.X < -0.01 {
			t.Fatalf("frame %d: outside selection path %v", i, rect)
		}
	}
	if rect.X != 0 || rect.W != 170 || tt.Animating() || tt.FrameRequested() {
		t.Fatalf("final rect %v", rect)
	}
}

func TestMarkReversesInPlace(t *testing.T) {
	visible := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		ui.Row().Style(s.Size(60, 20), s.Background(s.RGB(0, 0, 0))).Children(func() {
			headless.Show(visible.Get, func() {
				ui.Box().Style(headless.IndicatorMotion().Attr(), s.Size(20), s.Background(s.RGB(255, 255, 255)))
			})
		})
	}, 60, 20)
	defer tt.Close()
	tt.Advance(time.Second)
	visible.Set(false)
	for range 4 {
		tt.Frame()
	}
	fading := tt.Image().RGBAAt(10, 10).R
	if fading == 0 || fading == 255 {
		t.Fatalf("missing exit fade: %d", fading)
	}
	visible.Set(true)
	for frame := range 16 {
		tt.Frame()
		img := tt.Image()
		if img.RGBAAt(30, 10).R != 0 || img.RGBAAt(10, 10).R < fading {
			t.Fatalf("frame %d: duplicated or restarted mark", frame)
		}
	}
	if tt.Image().RGBAAt(10, 10).R != 255 || tt.Animating() {
		t.Fatal("mark did not settle")
	}
}
