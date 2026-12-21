package uiarcexamples

import (
	"github.com/Cyenoch/mygostack/form"
	kit "github.com/Cyenoch/mygoui/uiarc"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func BoundForm() {
	model := form.New()
	email := form.NewField(model, "").WithValidate(form.Required("Enter an email address."), form.Email("Check the email format."))
	kit.BoundForm("Email check", model, nil, func(submit func(), pending func() bool) {
		kit.BoundField("Email", email, "", func(value *ui.Signal[string]) {
			kit.TextInput(value, kit.InputOptions{Placeholder: "alex@example.com"}).OnSubmit(submit)
		})
		kit.Button("Check email", kit.ButtonOptions{Size: kit.Small}).Disabled(pending).OnClick(submit)
		ui.Show(func() bool { return model.Phase() == form.FormSubmitted && email.Phase() == form.FieldValid }, func() {
			ui.Text("Valid email format").Role(ui.RoleStatus)
		})
	}, s.Width(s.Fill), s.MaxWidth(320))
}
