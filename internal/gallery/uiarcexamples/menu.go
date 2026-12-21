package uiarcexamples

import (
	kit "github.com/Cyenoch/mygoui/uiarc"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Menu() {
	status := ui.NewSignal("Draft")
	ui.Row().Style(s.Align(s.Center), s.Gap(12), s.Wrap(true)).Children(func() {
		kit.Menu("Set status", func(m *kit.MenuItems) {
			for _, name := range []string{"Draft", "In review", "Published"} {
				m.Item(name, func() { status.Set(name) })
			}
		})
		ui.Text(status).Role(ui.RoleStatus)
	})
}
