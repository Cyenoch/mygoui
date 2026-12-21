package headlessexamples

import (
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Separator() {
	ui.Column().Style(s.Width(s.Fill), s.MaxWidth(320), s.Gap(12)).Children(func() {
		ui.Row().Style(s.Justify(s.SpaceBetween)).Children(func() {
			ui.Text("Coffee beans")
			ui.Text("$18.00")
		})
		ui.Row().Style(s.Justify(s.SpaceBetween), s.TextColor(s.Palette.TextMuted)).Children(func() {
			ui.Text("Shipping")
			ui.Text("$4.00")
		})
		headless.Separator().Style(s.Height(1), s.Background(s.Palette.Border))
		ui.Row().Style(s.Justify(s.SpaceBetween), s.FontWeight(600)).Children(func() {
			ui.Text("Total")
			ui.Text("$22.00")
		})
	})
}
