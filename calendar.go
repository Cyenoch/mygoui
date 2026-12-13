package mygoui

import (
	"time"

	style "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	calendarFace = style.Of(style.NoShrink(true), style.Gap(2), style.Radius(12), style.Padding(10),
		style.AlignSelf(style.Start), style.Background(style.Palette.Surface),
		style.BorderWidth(1), style.BorderColor(style.Palette.Border))
	dateTrigger = style.Of(selectFace, style.AlignSelf(style.Start))
	timeFace    = style.Of(choiceRow, style.AlignSelf(style.Start), style.Padding(8, 10), style.MinHeight(38),
		style.Radius(11), style.Background(style.Palette.Surface), style.BorderWidth(1), style.BorderColor(style.Palette.Border),
		style.Hover(style.BorderColor(style.Palette.BorderStrong)), style.FocusWithin(style.BorderColor(style.Palette.Focus)),
		style.Invalid(style.BorderColor(style.Palette.Danger)))
	colorPanel = style.Of(calendarFace, style.Gap(10), style.Width(262))
	wellFace   = style.Of(buttonStyle, buttonFaces[Secondary], style.AlignSelf(style.Start), style.Padding(6), style.Radius(10))
)

// Calendar and RangeCalendar retain MyGo's localized grid and day cells.
func Calendar(date *ui.Signal[time.Time], label string, attrs ...style.Attr) *ui.CalendarElement {
	calendar := ui.Calendar(date)
	namedControl(calendar.BaseStyle(calendarFace), label, attrs)
	return calendar
}

func RangeCalendar(period *ui.Signal[ui.DateRange], label string, attrs ...style.Attr) *ui.RangeCalendarElement {
	calendar := ui.RangeCalendar(period)
	namedControl(calendar.BaseStyle(calendarFace), label, attrs)
	return calendar
}

// DatePicker and DateRangePicker style the trigger. MyGo owns the popup.
func DatePicker(date *ui.Signal[time.Time], label string, attrs ...style.Attr) ui.Element {
	return namedControl(ui.DateInput(date).BaseStyle(dateTrigger), label, attrs)
}

func DateRangePicker(period *ui.Signal[ui.DateRange], label string, attrs ...style.Attr) ui.Element {
	return namedControl(ui.DateRangeInput(period).BaseStyle(dateTrigger), label, attrs)
}

// TimePicker retains the native, region-dependent hour and minute segments.
func TimePicker(clock *ui.Signal[time.Time], label string, attrs ...style.Attr) ui.Element {
	return namedControl(ui.TimeInput(clock).BaseStyle(timeFace), label, attrs)
}

// ColorPicker styles the panel, not the internal swatches or sliders.
func ColorPicker(color *ui.Signal[style.Color], label string, attrs ...style.Attr) ui.Element {
	return namedControl(ui.ColorPicker(color).BaseStyle(colorPanel), label, attrs)
}

// ColorWell styles the swatch button; its popup is native.
func ColorWell(color *ui.Signal[style.Color], label string, attrs ...style.Attr) ui.Element {
	return namedControl(ui.ColorWell(color).BaseStyle(wellFace), label, attrs)
}
