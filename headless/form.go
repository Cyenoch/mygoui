package headless

import (
	"context"

	"github.com/Cyenoch/mygostack/form"
	"github.com/egoist/mygo/ui"
)

// FormParts groups an unstyled form container with its banner error and submit
// control, backed by a *form.Form state machine.
type FormParts struct {
	Root      ui.Element
	model     *form.Form
	submit    func(context.Context) error
	ctx       context.Context
	uiContext *ui.Context
	pending   *ui.Signal[bool]
}

// Form returns unstyled parts for a form named label and backed by model.
// prepare runs on the UI thread after validation. Capture field values there
// and return a background callback that only uses the captured data.
// Pass nil for validation alone.
func Form(model *form.Form, label string, prepare func() func(context.Context) error) FormParts {
	submit := model.UseSubmit(prepare)
	ctx, cancel := context.WithCancel(context.Background())
	ui.OnCleanup(cancel)
	return FormParts{
		Root:      ui.Column().Role(ui.RoleForm).Label(label),
		model:     model,
		pending:   ui.NewSignal(false),
		submit:    submit,
		ctx:       ctx,
		uiContext: ui.Current(),
	}
}

// SubmitForm starts validation and submission, including from Input.OnSubmit.
func (f FormParts) SubmitForm() {
	if f.pending.Peek() || f.model.IsSubmitting() || f.ctx.Err() != nil {
		return
	}
	// Cover the interval before UseSubmit posts validation to the UI.
	f.pending.Set(true)
	go func() {
		// MyGoStack routes validation and server errors to the model and
		// its hooks. A live form can retry after CancelSubmit or ErrSubmitting.
		if err := f.submit(f.ctx); err == context.Canceled && f.ctx.Err() != nil {
			return
		}
		f.uiContext.Post(func() { f.pending.Set(false) })
	}()
}

// Error returns an unstyled alert element showing the form-level banner error
// while it is non-empty.
func (f FormParts) Error() ui.Element {
	m := f.model
	return ui.Text(m.FormError).
		Role(ui.RoleAlert).
		Hidden(func() bool { return m.FormError() == "" })
}

// Submit returns an unstyled button that submits the form and disables itself
// while validation or submission is in progress.
func (f FormParts) Submit(label string) ui.Element {
	return ui.ButtonBase().
		Label(label).
		Disabled(func() bool { return f.pending.Get() || f.model.IsSubmitting() }).
		OnClick(f.SubmitForm)
}
