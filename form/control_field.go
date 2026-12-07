package form

import (
	"github.com/Cyenoch/mygoui/internal/formstyle"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ControlFieldKind is the control a ControlField puts in its pressable row.
type ControlFieldKind uint8

const (
	ControlFieldSwitch ControlFieldKind = iota
	ControlFieldCheckbox
)

// ControlFieldOptions configures a label, description and switch or check box
// in one pressable row.
//
// Checked is caller-owned; a click anywhere in the row, or Space while it has
// the focus, flips it. The indicator sits at the row's trailing edge.
type ControlFieldOptions struct {
	Checked     *ui.Signal[bool]
	Label       string
	Description string
	Error       string
	Kind        ControlFieldKind
	Required    bool
	Invalid     bool
	Disabled    bool
	OnChange    func(bool)
	Control     *ui.Element
}

// ControlField is a single native toggle whose whole row—label, description
// and indicator—is the target.
func ControlField(o ControlFieldOptions) ui.Element {
	// An error message implies the invalid state.
	c := ui.Current()
	o.Invalid = o.Invalid || o.Error != ""
	checked := o.Checked
	if checked == nil {
		checked = ui.NewSignal(false)
		o.Disabled = true
	}
	disabled := o.Disabled
	errText := formstyle.ErrorText(o.Invalid, o.Error)

	root := ui.Column().Style(s.MinWidth(0), s.Gap(theme.Space(1)))
	root.Children(func() {
		var row ui.Element
		if o.Kind == ControlFieldCheckbox {
			row = ui.CheckboxBase(checked)
		} else {
			row = ui.SwitchBase(checked)
		}
		row = row.Style(
			s.Gap(theme.Space(3)),
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Align(s.Center),
			s.TextColor(func() s.Color { return theme.ColorsFor(c).Foreground }),
		).FocusRing(false).Label(o.Label)
		if o.Control != nil {
			row.Ref(o.Control)
		}
		if o.Description != "" {
			row.Description(o.Description)
		}
		if errText != "" {
			row.Error(errText)
		}
		if o.OnChange != nil && o.Checked != nil && !disabled {
			row.OnChange(func() { o.OnChange(checked.Peek()) })
		}

		row.Children(func() {
			ui.Column().Style(s.MinWidth(0), s.Width(s.Fill), s.Gap(theme.Space(0.5))).Children(func() {
				if o.Label != "" {
					Label(o.Label, LabelOptions{
						Required: o.Required, Invalid: o.Invalid,
					})
				}
				if o.Description != "" {
					Description(o.Description)
				}
			})
			if o.Kind == ControlFieldCheckbox {
				checkboxControl(checked, nil, func() bool { return o.Invalid }, ControlPrimary, row)
			} else {
				switchIndicator(checked, SwitchMedium, disabled, func() bool { return false }, row)
			}
		})
		if errText != "" {
			FieldError(errText)
		}
	})
	return style.Disabled(root, disabled)
}
