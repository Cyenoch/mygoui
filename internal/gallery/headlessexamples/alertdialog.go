package headlessexamples

import (
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func AlertDialog() {
	archived := ui.NewSignal(false)
	alert := headless.AlertDialog(ui.NewSignal(false))
	motion := headless.FadeMotion()
	motion.Transition.Colors = true
	motion.Transition.AfterExits = true
	ui.Show(archived.Get, func() {
		ui.Button("Restore project").Style(s.AlignSelf(s.Center), motion.Attr()).OnClick(func() { archived.Set(false) })
	}, func() {
		alert.Trigger("Archive project").Style(s.AlignSelf(s.Center), motion.Attr(), s.Padding(9, 14), s.Radius(9), s.Background(s.Palette.Surface),
			s.Hover(s.Background(s.Palette.SurfaceHover)), s.Pressed(s.Background(s.Palette.SurfacePressed)),
			s.Focused(s.Background(s.Palette.Selection))).Children(func() { ui.Text("Archive project") })
	})
	alert.Portal(func(back, panel ui.Element) {
		back.Style(s.Background(s.RGBA(0, 0, 0, .36)))
		panel.Style(s.Width(232), s.Padding(16), s.Gap(12), s.Background(s.Palette.Surface), s.Radius(12),
			s.Shadow(s.BoxShadow{Y: 4, Blur: 18, Color: s.RGBA(0, 0, 0, .2)}))
		alert.Title("Archive project?").Style(s.FontWeight(s.Semibold))
		alert.Description("Northwind will move out of your active projects.")
		ui.Row().Style(s.Justify(s.End), s.Gap(8)).Children(func() {
			ui.Button("Cancel").OnClick(func() { alert.SetOpen(false) })
			ui.PrimaryButton("Archive").OnClick(func() {
				alert.SetOpen(false)
				archived.Set(true)
			})
		})
	})
}
