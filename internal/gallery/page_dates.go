package gallery

import (
	"time"

	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/date"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// datesState is the caller-owned state of the date specimens: one selection
// per control plus the open flags of the two popup pickers.
type datesState struct {
	ready bool

	Today time.Time
	Min   time.Time
	Max   time.Time

	CalDefault date.CalendarState
	Cal        date.CalendarState
	Range      date.RangeCalendarState

	CalMonday   date.CalendarState
	CalReadOnly date.CalendarState
	CalStatic   date.CalendarState
	CalYear     date.CalendarState
	RangeMonday date.RangeCalendarState
	RangeFree   date.RangeCalendarState

	Field     time.Time
	FieldFree time.Time
	Picker    time.Time
	RangePick date.DateRange

	PickerCal    date.CalendarState
	RangePickCal date.RangeCalendarState

	PickerFree        time.Time
	PickerFreeCal     date.CalendarState
	PickerFreeOpen    *ui.Signal[bool]
	RangePickFree     date.DateRange
	RangePickFreeCal  date.RangeCalendarState
	RangePickFreeOpen *ui.Signal[bool]

	Time   date.TimeFieldState
	Time12 date.TimeFieldState

	PickerOpen *ui.Signal[bool]
	RangeOpen  *ui.Signal[bool]
}

func (st *datesState) ensure() {
	c := ui.Current()
	if st.PickerOpen == nil {
		st.PickerOpen = ui.NewSignal(false)
	}
	if st.PickerFreeOpen == nil {
		st.PickerFreeOpen = ui.NewSignal(false)
	}
	if st.RangeOpen == nil {
		st.RangeOpen = ui.NewSignal(false)
	}
	if st.RangePickFreeOpen == nil {
		st.RangePickFreeOpen = ui.NewSignal(false)
	}
	if st.ready {
		return
	}
	st.ready = true
	st.Today = datesStartOfDay(c.Now())
	st.Min = st.Today.AddDate(0, 0, -10)
	st.Max = st.Today.AddDate(0, 0, 24)
	st.CalDefault = date.CalendarState{Value: st.Today}
	st.Cal = date.CalendarState{Value: datesNextWeekday(st.Today)}
	st.Range = date.RangeCalendarState{Value: date.DateRange{
		Start: datesNextWeekday(st.Today.AddDate(0, 0, 3)),
		End:   datesNextWeekday(st.Today.AddDate(0, 0, 10)),
	}}
	st.Field = datesNextWeekday(st.Today)
	st.FieldFree = datesNextWeekday(st.Today.AddDate(0, 0, 5))
	st.Picker = datesNextWeekday(st.Today.AddDate(0, 0, 2))
	st.RangePick = date.DateRange{
		Start: datesNextWeekday(st.Today.AddDate(0, 0, 4)),
		End:   datesNextWeekday(st.Today.AddDate(0, 0, 11)),
	}
	st.CalMonday = date.CalendarState{Value: datesNextWeekday(st.Today.AddDate(0, 0, 1))}
	st.CalReadOnly = date.CalendarState{Value: datesNextWeekday(st.Today)}
	st.CalStatic = date.CalendarState{Value: datesNextWeekday(st.Today.AddDate(0, 0, 2))}
	st.CalYear = date.CalendarState{Value: datesNextWeekday(st.Today.AddDate(0, 0, 2))}
	st.RangeMonday = date.RangeCalendarState{Value: date.DateRange{
		Start: datesNextWeekday(st.Today.AddDate(0, 0, 2)),
		End:   datesNextWeekday(st.Today.AddDate(0, 0, 8)),
	}}
	st.RangeFree = date.RangeCalendarState{Value: date.DateRange{
		Start: datesNextWeekday(st.Today.AddDate(0, 0, 1)),
		End:   datesNextWeekday(st.Today.AddDate(0, 0, 6)),
	}}
	st.PickerFree = datesNextWeekday(st.Today.AddDate(0, 0, 7))
	st.RangePickFree = date.DateRange{
		Start: datesNextWeekday(st.Today.AddDate(0, 0, 3)),
		End:   datesNextWeekday(st.Today.AddDate(0, 0, 9)),
	}
	st.Time = date.TimeFieldState{Value: datesClock(st.Today, 9, 30)}
	st.Time12 = date.TimeFieldState{Value: datesClock(st.Today, 16, 45)}
}

func calendarDefaultExample(st *datesState) {
	ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Justify(s.Center)).Children(func() {
		date.Calendar(date.CalendarOptions{
			Label: "Calendar",
			Today: st.Today,
		}, &st.CalDefault)
	})
}

