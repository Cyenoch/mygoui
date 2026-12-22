package headless

import (
	"errors"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestEditingCalendarAndTimePresetShareLocalClock(t *testing.T) {
	zone := time.FixedZone("UTC+8", 8*3600)
	initial := time.Date(2028, 1, 31, 8, 15, 37, 25, zone)
	clock := ui.NewSignal(initial)
	tt := ui.NewTester(func() {
		cal := Calendar(clock, "Release date")
		cal.Browse()
		cal.Root.Style(s.Height(36)).Children(func() { ui.Text(cal.Title) })
		picker := TimePicker(clock, "Reminder")
		picker.Preset("Afternoon", 14, 30).Children(func() { ui.Text("Afternoon") })
	}, 340, 220)
	defer tt.Close()
	if err := tt.Focus("Release date"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyPageDown)
	if clock.Peek() != initial || !tt.HasExactText("February 2028") {
		t.Fatal("browse must leave the original value intact")
	}
	tt.Key(0, ui.KeyEnter)
	if err := tt.Click("Afternoon"); err != nil {
		t.Fatal(err)
	}
	if got := clock.Peek(); got != time.Date(2028, 2, 29, 14, 30, 37, 25, zone) {
		t.Fatalf("lost civil date or clock precision: %v", got)
	}
	checkInputBindings(t, tt)
}

func TestEditingRangeExternalChangeDiscardsPendingEndpoint(t *testing.T) {
	start := time.Date(2026, 12, 29, 8, 0, 0, 0, time.UTC)
	period := ui.NewSignal(ui.DateRange{Start: start, End: start.AddDate(0, 0, 2)})
	tt := ui.NewTester(func() {
		cal := RangeCalendar(period, "Availability")
		cal.Root.Style(s.Height(40)).Children(func() { ui.Text(cal.Title) })
	}, 320, 80)
	defer tt.Close()
	if err := tt.Focus("Availability"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeySpace)
	next := ui.DateRange{Start: start.AddDate(0, 1, 0), End: start.AddDate(0, 1, 2)}
	period.Set(next)
	tt.Frame()
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEnter)
	if period.Peek() != next {
		t.Fatal("a stale anchor committed the new start")
	}
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyEnter)
	if got := period.Peek(); got.Start != next.Start || got.End != next.Start.AddDate(0, 0, 1) {
		t.Fatalf("unexpected reverse interval: %v", got)
	}
	checkInputBindings(t, tt)
}

func TestEditingColorPreservesHueThroughGray(t *testing.T) {
	color := ui.NewSignal(s.Hex("#808080"))
	tt := ui.NewTester(func() {
		picker := ColorPicker(color, "Fill")
		picker.Root.Children(func() {
			picker.Area().Style(s.Size(100))
			picker.Hue(10).Element.Style(s.Width(110), s.Height(20))
			picker.HexInput().Style(s.Height(32))
		})
	}, 240, 210)
	defer tt.Close()
	hue, ok := tt.AccessByRole(ui.RoleSlider, "Hue")
	if !ok {
		t.Fatal("missing hue slider")
	}
	tt.ClickAt(hue.Bounds.Center())
	if color.Peek() != s.Hex("#808080") {
		t.Fatal("hue changed a gray swatch")
	}
	if err := tt.Focus("Saturation"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyRight)
	if c := color.Peek(); c.R >= c.G || c.G != c.B {
		t.Fatalf("expected cyan after increasing saturation: %v", c)
	}
	color.Set(s.Hex("#11223344"))
	tt.Frame()
	if hex, ok := tt.AccessByRole(ui.RoleTextField, "Hex"); !ok || hex.Value != "#11223344" {
		t.Fatalf("stale hex input: %+v", hex)
	}
	checkInputBindings(t, tt)
}

func TestEditingInputGroupAffixAndActionKeepFocus(t *testing.T) {
	value := ui.NewSignal("studio")
	tt := ui.NewTester(func() {
		group := InputGroup("Address")
		group.Root.Style(s.Height(36)).Children(func() {
			ui.Text("teams/")
			group.Editor(Input(value)).Style(s.Width(100))
			group.Action("Reset", func() { value.Set("home") }).Children(func() { ui.Text("Reset") })
		})
	}, 320, 80)
	defer tt.Close()
	if err := tt.Click("teams/"); err != nil {
		t.Fatal(err)
	}
	if !tt.Focused("Address") {
		t.Fatal("prefix did not focus editor")
	}
	if err := tt.Click("Reset"); err != nil {
		t.Fatal(err)
	}
	if !tt.Focused("Address") || value.Peek() != "home" {
		t.Fatal("reset lost the editor focus or value")
	}
	checkInputBindings(t, tt)
}

