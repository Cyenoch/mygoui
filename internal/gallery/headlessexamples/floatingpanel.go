package headlessexamples

import (
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func FloatingPanel() {
	panel := headless.FloatingPanel(ui.NewSignal(false), ui.NewSignal(ui.Rect{X: 80, Y: 120, W: 264, H: 184}), ui.Size{Width: 190, Height: 150})
	grid := ui.NewSignal(true)
	guides := ui.NewSignal(false)
	panel.Trigger("View options").Style(s.AlignSelf(s.Center), s.Padding(10, 14), s.Background(s.Palette.SurfaceHover), s.Radius(9)).Children(func() { ui.Text("View options") })
	panel.Portal(func(box, move, resize ui.Element) {
		box.Style(s.Background(s.Palette.Surface), s.Radius(14), s.Padding(12), s.Gap(10), s.Shadow(s.BoxShadow{Y: 6, Blur: 22, Color: s.RGBA(0, 0, 0, .25)}))
		move.Style(s.Height(30), s.Justify(s.Center), s.Radius(6), s.Hover(s.Background(s.Palette.SurfaceHover))).Children(func() { panel.Title("Canvas").Style(s.FontWeight(s.Semibold)) })
		ui.Checkbox(grid, "Show grid")
		ui.Checkbox(guides, "Show guides")
		ui.Spacer()
		panel.Close("Done").Style(s.AlignSelf(s.Start), s.Padding(4, 8)).Children(func() { ui.Text("Done") })
		resize.Style(s.Position(s.Absolute), s.Right(6), s.Bottom(6), s.Size(26), s.Align(s.Center), s.Justify(s.Center)).Children(func() { ui.Text("↘").Style(s.TextColor(s.Palette.TextMuted)) })
	})
}
