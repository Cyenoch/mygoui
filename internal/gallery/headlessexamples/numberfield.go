package headlessexamples

import (
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func NumberField() {
	seats := headless.NumberField(ui.NewSignal(2.0), 1, 12, 1)
	stepper := s.Of(s.Width(38), s.Height(38), s.Radius(9), s.Align(s.Center), s.Justify(s.Center),
		s.Background(s.Palette.SurfaceHover), s.Hover(s.Background(s.Palette.SurfacePressed)),
		s.FocusVisible(s.BorderWidth(1), s.BorderColor(s.Palette.Accent)),
		s.Disabled(s.TextColor(s.Palette.TextMuted)))
	seats.Root.Style(s.Width(174), s.Gap(6)).Children(func() {
		label := ui.Text("Seats").Style(s.FontSize(13), s.FontWeight(s.Medium))
		seats.Group().Style(s.Gap(6)).Children(func() {
			seats.Decrement().Style(stepper).Children(func() { ui.Text("−").Style(s.FontSize(18)) })
			seats.Input().LabelledBy(label).Style(s.Grow(1), s.Basis(0), s.TextAlign(s.Center),
				s.Height(38), s.PaddingX(11), s.Radius(9), s.Background(s.Palette.Surface),
				s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Focused(s.BorderColor(s.Palette.Accent)))
			seats.Increment().Style(stepper).Children(func() { ui.Text("+").Style(s.FontSize(18)) })
		})
	})
}
