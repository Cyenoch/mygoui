package headlessexamples

import (
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func ScrubInput() {
	radius := ui.NewSignal(12.0)
	ui.Column().Style(s.Align(s.Center), s.Gap(16)).Children(func() {
		ui.Box().Style(s.Width(140), s.Height(80), s.Radius(func() float32 { return float32(radius.Get()) }),
			s.Background(s.Palette.Accent))
		field := headless.ScrubInput(radius, 0, 40, 1, "Corner radius", ui.ScrubOptions{})
		field.Root.Style(s.Width(198), s.Height(38), s.PaddingX(10), s.Radius(9), s.Gap(6),
			s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
			s.FocusWithin(s.BorderColor(s.Palette.Accent))).Children(func() {
			field.Handle().Style(s.Padding(6), s.Radius(6), s.Hover(s.Background(s.Palette.SurfaceHover)),
				s.When(field.Scrubbing, s.Background(s.Palette.Selection))).Children(func() { ui.Text("↔ Radius") })
			field.Input().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.TextAlign(s.End))
			ui.Text("px").Style(s.TextColor(s.Palette.TextMuted))
		})
	})

}
