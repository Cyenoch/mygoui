package gallery

import (
	"cmp"
	"fmt"
	"strings"

	"github.com/Cyenoch/mygoicons/lucide"
	kit "github.com/Cyenoch/mygoui"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type kpiPeriodStats struct {
	Value    string
	Prior    string
	Delta    string
	Dir      int // 1 up, -1 down, 0 flat
	Positive bool
	Spark    []float64
	Current  []float64
	Baseline []float64
}

type kpiBreakdownRow struct {
	Segment string
	Current string
	Prior   string
	Change  string
	Share   string
	NumVal  float64
}

type kpiCardSpec struct {
	ID      string
	Title   string
	Unit    string
	Periods [3]kpiPeriodStats // 0=7d, 1=30d, 2=90d
	Rows    []kpiBreakdownRow
}

func sampleKPISpecs() []kpiCardSpec {
	return []kpiCardSpec{
		{
			ID: "mrr", Title: "Monthly recurring revenue", Unit: "€k",
			Periods: [3]kpiPeriodStats{
				{
					Value: "€184.3k", Prior: "€182.1k", Delta: "+1.2%", Dir: 1, Positive: true,
					Spark:    []float64{176, 177.2, 178.4, 179.1, 180.5, 182.8, 184.3},
					Current:  []float64{176, 177.2, 178.4, 179.1, 180.5, 182.8, 184.3},
					Baseline: []float64{172, 173.4, 174.1, 175.6, 176.2, 177.9, 178.4},
				},
				{
					Value: "€184.3k", Prior: "€178.4k", Delta: "+3.3%", Dir: 1, Positive: true,
					Spark:    []float64{170.2, 169.4, 167.8, 169.5, 171.8, 172.9, 173.6, 174.1, 176.8, 176.1, 178.2, 178.0, 179.4, 181.9, 184.3},
					Current:  []float64{170.2, 169.4, 167.8, 169.5, 171.8, 172.9, 173.6, 174.1, 176.8, 176.1, 178.2, 178.0, 179.4, 181.9, 184.3},
					Baseline: []float64{164.0, 164.8, 165.1, 166.0, 167.4, 168.1, 169.0, 170.5, 171.2, 172.4, 173.9, 174.8, 176.0, 177.1, 178.4},
				},
				{
					Value: "€184.3k", Prior: "€167.8k", Delta: "+9.8%", Dir: 1, Positive: true,
					Spark:    []float64{154, 158, 161, 164, 167, 171, 175, 179, 181, 184.3},
					Current:  []float64{154, 158, 161, 164, 167, 171, 175, 179, 181, 184.3},
					Baseline: []float64{142, 144, 147, 149, 152, 155, 158, 161, 164, 167.8},
				},
			},
			Rows: []kpiBreakdownRow{
				{"North America", "€86.4k", "€83.1k", "+4.0%", "46.9%", 86.4},
				{"Europe", "€59.2k", "€57.6k", "+2.8%", "32.1%", 59.2},
				{"Asia-Pacific", "€26.1k", "€25.2k", "+3.6%", "14.2%", 26.1},
				{"Latin America", "€12.6k", "€12.5k", "+0.8%", "6.8%", 12.6},
			},
		},
		{
			ID: "accounts", Title: "Active accounts", Unit: "accts",
			Periods: [3]kpiPeriodStats{
				{
					Value: "2,418", Prior: "2,399", Delta: "+0.8%", Dir: 1, Positive: true,
					Spark:    []float64{2385, 2390, 2394, 2401, 2406, 2411, 2418},
					Current:  []float64{2385, 2390, 2394, 2401, 2406, 2411, 2418},
					Baseline: []float64{2350, 2354, 2360, 2368, 2372, 2379, 2385},
				},
				{
					Value: "2,418", Prior: "2,371", Delta: "+2.0%", Dir: 1, Positive: true,
					Spark:    []float64{2340, 2334, 2348, 2365, 2376, 2368, 2362, 2374, 2391, 2404, 2398, 2394, 2402, 2412, 2418},
					Current:  []float64{2340, 2334, 2348, 2365, 2376, 2368, 2362, 2374, 2391, 2404, 2398, 2394, 2402, 2412, 2418},
					Baseline: []float64{2295, 2301, 2308, 2314, 2322, 2328, 2335, 2340, 2348, 2352, 2358, 2362, 2366, 2369, 2371},
				},
				{
					Value: "2,418", Prior: "2,273", Delta: "+6.4%", Dir: 1, Positive: true,
					Spark:    []float64{2210, 2235, 2260, 2285, 2315, 2340, 2365, 2384, 2401, 2418},
					Current:  []float64{2210, 2235, 2260, 2285, 2315, 2340, 2365, 2384, 2401, 2418},
					Baseline: []float64{2090, 2110, 2132, 2154, 2178, 2198, 2216, 2236, 2255, 2273},
				},
			},
			Rows: []kpiBreakdownRow{
				{"Self-serve", "1,640", "1,608", "+2.0%", "67.8%", 1640},
				{"Mid-market", "584", "572", "+2.1%", "24.2%", 584},
				{"Enterprise", "194", "191", "+1.6%", "8.0%", 194},
			},
		},
		{
			ID: "nrr", Title: "Net revenue retention", Unit: "%",
			Periods: [3]kpiPeriodStats{
				{
					Value: "118.5%", Prior: "118.1%", Delta: "+0.4 pts", Dir: 1, Positive: true,
					Spark:    []float64{117.4, 117.6, 117.8, 118.0, 118.2, 118.3, 118.5},
					Current:  []float64{117.4, 117.6, 117.8, 118.0, 118.2, 118.3, 118.5},
					Baseline: []float64{116.8, 116.9, 117.1, 117.2, 117.5, 117.8, 118.1},
				},
				{
					Value: "118.5%", Prior: "117.4%", Delta: "+1.1 pts", Dir: 1, Positive: true,
					Spark:    []float64{115.8, 116.2, 116.0, 116.1, 116.4, 116.8, 117.7, 117.4, 117.1, 117.8, 117.5, 117.4, 117.9, 118.4, 118.5},
					Current:  []float64{115.8, 116.2, 116.0, 116.1, 116.4, 116.8, 117.7, 117.4, 117.1, 117.8, 117.5, 117.4, 117.9, 118.4, 118.5},
					Baseline: []float64{114.6, 114.9, 115.1, 115.4, 115.7, 115.9, 116.1, 116.4, 116.5, 116.8, 116.9, 117.1, 117.2, 117.3, 117.4},
				},
				{
					Value: "118.5%", Prior: "115.8%", Delta: "+2.7 pts", Dir: 1, Positive: true,
					Spark:    []float64{113.8, 114.4, 115.0, 115.6, 116.1, 116.7, 117.2, 117.8, 118.1, 118.5},
					Current:  []float64{113.8, 114.4, 115.0, 115.6, 116.1, 116.7, 117.2, 117.8, 118.1, 118.5},
					Baseline: []float64{111.5, 112.1, 112.6, 113.0, 113.5, 114.0, 114.4, 114.9, 115.4, 115.8},
				},
			},
			Rows: []kpiBreakdownRow{
				{"Enterprise", "124.2%", "122.8%", "+1.4 pts", "54.0%", 124.2},
				{"Mid-market", "115.6%", "114.9%", "+0.7 pts", "31.5%", 115.6},
				{"Self-serve", "106.4%", "105.9%", "+0.5 pts", "14.5%", 106.4},
			},
		},
		{
			ID: "churn", Title: "Logo churn", Unit: "%",
			Periods: [3]kpiPeriodStats{
				{
					Value: "1.9%", Prior: "2.0%", Delta: "-0.1 pts", Dir: -1, Positive: true,
					Spark:    []float64{2.2, 2.15, 2.1, 2.05, 2.0, 1.94, 1.9},
					Current:  []float64{2.2, 2.15, 2.1, 2.05, 2.0, 1.94, 1.9},
					Baseline: []float64{2.3, 2.28, 2.24, 2.20, 2.16, 2.12, 2.0},
				},
				{
					Value: "1.9%", Prior: "2.1%", Delta: "-0.2 pts", Dir: -1, Positive: true,
					Spark:    []float64{2.52, 2.38, 2.41, 2.32, 2.34, 2.22, 2.18, 2.16, 2.08, 2.02, 2.04, 1.98, 2.01, 1.91, 1.90},
					Current:  []float64{2.52, 2.38, 2.41, 2.32, 2.34, 2.22, 2.18, 2.16, 2.08, 2.02, 2.04, 1.98, 2.01, 1.91, 1.90},
					Baseline: []float64{2.65, 2.60, 2.55, 2.52, 2.48, 2.44, 2.40, 2.36, 2.33, 2.29, 2.25, 2.21, 2.18, 2.14, 2.10},
				},
				{
					Value: "1.9%", Prior: "2.4%", Delta: "-0.5 pts", Dir: -1, Positive: true,
					Spark:    []float64{2.7, 2.6, 2.5, 2.4, 2.32, 2.22, 2.15, 2.06, 1.98, 1.9},
					Current:  []float64{2.7, 2.6, 2.5, 2.4, 2.32, 2.22, 2.15, 2.06, 1.98, 1.9},
					Baseline: []float64{2.9, 2.85, 2.80, 2.74, 2.68, 2.62, 2.56, 2.50, 2.45, 2.4},
				},
			},
			Rows: []kpiBreakdownRow{
				{"Starter tier", "2.6%", "2.9%", "-0.3 pts", "58.0%", 2.6},
				{"Growth tier", "1.4%", "1.6%", "-0.2 pts", "31.0%", 1.4},
				{"Enterprise", "0.4%", "0.5%", "-0.1 pts", "11.0%", 0.4},
			},
		},
		{
			ID: "arpu", Title: "Revenue per account", Unit: "€",
			Periods: [3]kpiPeriodStats{
				{
					Value: "€76.4", Prior: "€75.9", Delta: "+0.6%", Dir: 1, Positive: true,
					Spark:    []float64{74.8, 75.1, 75.4, 75.7, 76.0, 76.2, 76.4},
					Current:  []float64{74.8, 75.1, 75.4, 75.7, 76.0, 76.2, 76.4},
					Baseline: []float64{73.6, 73.9, 74.2, 74.5, 74.9, 75.4, 75.9},
				},
				{
					Value: "€76.4", Prior: "€75.0", Delta: "+1.9%", Dir: 1, Positive: true,
					Spark:    []float64{72.4, 72.1, 72.6, 73.1, 73.8, 74.2, 74.6, 74.9, 75.3, 75.1, 75.6, 75.8, 76.0, 76.2, 76.4},
					Current:  []float64{72.4, 72.1, 72.6, 73.1, 73.8, 74.2, 74.6, 74.9, 75.3, 75.1, 75.6, 75.8, 76.0, 76.2, 76.4},
					Baseline: []float64{70.8, 71.2, 71.6, 71.9, 72.3, 72.7, 73.0, 73.4, 73.7, 74.0, 74.2, 74.4, 74.6, 74.8, 75.0},
				},
				{
					Value: "€76.4", Prior: "€72.9", Delta: "+4.8%", Dir: 1, Positive: true,
					Spark:    []float64{70.2, 71.0, 71.8, 72.5, 73.1, 73.9, 74.6, 75.3, 75.9, 76.4},
					Current:  []float64{70.2, 71.0, 71.8, 72.5, 73.1, 73.9, 74.6, 75.3, 75.9, 76.4},
					Baseline: []float64{67.8, 68.4, 69.0, 69.6, 70.1, 70.7, 71.2, 71.8, 72.4, 72.9},
				},
			},
			Rows: []kpiBreakdownRow{
				{"Enterprise", "€312.0", "€298.4", "+4.6%", "48.2%", 312.0},
				{"Growth", "€84.2", "€82.1", "+2.6%", "34.5%", 84.2},
				{"Starter", "€29.0", "€29.0", "0.0%", "17.3%", 29.0},
			},
		},
		{
			ID: "trial", Title: "Trial conversion", Unit: "%",
			Periods: [3]kpiPeriodStats{
				{
					Value: "22.3%", Prior: "21.9%", Delta: "+0.4 pts", Dir: 1, Positive: true,
					Spark:    []float64{21.6, 21.8, 21.9, 22.0, 22.1, 22.2, 22.3},
					Current:  []float64{21.6, 21.8, 21.9, 22.0, 22.1, 22.2, 22.3},
					Baseline: []float64{21.2, 21.3, 21.5, 21.6, 21.7, 21.8, 21.9},
				},
				{
					Value: "22.3%", Prior: "22.3%", Delta: "0.0 pts", Dir: 0, Positive: false,
					Spark:    []float64{22.1, 22.15, 22.2, 22.28, 22.35, 22.32, 22.26, 22.22, 22.25, 22.30, 22.34, 22.29, 22.26, 22.29, 22.30},
					Current:  []float64{22.1, 22.4, 22.2, 22.0, 22.3, 22.5, 22.4, 22.2, 22.1, 22.3, 22.4, 22.2, 22.1, 22.3, 22.3},
					Baseline: []float64{22.0, 22.1, 22.3, 22.2, 22.1, 22.4, 22.3, 22.2, 22.2, 22.4, 22.3, 22.2, 22.2, 22.3, 22.3},
				},
				{
					Value: "22.3%", Prior: "20.7%", Delta: "+1.6 pts", Dir: 1, Positive: true,
					Spark:    []float64{20.1, 20.4, 20.8, 21.1, 21.4, 21.7, 21.9, 22.1, 22.2, 22.3},
					Current:  []float64{20.1, 20.4, 20.8, 21.1, 21.4, 21.7, 21.9, 22.1, 22.2, 22.3},
					Baseline: []float64{19.0, 19.2, 19.4, 19.6, 19.8, 20.0, 20.2, 20.4, 20.5, 20.7},
				},
			},
			Rows: []kpiBreakdownRow{
				{"Product-led signup", "26.4%", "25.9%", "+0.5 pts", "62.0%", 26.4},
				{"Sales-assisted", "31.8%", "31.2%", "+0.6 pts", "24.0%", 31.8},
				{"Partner referral", "14.2%", "14.5%", "-0.3 pts", "14.0%", 14.2},
			},
		},
	}
}

func renderKPIDrilldownBlock() {
	tokens := kit.CurrentTokens()
	specs := sampleKPISpecs()
	periodLabels := []string{"7 days", "30 days", "90 days"}

	period := ui.NewSignal(1) // default 30 days
	compare := ui.NewSignal(false)
	selectedKPI := ui.NewSignal("") // "" = 6-card overview
	sortOrder := ui.NewSignal(ui.SortOrder{})

	findSpec := func(id string) kpiCardSpec {
		for _, sp := range specs {
			if sp.ID == id {
				return sp
			}
		}
		return specs[0]
	}

	breakdownMemo := ui.NewMemoFunc(func() []kpiBreakdownRow {
		sp := findSpec(selectedKPI.Get())
		return kit.TableRows(sp.Rows, nil, sortOrder.Get(), func(col string, a, b kpiBreakdownRow) int {
			switch col {
			case "Segment":
				return strings.Compare(a.Segment, b.Segment)
			case "Current":
				return cmp.Compare(a.NumVal, b.NumVal)
			default:
				return 0
			}
		})
	}, nil)

	buildLinePoints := func(cur, base []float64, pIdx int) []kit.LinePoint {
		pts := make([]kit.LinePoint, len(cur))
		stepPrefix := "D"
		if pIdx == 2 {
			stepPrefix = "W"
		}
		for i, v := range cur {
			lbl := fmt.Sprintf("%s%d", stepPrefix, i+1)
			vals := map[string]float64{"current": v}
			if i < len(base) {
				vals["prior"] = base[i]
			}
			pts[i] = kit.LinePoint{Label: lbl, AxisLabel: lbl, Values: vals}
		}
		return pts
	}

	blockFrame(func() {
		// Top controls bar: Overview or Back to overview | Compare + SegmentedControl
		ui.Row().BaseStyle(
			s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween),
			s.Width(s.Fill), s.Gap(12), s.Wrap(true), s.MinWidth(0),
		).Children(func() {
			ui.Show(func() bool { return selectedKPI.Get() == "" }, func() {
				ui.Text("Overview").BaseStyle(s.FontSize(15), s.FontWeight(kit.TypeScale.HeadingWeight)).
					Style(s.TextColor(func() s.Color { return tokens().Foreground }))
			}, func() {
				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10), s.MinWidth(0)).Children(func() {
					kit.Button("Back to overview", kit.ButtonOptions{
						Variant: kit.Secondary,
						Size:    kit.Small,
						Override: kit.Override{
							Leading: func() { ui.Icon(lucide.ArrowLeft()).BaseStyle(s.Size(14)).AccessHidden(true) },
							Style:   []s.Attr{s.MinHeight(30), s.Height(30), s.Radius(9), s.Padding(0, 10)},
						},
					}).OnClick(func() { selectedKPI.Set("") })
					ui.Text(func() string { return findSpec(selectedKPI.Get()).Title }).
						BaseStyle(s.FontSize(15), s.FontWeight(kit.TypeScale.HeadingWeight), s.SingleLine(true)).
						Style(s.TextColor(func() s.Color { return tokens().Foreground }))
				})
			})

			ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Wrap(true), s.NoShrink(true)).Children(func() {
				ui.ButtonBase().Role(ui.RoleToggleButton).Label("Compare").Checked(compare).
					BaseStyle(
						s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6),
						s.Height(32), s.MinHeight(32), s.Padding(0, 11), s.Radius(10),
						s.BorderWidth(1), s.NoShrink(true), s.Cursor(s.CursorPointer),
						ui.Animate(&ui.Transition{Animation: kit.MotionTokens().Spring.Snappy, Colors: true}),
					).
					Style(s.Dynamic(func() s.Attr {
						t := tokens()
						if compare.Get() {
							return s.Of(
								s.Background(t.SurfaceMuted),
								s.BorderColor(t.Foreground),
								s.TextColor(t.Foreground),
								s.FontWeight(kit.TypeScale.LabelWeight),
							)
						}
						return s.Of(
							s.Background(t.Surface),
							s.BorderColor(t.Border),
							s.TextColor(t.TextSecondary),
							s.Hover(s.BorderColor(t.BorderStrong), s.TextColor(t.Foreground)),
						)
					})).
					OnClick(func() { compare.Set(!compare.Peek()) }).
					Children(func() {
						ui.Icon(lucide.GitCompareArrows()).BaseStyle(s.Size(14), s.NoShrink(true)).AccessHidden(true)
						ui.Text("Compare").BaseStyle(s.FontSize(kit.TypeScale.XS), s.NoWrap(true))
					})

				kit.SegmentedControl(period, kit.Choices{
					Label: "KPI time window",
					Style: []s.Attr{s.Height(32), s.Padding(2), s.Radius(10)},
					Items: []kit.Choice{
						{Label: "7 days", Override: kit.Override{Style: []s.Attr{s.MinHeight(26), s.Height(26), s.Padding(0, 10), s.Radius(8), s.FontSize(kit.TypeScale.XS)}}},
						{Label: "30 days", Override: kit.Override{Style: []s.Attr{s.MinHeight(26), s.Height(26), s.Padding(0, 10), s.Radius(8), s.FontSize(kit.TypeScale.XS)}}},
						{Label: "90 days", Override: kit.Override{Style: []s.Attr{s.MinHeight(26), s.Height(26), s.Padding(0, 10), s.Radius(8), s.FontSize(kit.TypeScale.XS)}}},
					},
				})
			})
		})

		// Overview 2-column grid (6 cards)
		ui.Show(func() bool { return selectedKPI.Get() == "" }, func() {
			ui.Row().BaseStyle(
				s.Direction(s.Horizontal), s.Wrap(true), s.Gap(12), s.Width(s.Fill), s.MinWidth(0),
				ui.Animate(&ui.Transition{Animation: kit.MotionTokens().Spring.Smooth, Opacity: true, Pose: true}),
				s.Enter(s.Opacity(0), s.Y(4)),
				s.Exit(s.Opacity(0)),
			).Children(func() {
				for _, sp := range specs {
					card := sp
					curPeriod := func() kpiPeriodStats {
						idx := max(0, min(len(card.Periods)-1, period.Get()))
						return card.Periods[idx]
					}
					ui.ButtonBase().Role(ui.RoleButton).Label(card.Title).
						BaseStyle(
							s.Direction(s.Vertical), s.Align(s.Stretch),
							s.Grow(1), s.Basis(290), s.MinWidth(240),
							s.Padding(13, 15, 11, 15), s.Gap(8), s.Radius(12), s.BorderWidth(1),
							s.Cursor(s.CursorPointer),
							ui.Animate(&ui.Transition{Animation: kit.MotionTokens().Spring.Snappy, Colors: true}),
						).
						Style(s.Dynamic(func() s.Attr {
							t := tokens()
							return s.Of(
								s.Background(t.Surface),
								s.BorderColor(t.Border),
								s.Hover(s.Background(t.SurfaceMuted), s.BorderColor(t.BorderStrong)),
							)
						})).
						OnClick(func() {
							selectedKPI.Set(card.ID)
						}).
						Children(func() {
							ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill)).Children(func() {
								ui.Text(card.Title).BaseStyle(s.FontSize(kit.TypeScale.SM), s.FontWeight(kit.TypeScale.BodyWeight)).
									Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
								ui.Show(compare.Get, func() {
									ui.Text(func() string { return "vs " + curPeriod().Prior }).
										BaseStyle(s.FontSize(11), s.FontFeatures("tnum"), s.NoWrap(true)).
										Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
								})
							})

							ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Baseline), s.Gap(10), s.Wrap(true)).Children(func() {
								ui.Text(func() string { return curPeriod().Value }).
									BaseStyle(
										s.FontSize(26), s.FontWeight(kit.TypeScale.HeadingWeight),
										s.FontFeatures("tnum"), s.LetterSpacing(-0.5), s.NoWrap(true),
									).
									Style(s.TextColor(func() s.Color { return tokens().Foreground }))

								renderDeltaInline(
									func() string { return curPeriod().Delta },
									func() int { return curPeriod().Dir },
									func() bool { return curPeriod().Positive },
									tokens,
								)
							})

							for pIdx := range 3 {
								pi := pIdx
								ui.Show(func() bool { return period.Get() == pi }, func() {
									kit.Sparkline(card.Periods[pi].Spark, kit.SparklineOptions{
										Label:  card.Title + " trend",
										Tone:   kit.BadgeNeutral,
										Height: 54,
										Area:   true,
										Style:  []s.Attr{s.Width(s.Fill)},
									})
								})
							}
						})
				}
			})
		}, func() {
			// Drilldown expanded view: LineChart (with optional Compare overlay) + breakdown DataTable
			ui.Column().BaseStyle(
				s.Width(s.Fill), s.Gap(16), s.MinWidth(0),
				ui.Animate(&ui.Transition{Animation: kit.MotionTokens().Spring.Smooth, Opacity: true, Pose: true}),
				s.Enter(s.Opacity(0), s.Y(4)),
				s.Exit(s.Opacity(0)),
			).Children(func() {
				// Summary strip for the drilled KPI
				curStats := func() kpiPeriodStats {
					sp := findSpec(selectedKPI.Get())
					idx := max(0, min(len(sp.Periods)-1, period.Get()))
					return sp.Periods[idx]
				}
				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Baseline), s.Justify(s.SpaceBetween), s.Width(s.Fill), s.Wrap(true), s.Gap(12)).Children(func() {
					ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Baseline), s.Gap(12)).Children(func() {
						ui.Text(func() string { return curStats().Value }).
							BaseStyle(s.FontSize(30), s.FontWeight(kit.TypeScale.HeadingWeight), s.FontFeatures("tnum"), s.LetterSpacing(-0.6)).
							Style(s.TextColor(func() s.Color { return tokens().Foreground }))
						renderDeltaInline(
							func() string { return curStats().Delta },
							func() int { return curStats().Dir },
							func() bool { return curStats().Positive },
							tokens,
						)
					})
					ui.Show(compare.Get, func() {
						kit.BadgeWith(func() string {
							idx := max(0, min(2, period.Get()))
							return fmt.Sprintf("Prior %s: %s", periodLabels[idx], curStats().Prior)
						}, kit.BadgeOptions{Tone: kit.BadgeNeutral, Pill: true})
					})
				})

				// Full-width period comparison LineChart
				for _, sp := range specs {
					card := sp
					ui.Show(func() bool { return selectedKPI.Get() == card.ID }, func() {
						for pIdx := range 3 {
							pi := pIdx
							ui.Show(func() bool { return period.Get() == pi }, func() {
								pts := buildLinePoints(card.Periods[pi].Current, card.Periods[pi].Baseline, pi)
								ui.Show(compare.Get, func() {
									kit.LineChart(pts, []kit.LineSeries{
										{Key: "current", Label: "Current (" + periodLabels[pi] + ")"},
										{Key: "prior", Label: "Prior period", Dashed: true},
									}, kit.LineChartOptions{
										Title:    card.Title + " · Period comparison",
										Subtitle: "Click legend pills to isolate current vs prior baseline",
										Unit:     card.Unit,
										Height:   230,
									})
								}, func() {
									kit.LineChart(pts, []kit.LineSeries{
										{Key: "current", Label: "Current (" + periodLabels[pi] + ")"},
									}, kit.LineChartOptions{
										Title:    card.Title + " · " + periodLabels[pi],
										Subtitle: "Enable Compare to overlay the previous period",
										Unit:     card.Unit,
										Height:   230,
									})
								})
							})
						}
					})
				}

				// Breakdown DataTable
				cols := []ui.TableColumn{
					{Title: "Segment", MinWidth: 140, Sortable: true},
					{Title: "Current", Width: 96, Align: s.End, Sortable: true},
					{Title: "Prior", Width: 96, Align: s.End},
					{Title: "Change", Width: 96, Align: s.End},
					{Title: "Share", Width: 76, Align: s.End},
				}
				tbl := kit.DataTable(breakdownMemo, func(r kpiBreakdownRow) string { return r.Segment }, cols, func(r kpiBreakdownRow, col int) {
					switch col {
					case 0:
						ui.Text(r.Segment).BaseStyle(s.FontSize(kit.TypeScale.SM), s.FontWeight(kit.TypeScale.LabelWeight), s.SingleLine(true)).
							Style(s.TextColor(func() s.Color { return tokens().Foreground }))
					case 1:
						ui.Text(r.Current).BaseStyle(s.FontSize(kit.TypeScale.SM), s.FontFeatures("tnum")).
							Style(s.TextColor(func() s.Color { return tokens().Foreground }))
					case 2:
						ui.Text(r.Prior).BaseStyle(s.FontSize(kit.TypeScale.SM), s.FontFeatures("tnum")).
							Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
					case 3:
						tone := kit.BadgeSuccess
						if strings.HasPrefix(r.Change, "-") && selectedKPI.Get() != "churn" {
							tone = kit.BadgeDanger
						}
						kit.BadgeWith(r.Change, kit.BadgeOptions{Tone: tone, Size: kit.Small, Pill: true})
					case 4:
						ui.Text(r.Share).BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontFeatures("tnum")).
							Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
					}
				}, kit.TableOptions{
					Label:     "KPI segment breakdown",
					RowHeight: 42,
					Style:     []s.Attr{s.Width(s.Fill), s.Height(210)},
				})
				tbl.Sort(sortOrder)
			})
		})
	})
}

