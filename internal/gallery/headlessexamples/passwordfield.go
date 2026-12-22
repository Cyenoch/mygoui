package headlessexamples

import (
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func PasswordField() {
	password := headless.PasswordField(ui.NewSignal(""), nil)
	ui.Column().Style(s.Width(s.Fill), s.MaxWidth(320), s.Gap(6)).Children(func() {
		label := ui.Text("Password").Style(s.FontSize(13), s.FontWeight(s.Medium))
		password.Group().Style(s.Gap(6)).Children(func() {
			password.Input().Placeholder("Enter password").LabelledBy(label).Style(
				s.MinWidth(0), s.Basis(0), s.Grow(1), s.Height(38), s.PaddingX(11), s.Radius(9), s.Background(s.Palette.Surface),
				s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Focused(s.BorderColor(s.Palette.Accent)))
			password.Toggle("Show password").Style(s.Width(62), s.Height(38), s.Radius(9), s.Align(s.Center), s.Justify(s.Center),
				s.Background(s.Palette.SurfaceHover), s.Hover(s.Background(s.Palette.SurfacePressed)),
				s.FocusVisible(s.BorderWidth(1), s.BorderColor(s.Palette.Accent))).Children(func() {
				scale := ui.NewAnimated(1, headless.ControlMotion().Transition.Animation)
				ui.Watch(password.Revealed, func(revealed, previous bool) {
					if revealed != previous {
						scale.Jump(.9)
						scale.Set(1)
					}
				})
				ui.Text(func() string {
					if password.Revealed() {
						return "Hide"
					}
					return "Show"
				}).AccessHidden(true).Style(ui.LivePose(ui.AnimatedPose{Scale: scale}))
			})
		})
	})
}
