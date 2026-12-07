package color

import (
	"math"
	"strconv"

	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/theme"
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ColorSliderOptions configures one channel slider with the gradient
// track and thumb.
type ColorSliderOptions struct {
	// Label names the slider for assistive technology, such as "Hue".
	Label   string
	State   *ColorState
	Channel ColorChannel
	// ShowOutput shows the channel's current value beside the label.
	ShowOutput bool
	Vertical   bool
	Disabled   bool
	// Height is a vertical slider's length in DIPs. Zero uses 160.
	Height float32
	// Format overrides how the current value reads.
	Format func(value float64) string
	// OnChange reports that the user moved the slider.
	OnChange func()

	// autofocus focuses the track as it appears, when the picker's panel
	// opens.
	autofocus bool
}

// ColorSlider is a single-channel color slider. It paints a gradient
// of the channel's range with a draggable thumb; arrows move by one unit (ten
// with Shift), Up raising the value in either orientation, and Home and End
// go to the ends.
func ColorSlider(o ColorSliderOptions) ui.Element {
	c := ui.Current()
	if c == nil || o.State == nil {
		return ui.Element{}
	}
	s := o.State
	s.init()
	ch := o.Channel
	_, lo, hi := s.ChannelValue(ch)
	format := o.Format
	if format == nil {
		format = func(v float64) string {
			n := strconv.FormatInt(int64(math.Round(v)), 10)
			switch {
			case ch.Percent():
				return n + "%"
			case ch == ChannelHue:
				return n + "°"
			}
			return n
		}
	}
	label := o.Label
	if label == "" {
		label = ch.String()
	}

	ink := func() mygostyle.Color { return theme.ColorsFor(c).Foreground }
	outputText := func() string {
		_ = s.watch()
		v, _, _ := s.ChannelValue(ch)
		return format(v)
	}

	attrs := []mygostyle.Attr{mygostyle.MinWidth(0)}
	if o.Vertical {
		attrs = append(attrs, mygostyle.Shrink(0), mygostyle.Align(mygostyle.Center), mygostyle.Gap(theme.Space(2)))
	} else {
		attrs = append(attrs, mygostyle.Width(mygostyle.Fill), mygostyle.Gap(theme.Space(1)))
	}
	slider := ui.Column().Style(attrs...).Disabled(o.Disabled)
	slider.Children(func() {
		if o.Vertical {
			if o.ShowOutput {
				style.Text(ui.Text(outputText), theme.Label()).
					Style(mygostyle.TextColor(ink), mygostyle.SingleLine(true), mygostyle.FontFeatures("tnum"))
			}
			colorSliderTrack(c, o, label, lo, hi, 16, s, format)
			style.Text(ui.Text(label), theme.Label()).Style(mygostyle.TextColor(ink))
			return
		}
		if o.ShowOutput {
			ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.SpaceBetween)).Children(func() {
				style.Text(ui.Text(label), theme.Label()).Style(mygostyle.TextColor(ink))
				style.Text(ui.Text(outputText), theme.Label()).
					Style(mygostyle.TextColor(ink), mygostyle.SingleLine(true), mygostyle.FontFeatures("tnum"))
			})
		} else {
			style.Text(ui.Text(label), theme.Label()).Style(mygostyle.TextColor(ink))
		}
		colorSliderTrack(c, o, label, lo, hi, 16, s, format)
	})
	return style.Disabled(slider, o.Disabled)
}

