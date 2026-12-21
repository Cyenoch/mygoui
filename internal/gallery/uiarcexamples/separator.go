package uiarcexamples

import (
	kit "github.com/Cyenoch/mygoui/uiarc"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Separator() {
	ui.Column().Style(s.MaxWidth(300), s.Width(s.Fill), s.Gap(12)).Children(func() {
		row := func(label, value string) {
			ui.Row().Style(s.Justify(s.SpaceBetween)).Children(func() {
				ui.Text(label)
				ui.Text(value).Style(s.FontFeatures("tnum"))
			})
		}
		row("Subtotal", "$24.00")
		row("Delivery", "$4.00")
		kit.Separator()
		row("Total", "$28.00")
	})
}
