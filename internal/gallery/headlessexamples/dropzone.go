package headlessexamples

import (
	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func DropZone() {
	folder := ui.NewSignal("Inbox")
	ui.Column().Style(s.Width(s.Fill), s.MaxWidth(320), s.Gap(10)).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
			ui.Row().Drag("Travel plans").Style(s.Padding(8, 10), s.Gap(6), s.Align(s.Center), s.Background(s.Palette.Surface), s.Radius(8)).Children(func() {
				ui.Icon(lucide.GripVertical()).Style(s.Size(14), s.TextColor(s.Palette.TextMuted)).AccessHidden(true)
				ui.Text("Travel plans")
			})
			ui.Text(folder).Style(s.TextColor(s.Palette.TextMuted))
		})
		ui.ScrollView().Label("Folders").Style(s.Height(120), s.Radius(10), s.Background(s.Palette.Surface)).Children(func() {
			for _, name := range []string{"Inbox", "Projects", "Receipts", "Events", "Tickets", "Archive"} {
				move := func() { folder.Set(name) }
				target := headless.Button("Move to " + name).OnClick(move)
				over := headless.DropZone(target, func(message string) bool {
					return message == "Travel plans" && folder.Peek() != name
				}, func(_ string, _ ui.Point) { move() })
				target.Style(s.Width(s.Fill), s.Height(40), s.Padding(0, 14), s.Justify(s.Start),
					s.Focused(s.Background(s.Palette.SurfacePressed)), s.Hover(s.Background(s.Palette.SurfaceHover)),
					s.When(over, s.Background(s.Palette.Selection))).Children(func() { ui.Text(name) })
			}
		})
	})
}
