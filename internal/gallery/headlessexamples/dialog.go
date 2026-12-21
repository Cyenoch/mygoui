package headlessexamples

import (
	"strings"

	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Dialog() {
	project := ui.NewSignal("Northwind")
	dialog := headless.Dialog(ui.NewSignal(false))
	ui.Column().Style(s.Align(s.Center), s.Gap(10)).Children(func() {
		ui.Text(project).Style(s.MaxWidth(228), s.SingleLine(true), s.FontWeight(s.Semibold))
		dialog.Trigger("Rename project").Style(s.Padding(9, 14), s.Radius(9), s.Background(s.Palette.Surface),
			s.Hover(s.Background(s.Palette.SurfaceHover)), s.Pressed(s.Background(s.Palette.SurfacePressed)),
			s.Focused(s.Background(s.Palette.Selection))).Children(func() { ui.Text("Rename project") })
	})
	dialog.Portal(func(back, panel ui.Element) {
		back.Style(s.Background(s.RGBA(0, 0, 0, .36)))
		panel.Style(s.Width(232), s.Padding(16), s.Gap(12), s.Background(s.Palette.Surface), s.Radius(12),
			s.Shadow(s.BoxShadow{Y: 4, Blur: 18, Color: s.RGBA(0, 0, 0, .2)}))
		dialog.Title("Rename project").Style(s.FontWeight(s.Semibold))
		draft := ui.NewSignal(project.Peek())
		ui.TextInput(draft).MaxLength(48).Label("Project name")
		ui.Row().Style(s.Justify(s.End), s.Gap(8)).Children(func() {
			ui.Button("Cancel").OnClick(func() { dialog.SetOpen(false) })
			ui.PrimaryButton("Save").Disabled(func() bool { return strings.TrimSpace(draft.Get()) == "" }).OnClick(func() {
				project.Set(strings.TrimSpace(draft.Peek()))
				dialog.SetOpen(false)
			})
		})
	})
}
