package mygoui

import (
	"slices"
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type FieldState struct {
	message *ui.Memo[string]
	pending func() bool
	touched *ui.Signal[bool]
	dirty   func() bool
	restore func()
}

func NewField[Value comparable](value *ui.Signal[Value], validate func(Value) string) *FieldState {
	initial := value.Peek()
	return &FieldState{
		message: ui.NewMemo(func() string { return validate(value.Get()) }),
		touched: ui.NewSignal(false),
		dirty:   func() bool { return value.Get() != initial },
		restore: func() { value.Set(initial) },
	}
}

func (field *FieldState) Touched() bool { return field.touched.Get() }
func (field *FieldState) Touch()        { field.touched.Set(true) }
func (field *FieldState) Dirty() bool   { return field.dirty() }
func (field *FieldState) Pending() bool { return field.pending != nil && field.pending() }
func (field *FieldState) Valid() bool   { return !field.Pending() && field.message.Get() == "" }

func (field *FieldState) Error() string {
	if !field.Touched() {
		return ""
	}
	return field.message.Get()
}

func (field *FieldState) Reset() {
	field.touched.Set(false)
	field.restore()
}

type FormState struct {
	fields []*FieldState
}

func NewForm(fields ...*FieldState) *FormState {
	return &FormState{fields: slices.Clone(fields)}
}

func (form *FormState) Dirty() bool {
	return slices.ContainsFunc(form.fields, (*FieldState).Dirty)
}

func (form *FormState) Pending() bool {
	return slices.ContainsFunc(form.fields, (*FieldState).Pending)
}

func (form *FormState) Valid() bool {
	for _, field := range form.fields {
		if !field.Valid() {
			return false
		}
	}
	return true
}

func (form *FormState) Validate() bool {
	for _, field := range form.fields {
		field.Touch()
	}
	return form.Valid()
}

func (form *FormState) Reset() {
	for _, field := range form.fields {
		field.Reset()
	}
}

type FieldOptions struct {
	State       *FieldState
	Description string
	Style       []s.Attr
}

var (
	formFace     = s.Of(s.Gap(16), s.NoShrink(true))
	fieldsetFace = s.Of(s.Gap(12), s.NoShrink(true))
	fieldFace    = s.Of(s.Gap(8), s.MinWidth(0))
)

var (
	fieldInvalidMu    sync.RWMutex
	fieldInvalidStack []func() bool
)

func pushFieldInvalid(fn func() bool) func() {
	fieldInvalidMu.Lock()
	fieldInvalidStack = append(fieldInvalidStack, fn)
	fieldInvalidMu.Unlock()
	return func() {
		fieldInvalidMu.Lock()
		defer fieldInvalidMu.Unlock()
		if n := len(fieldInvalidStack); n > 0 {
			fieldInvalidStack[n-1] = nil
			fieldInvalidStack = fieldInvalidStack[:n-1]
		}
	}
}

func peekFieldInvalid() func() bool {
	fieldInvalidMu.RLock()
	defer fieldInvalidMu.RUnlock()
	if len(fieldInvalidStack) == 0 {
		return nil
	}
	return fieldInvalidStack[len(fieldInvalidStack)-1]
}

func Form(content func(), attrs ...s.Attr) ui.Element {
	return ui.Column().BaseStyle(formFace).Style(attrs...).Children(content)
}

func Fieldset(legend string, content func(), attrs ...s.Attr) ui.Element {
	tokens := CurrentTokens()
	return ui.Column().Role(ui.RoleGroup).Label(legend).BaseStyle(fieldsetFace).Style(attrs...).Children(func() {
		if legend != "" {
			ui.Text(legend).BaseStyle(s.FontSize(TypeScale.SM), s.FontWeight(TypeScale.LabelWeight)).
				Style(s.TextColor(func() s.Color { return tokens().Foreground }))
		}
		content()
	})
}

func Field(label string, options FieldOptions, control func()) *ui.FieldElement {
	var invalidFn func() bool
	if options.State != nil {
		invalidFn = func() bool { return options.State.Error() != "" }
	}
	field := ui.Field(label, func() {
		defer pushFieldInvalid(invalidFn)()
		control()
	})
	field.Element.BaseStyle(fieldFace)
	field.Style(options.Style...)
	if options.Description != "" {
		field.Description(options.Description)
	}
	if state := options.State; state != nil {
		field.OnFocusLeave(state.Touch)
		field.Error(state.Error)
	}
	return field
}
