package headless

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestScrollFadeBothAxes(t *testing.T) {
	state := ui.NewScrollState()
	tt := ui.NewTester(func() {
		ui.Current().Root().Style(s.Background(s.Transparent))
		area := ScrollArea(state, ScrollAreaOptions{Orientation: ui.Horizontal | ui.Vertical, Fade: ScrollFade{Size: 20}})
		area.Root.Style(s.Width(100), s.Height(80)).Children(func() {
			area.Viewport().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				ui.Box().Style(s.Width(300), s.Height(300), s.NoShrink(true), s.Background(s.RGB(0, 0, 0)))
			})
		})
	}, 100, 80)
	defer tt.Close()
	check := func(x, y float32, want [4]bool) {
		t.Helper()
		state.ScrollTo(x, y)
		tt.Frame()
		tt.Frame()
		img := tt.Image()
		got := [4]bool{
			img.RGBAAt(50, 0).A < 8, img.RGBAAt(50, 79).A < 8,
			img.RGBAAt(0, 40).A < 8, img.RGBAAt(99, 40).A < 8,
		}
		if got != want || img.RGBAAt(50, 40).A != 255 {
			t.Fatalf("at (%g,%g) faded edges [top bottom left right] = %v, want %v", x, y, got, want)
		}
	}
	check(0, 0, [4]bool{false, true, false, true})
	check(50, 50, [4]bool{true, true, true, true})
	check(math.MaxFloat32, math.MaxFloat32, [4]bool{true, false, true, false})
	tt.SetDirection(ui.RightToLeft)
	check(0, 0, [4]bool{false, true, true, false})
	displayNoReactivityWarnings(t, tt)
}

func TestScrollFadeDisabledAndPrivateTracking(t *testing.T) {
	for _, size := range []float32{-1, 0, 16} {
		tt := ui.NewTester(func() {
			fade := ScrollFade{Size: size, Background: func() s.Color { return s.RGB(255, 255, 255) }}
			viewport := ScrollViewport(nil, ScrollAreaOptions{Fade: fade})
			viewport.Style(s.Width(80), s.Height(60)).Children(func() {
				ui.Box().Style(s.Width(80), s.Height(180), s.NoShrink(true), s.Background(s.RGB(0, 0, 0)))
			})
		}, 80, 60)
		tt.Frame()
		if img := tt.Image(); (img.RGBAAt(40, 59).R > 240) != (size > 0) || img.RGBAAt(40, 0).R != 0 {
			t.Errorf("size %g: unexpected start edges", size)
		}
		tt.Scroll(ui.Point{X: 40, Y: 30}, 0, 180)
		tt.Frame()
		if img := tt.Image(); (img.RGBAAt(40, 0).R > 240) != (size > 0) || img.RGBAAt(40, 59).R != 0 {
			t.Errorf("size %g: unexpected end edges", size)
		}
		displayNoReactivityWarnings(t, tt)
		tt.Close()
	}
}

func TestScrollFadeDepthLimits(t *testing.T) {
	dist := ScrollEdges{XStart: 0.5, XEnd: 90, YStart: 3.1, YEnd: 90}
	size := ui.Size{Width: 18, Height: 60}
	for _, tc := range []struct {
		axes ui.Orientation
		want [4]float32
	}{
		{0, [4]float32{3, 20, 0, 0}},
		{ui.Horizontal, [4]float32{0, 0, 0, 9}},
		{ui.Horizontal | ui.Vertical, [4]float32{3, 20, 0, 9}},
	} {
		if got := scrollFadeDepths(dist, size, tc.axes, 20); got != tc.want {
			t.Errorf("axes %v: got %v, want %v", tc.axes, got, tc.want)
		}
	}
	if got := scrollFadeDepths(dist, ui.Size{Width: 1}, ui.Horizontal|ui.Vertical, 20); got != [4]float32{} {
		t.Errorf("empty viewport: got %v", got)
	}
}
