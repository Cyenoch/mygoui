package form

import (
	"testing"

	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestRangeSliderPaintAndDragWithOffset(t *testing.T) {
	for _, tc := range []struct {
		name string
		rtl  bool
	}{
		{name: "ltr"},
		{name: "rtl", rtl: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			low := ui.NewSignal(0.0)
			high := ui.NewSignal(50.0)
			var colors theme.Palette
			tt := ui.NewTester(func() {
				c := ui.Current()
				theme.ApplyMode(false)
				colors = theme.Colors()
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(40), s.Background(func() s.Color { return theme.ColorsFor(c).Background })).Children(func() {
					Slider(SliderOptions{
						State: SliderState{Low: low, High: high}, Min: 0, Max: 100, HideOutput: true,
					})
				})
			}, 400, 160)
			tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
			if tc.rtl {
				tt.SetDirection(ui.RightToLeft)
			}

			const left, width, pad, y = float32(40), float32(320), float32(10), float32(50)
			at := func(f float32) float32 {
				if tc.rtl {
					f = 1 - f
				}
				return left + pad + (width-2*pad)*f
			}
			checkPaint := func() {
				t.Helper()
				lo, hi := low.Peek(), high.Peek()
				img := tt.Image()
				wantFormHoverPixel(t, img, int(at(float32(lo/100))), int(y),
					s.RGB(255, 255, 255), "low thumb")
				wantFormHoverPixel(t, img, int(at(float32(hi/100))), int(y),
					s.RGB(255, 255, 255), "high thumb")
				wantFormHoverPixel(t, img, int(at(float32((lo+hi)/200))), int(y),
					colors.Primary, "selected range")
				if lo > 0 {
					wantFormHoverPixel(t, img, int(at(float32(lo/200))), int(y),
						colors.Input.Over(colors.Background), "track before range")
				}
				if hi < 100 {
					wantFormHoverPixel(t, img, int(at(float32((hi+100)/200))), int(y),
						colors.Input.Over(colors.Background), "track after range")
				}
			}
			checkPaint()

			// Drag each real native thumb to the opposite half of the track.
			tt.Press(ui.Point{X: at(0.5), Y: y}, 0)
			tt.MoveTo(ui.Point{X: at(1), Y: y})
			tt.Release(ui.Point{X: at(1), Y: y})
			if high.Peek() < 99.9 || low.Peek() != 0 {
				t.Fatalf("dragging high to its endpoint gave %v..%v", low.Peek(), high.Peek())
			}
			tt.Press(ui.Point{X: at(0), Y: y}, 0)
			tt.MoveTo(ui.Point{X: at(0.5), Y: y})
			tt.Release(ui.Point{X: at(0.5), Y: y})
			if low.Peek() < 49.9 || low.Peek() > 50.1 || high.Peek() < 99.9 {
				t.Fatalf("dragging low to the midpoint gave %v..%v", low.Peek(), high.Peek())
			}
			checkPaint()
		})
	}
}
