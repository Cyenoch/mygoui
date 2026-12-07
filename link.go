package mygoui

import (
	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CloseButtonOptions configures the compact dismiss control.
type CloseButtonOptions struct {
	Label    string
	Disabled bool
	OnClick  func()
}

// CloseButton is a 24 DIP dismiss button with a native focus ring. Hover and
// press show its face at once. Label defaults to the locale's Close.
func CloseButton(o CloseButtonOptions) ui.Element {
	c := ui.Current()
	label := o.Label
	if label == "" {
		label = locale.M().Close
	}
	size := theme.ScaleFor(c, theme.Space(6))
	glyph := theme.ScaleFor(c, theme.IconMD)
	radius := theme.RadiusScale().XL
	e := ui.ButtonBase().FocusRing(true).Label(label)
	e = style.Disabled(e, o.Disabled)
	attrs := []s.Attr{
		s.Width(size),
		s.Height(size),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.NoShrink(true),
		s.Padding(theme.Space(1)),
		s.Radius(radius),
		s.Background(s.Transparent),
		s.TextColor(func() s.Color { return theme.ColorsFor(c).Muted }),
	}
	if !o.Disabled {
		attrs = append(attrs, s.Dynamic(func() s.Attr {
			acc := theme.ColorsFor(c).Accent
			return s.Of(s.Hover(s.Background(acc)), s.Pressed(s.Background(acc)))
		}))
	}
	e = e.Style(attrs...)
	if o.OnClick != nil && !o.Disabled {
		e.OnClick(o.OnClick)
	}
	e.Children(func() {
		ui.Icon(lucide.X()).Style(s.Width(glyph), s.Height(glyph), s.NoShrink(true))
	})
	return e
}

// LinkOptions configures an inline native action.
type LinkOptions struct {
	Label     string
	LabelFunc func() string
	Icon      *ui.SVG
	Disabled  bool
	OnClick   func()
	Tooltip   string
}

// Link is an inline, keyboard-focusable link: Enter follows it, Space does
// not. Hover, press and keyboard
// focus underline the label, and the trailing icon fades from 60% to full
// opacity. The underline is painted over the native text so
// the static layout does not shift. URL opening remains application work;
// the library performs no I/O.
func Link(o LinkOptions) ui.Element {
	c := ui.Current()
	radius := theme.RadiusScale().XL
	e := ui.ButtonBase().Style(
		s.Gap(theme.Space(1)),
		s.Padding(0),
		s.Radius(radius),
		s.Align(s.Center),
		s.AlignSelf(s.Start),
		s.TextColor(func() s.Color { return theme.ColorsFor(c).Link }),
	).FocusRing(true).Role(ui.RoleLink)
	if o.LabelFunc != nil {
		e.Label(o.LabelFunc)
	} else {
		e.Label(o.Label)
	}
	e = style.Disabled(e, o.Disabled)
	if o.OnClick != nil && !o.Disabled {
		e.OnClick(o.OnClick)
	}
	if o.Tooltip != "" {
		e.Tooltip(o.Tooltip)
	}

	hovered := ui.NewSignal(false)
	pressed := ui.NewSignal(false)
	if !o.Disabled {
		e.OnHover(func(in bool) { hovered.Set(in) })
		e.OnPointer(func(ev ui.PointerEvent) {
			switch ev.Kind {
			case ui.PointerPress:
				pressed.Set(true)
			case ui.PointerRelease, ui.PointerCancel:
				pressed.Set(false)
			}
		})
	}
	active := func() bool {
		return !o.Disabled && (hovered.Get() || pressed.Get() || e.FocusVisible())
	}

	underlineWidth := theme.Scale(1.5)
	underlineOffset := theme.Scale(1)
	iconSize := theme.Scale(10.5)
	m := theme.Motion()

	e.Children(func() {
		ts := theme.SM()
		ts.Weight = theme.WeightMedium
		textEl := ui.Text(o.Label)
		if o.LabelFunc != nil {
			textEl = ui.Text(o.LabelFunc)
		}
		label := style.Text(textEl, ts)
		if !o.Disabled {
			ui.Effect(func() {
				_ = hovered.Get()
				_ = pressed.Get()
				_ = e.FocusVisible()
				_ = theme.ColorsFor(c)
				label.Repaint()
			})
			label.DrawOver(func(p *ui.Painter, r ui.Rect) {
				var ink s.Color
				t := theme.ColorsFor(c)
				switch {
				case pressed.Peek():
					ink = t.Muted
				case hovered.Peek():
					ink = t.Muted.Alpha(0.5)
				case e.FocusVisible():
					ink = t.SeparatorTertiary
				default:
					return
				}
				y := r.Y + r.H - underlineOffset
				p.Line(r.X, y, r.X+r.W, y, underlineWidth, ink)
			})
		}
		if o.Icon != nil {
			ui.Icon(o.Icon).Style(
				s.Width(iconSize), s.Height(iconSize), s.NoShrink(true),
				s.Opacity(func() float32 {
					if active() {
						return 1
					}
					return 0.6
				}),
				ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: m.State, Ease: m.Ease}, Opacity: true}),
			)
		}
	})
	return e
}

// LinkButtonOptions configures a link-style native button.
type LinkButtonOptions struct {
	Label    string
	Icon     *ui.SVG
	Disabled bool
	OnClick  func()
}

// LinkButton is a text action with no hover background, padding or minimum
// height. It uses native button activation and focus.
func LinkButton(o LinkButtonOptions) ui.Element {
	c := ui.Current()
	e := ui.ButtonBase().Style(
		s.Gap(theme.Space(2)),
		s.Padding(0),
		s.AlignSelf(s.Start),
		s.TextColor(func() s.Color { return theme.ColorsFor(c).DefaultForeground }),
	).FocusRing(true).Label(o.Label)
	e = style.Disabled(e, o.Disabled)
	if o.OnClick != nil && !o.Disabled {
		e.OnClick(o.OnClick)
	}
	iconSize := theme.Scale(theme.IconMD)
	e.Children(func() {
		ts := theme.SM()
		ts.Weight = theme.WeightMedium
		style.Text(ui.Text(o.Label), ts)
		if o.Icon != nil {
			ui.Icon(o.Icon).Style(s.Width(iconSize), s.Height(iconSize), s.NoShrink(true), s.Margin(0, -2))
		}
	})
	return e
}
