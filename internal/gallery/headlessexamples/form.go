package headlessexamples

import (
	"github.com/Cyenoch/mygostack/form"
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Form() {
	model := form.New()
	email := form.NewField(model, "").WithValidate(
		form.Required("Enter an email address."), form.Email("Enter a valid email address."),
	)
	check := headless.Form(model, "Email check", nil)
	check.Root.Style(s.Width(s.Fill), s.MaxWidth(320), s.Gap(6)).Children(func() {
		field := headless.Field(email)
		field.Root.Style(s.Gap(6)).Children(func() {
			field.Label("Contact email").Style(s.FontSize(13), s.FontWeight(s.Medium))
			input := headless.Input(email.Signal()).Placeholder("alex@example.com").OnSubmit(check.SubmitForm)
			field.Control(input.Element).Style(
				s.Height(38), s.PaddingX(11), s.Radius(9), s.Background(s.Palette.Surface),
				s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Focused(s.BorderColor(s.Palette.Accent)),
			)
			field.Error().Style(s.FontSize(13), s.TextColor(s.Palette.Danger))
		})
		check.Submit("Check email").Style(
			s.Height(36), s.PaddingX(12), s.Radius(9), s.Background(s.Palette.Text), s.TextColor(s.Palette.Background),
			s.Hover(s.Opacity(.85)),
			s.BorderWidth(2), s.BorderColor(s.Transparent), s.FocusVisible(s.BorderColor(s.Palette.Accent)),
			s.Align(s.Center), s.Justify(s.Center),
		).Children(func() { ui.Text("Check email") })
		headless.Show(func() bool { return model.Phase() == form.FormSubmitted }, func() {
			ui.Text("Valid email format").Role(ui.RoleStatus).Style(headless.FadeMotion().Attr(), s.FontSize(13))
		})
	})
}