// colorSliderTrack builds the focusable gradient track and its thumb.
func colorSliderTrack(
	c *ui.Context,
	o ColorSliderOptions,
	label string,
	lo, hi float64,
	thumb float32,
	s *ColorState,
	format func(float64) string,
) ui.Element {
	ch := o.Channel
	pressed := ui.NewSignal(false)
	var track ui.Element
	const radius = float32(10)

	trackAttrs := []mygostyle.Attr{
		mygostyle.Cursor(mygostyle.CursorGrab),
		mygostyle.Dynamic(func() mygostyle.Attr {
			if pressed.Get() && !o.Disabled {
				return mygostyle.Cursor(mygostyle.CursorGrabbing)
			}
			return mygostyle.Of()
		}),
	}
	if o.Vertical {
		height := o.Height
		if height <= 0 {
			height = 160
		}
		trackAttrs = append(trackAttrs, mygostyle.Width(20), mygostyle.Height(height))
	} else {
		trackAttrs = append(trackAttrs, mygostyle.Width(mygostyle.Fill), mygostyle.Height(20))
	}

	track = ui.Box().Focusable().FocusRing(false).Role(ui.RoleSlider).
		Label(label).
		Range(lo, hi, func() float64 {
			_ = s.watch()
			v, _, _ := s.ChannelValue(ch)
			return v
		}).
		Step(1).
		Value(func() string {
			_ = s.watch()
			v, _, _ := s.ChannelValue(ch)
			return format(v)
		}).
		Style(trackAttrs...).
		Disabled(o.Disabled).
		Ref(&track)
	if o.autofocus {
		track.AutoFocus()
	}

	set := func(v float64) {
		before := s.Value
		s.SetChannel(ch, v)
		if o.OnChange != nil && s.Value != before {
			o.OnChange()
		}
	}

	track.OnPointer(func(ev ui.PointerEvent) {
		if o.Disabled {
			return
		}
		rtl := c.Direction() == ui.RightToLeft
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button != 0 {
				return
			}
			pressed.Set(true)
			r := track.Bounds()
			set(fromPointer(ev.X, ev.Y, r.W, r.H, thumb, lo, hi, o.Vertical, rtl))
		case ui.PointerMove:
			if !pressed.Peek() {
				return
			}
			r := track.Bounds()
			set(fromPointer(ev.X, ev.Y, r.W, r.H, thumb, lo, hi, o.Vertical, rtl))
		case ui.PointerRelease, ui.PointerCancel:
			pressed.Set(false)
		}
	})

	track.OnKey(func(ev ui.KeyEvent) bool {
		if o.Disabled {
			return false
		}
		step := 1.0
		if ev.Mods&ui.Shift != 0 {
			step = 10
		}
		cur, _, _ := s.ChannelValue(ch)
		back, forth := ui.KeyLeft, ui.KeyRight
		if !o.Vertical && c.Direction() == ui.RightToLeft {
			back, forth = forth, back
		}
		switch ev.Key {
		case back, ui.KeyDown:
			set(cur - step)
		case forth, ui.KeyUp:
			set(cur + step)
		case ui.KeyPageDown:
			set(cur - 10)
		case ui.KeyPageUp:
			set(cur + 10)
		case ui.KeyHome:
			set(lo)
		case ui.KeyEnd:
			set(hi)
		default:
			return false
		}
		return true
	})

	ui.Effect(func() {
		_ = s.watch()
		_ = track.FocusVisible()
		_ = c.Direction()
		track.Repaint()
	})

	track.Draw(func(p *ui.Painter, r ui.Rect) {
		s.sync()
		rtl := c.Direction() == ui.RightToLeft
		valueColor := s.Value
		alpha := ch == ChannelAlpha || valueColor.A < 255
		if alpha {
			p.Clip(r, radius, func() { checkers(p, r, 8) })
		}
		value, _, _ := s.ChannelValue(ch)
		stops := trackStops(s, ch)
		angle := gradientAngle(o.Vertical, rtl)

		inset := thumb/2 + theme.Space(0.5)
		inner := r
		var lowCap, highCap ui.Rect
		var lowRadii, highRadii [4]float32
		capRadius := inset
		if o.Vertical {
			inner = ui.Rect{X: r.X, Y: r.Y + inset, W: r.W, H: r.H - 2*inset}
			lowCap = ui.Rect{X: r.X, Y: r.Y + r.H - inset, W: r.W, H: inset}
			highCap = ui.Rect{X: r.X, Y: r.Y, W: r.W, H: inset}
			lowRadii = [4]float32{0, 0, capRadius, capRadius}
			highRadii = [4]float32{capRadius, capRadius, 0, 0}
		} else {
			inner = ui.Rect{X: r.X + inset, Y: r.Y, W: r.W - 2*inset, H: r.H}
			lowCap = ui.Rect{X: r.X, Y: r.Y, W: inset, H: r.H}
			highCap = ui.Rect{X: r.X + r.W - inset, Y: r.Y, W: inset, H: r.H}
			lowRadii = [4]float32{capRadius, 0, 0, capRadius}
			highRadii = [4]float32{0, capRadius, capRadius, 0}
		}
		low, high := lowColor(stops, valueColor), highColor(stops, valueColor)
		if !o.Vertical && rtl {
			low, high = high, low
			lowCap, highCap = highCap, lowCap
			lowRadii, highRadii = highRadii, lowRadii
		}
		if inner.W > 0 && inner.H > 0 {
			p.FillGradient(inner, ui.LinearGradient{Stops: stops, Angle: angle}, 0)
		}
		p.FillRadii(lowCap, lowRadii, low)
		p.FillRadii(highCap, highRadii, high)
		p.Border(r, mygostyle.RGBA(0, 0, 0, 0.1), 1, radius)

		f := float32(0)
		if hi > lo {
			f = float32((value - lo) / (hi - lo))
		}
		var cx, cy float32
		if o.Vertical {
			cy = r.Y + inset + (1-f)*(r.H-2*inset)
			cx = r.X + r.W/2
		} else {
			at := f
			if rtl {
				at = 1 - f
			}
			cx = r.X + inset + at*(r.W-2*inset)
			cy = r.Y + r.H/2
		}
		paintThumb(p, cx, cy, thumb, valueColor)
		if track.FocusVisible() {
			half := thumb / 2
			p.FocusRing(ui.Rect{X: cx - half, Y: cy - half, W: thumb, H: thumb}, half)
		}
	})
	return track
}

