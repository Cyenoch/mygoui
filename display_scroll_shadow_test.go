package mygoui_test

import (
	"testing"

	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	fadeSurface = s.RGB(250, 250, 250)
	fadeContent = s.RGB(20, 120, 220)
)

// closeTo reports whether got is within tol of want on every channel.
func closeTo(got, want s.Color, tol int) bool {
	d := func(a, b uint8) int {
		if a > b {
			return int(a - b)
		}
		return int(b - a)
	}
	return d(got.R, want.R) <= tol && d(got.G, want.G) <= tol && d(got.B, want.B) <= tol
}

// TestScrollShadowFadesTheScrolledEdges pins the edge fades against the real
// scroll position: the edge holding more content fades to the surface, the
// edge at the start or end of the content does not, and a partial scroll
// paints a partial fade.
func TestScrollShadowFadesTheScrolledEdges(t *testing.T) {
	st := ui.NewScrollState()
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		mygoui.ScrollShadow(st, mygoui.ScrollShadowOptions{
			Orientation: mygoui.ScrollShadowVertical,
			Surface:     fadeSurface,
			Height:      100,
			Label:       "Activity",
		}, func() {
			ui.Column().Style(s.Gap(0)).Children(func() {
				for range 20 {
					ui.Box().Style(s.Width(s.Fill), s.Height(40), s.Background(fadeContent))
				}
			})
		})
	}, 220, 140)
	tt.Frame()
	if st.MaxY() <= 0 {
		t.Fatalf("content does not overflow (MaxY %v)", st.MaxY())
	}
	if tt.FrameRequested() {
		t.Fatal("a scroll shadow at rest asks for frames")
	}
	img := tt.Image()
	if top := pixel(img, 20, 0); !same(top, fadeContent) {
		t.Fatalf("top edge at the start = %v, want the content %v", top, fadeContent)
	}
	if bottom := pixel(img, 20, 99); !closeTo(bottom, fadeSurface, 6) {
		t.Fatalf("bottom edge at the start = %v, want the surface %v", bottom, fadeSurface)
	}

	st.ScrollTo(0, st.MaxY())
	tt.Frame()
	tt.Frame()
	img = tt.Image()
	if top := pixel(img, 20, 0); !closeTo(top, fadeSurface, 6) {
		t.Fatalf("top edge at the end = %v, want the surface %v", top, fadeSurface)
	}
	if bottom := pixel(img, 20, 99); !same(bottom, fadeContent) {
		t.Fatalf("bottom edge at the end = %v, want the content %v", bottom, fadeContent)
	}

	st.ScrollTo(0, 10)
	tt.Frame()
	tt.Frame()
	img = tt.Image()
	top := pixel(img, 20, 0)
	if same(top, fadeContent) || closeTo(top, fadeSurface, 6) {
		t.Fatalf("top edge after 10 DIPs = %v, want a partial fade", top)
	}
}

// TestScrollShadowHorizontalFadesBothInlineEdges is the horizontal
// counterpart: the fade follows the inline scroll position.
func TestScrollShadowHorizontalFadesBothInlineEdges(t *testing.T) {
	st := ui.NewScrollState()
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		mygoui.ScrollShadow(st, mygoui.ScrollShadowOptions{
			Orientation: mygoui.ScrollShadowHorizontal,
			Surface:     fadeSurface,
			Height:      60,
			Label:       "Cards",
		}, func() {
			ui.Row().Style(s.Gap(0)).Children(func() {
				for range 12 {
					ui.Box().Style(s.Width(40), s.Height(60), s.Background(fadeContent))
				}
			})
		})
	}, 220, 140)
	tt.Frame()
	if st.MaxX() <= 0 {
		t.Fatalf("content does not overflow (MaxX %v)", st.MaxX())
	}
	img := tt.Image()
	if left := pixel(img, 0, 20); !same(left, fadeContent) {
		t.Fatalf("left edge at the start = %v, want the content %v", left, fadeContent)
	}
	if right := pixel(img, 219, 20); !closeTo(right, fadeSurface, 6) {
		t.Fatalf("right edge at the start = %v, want the surface %v", right, fadeSurface)
	}

	st.ScrollTo(st.MaxX(), 0)
	tt.Frame()
	tt.Frame()
	img = tt.Image()
	if left := pixel(img, 0, 20); !closeTo(left, fadeSurface, 6) {
		t.Fatalf("left edge at the end = %v, want the surface %v", left, fadeSurface)
	}
	if right := pixel(img, 219, 20); !same(right, fadeContent) {
		t.Fatalf("right edge at the end = %v, want the content %v", right, fadeContent)
	}
}

// TestScrollShadowWithoutOverflowPaintsNoFade keeps a short body clean: no
// scroll range, no edge fade.
func TestScrollShadowWithoutOverflowPaintsNoFade(t *testing.T) {
	st := ui.NewScrollState()
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		mygoui.ScrollShadow(st, mygoui.ScrollShadowOptions{
			Surface: fadeSurface, Height: 100, Label: "Short",
		}, func() {
			ui.Box().Style(s.Width(s.Fill), s.Height(40), s.Background(fadeContent))
		})
	}, 220, 140)
	tt.Frame()
	if st.MaxY() != 0 {
		t.Fatalf("a short body scrolls by %v", st.MaxY())
	}
	img := tt.Image()
	if top := pixel(img, 20, 0); !same(top, fadeContent) {
		t.Fatalf("top edge = %v, want the content %v", top, fadeContent)
	}
	if bottom := pixel(img, 20, 99); !closeTo(bottom, fadeSurface, 2) {
		t.Fatalf("bottom edge = %v, want the surface %v", bottom, fadeSurface)
	}
}

func TestScrollShadowIgnoresCrossAxisOverflow(t *testing.T) {
	for _, tc := range []struct {
		name        string
		orientation mygoui.ScrollShadowOrientation
		rtl         bool
		edgeX       int
		edgeY       int
		crossX      int
		crossY      int
	}{
		{
			name:        "vertical with wider child",
			orientation: mygoui.ScrollShadowVertical,
			edgeX:       60,
			edgeY:       99,
			crossX:      119,
			crossY:      50,
		},
		{
			name:        "vertical rtl with wider child",
			orientation: mygoui.ScrollShadowVertical,
			rtl:         true,
			edgeX:       60,
			edgeY:       99,
			crossX:      119,
			crossY:      50,
		},
		{
			name:        "horizontal with taller child",
			orientation: mygoui.ScrollShadowHorizontal,
			edgeX:       119,
			edgeY:       50,
			crossX:      60,
			crossY:      99,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			st := ui.NewScrollState()
			tt := ui.NewTester(func() {
				theme.ApplyMode(false)
				mygoui.ScrollShadow(st, mygoui.ScrollShadowOptions{
					Orientation: tc.orientation,
					Surface:     fadeSurface,
					Height:      100,
					Label:       "Viewport",
				}, func() {
					ui.Box().Style(s.Width(360), s.Height(300), s.NoShrink(true), s.Background(fadeContent))
				}).Style(s.Width(120))
			}, 160, 140)
			if tc.rtl {
				tt.SetDirection(ui.RightToLeft)
			}
			tt.Frame()
			img := tt.Image()
			wantPixel(t, img, tc.crossX, tc.crossY, fadeContent, "single-axis ScrollShadow must not fade cross-axis edge")
			if got := pixel(img, float32(tc.edgeX), float32(tc.edgeY)); !closeTo(got, fadeSurface, 6) {
				t.Fatalf("scroll edge = %v, want fade toward %v", got, fadeSurface)
			}
		})
	}
}