func TestEditingInlineCommitFailureKeepsDraft(t *testing.T) {
	name := ui.NewSignal("Draft")
	attempts := 0
	tt := ui.NewTester(func() {
		edit := InlineEdit(name, InlineEditOptions{Label: "Layer", OnCommit: func(string) error {
			attempts++
			if attempts == 1 {
				return errors.New("Name taken")
			}
			return nil
		}})
		ui.Show(edit.Editing, func() {
			edit.Input().Style(s.Height(36))
			ui.Text(edit.Error)
		}, func() { edit.Trigger().Children(func() { ui.Text(edit.Text) }) })
	}, 260, 120)
	defer tt.Close()
	if err := tt.Focus("Layer"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyF2)
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("Hero")
	tt.Key(0, ui.KeyEnter)
	field, ok := tt.AccessByRole(ui.RoleTextField, "Layer")
	if !ok || !field.Invalid || field.Value != "Hero" || name.Peek() != "Draft" || !tt.HasExactText("Name taken") {
		t.Fatalf("lost rejected draft: %+v", field)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if attempts != 2 || name.Peek() != "Hero" || !tt.Focused("Layer") {
		t.Fatalf("commit attempts=%d name=%q", attempts, name.Peek())
	}
	checkInputBindings(t, tt)
}

func TestInlineEditExternalReopenAfterCancel(t *testing.T) {
	phase := ui.NewSignal(InlineIdle)
	value := ui.NewSignal("before")
	tt := ui.NewTester(func() {
		edit := InlineEdit(value, InlineEditOptions{Label: "Name", Phase: phase})
		ui.Show(edit.Editing, func() { edit.Input().AutoFocus() }, func() { edit.Trigger() })
	}, 260, 100)
	defer tt.Close()
	phase.Set(InlineEditing)
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("discard")
	tt.Key(0, ui.KeyEscape)
	if phase.Peek() != InlineIdle {
		t.Fatal("Escape did not cancel editing")
	}
	phase.Set(InlineEditing)
	tt.Frame()
	if n, ok := tt.AccessByRole(ui.RoleTextField, "Name"); !ok || n.Value != "before" {
		t.Fatalf("reopened with draft %q", n.Value)
	}
}

func TestColorWellKeyboardToggle(t *testing.T) {
	tt := ui.NewTesterWith(func() {
		well := ColorWell(ui.NewSignal(s.Hex("#334455")), "Fill")
		well.Attach(func(ui.Element) { ui.Text("Colors") })
	}, 320, 240, ui.TesterOptions{ReduceMotion: true})
	defer tt.Close()
	if err := tt.Focus("Fill"); err != nil {
		t.Fatal(err)
	}
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
		for _, want := range []bool{true, false} {
			tt.Key(0, key)
			if tt.HasExactText("Colors") != want {
				t.Fatalf("key %v, want open %t", key, want)
			}
		}
	}
}

func TestCalendarDisabledDates(t *testing.T) {
	initial := time.Date(2026, 12, 18, 15, 30, 0, 0, time.FixedZone("Taipei", 8*3600))
	disabled := CalendarOptions{DisabledDay: func(d time.Time) bool { return d.Weekday() == time.Saturday || d.Weekday() == time.Sunday }}
	date := ui.NewSignal(initial)
	period := ui.NewSignal(ui.DateRange{})
	var picker DateRangePickerParts
	tt := ui.NewTester(func() {
		cal := Calendar(date, "Publish", disabled)
		cal.Root.Children(func() {
			month := cal.Month(0)
			for i := range 42 {
				month.Cell(i).Button().Style(s.Height(8))
			}
		})
		picker = DateRangePicker(period, "Range", disabled)
	}, 320, 480)
	defer tt.Close()
	if field, ok := tt.AccessByRole(ui.RoleButton, "December 19, 2026"); !ok || !field.Disabled {
		t.Fatal("Saturday is not disabled")
	}
	if err := tt.Focus("Publish"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyRight)
	if date.Peek() != initial {
		t.Fatal("keyboard selected a weekend")
	}
	tt.Key(0, ui.KeyRight)
	if date.Peek() != initial.AddDate(0, 0, 3) {
		t.Fatal("could not navigate past disabled days")
	}
	picker.Choose(ui.DateRange{Start: initial, End: initial.AddDate(0, 0, 1)})
	if !period.Peek().IsZero() {
		t.Fatal("preset accepted a disabled endpoint")
	}
}

func TestCalendarMidnightGap(t *testing.T) {
	loc, err := time.LoadLocation("America/Santiago")
	if err != nil {
		t.Fatal(err)
	}
	start := time.Date(2026, 9, 4, 0, 0, 0, 0, loc)
	day := ui.NewSignal(start)
	period := ui.NewSignal(ui.DateRange{Start: start, End: start})
	opts := CalendarOptions{DisabledDay: func(d time.Time) bool { return d.Day() == 5 }}
	tt := ui.NewTester(func() {
		Calendar(day, "Start", opts).Root.Style(s.Height(40))
		RangeCalendar(period, "Trip", opts).Root.Style(s.Height(40))
	}, 320, 160)
	defer tt.Close()
	for _, label := range []string{"Start", "Trip"} {
		if err := tt.Focus(label); err != nil {
			t.Fatal(err)
		}
		tt.Key(0, ui.KeyEnter)
		tt.Key(0, ui.KeyRight)
		tt.Key(0, ui.KeyRight)
		tt.Key(0, ui.KeyEnter)
	}
	for _, got := range []time.Time{day.Peek(), period.Peek().End} {
		if got.Day() != 6 || got.Hour() != 1 || got.Location() != loc {
			t.Fatalf("unexpected date after DST change: %v", got)
		}
	}
}

func TestCalendarFirstSelectionUsesLocalClock(t *testing.T) {
	loc, err := time.LoadLocation("America/Santiago")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 9, 6, 9, 15, 0, 0, loc)
	day := ui.NewSignal(time.Time{})
	tt := ui.NewTesterWith(func() {
		Calendar(day, "Start").Root.Style(s.Height(40))
	}, 320, 160, ui.TesterOptions{Now: now})
	defer tt.Close()
	if err := tt.Focus("Start"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	if got := day.Peek(); got.Location() != loc || got.Day() != 6 || got.Hour() != 9 || got.Minute() != 15 {
		t.Fatalf("first selection: %v", got)
	}
}
