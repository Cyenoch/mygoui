package mygoui_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	maskBackgroundA = s.RGB(230, 40, 70)
	maskContent     = s.RGB(30, 70, 230)
)

// maskContentAt asserts the viewport content shows at full strength.
func maskContentAt(t *testing.T, img *image.RGBA, x, y int) {
	t.Helper()
	if got := img.RGBAAt(x, y); got != (color.RGBA{R: maskContent.R, G: maskContent.G, B: maskContent.B, A: 255}) {
		t.Errorf("pixel (%d,%d) = %v, want the unfaded content", x, y, got)
	}
}

// maskShadedAt asserts an edge is dimmed but the content stays readable.
func maskShadedAt(t *testing.T, img *image.RGBA, x, y int) {
	t.Helper()
	got := img.RGBAAt(x, y)
	if got.R == maskContent.R && got.G == maskContent.G && got.B == maskContent.B {
		t.Errorf("pixel (%d,%d) = %v, want a visible edge fade", x, y, got)
	}
	if got.A != 255 || got.B < maskContent.B/2 {
		t.Errorf("pixel (%d,%d) = %v, want the content still readable", x, y, got)
	}
}

// Without a GPU the tester's shader would run per pixel on the CPU: the mask
// falls back to the content under a shadow, kept only where a side has more
// to scroll.
func TestScrollMaskFadeWithoutGPUShadesOnlyScrollableEdges(t *testing.T) {
	state := ui.NewScrollState()
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(maskBackgroundA)).Children(func() {
			viewport := ui.ScrollView().Style(s.Overflow(s.ScrollBoth), s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(120), s.Height(100)).TrackScroll(state)
			viewport.Children(func() {
				ui.Box().Style(s.Width(320), s.Height(300), s.NoShrink(true), s.Background(maskContent))
			})
			mygoui.ScrollFade(viewport, state, mygoui.ScrollFadeOptions{Mode: mygoui.MaskFade})
		})
	}, 120, 100)
	tt.Frame()
	if state.MaxX() < 48 || state.MaxY() < 48 {
		t.Fatalf("missing two-axis overflow: max=(%v, %v)", state.MaxX(), state.MaxY())
	}
	img := tt.Image()
	maskContentAt(t, img, 0, 40)
	maskContentAt(t, img, 40, 0)
	maskShadedAt(t, img, 119, 40)
	maskShadedAt(t, img, 40, 99)

	state.ScrollTo(6, 8)
	tt.Frame()
	tt.Frame()
	img = tt.Image()
	maskShadedAt(t, img, 0, 40)
	maskShadedAt(t, img, 40, 0)
	maskContentAt(t, img, 60, 50)

	state.ScrollTo(state.MaxX(), state.MaxY())
	tt.Frame()
	tt.Frame()
	img = tt.Image()
	maskContentAt(t, img, 119, 40)
	maskContentAt(t, img, 40, 99)
	maskShadedAt(t, img, 0, 40)
	maskShadedAt(t, img, 40, 0)
	if tt.FrameRequested() {
		t.Fatal("stationary mask requested another frame")
	}
}

func TestScrollMaskFadeUsesPhysicalEdgesInRTL(t *testing.T) {
	state := ui.NewScrollState()
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(maskBackgroundA)).Children(func() {
			viewport := ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(120), s.Height(100)).TrackScroll(state)
			viewport.Children(func() {
				ui.Box().Style(s.Width(320), s.Height(100), s.NoShrink(true), s.Background(maskContent))
			})
			mygoui.ScrollFade(viewport, state, mygoui.ScrollFadeOptions{Mode: mygoui.MaskFade})
		})
	}, 120, 100)
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	if state.MaxX() < 48 {
		t.Fatalf("missing horizontal overflow: maxX=%v", state.MaxX())
	}
	img := tt.Image()
	maskShadedAt(t, img, 0, 40)
	maskContentAt(t, img, 119, 40)
	state.ScrollTo(state.MaxX(), 0)
	tt.Frame()
	tt.Frame()
	img = tt.Image()
	maskContentAt(t, img, 0, 40)
	maskShadedAt(t, img, 119, 40)
}

