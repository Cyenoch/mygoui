// Package busy holds the loading treatment components share, so a pending
// button, a working field and a refreshing list fade, wait and dim alike.
package busy

import (
	"math"
	"time"

	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	"github.com/egoist/mygo/plugins/loading"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LineHeight is the height of the refresh line, before scaling.
const LineHeight = 2

// FrameRate caps the loading indicators' redraws per second.
const FrameRate = 60

// fade is the crossfade between content and its indicator: a state change
// in place.
func fade() ui.Animation {
	m := theme.Motion()
	return ui.Animation{Duration: m.State, Ease: m.Ease, NonMotion: true}
}

// Swap returns an animated value moving between content (0) and its indicator
// (1) as on changes. A press is answered at once, so there is no wait.
func Swap(on func() bool) *ui.Animated {
	return ui.AnimateTo(func() float32 { return target(on()) }, fade())
}

// Show returns the opacity of a region's indicator. It waits before fading
// in and leaves at once, so content that arrives is not held back. A region
// built already loading waits too: the animation starts at 0 and targets 1
// after LoadingDelay.
func Show(on func() bool) *ui.Animated {
	a := ui.NewAnimated(0, fade())
	ui.Watch(on, func(v, _ bool) {
		anim := fade()
		if v {
			anim.Delay = theme.Effects().LoadingDelay
			a.Animate(1, anim)
		} else {
			a.Animate(0, anim)
		}
	})
	return a
}

func target(on bool) float32 {
	if on {
		return 1
	}
	return 0
}

// Dim fades content under a refresh by shown, the value Show returned, and
// takes its input away while on.
func Dim[V ui.BoolValue](content ui.Element, on V, shown *ui.Animated) ui.Element {
	return content.Style(ui.LiveOpacity(func() float32 { return Dimmed(shown.Get()) })).IgnoreInput(on)
}

// Dimmed is the opacity content takes under a refresh shown this far.
func Dimmed(shown float32) float32 { return 1 - (1-theme.Effects().RefreshOpacity)*shown }

// Spinner is the arc indicator at size DIPs, before scaling, named Loading.
func Spinner(size float32, ink s.Color) ui.Element {
	return loading.Arc(loading.Options{
		Size: theme.Scale(size), Color: ink, Duration: theme.Effects().SpinnerPeriod,
		FrameRate: FrameRate,
	}).Label(locale.M().Loading)
}

// PaintSpinner paints the arc indicator centered on (x, y) for a control
// that cannot hold a child, such as a native editor. It turns once a spinner
// period and rests still under reduced motion.
func PaintSpinner(p *ui.Painter, x, y, size float32, ink s.Color, still bool) {
	const steps = 12
	turn := 0.0
	if !still {
		period := theme.Effects().SpinnerPeriod.Milliseconds()
		turn = float64(p.Now().UnixMilli()%period) / float64(period) * 2 * math.Pi
		p.AnimationFrameRate(FrameRate)
	}
	width := size * 2.5 / 24
	radius := float64(size/2 - width/2)
	var points [steps + 1][2]float32
	for i := range points {
		a := turn + float64(i)/steps*1.8
		points[i] = [2]float32{x + float32(radius*math.Cos(a)), y + float32(radius*math.Sin(a))}
	}
	p.StrokePolyline(points[:], width, ink)
}

// Sweep returns where the band of an indeterminate line from x, w wide,
// starts after elapsed, and how wide it is: the theme's SweepBand of the
// width, entering from wholly before the line and leaving wholly past it
// over each SweepPeriod, easing in and out. A narrow band travels further,
// so it leaves the far edge before the next pass. Reduced motion holds it at
// the start.
func Sweep(x, w float32, elapsed time.Duration, reduced bool) (from, band float32) {
	fx := theme.Effects()
	band = w * fx.SweepBand
	if reduced {
		return x, band
	}
	phase := float32(elapsed%fx.SweepPeriod) / float32(fx.SweepPeriod)
	return x - band + ui.EaseInOut(phase)*max(band*4.5, w+band), band
}

// Line lays an indeterminate line over the top edge of the region while shown
// is above zero, inset by its corner radius so it needs no clip.
func Line(shown *ui.Animated, inset float32) {
	c := ui.Current()
	start := c.Now()
	ui.Show(func() bool { return shown.Get() > 0 }, func() {
		ui.Box().Style(
			s.Position(s.Absolute), s.Top(0), s.Left(inset), s.Right(inset),
			s.Height(func() float32 { return theme.Scale(LineHeight) }),
			ui.LiveOpacity(shown),
		).PassThrough(true).Role(ui.RoleStatus).Label(locale.M().Loading).Draw(func(p *ui.Painter, r ui.Rect) {
			if r.W <= 0 {
				return
			}
			reduced := p.ReduceMotion()
			ink := theme.ColorsForMode(p.Theme().Dark).Primary
			x, band := Sweep(r.X, r.W, p.Now().Sub(start), reduced)
			left, right := max(x, r.X), min(x+band, r.X+r.W)
			if right > left {
				p.Fill(ui.Rect{X: left, Y: r.Y, W: right - left, H: r.H}, ink, r.H/2)
			}
			if !reduced {
				p.AnimationFrameRate(FrameRate)
			}
		})
	})
}