// calendarBoundedExample bounds the grid and disables weekends.
func calendarBoundedExample(st *datesState) {
	ui.Row().Style(s.Wrap(true), s.Gap(theme.Space24), s.Align(s.Start)).Children(func() {
		date.Calendar(date.CalendarOptions{
			Label:          "Deployment day",
			Today:          st.Today,
			Min:            st.Min,
			Max:            st.Max,
			DisabledDates:  datesWeekend,
			ShowYearPicker: true,
		}, &st.Cal)
		datesAside().Children(func() {
			mygoui.Typography("Selected day", mygoui.TypographyOptions{Type: theme.TypeH6})
			ui.DynamicOn(st.Cal.Selected, func(d time.Time) {
				mygoui.Typography(datesDayLabel(d), mygoui.TypographyOptions{Type: theme.TypeBodySM})
			})
			ui.Row().Style(s.Wrap(true), s.Gap(theme.Space4)).Children(func() {
				datesChip("Weekends disabled")
				datesChip("From " + st.Min.Format("Jan 2"))
				datesChip("Through " + st.Max.Format("Jan 2"))
			})
		})
	})
}

// calendarMondayExample starts the week on Monday.
func calendarMondayExample(st *datesState) {
	ui.Row().Style(s.Wrap(true), s.Gap(theme.Space24), s.Align(s.Start)).Children(func() {
		date.Calendar(date.CalendarOptions{
			Label:          "Review day",
			Today:          st.Today,
			Min:            st.Min,
			Max:            st.Max,
			FirstWeekday:   time.Monday,
			ShowYearPicker: true,
		}, &st.CalMonday)
		datesAside().Children(func() {
			ui.DynamicOn(st.CalMonday.Selected, func(d time.Time) {
				mygoui.Typography(datesDayLabel(d), mygoui.TypographyOptions{Type: theme.TypeBodySM})
			})
			datesChip("Monday first")
		})
	})
}

// calendarStaticHeadingExample keeps the default static month heading.
func calendarStaticHeadingExample(st *datesState) {
	ui.Row().Style(s.Wrap(true), s.Gap(theme.Space24), s.Align(s.Start)).Children(func() {
		date.Calendar(date.CalendarOptions{
			Label: "Static heading day",
			Today: st.Today,
			Min:   st.Min,
			Max:   st.Max,
		}, &st.CalStatic)
		datesAside().Children(func() {
			ui.DynamicOn(st.CalStatic.Selected, func(d time.Time) {
				mygoui.Typography(datesDayLabel(d), mygoui.TypographyOptions{Type: theme.TypeBodySM})
			})
			datesChip("No year grid")
		})
	})
}

// calendarYearPickerExample enables the optional year selector.
func calendarYearPickerExample(st *datesState) {
	ui.Row().Style(s.Wrap(true), s.Gap(theme.Space24), s.Align(s.Start)).Children(func() {
		date.Calendar(date.CalendarOptions{
			Label:          "Year picker day",
			Today:          st.Today,
			ShowYearPicker: true,
		}, &st.CalYear)
		datesAside().Children(func() {
			ui.DynamicOn(st.CalYear.Selected, func(d time.Time) {
				mygoui.Typography(datesDayLabel(d), mygoui.TypographyOptions{Type: theme.TypeBodySM})
			})
			datesChip("Choose year")
		})
	})
}

