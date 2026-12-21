package headlessexamples

import (
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Tabs() {
	ui.Column().Style(s.AlignSelf(s.Start), s.Gap(12)).Children(func() {
		tabs := headless.Tabs(ui.NewSignal(0), "Train schedule")
		routes := []struct {
			label, train string
			tab          ui.Element
		}{
			{label: "Departures", train: "10:15 · Boston · Track 4"},
			{label: "Arrivals", train: "10:30 · Albany · Track 2"},
		}
		tabs.List.Style(s.AlignSelf(s.Start), s.Gap(4), s.Padding(4), s.Radius(12),
			s.Background(s.Palette.SurfaceHover)).Children(func() {
			for i, route := range routes {
				routes[i].tab = tabs.Tab().Label(route.label)
				routes[i].tab.Style(s.Padding(7, 12), s.Radius(8), s.Hover(s.Background(s.Palette.SurfacePressed)),
					s.Checked(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText))).Children(func() {
					ui.Text(route.label)
				})
			}
		})
		for i, route := range routes {
			tabs.Panel(i, route.tab, route.label).Style(s.PaddingX(8)).Children(func() {
				ui.Text(route.train)
			})
		}
	})
}
