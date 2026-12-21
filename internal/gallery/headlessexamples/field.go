package headlessexamples

import (
	"github.com/Cyenoch/mygostack/form"
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
)

func Field() {
	username := form.NewField(form.New(), "").WithValidate(form.MinLen(4, "Use at least 4 characters."))
	field := headless.Field(username)
	field.Root.Style(s.Width(s.Fill), s.MaxWidth(320), s.Gap(6)).Children(func() {
		field.Label("Username").Style(s.FontSize(13), s.FontWeight(s.Medium))
		input := headless.Input(username.Signal()).Placeholder("riverstone")
		field.Control(input.Element).Style(
			s.Height(38), s.PaddingX(11), s.Radius(9), s.Background(s.Palette.Surface),
			s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Focused(s.BorderColor(s.Palette.Accent)),
			s.When(field.Invalid, s.BorderColor(s.Palette.Danger)),
		)
		field.Error().Style(s.FontSize(13), s.TextColor(s.Palette.Danger))
	})
}
