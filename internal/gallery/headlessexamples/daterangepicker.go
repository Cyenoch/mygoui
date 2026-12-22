package headlessexamples

import (
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func DateRangePicker() {
	value := ui.NewSignal(ui.DateRange{})
	ui.Column().Style(s.Gap(6), s.Align(s.Start)).Children(func() {
		ui.Text("Reporting period").Style(s.FontSize(13), s.FontWeight(s.Medium))
		picker := headless.DateRangePicker(value, "Report dates")
		picker.Trigger.Style(s.Padding(9, 14), s.Radius(9), s.Background(s.Palette.Surface),
			s.Hover(s.Background(s.Palette.SurfaceHover)), s.Focused(s.Background(s.Palette.Selection))).
			Children(func() { ui.Text(picker.Summary) })
		picker.Attach(func(panel ui.Element) {
			panel.Style(s.Padding(10), s.Radius(12), s.Gap(6), s.Background(s.Palette.Surface),
				s.Shadow(s.BoxShadow{Y: 4, Blur: 18, Color: s.RGBA(0, 0, 0, .18)}))
			calendarMonth(picker.Calendar().CalendarGrid)
			ui.Row().Style(s.Gap(6), s.Justify(s.End)).Children(func() {
				ui.Button("Clear").OnClick(picker.Clear)
				ui.Button("Next 7 days").OnClick(func() {
					start := ui.Current().Now()
					picker.Choose(ui.DateRange{Start: start, End: start.AddDate(0, 0, 6)})
				})
			})
		})
	})
}
