package mygoui_test

import (
	"fmt"
	"testing"

	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestScrollFadeDecoratesOnlyRequestedEdges(t *testing.T) {
	for _, tc := range []struct {
		name string
		edge mygoui.ScrollFadeEdges
	}{
		{"top", mygoui.FadeTop},
		{"right", mygoui.FadeRight},
		{"bottom", mygoui.FadeBottom},
		{"left", mygoui.FadeLeft},
		{"all", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := ui.NewScrollState()
			tt := ui.NewTester(func() {
				theme.ApplyMode(false)
				viewport := ui.ScrollView().Style(s.Overflow(s.ScrollBoth), s.Width(120), s.Height(100)).TrackScroll(state)
				viewport.Children(func() {
					ui.Box().Style(s.Width(360), s.Height(300), s.NoShrink(true), s.Background(fadeContent))
				})
				mygoui.ScrollFade(viewport, state, mygoui.ScrollFadeOptions{
					Mode: mygoui.SurfaceFade, Surface: fadeSurface, Edges: tc.edge,
				})
			}, 160, 140)
			if state.MaxX() <= 48 || state.MaxY() <= 48 {
				t.Fatalf("both axes must overflow: max=(%v, %v)", state.MaxX(), state.MaxY())
			}
			state.ScrollTo(48, 48)
			tt.Frame()
			tt.Frame()
			img := tt.Image()
			for _, sample := range []struct {
				edge mygoui.ScrollFadeEdges
				x, y int
			}{
				{mygoui.FadeTop, 60, 0},
				{mygoui.FadeRight, 119, 50},
				{mygoui.FadeBottom, 60, 99},
				{mygoui.FadeLeft, 0, 50},
			} {
				got := pixel(img, float32(sample.x), float32(sample.y))
				if tc.edge == 0 || tc.edge&sample.edge != 0 {
					if !closeTo(got, fadeSurface, 6) {
						t.Errorf("edge %v = %v, want fade toward %v", sample.edge, got, fadeSurface)
					}
				} else {
					wantPixel(t, img, sample.x, sample.y, fadeContent, "unrequested edge")
				}
			}
			wantPixel(t, img, 60, 50, fadeContent, "content beyond the 24 DIP fade")
			if tt.FrameRequested() {
				t.Fatal("a stationary fade schedules animation frames")
			}
		})
	}
}

func TestScrollFadeShadowUsesColorAndDepth(t *testing.T) {
	for _, tc := range []struct {
		name  string
		color s.Color
	}{
		{"opaque", s.RGB(15, 25, 35)},
		{"translucent", s.RGBA(15, 25, 35, 0.4)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := ui.NewScrollState()
			tt := ui.NewTester(func() {
				theme.ApplyMode(false)
				viewport := ui.ScrollView().Style(s.Width(120), s.Height(100)).TrackScroll(state)
				viewport.Children(func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(300), s.NoShrink(true), s.Background(fadeContent))
				})
				mygoui.ScrollFade(viewport, state, mygoui.ScrollFadeOptions{
					Edges: mygoui.FadeBottom, Size: 20, Color: tc.color,
				})
			}, 160, 140)
			tt.Frame()
			img := tt.Image()
			wantPixel(t, img, 60, 79, fadeContent, "content outside shadow depth")
			edge := tc.color.Over(fadeContent)
			partial := pixel(img, 60, 90)
			if colorDistance(partial, edge) >= colorDistance(fadeContent, edge) || same(partial, edge) {
				t.Fatalf("shadow midpoint = %v, want a blend of %v and %v", partial, edge, fadeContent)
			}
			if got := pixel(img, 60, 99); !closeTo(got, edge, 6) {
				t.Fatalf("shadow edge = %v, want %v", got, edge)
			}
			state.ScrollTo(state.X(), state.MaxY())
			tt.Frame()
			wantPixel(t, tt.Image(), 60, 99, fadeContent, "shadow clears at content end")
		})
	}
}

func TestScrollFadeKeepsRoundedViewportCornersAndBorder(t *testing.T) {
	for _, mode := range []struct {
		name string
		mode mygoui.ScrollFadeMode
	}{
		{name: "shadow", mode: mygoui.ShadowFade},
		{name: "surface", mode: mygoui.SurfaceFade},
	} {
		t.Run(mode.name, func(t *testing.T) {
			state := ui.NewScrollState()
			page, border := s.RGB(255, 255, 255), s.RGB(70, 90, 110)
			tt := ui.NewTester(func() {
				theme.ApplyMode(false)
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Background(page)).Children(func() {
					viewport := ui.ScrollView().Style(s.Overflow(s.ScrollBoth), s.Width(120), s.Height(100)).TrackScroll(state)
					viewport.Children(func() {
						ui.Box().Style(s.Width(360), s.Height(300), s.NoShrink(true), s.Background(fadeContent))
					})
					mygoui.ScrollFade(viewport, state, mygoui.ScrollFadeOptions{
						Mode: mode.mode, Color: s.RGB(0, 0, 0), Surface: s.RGB(150, 160, 170),
					}).Style(s.Radius(18), s.BorderWidth(2), s.BorderColor(border))
				})
			}, 170, 150)
			state.ScrollTo(48, 48)
			tt.Frame()
			tt.Frame()
			img := tt.Image()
			for _, point := range [][2]int{{20, 20}, {139, 20}, {20, 119}, {139, 119}} {
				wantPixel(t, img, point[0], point[1], page, "outside rounded viewport")
			}
			for _, point := range [][2]int{{80, 20}, {80, 119}, {20, 70}, {139, 70}} {
				wantPixel(t, img, point[0], point[1], border, "viewport border")
			}
		})
	}
}

