package uiarc

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type Durations struct{ Instant, Fast, Exit, Standard, Considered time.Duration }
type Easings struct{ Enter, Exit, Standard, InOut ui.Easing }
type Springs struct{ Responsive, Gentle, Snappy, Smooth, Morph ui.Animation }
type Staggers struct{ Char, Word, Line, Item time.Duration }
type Blurs struct{ Subtle, Soft, Text float32 }

type Motion struct {
	Duration Durations
	Ease     Easings
	Spring   Springs
	Stagger  Staggers
	Blur     Blurs
}

const ms = time.Millisecond

var defaults = Motion{
	Duration: Durations{120 * ms, 160 * ms, 180 * ms, 240 * ms, 480 * ms},
	Ease: Easings{
		Enter: ui.CubicBezier(.16, 1, .3, 1), Exit: ui.CubicBezier(.7, 0, .84, 0),
		Standard: ui.CubicBezier(.22, 1, .36, 1), InOut: ui.CubicBezier(.65, 0, .35, 1),
	},
	Spring: Springs{
		Responsive: ui.Animation{Spring: ui.SpringOptions{Stiffness: 520, Damping: 44}},
		Gentle:     ui.Animation{Spring: ui.SpringOptions{Stiffness: 340, Damping: 34}},
		Snappy:     spring(260 * ms), Smooth: spring(400 * ms), Morph: spring(420 * ms),
	},
	Stagger: Staggers{16 * ms, 40 * ms, 80 * ms, 35 * ms},
	Blur:    Blurs{Subtle: 2, Soft: 4, Text: 8},
}

func spring(period time.Duration) ui.Animation {
	return ui.Animation{Spring: ui.SpringOptions{Duration: period, Bounce: 0}}
}

func MotionTokens() Motion { return defaults }

// Scale the incoming label from the space its predecessor actually occupied.
func movingLabel(value func() string) ui.Element {
	text := ui.Text(value).BaseStyle(s.NoWrap(true), s.MaxLines(1), s.NoShrink(true))
	return fitLabel(text, value, defaults.Spring.Snappy)
}

func fitLabel(text ui.Element, value func() string, anim ui.Animation) ui.Element {
	scale := ui.NewAnimated(1, anim)
	ui.Watch(value, func(_, _ string) {
		previous := text.Bounds().W
		if previous <= 0 {
			return
		}
		width, _ := text.MeasureWithin(1e30, 1e30)
		if width > 0 {
			scale.Jump(min(1, previous/width))
			scale.Stop()
			scale.Set(1)
		}
	})
	return text.Style(inlineOrigin(), ui.LivePose(ui.AnimatedPose{Scale: scale}))
}

func inlineOrigin() s.Attr {
	window := ui.Current()
	return s.Dynamic(func() s.Attr {
		if window.Direction() == ui.RightToLeft {
			return s.Origin(1, .5)
		}
		return s.Origin(0, .5)
	})
}
