package headlessexamples

import (
	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Select() {
	frequency := ui.NewSignal("Weekly")
	ui.Column().Style(s.Width(s.Fill), s.MaxWidth(320), s.Gap(6)).Children(func() {
		label := ui.Text("Email digest").Style(s.FontSize(13), s.FontWeight(s.Medium))
		digest := headless.Select(frequency, nil)
		digest.Trigger.LabelledBy(label).Value(frequency).Style(
			s.Height(38), s.PaddingX(11), s.Radius(9), s.Background(s.Palette.Surface),
			s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Focused(s.BorderColor(s.Palette.Accent)),
			s.Align(s.Center), s.Justify(s.SpaceBetween),
			s.Hover(s.Background(s.Palette.SurfaceHover)),
		).Children(func() {
			digest.Value(func(value string) string { return value }, "Choose frequency")
			ui.Icon(lucide.ChevronDown()).AccessHidden(true).Style(s.Size(15), headless.ControlMotion().Attr(), s.When(digest.Open, s.Rotate(180)))
		})
		digest.Popup(func(panel ui.Element) {
			panel.Style(s.Padding(5), s.Radius(11), s.Background(s.Palette.Surface),
				s.BorderWidth(1), s.BorderColor(s.Palette.Border))
			ui.Column().Style(s.Gap(2), headless.FadeMotion().Attr()).Children(func() {
				for _, option := range []string{"Daily", "Weekly", "Monthly", "Never"} {
					digest.Item(option, option).Style(
						s.Height(34), s.PaddingX(10), s.Radius(6), s.Align(s.Center), s.Justify(s.SpaceBetween),
						s.Hover(s.Background(s.Palette.SurfaceHover)), s.Focused(s.Background(s.Palette.SurfaceHover)),
					).Children(func() {
						ui.Text(option)
						digest.ItemIndicator(option, func() {
							ui.Icon(lucide.Check()).AccessHidden(true).Style(s.Size(16), headless.IndicatorMotion().Attr())
						})
					})
				}
			})
		}, ui.Placement{Offset: 5, MatchWidth: true})
	})
}
