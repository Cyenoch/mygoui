package headlessexamples

import (
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func RangeCalendar() {
	start := ui.Current().Now()
	period := ui.NewSignal(ui.DateRange{Start: start, End: start.AddDate(0, 0, 4)})
	ui.Column().Style(s.Gap(6)).Children(func() {
		cal := headless.RangeCalendar(period, "Team availability")
		calendarMonth(cal.CalendarGrid)
		ui.Text(func() string {
			span := period.Get()
			return span.Start.Format("Jan 2, 2006") + " – " + span.End.Format("Jan 2, 2006")
		}).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	})

}
