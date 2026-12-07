package mygoui

import (
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SpoilerOptions configures clamped content. Expanded is the caller-owned
// signal the control toggles; nil keeps the flag with the element. MaxHeight
// is the height the content is cut at while collapsed, 96 scaled DIPs when
// zero. ShowLabel and HideLabel replace the locale's control labels.
type SpoilerOptions struct {
	Expanded             *ui.Signal[bool]
	MaxHeight            float32
	ShowLabel, HideLabel string
}

// spoilerSlack keeps a rounding difference from counting as overflow.
const spoilerSlack = 0.5

// Spoiler cuts body at MaxHeight, fading its last lines out, and adds a
// control that shows the rest and hides it again. Content that fits shows whole, with no control.
func Spoiler(o SpoilerOptions, body func()) ui.Element {
	c := ui.Current()
	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.Space(2)), s.Align(s.Start))
	expanded := o.Expanded
	if expanded == nil {
		expanded = ui.NewSignal(false)
	}
	limit := o.MaxHeight
	if limit <= 0 {
		limit = theme.ScaleFor(c, 96)
	}
	m := theme.Motion()
	open := ui.AnimateTo(func() float32 {
		if expanded.Get() {
			return 1
		}
		return 0
	}, ui.Animation{Duration: m.Reveal, Ease: m.Ease})

	return root.Children(func() {
		var innerSize ui.Reader[ui.Size]
		height := ui.NewMemo(func() float32 {
			if innerSize == nil {
				return 0
			}
			return innerSize.Get().Height
		})
		overflows := ui.NewMemo(func() bool { return height.Get() > limit+spoilerSlack })

		view := ui.Column().Style(
			s.AlignSelf(s.Stretch),
			s.MinWidth(0),
			s.Align(s.Stretch),
			s.Overflow(s.Clip),
			s.Dynamic(func() s.Attr {
				p := open.Get()
				switch {
				case p <= 0:
					return s.MaxHeight(limit)
				case p < 1:
					return s.MaxHeight(limit + max(height.Peek()-limit, 0)*p)
				}
				return s.Of()
			}),
		)
		view.Children(func() {
			inner := ui.Column().Style(s.NoShrink(true), s.MinWidth(0), s.Align(s.Stretch)).Children(body)
			innerSize = inner.Size()
		})

		ui.Effect(func() {
			ov := overflows.Get()
			p := open.Get()
			if ov && p < 1 {
				black := s.RGB(0, 0, 0)
				from := max(1-theme.ScaleFor(c, theme.Effects().FadeEdge)/limit, 0)
				view.Mask(ui.Mask{Image: ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
					{Color: black, At: from * (1 - p)},
					{Color: black.Alpha(p), At: 1},
				}}})
			} else {
				view.Mask()
			}
		})

		// Focus in the content opens it. MyGo reports that focus is inside,
		// not where, so a control below the cut cannot be told from one
		// above it; a control nobody can see must not hold the keyboard.
		ui.Watch(func() bool {
			return overflows.Get() && view.FocusWithin()
		}, func(focused, _ bool) {
			if focused && !expanded.Peek() {
				expanded.Set(true)
			}
		})

		ui.Show(overflows, func() {
			label := func() string {
				if expanded.Get() {
					if o.HideLabel != "" {
						return o.HideLabel
					}
					return locale.M().ShowLess
				}
				if o.ShowLabel != "" {
					return o.ShowLabel
				}
				return locale.M().ShowMore
			}
			// It looks like a link but shows content in place, so it is a
			// button: Space works too.
			Link(LinkOptions{
				LabelFunc: label,
				OnClick:   func() { expanded.Set(!expanded.Peek()) },
			}).Role(ui.RoleButton).Expanded(expanded).Controls(view)
		})
	})
}
