package mygoui

import (
	"math"
	"strconv"
	"time"

	"github.com/Cyenoch/mygoui/internal/busy"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	"github.com/egoist/mygo/plugins/loading"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// IndicatorColor is the color of a progress or meter indicator. Its zero
// value uses the primary color, unlike the status colors used by chips.
type IndicatorColor uint8

const (
	IndicatorAccent IndicatorColor = iota
	IndicatorDefault
	IndicatorSuccess
	IndicatorWarning
	IndicatorDanger
)

// ProgressSize selects a native meter or progress track height.
type ProgressSize uint8

const (
	ProgressMedium ProgressSize = iota
	ProgressSmall
	ProgressLarge
)

// progressDuration is how long a quantity takes to reach a new value. Only
// the bar and the ring move this way, so it is timed here.
const progressDuration = 500 * time.Millisecond

// indicatorAnimation is the cadence of a value change. The ring paints with
// it; the bar's fill is a box, which MyGo lays out at each width on the way,
// so the track never jumps and asks for frames only while the value moves.
func indicatorAnimation() ui.Animation {
	return ui.Animation{Duration: progressDuration, Ease: theme.Motion().Ease}
}

// progressFill lays the bar's fill in its track and eases a value change,
// unless the desktop asks for less motion.
func progressFill(pct func() float32, height, radius float32, fill func() s.Color) {
	move := indicatorAnimation()
	ui.Box().Style(
		s.Height(height),
		s.Width(func() s.Length { return s.Percent(pct() * 100) }),
		s.Radius(radius),
		s.Background(fill),
		ui.Animate(&ui.Transition{Animation: move, Size: true, Colors: true}),
	)
}

// ProgressOptions configures a bar indicator.
type ProgressOptions struct {
	Label           string
	Value, Min, Max float64
	ValueFunc       func() float64
	Indeterminate   bool
	Color           IndicatorColor
	ColorFunc       func() IndicatorColor
	Size            ProgressSize
	ShowOutput      bool
	OutputText      string
}

// ProgressBar draws a linear determinate or indeterminate indicator, with an
// optional label and value output above the track.
func ProgressBar(o ProgressOptions) ui.Element {
	c := ui.Current()
	lo, hi := progressBounds(o.Min, o.Max)
	val := func() float64 {
		if o.ValueFunc != nil {
			return o.ValueFunc()
		}
		return o.Value
	}
	e := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.Space(2))).
		Role(ui.RoleProgress).Label(o.Label)
	if o.Indeterminate {
		e.Range(0, 1, -1)
	} else if o.ValueFunc != nil {
		e.Range(lo, hi, val)
	} else {
		e.Range(lo, hi, o.Value)
	}
	e.Children(func() {
		var output func() string
		if o.ShowOutput {
			output = func() string {
				cur := o
				cur.Value = val()
				return progressText(cur)
			}
		}
		progressHeading(o.Label, o.ShowOutput, output)
		height, radius := progressMetrics(o.Size)
		fill := func() s.Color {
			color := o.Color
			if o.ColorFunc != nil {
				color = o.ColorFunc()
			}
			return indicatorFill(c, color)
		}
		track := ui.Box().Style(
			s.Width(s.Fill),
			s.Height(height),
			s.Radius(radius),
			s.Overflow(s.Clip),
			s.Background(func() s.Color { return theme.ColorsFor(c).Input }),
		)
		if o.Indeterminate {
			start := c.Now()
			fillColor := ui.NewMemo(fill)
			ui.Effect(func() {
				_ = fillColor.Get()
				track.Repaint()
			})
			track.DrawOver(func(p *ui.Painter, r ui.Rect) {
				if r.W <= 0 || r.H <= 0 {
					return
				}
				reduced := p.ReduceMotion()
				x, band := busy.Sweep(r.X, r.W, p.Now().Sub(start), reduced)
				p.Clip(r, radius, func() {
					p.Fill(ui.Rect{X: x, Y: r.Y, W: band, H: r.H}, fillColor.Peek(), radius)
				})
				if !reduced {
					p.AnimationFrameRate(60)
				}
			})
		} else {
			pct := func() float32 { return progressFraction(val(), lo, hi) }
			track.Children(func() {
				progressFill(pct, height, radius, fill)
			})
		}
	})
	return e
}

