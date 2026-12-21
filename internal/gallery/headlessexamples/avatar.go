package headlessexamples

import (
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Avatar() {
	ui.Row().Style(s.Align(s.Center), s.Gap(12)).Children(func() {
		avatar := headless.Avatar(ui.NewSignal(headless.ImageIdle), "Maya Chen")
		avatar.Root.Children(func() {
			avatar.Fallback(0).Style(s.Width(44), s.Height(44), s.Radius(22),
				s.Background(s.Palette.Accent), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Text("MC").AccessHidden(true).Style(s.TextColor(s.Palette.AccentText), s.FontWeight(600))
			})
		})
		ui.Column().Style(s.Gap(3)).Children(func() {
			ui.Text("Maya Chen").Style(s.FontWeight(600))
			ui.Text("Product designer").Style(s.TextColor(s.Palette.TextMuted), s.FontSize(13))
		})
	})
}