type uptimeDayStatus uint8

const (
	uptimeOK uptimeDayStatus = iota
	uptimeDegraded
	uptimeOutage
)

type uptimeService struct {
	ID       string
	Name     string
	Uptime   string
	Latency  string
	Days     [30]uptimeDayStatus
	Degraded bool
}

func renderUptimeStatusBlock() {
	tokens := kit.CurrentTokens()
	simDegraded := ui.NewSignal(false)
	selectedSvc := ui.NewSignal(0)
	selectedDay := ui.NewSignal(29)

	services := []uptimeService{
		{ID: "api", Name: "API Gateway", Uptime: "99.99%", Latency: "34 ms"},
		{ID: "infer", Name: "Inference Pool", Uptime: "99.94%", Latency: "118 ms", Degraded: true},
		{ID: "socket", Name: "Realtime Socket", Uptime: "99.98%", Latency: "21 ms"},
		{ID: "hooks", Name: "Webhooks", Uptime: "99.91%", Latency: "64 ms", Degraded: true},
		{ID: "cdn", Name: "Edge CDN", Uptime: "100.0%", Latency: "12 ms"},
	}
	for i := range services {
		for d := range 30 {
			services[i].Days[d] = uptimeOK
		}
	}
	services[1].Days[12] = uptimeDegraded
	services[1].Days[24] = uptimeDegraded
	services[3].Days[18] = uptimeOutage
	services[3].Days[19] = uptimeDegraded

	dayStatusFor := func(svcIdx, dayIdx int) uptimeDayStatus {
		if simDegraded.Get() && services[svcIdx].Degraded && dayIdx == 29 {
			if svcIdx == 1 {
				return uptimeDegraded
			}
			return uptimeOutage
		}
		return services[svcIdx].Days[dayIdx]
	}

	blockFrame(func() {
		blockHeaderBar("Service health", "30-day rolling availability across regional clusters", func() {
			kit.Button(func() string {
				if simDegraded.Get() {
					return "Restore nominal"
				}
				return "Simulate incident"
			}, kit.ButtonOptions{
				Variant: kit.Secondary,
				Size:    kit.Small,
			}).OnClick(func() {
				simDegraded.Set(!simDegraded.Peek())
				selectedSvc.Set(1)
				selectedDay.Set(29)
			})
		})

		ui.Show(simDegraded.Get, func() {
			kit.Banner("Partial service degradation active", kit.NoticeOptions{
				Tone:        kit.WarningTone,
				Description: "Inference Pool elevated queue time and Webhooks retry backlog detected in us-east-1.",
			})
		}, func() {
			kit.Banner("All systems operational", kit.NoticeOptions{
				Tone:        kit.SuccessTone,
				Description: "All 5 core services healthy across 24 edge locations over the last 30 days.",
			})
		})

		ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(10), s.MinWidth(0)).Children(func() {
			for si, svc := range services {
				idx := si
				service := svc
				isDegradedNow := func() bool { return simDegraded.Get() && service.Degraded }

				kit.SurfaceMuted(func() {
					ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill), s.Gap(8)).Children(func() {
						ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8)).Children(func() {
							ui.Text(service.Name).BaseStyle(s.FontSize(kit.TypeScale.SM), s.FontWeight(kit.TypeScale.LabelWeight)).
								Style(s.TextColor(func() s.Color { return tokens().Foreground }))
							ui.Show(isDegradedNow, func() {
								kit.BadgeWith("Degraded", kit.BadgeOptions{Tone: kit.BadgeWarning, Size: kit.Small, Pill: true})
							}, func() {
								kit.BadgeWith("Operational", kit.BadgeOptions{Tone: kit.BadgeSuccess, Size: kit.Small, Pill: true})
							})
						})
						ui.Text(func() string {
							if isDegradedNow() {
								return "99.42% · elevated"
							}
							return service.Uptime + " · " + service.Latency
						}).BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontFeatures("tnum")).
							Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
					})

					// 30-day interactive status bars
					ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(3), s.Width(s.Fill)).Children(func() {
						for d := range 30 {
							dayIdx := d
							isChosen := func() bool { return selectedSvc.Get() == idx && selectedDay.Get() == dayIdx }
							ui.ButtonBase().Role(ui.RoleButton).
								Label(fmt.Sprintf("%s day %d", service.Name, dayIdx+1)).
								BaseStyle(s.Grow(1), s.Height(22), s.Radius(3), s.BorderWidth(1), s.Cursor(s.CursorPointer)).
								Style(s.Dynamic(func() s.Attr {
									t := tokens()
									st := dayStatusFor(idx, dayIdx)
									col := t.Success
									switch st {
									case uptimeDegraded:
										col = t.Warning
									case uptimeOutage:
										col = t.Danger
									}
									border := s.Transparent
									if isChosen() {
										border = t.Foreground
									}
									return s.Of(s.Background(col), s.BorderColor(border), s.Hover(s.Opacity(.82)))
								})).
								OnClick(func() {
									selectedSvc.Set(idx)
									selectedDay.Set(dayIdx)
								})
						}
					})
				}, s.Width(s.Fill), s.Padding(12, 14), s.Gap(8), s.Radius(12))
			}
		})

		// Selected day detail panel
		kit.Surface(func() {
			ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill), s.Wrap(true), s.Gap(8)).Children(func() {
				ui.Text(func() string {
					si := max(0, min(len(services)-1, selectedSvc.Get()))
					di := max(0, min(29, selectedDay.Get()))
					return fmt.Sprintf("%s · Day %d of 30", services[si].Name, di+1)
				}).BaseStyle(s.FontSize(kit.TypeScale.SM), s.FontWeight(kit.TypeScale.LabelWeight)).
					Style(s.TextColor(func() s.Color { return tokens().Foreground }))
				ui.Text(func() string {
					si := max(0, min(len(services)-1, selectedSvc.Get()))
					di := max(0, min(29, selectedDay.Get()))
					switch dayStatusFor(si, di) {
					case uptimeOutage:
						return "98.40% availability · 18m webhook retry stall resolved"
					case uptimeDegraded:
						return "99.65% availability · elevated tail latency (p95 290 ms)"
					default:
						return "100.0% availability · zero incidents · p95 " + services[si].Latency
					}
				}).BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontFeatures("tnum")).
					Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
			})
		}, s.Width(s.Fill), s.Padding(12, 14), s.Radius(12))

		// Recent incidents Timeline
		ui.Text("Recent incidents").BaseStyle(s.FontSize(kit.TypeScale.SM), s.FontWeight(kit.TypeScale.HeadingWeight)).
			Style(s.TextColor(func() s.Color { return tokens().Foreground }))
		kit.Timeline([]kit.TimelineItem{
			{
				ID:          "inc-1",
				Title:       "Inference Pool queue autoscaler lag",
				Time:        "6 days ago",
				Tone:        kit.TimelineWarning,
				Description: "Resolved in 11 minutes by pre-warming GPU worker standby capacity.",
				Expandable:  true,
				Content: func() {
					demoMutedNote("Root cause: cold container image pull during 3.2x traffic burst. Mitigation: pinned regional registry mirror.")
				},
			},
			{
				ID:          "inc-2",
				Title:       "Webhooks delivery backoff in eu-west-1",
				Time:        "12 days ago",
				Tone:        kit.TimelineDanger,
				Description: "Outage lasted 18 minutes; all queued events replayed with zero loss.",
				Expandable:  true,
				Content: func() {
					demoMutedNote("Root cause: TLS handshake timeout against upstream NAT gateway. Mitigation: dual-zone egress failover.")
				},
			},
			{
				ID:          "inc-3",
				Title:       "Scheduled Edge CDN certificate rotation",
				Time:        "21 days ago",
				Tone:        kit.TimelineSuccess,
				Description: "Completed across 24 PoPs with zero dropped connections.",
			},
		}, kit.TimelineOptions{Label: "Incident timeline"})
	})
}

