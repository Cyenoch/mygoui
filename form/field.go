// Package form provides Coss-inspired form controls with native MyGo editing,
// focus, selection and accessibility. Callers own values, validation state
// and error text; the package performs no I/O.
package form

import (
	"github.com/Cyenoch/mygoui/internal/formstyle"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FieldOptions describes a labelled form field. Error takes precedence over
// Invalid, which uses the library's localized invalid message.
type FieldOptions struct {
	Label, Description, Error string
	Required, Disabled        bool
	Invalid                   bool
	FullWidth                 bool
}

// Field composes a native field so the label names and focuses the control and
// assistive technology reads the description and error from it. The body must
// build exactly one primary control.
func Field(o FieldOptions, body func()) ui.Element {
	// An error message implies the invalid state.
	c := ui.Current()
	o.Invalid = o.Invalid || o.Error != ""
	label := o.Label
	if o.Required && label != "" {
		label += " *"
	}
	attrs := []s.Attr{
		s.Gap(theme.Space(2)),
		s.MinWidth(0),
		s.FontSize(func() float32 { return theme.ScaleFor(c, theme.Label().Size) }),
		s.FontWeight(s.Weight(theme.WeightNormal)),
		s.TextColor(func() s.Color { return theme.ColorsFor(c).Foreground }),
	}
	if o.FullWidth {
		attrs = append(attrs, s.Width(s.Fill))
	}
	f := ui.Field(label, body).Style(attrs...)
	if o.Disabled {
		f.Disabled(true)
	}
	errorText := formstyle.ErrorText(o.Invalid, o.Error)
	if o.Description == "" && errorText == "" {
		return f.Element
	}
	f.Children(func() {
		if o.Description != "" {
			f.DescribedBy(fieldHelpText(o.Description, func() s.Color { return theme.ColorsFor(c).Muted }))
		}
		if errorText != "" {
			f.ErrorMessage(fieldHelpText(errorText, func() s.Color { return theme.ColorsFor(c).Danger }).Role(ui.RoleStatus))
			f.Invalid(true)
		}
	})
	return f.Element
}

func fieldHelpText(text string, color func() s.Color) ui.Element {
	c := ui.Current()
	return ui.Text(text).Style(
		s.Font(func() string { return theme.FontFamily() }),
		s.FontSize(func() float32 { return theme.ScaleFor(c, theme.HelpText().Size) }),
		s.FontWeight(s.Weight(theme.HelpText().Weight)),
		s.TextColor(color),
	)
}

// LabelOptions configures a standalone label. Target receives focus when
// clicked; the required marker is visual only.
type LabelOptions struct {
	Required bool
	Invalid  bool
	Disabled bool
	Target   *ui.Element
}

// Label renders a 14 DIP medium label.
func Label(text string, o LabelOptions) ui.Element {
	c := ui.Current()
	ink := func() s.Color {
		t := theme.ColorsFor(c)
		if o.Invalid {
			return t.Danger
		}
		return t.Foreground
	}
	e := style.Text(ui.Text(text), theme.Label()).Style(s.TextColor(ink))
	if o.Required {
		e = ui.Row().Style(s.Gap(theme.Space(0.5))).Children(func() {
			style.Text(ui.Text(text), theme.Label()).Style(s.TextColor(ink))
			style.Text(ui.Text("*"), theme.Label()).Style(s.TextColor(func() s.Color { return theme.ColorsFor(c).Danger }))
		})
	}
	if o.Target != nil && !o.Disabled {
		e.Style(s.Cursor(s.CursorText)).OnClick(func() {
			if o.Target.Valid() {
				o.Target.Focus()
			}
		})
	}
	return style.Disabled(e, o.Disabled)
}

// Description renders muted help text.
func Description(text string) ui.Element {
	c := ui.Current()
	return style.Text(ui.Text(text), theme.HelpText()).Style(s.TextColor(func() s.Color { return theme.ColorsFor(c).Muted }))
}

// FieldError renders a visible validation message. Empty text omits it.
func FieldError(text string) ui.Element {
	if text == "" {
		return ui.Element{}
	}
	c := ui.Current()
	return style.Text(ui.Text(text), theme.HelpText()).
		Style(s.TextColor(func() s.Color { return theme.ColorsFor(c).DestructiveForeground })).Role(ui.RoleStatus)
}

// ErrorMessage is the low-level error message without field layout.
func ErrorMessage(text string) ui.Element { return FieldError(text) }

// FieldsetOptions groups related controls.
type FieldsetOptions struct {
	Legend, Description string
	Disabled            bool
	FullWidth           bool
}

// Fieldset renders a group with a semibold legend.
func Fieldset(o FieldsetOptions, body func()) ui.Element {
	c := ui.Current()
	attrs := []s.Attr{s.Gap(theme.Space(6)), s.MinWidth(0), s.NoShrink(true)}
	if o.FullWidth {
		attrs = append(attrs, s.Width(s.Fill))
	}
	e := ui.Column().Style(attrs...).Disabled(o.Disabled)
	e.Children(func() {
		if o.Legend != "" {
			style.Text(ui.Text(o.Legend), theme.Base()).Style(
				s.FontWeight(s.Weight(theme.WeightSemibold)),
				s.TextColor(func() s.Color { return theme.ColorsFor(c).Foreground }),
			)
		}
		if o.Description != "" {
			Description(o.Description)
		}
		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.Space(4))).Children(body)
	})
	return e
}

// FieldGroup spaces a column of fields.
func FieldGroup(body func()) ui.Element {
	return ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.Space(4))).Children(body)
}

// FieldActions is a footer row for form actions.
func FieldActions(body func()) ui.Element {
	return ui.Row().Style(s.Gap(theme.Space(2)), s.Align(s.Center)).Children(body)
}

// FormOptions configures a form container.
type FormOptions struct {
	Label   string
	Invalid bool
	Error   string
}

// Form is a vertical form container. Submission stays with the caller's
// submit action; the container only lays out a top-level error.
func Form(o FormOptions, body func()) ui.Element {
	message := formstyle.ErrorText(o.Invalid, o.Error)
	return ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.Space(6))).
		Label(o.Label).Children(func() {
		if message != "" {
			FieldError(message)
		}
		body()
	})
}
