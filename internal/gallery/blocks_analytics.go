package gallery

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygostack/table"
	"github.com/Cyenoch/mygoui/stacktable"
	kit "github.com/Cyenoch/mygoui/uiarc"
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

	selectedSegment := ui.NewSignal("")
	drawerOpen := ui.NewSignal(false)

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
					}).OnClick(func() {
						drawerOpen.Set(false)
						selectedKPI.Set("")
					})
					ui.Text(func() string { return findSpec(selectedKPI.Get()).Title }).
						BaseStyle(s.FontSize(15), s.FontWeight(kit.TypeScale.HeadingWeight), s.SingleLine(true)).
						Style(s.TextColor(func() s.Color { return tokens().Foreground }))
				})
			})

			ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Wrap(true), s.MinWidth(0), s.MaxWidth(s.Fill)).Children(func() {
				galleryTogglePill(compare, "Compare", lucide.GitCompareArrows, s.Height(32), s.MinHeight(32), s.Radius(10))
				blockSegmentedControl(period, "KPI time window", "7 days", "30 days", "90 days")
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
					galleryKPICard(galleryKPICardOptions{
						Title:    card.Title,
						Value:    func() string { return curPeriod().Value },
						Delta:    func() string { return curPeriod().Delta },
						Dir:      func() int { return curPeriod().Dir },
						Positive: func() bool { return curPeriod().Positive },
						Basis:    290,
						MinWidth: 240,
						OnClick: func() {
							selectedSegment.Set("")
							selectedKPI.Set(card.ID)
						},
						Body: func() {
							galleryKeyedView(func() string {
								return fmt.Sprintf("%d", max(0, min(2, period.Get())))
							}, func(_ string) {
								pi := max(0, min(2, period.Peek()))
								kit.Sparkline(card.Periods[pi].Spark, kit.SparklineOptions{
									Label:  card.Title + " trend",
									Tone:   kit.BadgeNeutral,
									Height: 54,
									Area:   true,
									Style:  []s.Attr{s.Width(s.Fill)},
								})
							})
						},
					})
				}
			})
		}, func() {
			// Drilldown expanded view: LineChart (with optional Compare overlay) + clickable breakdown DataTable
			ui.Column().BaseStyle(
				s.Width(s.Fill), s.Gap(16), s.MinWidth(0),
				ui.Animate(&ui.Transition{Animation: kit.MotionTokens().Spring.Smooth, Opacity: true, Pose: true}),
				s.Enter(s.Opacity(0), s.Y(4)),
				s.Exit(s.Opacity(0)),
			).Children(func() {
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

				galleryKeyedView(func() string {
					return fmt.Sprintf("%s:%d:%v", selectedKPI.Get(), period.Get(), compare.Get())
				}, func(_ string) {
					card := findSpec(selectedKPI.Peek())
					pi := max(0, min(2, period.Peek()))
					pts := buildLinePoints(card.Periods[pi].Current, card.Periods[pi].Baseline, pi)
					series := []kit.LineSeries{{Key: "current", Label: "Current (" + periodLabels[pi] + ")"}}
					title := card.Title + " · " + periodLabels[pi]
					subtitle := "Enable Compare to overlay the previous period"
					if compare.Peek() {
						series = append(series, kit.LineSeries{Key: "prior", Label: "Prior period", Dashed: true})
						title = card.Title + " · Period comparison"
						subtitle = "Click legend pills to isolate current vs prior baseline"
					}
					kit.LineChart(pts, series, kit.LineChartOptions{
						Title:    title,
						Subtitle: subtitle,
						Unit:     card.Unit,
						Height:   230,
					})
				})

				cols := []ui.TableColumn{
					{Title: "Segment", MinWidth: 140, Sortable: true},
					{Title: "Current", Width: 96, Align: s.End, Sortable: true},
					{Title: "Prior", Width: 96, Align: s.End},
					{Title: "Change", Width: 96, Align: s.End},
					{Title: "Share", Width: 76, Align: s.End},
				}
				breakdownIDs := ui.NewMemoFunc(func() []string {
					rows := breakdownMemo.Get()
					out := make([]string, len(rows))
					for i, r := range rows {
						out[i] = r.Segment
					}
					return out
				}, slices.Equal[[]string])
				tbl := galleryIDTable(breakdownIDs, cols, func(seg string, col int) {
					var r kpiBreakdownRow
					for _, row := range breakdownMemo.Peek() {
						if row.Segment == seg {
							r = row
							break
						}
					}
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
						if r.Change == "0.0%" || r.Change == "0.0 pts" {
							tone = kit.BadgeNeutral
						} else if strings.HasPrefix(r.Change, "-") && selectedKPI.Get() != "churn" {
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
				tbl.Sort(sortOrder).Select(selectedSegment).OnActivate(func(seg string) {
					selectedSegment.Set(seg)
					drawerOpen.Set(true)
				})

				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill)).Children(func() {
					demoMutedNote("Select or double-click any segment row to inspect 6-month trajectory and top accounts.")
					kit.Button("Inspect segment", kit.ButtonOptions{Variant: kit.Secondary, Size: kit.Small}).
						Disabled(func() bool { return selectedSegment.Get() == "" }).
						OnClick(func() { drawerOpen.Set(true) })
				})
			})
		})

		kit.Drawer(drawerOpen, kit.ModalOptions{
			Title: "Segment breakdown",
			Label: "Segment detail drawer",
			Style: []s.Attr{s.Width(380), s.MaxWidth(s.Percent(92))},
		}, func() {
			sp := findSpec(selectedKPI.Get())
			segName := selectedSegment.Get()
			if segName == "" && len(sp.Rows) > 0 {
				segName = sp.Rows[0].Segment
			}
			var row kpiBreakdownRow
			for _, r := range sp.Rows {
				if r.Segment == segName {
					row = r
					break
				}
			}
			ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(14)).Children(func() {
				ui.Text(sp.Title+" · "+row.Segment).BaseStyle(s.FontSize(16), s.FontWeight(kit.TypeScale.HeadingWeight)).
					Style(s.TextColor(func() s.Color { return tokens().Foreground }))
				kit.PropertyList(func() {
					kit.KeyValue("Current period", row.Current, kit.Override{})
					kit.Separator()
					kit.KeyValue("Prior period", row.Prior, kit.Override{})
					kit.Separator()
					kit.KeyValue("Period delta", row.Change, kit.Override{})
					kit.Separator()
					kit.KeyValue("Portfolio share", row.Share, kit.Override{})
				})
				kit.SurfaceMuted(func() {
					ui.Text("6-month trend").BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontWeight(kit.TypeScale.LabelWeight)).
						Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
					kit.Sparkline([]float64{row.NumVal * 0.84, row.NumVal * 0.88, row.NumVal * 0.91, row.NumVal * 0.94, row.NumVal * 0.97, row.NumVal}, kit.SparklineOptions{
						Label:  row.Segment + " 6-month trend",
						Tone:   kit.BadgeSuccess,
						Height: 64,
						Area:   true,
						Style:  []s.Attr{s.Width(s.Fill)},
					})
				}, s.Width(s.Fill), s.Padding(12), s.Gap(8), s.Radius(12))
				kit.SurfaceMuted(func() {
					ui.Text("Top contributing accounts").BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontWeight(kit.TypeScale.LabelWeight)).
						Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
					for i, acct := range []string{"Northstar Labs", "Boreal Analytics", "Kestrel Systems"} {
						kit.KeyValue(fmt.Sprintf("%d. %s", i+1, acct), fmt.Sprintf("%.1f%% share", 42.0-float64(i)*11.5), kit.Override{})
					}
				}, s.Width(s.Fill), s.Padding(12), s.Gap(8), s.Radius(12))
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
	ID         string
	Name       string
	Uptime     string
	Latency    string
	Days       [30]uptimeDayStatus
	P95History []float64
	Degraded   bool
}

