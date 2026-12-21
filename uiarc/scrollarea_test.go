package uiarc_test

import (
	"math"
	"testing"
	"time"

	kit "github.com/Cyenoch/mygoui/uiarc"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestScrollAreaEdgeFadesAndCallbacks(t *testing.T) {
	appearance := kit.NewAppearance(false, kit.Neutral)
	state := ui.NewScrollState()
	var edges []kit.ScrollAreaEdges

	tester := ui.NewTesterWith(func() {
		kit.KitProvider(appearance, func() {
			kit.ScrollArea(kit.ScrollAreaOptions{
				Label:     "Items",
				FadeEdges: true,
				FadeSize:  28,
				State:     state,
				OnEdgeChange: func(e kit.ScrollAreaEdges) {
					edges = append(edges, e)
				},
				Style: []s.Attr{s.Width(240), s.Height(160)},
			}, func() {
				for i := 0; i < 12; i++ {
					ui.Box().Style(s.Width(s.Fill), s.Height(40), s.NoShrink(true), s.Background(s.Hex("#111111")))
				}
			})
		})
	}, 260, 180, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)

	// TrackScroll reports the scroll range after the first frame.
	tester.Frame()
	if len(edges) == 0 {
		t.Fatal("expected initial OnEdgeChange callback")
	}
	first := edges[len(edges)-1]
	if first.Top || !first.Bottom {
		t.Fatalf("expected Top=false Bottom=true at top, got %+v", first)
	}

	// Scroll to middle -> both Top and Bottom edges should be active.
	state.ScrollTo(0, 120)
	tester.Frame()
	tester.Frame()
	mid := edges[len(edges)-1]
	if !mid.Top || !mid.Bottom {
		t.Fatalf("expected Top=true Bottom=true in middle, got %+v", mid)
	}

	// Pixel check: top edge (y=2) should fade partially toward light Background (#ffffff) while middle (y=80) is solid #111111.
	img := tester.Image()
	edgePx := img.RGBAAt(40, 2)
	centerPx := img.RGBAAt(40, 80)
	if edgePx.R <= centerPx.R+20 {
		t.Fatalf("expected top edge pixel %v to fade toward white compared to solid %v", edgePx, centerPx)
	}

	// Scroll to bottom -> Top=true, Bottom=false.
	state.ScrollTo(0, math.MaxFloat32)
	tester.Frame()
	tester.Frame()
	end := edges[len(edges)-1]
	if !end.Top || end.Bottom {
		t.Fatalf("expected Top=true Bottom=false at end, got %+v", end)
	}
}

func TestScrollAreaSolidFadeFollowsTheme(t *testing.T) {
	appearance := kit.NewAppearance(false, kit.Neutral)
	state := ui.NewScrollState()
	tester := ui.NewTesterWith(func() {
		kit.KitProvider(appearance, func() {
			kit.ScrollArea(kit.ScrollAreaOptions{
				Orientation: kit.ScrollHorizontal, FadeSize: 20, State: state,
				FadeColor: s.Palette.Background, HideScrollbars: true,
				Style: []s.Attr{s.Width(120), s.Height(48)},
			}, func() {
				ui.Box().Style(s.Width(300), s.Height(48), s.NoShrink(true), s.Background(s.RGB(220, 0, 0)))
			})
		})
	}, 140, 48, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	for _, dark := range []bool{false, true} {
		appearance.Dark.Set(dark)
		tester.Frame()
		tester.Frame()
		img := tester.Image()
		bg := img.RGBAAt(130, 20)
		if edge := img.RGBAAt(119, 20); math.Abs(float64(edge.G)-float64(bg.G)) > 3 || img.RGBAAt(0, 20).G != 0 {
			t.Fatalf("dark=%t: leading and trailing edges %v / %v, background %v", dark, img.RGBAAt(0, 20), edge, bg)
		}
	}
	state.ScrollTo(math.MaxFloat32, 0)
	tester.Frame()
	tester.Frame()
	if img := tester.Image(); img.RGBAAt(0, 20).G == 0 || img.RGBAAt(119, 20).G != 0 {
		t.Fatal("only the leading edge should fade at the horizontal end")
	}
}

func TestScrollAreaRevealsBackdropAndKeepsEdgeClickable(t *testing.T) {
	state := ui.NewScrollState()
	state.ScrollTo(0, 60)
	clicks := 0
	tester := ui.NewTester(func() {
		ui.Box().Style(s.Width(120), s.Height(80), ui.GradientFill(ui.LinearGradient{
			Angle: 90, From: s.RGB(255, 0, 0), To: s.RGB(0, 0, 255),
		})).Children(func() {
			kit.ScrollArea(kit.ScrollAreaOptions{
				FadeEdges: true, FadeColor: s.RGB(0, 255, 0).Alpha(.5), State: state,
				Style: []s.Attr{s.Width(s.Fill), s.Height(s.Fill)},
			}, func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(240), s.NoShrink(true), s.Background(s.RGB(0, 255, 0))).
					OnClick(func() { clicks++ })
			})
		})
	}, 120, 80)
	checkRetained(t, tester)
	tester.Frame()
	img := tester.Image()
	left, right := img.RGBAAt(10, 0), img.RGBAAt(110, 0)
	if left.R < 225 || right.B < 225 || img.RGBAAt(10, 40).G != 255 {
		t.Fatalf("expected the gradient behind the faded content, got %v and %v", left, right)
	}
	tester.ClickAt(ui.Point{X: 40, Y: 1})
	if clicks != 1 {
		t.Fatalf("edge clicks = %d", clicks)
	}
	tester.Frame()
	tester.Advance(time.Second)
	if tester.FrameRequested() || tester.Timers() != 0 {
		t.Fatal("idle fades kept scheduling work")
	}
}

