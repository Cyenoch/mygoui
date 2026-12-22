package headlessexamples

import (
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func ContextMenu() {
	file := ui.NewSignal("Brief.pdf")
	ui.Column().Style(s.Align(s.Center), s.Gap(10)).Children(func() {
		target := ui.Button(file)
		hint := ui.Text("Right-click for file actions").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		target.DescribedBy(hint)
		actions := func(menu *headless.MenuParts) {
			menu.Popup(func(panel ui.Element) {
				panel.Label("File actions")
				panel.Style(s.Padding(5), s.Background(s.Palette.Surface), s.Radius(12),
					s.Shadow(s.BoxShadow{Y: 4, Blur: 18, Color: s.RGBA(0, 0, 0, .2)}))
				item := s.Of(s.Padding(8, 12), s.Radius(7),
					s.Hover(s.Background(s.Palette.SurfaceHover)), s.Focused(s.Background(s.Palette.Selection)))
				ui.Column().Style(s.Gap(0), headless.FadeMotion().Attr()).Children(func() {
					menu.Item("Duplicate").Style(item).OnClick(func() { file.Set("Brief copy.pdf") }).
						Children(func() { ui.Text("Duplicate") })
					menu.Item("Show original").Style(item).OnClick(func() { file.Set("Brief.pdf") }).
						Children(func() { ui.Text("Show original") })
				})
			})
		}
		actions(headless.ContextMenu(target, ui.NewSignal(false)))
		actions(headless.MenuOn(target, ui.NewSignal(false)))
	})
}