func TestScrollMaskFadeWithoutOverflowAndWithSelectedEdges(t *testing.T) {
	for _, overflow := range []bool{false, true} {
		t.Run(map[bool]string{false: "no overflow", true: "selected edge"}[overflow], func(t *testing.T) {
			state := ui.NewScrollState()
			tt := ui.NewTester(func() {
				theme.ApplyMode(false)
				ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(maskBackgroundA)).Children(func() {
					viewport := ui.ScrollView().Style(s.Overflow(s.ScrollBoth), s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(120), s.Height(100)).TrackScroll(state)
					viewport.Children(func() {
						size := float32(100)
						if overflow {
							size = 300
						}
						ui.Box().Style(s.Width(size), s.Height(size), s.NoShrink(true), s.Background(maskContent))
					})
					mygoui.ScrollFade(viewport, state, mygoui.ScrollFadeOptions{
						Mode: mygoui.MaskFade, Edges: mygoui.FadeBottom,
					})
				})
			}, 120, 100)
			tt.Frame()
			if overflow {
				state.ScrollTo(30, 30)
				tt.Frame()
				tt.Frame()
			}
			img := tt.Image()
			maskContentAt(t, img, 0, 40)
			maskContentAt(t, img, 40, 0)
			if overflow {
				maskShadedAt(t, img, 40, 99)
			} else {
				maskContentAt(t, img, 40, 99)
			}
			if tt.FrameRequested() {
				t.Fatal("stationary mask requested another frame")
			}
		})
	}
}

func TestScrollMaskFadeKeepsNativeInput(t *testing.T) {
	state := ui.NewScrollState()
	calls := 0
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		mygoui.ScrollArea(state, mygoui.ScrollAreaOptions{
			Height: 100, Label: "Actions",
			Fade: &mygoui.ScrollFadeOptions{Mode: mygoui.MaskFade},
		}, func() {
			ui.Column().Children(func() {
				mygoui.Button(mygoui.ButtonOptions{Label: "Run", OnClick: func() { calls++ }})
				ui.Box().Style(s.Height(200), s.NoShrink(true))
			})
		})
	}, 220, 140)
	if err := tt.Click("Run"); err != nil {
		t.Fatal(err)
	}
	if calls != 1 || !tt.Focused("Run") {
		t.Fatalf("masked button calls=%d focused=%v", calls, tt.Focused("Run"))
	}
	tt.Key(0, ui.KeyEnter)
	if calls != 2 {
		t.Fatalf("keyboard activations=%d, want 2", calls)
	}
	tt.Scroll(ui.Point{X: 180, Y: 50}, 0, 40)
	if state.Y() != 40 {
		t.Fatalf("masked viewport scroll=%v, want 40", state.Y())
	}
}

func TestScrollMaskFadePreservesIndeterminateProgressLabels(t *testing.T) {
	for _, circular := range []bool{false, true} {
		name := "bar"
		if circular {
			name = "circle"
		}
		t.Run(name, func(t *testing.T) {
			state := ui.NewScrollState()
			tt := ui.NewTester(func() {
				mygoui.ScrollArea(state, mygoui.ScrollAreaOptions{
					Height: 80, Fade: &mygoui.ScrollFadeOptions{Mode: mygoui.MaskFade},
				}, func() {
					if circular {
						mygoui.ProgressCircle(mygoui.ProgressCircleOptions{Indeterminate: true})
					} else {
						mygoui.ProgressBar(mygoui.ProgressOptions{Indeterminate: true, ShowOutput: true})
					}
				})
			}, 180, 80)
			if _, ok := tt.Find(locale.M().Loading); !ok {
				t.Fatalf("loading label is missing: %v", tt.Texts())
			}
			if tt.HasText("0%") {
				t.Fatalf("indeterminate progress showed a numeric value: %v", tt.Texts())
			}
		})
	}
}