func TestScrollAreaFadeTracksScopedSurface(t *testing.T) {
	local := ui.NewSignal(kit.Palette(false, kit.Neutral).Theme())
	tester := ui.NewTester(func() {
		kit.ThemeScope(local, func() {
			kit.ScrollArea(kit.ScrollAreaOptions{
				FadeEdges: true, FadeColor: s.Palette.Background,
				Style: []s.Attr{s.Width(100), s.Height(60)},
			}, func() {
				ui.Box().Style(s.Width(100), s.Height(150), s.NoShrink(true), s.Background(s.RGB(255, 0, 0)))
			})
		}).Style(s.Width(120), s.Height(60))
	}, 120, 60)
	checkRetained(t, tester)
	local.Set(kit.Palette(true, kit.Neutral).Theme())
	tester.Frame()
	tester.Frame()
	img := tester.Image()
	if edge, bg := img.RGBAAt(40, 59), img.RGBAAt(110, 59); math.Abs(float64(edge.G)-float64(bg.G)) > 3 {
		t.Fatalf("fade %v diverged from the scoped background %v", edge, bg)
	}
}

func TestScrollAreaSwitchesBetweenSolidAndTransparentFade(t *testing.T) {
	state := ui.NewScrollState()
	state.ScrollTo(0, 60)
	tester := ui.NewTester(func() {
		ui.Current().Root().Style(s.Background(s.Transparent))
		kit.ScrollArea(kit.ScrollAreaOptions{
			FadeEdges: true, State: state,
			FadeColor: s.LightDark(s.RGB(255, 255, 255), s.Transparent),
			Style:     []s.Attr{s.Width(100), s.Height(80)},
		}, func() {
			ui.Box().Style(s.Width(100), s.Height(240), s.NoShrink(true), s.Background(s.RGB(0, 0, 0)))
		})
	}, 100, 80)
	checkRetained(t, tester)
	for _, dark := range []bool{false, true, false} {
		tester.SetDark(dark)
		tester.Frame()
		tester.Frame()
		edge := tester.Image().RGBAAt(50, 0)
		if dark && edge.A > 2 || !dark && (edge.A != 255 || edge.R < 250) {
			t.Fatalf("dark=%t: unexpected edge after switching backgrounds: %v", dark, edge)
		}
	}
}

