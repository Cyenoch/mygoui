package form

import (
	"github.com/Cyenoch/mygoui/internal/formstyle"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RadioGroupOptions configures a labelled radio group. The group owns roving
// focus and arrow-key selection through the native radio group; each radio
// carries its own RadioGroupState.
//
// Disabled disables the whole group. Invalid
// marks the group's error; each radio must also be given Invalid for its
// danger outline, because radio state is explicit.
type RadioGroupOptions struct {
	Label       string
	Description string
	Error       string
	Orientation GroupOrientation
	Disabled    bool
	Invalid     bool
	Required    bool
	FullWidth   bool
}

// RadioGroup is a labelled container of radio buttons
// that form one Tab stop, with the arrows, Home and End moving the choice.
func RadioGroup(o RadioGroupOptions, body func()) ui.Element {
	// An error message implies the invalid state.
	o.Invalid = o.Invalid || o.Error != ""
	errText := formstyle.ErrorText(o.Invalid, o.Error)
	disabled := o.Disabled

	attrs := []s.Attr{s.MinWidth(0), s.Gap(theme.Space(1))}
	if o.FullWidth {
		attrs = append(attrs, s.Width(s.Fill))
	}
	root := ui.Column().Style(attrs...)
	root.Children(func() {
		if o.Label != "" {
			Label(o.Label, LabelOptions{
				Required: o.Required, Invalid: o.Invalid,
			})
		}
		if o.Description != "" {
			Description(o.Description)
		}
		var gAttrs []s.Attr
		if o.Orientation == GroupHorizontal {
			gAttrs = []s.Attr{s.Direction(s.Horizontal), s.Wrap(true), s.Gap(theme.Space(3))}
		} else {
			gAttrs = []s.Attr{s.Direction(s.Vertical), s.Gap(theme.Space(3))}
		}
		group := ui.RadioGroup(body).Style(gAttrs...).Label(o.Label)
		if o.Description != "" {
			group.Description(o.Description)
		}
		if errText != "" {
			group.Error(errText)
		}
		group.Disabled(disabled)
		if errText != "" {
			FieldError(errText)
		}
	})
	return style.Disabled(root, disabled)
}