func renderUptimeStatusBlock() {
	tokens := kit.CurrentTokens()
	simDegraded := ui.NewSignal(false)
	selectedSvc := ui.NewSignal(0)
	selectedDay := ui.NewSignal(29)
	reportOpen := ui.NewSignal(false)
	incTitle := ui.NewSignal("")
	incService := ui.NewSignal("Inference Pool")
	incSeverity := ui.NewSignal("Warning")
	incErr := ui.NewSignal("")
	incSeq := 3

	incidents := ui.NewSignalFunc([]kit.TimelineItem{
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
	}, nil)

	services := []uptimeService{
		{ID: "api", Name: "API Gateway", Uptime: "99.99%", Latency: "34 ms", P95History: []float64{33, 35, 34, 36, 33, 32, 34, 35, 34, 33, 34, 36, 35, 34, 34}},
		{ID: "infer", Name: "Inference Pool", Uptime: "99.94%", Latency: "118 ms", Degraded: true, P95History: []float64{98, 104, 110, 128, 114, 108, 112, 118, 146, 121, 115, 112, 119, 124, 118}},
		{ID: "socket", Name: "Realtime Socket", Uptime: "99.98%", Latency: "21 ms", P95History: []float64{20, 21, 22, 20, 19, 21, 22, 21, 20, 21, 20, 22, 21, 20, 21}},
		{ID: "hooks", Name: "Webhooks", Uptime: "99.91%", Latency: "64 ms", Degraded: true, P95History: []float64{58, 61, 63, 66, 60, 62, 68, 72, 190, 94, 66, 64, 63, 65, 64}},
		{ID: "cdn", Name: "Edge CDN", Uptime: "100.0%", Latency: "12 ms", P95History: []float64{12, 11, 12, 13, 12, 12, 11, 12, 12, 13, 12, 11, 12, 12, 12}},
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
			kit.Button("Report incident", kit.ButtonOptions{
				Variant: kit.Secondary,
				Size:    kit.Small,
			}).OnClick(func() {
				incTitle.Set("")
				incErr.Set("")
				reportOpen.Set(true)
			})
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
			kit.Alert("Partial service degradation active", kit.NoticeOptions{
				Tone:        kit.WarningTone,
				Description: "Inference Pool queue latency elevated in us-east-1.",
			})
		}, func() {
			kit.Alert("All systems operational", kit.NoticeOptions{
				Tone:        kit.SuccessTone,
				Description: "All 5 core services healthy across 24 edge locations.",
			})
		})

		ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(10), s.MinWidth(0)).Children(func() {
			for si, svc := range services {
				idx := si
				service := svc
				isDegradedNow := func() bool { return simDegraded.Get() && service.Degraded }

				kit.SurfaceMuted(func() {
					ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill), s.Gap(8)).Children(func() {
						ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Grow(1), s.MinWidth(0)).Children(func() {
							ui.Text(service.Name).BaseStyle(s.FontSize(kit.TypeScale.SM), s.FontWeight(kit.TypeScale.LabelWeight), s.SingleLine(true), s.MinWidth(0)).
								Style(s.TextColor(func() s.Color { return tokens().Foreground }))
							ui.Text(func() string {
								if isDegradedNow() {
									return "Degraded"
								}
								return "Operational"
							}).BaseStyle(s.FontSize(11), s.FontWeight(kit.TypeScale.LabelWeight), s.Padding(2, 7), s.Radius(999), s.NoShrink(true)).
								Style(s.Dynamic(func() s.Attr {
									t := tokens()
									if isDegradedNow() {
										return s.Of(s.Background(t.Warning.Alpha(0.16)), s.TextColor(t.Warning))
									}
									return s.Of(s.Background(t.Success.Alpha(0.16)), s.TextColor(t.Success))
								}))
						})
						ui.Text(func() string {
							if isDegradedNow() {
								return "99.42% · elevated"
							}
							return service.Uptime + " · " + service.Latency
						}).BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontFeatures("tnum"), s.NoShrink(true)).
							Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
					})

					// 30-day interactive status bars inside horizontal FadeEdges container for narrow viewports
					galleryHorizontalScroll(service.Name+" 30-day uptime bars", s.Palette.SurfaceHover, func() {
						ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(3), s.Width(s.Fill), s.MinWidth(320)).Children(func() {
							for d := range 30 {
								dayIdx := d
								isChosen := func() bool { return selectedSvc.Get() == idx && selectedDay.Get() == dayIdx }
								ui.ButtonBase().Role(ui.RoleButton).
									Label(fmt.Sprintf("%s day %d", service.Name, dayIdx+1)).
									BaseStyle(s.Grow(1), s.MinWidth(8), s.Height(22), s.Radius(3), s.BorderWidth(1), s.Cursor(s.CursorPointer)).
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
					})
				}, s.Width(s.Fill), s.Padding(12, 14), s.Gap(8), s.Radius(12))
			}
		})

		// Selected day detail panel + 30-day p95 latency Sparkline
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
			galleryKeyedView(func() string {
				return fmt.Sprintf("svc:%d", max(0, min(len(services)-1, selectedSvc.Get())))
			}, func(_ string) {
				si := max(0, min(len(services)-1, selectedSvc.Peek()))
				kit.Sparkline(services[si].P95History, kit.SparklineOptions{
					Label:  services[si].Name + " p95 latency",
					Tone:   kit.BadgeInfo,
					Height: 42,
					Area:   true,
					Style:  []s.Attr{s.Width(s.Fill)},
				})
			})
		}, s.Width(s.Fill), s.Padding(12, 14), s.Gap(8), s.Radius(12))

		// Recent incidents Timeline
		ui.Text("Recent incidents").BaseStyle(s.FontSize(kit.TypeScale.SM), s.FontWeight(kit.TypeScale.HeadingWeight)).
			Style(s.TextColor(func() s.Color { return tokens().Foreground }))
		galleryKeyedView(func() string {
			return fmt.Sprintf("inc:%d", len(incidents.Get()))
		}, func(_ string) {
			kit.Timeline(incidents.Peek(), kit.TimelineOptions{Label: "Incident timeline"})
		})

		kit.Dialog(reportOpen, kit.ModalOptions{
			Title:       "Report service incident",
			Description: "Log a live availability or latency event to the status timeline.",
			Label:       "Report incident dialog",
			Style:       []s.Attr{s.Width(420), s.MaxWidth(s.Percent(92))},
			Footer: func() {
				kit.Button("Cancel", kit.ButtonOptions{Variant: kit.Secondary}).OnClick(func() { reportOpen.Set(false) })
				kit.Button("Publish incident", kit.ButtonOptions{Variant: kit.Primary}).OnClick(func() {
					title := strings.TrimSpace(incTitle.Peek())
					if title == "" {
						incErr.Set("Enter a short incident summary.")
						return
					}
					incErr.Set("")
					tone := kit.TimelineWarning
					if incSeverity.Peek() == "Outage" {
						tone = kit.TimelineDanger
					}
					incSeq++
					cur := incidents.Peek()
					next := make([]kit.TimelineItem, 0, len(cur)+1)
					next = append(next, kit.TimelineItem{
						ID:          fmt.Sprintf("inc-%d", incSeq),
						Title:       incService.Peek() + ": " + title,
						Time:        "Just now",
						Tone:        tone,
						Description: fmt.Sprintf("Severity: %s · Investigating telemetry and regional edge logs.", incSeverity.Peek()),
					})
					next = append(next, cur...)
					incidents.Set(next)
					simDegraded.Set(true)
					reportOpen.Set(false)
					ui.Current().AddToast(ui.Toast{Title: "Published incident to timeline"})
				})
			},
		}, func() {
			ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(12)).Children(func() {
				kit.Field("Affected service", kit.FieldOptions{}, func() {
					kit.Select(incService, []string{"API Gateway", "Inference Pool", "Realtime Socket", "Webhooks", "Edge CDN"}, kit.SelectOptions{Label: "Affected service"})
				})
				kit.Field("Severity", kit.FieldOptions{}, func() {
					kit.Select(incSeverity, []string{"Warning", "Outage"}, kit.SelectOptions{Label: "Incident severity"})
				})
				kit.Field("Summary", kit.FieldOptions{}, func() {
					kit.TextInput(incTitle, kit.InputOptions{Label: "Incident summary", Placeholder: "e.g. Elevated 502 rate in us-east-1"})
				})
				renderFieldError(incErr)
			})
		})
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
	elevatedOnly := ui.NewSignal(false)
	selectedWindow := ui.NewSignal("")
	sortOrder := ui.NewSignal(ui.SortOrder{})

	type metricSeriesSpec struct {
		Unit string
		Avg  [3]string // 24h, 7d, 30d
		Peak [3]string
		P95  [3]string
		Vals [3][]float64
		Base [3][]float64
	}
	specMap := map[string]metricSeriesSpec{
		"Request throughput": {
			Unit: "req/s",
			Avg:  [3]string{"2,324 req/s", "2,443 req/s", "2,389 req/s"},
			Peak: [3]string{"3,120 req/s", "3,420 req/s", "3,420 req/s"},
			P95:  [3]string{"2,890 req/s", "2,980 req/s", "3,210 req/s"},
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
			Unit: "ms",
			Avg:  [3]string{"42 ms", "49 ms", "47 ms"},
			Peak: [3]string{"49 ms", "68 ms", "58 ms"},
			P95:  [3]string{"46 ms", "62 ms", "55 ms"},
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
			Unit: "%",
			Avg:  [3]string{"0.18%", "0.23%", "0.22%"},
			Peak: [3]string{"0.24%", "0.42%", "0.31%"},
			P95:  [3]string{"0.21%", "0.36%", "0.29%"},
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
	curRange := func() int { return max(0, min(2, rangeIdx.Get())) }

	tableRows := ui.NewMemoFunc(func() []metricBucketRow {
		sp := curSpec()
		ri := curRange()
		vals := sp.Vals[ri]
		base := sp.Base[ri]
		rows := make([]metricBucketRow, len(vals))
		for i, v := range vals {
			b := base[i]
			diff := v - b
			status := "Healthy"
			if metric.Get() == "Error rate" && v > 0.25 {
				status = "Elevated"
			} else if metric.Get() == "P95 latency" && v > 50 {
				status = "Elevated"
			} else if metric.Get() == "Request throughput" && v > 2900 {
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
		onlyEl := elevatedOnly.Get()
		return kit.TableRows(rows, func(r metricBucketRow) bool {
			return !onlyEl || r.Status == "Elevated"
		}, sortOrder.Get(), func(col string, a, b metricBucketRow) int {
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
			galleryTogglePill(elevatedOnly, "Elevated only", lucide.AlertTriangle, s.Height(32), s.MinHeight(32))
			blockSegmentedControl(chartMode, "Chart style", "Line", "Bar")
			blockSegmentedControl(rangeIdx, "Time range", "24h", "7d", "30d")
		})

		galleryStatStrip([]galleryStatItem{
			{Label: "Rolling mean", Value: func() string { return curSpec().Avg[curRange()] }, Caption: "Selected metric average", Basis: 180},
			{Label: "Observed peak", Value: func() string { return curSpec().Peak[curRange()] }, Caption: "Highest bucket sample", Basis: 180},
			{Label: "95th percentile", Value: func() string { return curSpec().P95[curRange()] }, Caption: "Steady-state envelope", Basis: 180},
		})

		galleryKeyedView(func() string {
			return fmt.Sprintf("%s:%d:%d", metric.Get(), curRange(), chartMode.Get())
		}, func(_ string) {
			name := metric.Peek()
			sp := specMap[name]
			if sp.Unit == "" {
				sp = specMap[metrics[0]]
			}
			ri := max(0, min(2, rangeIdx.Peek()))
			vals := sp.Vals[ri]
			base := sp.Base[ri]
			if chartMode.Peek() == 0 {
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
				return
			}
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

		cols := []ui.TableColumn{
			{Title: "Window", MinWidth: 120, Sortable: true},
			{Title: "Observed", Width: 110, Align: s.End, Sortable: true},
			{Title: "Baseline", Width: 110, Align: s.End},
			{Title: "Delta", Width: 86, Align: s.End},
			{Title: "Status", Width: 96, Align: s.End},
		}
		tableIDs := ui.NewMemoFunc(func() []string {
			rows := tableRows.Get()
			out := make([]string, len(rows))
			for i, r := range rows {
				out[i] = r.Bucket
			}
			return out
		}, slices.Equal[[]string])
		tbl := galleryIDTable(tableIDs, cols, func(bucket string, col int) {
			var r metricBucketRow
			for _, row := range tableRows.Peek() {
				if row.Bucket == bucket {
					r = row
					break
				}
			}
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
			Empty: func() {
				kit.EmptyState("No elevated windows", kit.NoticeOptions{
					Description: "All buckets in this timeframe remained within baseline bounds.",
					Override: kit.Override{Trailing: func() {
						kit.Button("Show all windows", kit.ButtonOptions{Size: kit.Small}).OnClick(func() { elevatedOnly.Set(false) })
					}},
				})
			},
		})
		tbl.Sort(sortOrder).Select(selectedWindow)

		ui.Show(func() bool { return selectedWindow.Get() != "" }, func() {
			kit.SurfaceMuted(func() {
				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill), s.Wrap(true), s.Gap(8)).Children(func() {
					ui.Text(func() string {
						return fmt.Sprintf("%s · %s trace: upstream pool queue = 14ms · cache hit = 96.4%%", metric.Get(), selectedWindow.Get())
					}).BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontFeatures("tnum")).
						Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
					kit.BadgeWith("Root cause: Burst traffic", kit.BadgeOptions{Tone: kit.BadgeInfo, Size: kit.Small, Pill: true})
				})
			}, s.Width(s.Fill), s.Padding(10, 12), s.Radius(10))
		})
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
	accounts := ui.NewSignalFunc([]accountHealthRow{
		{"acc-1", "Northstar Labs", "Enterprise", "84 / 100", "Healthy", "Oct 14"},
		{"acc-2", "Helios Robotics", "Enterprise", "48 / 50", "At risk", "Sep 28"},
		{"acc-3", "Kestrel Systems", "Growth", "24 / 30", "Healthy", "Nov 02"},
		{"acc-4", "Vesper Media", "Growth", "7 / 25", "Critical", "Sep 19"},
		{"acc-5", "Boreal Analytics", "Enterprise", "112 / 120", "Healthy", "Dec 01"},
		{"acc-6", "Cinder AI", "Starter", "4 / 10", "At risk", "Oct 05"},
	}, nil)

	query := ui.NewSignal("")
	filters := ui.NewSignalFunc([]kit.FilterChip(nil), nil)
	pinnedAccount := ui.NewSignal(false)
	showRenewal := ui.NewSignal(true)
	reviewAccountID := ui.NewSignal("")
	reviewDrawerOpen := ui.NewSignal(false)
	actionLog := ui.NewSignalFunc(map[string]string{
		"acc-2": "Flagged seat saturation on Oct 1",
		"acc-4": "Dropped below 30% seat utilization",
	}, nil)

	healthCountsFrom := func(rows []accountHealthRow) (healthy, risk, critical int) {
		for _, a := range rows {
			switch a.Health {
			case "Healthy":
				healthy++
			case "At risk":
				risk++
			default:
				critical++
			}
		}
		return healthy, risk, critical
	}
	healthCounts := func() (int, int, int) { return healthCountsFrom(accounts.Get()) }

	updateAccountHealth := func(id, nextHealth, note string) {
		list := append([]accountHealthRow(nil), accounts.Peek()...)
		for i := range list {
			if list[i].ID == id {
				list[i].Health = nextHealth
				break
			}
		}
		accounts.Set(list)
		logs := make(map[string]string, len(actionLog.Peek())+1)
		for k, v := range actionLog.Peek() {
			logs[k] = v
		}
		logs[id] = note
		actionLog.Set(logs)
		ui.Current().AddToast(ui.Toast{Title: note, Type: "success"})
	}

	accountField := table.Ordered("account", func(r accountHealthRow) string { return r.Name })
	planField := table.Ordered("plan", func(r accountHealthRow) string { return r.Plan })
	seatsCol := table.Display[accountHealthRow]("seats").Header(ui.TableColumn{Title: "Seats", Width: 90, Align: s.End})
	healthField := table.Ordered("health", func(r accountHealthRow) string { return r.Health })
	renewalCol := table.Display[accountHealthRow]("renewal").Header(ui.TableColumn{Title: "Renewal", Width: 76, Align: s.End})
	actionCol := table.Display[accountHealthRow]("action").Header(ui.TableColumn{Title: "Action", Width: 96, Align: s.End})

	cols := []table.Column[accountHealthRow]{
		accountField.Column(table.Searchable(accountField)).Header(ui.TableColumn{Title: "Account", MinWidth: 150}),
		planField.Column(table.Searchable(planField)).Header(ui.TableColumn{Title: "Plan", Width: 96}),
		seatsCol,
		healthField.Column(table.Searchable(healthField)).Header(ui.TableColumn{Title: "Health", Width: 96}),
		renewalCol,
		actionCol,
	}

	const accountHealthPageSize = 4
	tbl := table.New(
		accounts.Get,
		func(r accountHealthRow) string { return r.ID },
		cols,
		table.Filtering(),
		table.GlobalFilter(),
		table.Faceting(),
		table.Sorting(),
		table.RowSelection(),
		table.Pagination(accountHealthPageSize),
		table.ColumnLayout(),
	)
	healthFacets := table.Facet(tbl, healthField)
	planFacets := table.Facet(tbl, planField)

	ui.Watch(query.Get, func(q, _ string) {
		tbl.SetGlobalFilter(q)
	})
	ui.WatchFunc(filters.Get, func(active, _ []kit.FilterChip) {
		var preds []table.Filter[accountHealthRow]
		for _, f := range active {
			switch f.ID {
			case healthField.ID():
				preds = append(preds, healthField.Equals(f.Value))
			case planField.ID():
				preds = append(preds, planField.Equals(f.Value))
			}
		}
		tbl.SetFilters(preds...)
	}, slices.Equal[[]kit.FilterChip])

	toggleFilterChip := func(id, label, value string) {
		cur := slices.Clone(filters.Peek())
		idx := slices.IndexFunc(cur, func(c kit.FilterChip) bool { return c.ID == id })
		if idx >= 0 && cur[idx].Value == value {
			cur = slices.Delete(cur, idx, idx+1)
		} else if idx >= 0 {
			cur[idx] = kit.FilterChip{ID: id, Label: label, Value: value}
		} else {
			cur = append(cur, kit.FilterChip{ID: id, Label: label, Value: value})
		}
		filters.Set(cur)
	}
	isChipActive := func(id, value string) bool {
		for _, f := range filters.Get() {
			if f.ID == id && f.Value == value {
				return true
			}
		}
		return false
	}

	renderFacetPill := func(fieldID, fieldLabel, value string, counts func() map[string]int) {
		active := func() bool { return isChipActive(fieldID, value) }
		count := func() int { return counts()[value] }
		ui.ButtonBase().Role(ui.RoleToggleButton).
			Label(fmt.Sprintf("Facet %s: %s", fieldLabel, value)).
			Checked(active).
			Disabled(func() bool { return !active() && count() == 0 }).
			BaseStyle(
				s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(5),
				s.Height(26), s.MinHeight(26), s.Padding(0, 9), s.Radius(999),
				s.BorderWidth(1), s.NoShrink(true), s.Cursor(s.CursorPointer),
				ui.Animate(&ui.Transition{Animation: kit.MotionTokens().Spring.Snappy, Colors: true}),
			).
			Style(s.Dynamic(func() s.Attr {
				t := tokens()
				if active() {
					return s.Of(
						s.Background(t.SurfaceMuted),
						s.BorderColor(t.Foreground),
						s.TextColor(t.Foreground),
					)
				}
				return s.Of(
					s.Background(t.Surface),
					s.BorderColor(t.Border),
					s.TextColor(t.TextSecondary),
					s.Hover(s.BorderColor(t.BorderStrong), s.TextColor(t.Foreground)),
					s.Disabled(s.Opacity(0.45), s.Cursor(s.CursorDefault)),
				)
			})).
			OnClick(func() { toggleFilterChip(fieldID, fieldLabel, value) }).
			Children(func() {
				ui.Text(func() string { return fmt.Sprintf("%s · %d", value, count()) }).
					BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontWeight(kit.TypeScale.LabelWeight), s.FontFeatures("tnum"), s.NoWrap(true))
			})
	}

	blockFrame(func() {
		ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Wrap(true), s.Gap(14), s.Width(s.Fill), s.Align(s.Stretch)).Children(func() {
			galleryKeyedView(func() string {
				h, r, c := healthCounts()
				return fmt.Sprintf("%d:%d:%d", h, r, c)
			}, func(_ string) {
				h, r, c := healthCountsFrom(accounts.Peek())
				kit.DonutChart([]kit.DonutSlice{
					{Key: "healthy", Label: "Healthy", Value: float64(h)},
					{Key: "risk", Label: "At risk", Value: float64(r)},
					{Key: "critical", Label: "Critical", Value: float64(c)},
				}, kit.DonutChartOptions{
					Title:      "Account health",
					Subtitle:   fmt.Sprintf("%d monitored customer workspaces", h+r+c),
					TotalLabel: "Accounts",
					Size:       164,
					Style:      []s.Attr{s.Grow(1), s.Basis(320), s.MinWidth(260)},
				})
			})

			healthyPct := func() float64 {
				h, r, c := healthCounts()
				tot := h + r + c
				if tot == 0 {
					return 0
				}
				return float64(h) / float64(tot) * 100
			}
			seatPct := func() float64 {
				_, r, c := healthCounts()
				return max(40, min(95, 76+float64(r+c)*3.5))
			}
			onboardPct := ui.NewSignal(92.0)
			kit.Card("Portfolio thresholds", kit.CardOptions{
				Description: "Adoption and retention targets across cohorts",
				Style:       []s.Attr{s.Grow(1), s.Basis(280), s.MinWidth(240)},
			}, func() {
				kit.UsageMeter(healthyPct, kit.UsageMeterOptions{Label: "Healthy share", Max: 100, WarnAt: 0.90, DangerAt: 0.98})
				kit.UsageMeter(seatPct, kit.UsageMeterOptions{Label: "Seat utilization", Max: 100, WarnAt: 0.85, DangerAt: 0.96})
				kit.UsageMeter(onboardPct, kit.UsageMeterOptions{Label: "Onboarding completion", Max: 100, WarnAt: 1.01, DangerAt: 1.01})
			})
		})

		kit.FilterToolbar(filters, kit.FilterToolbarOptions{
			Label:  "Account filters",
			Query:  query,
			Search: kit.InputOptions{Label: "Filter accounts", Placeholder: "Search accounts..."},
			Fields: []kit.FilterField{
				{
					ID: healthField.ID(), Label: "Health",
					Options: []kit.FilterOption{
						{Value: "Healthy"},
						{Value: "At risk"},
						{Value: "Critical"},
					},
				},
				{
					ID: planField.ID(), Label: "Plan",
					Options: []kit.FilterOption{
						{Value: "Enterprise"},
						{Value: "Growth"},
						{Value: "Starter"},
					},
				},
			},
			ResultCount: func() string { return fmt.Sprintf("%d shown", tbl.Total()) },
		})

		ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Wrap(true), s.Align(s.Center), s.Gap(6), s.Width(s.Fill), s.MinWidth(0)).Children(func() {
			for _, v := range []string{"Healthy", "At risk", "Critical"} {
				renderFacetPill(healthField.ID(), "Health", v, healthFacets.FacetedValues)
			}
			for _, v := range []string{"Enterprise", "Growth", "Starter"} {
				renderFacetPill(planField.ID(), "Plan", v, planFacets.FacetedValues)
			}
		})

		ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Wrap(true), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill), s.MinWidth(0), s.Gap(8)).Children(func() {
			ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Wrap(true), s.Align(s.Center), s.Gap(8), s.MinWidth(0)).Children(func() {
				ui.Text(func() string {
					n := tbl.Selected().Len()
					if n == 0 {
						return "No accounts selected"
					}
					return fmt.Sprintf("%d selected", n)
				}).BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontFeatures("tnum")).
					Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
				kit.Button(func() string {
					if tbl.PageSelection() == table.All {
						return "Clear page"
					}
					return "Select page"
				}, kit.ButtonOptions{
					Variant:  kit.Secondary,
					Size:     kit.Small,
					Override: kit.Override{Style: []s.Attr{s.MinHeight(28), s.Height(28), s.Padding(0, 10), s.Radius(8)}},
				}).Disabled(func() bool { return len(tbl.Rows()) == 0 }).OnClick(func() {
					tbl.SelectPage(tbl.PageSelection() != table.All)
				})
				kit.Button(func() string {
					if tbl.FilteredSelection() == table.All {
						return "Deselect matching"
					}
					return "Select matching"
				}, kit.ButtonOptions{
					Variant:  kit.Ghost,
					Size:     kit.Small,
					Override: kit.Override{Style: []s.Attr{s.MinHeight(28), s.Height(28), s.Padding(0, 10), s.Radius(8)}},
				}).Disabled(func() bool { return tbl.Total() == 0 }).OnClick(func() {
					tbl.SelectFiltered(tbl.FilteredSelection() != table.All)
				})
			})

			ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Wrap(true), s.Align(s.Center), s.Gap(6), s.MinWidth(0)).Children(func() {
				kit.Button(func() string {
					if pinnedAccount.Get() {
						return "Unpin account"
					}
					return "Pin account"
				}, kit.ButtonOptions{
					Variant:  kit.Secondary,
					Size:     kit.Small,
					Override: kit.Override{Style: []s.Attr{s.MinHeight(28), s.Height(28), s.Padding(0, 10), s.Radius(8)}},
				}).OnClick(func() {
					next := !pinnedAccount.Peek()
					pinnedAccount.Set(next)
					if next {
						tbl.SetPin(accountField, table.Left)
					} else {
						tbl.SetPin(accountField, table.Unpinned)
					}
				})
				kit.Button(func() string {
					if showRenewal.Get() {
						return "Hide renewal"
					}
					return "Show renewal"
				}, kit.ButtonOptions{
					Variant:  kit.Secondary,
					Size:     kit.Small,
					Override: kit.Override{Style: []s.Attr{s.MinHeight(28), s.Height(28), s.Padding(0, 10), s.Radius(8)}},
				}).OnClick(func() {
					next := !showRenewal.Peek()
					showRenewal.Set(next)
					tbl.SetVisible(renewalCol, next)
				})
				kit.Button("Reset widths", kit.ButtonOptions{
					Variant:  kit.Ghost,
					Size:     kit.Small,
					Override: kit.Override{Style: []s.Attr{s.MinHeight(28), s.Height(28), s.Padding(0, 10), s.Radius(8)}},
				}).OnClick(func() {
					tbl.SetWidth(accountField, 0)
					tbl.SetWidth(planField, 96)
					tbl.SetWidth(seatsCol, 90)
					tbl.SetWidth(healthField, 96)
					tbl.SetWidth(renewalCol, 76)
					tbl.SetWidth(actionCol, 96)
				})
			})
		})

		ui.DynamicOn(tbl.ColumnsVersion().Get, func(uint64) {
			tblEl := stacktable.DataTable(tbl, func(row table.Row[accountHealthRow], colID string) {
				r, ok := row.Original()
				if !ok {
					return
				}
				switch colID {
				case accountField.ID():
					ui.Text(r.Name).BaseStyle(s.FontSize(kit.TypeScale.SM), s.FontWeight(kit.TypeScale.LabelWeight), s.SingleLine(true)).
						Style(s.TextColor(func() s.Color { return tokens().Foreground }))
				case planField.ID():
					ui.Text(r.Plan).BaseStyle(s.FontSize(kit.TypeScale.SM)).
						Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
				case seatsCol.ID():
					ui.Text(r.Seats).BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontFeatures("tnum")).
						Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
				case healthField.ID():
					tone := kit.BadgeSuccess
					if r.Health == "At risk" {
						tone = kit.BadgeWarning
					} else if r.Health == "Critical" {
						tone = kit.BadgeDanger
					}
					kit.BadgeWith(r.Health, kit.BadgeOptions{Tone: tone, Size: kit.Small, Pill: true})
				case renewalCol.ID():
					ui.Text(r.Renewal).BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontFeatures("tnum")).
						Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
				case actionCol.ID():
					kit.Button("Review", kit.ButtonOptions{
						Variant: kit.Ghost,
						Size:    kit.Small,
						Override: kit.Override{
							Style: []s.Attr{s.MinHeight(26), s.Height(26), s.Padding(0, 8), s.Radius(8)},
						},
					}).Label("Review " + r.Name).OnClick(func() {
						reviewAccountID.Set(r.ID)
						reviewDrawerOpen.Set(true)
					})
				}
			}, kit.TableOptions{
				Label:     "Account health directory",
				RowHeight: 44,
				Style:     []s.Attr{s.Width(s.Fill), s.Height(250)},
				Empty: func() {
					kit.EmptyState("No matching accounts", kit.NoticeOptions{
						Description: "Clear active filters to view all customer accounts.",
						Override: kit.Override{Trailing: func() {
							kit.Button("Clear filters", kit.ButtonOptions{Size: kit.Small}).OnClick(func() {
								query.Set("")
								filters.Set(nil)
							})
						}},
					})
				},
			})
			tblEl.RowLabel(func(r table.Row[accountHealthRow]) string {
				if item, ok := r.Original(); ok {
					return item.Name
				}
				return r.ID()
			})
		})

		ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill), s.Wrap(true), s.Gap(8)).Children(func() {
			ui.Text(func() string {
				tot := tbl.Total()
				if tot == 0 {
					return "0 accounts"
				}
				start := tbl.PageIndex()*tbl.PageSize() + 1
				end := start + len(tbl.Rows()) - 1
				return fmt.Sprintf("Showing %d–%d of %d", start, end, tot)
			}).BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontFeatures("tnum")).
				Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
			stacktable.Pagination(tbl, kit.PaginationOptions{Label: "Account health pages"})
		})

		kit.Drawer(reviewDrawerOpen, kit.ModalOptions{
			Title: "Account health review",
			Label: "Account health playbook drawer",
			Style: []s.Attr{s.Width(390), s.MaxWidth(s.Percent(92))},
		}, func() {
			galleryKeyedView(func() string {
				id := reviewAccountID.Get()
				health := ""
				for _, a := range accounts.Get() {
					if a.ID == id {
						health = a.Health
						break
					}
				}
				return id + ":" + health
			}, func(_ string) {
				id := reviewAccountID.Peek()
				var current accountHealthRow
				for _, a := range accounts.Peek() {
					if a.ID == id {
						current = a
						break
					}
				}
				if current.ID == "" {
					return
				}
				ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(14)).Children(func() {
					ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill)).Children(func() {
						ui.Text(current.Name).BaseStyle(s.FontSize(16), s.FontWeight(kit.TypeScale.HeadingWeight)).
							Style(s.TextColor(func() s.Color { return tokens().Foreground }))
						tone := kit.BadgeSuccess
						if current.Health == "At risk" {
							tone = kit.BadgeWarning
						} else if current.Health == "Critical" {
							tone = kit.BadgeDanger
						}
						kit.BadgeWith(current.Health, kit.BadgeOptions{Tone: tone, Pill: true})
					})

					kit.PropertyList(func() {
						kit.KeyValue("Plan tier", current.Plan, kit.Override{})
						kit.Separator()
						kit.KeyValue("Seat adoption", current.Seats, kit.Override{})
						kit.Separator()
						kit.KeyValue("Renewal date", current.Renewal, kit.Override{})
						kit.Separator()
						kit.KeyValue("Latest note", func() string {
							if note := actionLog.Get()[current.ID]; note != "" {
								return note
							}
							return "Routine weekly telemetry check"
						}, kit.Override{})
					})

					kit.SurfaceMuted(func() {
						ui.Text("Signal breakdown").BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontWeight(kit.TypeScale.LabelWeight)).
							Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
						for _, sig := range []struct {
							label string
							val   string
						}{
							{"Weekly active users", "88%"},
							{"API error budget", "99.94%"},
							{"Support SLA compliance", "100%"},
							{"Exec sponsor engaged", "Yes"},
							{"Invoice delinquency", "0 days"},
						} {
							kit.KeyValue(sig.label, sig.val, kit.Override{})
						}
					}, s.Width(s.Fill), s.Padding(12), s.Gap(6), s.Radius(12))

					ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(8)).Children(func() {
						kit.Button("Schedule QBR & mark healthy", kit.ButtonOptions{
							Variant:  kit.Primary,
							Override: kit.Override{Style: []s.Attr{s.Width(s.Fill)}},
						}).OnClick(func() {
							updateAccountHealth(current.ID, "Healthy", "QBR scheduled for "+current.Name)
						})
						ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Gap(8), s.Width(s.Fill)).Children(func() {
							kit.Button("Send renewal reminder", kit.ButtonOptions{
								Variant:  kit.Secondary,
								Override: kit.Override{Style: []s.Attr{s.Grow(1), s.Basis(0)}},
							}).OnClick(func() {
								ui.Current().AddToast(ui.Toast{Title: "Sent renewal reminder to " + current.Name})
							})
							kit.Button("Flag at risk", kit.ButtonOptions{
								Variant:  kit.Ghost,
								Override: kit.Override{Style: []s.Attr{s.Grow(1), s.Basis(0)}},
							}).OnClick(func() {
								updateAccountHealth(current.ID, "At risk", "Flagged "+current.Name+" for CSM follow-up")
							})
						})
					})
				})
			})
		})
	})
}

