package headlessexamples

import (
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TitleBar() {
	pinned := ui.NewSignal(false)
	headless.TitleBar(headless.TitleBarOptions{Embedded: true, Label: "Document tools"}).
		Style(s.Background(s.Palette.Surface), s.Radius(12), s.Gap(10)).Children(func() {
		ui.Text("Draft").Style(s.FontWeight(s.Semibold))
		ui.Spacer()
		ui.Checkbox(pinned, "Pinned")
	})
}
