package headlessexamples

import (
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Toggle() {
	pinned := ui.NewSignal(false)
	headless.Toggle(pinned, "Pin note").Style(s.AlignSelf(s.Start), s.Background(s.Palette.SurfaceHover),
		s.Padding(7, 12), s.Radius(8), s.Hover(s.Background(s.Palette.SurfacePressed)),
		s.Checked(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText))).Children(func() {
		ui.Text("Pin note")
	})
}
