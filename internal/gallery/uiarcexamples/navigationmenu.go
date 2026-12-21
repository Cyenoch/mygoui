package uiarcexamples

import (
	kit "github.com/Cyenoch/mygoui/uiarc"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func NavigationMenu() {
	page := ui.NewSignal("Inbox")
	ui.Column().Style(s.Gap(14), s.Align(s.Start)).Children(func() {
		kit.NavigationMenu("Workspace", func(nav *kit.NavigationItems) {
			nav.Menu("Mail", func(links *kit.NavigationLinks) {
				for _, name := range []string{"Inbox", "Sent", "Drafts"} {
					links.Link(name, func() { page.Set(name) })
				}
			})
			nav.Link("Contacts", func() { page.Set("Contacts") })
		})
		ui.Text(page).Role(ui.RoleStatus).Style(s.FontWeight(s.Semibold))
	})
}