func TestScrollFadeRejectsInvalidBoundaryArguments(t *testing.T) {
	for _, tc := range []struct {
		name    string
		area    bool
		axis    mygoui.ScrollAxis
		state   *ui.ScrollState
		options mygoui.ScrollFadeOptions
		want    string
	}{
		{name: "fade nil state", want: "mygoui.ScrollFade: nil scroll state"},
		{name: "area nil state", area: true, want: "mygoui.ScrollArea: nil scroll state"},
		{
			name: "unknown axis", area: true, state: ui.NewScrollState(), axis: mygoui.ScrollAxis(255),
			want: "mygoui.ScrollArea: unsupported scroll axis",
		},
		{
			name: "unknown mode", state: ui.NewScrollState(),
			options: mygoui.ScrollFadeOptions{Mode: mygoui.ScrollFadeMode(255)},
			want:    "mygoui.ScrollFade: unsupported mode",
		},
		{
			name: "transparent surface", state: ui.NewScrollState(),
			options: mygoui.ScrollFadeOptions{Mode: mygoui.SurfaceFade},
			want:    "mygoui.ScrollFade: SurfaceFade requires an opaque surface",
		},
		{
			name: "translucent surface", state: ui.NewScrollState(),
			options: mygoui.ScrollFadeOptions{Mode: mygoui.SurfaceFade, Surface: fadeSurface.Alpha(0.5)},
			want:    "mygoui.ScrollFade: SurfaceFade requires an opaque surface",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if got := recover(); fmt.Sprint(got) != tc.want {
					t.Errorf("panic = %v, want %q", got, tc.want)
				}
			}()
			ui.NewTester(func() {
				theme.ApplyMode(false)
				if tc.area {
					mygoui.ScrollArea(tc.state, mygoui.ScrollAreaOptions{Axis: tc.axis}, func() {})
					return
				}
				mygoui.ScrollFade(ui.ScrollView(), tc.state, tc.options)
			}, 160, 100)
		})
	}
}

func TestScrollAreaKeepsNativeAxesAndWheel(t *testing.T) {
	for _, tc := range []struct {
		name string
		axis mygoui.ScrollAxis
		x, y bool
	}{
		{name: "default vertical", y: true},
		{name: "horizontal", axis: mygoui.ScrollHorizontal, x: true},
		{name: "both", axis: mygoui.ScrollBoth, x: true, y: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := ui.NewScrollState()
			tt := ui.NewTester(func() {
				theme.ApplyMode(false)
				mygoui.ScrollArea(state, mygoui.ScrollAreaOptions{
					Axis: tc.axis, Height: 100, Label: "Viewport",
				}, func() {
					ui.Box().Style(s.Width(360), s.Height(300), s.NoShrink(true))
				}).Style(s.Width(120))
			}, 160, 140)
			viewport := findRect(t, tt, "Viewport")
			if viewport.W != 120 || viewport.H != 100 {
				t.Fatalf("viewport = %+v, want 120 x 100 DIP", viewport)
			}
			if tc.x && state.MaxX() <= 0 || tc.y && state.MaxY() <= 0 {
				t.Fatalf("scroll ranges = (%v, %v), want horizontal=%v vertical=%v", state.MaxX(), state.MaxY(), tc.x, tc.y)
			}
			dx, dy := float32(0), float32(0)
			if tc.x {
				dx = 30
			}
			if tc.y {
				dy = 40
			}
			tt.Scroll(ui.Point{X: 60, Y: 50}, 30, 40)
			if state.X() != dx || state.Y() != dy {
				t.Fatalf("native wheel position = (%v, %v), want (%v, %v)", state.X(), state.Y(), dx, dy)
			}
			tt.Key(0, ui.KeyRight)
			if tc.x {
				dx += 40
			}
			tt.Key(0, ui.KeyDown)
			if tc.y {
				dy += 40
			}
			if state.X() != dx || state.Y() != dy {
				t.Fatalf("native keyboard position = (%v, %v), want (%v, %v)", state.X(), state.Y(), dx, dy)
			}
		})
	}
}

