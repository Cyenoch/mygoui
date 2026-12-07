package effect_test

import (
	"testing"

	"github.com/Cyenoch/mygoui/effect"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// A shimmering region is busy, under reduced motion too, where it rests.
func TestShimmerMarksItsRegionBusy(t *testing.T) {
	for _, reduce := range []bool{false, true} {
		tt := ui.NewTester(func() {
			theme.ApplyMode(false)
			region := ui.Column().Style(s.Width(120), s.Height(40)).Role(ui.RoleGroup).Label("Messages")
			effect.Shimmer(region, effect.ShimmerOptions{})
		}, 200, 80)
		tt.SetPreferences(ui.Preferences{TextScale: 1, ReduceMotion: reduce})
		tt.Frame()
		if a, ok := tt.AccessByRole(ui.RoleGroup, "Messages"); !ok || !a.Busy {
			t.Fatalf("reduce motion %v: region = %+v, %v, want busy", reduce, a, ok)
		}
	}
}

// The fallback keeps content inside the masked element, as the shader's
// layer does: nothing overflowing it shows unshaded past an edge.
func TestMaskFallbackKeepsOverflowInside(t *testing.T) {
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(behind)).Children(func() {
			e := ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(40), s.Height(60))
			e.Children(func() {
				ui.Box().Style(s.Width(40), s.Height(100), s.NoShrink(true), s.Background(content))
			})
			effect.Mask(e, effect.MaskOptions{Edges: effect.EdgeBottom, Fallback: true})
		})
	}, 40, 100)
	tt.Frame()
	if got := tt.Image().RGBAAt(20, 80); got != opaque(behind) {
		t.Fatalf("below the element = %v, want the background %v", got, opaque(behind))
	}
}
