package headlessexamples

import (
	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Checkbox() {
	checked := ui.NewSignal(true)
	headless.Checkbox(checked, "Include attachments").Style(s.AlignSelf(s.Start),
		s.Align(s.Center), s.Gap(9), s.Padding(7, 9),
		s.Radius(8), s.Hover(s.Background(s.Palette.SurfaceHover))).Children(func() {
		ui.Box().Style(headless.ControlMotion().Attr(), s.Size(18), s.Radius(5), s.Align(s.Center), s.Justify(s.Center),
			s.BorderWidth(1), s.BorderColor(s.Palette.TextMuted),
			s.When(checked, s.Background(s.Palette.Accent), s.BorderColor(s.Palette.Accent))).Children(func() {
			headless.Show(checked.Get, func() {
				ui.Icon(lucide.Check()).AccessHidden(true).Style(s.Size(16), headless.IndicatorMotion().Attr(),
					s.TextColor(s.Palette.AccentText))
			})
		})
		ui.Text("Include attachments")
	})
}