type metricBucketRow struct {
	Bucket   string
	Value    string
	Baseline string
	Delta    string
	Status   string
	Num      float64
}

func renderMetricExplorerBlock() {
	tokens := kit.CurrentTokens()
	metrics := []string{"Request throughput", "P95 latency", "Error rate"}
	metric := ui.NewSignal("Request throughput")
	chartMode := ui.NewSignal(0) // 0=Line, 1=Bar
	rangeIdx := ui.NewSignal(1)  // 0=24h, 1=7d, 2=30d
	sortOrder := ui.NewSignal(ui.SortOrder{})

	type metricSeriesSpec struct {
		Unit string
		Avg  string
		Peak string
		P95  string
		Vals [3][]float64
		Base [3][]float64
	}
	specMap := map[string]metricSeriesSpec{
		"Request throughput": {
			Unit: "req/s", Avg: "2,180 req/s", Peak: "3,420 req/s", P95: "2,980 req/s",
			Vals: [3][]float64{
				{1480, 1620, 1940, 2280, 2640, 2410, 2890, 3120},
				{1640, 1890, 2040, 2380, 2740, 2980, 3420},
				{1420, 1580, 1790, 2110, 2260, 2490, 2820, 3050, 3210, 3420},
			},
			Base: [3][]float64{
				{1320, 1490, 1710, 1990, 2210, 2150, 2480, 2700},
				{1480, 1690, 1820, 2060, 2390, 2610, 2940},
				{1280, 1410, 1590, 1850, 2010, 2180, 2460, 2690, 2840, 3010},
			},
		},
		"P95 latency": {
			Unit: "ms", Avg: "42 ms", Peak: "68 ms", P95: "54 ms",
			Vals: [3][]float64{
				{38, 41, 44, 49, 46, 42, 39, 37},
				{44, 48, 52, 68, 51, 43, 40},
				{51, 49, 47, 45, 58, 52, 46, 44, 41, 39},
			},
			Base: [3][]float64{
				{45, 46, 48, 52, 50, 47, 45, 43},
				{52, 54, 56, 61, 55, 49, 47},
				{56, 55, 53, 52, 54, 51, 49, 48, 46, 44},
			},
		},
		"Error rate": {
			Unit: "%", Avg: "0.18%", Peak: "0.42%", P95: "0.31%",
			Vals: [3][]float64{
				{0.21, 0.19, 0.17, 0.24, 0.18, 0.15, 0.14, 0.13},
				{0.28, 0.22, 0.19, 0.42, 0.21, 0.16, 0.14},
				{0.31, 0.29, 0.25, 0.22, 0.28, 0.21, 0.18, 0.16, 0.15, 0.14},
			},
			Base: [3][]float64{
				{0.26, 0.25, 0.24, 0.28, 0.23, 0.21, 0.20, 0.19},
				{0.32, 0.30, 0.28, 0.35, 0.26, 0.24, 0.22},
				{0.36, 0.34, 0.32, 0.29, 0.31, 0.27, 0.25, 0.23, 0.21, 0.20},
			},
		},
	}

	curSpec := func() metricSeriesSpec {
		if sp, ok := specMap[metric.Get()]; ok {
			return sp
		}
		return specMap[metrics[0]]
	}

	tableRows := ui.NewMemoFunc(func() []metricBucketRow {
		sp := curSpec()
		ri := max(0, min(2, rangeIdx.Get()))
		vals := sp.Vals[ri]
		base := sp.Base[ri]
		rows := make([]metricBucketRow, len(vals))
		for i, v := range vals {
			b := base[i]
			diff := v - b
			status := "Healthy"
			if metric.Get() == "Error rate" && v > 0.30 {
				status = "Elevated"
			} else if metric.Get() == "P95 latency" && v > 60 {
				status = "Elevated"
			}
			rows[i] = metricBucketRow{
				Bucket:   fmt.Sprintf("Window %02d", i+1),
				Value:    fmt.Sprintf("%.2g %s", v, sp.Unit),
				Baseline: fmt.Sprintf("%.2g %s", b, sp.Unit),
				Delta:    fmt.Sprintf("%+.2g", diff),
				Status:   status,
				Num:      v,
			}
			if v >= 10 {
				rows[i].Value = fmt.Sprintf("%.0f %s", v, sp.Unit)
				rows[i].Baseline = fmt.Sprintf("%.0f %s", b, sp.Unit)
				rows[i].Delta = fmt.Sprintf("%+.0f", diff)
			}
		}
		return kit.TableRows(rows, nil, sortOrder.Get(), func(col string, a, b metricBucketRow) int {
			switch col {
			case "Window":
				return strings.Compare(a.Bucket, b.Bucket)
			case "Observed":
				return cmp.Compare(a.Num, b.Num)
			default:
				return 0
			}
		})
	}, nil)

	blockFrame(func() {
		blockHeaderBar("Metric explorer", "Inspect live telemetry across chart modes and aggregation windows", func() {
			kit.Select(metric, metrics, kit.SelectOptions{
				Label:   "Select metric",
				Trigger: kit.Override{Style: []s.Attr{s.MinWidth(175)}},
			})
			kit.SegmentedControl(chartMode, kit.Choices{
				Label: "Chart style",
				Style: []s.Attr{s.Height(32), s.Padding(2), s.Radius(10)},
				Items: []kit.Choice{
					{Label: "Line", Override: kit.Override{Style: []s.Attr{s.MinHeight(26), s.Height(26), s.Padding(0, 10), s.Radius(8), s.FontSize(kit.TypeScale.XS)}}},
					{Label: "Bar", Override: kit.Override{Style: []s.Attr{s.MinHeight(26), s.Height(26), s.Padding(0, 10), s.Radius(8), s.FontSize(kit.TypeScale.XS)}}},
				},
			})
			kit.SegmentedControl(rangeIdx, kit.Choices{
				Label: "Time range",
				Style: []s.Attr{s.Height(32), s.Padding(2), s.Radius(10)},
				Items: []kit.Choice{
					{Label: "24h", Override: kit.Override{Style: []s.Attr{s.MinHeight(26), s.Height(26), s.Padding(0, 8), s.Radius(8), s.FontSize(kit.TypeScale.XS)}}},
					{Label: "7d", Override: kit.Override{Style: []s.Attr{s.MinHeight(26), s.Height(26), s.Padding(0, 8), s.Radius(8), s.FontSize(kit.TypeScale.XS)}}},
					{Label: "30d", Override: kit.Override{Style: []s.Attr{s.MinHeight(26), s.Height(26), s.Padding(0, 8), s.Radius(8), s.FontSize(kit.TypeScale.XS)}}},
				},
			})
		})

		ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Wrap(true), s.Gap(12), s.Width(s.Fill)).Children(func() {
			kit.StatCard("Rolling mean", func() string { return curSpec().Avg }, kit.StatOptions{
				Caption: "Selected metric average",
				Card:    kit.CardOptions{Style: []s.Attr{s.Grow(1), s.Basis(180), s.Padding(14)}},
			})
			kit.StatCard("Observed peak", func() string { return curSpec().Peak }, kit.StatOptions{
				Caption: "Highest bucket sample",
				Card:    kit.CardOptions{Style: []s.Attr{s.Grow(1), s.Basis(180), s.Padding(14)}},
			})
			kit.StatCard("95th percentile", func() string { return curSpec().P95 }, kit.StatOptions{
				Caption: "Steady-state envelope",
				Card:    kit.CardOptions{Style: []s.Attr{s.Grow(1), s.Basis(180), s.Padding(14)}},
			})
		})

		for _, mName := range metrics {
			name := mName
			sp := specMap[name]
			ui.Show(func() bool { return metric.Get() == name }, func() {
				for rIdx := range 3 {
					ri := rIdx
					ui.Show(func() bool { return rangeIdx.Get() == ri }, func() {
						vals := sp.Vals[ri]
						base := sp.Base[ri]
						ui.Show(func() bool { return chartMode.Get() == 0 }, func() {
							pts := make([]kit.LinePoint, len(vals))
							for i := range vals {
								lbl := fmt.Sprintf("T%d", i+1)
								pts[i] = kit.LinePoint{Label: lbl, AxisLabel: lbl, Values: map[string]float64{"val": vals[i], "base": base[i]}}
							}
							kit.LineChart(pts, []kit.LineSeries{
								{Key: "val", Label: name},
								{Key: "base", Label: "Baseline", Dashed: true},
							}, kit.LineChartOptions{
								Title:  name,
								Unit:   sp.Unit,
								Height: 210,
							})
						}, func() {
							bars := make([]kit.BarDatum, len(vals))
							for i := range vals {
								bars[i] = kit.BarDatum{Label: fmt.Sprintf("T%d", i+1), Value: vals[i]}
							}
							kit.BarChart(bars, kit.BarChartOptions{
								Title:       name,
								Unit:        sp.Unit,
								ShowAverage: true,
								Height:      210,
							})
						})
					})
				}
			})
		}

		cols := []ui.TableColumn{
			{Title: "Window", MinWidth: 120, Sortable: true},
			{Title: "Observed", Width: 110, Align: s.End, Sortable: true},
			{Title: "Baseline", Width: 110, Align: s.End},
			{Title: "Delta", Width: 86, Align: s.End},
			{Title: "Status", Width: 96, Align: s.End},
		}
		tbl := kit.DataTable(tableRows, func(r metricBucketRow) string { return r.Bucket }, cols, func(r metricBucketRow, col int) {
			switch col {
			case 0:
				ui.Text(r.Bucket).BaseStyle(s.FontSize(kit.TypeScale.SM), s.FontWeight(kit.TypeScale.LabelWeight)).
					Style(s.TextColor(func() s.Color { return tokens().Foreground }))
			case 1:
				ui.Text(r.Value).BaseStyle(s.FontSize(kit.TypeScale.SM), s.FontFeatures("tnum")).
					Style(s.TextColor(func() s.Color { return tokens().Foreground }))
			case 2:
				ui.Text(r.Baseline).BaseStyle(s.FontSize(kit.TypeScale.SM), s.FontFeatures("tnum")).
					Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
			case 3:
				ui.Text(r.Delta).BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontFeatures("tnum")).
					Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
			case 4:
				tone := kit.BadgeSuccess
				if r.Status != "Healthy" {
					tone = kit.BadgeWarning
				}
				kit.BadgeWith(r.Status, kit.BadgeOptions{Tone: tone, Size: kit.Small, Pill: true})
			}
		}, kit.TableOptions{
			Label:     "Metric buckets",
			RowHeight: 40,
			Style:     []s.Attr{s.Width(s.Fill), s.Height(210)},
		})
		tbl.Sort(sortOrder)
	})
}