// calendarReadOnlyExample renders the grid at reduced opacity.
func calendarReadOnlyExample(st *datesState) {
	date.Calendar(date.CalendarOptions{
		Label:          "Archived day",
		Today:          st.Today,
		Min:            st.Min,
		Max:            st.Max,
		Disabled:       true,
		ShowYearPicker: true,
	}, &st.CalReadOnly)
}

// datesAside is the readout beside a demo. Its width does not follow its
// text, so a changing value does not move the centered demo.
func datesAside() ui.Element {
	return ui.Column().Style(s.Width(theme.Scale(280)), s.Shrink(1), s.MinWidth(0), s.Gap(theme.Space8))
}

// rangeBoundedExample picks two endpoints over bounded weekdays.
func rangeBoundedExample(st *datesState) {
	ui.Row().Style(s.Wrap(true), s.Gap(theme.Space24), s.Align(s.Start)).Children(func() {
		date.RangeCalendar(date.RangeCalendarOptions{
			Label:          "Release window",
			Today:          st.Today,
			Min:            st.Min,
			Max:            st.Max,
			DisabledDates:  datesWeekend,
			ShowYearPicker: true,
		}, &st.Range)
		datesAside().Children(func() {
			mygoui.Typography("Selected range", mygoui.TypographyOptions{Type: theme.TypeH6})
			ui.DynamicOn(st.Range.Selected, func(r date.DateRange) {
				mygoui.Typography(datesRangeLabel(r), mygoui.TypographyOptions{Type: theme.TypeBodySM})
			})
			datesChip("Weekends disabled")
		})
	})
}

// rangeMondayExample starts both grids on Monday.
func rangeMondayExample(st *datesState) {
	ui.Row().Style(s.Wrap(true), s.Gap(theme.Space24), s.Align(s.Start)).Children(func() {
		date.RangeCalendar(date.RangeCalendarOptions{
			Label:          "Sprint window",
			Today:          st.Today,
			Min:            st.Min,
			Max:            st.Max,
			FirstWeekday:   time.Monday,
			ShowYearPicker: true,
		}, &st.RangeMonday)
		datesAside().Children(func() {
			ui.DynamicOn(st.RangeMonday.Selected, func(r date.DateRange) {
				mygoui.Typography(datesRangeLabel(r), mygoui.TypographyOptions{Type: theme.TypeBodySM})
			})
			datesChip("Monday first")
		})
	})
}

// rangeFreeExample leaves the endpoints unbounded.
func rangeFreeExample(st *datesState) {
	ui.Row().Style(s.Wrap(true), s.Gap(theme.Space24), s.Align(s.Start)).Children(func() {
		date.RangeCalendar(date.RangeCalendarOptions{
			Label:          "Travel window",
			Today:          st.Today,
			ShowYearPicker: true,
		}, &st.RangeFree)
		datesAside().Children(func() {
			ui.DynamicOn(st.RangeFree.Selected, func(r date.DateRange) {
				mygoui.Typography(datesRangeLabel(r), mygoui.TypographyOptions{Type: theme.TypeBodySM})
			})
			datesChip("No bounds")
		})
	})
}

// dateFieldBoundedExample commits complete, in-bounds weekdays.
func dateFieldBoundedExample(st *datesState) {
	val := ui.NewSignal(st.Field)
	ui.Column().Style(s.Gap(theme.Space8)).Children(func() {
		date.DateField(date.DateFieldOptions{
			Label: "Launch date", Description: "YYYY-MM-DD, weekdays only",
			Value: &st.Field, Min: st.Min, Max: st.Max,
			DisabledDates: datesWeekend, Width: 200,
			OnChange: func(t time.Time) { val.Set(t) },
		})
		ui.DynamicOn(val.Get, func(t time.Time) {
			datesChip("Launch " + t.Format("Mon, Jan 2"))
		})
	})
}

