package form

import (
	"math"
	"strconv"

	"github.com/Cyenoch/mygoui/internal/formstyle"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/internal/touchhint"
	"github.com/Cyenoch/mygoui/theme"
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SliderMark is an optional labelled tick on a horizontal slider.
type SliderMark struct {
	Value float64
	Label string
}

// SliderState is the caller-owned value of a slider. Value drives a
// single-thumb slider; Low and High together drive a two-thumb range. Any
// nil signal renders that slider disabled.
type SliderState struct {
	Value *ui.Signal[float64]
	Low   *ui.Signal[float64]
	High  *ui.Signal[float64]
}

// IsRange reports whether Low and High are both present.
func (s SliderState) IsRange() bool { return s.Low != nil && s.High != nil }

// SliderOptions configures a slider. A zero Min and Max give the
// upstream 0..100 range; any other empty range becomes Min..Min+1. Step snaps
// drags and keyboard moves; a non-positive Step leaves the native
// hundredth-of-the-range keyboard step.
//
// Marks draw labelled ticks below a horizontal track. Vertical sliders support
// only a single thumb: ui.RangeSlider is horizontal, so a Vertical two-thumb
// state keeps its horizontal layout. Height sets a vertical track's length.
type SliderOptions struct {
	State       SliderState
	Label       string
	Description string
	Error       string
	Min         float64
	Max         float64
	Step        float64
	Marks       []SliderMark
	Vertical    bool
	Height      float32
	Disabled    bool
	Invalid     bool
	HideOutput  bool
	Format      func(float64) string
	OnChange    func()
}

// Slider is a native slider with a primary-color track and round thumb.
// Drags and the arrows, Home and End change the caller's value; a two-thumb
// state is ordered by the native range slider, so the thumbs never cross.
func Slider(o SliderOptions) ui.Element {
	// An error message implies the invalid state.
	c := ui.Current()
	o.Invalid = o.Invalid || o.Error != ""
	min, max := o.Min, o.Max
	if min == 0 && max == 0 {
		max = 100
	}
	if max <= min {
		max = min + 1
	}
	step := o.Step
	if step < 0 {
		step = 0
	}
	state := o.State
	disabled := o.Disabled
	if !state.IsRange() {
		if state.Value == nil {
			state.Value = state.Low
		}
		if state.Value == nil {
			state.Value = ui.NewSignal(min)
			disabled = true
		}
	}
	// Range clamping happens inside RangeSlider / Watch rather than writing caller signals during build.
	if state.IsRange() {
		ui.Watch(state.Low.Get, func(v, _ float64) {
			clamped := math.Max(min, math.Min(v, state.High.Peek()))
			if clamped != v {
				state.Low.Set(clamped)
			}
		})
		ui.Watch(state.High.Get, func(v, _ float64) {
			clamped := math.Min(max, math.Max(state.Low.Peek(), v))
			if clamped != v {
				state.High.Set(clamped)
			}
		})
	}
	errText := formstyle.ErrorText(o.Invalid, o.Error)
	if o.Format == nil {
		o.Format = sliderNumberFormat(step)
	}

	gap := theme.Space(1)
	if o.Vertical && !state.IsRange() {
		gap = theme.Space(2)
	}
	root := ui.Column().Style(mygostyle.MinWidth(0), mygostyle.Width(mygostyle.Fill), mygostyle.Gap(gap))
	if o.Description != "" {
		root.Description(o.Description)
	}
	if errText != "" {
		root.Error(errText)
	}

	root.Children(func() {
		if o.Vertical && !state.IsRange() {
			sliderVertical(c, o, state, min, max, step, disabled, errText)
			return
		}
		if !o.HideOutput || o.Label != "" {
			ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Align(mygostyle.Center), mygostyle.Gap(theme.Space(2))).Children(func() {
				if o.Label != "" {
					style.Text(ui.Text(o.Label), theme.Label()).Style(
						mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).Foreground }),
					)
				}
				if !o.HideOutput {
					ui.Spacer()
					sliderOutput(c, o, state)
				}
			})
		}
		if state.IsRange() {
			sliderRange(c, o, state, min, max, step, disabled, errText)
		} else {
			sliderSingle(c, o, state, min, max, step, disabled, errText)
		}
		if len(o.Marks) > 0 {
			sliderMarks(c, o, min, max, sliderEdgePad(state.IsRange()))
		}
		if o.Description != "" {
			Description(o.Description)
		}
		if errText != "" {
			FieldError(errText)
		}
	})
	return style.Disabled(root, disabled)
}