func TestScrollAreaFadeUsesLocalThemeAfterWindowChanges(t *testing.T) {
	window := kit.NewAppearance(false, kit.Neutral)
	local := ui.NewSignal(kit.Palette(true, kit.Neutral).Theme())
	tester := ui.NewTesterWith(func() {
		kit.KitProvider(window, func() {
			kit.ThemeScope(local, func() {
				kit.ScrollArea(kit.ScrollAreaOptions{
					FadeEdges: true, FadeColor: s.LightDark(s.RGB(255, 255, 255), s.Transparent),
					Style: []s.Attr{s.Width(100), s.Height(80)},
				}, func() {
					ui.Box().Style(s.Width(100), s.Height(240), s.NoShrink(true), s.Background(s.RGB(255, 0, 0)))
				})
			}).Style(s.Width(120), s.Height(80), s.Background(s.RGB(0, 0, 255)))
		})
	}, 120, 80, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	check := func(transparent bool) {
		t.Helper()
		tester.Frame()
		tester.Frame()
		edge := tester.Image().RGBAAt(40, 79)
		if edge.B < 250 || transparent && edge.R > 5 || !transparent && edge.G < 250 {
			t.Fatalf("expected transparent=%t over blue, got %v", transparent, edge)
		}
	}
	check(true)
	window.Accent.Set(kit.Violet)
	check(true)
	window.Dark.Set(true)
	local.Set(kit.Palette(false, kit.Neutral).Theme())
	check(false)
	local.Set(kit.Palette(true, kit.Neutral).Theme())
	check(true)
}

func TestScrollAreaFollowEnd(t *testing.T) {
	lines := ui.NewSignal(10)
	state := ui.NewScrollState()
	tester := ui.NewTesterWith(func() {
		kit.ScrollArea(kit.ScrollAreaOptions{
			Label:     "Log",
			FollowEnd: true,
			State:     state,
			Style:     []s.Attr{s.Width(200), s.Height(200)},
		}, func() {
			ui.For(func() []int {
				out := make([]int, lines.Get())
				for i := range out {
					out[i] = i
				}
				return out
			}, func(i int) int { return i }, func(int) {
				ui.Box().Style(s.Height(50), s.NoShrink(true))
			})
		})
	}, 220, 220, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)

	tester.Frame()
	if state.Y() != 300 || state.MaxY() != 300 {
		t.Fatalf("FollowEnd did not start at end: y=%v maxY=%v", state.Y(), state.MaxY())
	}

	lines.Set(16)
	tester.Frame()
	if state.Y() != 600 || state.MaxY() != 600 {
		t.Fatalf("FollowEnd did not follow newly appended lines: y=%v maxY=%v", state.Y(), state.MaxY())
	}

	// Scrolling up pauses auto-follow.
	tester.Scroll(ui.Point{X: 100, Y: 100}, 0, -100)
	lines.Set(20)
	tester.Frame()
	if state.Y() == state.MaxY() {
		t.Fatalf("expected FollowEnd to pause after user scrolled up (y=%v maxY=%v)", state.Y(), state.MaxY())
	}
}

func TestScrollAreaBothAxesEdges(t *testing.T) {
	state := ui.NewScrollState()
	var last kit.ScrollAreaEdges
	tester := ui.NewTesterWith(func() {
		kit.ScrollArea(kit.ScrollAreaOptions{
			Label:       "Grid",
			Orientation: kit.ScrollBoth,
			FadeEdges:   true,
			State:       state,
			OnEdgeChange: func(e kit.ScrollAreaEdges) {
				last = e
			},
			Style: []s.Attr{s.Width(200), s.Height(150)},
		}, func() {
			ui.Box().Style(s.Width(500), s.Height(400), s.NoShrink(true), s.Background(s.Hex("#222222")))
		})
	}, 220, 170, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	tester.Frame()
	if !last.Bottom || !last.Right || last.Top || last.Left {
		t.Fatalf("unexpected initial 2D edges: %+v", last)
	}
	state.ScrollTo(100, 100)
	tester.Frame()
	tester.Frame()
	if !last.Top || !last.Bottom || !last.Left || !last.Right {
		t.Fatalf("expected all 4 edges active after scrolling into middle, got %+v", last)
	}
	img := tester.Image()
	for _, edge := range [][2]int{{100, 0}, {100, 149}, {0, 75}, {199, 75}} {
		if pixel := img.RGBAAt(edge[0], edge[1]); pixel.R < 210 {
			t.Errorf("expected fade at %v, got %v", edge, pixel)
		}
	}
	state.ScrollTo(math.MaxFloat32, math.MaxFloat32)
	tester.Frame()
	tester.Frame()
	img = tester.Image()
	if img.RGBAAt(199, 75).R != 34 || img.RGBAAt(100, 149).R != 34 {
		t.Fatal("bottom and right edges should be fully visible at the end")
	}
}

func TestScrollAreaFadeResizesWithViewport(t *testing.T) {
	state := ui.NewScrollState()
	state.ScrollTo(0, 80)
	tester := ui.NewTester(func() {
		kit.ScrollArea(kit.ScrollAreaOptions{
			FadeSize: 60, State: state, HideScrollbars: true,
			Style: []s.Attr{s.Width(s.Fill), s.Height(s.Fill)},
		}, func() {
			ui.Box().Style(s.Height(300), s.Width(s.Fill), s.NoShrink(true), s.Background(s.RGB(0, 0, 0)))
		})
	}, 120, 120)
	checkRetained(t, tester)
	tester.Frame()
	if tester.Image().RGBAAt(60, 20).R < 100 {
		t.Fatal("expected a deep fade before shrinking")
	}
	tester.Resize(120, 40)
	if tester.Image().RGBAAt(60, 20).R > 2 {
		t.Fatal("opposing fades overlapped in a short viewport")
	}
}

func TestScrollAreaSolidFadeStaysInsideFirstResizedFrame(t *testing.T) {
	tester := ui.NewTester(func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(40), s.NoShrink(true), s.Background(s.RGB(0, 0, 0)))
		kit.ScrollArea(kit.ScrollAreaOptions{
			FadeSize: 60, FadeColor: s.RGB(255, 255, 255),
			Style: []s.Attr{s.Width(s.Fill), s.Grow(1)},
		}, func() {
			ui.Box().Style(s.Height(300), s.Width(s.Fill), s.NoShrink(true), s.Background(s.RGB(0, 0, 0)))
		})
	}, 120, 160)
	checkRetained(t, tester)
	tester.Frame()
	// Resize itself draws the first frame, before Size publishes the new height.
	tester.Resize(120, 60)
	img := tester.Image()
	if header, edge := img.RGBAAt(60, 39), img.RGBAAt(60, 59); header.R != 0 || edge.R < 240 {
		t.Fatalf("fade should stay below the header, got header %v, bottom edge %v", header, edge)
	}
}

