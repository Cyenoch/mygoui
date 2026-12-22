package headlessexamples

import (
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func RadioGroup() {
	motion := headless.IndicatorMotion()
	motion.Transition.ExitEase = ui.EaseOut
	delivery := ui.NewSignal("Daily digest")
	headless.RadioGroup(delivery, "Email digest", func(item func(string, string) ui.Element) {
		for _, frequency := range []string{"Daily digest", "Weekly digest", "No emails"} {
			selected := func() bool { return delivery.Get() == frequency }
			item(frequency, frequency).Style(s.Align(s.Center), s.Gap(9), s.Padding(7, 9),
				s.Radius(8), s.Hover(s.Background(s.Palette.SurfaceHover))).Children(func() {
				ui.Box().Style(headless.ControlMotion().Attr(), s.Size(18), s.Radius(9), s.Padding(3), s.BorderWidth(1), s.BorderColor(s.Palette.TextMuted),
					s.When(selected, s.BorderColor(s.Palette.Accent))).Children(func() {
					headless.Show(selected, func() {
						ui.Box().Style(motion.Attr(), s.Size(10), s.Radius(5), s.Background(s.Palette.Accent))
					})
				})
				ui.Text(frequency)
			})
		}
	}).Style(s.AlignSelf(s.Start))
}
