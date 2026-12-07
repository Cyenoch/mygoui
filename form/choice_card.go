package form

import (
	"github.com/Cyenoch/mygoui/internal/formstyle"
	"github.com/Cyenoch/mygoui/internal/motion"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CheckboxCardOptions configures a card that is one check box. Checked is
// caller-owned; a nil Checked renders the card disabled. Title names the
// card for assistive technology, which reads Description after it. Content
// builds more to show under the texts, such as a price or a feature list; it
// is display only, as the whole card is the control. HideIndicator leaves out
// the check box, the card's border and fill showing the choice.
type CheckboxCardOptions struct {
	Checked       *ui.Signal[bool]
	Title         string
	Description   string
	Icon          *ui.SVG
	Content       func()
	HideIndicator bool
	Invalid       bool
	Disabled      bool
	FullWidth     bool
	OnChange      func(bool)
}

// CheckboxCard is a native check box drawn as a whole card: a click anywhere
// on it, or Space while it has the focus, flips the caller's value. Group
// several in a CheckboxGroup.
func CheckboxCard(o CheckboxCardOptions) ui.Element {
	checked := o.Checked
	if checked == nil {
		checked = ui.NewSignal(false)
		o.Disabled = true
	}
	card := ui.CheckboxBase(checked)
	if o.OnChange != nil && !o.Disabled {
		card.OnChange(func() { o.OnChange(checked.Peek()) })
	}
	return choiceCard(card, choiceCardFace{
		title: o.Title, description: o.Description, icon: o.Icon,
		content: o.Content, hideIndicator: o.HideIndicator,
		on: checked.Get, invalid: o.Invalid, disabled: o.Disabled, fullWidth: o.FullWidth,
	}, func() {
		checkboxControl(checked, nil, func() bool { return o.Invalid }, ControlPrimary, ui.Element{})
	})
}

// RadioCardOptions configures a card that is one radio button. State carries
// the group's caller-owned selection; a nil State or Selected renders the
// card disabled. Content and HideIndicator are those of CheckboxCardOptions.
type RadioCardOptions[T comparable] struct {
	State         *RadioGroupState[T]
	Value         T
	Title         string
	Description   string
	Icon          *ui.SVG
	Content       func()
	HideIndicator bool
	Invalid       bool
	Disabled      bool
	FullWidth     bool
	OnChange      func(T)
}

// RadioCard is a native radio button drawn as a whole card that selects
// Value into the shared state. Build the cards of one choice inside a
// RadioGroup, which makes them one Tab stop moved by the arrows.
func RadioCard[T comparable](o RadioCardOptions[T]) ui.Element {
	state := o.State
	if state == nil || state.Selected == nil {
		state = &RadioGroupState[T]{Selected: ui.NewSignal(*new(T))}
		o.Disabled = true
	}
	card := ui.RadioBase(state.Selected, o.Value)
	if !o.Disabled {
		card.OnChange(func() {
			if state.OnChange != nil {
				state.OnChange(o.Value)
			}
			if o.OnChange != nil {
				o.OnChange(o.Value)
			}
		})
	}
	on := func() bool { return state.Selected.Get() == o.Value }
	return choiceCard(card, choiceCardFace{
		title: o.Title, description: o.Description, icon: o.Icon,
		content: o.Content, hideIndicator: o.HideIndicator,
		on: on, invalid: o.Invalid, disabled: o.Disabled, fullWidth: o.FullWidth,
	}, func() {
		radioControl(on, func() bool { return o.Invalid }, ControlPrimary, ui.Element{})
	})
}

// choiceCardFace is what a check box card and a radio card show alike.
type choiceCardFace struct {
	title, description string
	icon               *ui.SVG
	content            func()
	hideIndicator      bool
	on                 func() bool
	invalid, disabled  bool
	fullWidth          bool
}

// choiceCard styles a native check box or radio base as a card with the
// icon, texts and the control built by indicator. The card carries the focus
// ring, so the indicator is built without an owner to ring.
func choiceCard(card ui.Element, f choiceCardFace, indicator func()) ui.Element {
	c := ui.Current()
	radius := theme.RadiusScale().LG
	attrs := []s.Attr{
		s.Direction(s.Horizontal),
		s.Align(s.Start),
		s.Gap(theme.Space(3)),
		s.MinWidth(0),
		s.Padding(theme.Space(3), theme.Space(4)),
		s.Cursor(s.CursorPointer),
	}
	if f.fullWidth {
		attrs = append(attrs, s.Width(s.Fill))
	}
	card = card.Style(attrs...).FocusRing(false).Label(f.title).Invalid(f.invalid)
	if f.description != "" {
		card.Description(f.description)
	}
	card = style.Disabled(card, f.disabled)
	border := motion.Color(func() s.Color {
		t := theme.ColorsFor(c)
		switch {
		case f.on():
			return t.Primary
		case f.invalid:
			return t.Destructive.Alpha(0.36)
		}
		return t.Input
	})
	selectedFill := motion.Color(func() s.Color {
		return theme.ColorsFor(c).Accent.Alpha(0.5 * choiceOnOff(f.on()))
	})
	hovered := trackHover(card)
	ui.Effect(func() {
		_ = border.Get()
		_ = selectedFill.Get()
		_ = hovered.Get()
		_ = card.FocusVisible()
		_ = theme.ColorsFor(c)
		card.Repaint()
	})
	card.Draw(func(p *ui.Painter, r ui.Rect) {
		t := theme.ColorsFor(c)
		if hovered.Peek() && !f.on() {
			p.Fill(r, t.Accent.Alpha(0.5), radius)
		}
		p.Fill(r, selectedFill.Peek(), radius)
		p.Border(r, border.Peek(), theme.Hairline, radius)
		if card.FocusVisible() {
			formstyle.FieldRing(p, r, radius, t.Ring.Alpha(0.24))
		}
	})
	card.Children(func() {
		if f.icon != nil {
			size := theme.Scale(20)
			ui.Icon(f.icon).Style(
				s.Width(size), s.Height(size), s.NoShrink(true),
				s.TextColor(func() s.Color { return theme.ColorsFor(c).MutedForeground }),
			)
		}
		ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(theme.Space(0.5))).Children(func() {
			style.Text(ui.Text(f.title), theme.Label()).Style(
				s.TextColor(func() s.Color { return theme.ColorsFor(c).Foreground }),
			)
			if f.description != "" {
				Description(f.description)
			}
			if f.content != nil {
				f.content()
			}
		})
		if f.hideIndicator {
			return
		}
		// Two DIPs centre the 16 DIP control on the title's 20 DIP line.
		ui.Box().Style(s.NoShrink(true), s.Padding(theme.Scale(2), 0, theme.Scale(2), 0)).Children(indicator)
	})
	return card
}