// MeterOptions configures a quantity within a known range.
type MeterOptions struct {
	Label           string
	Value, Min, Max float64
	ValueFunc       func() float64
	Color           IndicatorColor
	ColorFunc       func() IndicatorColor
	Size            ProgressSize
	ShowOutput      bool
	OutputText      string
}

// Meter renders a coss ui meter with its label and output.
func Meter(o MeterOptions) ui.Element {
	c := ui.Current()
	lo, hi := progressBounds(o.Min, o.Max)
	val := func() float64 {
		if o.ValueFunc != nil {
			return o.ValueFunc()
		}
		return o.Value
	}
	e := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.Space(2))).
		Role(ui.RoleMeter).Label(o.Label)
	if o.ValueFunc != nil {
		e.Range(lo, hi, val)
	} else {
		e.Range(lo, hi, o.Value)
	}
	e.Children(func() {
		var output func() string
		if o.ShowOutput {
			output = func() string {
				cur := o
				cur.Value = val()
				return meterText(cur)
			}
		}
		progressHeading(o.Label, o.ShowOutput, output)
		height, _ := progressMetrics(o.Size)
		if o.Size == ProgressMedium {
			height = theme.Space(2)
		}
		radius := float32(0)
		pct := func() float32 { return progressFraction(val(), lo, hi) }
		fill := func() s.Color {
			color := o.Color
			if o.ColorFunc != nil {
				color = o.ColorFunc()
			}
			return indicatorFill(c, color)
		}
		ui.Box().Style(
			s.Width(s.Fill),
			s.Height(height),
			s.Radius(radius),
			s.Overflow(s.Clip),
			s.Background(func() s.Color { return theme.ColorsFor(c).Input }),
		).Children(func() {
			progressFill(pct, height, radius, fill)
		})
	})
	return e
}

func progressHeading(label string, showOutput bool, output func() string) {
	if label == "" && !showOutput {
		return
	}
	c := ui.Current()
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
		if label != "" {
			ts := theme.SM()
			ts.Weight = theme.WeightMedium
			style.Text(ui.Text(label), ts).Style(s.TextColor(func() s.Color { return theme.ColorsFor(c).Foreground }))
		}
		if showOutput && output != nil {
			ui.Spacer()
			ts := theme.SM()
			ts.Weight = theme.WeightMedium
			style.Text(ui.Text(output), ts).Style(
				s.TextColor(func() s.Color { return theme.ColorsFor(c).Foreground }),
				s.FontFeatures("tnum"),
			)
		}
	})
}

func progressMetrics(size ProgressSize) (height, radius float32) {
	height, radius = theme.Space(1.5), 999
	switch size {
	case ProgressSmall:
		height, radius = theme.Space(1), 999
	case ProgressLarge:
		height, radius = theme.Space(2), 999
	}
	return height, radius
}

func progressText(o ProgressOptions) string {
	if o.OutputText != "" {
		return o.OutputText
	}
	if o.Indeterminate {
		return locale.M().Loading
	}
	return percentText(o.Value, o.Min, o.Max)
}

func meterText(o MeterOptions) string {
	if o.OutputText != "" {
		return o.OutputText
	}
	return percentText(o.Value, o.Min, o.Max)
}

func progressBounds(min, max float64) (float64, float64) {
	if max == 0 && min == 0 {
		return 0, 100
	}
	if max <= min {
		return min, min + 1
	}
	return min, max
}

func progressFraction(value, min, max float64) float32 {
	if max <= min {
		return 0
	}
	return clamp01((value - min) / (max - min))
}

func percentText(value, min, max float64) string {
	lo, hi := progressBounds(min, max)
	return strconv.Itoa(int(progressFraction(value, lo, hi)*100+0.5)) + "%"
}

func indicatorFill(c *ui.Context, color IndicatorColor) s.Color {
	t := theme.ColorsFor(c)
	switch color {
	case IndicatorDefault:
		return t.DefaultForeground
	case IndicatorSuccess:
		return t.Success
	case IndicatorWarning:
		return t.Warning
	case IndicatorDanger:
		return t.Danger
	}
	return t.Primary
}

