package form

import (
	"github.com/Cyenoch/mygoui/internal/formstyle"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/theme"
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CheckboxGroupState is the caller-owned aggregate of a group's check boxes.
// Items holds the same signals the group's CheckboxOptions.Checked bind to;
// the group derives its optional select-all check box from them.
type CheckboxGroupState struct {
	Items []*ui.Signal[bool]
}

// Checked reports whether the group has items and every one is checked.
func (s *CheckboxGroupState) Checked() bool {
	any := false
	for _, item := range s.Items {
		if item == nil {
			continue
		}
		any = true
		if !item.Get() {
			return false
		}
	}
	return any
}

// Indeterminate reports whether some, but not all, of the items are checked.
func (s *CheckboxGroupState) Indeterminate() bool {
	on, off := false, false
	for _, item := range s.Items {
		if item == nil {
			continue
		}
		if item.Get() {
			on = true
		} else {
			off = true
		}
	}
	return on && off
}

// Set checks or clears every non-nil item.
func (s *CheckboxGroupState) Set(checked bool) {
	for _, item := range s.Items {
		if item != nil {
			item.Set(checked)
		}
	}
}

// CheckboxGroupOptions configures a group of related check boxes. State and
// SelectAllLabel together add a mixed-state select-all row; leave
// either empty for a plain group whose items keep their own state.
//
// Disabled disables the whole group, including body-built items, and paints
// it with the native disabled appearance. Invalid marks the group's error;
// each item must also be given Invalid for its control outline.
type CheckboxGroupOptions struct {
	Label          string
	Description    string
	Error          string
	Orientation    GroupOrientation
	Variant        ControlVariant
	Disabled       bool
	Invalid        bool
	Required       bool
	State          *CheckboxGroupState
	SelectAllLabel string
}

// CheckboxGroup renders a labelled group of check boxes built by body, in a
// vertical or horizontal layout.
func CheckboxGroup(o CheckboxGroupOptions, body func()) ui.Element {
	// An error message implies the invalid state.
	o.Invalid = o.Invalid || o.Error != ""
	errText := formstyle.ErrorText(o.Invalid, o.Error)
	disabled := o.Disabled

	root := ui.Column().Style(mygostyle.MinWidth(0), mygostyle.Width(mygostyle.Fill), mygostyle.Gap(theme.Space(1))).
		Role(ui.RoleGroup).Label(o.Label)
	if o.Description != "" {
		root.Description(o.Description)
	}
	if errText != "" {
		root.Error(errText)
	}
	root.Children(func() {
		if o.Label != "" {
			Label(o.Label, LabelOptions{
				Required: o.Required, Invalid: o.Invalid,
			})
		}
		if o.Description != "" {
			Description(o.Description)
		}
		items := choiceItems(o.Orientation)
		items.Children(func() {
			if o.State != nil && o.SelectAllLabel != "" {
				st := o.State
				mixedVal := st.Indeterminate()
				all := ui.NewSignal(st.Checked() && !mixedVal)
				mixed := ui.NewSignal(mixedVal)
				ui.Watch(func() [2]bool {
					m := st.Indeterminate()
					return [2]bool{st.Checked() && !m, m}
				}, func(next, _ [2]bool) {
					all.Set(next[0])
					mixed.Set(next[1])
				})
				Checkbox(CheckboxOptions{
					Checked:       all,
					Indeterminate: mixed,
					Label:         o.SelectAllLabel,
					Invalid:       o.Invalid,
					Disabled:      disabled,
					Variant:       o.Variant,
					OnChange:      st.Set,
				})
			}
			body()
		})
		if errText != "" {
			FieldError(errText)
		}
	})
	return style.Disabled(root, disabled)
}

// choiceItems builds the container a choice group's options flow in.
func choiceItems(orientation GroupOrientation) ui.Element {
	if orientation == GroupHorizontal {
		return ui.Row().Style(mygostyle.MinWidth(0), mygostyle.Width(mygostyle.Fill), mygostyle.Wrap(true), mygostyle.Align(mygostyle.Start), mygostyle.Gap(theme.Space(3)))
	}
	return ui.Column().Style(mygostyle.MinWidth(0), mygostyle.Width(mygostyle.Fill), mygostyle.Gap(theme.Space(3)))
}
