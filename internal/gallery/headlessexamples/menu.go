package headlessexamples

import (
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Menu() {
	sort := ui.NewSignal("Last updated")
	menu := headless.Menu(ui.NewSignal(false), "Sort by")
	menu.Trigger.Value(sort).Style(s.AlignSelf(s.Center), s.Padding(9, 14), s.Radius(9), s.Background(s.Palette.Surface),
		s.Hover(s.Background(s.Palette.SurfaceHover)), s.Pressed(s.Background(s.Palette.SurfacePressed)),
		s.Focused(s.Background(s.Palette.Selection))).Children(func() { ui.Textf("Sort by: %s", sort) })
	menu.Popup(func(panel ui.Element) {
		panel.Style(s.Padding(5), s.Background(s.Palette.Surface), s.Radius(12),
			s.Shadow(s.BoxShadow{Y: 4, Blur: 18, Color: s.RGBA(0, 0, 0, .2)}))
		item := s.Of(s.Padding(8, 12), s.Radius(7),
			s.Hover(s.Background(s.Palette.SurfaceHover)), s.Focused(s.Background(s.Palette.Selection)))
		menu.RadioGroup(func(group ui.Element) {
			group.Style(headless.FadeMotion().Attr())
			for _, field := range []string{"Last updated", "Name", "File size"} {
				menu.RadioItem(sort, field, field).Style(item, s.Checked(s.FontWeight(s.Bold))).Children(func() { ui.Text(field) })
			}
		})
	}, ui.Placement{Offset: 6})
}
