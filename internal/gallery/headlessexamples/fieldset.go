package headlessexamples

import (
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Fieldset() {
	group := headless.Fieldset("Shipping address")
	group.Root.Style(s.Width(s.Fill), s.MaxWidth(400), s.Gap(6)).Children(func() {
		group.Legend().Style(s.FontWeight(s.Medium))
		ui.Row().Style(s.Wrap(true), s.Gap(10)).Children(func() {
			for _, name := range []string{"City", "Postal code"} {
				ui.Column().Style(s.Basis(140), s.Grow(1), s.Gap(5)).Children(func() {
					label := ui.Text(name).Style(s.FontSize(13), s.FontWeight(s.Medium))
					headless.Input(ui.NewSignal("")).LabelledBy(label).Style(
						s.Height(38), s.PaddingX(11), s.Radius(9), s.Background(s.Palette.Surface),
						s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Focused(s.BorderColor(s.Palette.Accent)),
					)
				})
			}
		})
	})
}
