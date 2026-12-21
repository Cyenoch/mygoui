package uiarc_test

import (
	"math"
	"testing"
	"time"

	kit "github.com/Cyenoch/mygoui/uiarc"
	style "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestDatePickerCommitsOnlyOnChoose(test *testing.T) {
	start := time.Date(2028, time.February, 28, 15, 30, 0, 0, time.FixedZone("UTC+8", 8*3600))
	date := ui.NewSignal(start)
	tester := ui.NewTesterWith(func() {
		kit.DatePicker(date, "Due", style.Width(210))
	}, 420, 440, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)
	if err := tester.Focus("Due"); err != nil {
		test.Fatal(err)
	}
	tester.Key(0, ui.KeyDown)
	tester.Key(0, ui.KeyRight)
	if date.Peek() != start {
		test.Fatal("browsing committed a date")
	}
	tester.Key(0, ui.KeyEnter)
	button, found := tester.AccessByRole(ui.RolePopUpButton, "Due")
	if !found || button.Bounds.W != 210 || !button.Focused || date.Peek() != start.AddDate(0, 0, 1) {
		test.Fatalf("unexpected date %v or trigger %+v", date.Peek(), button)
	}
}

func TestCalendarAndTimeShareLocalDate(test *testing.T) {
	start := time.Date(2026, time.March, 31, 9, 15, 0, 0, time.UTC)
	date := ui.NewSignal(start)
	tester := ui.NewTesterWith(func() {
		ui.Column().Children(func() {
			kit.Calendar(date, "Day")
			kit.TimePicker(date, "Alarm")
		})
	}, 400, 460, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)
	if err := tester.Focus("Day"); err != nil {
		test.Fatal(err)
	}
	tester.Key(0, ui.KeyRight)
	minutes, found := tester.AccessByRole(ui.RoleStepper, "Alarm minutes")
	if !found {
		test.Fatal("missing accessible minute segment")
	}
	tester.ClickAt(minutes.Bounds.Center())
	tester.Key(0, ui.KeyUp)
	if date.Peek() != start.AddDate(0, 0, 1).Add(time.Minute) {
		test.Fatalf("unexpected date and time: %v", date.Peek())
	}
}

func TestDateRangeDismissesDraftBeforeClosing(test *testing.T) {
	period := ui.NewSignal(ui.DateRange{})
	tester := ui.NewTesterWith(func() {
		kit.DateRangePicker(period, "Period")
	}, 720, 480, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)
	if err := tester.Click("Period"); err != nil {
		test.Fatal(err)
	}
	tester.Key(0, ui.KeyEnter)
	tester.Key(0, ui.KeyRight)
	tester.Key(0, ui.KeyEscape)
	if tester.Focused("Period") || !period.Peek().IsZero() {
		test.Fatal("first Escape must only abandon the range")
	}
	tester.Key(0, ui.KeyEscape)
	if !tester.Focused("Period") {
		test.Fatal("second Escape did not return focus")
	}
}

func TestRangeCalendarOrdersEndpoints(test *testing.T) {
	period := ui.NewSignal(ui.DateRange{})
	months := ui.NewSignal(2)
	var chosen ui.DateRange
	tester := ui.NewTesterWith(func() {
		calendar := kit.RangeCalendar(period, "Stay").OnChoose(func(value ui.DateRange) { chosen = value })
		ui.Watch(months.Get, func(count, _ int) { calendar.Months(count) })
	}, 720, 460, ui.TesterOptions{})
	checkRetained(test, tester)
	if err := tester.Focus("Stay"); err != nil {
		test.Fatal(err)
	}
	tester.Key(0, ui.KeyEnter)
	tester.Key(0, ui.KeyLeft)
	tester.Key(0, ui.KeyEnter)
	if chosen != period.Peek() || chosen.Start.AddDate(0, 0, 1) != chosen.End {
		test.Fatalf("range %v, callback %v", period.Peek(), chosen)
	}
}

