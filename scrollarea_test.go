package mygoui_test

import (
	"math"
	"testing"

	kit "github.com/Cyenoch/mygoui"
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

	// Frame 2 lets TrackScroll report MaxY and Effect update Mask & edges.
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
}