// dateFieldFreeExample accepts any complete ISO date.
func dateFieldFreeExample(st *datesState) {
	val := ui.NewSignal(st.FieldFree)
	ui.Column().Style(s.Gap(theme.Space8)).Children(func() {
		date.DateField(date.DateFieldOptions{
			Label: "Renewal date", Description: "No bounds",
			Value: &st.FieldFree, Width: 200,
			OnChange: func(t time.Time) { val.Set(t) },
		})
		ui.DynamicOn(val.Get, func(t time.Time) {
			datesChip("Renewal " + t.Format("Mon, Jan 2"))
		})
	})
}

// dateFieldDisabledExample is read-only.
func dateFieldDisabledExample(st *datesState) {
	date.DateField(date.DateFieldOptions{
		Label: "Archived date", Description: "Disabled field",
		Value: &st.FieldFree, Placeholder: "Locked", Disabled: true, Width: 200,
	})
}

// timeField24Example edits a 24-hour clock.
func timeField24Example(st *datesState) {
	ui.Column().Style(s.Gap(theme.Space8)).Children(func() {
		date.TimeField(date.TimeFieldOptions{
			Label: "Window start", Description: "24-hour clock", Width: 140,
		}, &st.Time)
		ui.DynamicOn(st.Time.Selected, func(t time.Time) {
			datesChip("Start " + t.Format("15:04"))
		})
	})
}

// timeField12Example edits an hh:mm AM/PM clock.
func timeField12Example(st *datesState) {
	ui.Column().Style(s.Gap(theme.Space8)).Children(func() {
		date.TimeField(date.TimeFieldOptions{
			Label: "Review", Description: "12-hour clock", Hour12: true, Width: 140,
		}, &st.Time12)
		ui.DynamicOn(st.Time12.Selected, func(t time.Time) {
			datesChip("Review " + t.Format("03:04 PM"))
		})
	})
}

// timeFieldDisabledExample is read-only.
func timeFieldDisabledExample(st *datesState) {
	date.TimeField(date.TimeFieldOptions{
		Label: "Archived time", Description: "Disabled field", Disabled: true, Width: 140,
	}, &st.Time)
}

// datePickerBoundedExample opens a bounded popup calendar.
func datePickerBoundedExample(st *datesState) {
	st.ensure()
	val := ui.NewSignal(st.Picker)
	ui.Column().Style(s.Gap(theme.Space8), s.MinWidth(theme.Scale(200))).Children(func() {
		date.DatePicker(date.DatePickerOptions{
			Label: "Deploy date", Description: "Bounded, weekdays only",
			Value: &st.Picker, State: &st.PickerCal, Open: st.PickerOpen,
			Min: st.Min, Max: st.Max, DisabledDates: datesWeekend,
			Width: 220, OpenLabel: "Open deploy calendar", ShowYearPicker: true,
			DayLabel: func(d time.Time) string {
				return "Deploy " + d.Format("Monday, January 2, 2006")
			},
			OnChange: func(t time.Time) { val.Set(t) },
		})
		ui.DynamicOn(val.Get, func(t time.Time) {
			mygoui.Typography(datesDayLabel(t), mygoui.TypographyOptions{
				Type: theme.TypeBodyXS, Muted: true,
			})
		})
	})
}

// datePickerFreeExample leaves the popup unbounded.
func datePickerFreeExample(st *datesState) {
	st.ensure()
	val := ui.NewSignal(st.PickerFree)
	ui.Column().Style(s.Gap(theme.Space8), s.MinWidth(theme.Scale(200))).Children(func() {
		date.DatePicker(date.DatePickerOptions{
			Label: "Travel date", Description: "No bounds",
			Value: &st.PickerFree, State: &st.PickerFreeCal, Open: st.PickerFreeOpen,
			Width: 220, OpenLabel: "Open travel calendar", ShowYearPicker: true,
			OnChange: func(t time.Time) { val.Set(t) },
		})
		ui.DynamicOn(val.Get, func(t time.Time) {
			mygoui.Typography(datesDayLabel(t), mygoui.TypographyOptions{
				Type: theme.TypeBodyXS, Muted: true,
			})
		})
	})
}

