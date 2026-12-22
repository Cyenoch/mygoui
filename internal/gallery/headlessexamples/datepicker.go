package headlessexamples

import (
	"time"

	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func DatePicker() {
	value := ui.NewSignal(ui.Current().Now())
	ui.Column().Style(s.Gap(6), s.Align(s.Start)).Children(func() {
		ui.Text("Scheduled publication").Style(s.FontSize(13), s.FontWeight(s.Medium))
		weekend := func(d time.Time) bool { return d.Weekday() == time.Saturday || d.Weekday() == time.Sunday }
		picker := headless.DatePicker(value, "Publish date", headless.CalendarOptions{DisabledDay: weekend})
		picker.Trigger.Style(s.Padding(9, 14), s.Radius(9), s.Background(s.Palette.Surface),
			s.Hover(s.Background(s.Palette.SurfaceHover)), s.Focused(s.Background(s.Palette.Selection))).
			Children(func() { ui.Text(picker.Summary) })
		picker.Attach(func(panel ui.Element) {
			panel.Style(s.Padding(10), s.Radius(12), s.Gap(6), s.Background(s.Palette.Surface),
				s.Shadow(s.BoxShadow{Y: 4, Blur: 18, Color: s.RGBA(0, 0, 0, .18)}))
			calendarMonth(picker.Calendar().CalendarGrid)
			ui.Row().Style(s.Gap(6), s.Justify(s.End)).Children(func() {
				ui.Button("Clear").OnClick(picker.Clear)
				ui.Button("Today").Disabled(weekend(ui.Current().Now())).OnClick(picker.Today)
			})
		})
	})
}
