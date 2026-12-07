package form

import (
	"github.com/egoist/mygo/ui"
)

// TextFieldOptions describes a complete text field: a label,
// description, error and one single-line input around the caller's value.
type TextFieldOptions struct {
	Value                     *ui.Signal[string]
	Label, Description, Error string
	Placeholder               string
	AriaLabel                 string
	Variant                   ControlVariant
	Required, Disabled        bool
	ReadOnly, Invalid         bool
	FullWidth, Password       bool
	// Loading shows a spinner at the field's end; the field stays editable.
	Loading            bool
	LoadingFunc        func() bool
	OnChange, OnSubmit func()
}

// TextField composes a labelled single-line field. Typing writes through to
// Value; Enter reports OnSubmit and never invents a submission.
func TextField(o TextFieldOptions) ui.Element {
	// An error message implies the invalid state.
	o.Invalid = o.Invalid || o.Error != ""
	value := inputTextAnchor(o.Value)
	var isLoading func() bool
	if o.LoadingFunc != nil {
		isLoading = o.LoadingFunc
	} else if o.Loading {
		isLoading = func() bool { return true }
	}
	input := InputOptions{
		Label:       o.Label,
		Description: o.Description,
		Error:       o.Error,
		Required:    o.Required,
		Disabled:    o.Disabled,
		Invalid:     o.Invalid,
		FullWidth:   o.FullWidth,
	}
	return inputField(input, true, func() {
		loadingInput(value, inputCoreOptions{
			Placeholder: o.Placeholder,
			Name:        inputAccessibleName(o.Label, o.AriaLabel, o.Placeholder),
			Variant:     o.Variant,
			Disabled:    o.Disabled,
			ReadOnly:    o.ReadOnly,
			Invalid:     o.Invalid,
			Password:    o.Password,
			FullWidth:   o.FullWidth,
			OnChange:    o.OnChange,
			OnSubmit:    o.OnSubmit,
		}, isLoading)
	})
}
