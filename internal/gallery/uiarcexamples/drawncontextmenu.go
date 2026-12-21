package uiarcexamples

import (
	kit "github.com/Cyenoch/mygoui/uiarc"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func DrawnContextMenu() {
	name := ui.NewSignal("Brief.pdf")
	target := kit.Button(name, kit.ButtonOptions{Variant: kit.Secondary}).Style(s.AlignSelf(s.Start))
	actions := func(m *kit.MenuItems) {
		m.Item("Duplicate", func() { name.Set("Brief copy.pdf") })
		m.Item("Restore original", func() { name.Set("Brief.pdf") })
	}
	kit.DrawnContextMenu(target, actions)
}