func TestScrollAreaFadePreservesChildActivationAndFocus(t *testing.T) {
	state := ui.NewScrollState()
	calls := 0
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		mygoui.ScrollArea(state, mygoui.ScrollAreaOptions{
			Height: 100, Label: "Actions",
			Fade: &mygoui.ScrollFadeOptions{
				Mode: mygoui.SurfaceFade, Surface: theme.Colors().Background,
			},
		}, func() {
			ui.Column().Children(func() {
				ui.Box().Style(s.Height(68), s.NoShrink(true))
				mygoui.Button(mygoui.ButtonOptions{
					Label: "Run", OnClick: func() { calls++ },
				})
				ui.Box().Style(s.Height(200), s.NoShrink(true))
			})
		})
	}, 220, 140)
	if err := tt.Click("Run"); err != nil {
		t.Fatal(err)
	}
	if calls != 1 || !tt.Focused("Run") {
		t.Fatalf("faded button calls=%d focus=%v", calls, tt.Focused("Run"))
	}
	tt.Key(0, ui.KeyEnter)
	if calls != 2 {
		t.Fatalf("faded button keyboard activations=%d, want 2", calls)
	}
	tt.Scroll(ui.Point{X: 180, Y: 50}, 0, 40)
	if state.Y() != 40 {
		t.Fatalf("fade swallowed wheel input: Y=%v", state.Y())
	}
}

func TestScrollAreaVerticalDefaultsFadeToVerticalEdges(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		name := "ltr"
		if rtl {
			name = "rtl"
		}
		t.Run(name, func(t *testing.T) {
			state := ui.NewScrollState()
			tt := ui.NewTester(func() {
				theme.ApplyMode(false)
				mygoui.ScrollArea(state, mygoui.ScrollAreaOptions{
					Axis:   mygoui.ScrollVertical,
					Height: 100,
					Label:  "Viewport",
					Fade: &mygoui.ScrollFadeOptions{
						Mode: mygoui.SurfaceFade, Surface: fadeSurface,
					},
				}, func() {
					ui.Box().Style(s.Width(360), s.Height(300), s.NoShrink(true), s.Background(fadeContent))
				}).Style(s.Width(120))
			}, 160, 140)
			if rtl {
				tt.SetDirection(ui.RightToLeft)
			}
			tt.Frame()
			img := tt.Image()
			wantPixel(t, img, 119, 50, fadeContent, "vertical-only ScrollArea must not fade horizontal edge")
			if got := pixel(img, 60, 99); !closeTo(got, fadeSurface, 6) {
				t.Fatalf("bottom edge = %v, want fade toward %v", got, fadeSurface)
			}
		})
	}
}

func TestScrollFadeSurfaceFuncRejectsTranslucentUpdate(t *testing.T) {
	state := ui.NewScrollState()
	surface := ui.NewSignal(s.RGB(255, 255, 255))
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		mygoui.ScrollArea(state, mygoui.ScrollAreaOptions{
			Height: 100, Label: "Log",
			Fade: &mygoui.ScrollFadeOptions{
				Mode: mygoui.SurfaceFade, SurfaceFunc: surface.Get,
			},
		}, func() {
			ui.Box().Style(s.Height(240), s.NoShrink(true))
		})
	}, 200, 140)
	tt.Frame()

	defer func() {
		if recover() == nil {
			t.Fatal("SurfaceFunc returning translucent color did not panic")
		}
	}()
	surface.Set(s.RGBA(0, 0, 0, 0.5))
	tt.Frame()
}

func TestScrollFadeIgnoresSurfaceFuncOutsideSurfaceFade(t *testing.T) {
	for _, mode := range []mygoui.ScrollFadeMode{mygoui.MaskFade, mygoui.ShadowFade} {
		name := "mask"
		if mode == mygoui.ShadowFade {
			name = "shadow"
		}
		t.Run(name, func(t *testing.T) {
			calls := 0
			state := ui.NewScrollState()
			tt := ui.NewTester(func() {
				theme.ApplyMode(false)
				mygoui.ScrollArea(state, mygoui.ScrollAreaOptions{
					Height: 100, Label: "Log",
					Fade: &mygoui.ScrollFadeOptions{
						Mode: mode,
						SurfaceFunc: func() s.Color {
							calls++
							return s.RGBA(0, 0, 0, 0.5)
						},
					},
				}, func() {
					ui.Box().Style(s.Height(240), s.NoShrink(true))
				})
			}, 200, 140)
			tt.Frame()
			tt.Scroll(ui.Point{X: 50, Y: 50}, 0, 40)
			tt.Frame()
			if calls != 0 {
				t.Fatalf("%s invoked SurfaceFunc %d times, want 0", name, calls)
			}
		})
	}
}
