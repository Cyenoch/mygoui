package headlessexamples

import (
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func OTPField() {
	code := ui.NewSignal("")
	ui.Column().Style(s.Width(s.Fill), s.MaxWidth(276), s.Gap(8)).Children(func() {
		ui.Text("Verification code").Style(s.FontSize(13), s.FontWeight(s.Medium))
		otp := headless.OTPField(code, 6)
		otp.Root.Label("Verification code").Style(s.Gap(6)).Children(func() {
			for i := range 6 {
				otp.Input(i).Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.TextAlign(s.Center),
					s.FontSize(18), s.Height(44), s.Radius(9), s.Background(s.Palette.Surface),
					s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Focused(s.BorderColor(s.Palette.Accent)))
			}
		})
	})
}
