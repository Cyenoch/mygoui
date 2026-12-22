package headlessexamples

import (
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func ColorPicker() {
	fill := ui.NewSignal(s.Hex("#4976df"))
	picker := headless.ColorPicker(fill, "Layer fill")
	picker.Root.Style(s.Width(224), s.Gap(10)).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Box().Style(s.Size(36), s.Radius(10), s.Background(fill))
			picker.HexInput().Style(s.Grow(1), s.Height(36), s.PaddingX(10), s.Radius(9), s.BorderWidth(1),
				s.BorderColor(s.Palette.Border), s.Focused(s.BorderColor(s.Palette.Accent)))
		})
		ui.Row().Style(s.Gap(8)).Children(func() {
			for _, swatch := range []struct{ name, hex string }{
				{"Ocean", "#4976df"}, {"Mint", "#19a686"}, {"Clay", "#c96745"}, {"Iris", "#8b66d1"},
			} {
				color := s.Hex(swatch.hex)
				picker.Swatch(swatch.name, color).Style(s.Size(30), s.Radius(15), s.Background(color), s.BorderWidth(2),
					s.BorderColor(s.Transparent), s.Checked(s.BorderColor(s.Palette.Text)), s.Focused(s.BorderColor(s.Palette.Text)))
			}
		})
		ui.Text("Opacity").Style(s.FontSize(13))
		alpha := picker.Opacity(16)
		alpha.Element.Style(s.Height(20), s.Radius(10), s.Background(s.Palette.SurfacePressed),
			s.Justify(s.Center), s.Focused(s.Background(s.Palette.Selection))).Children(func() {
			ui.Box().Style(s.Size(16), s.Radius(8), s.Background(s.Palette.Text),
				s.MarginLeft(func() float32 { return 208 * float32(alpha.Fraction()) })).PassThrough(true)
		})
	})

}