func renderCohortRetentionBlock() {
	tokens := kit.CurrentTokens()
	segment := ui.NewSignal(0)  // 0=All, 1=Enterprise, 2=Self-serve
	viewMode := ui.NewSignal(0) // 0=Heatmap, 1=Curve
	selectedRow := ui.NewSignal(0)
	selectedWeek := ui.NewSignal(2)

	type cohortRow struct {
		Label string
		Size  int
		Rates []int // W0..W6
	}
	cohortsBySeg := [3][]cohortRow{
		{
			{"Sep 01", 420, []int{100, 78, 66, 58, 53, 49, 46}},
			{"Sep 08", 485, []int{100, 81, 69, 61, 56, 52}},
			{"Sep 15", 512, []int{100, 83, 72, 65, 60}},
			{"Sep 22", 498, []int{100, 80, 70, 62}},
			{"Sep 29", 540, []int{100, 84, 74}},
			{"Oct 06", 568, []int{100, 86}},
		},
		{
			{"Sep 01", 92, []int{100, 91, 86, 82, 79, 77, 75}},
			{"Sep 08", 104, []int{100, 92, 88, 84, 81, 79}},
			{"Sep 15", 118, []int{100, 94, 89, 86, 83}},
			{"Sep 22", 110, []int{100, 91, 87, 84}},
			{"Sep 29", 126, []int{100, 95, 91}},
			{"Oct 06", 134, []int{100, 96}},
		},
		{
			{"Sep 01", 328, []int{100, 74, 60, 51, 45, 41, 38}},
			{"Sep 08", 381, []int{100, 78, 64, 55, 49, 45}},
			{"Sep 15", 394, []int{100, 80, 67, 59, 53}},
			{"Sep 22", 388, []int{100, 77, 65, 56}},
			{"Sep 29", 414, []int{100, 81, 69}},
			{"Oct 06", 434, []int{100, 83}},
		},
	}

	activeRows := func() []cohortRow {
		return cohortsBySeg[max(0, min(2, segment.Get()))]
	}
	avgWeekRate := func(rows []cohortRow, w int) float64 {
		sum, n := 0, 0
		for _, r := range rows {
			if w < len(r.Rates) {
				sum += r.Rates[w]
				n++
			}
		}
		if n == 0 {
			return 0
		}
		return float64(sum) / float64(n)
	}
	cellBg := func(pct int, t kit.Tokens) s.Color {
		switch {
		case pct >= 85:
			return t.Accent.Alpha(0.32)
		case pct >= 70:
			return t.Accent.Alpha(0.22)
		case pct >= 55:
			return t.Accent.Alpha(0.14)
		default:
			return t.SurfaceMuted
		}
	}

	blockFrame(func() {
		blockHeaderBar("Cohort retention", "Weekly active account retention across acquisition cohorts", func() {
			blockSegmentedControl(segment, "Cohort segment", "All", "Enterprise", "Self-serve")
			blockSegmentedControl(viewMode, "Cohort view", "Heatmap", "Curve")
		})

		galleryStatStrip([]galleryStatItem{
			{
				Label:   "W1 avg retention",
				Value:   func() string { return fmt.Sprintf("%.1f%%", avgWeekRate(activeRows(), 1)) },
				Caption: "First-week return rate",
			},
			{
				Label:   "W4 avg retention",
				Value:   func() string { return fmt.Sprintf("%.1f%%", avgWeekRate(activeRows(), 4)) },
				Caption: "Month-one stickiness",
			},
			{
				Label: "Tracked accounts",
				Value: func() string {
					total := 0
					for _, r := range activeRows() {
						total += r.Size
					}
					return formatIntComma(total)
				},
				Caption: "Across 6 weekly cohorts",
			},
		})

		galleryKeyedView(func() string {
			return fmt.Sprintf("%d:%d", segment.Get(), viewMode.Get())
		}, func(_ string) {
			rows := cohortsBySeg[max(0, min(2, segment.Peek()))]
			if viewMode.Peek() == 1 {
				bench := []float64{100, 76, 63, 55, 49, 45, 42}
				pts := make([]kit.LinePoint, 7)
				for w := 0; w < 7; w++ {
					lbl := fmt.Sprintf("W%d", w)
					pts[w] = kit.LinePoint{
						Label:     lbl,
						AxisLabel: lbl,
						Values: map[string]float64{
							"cur":   avgWeekRate(rows, w),
							"bench": bench[w],
						},
					}
				}
				kit.LineChart(pts, []kit.LineSeries{
					{Key: "cur", Label: "Selected segment (%)"},
					{Key: "bench", Label: "SaaS median (%)", Dashed: true},
				}, kit.LineChartOptions{Title: "Retention curve (W0–W6)", Unit: "%", Height: 220})
				return
			}

			galleryHorizontalScroll("Cohort retention matrix", s.Palette.Surface, func() {
				ui.Column().BaseStyle(s.Gap(4), s.MinWidth(600), s.Width(s.Fill)).Children(func() {
					ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(4), s.Padding(0, 2, 4, 2)).Children(func() {
						ui.Text("Cohort").BaseStyle(s.Width(116), s.NoShrink(true), s.FontSize(kit.TypeScale.XS), s.FontWeight(kit.TypeScale.LabelWeight)).
							Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
						for w := 0; w < 7; w++ {
							ui.Text(fmt.Sprintf("W%d", w)).BaseStyle(s.Grow(1), s.Basis(0), s.TextAlign(s.Center), s.FontSize(kit.TypeScale.XS), s.FontWeight(kit.TypeScale.LabelWeight)).
								Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
						}
					})
					for rIdx, r := range rows {
						ri, row := rIdx, r
						ui.Row().
							BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(4), s.Padding(2), s.Radius(8)).
							Style(s.Dynamic(func() s.Attr {
								if selectedRow.Get() == ri {
									return s.Background(tokens().SurfaceMuted)
								}
								return s.Background(s.Transparent)
							})).
							Children(func() {
								ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(116), s.Padding(0, 6), s.NoShrink(true)).Children(func() {
									ui.Text(row.Label).BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontWeight(kit.TypeScale.LabelWeight)).
										Style(s.TextColor(func() s.Color { return tokens().Foreground }))
									ui.Text(fmt.Sprintf("%d", row.Size)).BaseStyle(s.FontSize(11), s.FontFeatures("tnum")).
										Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
								})
								for w := 0; w < 7; w++ {
									wi := w
									if wi >= len(row.Rates) {
										ui.Box().BaseStyle(s.Grow(1), s.Basis(0), s.Height(32), s.Radius(6))
										continue
									}
									pct := row.Rates[wi]
									ui.ButtonBase().Role(ui.RoleRadio).
										Label(fmt.Sprintf("%s W%d %d%%", row.Label, wi, pct)).
										Checked(func() bool { return selectedRow.Get() == ri && selectedWeek.Get() == wi }).
										BaseStyle(s.Grow(1), s.Basis(0), s.Height(32), s.Radius(6), s.BorderWidth(1), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer)).
										Style(s.Dynamic(func() s.Attr {
											t := tokens()
											border := s.Transparent
											if selectedRow.Get() == ri && selectedWeek.Get() == wi {
												border = t.Foreground
											}
											return s.Of(s.Background(cellBg(pct, t)), s.BorderColor(border), s.TextColor(t.Foreground))
										})).
										OnClick(func() {
											selectedRow.Set(ri)
											selectedWeek.Set(wi)
										}).
										Children(func() {
											ui.Text(fmt.Sprintf("%d%%", pct)).BaseStyle(s.FontSize(11.5), s.FontWeight(kit.TypeScale.LabelWeight), s.FontFeatures("tnum"))
										})
								}
							})
					}
				})
			})
		})

		kit.SurfaceMuted(func() {
			ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Wrap(true), s.Gap(8), s.Width(s.Fill)).Children(func() {
				ui.Text(func() string {
					rows := activeRows()
					r := rows[max(0, min(len(rows)-1, selectedRow.Get()))]
					w := max(0, min(len(r.Rates)-1, selectedWeek.Get()))
					pct := r.Rates[w]
					retained := (r.Size * pct) / 100
					return fmt.Sprintf("Cohort %s · Week %d: %d of %d accounts active (%d%%)", r.Label, w, retained, r.Size, pct)
				}).BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontWeight(kit.TypeScale.LabelWeight)).
					Style(s.TextColor(func() s.Color { return tokens().Foreground }))
				ui.Text("Click any cell to inspect retained volume").BaseStyle(s.FontSize(kit.TypeScale.XS)).
					Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
			})
		}, s.Width(s.Fill), s.Padding(10, 12), s.Radius(10))
	})
}

