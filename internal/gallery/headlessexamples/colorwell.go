package headlessexamples

import (
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func ColorWell() {
	tint := ui.NewSignal(s.Hex("#19a686"))
	well := headless.ColorWell(tint, "Badge tint")
	well.Trigger.Style(s.Padding(7, 12), s.Gap(8), s.Radius(10), s.Background(s.Palette.Surface),
		s.Hover(s.Background(s.Palette.SurfaceHover)), s.Focused(s.Background(s.Palette.Selection))).
		Children(func() {
			ui.Box().Style(s.Size(22), s.Radius(11), s.Background(tint))
			ui.Text(well.Summary)
		})
	well.Attach(func(panel ui.Element) {
		panel.Style(s.Padding(12), s.Width(190), s.Radius(12), s.Background(s.Palette.Surface),
			s.Shadow(s.BoxShadow{Y: 4, Blur: 18, Color: s.RGBA(0, 0, 0, .18)}))
		picker := headless.ColorPicker(tint, "Badge tint")
		picker.Root.Style(s.Gap(8)).Children(func() {
			ui.Text("Badge tint").Style(s.FontWeight(s.Medium))
			editor := picker.HexInput()
			editor.Style(s.Height(34), s.PaddingX(8), s.BorderWidth(1), s.Radius(8), s.BorderColor(s.Palette.Border),
				s.Focused(s.BorderColor(s.Palette.Accent)))
			editor.OnSubmit(well.Close)
			editor.Focus()
		})
	})

}
