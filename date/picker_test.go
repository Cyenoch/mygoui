package date_test

import (
	"testing"
	"time"

	"github.com/Cyenoch/mygoui/date"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestDatePickerNotifiesEscapeDismiss(t *testing.T) {
	open := ui.NewSignal(false)
	notified := -1
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		date.DatePicker(date.DatePickerOptions{
			Label: "Release", OpenLabel: "Open release calendar", Open: open,
			Today: march, DayLabel: label, State: &date.CalendarState{},
			OnOpenChange: func(v bool) {
				if !v {
					notified = 1
				}
			},
		})
	}, 360, 520)
	if err := tt.Click("Open release calendar"); err != nil {
		t.Fatal(err)
	}
	if !open.Peek() {
		t.Fatal("picker did not open")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if open.Peek() {
		t.Fatal("Escape left the picker open")
	}
	if notified != 1 {
		t.Fatal("OnOpenChange(false) was not called on Escape")
	}
}

func TestDatePickerTriggerHoverAndFocus(t *testing.T) {
	var colors theme.Palette
	open := ui.NewSignal(false)
	calendar := &date.CalendarState{}
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		colors = theme.Colors()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Background(colors.Background)).Children(func() {
			date.DatePicker(date.DatePickerOptions{
				Label: "Release", OpenLabel: "Open release calendar", Open: open,
				Today: march, DayLabel: label, State: calendar,
			})
		})
	}, 420, 520)
	trigger, ok := tt.Find("Open release calendar")
	if !ok {
		t.Fatal("calendar trigger missing")
	}
	x, y := int(trigger.X+4), int(trigger.Y+4)
	wantDateHoverPixel(t, tt.Image(), x, y, colors.Background, "idle trigger")
	tt.MoveTo(ui.Point{X: trigger.X + trigger.W/2, Y: trigger.Y + trigger.H/2})
	wantDateHoverPixel(t, tt.Image(), x, y, colors.Accent.Over(colors.Background), "hovered trigger")
	if err := tt.Click("Open release calendar"); err != nil {
		t.Fatal(err)
	}
	if !open.Peek() {
		t.Fatal("calendar did not open")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(250 * time.Millisecond)
	if open.Peek() || !tt.Focused("Open release calendar") {
		t.Fatal("Escape did not close the popup and restore trigger focus")
	}
	if err := tt.Click("Open release calendar"); err != nil {
		t.Fatal(err)
	}
	if !open.Peek() || !tt.HasText("March 2026") {
		t.Fatal("calendar did not reopen after its exit transition")
	}
}

func TestDateRangePickerCompletesAndRestoresFocus(t *testing.T) {
	var value date.DateRange
	var changes int
	open := ui.NewSignal(false)
	state := &date.RangeCalendarState{}
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		ui.Column().Style(s.Padding(20)).Children(func() {
			date.DateRangePicker(date.DateRangePickerOptions{
				Label: "Dates", Open: open, Value: &value, State: state,
				Today: march, DayLabel: label, OnChange: func(date.DateRange) { changes++ },
			})
		})
	}, 420, 560)
	if err := tt.Click("Open calendar"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("2026-03-18"); err != nil {
		t.Fatal(err)
	}
	if !open.Peek() || !value.Empty() || changes != 0 {
		t.Fatalf("first endpoint committed prematurely: open=%v value=%+v changes=%d", open.Peek(), value, changes)
	}
	if err := tt.Click("2026-03-12"); err != nil {
		t.Fatal(err)
	}
	if open.Peek() || value.Start.Day() != 12 || value.End.Day() != 18 || changes != 1 {
		t.Fatalf("completed range: open=%v value=%+v changes=%d", open.Peek(), value, changes)
	}
	tt.Advance(250 * time.Millisecond)
	if !tt.Focused("Open calendar") {
		t.Fatal("range popup did not return focus to its trigger")
	}
}
