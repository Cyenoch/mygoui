package mygoui

import (
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PressableFeedbackOptions configures a native press-feedback container.
type PressableFeedbackOptions struct {
	Label     string
	Disabled  bool
	FullWidth bool
	OnClick   func()
}

// PressableFeedback animates a 0.985 press scale and shows its hover and
// pressed surfaces at once. It does not draw a ripple.
func PressableFeedback(o PressableFeedbackOptions, body func()) ui.Element {
	c := ui.Current()
	radius := theme.RadiusScale().XL
	e := ui.ButtonBase().Label(o.Label)
	e = style.Disabled(e, o.Disabled)
	attrs := []s.Attr{
		s.MinWidth(0),
		s.Radius(radius),
		s.Overflow(s.Clip),
		s.Background(s.Transparent),
		s.Dynamic(func() s.Attr {
			t := theme.ColorsFor(c)
			if o.Disabled {
				return s.Of()
			}
			return s.Of(
				s.Hover(s.Background(t.Default.Alpha(0.6))),
				s.Pressed(s.Background(t.Default)),
			)
		}),
	}
	if o.FullWidth {
		attrs = append(attrs, s.Width(s.Fill))
	}
	if !o.Disabled {
		attrs = append(attrs, pressScaleAttr(0.985))
	}
	e = e.Style(attrs...)
	if o.OnClick != nil && !o.Disabled {
		e.OnClick(o.OnClick)
	}
	return e.Children(body)
}