type accountHealthRow struct {
	ID      string
	Name    string
	Plan    string
	Seats   string
	Health  string
	Renewal string
}

func renderAccountHealthBlock() {
	tokens := kit.CurrentTokens()
	accounts := []accountHealthRow{
		{"acc-1", "Northstar Labs", "Enterprise", "84 / 100", "Healthy", "Oct 14"},
		{"acc-2", "Helios Robotics", "Enterprise", "48 / 50", "At risk", "Sep 28"},
		{"acc-3", "Kestrel Systems", "Growth", "24 / 30", "Healthy", "Nov 02"},
		{"acc-4", "Vesper Media", "Growth", "7 / 25", "Critical", "Sep 19"},
		{"acc-5", "Boreal Analytics", "Enterprise", "112 / 120", "Healthy", "Dec 01"},
		{"acc-6", "Cinder AI", "Starter", "4 / 10", "At risk", "Oct 05"},
	}

	query := ui.NewSignal("")
	filters := ui.NewSignalFunc([]kit.FilterChip(nil), nil)
	sortOrder := ui.NewSignal(ui.SortOrder{})

	filtered := ui.NewMemoFunc(func() []accountHealthRow {
		q := strings.ToLower(strings.TrimSpace(query.Get()))
		active := filters.Get()
		return kit.TableRows(accounts, func(row accountHealthRow) bool {
			if q != "" && !strings.Contains(strings.ToLower(row.Name+" "+row.Plan+" "+row.Health), q) {
				return false
			}
			for _, f := range active {
				if f.ID == "health" && row.Health != f.Value {
					return false
				}
				if f.ID == "plan" && row.Plan != f.Value {
					return false
				}
			}
			return true
		}, sortOrder.Get(), func(col string, a, b accountHealthRow) int {
			switch col {
			case "Account":
				return strings.Compare(a.Name, b.Name)
			case "Health":
				return strings.Compare(a.Health, b.Health)
			default:
				return 0
			}
		})
	}, nil)

	blockFrame(func() {
		ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Wrap(true), s.Gap(14), s.Width(s.Fill), s.Align(s.Stretch)).Children(func() {
			kit.DonutChart([]kit.DonutSlice{
				{Key: "healthy", Label: "Healthy", Value: 184},
				{Key: "risk", Label: "At risk", Value: 38},
				{Key: "critical", Label: "Critical", Value: 12},
			}, kit.DonutChartOptions{
				Title:      "Account health",
				Subtitle:   "234 active customer workspaces",
				TotalLabel: "Accounts",
				Size:       164,
				Style:      []s.Attr{s.Grow(1), s.Basis(320), s.MinWidth(260)},
			})

			healthyPct := ui.NewSignal(79.0)
			seatPct := ui.NewSignal(86.0)
			onboardPct := ui.NewSignal(92.0)
			kit.Card("Portfolio thresholds", kit.CardOptions{
				Description: "Adoption and retention targets across cohorts",
				Style:       []s.Attr{s.Grow(1), s.Basis(280), s.MinWidth(240)},
			}, func() {
				kit.UsageMeter(healthyPct, kit.UsageMeterOptions{Label: "Healthy share", Max: 100, WarnAt: 0.90, DangerAt: 0.98})
				kit.UsageMeter(seatPct, kit.UsageMeterOptions{Label: "Seat utilization", Max: 100, WarnAt: 0.85, DangerAt: 0.96})
				kit.UsageMeter(onboardPct, kit.UsageMeterOptions{Label: "Onboarding completion", Max: 100})
			})
		})

		kit.FilterToolbar(filters, kit.FilterToolbarOptions{
			Label:  "Account filters",
			Query:  query,
			Search: kit.InputOptions{Label: "Filter accounts", Placeholder: "Search accounts..."},
			Fields: []kit.FilterField{
				{
					ID: "health", Label: "Health",
					Options: []kit.FilterOption{
						{Value: "Healthy"},
						{Value: "At risk"},
						{Value: "Critical"},
					},
				},
				{
					ID: "plan", Label: "Plan",
					Options: []kit.FilterOption{
						{Value: "Enterprise"},
						{Value: "Growth"},
						{Value: "Starter"},
					},
				},
			},
			ResultCount: func() string { return fmt.Sprintf("%d shown", len(filtered.Get())) },
		})

		cols := []ui.TableColumn{
			{Title: "Account", MinWidth: 150, Sortable: true},
			{Title: "Plan", Width: 96},
			{Title: "Seats", Width: 90, Align: s.End},
			{Title: "Health", Width: 96, Sortable: true},
			{Title: "Renewal", Width: 76, Align: s.End},
			{Title: "Action", Width: 84, Align: s.End},
		}
		tbl := kit.DataTable(filtered, func(r accountHealthRow) string { return r.ID }, cols, func(r accountHealthRow, col int) {
			switch col {
			case 0:
				ui.Text(r.Name).BaseStyle(s.FontSize(kit.TypeScale.SM), s.FontWeight(kit.TypeScale.LabelWeight), s.SingleLine(true)).
					Style(s.TextColor(func() s.Color { return tokens().Foreground }))
			case 1:
				ui.Text(r.Plan).BaseStyle(s.FontSize(kit.TypeScale.SM)).
					Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
			case 2:
				ui.Text(r.Seats).BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontFeatures("tnum")).
					Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
			case 3:
				tone := kit.BadgeSuccess
				if r.Health == "At risk" {
					tone = kit.BadgeWarning
				} else if r.Health == "Critical" {
					tone = kit.BadgeDanger
				}
				kit.BadgeWith(r.Health, kit.BadgeOptions{Tone: tone, Size: kit.Small, Pill: true})
			case 4:
				ui.Text(r.Renewal).BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontFeatures("tnum")).
					Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
			case 5:
				kit.Button("Review", kit.ButtonOptions{
					Variant: kit.Ghost,
					Size:    kit.Small,
					Override: kit.Override{
						Style: []s.Attr{s.MinHeight(26), s.Height(26), s.Padding(0, 8), s.Radius(8)},
					},
				}).OnClick(notifyAction("Opened health playbook for " + r.Name))
			}
		}, kit.TableOptions{
			Label:     "Account health directory",
			RowHeight: 44,
			Style:     []s.Attr{s.Width(s.Fill), s.Height(250)},
			Empty: func() {
				kit.EmptyState("No matching accounts", kit.NoticeOptions{
					Description: "Clear active filters to view all customer accounts.",
				})
			},
		})
		tbl.Sort(sortOrder)
	})
}