// sliderSingle builds a one-thumb horizontal track.
func sliderSingle(c *ui.Context, o SliderOptions, state SliderState, min, max, step float64, disabled bool, errText string) {
	pad := sliderEdgePad(false)
	trackH := theme.Scale(20)
	knobW := theme.Scale(16)
	innerW, innerH := knobW, knobW
	radius := knobW / 2
	innerRadius := radius

	el := ui.SliderBase(state.Value, min, max, ui.SliderOptions{Step: step}).
		Style(mygostyle.Height(trackH), mygostyle.Padding(0, pad, 0, pad)).
		FocusRing(false).Label(o.Label)
	if o.Description != "" {
		el.Description(o.Description)
	}
	if errText != "" {
		el.Error(errText)
	}
	if o.OnChange != nil && !disabled {
		el.OnChange(o.OnChange)
	}
	pressed := trackPress(el)
	scale := sliderThumbScale(pressed.Get)
	f := sliderShown(func() float32 { return sliderFraction(state.Value.Get(), min, max) }, pressed.Get)
	ui.Effect(func() {
		touchhint.Held(pressed.Get())
		_ = f.Get()
		_ = scale.Get()
		_ = el.FocusVisible()
		_ = c.Direction()
		_ = theme.ColorsFor(c)
		el.Repaint()
	})
	ui.OnCleanup(func() { touchhint.Held(false) })
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		t := theme.ColorsFor(c)
		isRTL := c.Direction() == ui.RightToLeft
		x := r.X + pad + (r.W-2*pad)*f.Peek()
		if isRTL {
			x = r.X + r.W - pad - (r.W-2*pad)*f.Peek()
		}
		sliderPaintTrack(p, r, t, x, isRTL, radius, trackH)
		thumb := ui.Rect{X: x - knobW/2, Y: r.Y + (r.H-knobW)/2, W: knobW, H: knobW}
		sliderPaintThumb(p, t, thumb, innerW, innerH, innerRadius, scale.Peek(), el.FocusVisible(), radius)
	})
}

// sliderRange builds a two-thumb track over the native range slider, whose
// knobs carry the keyboard and drag input.
func sliderRange(c *ui.Context, o SliderOptions, state SliderState, min, max, step float64, disabled bool, errText string) {
	pad := sliderEdgePad(true)
	trackH := theme.Scale(20)
	knobW := theme.Scale(16)
	innerW, innerH := knobW, knobW
	radius := knobW / 2
	innerRadius := radius

	el := ui.RangeSlider(state.Low, state.High, min, max, step).Label(o.Label)
	if o.Description != "" {
		el.Description(o.Description)
	}
	if errText != "" {
		el.Error(errText)
	}
	if o.OnChange != nil && !disabled {
		el.OnChange(o.OnChange)
	}
	pressed := trackPress(el)
	scale := sliderThumbScale(pressed.Get)
	f0 := sliderShown(func() float32 { return sliderFraction(state.Low.Get(), min, max) }, pressed.Get)
	f1 := sliderShown(func() float32 { return sliderFraction(state.High.Get(), min, max) }, pressed.Get)
	ui.Effect(func() {
		touchhint.Held(pressed.Get())
		_ = f0.Get()
		_ = f1.Get()
		_ = scale.Get()
		_ = el.FocusWithin()
		_ = c.Direction()
		_ = theme.ColorsFor(c)
		el.Repaint()
	})
	ui.OnCleanup(func() { touchhint.Held(false) })
	// Draw replaces the native track and knobs; DrawOver would leave them
	// showing around this face.
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		t := theme.ColorsFor(c)
		isRTL := c.Direction() == ui.RightToLeft
		x0 := r.X + pad + (r.W-2*pad)*f0.Peek()
		x1 := r.X + pad + (r.W-2*pad)*f1.Peek()
		if isRTL {
			x0, x1 = 2*r.X+r.W-x0, 2*r.X+r.W-x1
		}
		if x1 < x0 {
			x0, x1 = x1, x0
		}
		track := ui.Rect{X: r.X, Y: r.Y + (trackH-theme.ScaleFor(c, 4))/2, W: r.W, H: theme.ScaleFor(c, 4)}
		p.Fill(track, t.Input, track.H/2)
		p.Fill(ui.Rect{X: x0, Y: track.Y, W: x1 - x0, H: track.H}, t.Primary, track.H/2)
		sc := scale.Peek()
		fw := el.FocusWithin()
		for _, x := range [2]float32{x0, x1} {
			thumb := ui.Rect{X: x - knobW/2, Y: r.Y + (trackH-knobW)/2, W: knobW, H: knobW}
			sliderPaintThumb(p, t, thumb, innerW, innerH, innerRadius, sc, fw, radius)
		}
	})
}

