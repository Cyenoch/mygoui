package headlessexamples

import (
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Drawer() {
	drawer := headless.Drawer(ui.NewSignal(false))
	replies := ui.NewSignal(true)
	mentions := ui.NewSignal(true)
	drawer.Trigger("Notifications").Style(s.AlignSelf(s.Center), s.Padding(9, 14), s.Radius(9), s.Background(s.Palette.Surface),
		s.Hover(s.Background(s.Palette.SurfaceHover)), s.Pressed(s.Background(s.Palette.SurfacePressed)),
		s.Focused(s.Background(s.Palette.Selection))).Children(func() { ui.Text("Notifications") })
	drawer.Portal(func(back, panel ui.Element) {
		back.Style(s.Background(s.RGBA(0, 0, 0, .36)), s.Justify(s.End), s.Align(s.Center))
		panel.Style(s.Width(244), s.Padding(18), s.Gap(14), s.Background(s.Palette.Surface), s.Radius(16, 16, 0, 0))
		drawer.Title("Notify me about").Style(s.FontWeight(s.Semibold))
		ui.Checkbox(replies, "Replies")
		ui.Checkbox(mentions, "Mentions")
		ui.PrimaryButton("Done").Style(s.AlignSelf(s.End)).OnClick(func() { drawer.SetOpen(false) })
	})
}
