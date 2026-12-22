package headlessexamples

import (
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Breadcrumb() {
	path := []string{"Notes", "Travel", "Japan", "Kansai", "Kyoto"}
	depth := ui.NewSignal(len(path))
	ui.Column().Style(s.Gap(8), s.AlignSelf(s.Center)).Children(func() {
		headless.Breadcrumb(func() []string { return path[:depth.Get()] }, "Note location",
			func(i int) { depth.Set(i + 1) },
			func() { ui.Text("/") },
			func(item ui.Element, current bool) {
				item.Style(s.Padding(4))
				if !current {
					item.Style(s.TextColor(s.Palette.Accent), s.Hover(s.Underline(true)))
				}
			}, headless.BreadcrumbOverflow{Limit: 3, Render: func(labels []string) {
				menu := headless.Menu(ui.NewSignal(false), "Show ancestors")
				menu.Trigger.Style(s.Padding(6)).Children(func() { ui.Text("…") })
				menu.Popup(func(panel ui.Element) {
					panel.Style(s.Padding(5), s.Background(s.Palette.Surface), s.Radius(10), s.Shadow(s.BoxShadow{Y: 4, Blur: 18, Color: s.RGBA(0, 0, 0, .2)}))
					for i, name := range labels {
						menu.Item(name).OnClick(func() { depth.Set(i + 2) }).Style(s.Padding(8, 12), s.Radius(6), s.Hover(s.Background(s.Palette.SurfaceHover)), s.Focused(s.Background(s.Palette.Selection))).Children(func() { ui.Text(name) })
					}
				}, ui.Placement{Offset: 4})
			}}).Style(s.Align(s.Center), s.Wrap(true))
		ui.Button("Open Kyoto").Style(s.AlignSelf(s.Start)).Disabled(func() bool { return depth.Get() == len(path) }).
			OnClick(func() { depth.Set(len(path)) })
	})
}
