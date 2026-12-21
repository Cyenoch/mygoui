package uiarcexamples

import (
	"strings"

	kit "github.com/Cyenoch/mygoui/uiarc"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Menubar() {
	title := ui.NewSignal("Field notes")
	ui.Column().Style(s.Gap(12), s.MaxWidth(300)).Children(func() {
		kit.Menubar("Document", func(bar *kit.MenubarItems) {
			bar.Menu("Edit", func(m *kit.MenuItems) {
				m.Item("Clear", func() { title.Set("") })
				m.Item("Restore title", func() { title.Set("Field notes") })
			})
			bar.Menu("Format", func(m *kit.MenuItems) {
				m.Item("Uppercase", func() { title.Update(strings.ToUpper) })
				m.Item("Lowercase", func() { title.Update(strings.ToLower) })
			})
		})
		kit.TextInput(title, kit.InputOptions{Label: "Document title", Placeholder: "Untitled"})
	})
}