func analyticsBlocks() []*docPage {
	return []*docPage{
		{
			ID:       "KpiDrilldown",
			Title:    "KPI drilldown",
			Summary:  "KPI cards that expand into a full detail chart with period comparison and a breakdown table, then fold back.",
			Keywords: "kpi drilldown analytics sparkline compare chart table",
			Filename: "kpi_drilldown.go",
			WhenToUse: []string{
				"Present executive metrics as scannable Sparkline cards while preserving one-click drilldown to time-series comparison and segment breakdowns.",
			},
			Code: `period := ui.NewSignal(1) // 0=7d, 1=30d, 2=90d
compare := ui.NewSignal(false)
selectedKPI := ui.NewSignal("")

ui.Show(func() bool { return selectedKPI.Get() == "" }, func() {
	for _, card := range specs {
		kit.Sparkline(card.Periods[1].Spark, kit.SparklineOptions{Area: true, Height: 54})
	}
}, func() {
	kit.LineChart(points, series, kit.LineChartOptions{Title: "Period comparison", Height: 230})
	kit.DataTable(rows, keyFn, cols, cellFn, kit.TableOptions{Label: "Breakdown"})
})`,
			Preview: func(_ int) { renderKPIDrilldownBlock() },
		},
		{
			ID:       "UptimeStatus",
			Title:    "Uptime status",
			Summary:  "Service availability matrix with 30-day clickable status bars, day-level incident inspection, and expandable incident timeline.",
			Keywords: "uptime status availability sla timeline incident banner",
			Filename: "uptime_status.go",
			WhenToUse: []string{
				"Communicate live service health, 30-day SLA history, and postmortem incident timelines in status pages or ops consoles.",
			},
			Code: `kit.Banner("All systems operational", kit.NoticeOptions{Tone: kit.NoticeSuccess})
kit.Timeline(incidents, kit.TimelineOptions{Label: "Incident timeline"})`,
			Preview: func(_ int) { renderUptimeStatusBlock() },
		},
		{
			ID:       "MetricExplorer",
			Title:    "Metric explorer",
			Summary:  "Interactive telemetry workspace switching between metrics, Line/Bar visualizations, time ranges, and sortable bucket rows.",
			Keywords: "metric explorer telemetry linechart barchart statcard datatable",
			Filename: "metric_explorer.go",
			WhenToUse: []string{
				"Give engineers a self-serve slice of throughput, latency, and error metrics without navigating across separate dashboards.",
			},
			Code: `kit.Select(metric, metrics, kit.SelectOptions{Label: "Select metric"})
kit.SegmentedControl(chartMode, kit.Choices{Items: []kit.Choice{{Label: "Line"}, {Label: "Bar"}}})
kit.LineChart(points, series, kit.LineChartOptions{Title: "Throughput", Height: 210})`,
			Preview: func(_ int) { renderMetricExplorerBlock() },
		},
		{
			ID:       "AccountHealth",
			Title:    "Account health",
			Summary:  "Customer health distribution DonutChart, threshold UsageMeters, and FilterToolbar-driven DataTable with quick playbooks.",
			Keywords: "account health donutchart usagemeter filtertoolbar datatable",
			Filename: "account_health.go",
			WhenToUse: []string{
				"Combine portfolio-level health distribution with filterable account-level renewal risk triage.",
			},
			Code: `kit.DonutChart(slices, kit.DonutChartOptions{Title: "Account health", TotalLabel: "Accounts"})
kit.FilterToolbar(filters, kit.FilterToolbarOptions{Query: query, Fields: fields})
kit.DataTable(filtered, keyFn, cols, cellFn, kit.TableOptions{Label: "Accounts"})`,
			Preview: func(_ int) { renderAccountHealthBlock() },
		},
	}
}
