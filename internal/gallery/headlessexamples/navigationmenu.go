package headlessexamples

import (
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func NavigationMenu() {
	page := ui.NewSignal("Inbox")
	ui.Column().Style(s.Align(s.Center), s.Gap(10)).Children(func() {
		ui.Text(page).Role(ui.RoleHeading).Style(s.FontWeight(s.Semibold))
		nav := headless.NavigationMenu(ui.NewSignal(""), "Workspace")
		item := s.Of(s.Padding(8, 12), s.Radius(7),
			s.Hover(s.Background(s.Palette.SurfaceHover)), s.Focused(s.Background(s.Palette.Selection)))
		nav.Root.Children(func() {
			nav.List.Style(s.Background(s.Palette.Surface), s.Padding(4), s.Radius(11)).Children(func() {
				section := func(name string, pages ...string) {
					nav.Trigger(name, name).Style(item).Children(func() { ui.Text(name) })
					nav.Content(name, func(panel *headless.NavigationMenuPanel) {
						panel.Style(s.Padding(5), s.Background(s.Palette.Surface), s.Radius(12),
							s.Shadow(s.BoxShadow{Y: 4, Blur: 18, Color: s.RGBA(0, 0, 0, .2)}))
						ui.Column().Style(s.Gap(0), headless.FadeMotion().Attr()).Children(func() {
							for _, title := range pages {
								panel.Link(title, true, func() { page.Set(title) }).Style(item).Children(func() { ui.Text(title) })
							}
						})
					}, ui.Placement{Offset: 8})
				}
				section("Mail", "Inbox", "Sent", "Drafts")
				section("People", "Contacts", "Groups")
			})
		})
	})
}