// sliderVertical builds the vertical single-thumb slider: output above,
// a 20 DIP track, and the label below.
func sliderVertical(c *ui.Context, o SliderOptions, state SliderState, min, max, step float64, disabled bool, errText string) {
	pad := theme.Scale(14)
	trackW := theme.Scale(20)
	knobH := theme.Scale(16)
	innerW, innerH := knobH, knobH
	height := o.Height
	if height <= 0 {
		height = theme.Scale(160)
	}
	radius := knobH / 2
	innerRadius := radius

	if !o.HideOutput {
		ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center)).Children(func() {
			sliderOutput(c, o, state)
		})
	}
	ui.Row().Style(mygostyle.Width(mygostyle.Fill)).Children(func() {
		ui.Spacer()
		el := ui.SliderBase(state.Value, min, max, ui.SliderOptions{Orientation: ui.Vertical, Step: step}).
			Style(mygostyle.Width(trackW), mygostyle.Height(height), mygostyle.Padding(pad, 0, pad, 0)).
			FocusRing(false).Label(o.Label)
		if o.Description != "" {
			el.Description(o.Description)
		}
		if errText != "" {
			el.Error(errText)
		}
		if o.OnChange != nil && !disabled {
			el.OnChange(o.OnChange)
		}
		pressed := trackPress(el)
		scale := sliderThumbScale(pressed.Get)
		f := sliderShown(func() float32 { return sliderFraction(state.Value.Get(), min, max) }, pressed.Get)
		ui.Effect(func() {
			touchhint.Held(pressed.Get())
			_ = f.Get()
			_ = scale.Get()
			_ = el.FocusVisible()
			_ = theme.ColorsFor(c)
			el.Repaint()
		})
		ui.OnCleanup(func() { touchhint.Held(false) })
		el.Draw(func(p *ui.Painter, r ui.Rect) {
			t := theme.ColorsFor(c)
			x := r.X + r.W/2
			cy := r.Y + r.H - pad - (r.H-2*pad)*f.Peek()
			track := ui.Rect{X: x - theme.ScaleFor(c, 2), Y: r.Y, W: theme.ScaleFor(c, 4), H: r.H}
			p.Fill(track, t.Input, track.W/2)
			p.Fill(ui.Rect{X: track.X, Y: cy, W: track.W, H: track.Y + track.H - cy}, t.Primary, track.W/2)
			thumb := ui.Rect{X: x - knobH/2, Y: cy - knobH/2, W: knobH, H: knobH}
			sliderPaintThumb(p, t, thumb, innerW, innerH, innerRadius, scale.Peek(), el.FocusVisible(), radius)
		})
		ui.Spacer()
	})
	if o.Label != "" {
		ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center)).Children(func() {
			style.Text(ui.Text(o.Label), theme.Label()).Style(
				mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).Foreground }),
			)
		})
	}
	if o.Description != "" {
		ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center)).Children(func() {
			Description(o.Description)
		})
	}
	if errText != "" {
		FieldError(errText)
	}
}

// sliderEdgePad is the horizontal room a horizontal track leaves for its
// thumb at either end; marks use it so they line up with the thumbs.
func sliderEdgePad(twoThumbs bool) float32 {
	if twoThumbs {
		return float32(theme.Space(5)) / 2
	}
	return theme.Scale(14)
}

// sliderPaintTrack paints Coss's four-DIP rail and selected interval.
func sliderPaintTrack(p *ui.Painter, r ui.Rect, t theme.Palette, x float32, rtl bool, radius, trackH float32) {
	track := ui.Rect{X: r.X, Y: r.Y + (r.H-4)/2, W: r.W, H: 4}
	p.Fill(track, t.Input, 2)
	fill := ui.Rect{X: track.X, Y: track.Y, H: track.H}
	if rtl {
		fill.W = track.X + track.W - x
		fill.X = x
	} else {
		fill.W = x - track.X
	}
	p.Fill(fill, t.Primary, 2)
}

// sliderShown is the fraction a slider draws: it eases to a value the
// application set and follows a held pointer at once.
func sliderShown(target func() float32, held func() bool) *ui.Animated {
	m := theme.Motion()
	anim := ui.Animation{Duration: m.Reveal, Ease: m.Ease}
	a := ui.NewAnimated(target(), anim)
	ui.Watch(target, func(next, _ float32) {
		if held != nil && held() {
			a.Jump(next)
			return
		}
		a.Animate(next, anim)
	})
	return a
}

