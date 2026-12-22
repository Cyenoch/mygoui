package headlessexamples

import (
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func ActionSheet() {
	status := ui.NewSignal("Draft")
	sheet := headless.ActionSheet(ui.NewSignal(false), "Message actions", headless.DrawerOptions{}, func(back, panel ui.Element, action func(string, func()) ui.Element) {
		back.Style(s.Background(s.RGBA(0, 0, 0, .36)))
		panel.Style(s.Width(s.Percent(92)), s.MaxWidth(360), s.Padding(8), s.Gap(4), s.Radius(16), s.Background(s.Palette.Surface))
		for _, item := range []struct{ name, result string }{{"Send", "Sent"}, {"Archive", "Archived"}, {"Return to drafts", "Draft"}, {"Cancel", ""}} {
			action(item.name, func() {
				if item.result != "" {
					status.Set(item.result)
				}
			}).Style(s.Height(42), s.Radius(9), s.Hover(s.Background(s.Palette.SurfaceHover)), s.Focused(s.Background(s.Palette.Selection))).Children(func() { ui.Text(item.name) })
		}
	})
	ui.Row().Style(s.AlignSelf(s.Center), s.Align(s.Center), s.Gap(12)).Children(func() {
		ui.Text(status).Role(ui.RoleStatus)
		sheet.Trigger("Message actions").Style(s.Padding(8, 12), s.Radius(8), s.Background(s.Palette.SurfaceHover)).Children(func() { ui.Text("Actions…") })
	})
}