func lowColor(stops []ui.GradientStop, fallback mygostyle.Color) mygostyle.Color {
	if len(stops) == 0 {
		return fallback
	}
	return stops[0].Color
}

func highColor(stops []ui.GradientStop, fallback mygostyle.Color) mygostyle.Color {
	if len(stops) == 0 {
		return fallback
	}
	return stops[len(stops)-1].Color
}

func gradientAngle(vertical, rtl bool) float32 {
	if vertical {
		return 0
	}
	if rtl {
		return 270
	}
	return 90
}

func fromPointer(x, y, width, height, thumb float32, lo, hi float64, vertical, rtl bool) float64 {
	inset := thumb/2 + 2
	f := float32(0)
	if vertical {
		usable := height - 2*inset
		if usable > 0 {
			f = 1 - (y-inset)/usable
		}
	} else {
		usable := width - 2*inset
		if usable > 0 {
			f = (x - inset) / usable
		}
		if rtl {
			f = 1 - f
		}
	}
	f = float32(clamp(float64(f), 0, 1))
	return lo + float64(f)*(hi-lo)
}

var hueStops = []ui.GradientStop{
	{Color: hsvColor(0, 1, 1), At: 0},
	{Color: hsvColor(60, 1, 1), At: 1.0 / 6},
	{Color: hsvColor(120, 1, 1), At: 2.0 / 6},
	{Color: hsvColor(180, 1, 1), At: 3.0 / 6},
	{Color: hsvColor(240, 1, 1), At: 4.0 / 6},
	{Color: hsvColor(300, 1, 1), At: 5.0 / 6},
	{Color: hsvColor(360, 1, 1), At: 1},
}

func trackStops(s *ColorState, ch ColorChannel) []ui.GradientStop {
	switch ch {
	case ChannelHue:
		return hueStops
	case ChannelSaturation:
		return []ui.GradientStop{
			{Color: hsvColor(s.Hue(), 0, s.Brightness()), At: 0},
			{Color: hsvColor(s.Hue(), 1, s.Brightness()), At: 1},
		}
	case ChannelBrightness:
		return []ui.GradientStop{
			{Color: hsvColor(s.Hue(), s.Saturation(), 0), At: 0},
			{Color: hsvColor(s.Hue(), s.Saturation(), 1), At: 1},
		}
	case ChannelLightness:
		h, sat, _ := rgbToHSL(s.Value)
		return []ui.GradientStop{
			{Color: hslColor(h, sat, 0), At: 0},
			{Color: hslColor(h, sat, 0.5), At: 0.5},
			{Color: hslColor(h, sat, 1), At: 1},
		}
	case ChannelRed:
		lo, hi := s.Value, s.Value
		lo.R, hi.R = 0, 255
		return []ui.GradientStop{{Color: lo, At: 0}, {Color: hi, At: 1}}
	case ChannelGreen:
		lo, hi := s.Value, s.Value
		lo.G, hi.G = 0, 255
		return []ui.GradientStop{{Color: lo, At: 0}, {Color: hi, At: 1}}
	case ChannelBlue:
		lo, hi := s.Value, s.Value
		lo.B, hi.B = 0, 255
		return []ui.GradientStop{{Color: lo, At: 0}, {Color: hi, At: 1}}
	case ChannelAlpha:
		clear, solid := s.Value, s.Value
		clear.A = 0
		solid.A = 255
		return []ui.GradientStop{{Color: clear, At: 0}, {Color: solid, At: 1}}
	}
	return nil
}