func TestRangeCalendarReverseHoverAcrossMonths(t *testing.T) {
	jan := time.Date(2026, time.January, 30, 0, 0, 0, 0, time.Local)
	period := ui.NewSignal(ui.DateRange{Start: jan.AddDate(0, 0, -2)})
	tester := ui.NewTesterWith(func() {
		kit.RangeCalendar(period, "Stay").Months(2)
	}, 720, 460, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	if err := tester.Click("February 2, 2026"); err != nil {
		t.Fatal(err)
	}
	start, ok := tester.Find("January 30, 2026")
	if !ok {
		t.Fatal("missing January endpoint")
	}
	tester.MoveTo(start.Center())
	if day, found := tester.AccessByRole(ui.RoleButton, "January 30, 2026"); !found || !day.Checked || !period.Peek().End.IsZero() {
		t.Fatal("hover should preview the reverse range without committing it")
	}
	tester.ClickAt(start.Center())
	if got := period.Peek(); !got.Start.Equal(jan) || !got.End.Equal(jan.AddDate(0, 0, 3)) {
		t.Fatalf("unexpected cross-month range %v", got)
	}
}

func TestColorPickerUpdatesWellWithAlpha(test *testing.T) {
	tint := ui.NewSignal(style.Hex("#7747ff"))
	tester := ui.NewTesterWith(func() {
		ui.Column().Children(func() {
			kit.ColorPicker(tint, "Tint")
			kit.ColorWell(tint, "Preview")
		})
	}, 420, 520, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)
	if err := tester.Focus("Hex"); err != nil {
		test.Fatal(err)
	}
	tester.Key(ui.Cmd, ui.KeyA)
	tester.Type("#00ff0080")
	well, found := tester.AccessByRole(ui.RoleColorWell, "Preview")
	if !found || well.Value != "#00ff0080" || tint.Peek() != style.Hex("#00ff0080") {
		test.Fatalf("unexpected color well: %+v", well)
	}
}

func TestCalendarTodayButtonAndColorPickerSwatches(test *testing.T) {
	date := ui.NewSignal(time.Date(2025, time.June, 10, 0, 0, 0, 0, time.UTC))
	tint := ui.NewSignal(style.Hex("#7747ff"))
	now := time.Date(2026, time.December, 14, 9, 0, 0, 0, time.UTC)
	tester := ui.NewTesterWith(func() {
		ui.Column().Style(style.Gap(12), style.Padding(12)).Children(func() {
			kit.Calendar(date, "Event date")
			kit.ColorPicker(tint, "Accent color")
		})
	}, 420, 720, ui.TesterOptions{ReduceMotion: true, Now: now})
	checkRetained(test, tester)

	if err := tester.Click("Today"); err != nil {
		test.Fatal(err)
	}
	if date.Peek().Year() != 2026 || date.Peek().Month() != time.December || date.Peek().Day() != 14 {
		test.Fatalf("Today button jumped to %v, want 2026-12-14", date.Peek())
	}
	if err := tester.Click("Green"); err != nil {
		test.Fatal(err)
	}
	if tint.Peek() != style.Hex("#22c55e") {
		test.Fatalf("clicking Green swatch gave %v", tint.Peek())
	}
}

func TestCalendarBrowseTodayMovesCursorWithoutCommit(test *testing.T) {
	start := time.Date(2025, time.June, 10, 0, 0, 0, 0, time.UTC)
	date := ui.NewSignal(start)
	now := time.Date(2026, time.December, 14, 9, 0, 0, 0, time.UTC)
	tester := ui.NewTesterWith(func() {
		kit.Calendar(date, "Browse date").Browse()
	}, 360, 420, ui.TesterOptions{ReduceMotion: true, Now: now})
	checkRetained(test, tester)

	if err := tester.Click("Today"); err != nil {
		test.Fatal(err)
	}
	if date.Peek() != start {
		test.Fatalf("Browse calendar committed on Today click: got %v, want %v", date.Peek(), start)
	}
	if !tester.HasText("December 2026") {
		test.Fatalf("Today in Browse mode did not navigate month: %v", tester.Texts())
	}
	tester.Key(0, ui.KeyEnter)
	if date.Peek().Year() != 2026 || date.Peek().Month() != time.December || date.Peek().Day() != 14 {
		test.Fatalf("Enter after Today in Browse mode gave %v, want 2026-12-14", date.Peek())
	}
}

func TestDatePickerSingleTodayAndTransparentBlackHex(test *testing.T) {
	date := ui.NewSignal(time.Date(2026, time.December, 10, 0, 0, 0, 0, time.UTC))
	tint := ui.NewSignal(style.Hex("#ef4444"))
	tester := ui.NewTesterWith(func() {
		ui.Column().Style(style.Gap(12), style.Padding(12)).Children(func() {
			kit.DatePicker(date, "Due")
			kit.ColorPicker(tint, "Color")
		})
	}, 420, 760, ui.TesterOptions{ReduceMotion: true, Now: time.Date(2026, time.December, 14, 9, 0, 0, 0, time.UTC)})
	checkRetained(test, tester)

	if err := tester.Click("Due"); err != nil {
		test.Fatal(err)
	}
	todayCount := 0
	for _, txt := range tester.Texts() {
		if txt == "Today" {
			todayCount++
		}
	}
	if todayCount != 1 {
		test.Fatalf("expected exactly 1 Today button in DatePicker, found %d (%v)", todayCount, tester.Texts())
	}

	tint.Set(style.RGBA(0, 0, 0, 0))
	tester.Frame()
	if !tester.HasExactText("#00000000") {
		hexField, _ := tester.AccessByRole(ui.RoleTextField, "Hex")
		if hexField.Value != "#00000000" {
			test.Fatalf("transparent black did not sync HEX text: texts=%v field=%+v", tester.Texts(), hexField)
		}
	}
}

func TestDarkModeBlackSwatchHasVisibleRim(test *testing.T) {
	dark := ui.NewSignal(kit.Palette(true, kit.Blue).Theme())
	tint := ui.NewSignal(style.Hex("#ef4444"))
	tester := ui.NewTesterWith(func() {
		kit.ThemeScope(dark, func() {
			kit.ColorPicker(tint, "Dark swatches")
		})
	}, 340, 440, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)

	rect, ok := tester.Find("Black")
	if !ok {
		test.Fatal("missing Black swatch")
	}
	img := tester.Image()
	brightRim := false
	for y := int(rect.Y); y < int(rect.Y+rect.H); y++ {
		for x := int(rect.X); x < int(rect.X+rect.W); x++ {
			c := img.RGBAAt(x, y)
			if c.R >= 36 && c.G >= 36 && c.B >= 38 {
				brightRim = true
				break
			}
		}
	}
	if !brightRim {
		test.Fatal("expected dark-mode Black swatch #18181b to render a visible light rim")
	}
}

func TestCalendarFitsNarrowSidebarWithoutClipping(t *testing.T) {
	start := time.Date(2026, time.October, 6, 0, 0, 0, 0, time.UTC)
	weekdays := []string{"Su", "Mo", "Tu", "We", "Th", "Fr", "Sa"}
	for _, sidebarW := range []float32{228, 248, 260, 280, 300, 360, 800} {
		date := ui.NewSignal(start)
		tester := ui.NewTesterWith(func() {
			ui.Column().Label("Sidebar host").
				Style(style.Width(sidebarW), style.Padding(10), style.Overflow(style.Clip)).
				Children(func() {
					kit.Calendar(date, "Sidebar calendar")
				})
		}, 900, 520, ui.TesterOptions{ReduceMotion: true, Now: start})
		checkRetained(t, tester)
		tester.Frame()

		hostRect, okH := tester.Find("Sidebar host")
		calNode, okC := tester.AccessByRole(ui.RoleTable, "Sidebar calendar")
		if !okH || !okC {
			t.Fatalf("width %.0f: missing host=%v or calendar=%v", sidebarW, okH, okC)
		}
		if calNode.Bounds.X+calNode.Bounds.W > hostRect.X+hostRect.W+0.5 {
			t.Fatalf("width %.0f: calendar %+v overflows host %+v", sidebarW, calNode.Bounds, hostRect)
		}
		if sidebarW >= 360 && (calNode.Bounds.W < 299 || calNode.Bounds.W > 301) {
			t.Fatalf("width %.0f: expected full ~300px calendar card, got %+v", sidebarW, calNode.Bounds)
		}
		for _, label := range []string{"October 2026", "Previous month", "Today", "Next month"} {
			r, ok := tester.Find(label)
			if !ok {
				t.Fatalf("width %.0f: missing header item %q (texts=%v)", sidebarW, label, tester.Texts())
			}
			if r.X < calNode.Bounds.X-0.5 || r.X+r.W > calNode.Bounds.X+calNode.Bounds.W+0.5 {
				t.Fatalf("width %.0f: header item %q %+v clipped by calendar %+v", sidebarW, label, r, calNode.Bounds)
			}
		}
		var prevDayRight float32 = -1
		for _, wd := range weekdays {
			colNode, ok := tester.AccessByRole(ui.RoleColumnHeader, wd)
			if !ok {
				t.Fatalf("width %.0f: missing weekday header %q", sidebarW, wd)
			}
			if colNode.Bounds.W <= 0 || colNode.Bounds.X+colNode.Bounds.W > calNode.Bounds.X+calNode.Bounds.W+0.5 {
				t.Fatalf("width %.0f: weekday %q %+v overflows calendar %+v", sidebarW, wd, colNode.Bounds, calNode.Bounds)
			}
			if prevDayRight >= 0 && colNode.Bounds.X < prevDayRight-0.5 {
				t.Fatalf("width %.0f: weekday %q %+v overlaps previous column right %.1f", sidebarW, wd, colNode.Bounds, prevDayRight)
			}
			prevDayRight = colNode.Bounds.X + colNode.Bounds.W
		}
		for _, dayName := range []string{"October 1, 2026", "October 3, 2026", "October 10, 2026", "October 31, 2026"} {
			btn, ok := tester.AccessByRole(ui.RoleButton, dayName)
			if !ok {
				t.Fatalf("width %.0f: missing day %q", sidebarW, dayName)
			}
			if btn.Bounds.W <= 0 || btn.Bounds.X+btn.Bounds.W > calNode.Bounds.X+calNode.Bounds.W+0.5 {
				t.Fatalf("width %.0f: day %q %+v overflows calendar %+v", sidebarW, dayName, btn.Bounds, calNode.Bounds)
			}
			if sidebarW >= 360 && (btn.Bounds.W < 35 || btn.Bounds.W > 36.5 || math.Abs(float64(btn.Bounds.W-btn.Bounds.H)) > 0.5) {
				t.Fatalf("width %.0f: expected ~36px circular disc for %q, got %+v", sidebarW, dayName, btn.Bounds)
			}
		}
	}
}

func TestCalendarZeroMonthShiftAndMultiMonthPopups(t *testing.T) {
	// 1. Standalone Calendar across May / October / September at 360px and 800px: zero layout shift, single-row header.
	for _, hostW := range []float32{360, 800} {
		date := ui.NewSignal(time.Date(2026, time.May, 14, 0, 0, 0, 0, time.UTC))
		tester := ui.NewTesterWith(func() {
			ui.Column().Style(style.Width(hostW)).Children(func() {
				kit.Calendar(date, "Month shift check")
			})
		}, 900, 520, ui.TesterOptions{ReduceMotion: true, Now: time.Date(2026, time.May, 14, 0, 0, 0, 0, time.UTC)})
		checkRetained(t, tester)
		tester.Frame()

		var baseRect ui.Rect
		for _, tc := range []struct {
			d     time.Time
			title string
		}{
			{time.Date(2026, time.May, 14, 0, 0, 0, 0, time.UTC), "May 2026"},
			{time.Date(2026, time.October, 14, 0, 0, 0, 0, time.UTC), "October 2026"},
			{time.Date(2026, time.September, 14, 0, 0, 0, 0, time.UTC), "September 2026"},
		} {
			date.Set(tc.d)
			tester.Frame()
			calNode, okC := tester.AccessByRole(ui.RoleTable, "Month shift check")
			titleR, okT := tester.Find(tc.title)
			prevR, okP := tester.Find("Previous month")
			todayR, okTd := tester.Find("Today")
			nextR, okN := tester.Find("Next month")
			if !okC || !okT || !okP || !okTd || !okN {
				t.Fatalf("host %.0f (%s): missing node cal=%v title=%v prev=%v today=%v next=%v", hostW, tc.title, okC, okT, okP, okTd, okN)
			}
			if calNode.Bounds.W < 299 || calNode.Bounds.W > 301 {
				t.Fatalf("host %.0f (%s): expected ~300px card, got %+v", hostW, tc.title, calNode.Bounds)
			}
			if baseRect.W == 0 {
				baseRect = calNode.Bounds
			} else if math.Abs(float64(calNode.Bounds.W-baseRect.W)) > 0.5 || math.Abs(float64(calNode.Bounds.H-baseRect.H)) > 0.5 {
				t.Fatalf("host %.0f (%s): layout shift across months: got %+v want %+v", hostW, tc.title, calNode.Bounds, baseRect)
			}
			if math.Abs(float64(titleR.Center().Y-todayR.Center().Y)) > 2 ||
				titleR.X+titleR.W > prevR.X+0.5 || prevR.X+prevR.W > todayR.X+0.5 || todayR.X+todayR.W > nextR.X+0.5 ||
				nextR.X+nextR.W > calNode.Bounds.X+calNode.Bounds.W-15 {
				t.Fatalf("host %.0f (%s): header wrapped or clipped: title=%+v prev=%+v today=%+v next=%+v cal=%+v",
					hostW, tc.title, titleR, prevR, todayR, nextR, calNode.Bounds)
			}
		}
	}

	// 2. RangeCalendar().Months(2) keeps ~586px width and ~36px discs.
	period := ui.NewSignal(ui.DateRange{
		Start: time.Date(2026, time.October, 6, 0, 0, 0, 0, time.UTC),
		End:   time.Date(2026, time.November, 12, 0, 0, 0, 0, time.UTC),
	})
	rcTester := ui.NewTesterWith(func() {
		kit.RangeCalendar(period, "Two-month range").Months(2)
	}, 720, 460, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, rcTester)
	rcTester.Frame()
	rcNode, okRC := rcTester.AccessByRole(ui.RoleGroup, "Two-month range")
	if !okRC || rcNode.Bounds.W < 584 || rcNode.Bounds.W > 588 {
		t.Fatalf("RangeCalendar.Months(2) expected ~586px width, got ok=%v bounds=%+v", okRC, rcNode.Bounds)
	}
	colHeaderCount := 0
	for _, info := range rcTester.AccessAll() {
		if info.Role == ui.RoleColumnHeader {
			colHeaderCount++
			if info.Bounds.W < 37 || info.Bounds.X+info.Bounds.W > rcNode.Bounds.X+rcNode.Bounds.W-15 {
				t.Fatalf("RangeCalendar.Months(2) weekday header %q %+v squished/clipped in %+v", info.Name, info.Bounds, rcNode.Bounds)
			}
		}
	}
	if colHeaderCount != 14 {
		t.Fatalf("RangeCalendar.Months(2) expected 14 weekday headers, got %d", colHeaderCount)
	}
	for _, dayName := range []string{"October 15, 2026", "November 15, 2026"} {
		btn, ok := rcTester.AccessByRole(ui.RoleButton, dayName)
		if !ok || btn.Bounds.W < 35 || math.Abs(float64(btn.Bounds.W-btn.Bounds.H)) > 0.5 {
			t.Fatalf("RangeCalendar.Months(2) day %q expected ~36px disc, got ok=%v bounds=%+v", dayName, ok, btn.Bounds)
		}
	}

	// 3. DatePicker popup preserves full ~36px day discs (never crushed to 19px).
	dpDate := ui.NewSignal(time.Date(2026, time.October, 6, 0, 0, 0, 0, time.UTC))
	dpTester := ui.NewTesterWith(func() {
		kit.DatePicker(dpDate, "Due")
	}, 420, 440, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, dpTester)
	if err := dpTester.Click("Due"); err != nil {
		t.Fatal(err)
	}
	dpCal, okDPC := dpTester.AccessByRole(ui.RoleTable, "October 2026")
	if !okDPC || dpCal.Bounds.W < 265 || dpCal.Bounds.W > 267 {
		t.Fatalf("DatePicker calendar expected ~266px bare width, got ok=%v bounds=%+v", okDPC, dpCal.Bounds)
	}
	if btn, ok := dpTester.AccessByRole(ui.RoleButton, "October 15, 2026"); !ok || btn.Bounds.W < 35 || math.Abs(float64(btn.Bounds.W-btn.Bounds.H)) > 0.5 {
		t.Fatalf("DatePicker day 15 expected ~36px disc, got ok=%v bounds=%+v", ok, btn.Bounds)
	}

	// 4. DateRangePicker popup preserves full 2-month ~552px width and ~36px day discs.
	drPeriod := ui.NewSignal(ui.DateRange{
		Start: time.Date(2026, time.October, 6, 0, 0, 0, 0, time.UTC),
		End:   time.Date(2026, time.October, 15, 0, 0, 0, 0, time.UTC),
	})
	drTester := ui.NewTesterWith(func() {
		kit.DateRangePicker(drPeriod, "Period")
	}, 820, 500, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, drTester)
	if err := drTester.Click("Period"); err != nil {
		t.Fatal(err)
	}
	var drGroup ui.AccessInfo
	for _, info := range drTester.AccessAll() {
		if info.Role == ui.RoleGroup && info.Bounds.W >= 500 {
			drGroup = info
			break
		}
	}
	if drGroup.Bounds.W < 550 || drGroup.Bounds.W > 554 {
		t.Fatalf("DateRangePicker calendar expected ~552px width, got %+v", drGroup.Bounds)
	}
	for _, dayName := range []string{"October 15, 2026", "November 15, 2026"} {
		btn, ok := drTester.AccessByRole(ui.RoleButton, dayName)
		if !ok || btn.Bounds.W < 35 || math.Abs(float64(btn.Bounds.W-btn.Bounds.H)) > 0.5 {
			t.Fatalf("DateRangePicker day %q expected ~36px disc, got ok=%v bounds=%+v", dayName, ok, btn.Bounds)
		}
	}
}

func BenchmarkRetainedColorWell(bench *testing.B) {
	colors := [...]style.Color{style.Hex("#7747ff"), style.Hex("#0562ef")}
	tint := ui.NewSignal(colors[0])
	tester := ui.NewTesterWith(func() { kit.ColorWell(tint, "Tint") }, 160, 80, ui.TesterOptions{ReduceMotion: true})
	bench.Cleanup(tester.Close)
	bench.ReportAllocs()
	index := 0
	for bench.Loop() {
		index = 1 - index
		tint.Set(colors[index])
		tester.Frame()
	}
}
