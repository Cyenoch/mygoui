package gallery

import (
	"fmt"
	"time"

	kit "github.com/Cyenoch/mygoui"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func sampleActivityDays() []kit.ActivityDay {
	start := time.Date(2025, 1, 5, 0, 0, 0, 0, time.UTC)
	const totalDays = 168 // 24 weeks
	days := make([]kit.ActivityDay, totalDays)
	for i := range totalDays {
		dt := start.AddDate(0, 0, i)
		// Deterministic natural weekly rhythm with occasional quiet days and bursts.
		wd := int(dt.Weekday())
		cnt := ((i*7 + wd*3 + (i/11)*5) % 14) - 3
		if wd == 0 || wd == 6 {
			cnt -= 3
		}
		if cnt < 0 {
			cnt = 0
		}
		days[i] = kit.ActivityDay{
			Date:  dt.Format("2006-01-02"),
			Count: cnt,
		}
	}
	return days
}

func chartsPages() []*docPage {
	return []*docPage{
		{
			ID:       "LineChart",
			Title:    "Line chart",
			Summary:  "Multi-series line and gradient area chart built on native beta.13 ui/chart Plot, Monotone curves, M0 Oklab palette, interactive legend, and TooltipFollowsPointer.",
			Keywords: "line chart area graph series trend tooltip legend",
			Tag:      "New",
			Code: `kit.LineChart(points, []kit.LineSeries{
	{Key: "api", Label: "API requests"},
	{Key: "edge", Label: "Edge cache", Dashed: true},
}, kit.LineChartOptions{
	Title: "Traffic overview",
	Unit:  "req/s",
})`,
			WhenToUse: []string{
				"Track one or more continuous metrics over time when trend shape matters most.",
			},
			API: []apiRow{
				{"data / series", "[]LinePoint / []LineSeries", "Time points and series definitions"},
				{"Curve", "chart.Curve", "CurveMonotone (default) or CurveLinear"},
				{"HideLegend / OnHover", "bool / func(int)", "Hide series toggle pills or observe scrubbed point index"},
			},
			Keyboard: []keyRow{
				{"Left / Right / Home / End", "Scrub data points across the plot area"},
				{"Escape", "Clear active scrub selection"},
			},
			Preview: func(_ int) {
				pts := []kit.LinePoint{
					{Label: "Mon, May 5", AxisLabel: "May 5", Values: map[string]float64{"requests": 1420, "cached": 980}},
					{Label: "Tue, May 6", AxisLabel: "May 6", Values: map[string]float64{"requests": 1860, "cached": 1240}},
					{Label: "Wed, May 7", AxisLabel: "May 7", Values: map[string]float64{"requests": 1690, "cached": 1180}},
					{Label: "Thu, May 8", AxisLabel: "May 8", Values: map[string]float64{"requests": 2340, "cached": 1620}},
					{Label: "Fri, May 9", AxisLabel: "May 9", Values: map[string]float64{"requests": 2780, "cached": 2050}},
					{Label: "Sat, May 10", AxisLabel: "May 10", Values: map[string]float64{"requests": 2190, "cached": 1710}},
					{Label: "Sun, May 11", AxisLabel: "May 11", Values: map[string]float64{"requests": 2950, "cached": 2290}},
				}
				kit.LineChart(pts, []kit.LineSeries{
					{Key: "requests", Label: "Total traffic"},
					{Key: "cached", Label: "Cache hits", Dashed: true},
				}, kit.LineChartOptions{
					Title:    "Gateway Throughput",
					Subtitle: "Last 7 days across global edge PoPs",
					Unit:     "req/s",
					Height:   220,
				})
			},
		},
		{
			ID:       "BarChart",
			Title:    "Bar chart",
			Summary:  "Grouped and stacked bar chart powered by ui/chart Band, Linear, Stack, and top-rounded Painter.FillRadii bars with average line and hover readout.",
			Keywords: "bar chart column stacked grouped comparison average",
			Tag:      "New",
			Code: `kit.BarChart(bars, kit.BarChartOptions{
	Title:       "Daily active minutes",
	ShowAverage: true,
	Unit:        "min",
})`,
			WhenToUse: []string{
				"Compare discrete categories or period totals side-by-side or stacked.",
			},
			API: []apiRow{
				{"Stacked / ShowAverage", "bool", "Stack multiple BarSeries via chart.Stack or draw dashed mean rule"},
				{"Series", "[]BarSeries", "Optional multi-series keys and Oklab colors"},
			},
			Keyboard: []keyRow{
				{"Left / Right / Home / End", "Move active bar highlight across categories"},
			},
			Preview: func(_ int) {
				stacked := ui.NewSignal(false)
				demoStack(func() {
					ui.Show(func() bool { return !stacked.Get() }, func() {
						kit.BarChart([]kit.BarDatum{
							{Label: "Mon", Value: 42},
							{Label: "Tue", Value: 68},
							{Label: "Wed", Value: 54},
							{Label: "Thu", Value: 86},
							{Label: "Fri", Value: 74},
							{Label: "Sat", Value: 38},
							{Label: "Sun", Value: 61},
						}, kit.BarChartOptions{
							Title:       "Focus Minutes",
							Subtitle:    "Weekly distribution with mean reference line",
							Unit:        "min",
							ShowAverage: true,
							Height:      200,
						})
					}, func() {
						kit.BarChart([]kit.BarDatum{
							{Label: "Q1", Values: map[string]float64{"compute": 420, "storage": 180}},
							{Label: "Q2", Values: map[string]float64{"compute": 510, "storage": 210}},
							{Label: "Q3", Values: map[string]float64{"compute": 640, "storage": 260}},
							{Label: "Q4", Values: map[string]float64{"compute": 720, "storage": 295}},
						}, kit.BarChartOptions{
							Title:    "Cluster Spend",
							Subtitle: "Stacked compute and storage cost",
							Unit:     "USD",
							Stacked:  true,
							Series: []kit.BarSeries{
								{Key: "compute", Label: "Compute"},
								{Key: "storage", Label: "Storage"},
							},
							Height: 200,
						})
					})
					kit.Switch(stacked, "Stacked multi-series mode", kit.CheckOptions{})
				})
			},
		},
		{
			ID:       "DonutChart",
			Title:    "Donut chart",
			Summary:  "Proportional ring chart powered by ui/chart Pie, Sector, and SliceAt with centered tabular-nums readout, hover lift, and interactive legend.",
			Keywords: "donut chart pie ring share proportion legend",
			Tag:      "New",
			Code: `kit.DonutChart(slices, kit.DonutChartOptions{
	Title:      "Traffic by channel",
	TotalLabel: "Visits",
})`,
			WhenToUse: []string{
				"Show how 3–6 parts make up a single whole alongside exact shares in the legend.",
			},
			API: []apiRow{
				{"Size / Thickness", "float32", "Ring outer diameter (default 196) and stroke thickness (default 24)"},
				{"TotalLabel / Unit", "string", "Center resting label and value suffix"},
				{"HideLegend", "bool", "Hide the interactive breakdown list"},
			},
			Preview: func(_ int) {
				kit.DonutChart([]kit.DonutSlice{
					{Key: "direct", Label: "Direct", Value: 4820},
					{Key: "organic", Label: "Organic search", Value: 3190},
					{Key: "referral", Label: "Referral", Value: 1640},
					{Key: "social", Label: "Social", Value: 950},
				}, kit.DonutChartOptions{
					Title:      "Acquisition Channels",
					Subtitle:   "Hover a slice or click legend rows to toggle",
					TotalLabel: "Sessions",
				})
			},
		},
		{
			ID:       "Sparkline",
			Title:    "Sparkline",
			Summary:  "Compact inline trend line powered by ui/chart Line/Area with semantic tones, gradient fill, and optional pointer/keyboard scrubbing.",
			Keywords: "sparkline mini trend chart statcard inline",
			Tag:      "New",
			Code: `kit.Sparkline(values, kit.SparklineOptions{
	Label:       "Latency",
	Tone:        kit.BadgeSuccess,
	Area:        true,
	Interactive: true,
})`,
			WhenToUse: []string{
				"Embed compact momentum lines inside StatCard tiles or DataTable summary cells.",
			},
			API: []apiRow{
				{"Tone / Color", "BadgeTone / style.Color", "Semantic color tone or custom stroke color"},
				{"Area / Interactive", "bool", "Gradient area under line and chart.Select hover scrubbing"},
			},
			Preview: func(_ int) {
				demoRow(func() {
					kit.StatCard("Requests / min", "12,480", kit.StatOptions{
						Delta: "+14.2%",
						Card: kit.CardOptions{
							Style: []s.Attr{s.Grow(1), s.Basis(220)},
							Footer: func() {
								kit.Sparkline([]float64{18, 24, 21, 30, 28, 39, 44, 41, 52}, kit.SparklineOptions{
									Label:       "Requests trend",
									Tone:        kit.BadgeInfo,
									Area:        true,
									Interactive: true,
									Width:       190,
									Height:      46,
								})
							},
						},
					})
					kit.StatCard("Error rate", "0.14%", kit.StatOptions{
						Delta: "-0.08%",
						Trend: kit.BadgeSuccess,
						Card: kit.CardOptions{
							Style: []s.Attr{s.Grow(1), s.Basis(220)},
							Footer: func() {
								kit.Sparkline([]float64{0.42, 0.36, 0.31, 0.28, 0.22, 0.19, 0.16, 0.14}, kit.SparklineOptions{
									Label:       "Error rate trend",
									Tone:        kit.BadgeSuccess,
									Area:        true,
									Interactive: true,
									Width:       190,
									Height:      46,
								})
							},
						},
					})
				})
			},
		},
		{
			ID:       "Gauge",
			Title:    "Gauge",
			Summary:  "Animated 270deg or 180deg vector arc gauge with Oklab threshold coloring, round track caps, tabular-nums readout, and ReduceMotion support.",
			Keywords: "gauge meter dial progress arc threshold cpu",
			Tag:      "New",
			Code: `kit.Gauge(cpuPct, kit.GaugeOptions{
	Label: "CPU Utilization",
	Thresholds: []kit.GaugeThreshold{
		{From: 0, Tone: kit.SuccessTone, Label: "Healthy"},
		{From: 70, Tone: kit.WarningTone, Label: "Elevated"},
		{From: 90, Tone: kit.ErrorTone, Label: "Critical"},
	},
})`,
			WhenToUse: []string{
				"Communicate single bounded resource utilization against clear warning and danger thresholds.",
			},
			API: []apiRow{
				{"value", "ui.FloatValue", "Static number, func() float64, or reactive signal"},
				{"Min / Max / Unit", "float64 / string", "Domain bounds (default 0..100) and suffix unit (default %)"},
				{"Semicircle / Thresholds", "bool / []GaugeThreshold", "180deg semicircle mode and threshold tone/label rules"},
			},
			Preview: func(_ int) {
				val := ui.NewSignal(64.0)
				thresholds := []kit.GaugeThreshold{
					{From: 0, Tone: kit.SuccessTone, Label: "Healthy"},
					{From: 70, Tone: kit.WarningTone, Label: "Elevated"},
					{From: 88, Tone: kit.ErrorTone, Label: "Critical"},
				}
				demoStack(func() {
					demoRow(func() {
						kit.Gauge(val, kit.GaugeOptions{
							Label:      "Cluster Load",
							Detail:     "16 cores allocated",
							Thresholds: thresholds,
						})
						kit.Gauge(84.0, kit.GaugeOptions{
							Label:      "Memory Quota",
							Detail:     "Semicircle mode",
							Semicircle: true,
							Thresholds: thresholds,
						})
					})
					demoRow(func() {
						for _, target := range []float64{38, 76, 94} {
							tv := target
							kit.Button(fmt.Sprintf("%.0f%%", tv), kit.ButtonOptions{Variant: kit.Secondary, Size: kit.Small}).
								OnClick(func() { val.Set(tv) })
						}
					})
				})
			},
		},
		{
			ID:       "ActivityHeatmap",
			Title:    "Activity heatmap",
			Summary:  "GitHub/Linear-style contribution grid with 5-tier Oklab Accent scaling, month/weekday labels, hover/keyboard cell selection, and Less-More legend.",
			Keywords: "activity heatmap calendar contributions grid github linear",
			Tag:      "New",
			Code: `kit.ActivityHeatmap(days, kit.ActivityHeatmapOptions{
	Title:  "Commit Activity",
	Period: "the last 24 weeks",
	Unit:   "commit",
})`,
			WhenToUse: []string{
				"Reveal daily cadence, streaks, and quiet periods across weeks or months.",
			},
			API: []apiRow{
				{"days", "[]ActivityDay", "Date (YYYY-MM-DD) and Count entries"},
				{"Color / WeekStartsOn", "style.Color / time.Weekday", "Optional custom peak color (defaults to active Accent) and week start"},
				{"Selected / OnSelect", "*ui.Signal[string] / func(string, int)", "Selected date ring and click/Enter callback"},
			},
			Keyboard: []keyRow{
				{"Arrow keys", "Move cell focus across days and weeks"},
				{"Enter / Space", "Select focused date"},
			},
			Preview: func(_ int) {
				selected := ui.NewSignal("2025-04-16")
				kit.ActivityHeatmap(sampleActivityDays(), kit.ActivityHeatmapOptions{
					Title:    "Workspace Activity",
					Period:   "the last 24 weeks",
					Unit:     "commit",
					Selected: selected,
				})
			},
		},
	}
}
