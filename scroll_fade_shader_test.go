package mygoui

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// forcedMask paints the mask shader as a GPU frame does, which the headless
// tester never reports.
type forcedMask struct {
	*scrollMask
	top, bottom float32
}

func (f forcedMask) PaintEffect(p *ui.Painter, box ui.Rect, content *ui.Bitmap, inset ui.Point) {
	f.paintMask(p, box, content, inset, f.top, 0, f.bottom, 0)
}

// The mask shader ramps content to transparent over each edge's length and
// leaves the rest untouched.
func TestScrollMaskShaderRampsEdges(t *testing.T) {
	content, background := s.RGB(30, 70, 230), s.RGB(230, 40, 70)
	tt := ui.NewTester(func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(background)).Children(func() {
			var fx scrollMask
			ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(40), s.Height(100), s.Background(content)).
				Effect(forcedMask{&fx, 20, 20})
		})
	}, 40, 100)
	tt.Frame()
	img := tt.Image()
	at := func(y int) uint8 {
		return img.RGBAAt(20, y).B
	}
	if at(0) >= at(5) || at(5) >= at(10) || at(10) >= at(20) {
		t.Errorf("top ramp not increasing: %d %d %d %d", at(0), at(5), at(10), at(20))
	}
	if at(20) != content.B || at(50) != content.B || at(79) != content.B {
		t.Errorf("middle altered: %d %d %d", at(20), at(50), at(79))
	}
	if at(99) >= at(94) || at(94) >= at(89) {
		t.Errorf("bottom ramp not decreasing: %d %d %d", at(89), at(94), at(99))
	}
}
