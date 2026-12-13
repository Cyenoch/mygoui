package mygoui

import (
	"image/color"
	"testing"

	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Above MyGo's effect layer limit a GPU frame paints the viewport without
// its mask, so the shadow has to stand in there as it does without a GPU.
// The forced flag makes the headless frame behave as a GPU frame.
func TestScrollMaskFadeShadesAboveTheLayerLimit(t *testing.T) {
	content, background := s.RGB(30, 70, 230), s.RGB(230, 40, 70)
	for _, tc := range []struct {
		name   string
		width  float32
		shaded bool
	}{{"fits", 120, false}, {"oversized", 9000, true}} {
		t.Run(tc.name, func(t *testing.T) {
			state := ui.NewScrollState()
			tt := ui.NewTester(func() {
				theme.ApplyMode(false)
				ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(background)).Children(func() {
					viewport := ui.ScrollView().Style(s.Overflow(s.ScrollBoth), s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(tc.width), s.Height(100)).TrackScroll(state)
					viewport.Children(func() {
						ui.Box().Style(s.Width(tc.width), s.Height(300), s.NoShrink(true), s.Background(content))
					})
					scrollFadeWithMask(viewport, state, ScrollFadeOptions{Mode: MaskFade, Edges: FadeBottom}, true, true)
				})
			}, 120, 100)
			tt.Frame()
			img := tt.Image()
			want := color.RGBA{R: content.R, G: content.G, B: content.B, A: 255}
			if got := img.RGBAAt(40, 40); got != want {
				t.Fatalf("content away from the edge = %v, want it unchanged", got)
			}
			edge := img.RGBAAt(40, 99)
			if got := edge.R < 100 && edge != want; got != tc.shaded {
				t.Fatalf("bottom edge = %v, shaded content = %v, want %v", edge, got, tc.shaded)
			}
		})
	}
}
