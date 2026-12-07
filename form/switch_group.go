package form

import (
	"github.com/Cyenoch/mygoui/internal/formstyle"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SwitchGroupOptions configures a set of related switches.
type SwitchGroupOptions struct {
	Label       string
	Description string
	Error       string
	Orientation GroupOrientation
	Disabled    bool
	Invalid     bool
	Required    bool
	FullWidth   bool
}

// SwitchGroup lays out caller-owned switches built by body, vertically or in
// a wrapped row.
func SwitchGroup(o SwitchGroupOptions, body func()) ui.Element {
	// An error message implies the invalid state.
	o.Invalid = o.Invalid || o.Error != ""
	errText := formstyle.ErrorText(o.Invalid, o.Error)
	disabled := o.Disabled

	attrs := []s.Attr{s.MinWidth(0), s.Gap(theme.Space(6))}
	if o.FullWidth {
		attrs = append(attrs, s.Width(s.Fill))
	}
	root := ui.Column().Style(attrs...).Role(ui.RoleGroup).Label(o.Label)
	if o.Description != "" {
		root.Description(o.Description)
	}
	if errText != "" {
		root.Error(errText)
	}
	root.Children(func() {
		if o.Label != "" || o.Description != "" || errText != "" {
			ui.Column().Style(s.MinWidth(0), s.Gap(theme.Space(1))).Children(func() {
				if o.Label != "" {
					Label(o.Label, LabelOptions{
						Required: o.Required, Invalid: o.Invalid,
					})
				}
				if o.Description != "" {
					Description(o.Description)
				}
				if errText != "" {
					FieldError(errText)
				}
			})
		}
		items := choiceItems(o.Orientation)
		items.Children(body)
	})
	return style.Disabled(root, disabled)
}