func sliderThumbScale(pressed func() bool) *ui.Animated {
	m := theme.Motion()
	return ui.AnimateTo(func() float32 {
		if pressed() {
			return theme.Effects().ThumbPressScale
		}
		return 1
	}, ui.Animation{Duration: m.State, Ease: m.Ease})
}

func sliderPaintThumb(p *ui.Painter, t theme.Palette, thumb ui.Rect, innerW, innerH, innerRadius, scale float32, focused bool, radius float32) {
	w, h := innerW*scale, innerH*scale
	inner := ui.Rect{X: thumb.X + (thumb.W-w)/2, Y: thumb.Y + (thumb.H-h)/2, W: w, H: h}
	r := min(w, h) / 2
	p.Shadow(inner, r, 0, 1, 2, 0, mygostyle.RGBA(0, 0, 0, 0.05))
	p.Fill(inner, mygostyle.RGB(255, 255, 255), r)
	p.Border(inner, t.Input, theme.Hairline, r)
	if focused {
		p.Border(choiceExpand(inner, 3), t.Ring.Alpha(0.24), 3, r+3)
	}
}

// sliderMarks draws labelled ticks below a horizontal slider, each label
// under its tick. The ticks and labels sit in a row inset by the track's horizontal padding, so a mark at a
// value lines up with the thumb there instead of with the track's edge.
func sliderMarks(c *ui.Context, o SliderOptions, min, max float64, pad float32) {
	tickH := theme.Scale(4)
	labelTop := tickH + theme.Scale(theme.Space(1))
	height := labelTop + theme.Scale(16)
	fracs := make([]float32, len(o.Marks))
	for i, mark := range o.Marks {
		fracs[i] = sliderFraction(mark.Value, min, max)
	}
	ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(height), mygostyle.Padding(0, pad, 0, pad)).Children(func() {
		row := ui.Box().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(height))
		ui.Effect(func() {
			_ = c.Direction()
			_ = theme.ColorsFor(c)
			row.Repaint()
		})
		row.Draw(func(p *ui.Painter, r ui.Rect) {
			t := theme.ColorsFor(c)
			rtl := c.Direction() == ui.RightToLeft
			for _, f := range fracs {
				x := r.X + r.W*f
				if rtl {
					x = r.X + r.W - r.W*f
				}
				p.Fill(ui.Rect{X: x - 0.5, Y: r.Y, W: 1, H: tickH}, t.Muted, 0)
			}
		})
		row.Children(func() {
			for i, mark := range o.Marks {
				if mark.Label == "" {
					continue
				}
				style.Text(ui.Text(mark.Label), theme.XS()).Style(
					mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).Muted }),
					mygostyle.Position(mygostyle.Absolute),
					mygostyle.Top(labelTop),
					mygostyle.InsetStart(mygostyle.Percent(fracs[i]*100)),
					mygostyle.MarginStart(-24),
					mygostyle.Width(48),
					mygostyle.TextAlign(mygostyle.Center),
				)
			}
		})
	})
}

// sliderOutput renders the formatted value or range.
func sliderOutput(c *ui.Context, o SliderOptions, state SliderState) {
	format := o.Format
	if format == nil {
		format = sliderNumberFormat(0)
	}
	text := func() string {
		switch {
		case state.IsRange():
			return format(state.Low.Get()) + " – " + format(state.High.Get())
		case state.Value != nil:
			return format(state.Value.Get())
		}
		return ""
	}
	style.Text(ui.Text(text), theme.SM()).Style(
		mygostyle.FontWeight(mygostyle.Weight(theme.WeightMedium)),
		mygostyle.FontFeatures("tnum"),
		mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).Foreground }),
		mygostyle.SingleLine(true),
	)
}

// sliderNumberFormat returns the output formatter for a slider's step: whole
// decimals for a snapping step, at most two otherwise.
func sliderNumberFormat(step float64) func(float64) string {
	if step > 0 {
		d := numberDecimals(step)
		return func(v float64) string { return strconv.FormatFloat(v, 'f', d, 64) }
	}
	return func(v float64) string {
		return strconv.FormatFloat(math.Round(v*100)/100, 'f', -1, 64)
	}
}

// sliderFraction maps v within lo..hi to 0..1, clamped.
func sliderFraction(v, lo, hi float64) float32 {
	if hi <= lo {
		return 0
	}
	f := (v - lo) / (hi - lo)
	if f <= 0 {
		return 0
	}
	if f >= 1 {
		return 1
	}
	return float32(f)
}
