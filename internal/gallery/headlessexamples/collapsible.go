package headlessexamples

import (
	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Collapsible() {
	open := ui.NewSignal(true)
	ui.Column().Style(s.AlignSelf(s.Start), s.Gap(4)).Children(func() {
		details := headless.Collapsible(open, "Flight details")
		details.Trigger.Style(s.Align(s.Center), s.Gap(9), s.Padding(7, 9),
			s.Radius(8), s.Hover(s.Background(s.Palette.SurfaceHover))).Children(func() {
			ui.Icon(lucide.ChevronRight()).AccessHidden(true).Style(s.Size(15),
				headless.ControlMotion().Attr(), s.When(open, s.Rotate(90)))
			ui.Text("Flight details").Style(s.FontWeight(s.Semibold))
		})
		details.Panel(func(panel ui.Element) {
			panel.Style(s.Padding(0, 9, 6, 33), s.Gap(4))
			ui.Text("Seattle → Portland")
			ui.Text("AS 204 · Gate C12 · 9:40 AM").Style(s.TextColor(s.Palette.TextMuted), s.FontSize(13))
		})
	})
}
