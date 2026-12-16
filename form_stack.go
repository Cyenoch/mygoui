package mygoui

import (
	"github.com/Cyenoch/mygostack/form"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BoundField renders a styled field bound to a typed *form.Field[T].
// It passes f.Signal() to control inside the package's invalid-border context,
// applies standard field spacing and optional description text, wires
// OnFocusLeave to f.Blur and Error to f.Error, and registers the resolved
// control with form.BindField once.
func BoundField[T any](label string, f *form.Field[T], description string, control func(*ui.Signal[T]), attrs ...s.Attr) *ui.FieldElement {
	if f == nil {
		panic("mygoui.BoundField: nil *form.Field")
	}
	if control == nil {
		panic("mygoui.BoundField: nil control builder")
	}
	invalidFn := func() bool { return f.Error() != "" }
	field := ui.Field(label, func() {
		defer pushFieldInvalid(invalidFn)()
		control(f.Signal())
	})
	field.Element.BaseStyle(fieldFace)
	field.Style(attrs...)
	if description != "" {
		field.Description(description)
	}
	field.OnFocusLeave(f.Blur)
	field.Error(f.Error)
	if ctrl := field.Control(); ctrl.Valid() {
		form.BindField(f, ctrl)
	} else {
		form.BindField(f)
	}
	return field
}
