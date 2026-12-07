// Package formstyle shares Coss field chrome between native form and date controls.
package formstyle

import (
	"github.com/Cyenoch/mygoui/internal/motion"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RingMode selects the focus condition of a field shell.
type RingMode uint8

const (
	RingOnFocus RingMode = iota
	RingOnKeyboardFocus
)

// Surface styles a native editor's shell.
func Surface(e ui.Element, secondary, invalid, disabled bool) ui.Element {
	return SurfaceMode(e, RingOnFocus, secondary, invalid, disabled)
}

// SurfaceMode paints Coss's bordered input and focus or invalid state.
// Secondary is retained for existing callers; Coss uses the same field face.
func SurfaceMode(e ui.Element, ring RingMode, secondary, invalid, disabled bool) ui.Element {
	return SurfaceFocusedFunc(e, func() bool {
		if ring == RingOnKeyboardFocus {
			return e.FocusVisible()
		}
		return e.FocusWithin()
	}, func() bool { return invalid }, func() bool { return disabled })
}

// Face holds the coss field colors for one state. Ring is transparent
// unless the field is focused.
type Face struct{ Fill, Border, Ring s.Color }

// FieldFace resolves the coss field face for the current appearance.
func FieldFace(focused, invalid bool) Face {
	return FieldFaceMode(ui.Current().Theme().Dark, focused, invalid)
}

// FieldFaceMode resolves the coss field face for an explicit appearance, safe
// to call inside Draw callbacks without touching window context signals.
func FieldFaceMode(dark, focused, invalid bool) Face {
	t := theme.ColorsForMode(dark)
	f := Face{Fill: t.Background, Border: t.Input}
	if dark {
		f.Fill = t.Input.Alpha(0.32)
	}
	if invalid {
		f.Border = t.Destructive.Alpha(0.36)
	}
	if focused {
		f.Border, f.Ring = t.Ring, t.Ring.Alpha(0.24)
		if invalid {
			f.Border, f.Ring = t.Destructive.Alpha(0.64), t.Destructive.Alpha(0.16)
			if dark {
				f.Ring = t.Destructive.Alpha(0.24)
			}
		}
	}
	return f
}

// SurfaceFocused styles a compound shell whose editor owns the focus condition.
func SurfaceFocused(e ui.Element, focused, invalid, disabled bool) ui.Element {
	return SurfaceFocusedFunc(e, func() bool { return focused }, func() bool { return invalid }, func() bool { return disabled })
}

// SurfaceFocusedFunc styles a compound shell with reactive focus, invalid and
// disabled predicates.
func SurfaceFocusedFunc(e ui.Element, focused, invalid, disabled func() bool) ui.Element {
	c := ui.Current()
	radius := theme.RadiusScale().Field
	isFocused := func() bool { return !disabled() && focused() }
	// A field turning invalid or valid fades its border; the focus border
	// follows the keyboard and the pointer at once.
	border := motion.Color(func() s.Color {
		return FieldFaceMode(c.Theme().Dark, false, invalid()).Border
	})
	ui.Effect(func() {
		border.Get()
		isFocused()
		invalid()
		theme.ColorsFor(c)
		e.Repaint()
	})
	e = e.Style(
		s.Radius(radius),
		s.Overflow(s.Clip),
		s.Dynamic(func() s.Attr {
			if !isFocused() && !disabled() && !invalid() {
				return s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 2, Spread: 0, Color: s.RGBA(0, 0, 0, 0.05)})
			}
			return s.Shadow(s.BoxShadow{})
		}),
	)
	e.Draw(func(p *ui.Painter, r ui.Rect) {
		dark := p.Theme().Dark
		f := !p.Disabled() && focused()
		inv := invalid()
		face := FieldFaceMode(dark, f, inv)
		b := border.Peek()
		if f {
			b = face.Border
		}
		p.Fill(r, face.Fill, radius)
		p.Border(r, b, theme.Hairline, radius)
	})
	e.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if !p.Disabled() && focused() {
			face := FieldFaceMode(p.Theme().Dark, true, invalid())
			FieldRing(p, r, radius, face.Ring)
		}
	})
	return e.Disabled(disabled)
}

// FieldRing paints the three-DIP translucent focus ring outside a field.
func FieldRing(p *ui.Painter, r ui.Rect, radius float32, color s.Color) {
	const width = 3
	box := ui.Rect{X: r.X - width, Y: r.Y - width, W: r.W + 2*width, H: r.H + 2*width}
	p.Border(box, color, width, radius+width)
}

// Text applies Coss desktop field typography.
func Text(e ui.Element) ui.Element {
	c := ui.Current()
	return style.Text(e, theme.SM()).Style(s.TextColor(func() s.Color { return theme.ColorsFor(c).Foreground }))
}

// ErrorText is a field's visible error: the caller's text, or the localized
// invalid message when the field is invalid without one.
func ErrorText(invalid bool, text string) string {
	if text == "" && invalid {
		return locale.M().Invalid
	}
	return text
}
