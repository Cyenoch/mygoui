package form

import (
	"github.com/Cyenoch/mygoui/internal/busy"
	"github.com/Cyenoch/mygoui/internal/formstyle"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// InputOptions configures a single-line input. Label, Description and
// Error compose the field around it; without them the control is bare so it can
// sit inside a caller's own Field.
type InputOptions struct {
	Label, Description, Error string
	Placeholder               string
	AriaLabel                 string
	Variant                   ControlVariant
	Required, Disabled        bool
	ReadOnly, Invalid         bool
	FullWidth, Password       bool
	// Loading shows a spinner at the field's end. The field stays editable;
	// the caller owns the flag and the work behind it.
	Loading            bool
	LoadingFunc        func() bool
	OnChange, OnSubmit func()
}

// inputCoreOptions is the shared bare-editor configuration used by Input,
// TextField, InputGroup and SearchField.
type inputCoreOptions struct {
	Placeholder string
	Name        string
	Variant     ControlVariant
	Disabled    bool
	ReadOnly    bool
	Invalid     bool
	Password    bool
	FullWidth   bool
	OnChange    func()
	OnSubmit    func()
}

// inputDefaultWidth is the intrinsic width of a field that is not full width,
// close to the width a browser gives an input.
const inputDefaultWidth = 200

// inputTextAnchor returns the value an editor edits, tolerating a nil signal
// by binding a throwaway empty signal.
func inputTextAnchor(value *ui.Signal[string]) *ui.Signal[string] {
	if value != nil {
		return value
	}
	return ui.NewSignal("")
}

// inputAccessibleName is the name assistive technology reads for a control
// without a visible field label. The placeholder is a last resort.
func inputAccessibleName(label, ariaLabel, placeholder string) string {
	switch {
	case ariaLabel != "":
		return ariaLabel
	case label != "":
		return label
	}
	return placeholder
}

// inputEditor builds the input surface around one native single-line
// editor. Hover, focus and invalid paint stay live through fieldSurface.
func inputEditor(value *ui.Signal[string], o inputCoreOptions) ui.Element {
	ed := ui.TextInputBase(value)
	if o.Placeholder != "" {
		ed.Placeholder(o.Placeholder)
	}
	if o.Password {
		ed.Password(true)
	}
	if o.ReadOnly {
		ed.ReadOnly(true)
	}
	if o.OnChange != nil {
		ed.OnChange(o.OnChange)
	}
	if o.OnSubmit != nil {
		ed.OnSubmit(o.OnSubmit)
	}
	e := ed.Element
	if o.Name != "" {
		e.Label(o.Name)
	}
	attrs := []s.Attr{
		s.Padding(theme.Scale(5), theme.Space(3), theme.Scale(5), theme.Space(3)),
		s.MinHeight(theme.Scale(32)),
		s.Shrink(0),
	}
	if o.FullWidth {
		attrs = append(attrs, s.Width(s.Fill))
	} else {
		attrs = append(attrs, s.MinWidth(theme.Scale(inputDefaultWidth)))
	}
	e = fieldText(e).Style(attrs...)
	return fieldSurface(e, o.Variant, o.Invalid, o.Disabled)
}

// loadingInput is inputEditor with a trailing spinner while loading. The
// spinner is painted on the editor, which stays the one element callers size
// and focus; the end padding lasts from the flag to the end of the fade, so
// typed text never runs under the spinner.
func loadingInput(value *ui.Signal[string], o inputCoreOptions, isLoading func() bool) ui.Element {
	c := ui.Current()
	editor := inputEditor(value, o)
	if isLoading == nil {
		return editor
	}
	editor.Busy(isLoading)
	shown := busy.Swap(isLoading)
	size, inset, gap := theme.Scale(busySize), theme.Scale(theme.Space(3)), theme.Scale(theme.Space(2))
	editor.Style(s.PaddingEnd(func() float32 {
		if isLoading() || shown.Get() > 0 {
			return inset + size + gap
		}
		return inset
	}))
	ui.Effect(func() {
		_ = shown.Get()
		_ = editor.FocusWithin()
		_ = theme.ColorsFor(c)
		editor.Repaint()
	})
	return editor.DrawOver(func(p *ui.Painter, r ui.Rect) {
		focused := editor.FocusWithin() && !o.Disabled
		if focused {
			face := formstyle.FieldFaceMode(c.Theme().Dark, true, o.Invalid)
			formstyle.FieldRing(p, r, theme.RadiusScale().Field, face.Ring)
		}
		alpha := shown.Peek()
		if alpha <= 0 {
			return
		}
		ink := theme.ColorsFor(c).MutedForeground.Alpha(alpha)
		rtl := c.Direction() == ui.RightToLeft
		x := r.X + r.W - inset - size/2
		if rtl {
			x = r.X + inset + size/2
		}
		busy.PaintSpinner(p, x, r.Y+r.H/2, size, ink, p.ReduceMotion())
	})
}

// busySize is the spinner a field shows in place of a 14 DIP affordance.
const busySize = 14

// inputField composes label, description and error around an input. The
// description is hidden while invalid.
func inputField(o InputOptions, hideDescriptionOnInvalid bool, body func()) ui.Element {
	description := o.Description
	if hideDescriptionOnInvalid && o.Invalid {
		description = ""
	}
	return Field(FieldOptions{
		Label:       o.Label,
		Description: description,
		Error:       o.Error,
		Required:    o.Required,
		Disabled:    o.Disabled,
		Invalid:     o.Invalid,
		FullWidth:   o.FullWidth,
	}, body)
}

// inputNeedsField reports whether options ask for the field composition.
func inputNeedsField(o InputOptions) bool {
	return o.Label != "" || o.Description != "" || o.Error != "" || o.Invalid
}

// Input renders a single-line native editor: typing commits
// to value, and Enter submits without a fabricated action.
func Input(value *ui.Signal[string], o InputOptions) ui.Element {
	// An error message implies the invalid state.
	o.Invalid = o.Invalid || o.Error != ""
	value = inputTextAnchor(value)
	var isLoading func() bool
	if o.LoadingFunc != nil {
		isLoading = o.LoadingFunc
	} else if o.Loading {
		isLoading = func() bool { return true }
	}
	build := func() ui.Element {
		return loadingInput(value, inputCoreOptions{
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
	}
	if !inputNeedsField(o) {
		return build()
	}
	return inputField(o, true, func() { build() })
}
