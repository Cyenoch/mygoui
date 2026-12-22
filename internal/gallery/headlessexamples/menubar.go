package headlessexamples

import (
	"strings"

	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Menubar() {
	text := ui.NewSignal("Field notes")
	ui.Column().Style(s.Align(s.Center), s.Gap(10)).Children(func() {
		ui.TextInput(text).Label("Document title").Style(s.Width(210))
		bar := headless.Menubar("Document")
		item := s.Of(s.Padding(8, 12), s.Radius(7),
			s.Hover(s.Background(s.Palette.SurfaceHover)), s.Focused(s.Background(s.Palette.Selection)))
		bar.Root.Style(s.Background(s.Palette.Surface), s.Padding(4), s.Radius(11)).Children(func() {
			type command struct {
				label string
				run   func()
			}
			section := func(name string, commands ...command) {
				menu := bar.Menu(name, ui.NewSignal(false))
				menu.Trigger.Style(item).Children(func() { ui.Text(name) })
				menu.Popup(func(panel ui.Element) {
					panel.Style(s.Padding(5), s.Background(s.Palette.Surface), s.Radius(12),
						s.Shadow(s.BoxShadow{Y: 4, Blur: 18, Color: s.RGBA(0, 0, 0, .2)}))
					ui.Column().Style(s.Gap(0), headless.FadeMotion().Attr()).Children(func() {
						for _, cmd := range commands {
							menu.Item(cmd.label).Style(item).OnClick(cmd.run).Children(func() { ui.Text(cmd.label) })
						}
					})
				}, ui.Placement{Offset: 8})
			}
			section("Edit",
				command{"Clear", func() { text.Set("") }},
				command{"Reset", func() { text.Set("Field notes") }},
			)
			section("Format",
				command{"Uppercase", func() { text.Update(strings.ToUpper) }},
				command{"Lowercase", func() { text.Update(strings.ToLower) }},
			)
		})
	})
}