// datePickerDisabledExample blocks the field and its popup.
func datePickerDisabledExample(st *datesState) {
	date.DatePicker(date.DatePickerOptions{
		Label: "Archived deploy", Description: "Disabled picker",
		Value: &st.Picker, State: &st.PickerCal, Disabled: true, Width: 220,
		ShowYearPicker: true,
	})
}

// rangePickerBoundedExample edits two bounded endpoints.
func rangePickerBoundedExample(st *datesState) {
	st.ensure()
	val := ui.NewSignal(st.RangePick)
	ui.Column().Style(s.Gap(theme.Space8), s.MinWidth(theme.Scale(240))).Children(func() {
		date.DateRangePicker(date.DateRangePickerOptions{
			Label: "Release window", Description: "Two editable endpoints",
			Value: &st.RangePick, State: &st.RangePickCal, Open: st.RangeOpen,
			Min: st.Min, Max: st.Max, DisabledDates: datesWeekend,
			Width: 264, OpenLabel: "Open release calendar", ShowYearPicker: true,
			DayLabel: func(d time.Time) string {
				return "Window " + d.Format("Monday, January 2, 2006")
			},
			OnChange: func(r date.DateRange) { val.Set(r) },
		})
		ui.DynamicOn(val.Get, func(r date.DateRange) {
			mygoui.Typography(datesRangeLabel(r), mygoui.TypographyOptions{
				Type: theme.TypeBodyXS, Muted: true,
			})
		})
	})
}

// rangePickerFreeExample leaves both endpoints unbounded.
func rangePickerFreeExample(st *datesState) {
	st.ensure()
	val := ui.NewSignal(st.RangePickFree)
	ui.Column().Style(s.Gap(theme.Space8), s.MinWidth(theme.Scale(240))).Children(func() {
		date.DateRangePicker(date.DateRangePickerOptions{
			Label: "Travel window", Description: "No bounds",
			Value: &st.RangePickFree, State: &st.RangePickFreeCal, Open: st.RangePickFreeOpen,
			Width: 264, OpenLabel: "Open travel calendar", ShowYearPicker: true,
			OnChange: func(r date.DateRange) { val.Set(r) },
		})
		ui.DynamicOn(val.Get, func(r date.DateRange) {
			mygoui.Typography(datesRangeLabel(r), mygoui.TypographyOptions{
				Type: theme.TypeBodyXS, Muted: true,
			})
		})
	})
}

// rangePickerDisabledExample is read-only.
func rangePickerDisabledExample(st *datesState) {
	date.DateRangePicker(date.DateRangePickerOptions{
		Label: "Archived window", Description: "Disabled picker",
		Value: &st.RangePick, State: &st.RangePickCal, Disabled: true, Width: 264,
		ShowYearPicker: true,
	})
}

func datesChip(label string) {
	mygoui.Chip(mygoui.ChipOptions{
		Label: label, Variant: mygoui.ChipSoft, Size: mygoui.ChipSmall,
	})
}

func datesWeekend(t time.Time) bool {
	return t.Weekday() == time.Saturday || t.Weekday() == time.Sunday
}

func datesStartOfDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

func datesNextWeekday(t time.Time) time.Time {
	for datesWeekend(t) {
		t = t.AddDate(0, 0, 1)
	}
	return t
}

func datesClock(day time.Time, hour, minute int) time.Time {
	return time.Date(day.Year(), day.Month(), day.Day(), hour, minute, 0, 0, day.Location())
}

func datesDayLabel(t time.Time) string {
	if t.IsZero() {
		return "No day selected"
	}
	return t.Format("Mon, Jan 2, 2006")
}

func datesRangeLabel(r date.DateRange) string {
	if r.Empty() {
		return "No range selected"
	}
	if r.End.IsZero() {
		return r.Start.Format("Mon, Jan 2, 2006") + " → pick an end day"
	}
	return r.Start.Format("Jan 2, 2006") + " → " + r.End.Format("Jan 2, 2006")
}