func renderUsageForecastBlock() {
	tokens := kit.CurrentTokens()
	budgetCap := ui.NewSignal(2400.0)
	growthMode := ui.NewSignal(1) // 0=Steady, 1=Current, 2=Spike
	alertEnabled := ui.NewSignal(true)
	alertChannel := ui.NewSignal("Slack #ops-billing")
	alertSentLog := ui.NewSignal("")

	actualMTD := 1340.0
	projectedVal := func(g int) float64 {
		switch g {
		case 0:
			return 1980
		case 2:
			return 3280
		default:
			return 2640
		}
	}
	projectedFor := func() float64 { return projectedVal(growthMode.Get()) }
	breachDayVal := func(proj, capVal float64) string {
		if proj <= capVal {
			return "On track"
		}
		ratio := capVal / proj
		day := max(16, min(30, int(15+ratio*15)))
		return fmt.Sprintf("Day %d", day)
	}
	breachDayFor := func() string { return breachDayVal(projectedFor(), budgetCap.Get()) }

	blockFrame(func() {
		blockHeaderBar("Usage forecast", "Adjust monthly spend cap and growth trajectory to inspect overage risk", func() {
			galleryKeyedView(func() string {
				if projectedFor() > budgetCap.Get() {
					return "over"
				}
				return "ok"
			}, func(st string) {
				if st == "over" {
					kit.BadgeWith("Projected overrun", kit.BadgeOptions{Tone: kit.BadgeWarning, Pill: true})
				} else {
					kit.BadgeWith("Within budget", kit.BadgeOptions{Tone: kit.BadgeSuccess, Pill: true})
				}
			})
			blockSegmentedControl(growthMode, "Forecast trajectory", "Steady", "Current", "Spike")
		})

		galleryStatStrip([]galleryStatItem{
			{
				Label:   "Month-to-date",
				Value:   func() string { return "$1,340" },
				Caption: "Day 15 of 30",
			},
			{
				Label:   "Projected EOM",
				Value:   func() string { return fmt.Sprintf("$%s", formatIntComma(int(projectedFor()))) },
				Caption: "Based on selected trajectory",
			},
			{
				Label: "Headroom / Overage",
				Value: func() string {
					diff := budgetCap.Get() - projectedFor()
					if diff >= 0 {
						return fmt.Sprintf("+$%s left", formatIntComma(int(diff)))
					}
					return fmt.Sprintf("-$%s over", formatIntComma(int(-diff)))
				},
				Caption: "Vs configured cap",
			},
			{
				Label:   "Threshold crossing",
				Value:   breachDayFor,
				Caption: "Estimated cap intersection",
			},
		})

		kit.SurfaceMuted(func() {
			ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill), s.Wrap(true), s.Gap(8)).Children(func() {
				ui.Text("Monthly spend ceiling").BaseStyle(s.FontSize(kit.TypeScale.SM), s.FontWeight(kit.TypeScale.LabelWeight)).
					Style(s.TextColor(func() s.Color { return tokens().Foreground }))
				ui.Text(func() string { return fmt.Sprintf("$%s / mo", formatIntComma(int(budgetCap.Get()))) }).
					BaseStyle(s.FontSize(kit.TypeScale.SM), s.FontWeight(kit.TypeScale.HeadingWeight), s.FontFeatures("tnum")).
					Style(s.TextColor(func() s.Color { return tokens().Foreground }))
			})
			kit.Slider(budgetCap, kit.NumberOptions{Label: "Monthly spend ceiling", Min: 1000, Max: 5000, Step: 100})
			kit.UsageMeter(projectedFor, kit.UsageMeterOptions{
				Label:    "Projected EOM spend",
				Unit:     "USD",
				Max:      5000,
				WarnAt:   0.50,
				DangerAt: 0.70,
			})
		}, s.Width(s.Fill), s.Padding(14), s.Gap(10), s.Radius(12))

		galleryKeyedView(func() string {
			return fmt.Sprintf("%d:%d", growthMode.Get(), int(budgetCap.Get()))
		}, func(_ string) {
			proj := projectedVal(growthMode.Peek())
			capVal := budgetCap.Peek()
			days := []string{"D1", "D5", "D10", "D15", "D20", "D25", "D30"}
			actual := []float64{120, 440, 890, actualMTD, actualMTD + (proj-actualMTD)*0.33, actualMTD + (proj-actualMTD)*0.67, proj}
			pts := make([]kit.LinePoint, len(days))
			for i, d := range days {
				pts[i] = kit.LinePoint{
					Label:     d,
					AxisLabel: d,
					Values:    map[string]float64{"spend": actual[i], "cap": capVal},
				}
			}
			kit.LineChart(pts, []kit.LineSeries{
				{Key: "spend", Label: "Actual & projected ($)"},
				{Key: "cap", Label: "Budget cap ($)", Dashed: true},
			}, kit.LineChartOptions{Title: "30-day cumulative spend projection", Unit: "$", Height: 210})
		})

		ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill), s.Wrap(true), s.Gap(10)).Children(func() {
			kit.Switch(alertEnabled, "Alert at 85% budget", kit.CheckOptions{})
			ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Wrap(true)).Children(func() {
				kit.Select(alertChannel, []string{"Slack #ops-billing", "Email finance@acme.dev", "PagerDuty"}, kit.SelectOptions{
					Label:   "Alert destination",
					Trigger: kit.Override{Style: []s.Attr{s.MinWidth(180), s.Height(32), s.MinHeight(32)}},
				})
				kit.Button("Test alert", kit.ButtonOptions{Variant: kit.Secondary, Size: kit.Small}).
					Disabled(func() bool { return !alertEnabled.Get() }).
					OnClick(func() {
						proj := projectedVal(growthMode.Peek())
						capVal := budgetCap.Peek()
						msg := fmt.Sprintf("Alert dispatched to %s: projected $%s vs $%s cap (%s)",
							alertChannel.Peek(), formatIntComma(int(proj)), formatIntComma(int(capVal)), breachDayVal(proj, capVal))
						alertSentLog.Set(msg)
					})
			})
		})
		ui.Show(func() bool { return alertSentLog.Get() != "" }, func() {
			kit.Alert(alertSentLog, kit.NoticeOptions{Tone: kit.InfoTone})
		})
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
			Code: `kit.Alert("All systems operational", kit.NoticeOptions{Tone: kit.SuccessTone})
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
stacktable.DataTable(tbl, cellFn, kit.TableOptions{Label: "Account health directory"})
stacktable.Pagination(tbl, kit.PaginationOptions{Label: "Account health pages"})`,
			Preview: func(_ int) { renderAccountHealthBlock() },
		},
		{
			ID:       "CohortRetention",
			Title:    "Cohort retention",
			Summary:  "Interactive weekly retention heatmap with segment switching, curve view toggle, and cell-level retained count breakdown.",
			Keywords: "cohort retention heatmap curve analytics segments",
			Filename: "cohort_retention.go",
			WhenToUse: []string{
				"Compare weekly or monthly signup cohort stickiness across segments and inspect drop-off inflection points.",
			},
			Code: `kit.SegmentedControl(viewMode, kit.Choices{Items: []kit.Choice{{Label: "Heatmap"}, {Label: "Curve"}}})
kit.LineChart(points, series, kit.LineChartOptions{Title: "Retention curve", Unit: "%", Height: 220})`,
			Preview: func(_ int) { renderCohortRetentionBlock() },
		},
		{
			ID:       "UsageForecast",
			Title:    "Usage forecast",
			Summary:  "Metered billing spend forecast with interactive budget cap slider, growth scenarios, overage date prediction, and alert testing.",
			Keywords: "usage forecast spend budget slider overage linechart usagemeter",
			Filename: "usage_forecast.go",
			WhenToUse: []string{
				"Let billing owners model spend ceilings against live consumption trajectories and configure proactive threshold alerts.",
			},
			Code: `kit.Slider(budgetCap, kit.NumberOptions{Label: "Monthly spend ceiling", Min: 1000, Max: 5000, Step: 100})
kit.UsageMeter(projected, kit.UsageMeterOptions{Label: "Projected spend", Max: 5000})
kit.LineChart(points, series, kit.LineChartOptions{Title: "30-day cumulative spend projection", Unit: "$"})`,
			Preview: func(_ int) { renderUsageForecastBlock() },
		},
	}
}