func clamp01(v float64) float32 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return float32(v)
}

// ProgressCircleOptions configures a circular indicator.
type ProgressCircleOptions struct {
	Label           string
	Value, Min, Max float64
	ValueFunc       func() float64
	Indeterminate   bool
	Color           IndicatorColor
	ColorFunc       func() IndicatorColor
	Size            ProgressSize
	ShowOutput      bool
}

// ProgressCircle draws a determinate ring or an indeterminate native spinner
// and exposes its progress through native accessibility semantics.
func ProgressCircle(o ProgressCircleOptions) ui.Element {
	c := ui.Current()
	size := float32(28)
	switch o.Size {
	case ProgressSmall:
		size = 20
	case ProgressLarge:
		size = 36
	}
	size = theme.ScaleFor(c, size)
	lo, hi := progressBounds(o.Min, o.Max)
	val := func() float64 {
		if o.ValueFunc != nil {
			return o.ValueFunc()
		}
		return o.Value
	}
	label := func() string {
		if o.Label != "" {
			return o.Label
		}
		if o.Indeterminate {
			return locale.M().Loading
		}
		return percentText(val(), o.Min, o.Max)
	}
	if o.Indeterminate {
		return ui.Box().Style(s.Width(size), s.Height(size), s.NoShrink(true)).Children(func() {
			loading.Ring(loading.Options{Size: size, Color: indicatorFill(c, o.Color), FrameRate: busy.FrameRate}).Label(label())
		})
	}
	e := ui.Box().Style(s.Width(size), s.Height(size), s.NoShrink(true)).Role(ui.RoleProgress)
	if o.ValueFunc != nil {
		e.Range(lo, hi, val)
	} else {
		e.Range(lo, hi, o.Value)
	}
	if o.Label != "" {
		e.Label(o.Label)
	} else if o.ValueFunc != nil {
		e.Label(label)
	} else {
		e.Label(label())
	}

	progress := ui.AnimateTo(func() float32 { return progressFraction(val(), lo, hi) }, indicatorAnimation())
	anim := indicatorAnimation()
	fill := ui.AnimateColorTo(func() s.Color { return indicatorFill(c, o.Color) }, anim)
	track := ui.NewMemo(func() s.Color { return theme.ColorsFor(c).Default })
	ui.Effect(func() {
		_ = progress.Get()
		_ = fill.Get()
		_ = track.Get()
		e.Repaint()
	})
	e.Draw(func(p *ui.Painter, r ui.Rect) {
		drawRing(p, r, progress.Peek(), fill.Peek(), track.Peek())
	})
	if o.ShowOutput {
		e.Children(func() {
			ui.Box().Style(s.Width(size), s.Height(size), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				out := ui.Text(func() string { return percentText(val(), o.Min, o.Max) })
				if o.ValueFunc == nil {
					out = ui.Text(percentText(o.Value, o.Min, o.Max))
				}
				style.Text(out, theme.XS()).
					Style(s.TextColor(func() s.Color { return theme.ColorsFor(c).Muted }), s.FontFeatures("tnum"))
			})
		})
	}
	return e
}

// ringDirections holds the unit-circle offsets of the progress ring's dots.
// They depend only on the segment count, not on a frame or a context.
var ringDirections = func() (dirs [90][2]float32) {
	const segments = 90
	for i := range dirs {
		angle := -1.5707963 + float32(i)*(6.2831853/segments)
		dirs[i] = [2]float32{float32(math.Cos(float64(angle))), float32(math.Sin(float64(angle)))}
	}
	return dirs
}()

func drawRing(p *ui.Painter, r ui.Rect, progress float32, fill, track s.Color) {
	const segments = 90
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	radius := min(r.W, r.H)/2 - 1
	if radius <= 0 {
		return
	}
	dot := radius * (6.2831853 / segments) * 1.15
	if dot < 2 {
		dot = 2
	}
	for i := range segments {
		dir := ringDirections[i]
		x := cx + radius*dir[0]
		y := cy + radius*dir[1]
		color := track
		if float32(i)/segments < progress {
			color = fill
		}
		p.Fill(ui.Rect{X: x - dot/2, Y: y - dot/2, W: dot, H: dot}, color, dot/2)
	}
}
