package form

import (
	"github.com/Cyenoch/mygoui/internal/busy"
	"github.com/Cyenoch/mygoui/internal/formstyle"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SwitchSize selects the switch's desktop track and thumb size.
type SwitchSize uint8

const (
	SwitchMedium SwitchSize = iota
	SwitchSmall
	SwitchLarge
)

// SwitchLabelPosition places the label before or after the switch control.
type SwitchLabelPosition uint8

const (
	SwitchLabelAfter SwitchLabelPosition = iota
	SwitchLabelBefore
)

// SwitchOptions configures a native switch. On is caller-owned: a click or
// Space flips it and OnChange reports the new value. A nil On renders a
// disabled switch.
type SwitchOptions struct {
	On            *ui.Signal[bool]
	Label         string
	Description   string
	Error         string
	Size          SwitchSize
	LabelPosition SwitchLabelPosition
	Required      bool
	Invalid       bool
	// Loading marks a change in flight: the thumb shows a spinner and the
	// switch keeps its value and takes no press until it clears.
	Loading     bool
	LoadingFunc func() bool
	Disabled    bool
	OnChange    func(bool)
	Control     *ui.Element
}

// Switch is a focusable row whose track and thumb follow the
// caller's bool. The thumb's travel and colors animate unless the desktop
// asks for reduced motion, which moves it at once.
func Switch(o SwitchOptions) ui.Element {
	// An error message implies the invalid state.
	c := ui.Current()
	o.Invalid = o.Invalid || o.Error != ""
	on := o.On
	if on == nil {
		on = ui.NewSignal(false)
		o.Disabled = true
	}
	isLoading := func() bool {
		if o.LoadingFunc != nil {
			return o.LoadingFunc()
		}
		return o.Loading
	}
	disabled := o.Disabled
	errText := formstyle.ErrorText(o.Invalid, o.Error)

	indent := float32(0)
	if o.LabelPosition == SwitchLabelAfter {
		indent = switchMetrics(o.Size).w + theme.Space(2)
	}
	outer := ui.Column().Style(s.MinWidth(0), s.Gap(theme.Space(1)))
	outer.Children(func() {
		// A pending switch keeps the caller signal unchanged until loading clears.
		display := ui.NewSignal(on.Peek())
		ui.Watch(on.Get, func(next, _ bool) { display.Set(next) })
		row := ui.SwitchBase(display).Style(
			s.Gap(theme.Space(2)),
			s.NoShrink(true),
			s.TextColor(func() s.Color { return theme.ColorsFor(c).Foreground }),
		).FocusRing(false).Label(o.Label)
		if o.LoadingFunc != nil {
			row.Busy(isLoading)
		} else {
			row.Busy(o.Loading)
		}
		if o.Control != nil {
			row.Ref(o.Control)
		}
		if o.Description != "" {
			row.Description(o.Description)
		}
		if errText != "" {
			row.Error(errText)
		}
		row.OnChange(func() {
			if disabled || isLoading() || o.On == nil {
				display.Set(on.Peek())
				return
			}
			next := display.Peek()
			on.Set(next)
			if o.OnChange != nil {
				o.OnChange(next)
			}
		})

		row.Children(func() {
			if o.LabelPosition == SwitchLabelBefore && o.Label != "" {
				Label(o.Label, LabelOptions{
					Required: o.Required, Invalid: o.Invalid,
				})
			}
			switchIndicator(on, o.Size, disabled, isLoading, row)
			if o.LabelPosition == SwitchLabelAfter && o.Label != "" {
				Label(o.Label, LabelOptions{
					Required: o.Required, Invalid: o.Invalid,
				})
			}
		})
		if o.Description != "" {
			Description(o.Description).Style(s.PaddingStart(indent))
		}
		if errText != "" {
			choiceErrorMessage(errText).Style(s.PaddingStart(indent))
		}
	})
	return style.Disabled(outer, disabled)
}

// switchDimensions are the desktop metrics of one switch size.
type switchDimensions struct {
	w, h, thumbW, thumbH, radius, thumbRadius, inset float32
}

// switchMetrics resolves the Coss desktop switch and its optional sizes.
func switchMetrics(size SwitchSize) switchDimensions {
	thumb := float32(16)
	switch size {
	case SwitchSmall:
		thumb = 12
	case SwitchLarge:
		thumb = 20
	}
	thumb = theme.Scale(thumb)
	inset := theme.Scale(1)
	return switchDimensions{
		w: 2*thumb - 2*inset, h: thumb + 2*inset,
		thumbW: thumb, thumbH: thumb, radius: (thumb + 2*inset) / 2,
		thumbRadius: thumb / 2, inset: inset,
	}
}

// switchIndicator paints the native switch's Coss track and round thumb.
func switchIndicator(on *ui.Signal[bool], size SwitchSize, disabled bool, isLoading func() bool, owner ui.Element) ui.Element {
	c := ui.Current()
	m := switchMetrics(size)
	track := ui.Box().Style(s.Width(m.w), s.Height(m.h), s.NoShrink(true))

	mot := theme.Motion()
	anim := ui.Animation{Duration: mot.State, Ease: mot.Ease}
	pos := ui.AnimateTo(func() float32 { return choiceOnOff(on.Get()) }, anim)
	fill := ui.AnimateColorTo(func() s.Color {
		t := theme.ColorsFor(c)
		if on.Get() {
			return t.Primary
		}
		return t.Input
	}, anim)
	// A held thumb takes a slider thumb's press scale; filling the track's
	// height, it grows in width alone, toward the centre.
	var pressed *ui.Signal[bool]
	if owner.Valid() {
		pressed = trackPress(owner)
	}
	stretch := ui.AnimateTo(func() float32 {
		if pressed != nil && pressed.Get() && !disabled && (isLoading == nil || !isLoading()) {
			return theme.Effects().ThumbPressScale - 1
		}
		return 0
	}, ui.Animation{Duration: mot.State, Ease: mot.Ease, NonMotion: true})

	ui.Effect(func() {
		_ = pos.Get()
		_ = fill.Get()
		_ = stretch.Get()
		_ = c.Direction()
		_ = theme.ColorsFor(c)
		if owner.Valid() {
			_ = owner.FocusVisible()
		}
		track.Repaint()
	})
	track.Draw(func(p *ui.Painter, r ui.Rect) {
		t := theme.ColorsFor(c)
		rtl := c.Direction() == ui.RightToLeft
		p.Fill(r, fill.Peek(), m.radius)
		off, end := m.inset, r.W-m.inset-m.thumbW
		if rtl {
			off, end = end, off
		}
		// The thumb grows from the edge it rests against, following its slide.
		pv, st := pos.Peek(), stretch.Peek()
		w := m.thumbW * (1 + st)
		x := off + (end-off)*pv - (w-m.thumbW)*pv
		if rtl {
			x = off + (end-off)*pv - (w-m.thumbW)*(1-pv)
		}
		thumb := ui.Rect{X: r.X + x, Y: r.Y + m.inset, W: w, H: m.thumbH}
		p.Shadow(thumb, m.thumbRadius, 0, 1, 2, 0, s.RGBA(0, 0, 0, 0.05))
		p.Fill(thumb, t.Background, m.thumbRadius)
		if owner.Valid() && owner.FocusVisible() {
			p.FocusRing(r, m.radius)
		}
	})
	spin := busy.Swap(isLoading)
	ui.Show(func() bool { return spin.Get() > 0 }, func() {
		// The spinner rides the thumb, in the ink that contrasts with it.
		sz := m.thumbW * 0.625
		spinnerX := func() s.Length {
			x := m.inset + (m.w-2*m.inset-m.thumbW)*pos.Get() + (m.thumbW-sz)/2
			if c.Direction() == ui.RightToLeft {
				x = m.w - x - sz
			}
			return s.Px(x)
		}
		track.Children(func() {
			ui.Box().Style(
				s.Position(s.Absolute),
				s.Left(spinnerX),
				s.Top(m.inset+(m.thumbH-sz)/2),
				ui.LiveOpacity(spin),
			).Children(func() {
				busy.Spinner(sz/theme.ScaleFor(c, 1), theme.ColorsFor(c).Foreground)
			})
		})
	})
	return track
}

// choiceOnOff returns 1 when on, else 0.
func choiceOnOff(on bool) float32 {
	if on {
		return 1
	}
	return 0
}
