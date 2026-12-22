package uiarc_test

import (
	"fmt"
	"image/color"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/Cyenoch/mygoui/internal/gallery"
	kit "github.com/Cyenoch/mygoui/uiarc"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestGalleryRegisteredPageCount(t *testing.T) {
	pages := gallery.Pages()
	if len(pages) != 121 {
		t.Fatalf("expected 121 registered Gallery pages, got %d", len(pages))
	}
	required := []string{
		"ChatThread", "CommentThread", "NotificationCenter", "Carousel",
		"ImageCompare", "ExpandableCard", "AnimatedCounter", "TextShimmer",
		"TextReveal", "TextMorph", "SlotText",
		"LineChart", "BarChart", "DonutChart", "Sparkline", "Gauge", "ActivityHeatmap",
	}
	for _, id := range required {
		if !slices.Contains(pages, id) {
			t.Fatalf("missing page %q in Gallery registry", id)
		}
	}
}

func TestLineChartLegendToggleAndHoverSelect(t *testing.T) {
	pts := []kit.LinePoint{
		{Label: "Day 1", AxisLabel: "D1", Values: map[string]float64{"a": 100, "b": 40}},
		{Label: "Day 2", AxisLabel: "D2", Values: map[string]float64{"a": 180, "b": 90}},
		{Label: "Day 3", AxisLabel: "D3", Values: map[string]float64{"a": 240, "b": 120}},
	}
	hovered := -1
	tester := ui.NewTesterWith(func() {
		ui.Box().BaseStyle(s.Padding(16), s.Width(540)).Children(func() {
			kit.LineChart(pts, []kit.LineSeries{
				{Key: "a", Label: "Primary"},
				{Key: "b", Label: "Baseline", Dashed: true},
			}, kit.LineChartOptions{
				Title:   "Throughput",
				Unit:    "req",
				Height:  200,
				OnHover: func(idx int) { hovered = idx },
			})
		})
	}, 580, 340, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	tester.Frame()

	if !tester.HasText("Throughput") || !tester.HasText("Primary") || !tester.HasText("Baseline") {
		t.Fatalf("missing LineChart title or legend: %v", tester.Texts())
	}

	// Toggle legend item off and verify canvas still paints cleanly.
	if err := tester.Click("Toggle Baseline"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()

	// Scrub via keyboard on chart.Select plot area.
	if err := tester.Click("Throughput"); err != nil {
		t.Fatal(err)
	}
	tester.Key(0, ui.KeyHome)
	tester.Frame()
	if hovered != 0 {
		t.Fatalf("expected KeyHome to select index 0, got %d", hovered)
	}
	tester.Key(0, ui.KeyRight)
	tester.Frame()
	if hovered != 1 || !tester.HasText("Day 2") {
		t.Fatalf("expected KeyRight to select index 1 (Day 2), hovered=%d texts=%v", hovered, tester.Texts())
	}
}

func TestBarChartGroupedStackedAndAverage(t *testing.T) {
	hovered := -1
	tester := ui.NewTesterWith(func() {
		ui.Column().BaseStyle(s.Padding(16), s.Width(540), s.Gap(16)).Children(func() {
			kit.BarChart([]kit.BarDatum{
				{Label: "Mon", Value: 40},
				{Label: "Tue", Value: 85},
				{Label: "Wed", Value: 60},
			}, kit.BarChartOptions{
				Title:       "Focus",
				ShowAverage: true,
				Height:      160,
				OnHover:     func(idx int) { hovered = idx },
			})
			kit.BarChart([]kit.BarDatum{
				{Label: "Q1", Values: map[string]float64{"cpu": 200, "mem": 120}},
				{Label: "Q2", Values: map[string]float64{"cpu": 260, "mem": 150}},
			}, kit.BarChartOptions{
				Title:   "Stacked Spend",
				Stacked: true,
				Series: []kit.BarSeries{
					{Key: "cpu", Label: "Compute"},
					{Key: "mem", Label: "Memory"},
				},
				Height: 160,
			})
		})
	}, 580, 560, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	tester.Frame()

	if !tester.HasText("Focus") || !tester.HasText("Stacked Spend") {
		t.Fatalf("missing BarChart headings: %v", tester.Texts())
	}

	if err := tester.Click("Focus"); err != nil {
		t.Fatal(err)
	}
	tester.Key(0, ui.KeyEnd)
	tester.Frame()
	if hovered != 2 || !tester.HasText("Wed: 60") {
		t.Fatalf("expected BarChart KeyEnd readout 'Wed: 60', hovered=%d texts=%v", hovered, tester.Texts())
	}
}

func TestDonutChartCenterReadoutAndLegendToggle(t *testing.T) {
	tester := ui.NewTesterWith(func() {
		ui.Box().BaseStyle(s.Padding(16), s.Width(520)).Children(func() {
			kit.DonutChart([]kit.DonutSlice{
				{Key: "a", Label: "Direct", Value: 300},
				{Key: "b", Label: "Search", Value: 200},
			}, kit.DonutChartOptions{
				Title:      "Sources",
				TotalLabel: "Visits",
			})
		})
	}, 560, 320, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	tester.Frame()

	if !tester.HasExactText("500") || !tester.HasText("60%") {
		t.Fatalf("expected total 500 and share 60%%, got %v", tester.Texts())
	}

	if err := tester.Click("Search"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if !tester.HasExactText("300") {
		t.Fatalf("expected total to update to 300 after toggling Search off, got %v", tester.Texts())
	}
}

func TestSparklineAndGaugeThresholdsWithReduceMotion(t *testing.T) {
	for _, reduceMotion := range []bool{false, true} {
		val := ui.NewSignal(42.0)
		tester := ui.NewTesterWith(func() {
			ui.Row().BaseStyle(s.Padding(16), s.Gap(20)).Children(func() {
				kit.Sparkline([]float64{10, 22, 18, 35, 48}, kit.SparklineOptions{
					Label:       "Latency",
					Tone:        kit.BadgeSuccess,
					Area:        true,
					Interactive: true,
					Labels:      []string{"T1", "T2", "T3", "T4", "T5"},
				})
				kit.Gauge(val, kit.GaugeOptions{
					Label: "CPU",
					Thresholds: []kit.GaugeThreshold{
						{From: 0, Tone: kit.SuccessTone, Label: "Healthy"},
						{From: 75, Tone: kit.WarningTone, Label: "Elevated"},
						{From: 90, Tone: kit.ErrorTone, Label: "Critical"},
					},
				})
			})
		}, 480, 260, ui.TesterOptions{ReduceMotion: reduceMotion})
		checkRetained(t, tester)
		tester.Frame()

		if !tester.HasText("Healthy") || !tester.HasExactText("42") {
			t.Fatalf("expected Healthy gauge at 42, got %v", tester.Texts())
		}

		val.Set(94)
		if reduceMotion {
			tester.Frame()
			if !tester.HasText("Critical") || !tester.HasExactText("94") {
				t.Fatalf("ReduceMotion=true should snap Gauge to 94/Critical, got %v", tester.Texts())
			}
		} else {
			tester.Advance(900 * time.Millisecond)
			if !tester.HasText("Critical") || !tester.HasExactText("94") {
				t.Fatalf("expected Gauge to settle at 94/Critical, got %v", tester.Texts())
			}
		}

		if err := tester.Click("Latency"); err != nil {
			t.Fatal(err)
		}
		tester.Key(0, ui.KeyHome)
		tester.Frame()
	}
}

func TestActivityHeatmapSelectionAndLegendLevels(t *testing.T) {
	days := []kit.ActivityDay{
		{Date: "2025-05-01", Count: 0},
		{Date: "2025-05-02", Count: 3},
		{Date: "2025-05-03", Count: 8},
		{Date: "2025-05-04", Count: 12},
	}
	selected := ui.NewSignal("")
	tester := ui.NewTesterWith(func() {
		ui.Box().BaseStyle(s.Padding(16), s.Width(540)).Children(func() {
			kit.ActivityHeatmap(days, kit.ActivityHeatmapOptions{
				Title:    "Commits",
				Period:   "May 2025",
				Unit:     "commit",
				Selected: selected,
			})
		})
	}, 580, 320, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	tester.Frame()

	if !tester.HasExactText("23") || !tester.HasText("commits in May 2025") {
		t.Fatalf("expected 23 commits summary, got %v", tester.Texts())
	}

	// Click legend swatch level 4 and verify caption shows count of days at that tier.
	if err := tester.Click("Activity level 4"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if !tester.HasText("1 day with") {
		t.Fatalf("expected legend level 4 caption '1 day with ...', got %v", tester.Texts())
	}

	// Keyboard navigate heatmap grid and select a cell.
	if err := tester.Click("23 commits in May 2025"); err != nil {
		t.Fatal(err)
	}
	tester.Key(0, ui.KeyLeft)
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	if selected.Peek() == "" {
		t.Fatal("expected Enter on ActivityHeatmap grid to select a date")
	}
}

func TestActivityHeatmapMatchesLegendAcrossThemes(t *testing.T) {
	var days []kit.ActivityDay
	for i := range 5 {
		days = append(days, kit.ActivityDay{Date: fmt.Sprintf("2025-05-%02d", 4+i), Count: i})
	}
	theme := ui.NewSignal(kit.Palette(false, kit.Blue).Theme())
	tester := ui.NewTesterWith(func() {
		kit.ThemeScope(theme, func() { kit.ActivityHeatmap(days, kit.ActivityHeatmapOptions{}) })
	}, 540, 320, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	for _, dark := range []bool{false, true} {
		theme.Set(kit.Palette(dark, kit.Blue).Theme())
		tester.Advance(time.Second)
		grid, ok := tester.AccessByRole(ui.RoleGrid, "")
		if !ok {
			t.Fatal("missing grid")
		}
		img := tester.Image()
		for level := range 5 {
			swatch, found := tester.Find(fmt.Sprintf("Activity level %d", level))
			if !found {
				t.Fatalf("missing swatch %d", level)
			}
			got := img.RGBAAt(int(grid.Bounds.X)+6, int(grid.Bounds.Y)+6+15*level)
			want := img.RGBAAt(int(swatch.Center().X), int(swatch.Center().Y))
			if got != want {
				t.Fatalf("dark=%v level=%d cell=%v legend=%v", dark, level, got, want)
			}
		}
	}
}

func TestChartsBoundaryAndNaNInfResilience(t *testing.T) {
	// Test dynamic NaN/±Inf recovery on Gauge without panicking or emitting IntMin%.
	gaugeSig := ui.NewSignal(math.NaN())
	tester := ui.NewTesterWith(func() {
		ui.Column().BaseStyle(s.Padding(12), s.Width(520), s.Gap(12)).Children(func() {
			kit.Gauge(gaugeSig, kit.GaugeOptions{Label: "NaN Gauge"})
			kit.Gauge(math.NaN(), kit.GaugeOptions{Label: "Static NaN Gauge"})
			kit.Gauge(50.0, kit.GaugeOptions{Label: "Tiny Zero", Size: 6, Stroke: 12})

			// Empty datasets
			kit.LineChart(nil, nil, kit.LineChartOptions{Title: "Empty Line"})
			kit.BarChart(nil, kit.BarChartOptions{Title: "Empty Bar"})
			kit.DonutChart(nil, kit.DonutChartOptions{Title: "Empty Donut"})
			kit.Sparkline(nil, kit.SparklineOptions{Label: "Empty Spark"})

			// Single-point, zero, all-negative, ±Inf, NaN, and extreme float datasets
			kit.LineChart([]kit.LinePoint{
				{Label: "Only", Values: map[string]float64{"a": 42}},
			}, []kit.LineSeries{{Key: "a", Label: "Single"}}, kit.LineChartOptions{Height: 80})

			kit.LineChart([]kit.LinePoint{
				{Label: "A", Values: map[string]float64{"v": math.Inf(1)}},
				{Label: "B", Values: map[string]float64{"v": math.NaN()}},
				{Label: "C", Values: map[string]float64{"v": -1e308}},
				{Label: "D", Values: map[string]float64{"v": 1e308}},
			}, []kit.LineSeries{{Key: "v", Label: "Extreme"}}, kit.LineChartOptions{Height: 80})

			kit.BarChart([]kit.BarDatum{
				{Label: "N1", Values: map[string]float64{"v": -80}},
				{Label: "N2", Values: map[string]float64{"v": -30}},
				{Label: "Bad", Values: map[string]float64{"v": math.Inf(-1)}},
			}, kit.BarChartOptions{
				Series:      []kit.BarSeries{{Key: "v", Label: "Loss"}},
				ShowAverage: true,
				Height:      80,
			})

			kit.DonutChart([]kit.DonutSlice{
				{Key: "inf", Label: "Infinite", Value: math.Inf(1)},
				{Key: "ok", Label: "Finite", Value: 25},
			}, kit.DonutChartOptions{Size: 20, Thickness: 24})

			kit.Sparkline([]float64{math.Inf(-1), 0, math.NaN(), 0}, kit.SparklineOptions{Area: true, Interactive: true})

			// Zero-size container Draw guard
			ui.Box().BaseStyle(s.Width(0), s.Height(0), s.Overflow(s.Clip)).Children(func() {
				kit.Sparkline([]float64{1, 2, 3}, kit.SparklineOptions{})
				kit.Gauge(50.0, kit.GaugeOptions{})
			})
		})
	}, 580, 1850, ui.TesterOptions{ReduceMotion: false})
	checkRetained(t, tester)
	tester.Advance(100 * time.Millisecond)

	if tester.HasText("-9223372036854775808") {
		t.Fatalf("Gauge rendered Int64 min on NaN: %v", tester.Texts())
	}

	gaugeSig.Set(75)
	tester.Advance(600 * time.Millisecond)
	if !tester.HasExactText("75") {
		t.Fatalf("expected reactive Gauge to recover from NaN to 75, got %v", tester.Texts())
	}

	// Low-count ActivityHeatmap must not print degenerate "2–2 commits" tiers.
	heatTester := ui.NewTesterWith(func() {
		ui.Box().BaseStyle(s.Padding(12), s.Width(520)).Children(func() {
			kit.ActivityHeatmap([]kit.ActivityDay{
				{Date: "2025-05-01", Count: 1},
				{Date: "2025-05-02", Count: 2},
			}, kit.ActivityHeatmapOptions{Unit: "commit"})
		})
	}, 560, 320, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, heatTester)
	heatTester.Frame()
	if err := heatTester.Click("Activity level 2"); err != nil {
		t.Fatal(err)
	}
	heatTester.Frame()
	if heatTester.HasText("2–2") || heatTester.HasText("3–3") {
		t.Fatalf("unexpected equal-bound range in ActivityHeatmap legend: %v", heatTester.Texts())
	}
}

func TestChartsZeroLayoutShiftOnHover(t *testing.T) {
	lineSub := "Hourly request throughput across edge nodes and regional POPs"
	barSub := "Weekly compute and memory allocation across clusters"
	pts := []kit.LinePoint{
		{Label: "08:00", Values: map[string]float64{"a": 120, "b": 45}},
		{Label: "12:00", Values: map[string]float64{"a": 260, "b": 110}},
		{Label: "16:00", Values: map[string]float64{"a": 195, "b": 85}},
	}
	bars := []kit.BarDatum{
		{Label: "Mon", Values: map[string]float64{"cpu": 140, "mem": 80}},
		{Label: "Tue", Values: map[string]float64{"cpu": 210, "mem": 120}},
	}
	heatDays := []kit.ActivityDay{
		{Date: "2025-05-01", Count: 1},
		{Date: "2025-05-02", Count: 5},
		{Date: "2025-05-03", Count: 11},
	}

	tester := ui.NewTesterWith(func() {
		ui.Column().BaseStyle(s.Padding(12), s.Width(360), s.Gap(12)).Children(func() {
			kit.LineChart(pts, []kit.LineSeries{
				{Key: "a", Label: "Primary"},
				{Key: "b", Label: "Baseline"},
			}, kit.LineChartOptions{
				Title:    "Throughput",
				Subtitle: lineSub,
				Unit:     "req",
				Height:   140,
			})
			kit.BarChart(bars, kit.BarChartOptions{
				Title:    "Cluster Load",
				Subtitle: barSub,
				Series: []kit.BarSeries{
					{Key: "cpu", Label: "Compute"},
					{Key: "mem", Label: "Memory"},
				},
				Height: 130,
			})
			kit.ActivityHeatmap(heatDays, kit.ActivityHeatmapOptions{
				Title:  "Commits",
				Period: "May 2025",
				Unit:   "commit",
			})
		})
	}, 400, 920, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	tester.Frame()

	lineCardBefore, ok1 := tester.AccessByRole(ui.RoleGroup, "Throughput")
	lineSubBefore, ok2 := tester.Find(lineSub)
	barCardBefore, ok3 := tester.AccessByRole(ui.RoleGroup, "Cluster Load")
	barSubBefore, ok4 := tester.Find(barSub)
	heatCardBefore, ok5 := tester.AccessByRole(ui.RoleGroup, "Commits")
	heatGridBefore, ok6 := tester.AccessByRole(ui.RoleGrid, "")
	if !ok1 || !ok2 || !ok3 || !ok4 || !ok5 || !ok6 {
		t.Fatalf("missing chart elements: %v %v %v %v %v %v", ok1, ok2, ok3, ok4, ok5, ok6)
	}

	// Hover LineChart plot center to trigger crosshair + structured TooltipWith.
	linePlotX := lineCardBefore.Bounds.X + lineCardBefore.Bounds.W*0.5
	linePlotY := lineCardBefore.Bounds.Y + lineCardBefore.Bounds.H - 60
	tester.MoveTo(ui.Point{X: linePlotX, Y: linePlotY})
	tester.Advance(700 * time.Millisecond)
	if _, ok := tester.AccessByRole(ui.RoleTooltip, ""); !ok {
		t.Fatalf("expected LineChart TooltipWith overlay on hover, texts=%v", tester.Texts())
	}

	lineCardAfter, _ := tester.AccessByRole(ui.RoleGroup, "Throughput")
	lineSubAfter, _ := tester.Find(lineSub)
	if lineSubAfter.Y != lineSubBefore.Y || lineSubAfter.H != lineSubBefore.H || lineCardAfter.Bounds.H != lineCardBefore.Bounds.H {
		t.Fatalf("LineChart layout shifted on hover: sub %v->%v card %v->%v",
			lineSubBefore, lineSubAfter, lineCardBefore.Bounds, lineCardAfter.Bounds)
	}

	// Hover BarChart plot center to trigger bar tooltip.
	barPlotX := barCardBefore.Bounds.X + barCardBefore.Bounds.W*0.7
	barPlotY := barCardBefore.Bounds.Y + barCardBefore.Bounds.H - 60
	tester.MoveTo(ui.Point{X: barPlotX, Y: barPlotY})
	tester.Advance(700 * time.Millisecond)
	if _, ok := tester.AccessByRole(ui.RoleTooltip, ""); !ok {
		t.Fatalf("expected BarChart TooltipWith overlay on hover, texts=%v", tester.Texts())
	}
	barCardAfter, _ := tester.AccessByRole(ui.RoleGroup, "Cluster Load")
	barSubAfter, _ := tester.Find(barSub)
	if barSubAfter.Y != barSubBefore.Y || barSubAfter.H != barSubBefore.H || barCardAfter.Bounds.H != barCardBefore.Bounds.H {
		t.Fatalf("BarChart layout shifted on hover: sub %v->%v card %v->%v",
			barSubBefore, barSubAfter, barCardBefore.Bounds, barCardAfter.Bounds)
	}

	// Hover ActivityHeatmap cell and legend swatch; verify card height and grid Y stay 0px invariant.
	tester.MoveTo(ui.Point{X: heatGridBefore.Bounds.X + 6, Y: heatGridBefore.Bounds.Y + 6})
	tester.Advance(700 * time.Millisecond)
	if swatch, ok := tester.Find("Activity level 4"); ok {
		tester.MoveTo(swatch.Center())
		tester.Advance(700 * time.Millisecond)
		if _, okTip := tester.AccessByRole(ui.RoleTooltip, ""); !okTip {
			t.Fatalf("expected ActivityHeatmap legend swatch tooltip on hover, texts=%v", tester.Texts())
		}
	}
	heatCardAfter, _ := tester.AccessByRole(ui.RoleGroup, "Commits")
	heatGridAfter, _ := tester.AccessByRole(ui.RoleGrid, "")
	if heatGridAfter.Bounds.Y != heatGridBefore.Bounds.Y || heatCardAfter.Bounds.H != heatCardBefore.Bounds.H {
		t.Fatalf("ActivityHeatmap layout shifted on hover: grid %v->%v card %v->%v",
			heatGridBefore.Bounds, heatGridAfter.Bounds, heatCardBefore.Bounds, heatCardAfter.Bounds)
	}
}

func BenchmarkChartRepaint(b *testing.B) {
	values := make([]float64, 20000)
	points := make([]kit.LinePoint, len(values))
	bars := make([]kit.BarDatum, 500)
	for i := range values {
		values[i] = math.Sin(float64(i) / 100)
		points[i].Values = map[string]float64{"a": values[i]}
	}
	for i := range bars {
		bars[i].Values = map[string]float64{"a": float64(i + 1), "b": 10}
	}
	for _, tc := range []struct {
		name string
		view func()
	}{
		{"Line", func() { kit.LineChart(points, []kit.LineSeries{{Key: "a"}}, kit.LineChartOptions{}) }},
		{"Sparkline", func() { kit.Sparkline(values, kit.SparklineOptions{Area: true}) }},
		{"Stacked", func() {
			kit.BarChart(bars, kit.BarChartOptions{Stacked: true, Series: []kit.BarSeries{{Key: "a"}, {Key: "b"}}})
		}},
	} {
		b.Run(tc.name, func(b *testing.B) {
			tt := ui.NewTesterWith(tc.view, 480, 320, ui.TesterOptions{ReduceMotion: true})
			b.Cleanup(tt.Close)
			tt.Frame()
			for b.Loop() {
				// Force a full repaint at a stable device scale.
				tt.SetScale(1)
			}
		})
	}
}

func TestDenseChartSelection(t *testing.T) {
	const n = 10001
	values := make([]float64, n)
	values[1], values[2], values[3] = 17, 9, math.NaN()
	points := make([]kit.LinePoint, n)
	for i, v := range values {
		points[i] = kit.LinePoint{Label: fmt.Sprint(i), Values: map[string]float64{"a": v}}
	}
	for _, name := range []string{"Line", "Sparkline"} {
		t.Run(name, func(t *testing.T) {
			hovered := -1
			tt := ui.NewTesterWith(func() {
				if name == "Line" {
					kit.LineChart(points, []kit.LineSeries{{Key: "a", Label: "A"}}, kit.LineChartOptions{
						Label: name, OnHover: func(i int) { hovered = i },
					})
				} else {
					kit.Sparkline(values, kit.SparklineOptions{Label: name, Interactive: true, Area: true})
				}
			}, 380, 320, ui.TesterOptions{ReduceMotion: true})
			checkRetained(t, tt)
			tt.UseScreenReader()
			if err := tt.Click(name); err != nil {
				t.Fatal(err)
			}
			tt.Key(0, ui.KeyHome)
			tt.Announcements()
			for i, want := range []string{"17", "9", "—", "0"} {
				tt.Key(0, ui.KeyRight)
				if name == "Line" {
					if hovered != i+1 {
						t.Fatalf("selected %d, want %d", hovered, i+1)
					}
					want = fmt.Sprintf("%d: A %s", i+1, want)
				}
				if got := tt.Announcements(); !slices.Contains(got, want) {
					t.Fatalf("point %d: got %v, want %q", i+1, got, want)
				}
			}
		})
	}
}

func TestDenseSparklineKeepsSingleSampleSpike(t *testing.T) {
	render := func(peak float64) []byte {
		values := make([]float64, 10001)
		values[0], values[5003] = 1, peak
		tt := ui.NewTesterWith(func() {
			kit.Sparkline(values, kit.SparklineOptions{Width: 160, Height: 48})
		}, 160, 48, ui.TesterOptions{ReduceMotion: true})
		defer tt.Close()
		tt.SetScale(2)
		img := tt.Image()
		// Both plots have the same domain. Only the spike reaches the upper
		// half of the middle columns.
		var pixels []byte
		for y := 0; y < img.Rect.Dy()/2; y++ {
			mid := img.Rect.Dx() / 2
			pixels = append(pixels, img.Pix[img.PixOffset(mid-4, y):img.PixOffset(mid+4, y)]...)
		}
		return pixels
	}
	if slices.Equal(render(1), render(0)) {
		t.Fatal("the dense sparkline lost its single-sample peak")
	}
}

func chartCenter(t *testing.T, tt *ui.Tester, label string) ui.Point {
	t.Helper()
	r, ok := tt.Find(label)
	if !ok {
		t.Fatalf("missing %q in %v", label, tt.Texts())
	}
	return r.Center()
}

func TestChartOverflowingDomain(t *testing.T) {
	red := s.Hex("#ff0000")
	for _, name := range []string{"Line", "Bar", "Sparkline"} {
		t.Run(name, func(t *testing.T) {
			format := func(v float64) string { return fmt.Sprintf("%g", v) }
			tt := ui.NewTesterWith(func() {
				switch name {
				case "Line":
					kit.LineChart([]kit.LinePoint{
						{Label: "Low", Values: map[string]float64{"v": -1e308}},
						{Label: "High", Values: map[string]float64{"v": 1e308}},
					}, []kit.LineSeries{{Key: "v", Label: "Value", Color: red}}, kit.LineChartOptions{
						Label: name, HideLegend: true, FormatValue: format,
					})
				case "Bar":
					kit.BarChart([]kit.BarDatum{{Label: "Low", Value: -1e308}, {Label: "High", Value: 1e308}}, kit.BarChartOptions{
						Label: name, Series: []kit.BarSeries{{Key: "v", Color: red}}, FormatValue: format,
					})
				case "Sparkline":
					kit.Sparkline([]float64{-1e308, 1e308}, kit.SparklineOptions{
						Width: 400, Height: 200, Color: red, Label: name, Interactive: true, FormatValue: format,
					})
				}
			}, 480, 320, ui.TesterOptions{ReduceMotion: true})
			t.Cleanup(tt.Close)
			img := tt.Image()
			top, bottom := 24, 176
			if name != "Sparkline" {
				top = int(chartCenter(t, tt, "1e+308").Y)
				bottom = int(chartCenter(t, tt, "-1e+308").Y)
				chartCenter(t, tt, "5e+307")
			}
			for _, y := range []int{top + 4, bottom - 4} {
				found := false
				for x := 0; x < img.Rect.Dx(); x++ {
					c := img.RGBAAt(x, y)
					if c.R > 220 && c.G < 80 && c.B < 80 {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("missing extreme at y=%d", y)
				}
			}
			tt.UseScreenReader()
			if err := tt.Click(name); err != nil {
				t.Fatal(err)
			}
			tt.Key(0, ui.KeyHome)
			tt.Announcements()
			tt.Key(0, ui.KeyEnd)
			want := map[string]string{"Line": "High: Value 1e+308", "Bar": "High: 1e+308", "Sparkline": "1e+308"}[name]
			if got := tt.Announcements(); !slices.Contains(got, want) {
				t.Errorf("readout %v, want %q", got, want)
			}
		})
	}
}

func TestStackedBarOuterCorners(t *testing.T) {
	tt := ui.NewTesterWith(func() {
		kit.BarChart([]kit.BarDatum{
			{Label: "A", Values: map[string]float64{"a": 20, "b": 20, "c": -40}},
			{Label: "B", Values: map[string]float64{"a": 40, "b": -20, "c": -20}},
		}, kit.BarChartOptions{Stacked: true, Series: []kit.BarSeries{{Key: "a"}, {Key: "b"}, {Key: "c"}, {Key: "empty"}}})
	}, 480, 320, ui.TesterOptions{ReduceMotion: true})
	t.Cleanup(tt.Close)
	tt.SetScale(2)
	img := tt.Image()
	for _, label := range []string{"A", "B"} {
		x := int(chartCenter(t, tt, label).X * 2)
		for _, edge := range []struct {
			tick   string
			inward int
		}{{"40", 1}, {"-40", -1}} {
			y := int(chartCenter(t, tt, edge.tick).Y * 2)
			body := img.RGBAAt(x, y+edge.inward*12)
			left := x
			for left > 0 && img.RGBAAt(left-1, y+edge.inward*12) == body {
				left--
			}
			if left == 0 || left == x || img.RGBAAt(left, y+edge.inward*2) == body {
				t.Errorf("%s at %s: missing rounded corner", label, edge.tick)
			}
			zero := int(chartCenter(t, tt, "0").Y * 2)
			seam := (y + zero) / 2
			for _, offset := range []int{-2, 2} {
				if img.RGBAAt(left, seam+offset) != img.RGBAAt(x, seam+offset) {
					t.Errorf("%s at %s: gap at seam offset %d", label, edge.tick, offset)
				}
			}
		}
	}
}

func TestStackedChartLegendRescales(t *testing.T) {
	tt := ui.NewTesterWith(func() {
		kit.BarChart([]kit.BarDatum{
			{Label: "A", Values: map[string]float64{"a": 40, "b": 60}},
			{Label: "B", Values: map[string]float64{"a": math.Inf(1), "b": 20}},
			{Label: "C", Values: map[string]float64{"a": 20}},
		}, kit.BarChartOptions{Stacked: true, ShowAverage: true,
			Series: []kit.BarSeries{
				{Key: "a", Label: "First", Color: s.Hex("#ff0000")},
				{Key: "b", Label: "Second", Color: s.Hex("#0000ff")},
			},
		})
	}, 480, 320, ui.TesterOptions{ReduceMotion: true})
	// Plot rebuilds the left axis when its tick labels change.
	t.Cleanup(tt.Close)
	for i, want := range []string{"100", "40", "100"} {
		if i > 0 {
			if err := tt.Click("Toggle Second"); err != nil {
				t.Fatal(err)
			}
		}
		if !slices.Contains(tt.Texts(), want) || (i == 1 && tt.HasText("100")) {
			t.Fatalf("expected top tick %s, got %v", want, tt.Texts())
		}
		before := len(tt.Remakes())
		tt.SetScale(2)
		for _, remake := range tt.Remakes()[before:] {
			if remake.Remade() {
				t.Fatalf("repaint rebuilt the chart: %v", remake)
			}
		}
		img := tt.Image()
		a, b := int(chartCenter(t, tt, "A").X*2), int(chartCenter(t, tt, "B").X*2)
		top, base := chartCenter(t, tt, want).Y*2, chartCenter(t, tt, "0").Y*2
		y := func(f float32) int { return int(base - f*(base-top)) }
		red, blue := color.RGBA{R: 255, A: 255}, color.RGBA{B: 255, A: 255}
		upper, lower := img.RGBAAt(a, y(.85)), img.RGBAAt(b, y(.1))
		if i == 1 {
			if upper != red || lower != img.RGBAAt(b, y(.85)) {
				t.Errorf("hidden: A=%v B=%v", upper, lower)
			}
		} else if upper != blue || lower != blue || img.RGBAAt(a, y(.2)) != red {
			t.Errorf("stacked: A=%v B=%v", upper, lower)
		}
		// The two finite values average 30 on a 0–40 axis.
		dashes := 0
		for x := a - 40; x < a+40; x++ {
			if img.RGBAAt(x, y(.75)) != upper {
				dashes++
			}
		}
		if (i == 1 && (dashes == 0 || dashes == 80)) || (i != 1 && dashes != 0) {
			t.Errorf("state %d: average covered %d pixels", i, dashes)
		}
	}
	if got := tt.DisposedMemos(); len(got) > 0 {
		t.Fatalf("disposed chart reads: %v", got)
	}
}