func TestScrollAreaOnlyCompositesOverflowingContent(t *testing.T) {
	height := ui.NewSignal[float32](60)
	var child ui.Element
	tester := ui.NewTester(func() {
		ui.Current().Root().Style(s.Background(s.Transparent))
		kit.ScrollArea(kit.ScrollAreaOptions{
			FadeEdges: true, Style: []s.Attr{s.Width(100), s.Height(60)},
		}, func() {
			child = ui.Box().Style(s.Width(100), s.Height(height), s.NoShrink(true), s.Background(s.RGB(0, 0, 0)))
		})
	}, 100, 60)
	checkRetained(t, tester)
	for _, h := range []float32{60, 180, 60} {
		height.Set(h)
		tester.Frame()
		tester.Frame()
		// Force fresh content so a cached layer cannot hide the cost of an idle effect.
		before := tester.Stats().Layers
		child.Repaint()
		tester.Frame()
		layers := tester.Stats().Layers - before
		alpha := tester.Image().RGBAAt(50, 59).A
		if h == 60 && (layers != 0 || alpha != 255) || h > 60 && (layers != 1 || alpha > 2) {
			t.Errorf("height %v: painted %d layers, bottom alpha %d", h, layers, alpha)
		}
	}
}

func TestScrollAreaFadeColorFuncTracksThemeSwitch(t *testing.T) {
	appearance := kit.NewAppearance(false, kit.Neutral)
	tester := ui.NewTesterWith(func() {
		kit.KitProvider(appearance, func() {
			tokens := kit.CurrentTokens()
			kit.ScrollArea(kit.ScrollAreaOptions{
				FadeEdges:     true,
				FadeColorFunc: func() s.Color { return tokens().SurfaceMuted },
				Style:         []s.Attr{s.Width(100), s.Height(80)},
			}, func() {
				ui.Box().Style(s.Width(100), s.Height(240), s.NoShrink(true), s.Background(s.RGB(255, 0, 0)))
			})
		})
	}, 100, 80, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)

	for _, dark := range []bool{false, true, false} {
		appearance.Dark.Set(dark)
		tester.Frame()
		tester.Frame()
		want := kit.Palette(dark, kit.Neutral).SurfaceMuted
		got := tester.Image().RGBAAt(50, 79)
		if math.Abs(float64(got.R)-float64(want.R)) > 3 || math.Abs(float64(got.G)-float64(want.G)) > 3 || math.Abs(float64(got.B)-float64(want.B)) > 3 {
			t.Fatalf("dark=%v: expected FadeColorFunc bottom fade %v, got %v", dark, want, got)
		}
	}
}
