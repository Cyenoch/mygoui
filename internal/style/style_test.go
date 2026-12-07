package style_test

import (
	"image/color"
	"testing"
	"time"

	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestCornerFillRetainsItsFaceDuringExit(t *testing.T) {
	show := ui.NewSignal(true)
	face, surface := s.RGB(30, 60, 90), s.RGB(255, 255, 255)
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Background(surface)).Children(func() {
			ui.Show(show, func() {
				e := ui.ButtonBase().Label("Leaving").Style(
					s.Width(120), s.Height(40),
					s.Exit(s.Opacity(0)),
					ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 300 * time.Millisecond, Ease: ui.EaseOut}, Opacity: true}),
				)
				style.CornerFill(e, 0, [4]float32{10, 0, 0, 10}, face, face, face, nil, nil)
			})
		})
	}, 200, 100)
	r, _ := tt.Find("Leaving")
	x, y := int(r.X)+12, int(r.Y+r.H/2)
	if got := tt.Image().RGBAAt(x, y); distance(got, face) > 1 {
		t.Fatalf("resting face = %v, want %v", got, face)
	}
	show.Set(false)
	tt.Frame()
	tt.Advance(60 * time.Millisecond)
	if got := tt.Image().RGBAAt(x, y); distance(got, surface) < 20 {
		t.Fatalf("retained face disappeared before exit completed: %v", got)
	}
	tt.Advance(300 * time.Millisecond)
	if got := tt.Image().RGBAAt(x, y); distance(got, surface) > 1 {
		t.Fatalf("face remained after exit: %v", got)
	}
}

// TestHeadingTrackingTightensTheLine pins tracking-tight on the heading roles:
// the same text set as an H2 measures narrower than the same 30/36 role
// without the token, while body copy keeps the font's own spacing.
func TestHeadingTrackingTightensTheLine(t *testing.T) {
	const text = "Heading"
	var tracked, plain ui.Element
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Align(s.Start), s.Gap(theme.Space8)).Children(func() {
			style.Text(ui.Text(text), theme.H2()).Ref(&tracked)
			loose := theme.H2()
			loose.Tracking = 0
			style.Text(ui.Text(text), loose).Ref(&plain)
		})
	}, 400, 160)
	tt.Frame()
	trackedW, plainW := tracked.Bounds().W, plain.Bounds().W

	if trackedW <= 0 || plainW <= 0 {
		t.Fatalf("text bounds are empty (%v, %v)", trackedW, plainW)
	}
	if trackedW >= plainW {
		t.Fatalf("tracked heading = %v wide, untracked = %v; want the heading narrower", trackedW, plainW)
	}
}

// TestDisabledControlsKeepTheirRestingFace pins the shared helper against
// MyGo's disabled contract: Hovered and Pressed report false for a disabled
// element, as upstream's removed pointer events do, so a disabled row keeps
// its resting face under the pointer. Disabled comes before Background, as
// every component applies it, because Background snapshots the face for the
// frame. The enabled row proves the sampler sees hover when it should.
func TestDisabledControlsKeepTheirRestingFace(t *testing.T) {
	for _, mode := range []struct {
		name string
		dark bool
	}{
		{name: "light"},
		{name: "dark", dark: true},
	} {
		t.Run(mode.name, func(t *testing.T) {
			testDisabledControlsKeepTheirRestingFace(t, mode.dark)
		})
	}
}

func testDisabledControlsKeepTheirRestingFace(t *testing.T, dark bool) {
	t.Helper()
	var pal theme.Palette
	var hover s.Color
	var idle, live ui.Element
	tt := ui.NewTester(func() {
		theme.ApplyMode(dark)
		pal = theme.Colors()
		// A distinct translucent hover face makes a broken state change
		// detectable even when the default accent is only four percent ink.
		hover = pal.Primary.Alpha(0.25)
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(12), s.Background(pal.Background)).Children(func() {
			off := ui.ButtonBase().Style(s.Width(s.Fill), s.MinHeight(40)).Label("off")
			off = style.Disabled(off, true)
			off = style.Background(off, 8, pal.Accent, hover, hover)
			off.Ref(&idle)
			on := ui.ButtonBase().Style(s.Width(s.Fill), s.MinHeight(40)).Label("on")
			on = style.Background(on, 8, pal.Accent, hover, hover)
			on.Ref(&live)
		})
	}, 320, 180)
	tt.Frame()
	idleRect, liveRect := idle.Bounds(), live.Bounds()
	if idleRect.W <= 0 || liveRect.W <= 0 {
		t.Fatalf("rows are empty (%+v, %+v)", idleRect, liveRect)
	}

	offX, offY := int(idleRect.X)+8, int(idleRect.Y+idleRect.H/2)
	onX, onY := int(liveRect.X)+8, int(liveRect.Y+liveRect.H/2)

	// With the pointer away, both rows rest on the accent face.
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	img := tt.Image()
	restOff, restOn := img.RGBAAt(offX, offY), img.RGBAAt(onX, onY)
	if want := pal.Accent.Over(pal.Background); distance(restOn, want) > 1 {
		t.Fatalf("enabled row at rest = %v, want the composited accent face %v", restOn, want)
	}
	if pixelDistance(restOff, restOn) <= 1 {
		t.Fatalf("disabled row = %v is not dimmed like the resting row %v", restOff, restOn)
	}

	// The pointer leaves the disabled row exactly as it was.
	tt.MoveTo(ui.Point{X: idleRect.X + idleRect.W/2, Y: idleRect.Y + idleRect.H/2})
	gotOff := tt.Image().RGBAAt(offX, offY)
	if pixelDistance(gotOff, restOff) > 1 {
		t.Fatalf("disabled row under the pointer = %v, want its resting face %v", gotOff, restOff)
	}

	// The enabled row still takes the hover face.
	tt.MoveTo(ui.Point{X: liveRect.X + liveRect.W/2, Y: liveRect.Y + liveRect.H/2})
	got := tt.Image().RGBAAt(onX, onY)
	if want := hover.Over(pal.Background); distance(got, want) > 1 {
		t.Fatalf("enabled row under the pointer = %v, want the composited hover face %v", got, want)
	}
	if pixelDistance(got, restOn) <= 1 {
		t.Fatal("enabled hover did not change the rendered face")
	}
}

// distance is the largest channel difference between a rendered pixel and a
// colour, the tolerance paint tests use.
func distance(pixel color.RGBA, want s.Color) int {
	d := 0
	for _, c := range [][2]uint8{{pixel.R, want.R}, {pixel.G, want.G}, {pixel.B, want.B}} {
		diff := int(c[0]) - int(c[1])
		if diff < 0 {
			diff = -diff
		}
		if diff > d {
			d = diff
		}
	}
	return d
}

// pixelDistance is distance between two rendered pixels.
func pixelDistance(a, b color.RGBA) int {
	return distance(a, s.RGB(b.R, b.G, b.B))
}
