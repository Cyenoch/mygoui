package headlessexamples

import (
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Tabs() {
	ui.Column().Style(s.AlignSelf(s.Start), s.Gap(12)).Children(func() {
		selected := ui.NewSignal(0)
		tabs := headless.Tabs(selected, "Train schedule")
		routes := []struct {
			label, train string
		}{
			{label: "Departures", train: "10:15 · Boston · Track 4"},
			{label: "Arrivals", train: "10:30 · Albany · Track 2"},
		}
		items := make([]ui.Element, len(routes))
		tabs.List.Style(s.AlignSelf(s.Start), s.Gap(4), s.Padding(4), s.Radius(12),
			s.Background(s.Palette.SurfaceHover)).Children(func() {
			for i, route := range routes {
				items[i] = tabs.Tab().Label(route.label)
				items[i].Style(s.Padding(7, 12), s.Radius(8), s.Hover(s.Background(s.Palette.SurfacePressed)),
					s.Checked(s.Background(s.Transparent))).Children(func() {
					ui.Text(route.label)
				})
			}
		})
		headless.SlidingIndicator(tabs.List, selected, items, headless.PositionMotion().Transition.Animation, func(p *ui.Painter, _, indicator ui.Rect) {
			p.Fill(indicator, p.Theme().Resolve(s.Palette.Background), 8)
		})
		for i, route := range routes {
			tabs.Panel(i, items[i], route.label).Style(s.PaddingX(8)).Children(func() {
				ui.Text(route.train)
			})
		}
	})
}
