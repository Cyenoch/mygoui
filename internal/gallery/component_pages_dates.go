package gallery

// datesComponentState keeps every date page on the shared specimen state, so
// the calendar, range calendar, fields and pickers agree on today and bounds.
func datesComponentState(s *State) *datesState {
	st := StateOf[datesState](s, "dates")
	st.ensure()
	return st
}

func init() {
	RegisterComponent(ComponentPage{
		ID: "calendar", Title: "Calendar", Group: "Dates", Order: 10,
		Description: "A single-day grid with bounded days, disabled dates and keyboard selection.",
		Examples: []ComponentExample{
			{Title: "Default",
				Demo: func(s *State) { calendarDefaultExample(datesComponentState(s)) }},
			{Title: "Bounded dates", Description: "Selectable days are bounded and weekends stay disabled.",
				Demo: func(s *State) { calendarBoundedExample(datesComponentState(s)) }},
			{Title: "Monday first", Description: "The week starts on Monday instead of Sunday.",
				Demo: func(s *State) { calendarMondayExample(datesComponentState(s)) }},
			{Title: "Static heading", Description: "The month heading stays static by default.",
				Demo: func(s *State) { calendarStaticHeadingExample(datesComponentState(s)) }},
			{Title: "Year picker", Description: "Enable the optional year selector in the month heading.",
				Demo: func(s *State) { calendarYearPickerExample(datesComponentState(s)) }},
			{Title: "Archived", Description: "An archived calendar dims its whole grid and takes no input.",
				Demo: func(s *State) { calendarReadOnlyExample(datesComponentState(s)) }},
		},
		Code: `date.Calendar(date.CalendarOptions{
    Label: "Deployment day", Today: today,
    Min: min, Max: max, DisabledDates: isWeekend, ShowYearPicker: true,
}, &cal)`,
		Params: []ComponentParam{
			{"Label", "string", "required", "Names the day grid for assistive technology."},
			{"Today", "time.Time", "context clock", "The caller's current day."},
			{"Min, Max", "time.Time", "zero", "Inclusive selectable date bounds."},
			{"DisabledDates", "func(time.Time) bool", "nil", "Rejects individual days."},
			{"FirstWeekday", "time.Weekday", "time.Sunday", "First column of the week."},
			{"Disabled", "bool", "false", "Locks the whole calendar: it dims and takes no input."},
			{"ShowYearPicker", "bool", "false", "Makes the month heading open a year selector."},
			{"HideYearPicker", "bool", "false", "Deprecated; overrides ShowYearPicker and keeps the heading static."},
			{"YearPickerLabel", "string", "\"Choose year\"", "Names the year grid for assistive technology."},
			{"OnChange", "func(time.Time)", "nil", "Reports a chosen day."},
		},
		Tokens: []string{"Accent", "AccentHover", "AccentSoft", "AccentSoftForeground", "Default"},
	})

	RegisterComponent(ComponentPage{
		ID: "rangecalendar", Title: "RangeCalendar", Group: "Dates", Order: 20,
		Description: "Two-endpoint day selection with an anchored preview and swapped endpoints.",
		Examples: []ComponentExample{
			{Title: "Bounded weekdays", Description: "Pick a start day, then an end day inside the bounds.",
				Demo: func(s *State) { rangeBoundedExample(datesComponentState(s)) }},
			{Title: "Monday first", Description: "Both grids start their week on Monday.",
				Demo: func(s *State) { rangeMondayExample(datesComponentState(s)) }},
			{Title: "Open bounds", Description: "Any two days can form the range.",
				Demo: func(s *State) { rangeFreeExample(datesComponentState(s)) }},
		},
		Code: `date.RangeCalendar(date.RangeCalendarOptions{
    Label: "Release window", Today: today,
    Min: min, Max: max, DisabledDates: isWeekend, ShowYearPicker: true,
}, &rangeState)`,
		Params: []ComponentParam{
			{"Label", "string", "required", "Names both calendar grids for assistive technology."},
			{"Today", "time.Time", "context clock", "The caller's current day."},
			{"Min, Max", "time.Time", "zero", "Inclusive selectable date bounds."},
			{"DisabledDates", "func(time.Time) bool", "nil", "Rejects individual days."},
			{"FirstWeekday", "time.Weekday", "time.Sunday", "First column of the week."},
			{"Disabled", "bool", "false", "Locks both grids: they dim and take no input."},
			{"ShowYearPicker", "bool", "false", "Makes the month heading open a year selector."},
			{"HideYearPicker", "bool", "false", "Deprecated; overrides ShowYearPicker and keeps the heading static."},
			{"YearPickerLabel", "string", "\"Choose year\"", "Names the year grid for assistive technology."},
			{"OnChange", "func(date.DateRange)", "nil", "Reports a completed, ordered range."},
		},
		Tokens: []string{"Accent", "AccentSoft", "AccentSoftForeground", "Default", "Foreground"},
	})

	RegisterComponent(ComponentPage{
		ID: "datefield", Title: "DateField", Group: "Dates", Order: 30,
		Description: "An ISO 8601 date editor that commits complete, in-bounds text as it is typed.",
		Examples: []ComponentExample{
			{Title: "Bounded dates", Description: "Complete in-bounds weekdays commit as they are typed.",
				Demo: func(s *State) { dateFieldBoundedExample(datesComponentState(s)) }},
			{Title: "Unbounded", Description: "Any complete ISO date is accepted.",
				Demo: func(s *State) { dateFieldFreeExample(datesComponentState(s)) }},
			{Title: "Disabled", Description: "A locked field ignores text input.",
				Demo: func(s *State) { dateFieldDisabledExample(datesComponentState(s)) }},
		},
		Code: `date.DateField(date.DateFieldOptions{
    Label: "Launch date", Description: "YYYY-MM-DD, weekdays only",
    Value: &launch, Min: min, Max: max,
    DisabledDates: isWeekend, Width: 200,
})`,
		Params: []ComponentParam{
			{"Label, Description", "string", "\"\"", "Visible field labels."},
			{"Value", "*time.Time", "nil", "Caller-owned committed day."},
			{"Min, Max", "time.Time", "zero", "Inclusive committed bounds."},
			{"DisabledDates", "func(time.Time) bool", "nil", "Rejects individual days."},
			{"Width", "float32", "160", "Field width in DIPs before scaling."},
			{"Disabled", "bool", "false", "Locks the field: it dims and ignores edits."},
		},
		Tokens: []string{"FieldBackground", "FieldHover", "FieldFocus", "FieldBorder", "Danger"},
	})

	RegisterComponent(ComponentPage{
		ID: "timefield", Title: "TimeField", Group: "Dates", Order: 40,
		Description: "An HH:MM or hh:mm AM/PM editor that commits a complete time as it is typed.",
		Examples: []ComponentExample{
			{Title: "24-hour", Description: "An HH:MM editor that commits a complete time.",
				Demo: func(s *State) { timeField24Example(datesComponentState(s)) }},
			{Title: "12-hour", Description: "An hh:mm AM/PM editor over the same day.",
				Demo: func(s *State) { timeField12Example(datesComponentState(s)) }},
			{Title: "Disabled", Description: "A locked time field keeps its value.",
				Demo: func(s *State) { timeFieldDisabledExample(datesComponentState(s)) }},
		},
		Code: `date.TimeField(date.TimeFieldOptions{
    Label: "Window start", Description: "24-hour clock",
    Hour12: false, Width: 140,
}, &start)`,
		Params: []ComponentParam{
			{"Label, Description", "string", "\"\"", "Visible field labels."},
			{"Hour12", "bool", "false", "Switches to hh:mm AM/PM editing."},
			{"Width", "float32", "104", "Field width in DIPs before scaling."},
			{"Placeholder", "string", "\"HH:MM\"", "Text shown while the field is empty."},
			{"Disabled", "bool", "false", "Locks the field: it dims and ignores edits."},
			{"OnChange", "func(time.Time)", "nil", "Reports a committed time."},
		},
		Tokens: []string{"FieldBackground", "FieldHover", "FieldFocus", "FieldBorder", "Danger"},
	})

	RegisterComponent(ComponentPage{
		ID: "datepicker", Title: "DatePicker", Group: "Dates", Order: 50,
		Description: "A bounded date field whose trigger opens a popup calendar.",
		Examples: []ComponentExample{
			{Title: "Bounded picker", Description: "The popup bounds days and disables weekends.",
				Demo: func(s *State) { datePickerBoundedExample(datesComponentState(s)) }},
			{Title: "Unbounded picker", Description: "The popup accepts any day.",
				Demo: func(s *State) { datePickerFreeExample(datesComponentState(s)) }},
			{Title: "Disabled", Description: "A locked picker cannot open its popup.",
				Demo: func(s *State) { datePickerDisabledExample(datesComponentState(s)) }},
		},
		Code: `date.DatePicker(date.DatePickerOptions{
    Label: "Deploy date", Value: &deploy,
    State: &cal, Open: open, Min: min, Max: max,
    Width: 220, OpenLabel: "Open deploy calendar", ShowYearPicker: true,
})`,
		Params: []ComponentParam{
			{"Label, Description", "string", "\"\"", "Visible field labels."},
			{"Value", "*time.Time", "nil", "Caller-owned committed day."},
			{"State", "*date.CalendarState", "nil", "Visible month, cursor and year picker."},
			{"Open", "*bool", "nil", "Caller-owned popup state."},
			{"Min, Max", "time.Time", "zero", "Inclusive selectable bounds."},
			{"Width", "float32", "200", "Field width in DIPs before scaling."},
			{"ShowYearPicker", "bool", "false", "Makes the calendar's month heading open a year selector."},
			{"HideYearPicker", "bool", "false", "Deprecated; overrides ShowYearPicker and keeps the heading static."},
			{"YearPickerLabel", "string", "\"Choose year\"", "Names the year grid for assistive technology."},
		},
		Tokens: []string{"FieldBackground", "FieldFocus", "Overlay", "AccentSoft", "Border"},
	})

	RegisterComponent(ComponentPage{
		ID: "daterangepicker", Title: "DateRangePicker", Group: "Dates", Order: 60,
		Description: "Two editable endpoints plus a popup range calendar over one shared value.",
		Examples: []ComponentExample{
			{Title: "Bounded range", Description: "Two editable endpoints over one bounded popup range calendar.",
				Demo: func(s *State) { rangePickerBoundedExample(datesComponentState(s)) }},
			{Title: "Unbounded range", Description: "Both endpoints accept any day.",
				Demo: func(s *State) { rangePickerFreeExample(datesComponentState(s)) }},
			{Title: "Disabled", Description: "A locked picker keeps its ordered range.",
				Demo: func(s *State) { rangePickerDisabledExample(datesComponentState(s)) }},
		},
		Code: `date.DateRangePicker(date.DateRangePickerOptions{
    Label: "Release window", Value: &window,
    State: &rangeState, Open: open, Min: min, Max: max,
    Width: 264, OpenLabel: "Open release calendar", ShowYearPicker: true,
})`,
		Params: []ComponentParam{
			{"Label, Description", "string", "\"\"", "Visible field labels."},
			{"Value", "*date.DateRange", "nil", "Caller-owned ordered range."},
			{"State", "*date.RangeCalendarState", "nil", "Range selection and visible month."},
			{"Open", "*bool", "nil", "Caller-owned popup state."},
			{"Min, Max", "time.Time", "zero", "Inclusive selectable bounds."},
			{"Width", "float32", "264", "Field width in DIPs before scaling."},
			{"ShowYearPicker", "bool", "false", "Makes the calendar's month heading open a year selector."},
			{"HideYearPicker", "bool", "false", "Deprecated; overrides ShowYearPicker and keeps the heading static."},
			{"YearPickerLabel", "string", "\"Choose year\"", "Names the year grid for assistive technology."},
		},
		Tokens: []string{"FieldBackground", "FieldFocus", "Overlay", "AccentSoft", "Border"},
	})
}
