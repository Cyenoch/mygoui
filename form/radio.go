package form

import (
	"github.com/Cyenoch/mygoui/internal/formstyle"
	"github.com/Cyenoch/mygoui/internal/motion"
	"github.com/Cyenoch/mygoui/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RadioGroupState is the caller-owned single choice shared by a group's radio
// buttons. Selected holds the shared choice signal; OnChange, when set,
// reports the value chosen.
type RadioGroupState[T comparable] struct {
	Selected *ui.Signal[T]
	OnChange func(T)
}

// Value returns the selected value and whether there is one.
func (s *RadioGroupState[T]) Value() (T, bool) {
	var zero T
	if s == nil || s.Selected == nil {
		return zero, false
	}
	return s.Selected.Get(), true
}

// Select stores value and reports it through OnChange.
func (s *RadioGroupState[T]) Select(value T) {
	if s == nil || s.Selected == nil {
		return
	}
	s.Selected.Set(value)
	if s.OnChange != nil {
		s.OnChange(value)
	}
}

// RadioOptions configures one native radio button. State carries the group's
// caller-owned selection; a nil State or Selected renders a disabled radio.
type RadioOptions[T comparable] struct {
	State       *RadioGroupState[T]
	Value       T
	Label       string
	Description string
	Error       string
	Required    bool
	Invalid     bool
	Disabled    bool
	Variant     ControlVariant
	OnChange    func(T)
}

// Radio is a focusable row that selects Value into the
// shared state when clicked or with Space. Its control paints from the live
// pointer and focus state of the row.
func Radio[T comparable](o RadioOptions[T]) ui.Element {
	// An error message implies the invalid state.
	c := ui.Current()
	o.Invalid = o.Invalid || o.Error != ""
	selected := o.State
	if selected == nil || selected.Selected == nil {
		o.Disabled = true
		var fallback T
		selected = &RadioGroupState[T]{Selected: ui.NewSignal(fallback)}
	}

	disabled := o.Disabled
	errText := formstyle.ErrorText(o.Invalid, o.Error)
	on := func() bool { return selected.Selected.Get() == o.Value }

	return choiceField(o.Description, errText, disabled, theme.Space(6), func() {
		row := ui.RadioBase(selected.Selected, o.Value).Style(
			style.Gap(theme.Space(2)),
			style.NoShrink(true),
			style.TextColor(func() style.Color { return theme.ColorsFor(c).Foreground }),
		).FocusRing(false).Label(o.Label)
		if o.Description != "" {
			row.Description(o.Description)
		}
		if errText != "" {
			row.Error(errText)
		}
		if !disabled && o.State != nil && o.State.Selected != nil {
			row.OnChange(func() {
				if selected.OnChange != nil {
					selected.OnChange(o.Value)
				}
				if o.OnChange != nil {
					o.OnChange(o.Value)
				}
			})
		}

		row.Children(func() {
			radioControl(on, func() bool { return o.Invalid }, o.Variant, row)
			if o.Label != "" {
				Label(o.Label, LabelOptions{
					Required: o.Required, Invalid: o.Invalid,
				})
			}
		})
	})
}

// radioControl paints the 16 DIP Coss radio and six-DIP selected dot.
func radioControl(selected, invalid func() bool, _ ControlVariant, owner ui.Element) ui.Element {
	c := ui.Current()
	size := theme.Scale(16)
	radius := size / 2

	box := ui.Box().Style(style.Width(size), style.Height(size), style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center))
	fill := motion.Color(func() style.Color {
		t := theme.ColorsFor(c)
		if selected() {
			return t.Primary
		}
		if c.Theme().Dark {
			return t.Input.Alpha(0.32)
		}
		return t.Background
	})
	border := motion.Color(func() style.Color {
		t := theme.ColorsFor(c)
		if selected() {
			return t.Primary
		}
		if invalid != nil && invalid() {
			return t.Destructive.Alpha(0.36)
		}
		return t.Input
	})
	on := motion.Progress(selected)
	ui.Effect(func() {
		_ = fill.Get()
		_ = border.Get()
		_ = on.Get()
		_ = theme.ColorsFor(c)
		if owner.Valid() {
			_ = owner.FocusVisible()
		}
		if invalid != nil {
			_ = invalid()
		}
		box.Repaint()
	})
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		t := theme.ColorsFor(c)
		inv := invalid != nil && invalid()
		focused := owner.Valid() && owner.FocusVisible()
		sel := selected()
		p.Fill(r, fill.Peek(), radius)
		p.Border(r, border.Peek(), theme.Hairline, radius)
		if dotAlpha := on.Peek(); dotAlpha > 0 {
			// The dot scales in and fades out.
			dot := theme.ScaleFor(c, 6)
			if sel {
				dot *= dotAlpha
			}
			p.Fill(ui.Rect{X: r.X + (r.W-dot)/2, Y: r.Y + (r.H-dot)/2, W: dot, H: dot}, t.PrimaryForeground, dot/2)
		}
		if focused {
			choiceFocusRing(p, r, radius, inv, t)
		}
	})
	return box
}
