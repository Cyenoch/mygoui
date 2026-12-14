package gallery

import (
	"fmt"
	"maps"
	"slices"

	"github.com/Cyenoch/mygoicons/lucide"
	kit "github.com/Cyenoch/mygoui"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func dashboardScreens() []*docPage {
	return []*docPage{
		{
			ID:       "MetricsDashboard",
			Title:    "Metrics dashboard",
			Summary:  "Product analytics app with site sidebar, clickable KPI cards, baseline comparison chart, and breakdown tabs.",
			Keywords: "metrics dashboard analytics halden visitors pageviews linechart kpi",
			Filename: "metrics_dashboard.go",
			WhenToUse: []string{
				"Compose multi-metric product analytics workspaces where KPI cards drive the primary time-series chart and tabular breakdowns.",
			},
			Code: `kit.Scaffold(kit.ScaffoldOptions{
	Embedded:     true,
	SidebarWidth: ui.NewSignal[float32](188),
	Sidebar:      func() { kit.SidebarWith(nav, "Analytics navigation", kit.SidebarOptions{Borderless: true}, sidebarFn) },
	TitleBar:     kit.TitleBarOptions{Embedded: true, Leading: leadingFn, Trailing: trailingFn},
	Content:      func() { kit.LineChart(points, series, kit.LineChartOptions{Height: 210}) },
})`,
			Preview: func(_ int) { renderMetricsDashboardScreen() },
		},
		{
			ID:       "MarketTerminal",
			Title:    "Market terminal",
			Summary:  "Brokerage trading desk where the watchlist switches tickers, updating the dual-series chart and live order ticket.",
			Keywords: "market terminal trading brokerage stocks watchlist order ticket linechart stepper",
			Filename: "market_terminal.go",
			WhenToUse: []string{
				"Build high-density financial terminals pairing a live watchlist sidebar, multi-timeframe price chart, and validated order execution ticket.",
			},
			Code: `kit.Scaffold(kit.ScaffoldOptions{
	Embedded:     true,
	SidebarWidth: ui.NewSignal[float32](196),
	Sidebar:      func() { kit.SidebarWith(nav, "Watchlist", kit.SidebarOptions{Borderless: true}, watchlistFn) },
	TitleBar:     kit.TitleBarOptions{Embedded: true, Leading: symbolHeaderFn, Trailing: timeframeFn},
	Content:      func() { kit.LineChart(points, series, kit.LineChartOptions{Height: 220}); kit.Stepper(shares, kit.NumberOptions{Min: 1, Max: 500}) },
})`,
			Preview: func(_ int) { renderMarketTerminalScreen() },
		},
	}
}

type metricsKPI struct {
	ID       string
	Label    string
	Unit     string
	Values   [3]string // 7d, 30d, 90d
	Deltas   [3]string
	Dir      int
	Positive bool
	Current  [3][]float64
	Prior    [3][]float64
}

type metricsBreakdownItem struct {
	Name  string
	Count string
	Share float64
}

func sampleMetricsKPIs() []metricsKPI {
	return []metricsKPI{
		{
			ID: "visitors", Label: "Visitors", Unit: "",
			Values: [3]string{"14,280", "55,333", "148,920"},
			Deltas: [3]string{"+14.2%", "+21.6%", "+28.4%"},
			Dir:    1, Positive: true,
			Current: [3][]float64{
				{1820, 1940, 2010, 2110, 2080, 2190, 2130},
				{2450, 2580, 2410, 2690, 2810, 2740, 2920, 3110, 2980, 3260, 3410, 3590, 3480, 3720, 3890},
				{3800, 4120, 4390, 4210, 4680, 4950, 5120, 5490, 5810, 6120},
			},
			Prior: [3][]float64{
				{1610, 1690, 1740, 1810, 1790, 1860, 1880},
				{2040, 2110, 2080, 2190, 2240, 2290, 2380, 2460, 2410, 2540, 2680, 2790, 2850, 2960, 3110},
				{2950, 3180, 3320, 3490, 3680, 3890, 4050, 4280, 4490, 4710},
			},
		},
		{
			ID: "views", Label: "Page views", Unit: "",
			Values: [3]string{"41,910", "160,860", "432,140"},
			Deltas: [3]string{"+16.8%", "+21.9%", "+26.1%"},
			Dir:    1, Positive: true,
			Current: [3][]float64{
				{5400, 5820, 5910, 6140, 6080, 6390, 6170},
				{7120, 7480, 7090, 7820, 8190, 8010, 8480, 9020, 8790, 9480, 9910, 10420, 10180, 10860, 11340},
				{11200, 12100, 12800, 12450, 13600, 14400, 14950, 15980, 16910, 17840},
			},
			Prior: [3][]float64{
				{4720, 4910, 5020, 5210, 5180, 5360, 5410},
				{5920, 6140, 6080, 6420, 6590, 6710, 6980, 7210, 7120, 7490, 7880, 8190, 8390, 8740, 9120},
				{8600, 9240, 9780, 10210, 10780, 11320, 11840, 12490, 13120, 13800},
			},
		},
		{
			ID: "signups", Label: "Signups", Unit: "",
			Values: [3]string{"498", "1,926", "5,180"},
			Deltas: [3]string{"+12.4%", "+17.5%", "+22.0%"},
			Dir:    1, Positive: true,
			Current: [3][]float64{
				{64, 68, 71, 74, 72, 76, 73},
				{82, 86, 84, 91, 96, 94, 102, 108, 105, 116, 121, 128, 125, 134, 142},
				{138, 149, 156, 152, 168, 179, 186, 198, 208, 219},
			},
			Prior: [3][]float64{
				{58, 60, 62, 65, 63, 67, 66},
				{71, 73, 72, 77, 81, 80, 86, 91, 89, 97, 102, 106, 109, 114, 119},
				{112, 120, 126, 131, 138, 145, 152, 160, 169, 178},
			},
		},
		{
			ID: "bounce", Label: "Bounce rate", Unit: "%",
			Values: [3]string{"42.4%", "41.9%", "43.1%"},
			Deltas: [3]string{"-0.8 pts", "-1.0 pts", "-1.4 pts"},
			Dir:    -1, Positive: true,
			Current: [3][]float64{
				{43.8, 43.4, 43.0, 42.9, 42.6, 42.5, 42.4},
				{44.2, 43.9, 43.7, 43.4, 43.1, 43.2, 42.8, 42.6, 42.5, 42.3, 42.2, 42.1, 42.0, 41.9, 41.9},
				{45.8, 45.2, 44.9, 44.6, 44.3, 44.0, 43.8, 43.5, 43.3, 43.1},
			},
			Prior: [3][]float64{
				{44.6, 44.3, 44.1, 43.9, 43.6, 43.4, 43.2},
				{45.1, 44.9, 44.8, 44.5, 44.2, 44.1, 43.9, 43.7, 43.6, 43.4, 43.3, 43.2, 43.1, 43.0, 42.9},
				{47.0, 46.6, 46.2, 45.9, 45.6, 45.3, 45.1, 44.9, 44.7, 44.5},
			},
		},
		{
			ID: "duration", Label: "Visit duration", Unit: "s",
			Values: [3]string{"2m 24s", "2m 29s", "2m 18s"},
			Deltas: [3]string{"+0.2%", "+0.4%", "+3.1%"},
			Dir:    1, Positive: true,
			Current: [3][]float64{
				{138, 140, 141, 143, 142, 145, 144},
				{141, 143, 140, 144, 146, 145, 147, 149, 148, 150, 149, 151, 148, 150, 149},
				{128, 130, 132, 131, 134, 135, 136, 137, 138, 138},
			},
			Prior: [3][]float64{
				{137, 138, 139, 141, 140, 143, 143},
				{139, 140, 139, 142, 144, 143, 145, 147, 146, 148, 147, 149, 147, 149, 148},
				{123, 125, 127, 126, 129, 130, 131, 132, 133, 134},
			},
		},
	}
}

func renderMetricsDashboardScreen() {
	tokens := kit.CurrentTokens()
	nav := ui.NewSignal("Overview")
	collapsed := ui.NewSignal(false)
	period := ui.NewSignal(1) // 0=7d, 1=30d, 2=90d
	compare := ui.NewSignal(false)
	activeKPI := ui.NewSignal("visitors")
	pagesTab := ui.NewSignal(0)
	refTab := ui.NewSignal(0)
	geoTab := ui.NewSignal(0)

	kpis := sampleMetricsKPIs()
	periodNames := []string{"7d", "30d", "90d"}

	findKPI := func(id string) metricsKPI {
		for _, k := range kpis {
			if k.ID == id {
				return k
			}
		}
		return kpis[0]
	}

	type chartStateKey struct {
		ID      string
		Period  int
		Compare bool
	}
	chartMemo := ui.NewMemoFunc(func() []chartStateKey {
		return []chartStateKey{{
			ID:      activeKPI.Get(),
			Period:  period.Get(),
			Compare: compare.Get(),
		}}
	}, nil)

	breakdownCard := func(tabSig *ui.Signal[int], labelA, labelB string, rowsA, rowsB []metricsBreakdownItem) {
		renderRows := func(rows []metricsBreakdownItem) {
			for _, r := range rows {
				row := r
				ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(4)).Children(func() {
					ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill), s.Gap(8)).Children(func() {
						ui.Text(row.Name).BaseStyle(s.FontSize(12), s.SingleLine(true), s.Grow(1), s.MinWidth(0)).
							Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
						ui.Text(row.Count).BaseStyle(s.FontSize(12), s.FontWeight(kit.TypeScale.LabelWeight), s.FontFeatures("tnum"), s.NoShrink(true)).
							Style(s.TextColor(func() s.Color { return tokens().Foreground }))
					})
					ui.Box().BaseStyle(s.Width(s.Fill), s.Height(3), s.Radius(999), s.Overflow(s.Clip)).
						Style(s.Background(func() s.Color { return tokens().SurfaceMuted })).
						Children(func() {
							ui.Box().BaseStyle(s.Width(s.Percent(float32(row.Share*100))), s.Height(s.Fill), s.Radius(999)).
								Style(s.Background(func() s.Color { return tokens().Tones.Sky.Alpha(0.75) }))
						})
				})
			}
		}

		kit.Surface(func() {
			ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill)).Children(func() {
				kit.TabsUnderline(tabSig, kit.Choices{
					Label: labelA + " or " + labelB,
					Style: []s.Attr{s.BorderWidth(0), s.Gap(12)},
					Items: []kit.Choice{
						{Label: labelA, Override: kit.Override{Style: []s.Attr{s.MinHeight(26), s.Height(26), s.Padding(0, 2, 4, 2), s.FontSize(12)}}},
						{Label: labelB, Override: kit.Override{Style: []s.Attr{s.MinHeight(26), s.Height(26), s.Padding(0, 2, 4, 2), s.FontSize(12)}}},
					},
				})
				ui.Text("Visitors").BaseStyle(s.FontSize(11)).
					Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
			})
			ui.Show(func() bool { return tabSig.Get() == 0 }, func() {
				renderRows(rowsA)
			}, func() {
				renderRows(rowsB)
			})
		}, s.Grow(1), s.Basis(210), s.MinWidth(190), s.Padding(14), s.Gap(10), s.Radius(12))
	}

	screenWindowFrame(680, func() {
		kit.Scaffold(kit.ScaffoldOptions{
			Embedded:          true,
			FullWidthTitleBar: false,
			SidebarWidth:      ui.NewSignal[float32](184),
			SidebarLimits:     ui.SplitLimits{FirstMin: 150, FirstMax: 230, SecondMin: 260},
			SidebarCollapsed:  collapsed,
			CompactWidth:      900,
			StartBar: kit.TitleBarOptions{
				Embedded:  true,
				MinHeight: 46,
				Leading: func() {
					ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(7)).Children(func() {
						ui.Box().BaseStyle(s.Size(18), s.Radius(5), s.Align(s.Center), s.Justify(s.Center)).
							Style(s.Dynamic(func() s.Attr {
								t := tokens()
								return s.Of(s.Background(t.Foreground), s.TextColor(t.Background))
							})).
							Children(func() {
								ui.Text("h").BaseStyle(s.FontSize(11), s.FontWeight(kit.TypeScale.HeadingWeight))
							})
						ui.Text("halden.io").BaseStyle(s.FontSize(13), s.FontWeight(kit.TypeScale.LabelWeight), s.SingleLine(true)).
							Style(s.TextColor(func() s.Color { return tokens().Foreground }))
					})
				},
			},
			TitleBar: kit.TitleBarOptions{
				Style:     []s.Attr{s.When(phone, s.Wrap(true), s.Padding(8), s.Gap(6))},
				Embedded:  true,
				MinHeight: 46,
				Leading: func() {
					kit.SidebarToggle(collapsed, "Toggle metrics sidebar", kit.Override{})
					ui.Text(nav).BaseStyle(s.FontSize(14), s.FontWeight(kit.TypeScale.HeadingWeight), s.SingleLine(true)).
						Style(s.TextColor(func() s.Color { return tokens().Foreground }))
				},
				Trailing: func() {
					blockSegmentedControl(period, "Analytics time window", "7d", "30d", "90d")
					ui.ButtonBase().Role(ui.RoleToggleButton).Label("Compare baseline").Checked(compare).
						BaseStyle(
							s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(5),
							s.Height(30), s.MinHeight(30), s.Padding(0, 10), s.Radius(9),
							s.BorderWidth(1), s.NoShrink(true), s.Cursor(s.CursorPointer),
						).
						Style(s.Dynamic(func() s.Attr {
							t := tokens()
							if compare.Get() {
								return s.Of(s.Background(t.SurfaceMuted), s.BorderColor(t.Foreground), s.TextColor(t.Foreground))
							}
							return s.Of(s.Background(t.Surface), s.BorderColor(t.Border), s.TextColor(t.TextSecondary))
						})).
						OnClick(func() { compare.Set(!compare.Peek()) }).
						Children(func() {
							ui.Icon(lucide.GitCompareArrows()).BaseStyle(s.Size(13)).AccessHidden(true)
							ui.Text("Compare").BaseStyle(s.FontSize(12), s.NoWrap(true))
						})
					kit.Button("Export", kit.ButtonOptions{
						Variant: kit.Secondary,
						Size:    kit.Small,
						Override: kit.Override{
							Leading: func() { ui.Icon(lucide.Download()).BaseStyle(s.Size(13)).AccessHidden(true) },
							Style:   []s.Attr{s.MinHeight(30), s.Height(30), s.Radius(9)},
						},
					}).OnClick(notifyAction("Exported halden.io analytics CSV"))
				},
			},
			Sidebar: func() {
				screenEmbeddedSidebar(nav, "Analytics navigation", nil, func() {
					ui.Column().BaseStyle(s.Width(s.Fill), s.Padding(10, 12), s.Gap(8)).Children(func() {
						kit.StatusDot(kit.StatusDotOptions{Tone: kit.BadgeSuccess, Label: "Online now · 142", Size: 7})
						ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8)).Children(func() {
							kit.AvatarWith("Chloe Nguyen", kit.AvatarOptions{Size: kit.AvatarSM, Status: kit.AvatarOnline})
							ui.Column().BaseStyle(s.MinWidth(0), s.Grow(1)).Children(func() {
								ui.Text("Chloe Nguyen").BaseStyle(s.FontSize(12), s.FontWeight(kit.TypeScale.LabelWeight), s.SingleLine(true)).
									Style(s.TextColor(func() s.Color { return tokens().Foreground }))
								ui.Text("chloe@halden.io").BaseStyle(s.FontSize(10.5), s.SingleLine(true)).
									Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
							})
						})
					})
				}, func() {
					kit.SidebarItem("Overview", "Overview", kit.SidebarItemOptions{Icon: lucide.LayoutDashboard()})
					kit.SidebarItem("Pages", "Pages", kit.SidebarItemOptions{Icon: lucide.FileText()})
					kit.SidebarItem("Sources", "Sources", kit.SidebarItemOptions{Icon: lucide.Share2()})
					kit.SidebarItem("Locations", "Locations", kit.SidebarItemOptions{Icon: lucide.Globe()})
					kit.SidebarItem("Devices", "Devices", kit.SidebarItemOptions{Icon: lucide.Monitor()})
					kit.SidebarItem("Goals", "Goals", kit.SidebarItemOptions{Icon: lucide.Target(), Badge: "6"})

					screenSidebarHeading("Saved views")
					kit.SidebarItem("Launch week", "Launch week", kit.SidebarItemOptions{Icon: lucide.Bookmark()})
					kit.SidebarItem("Pricing page", "Pricing page", kit.SidebarItemOptions{Icon: lucide.Tag()})
					kit.SidebarItem("DACH visitors", "DACH visitors", kit.SidebarItemOptions{Icon: lucide.Compass()})
				})
			},
			Content: func() {
				kit.ScrollArea(kit.ScrollAreaOptions{
					FadeEdges: true,
					FadeColor: s.Palette.Background,
					Label:     "Metrics workspace",
					Style:     []s.Attr{s.Grow(1), s.Width(s.Fill), s.MinHeight(0)},
				}, func() {
					ui.Column().BaseStyle(s.Width(s.Fill), s.Padding(16), s.Gap(14), s.MinWidth(0)).Children(func() {
						// 5 clickable KPI cards
						ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Wrap(true), s.Gap(8), s.Width(s.Fill), s.MinWidth(0)).Children(func() {
							for _, k := range kpis {
								kpi := k
								selected := func() bool { return activeKPI.Get() == kpi.ID }
								curVal := func() string { return kpi.Values[max(0, min(2, period.Get()))] }
								curDelta := func() string { return kpi.Deltas[max(0, min(2, period.Get()))] }

								ui.ButtonBase().Role(ui.RoleRadio).Label("Metric "+kpi.Label).Checked(selected).
									BaseStyle(
										s.Direction(s.Vertical), s.Align(s.Start),
										s.Grow(1), s.Basis(126), s.MinWidth(118),
										s.Padding(11, 12), s.Gap(5), s.Radius(11), s.BorderWidth(1),
										s.Cursor(s.CursorPointer),
										ui.Animate(&ui.Transition{Animation: kit.MotionTokens().Spring.Snappy, Colors: true}),
									).
									Style(s.Dynamic(func() s.Attr {
										t := tokens()
										if selected() {
											return s.Of(s.Background(t.SurfaceMuted), s.BorderColor(t.Foreground))
										}
										return s.Of(
											s.Background(t.Surface),
											s.BorderColor(t.Border),
											s.Hover(s.Background(t.SurfaceMuted), s.BorderColor(t.BorderStrong)),
										)
									})).
									OnClick(func() { activeKPI.Set(kpi.ID) }).
									Children(func() {
										ui.Text(kpi.Label).BaseStyle(s.FontSize(11.5), s.SingleLine(true)).
											Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
										ui.Text(curVal).BaseStyle(s.FontSize(20), s.FontWeight(kit.TypeScale.HeadingWeight), s.FontFeatures("tnum"), s.LetterSpacing(-0.4), s.NoWrap(true)).
											Style(s.TextColor(func() s.Color { return tokens().Foreground }))
										renderDeltaInline(curDelta, func() int { return kpi.Dir }, func() bool { return kpi.Positive }, tokens)
									})
							}
						})

						// Dynamic LineChart reflecting clicked KPI card, 7d/30d/90d, and Compare toggle
						ui.For(chartMemo, func(k chartStateKey) string {
							return fmt.Sprintf("%s:%d:%v", k.ID, k.Period, k.Compare)
						}, func(k chartStateKey) {
							kpi := findKPI(k.ID)
							pi := max(0, min(2, k.Period))
							curVals := kpi.Current[pi]
							priorVals := kpi.Prior[pi]
							pts := make([]kit.LinePoint, len(curVals))
							for i, v := range curVals {
								lbl := fmt.Sprintf("D%d", i+1)
								if pi == 2 {
									lbl = fmt.Sprintf("W%d", i+1)
								}
								vals := map[string]float64{"current": v}
								if i < len(priorVals) {
									vals["prior"] = priorVals[i]
								}
								pts[i] = kit.LinePoint{Label: lbl, AxisLabel: lbl, Values: vals}
							}
							series := []kit.LineSeries{
								{Key: "current", Label: kpi.Label + " (" + periodNames[pi] + ")"},
							}
							if k.Compare {
								series = append(series, kit.LineSeries{Key: "prior", Label: "Prior period", Dashed: true})
							}
							kit.LineChart(pts, series, kit.LineChartOptions{
								Title:    kpi.Label + " · " + periodNames[pi],
								Subtitle: "Click any KPI card above to switch metric or toggle Compare for prior baseline",
								Unit:     kpi.Unit,
								Height:   205,
							})
						})

						// 3-column breakdown cards
						ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Wrap(true), s.Gap(10), s.Width(s.Fill), s.Align(s.Stretch)).Children(func() {
							breakdownCard(
								pagesTab, "Top pages", "Entry pages",
								[]metricsBreakdownItem{
									{"/", "32,093", 1.0},
									{"/pricing", "14,940", 0.56},
									{"/product/invoicing", "8,853", 0.36},
									{"/signup", "6,640", 0.28},
									{"/changelog", "3,652", 0.16},
								},
								[]metricsBreakdownItem{
									{"/pricing", "18,420", 1.0},
									{"/", "15,190", 0.82},
									{"/blog/net-30", "6,810", 0.42},
									{"/docs/api", "4,120", 0.24},
									{"/signup", "2,890", 0.18},
								},
							)
							breakdownCard(
								refTab, "Referrers", "Campaigns",
								[]metricsBreakdownItem{
									{"Direct", "19,920", 1.0},
									{"Google", "14,940", 0.75},
									{"X / Twitter", "4,703", 0.28},
									{"Hacker News", "3,431", 0.22},
									{"GitHub", "2,656", 0.18},
								},
								[]metricsBreakdownItem{
									{"q4-launch-26", "9,410", 1.0},
									{"eu-invoicing", "6,280", 0.67},
									{"dev-newsletter", "3,890", 0.41},
									{"partner-referral", "2,110", 0.22},
									{"docs-cta", "1,420", 0.15},
								},
							)
							breakdownCard(
								geoTab, "Countries", "Cities",
								[]metricsBreakdownItem{
									{"United States", "18,813", 1.0},
									{"Germany", "6,087", 0.36},
									{"United Kingdom", "4,980", 0.30},
									{"Switzerland", "3,320", 0.20},
									{"Canada", "2,213", 0.14},
								},
								[]metricsBreakdownItem{
									{"San Francisco", "5,420", 1.0},
									{"Berlin", "3,890", 0.72},
									{"London", "3,410", 0.63},
									{"New York", "3,120", 0.58},
									{"Zurich", "2,040", 0.38},
								},
							)
						})
					})
				})
			},
		})
	})
}

type marketQuote struct {
	Symbol    string
	Name      string
	Price     float64
	Change    string
	ChangePct string
	Up        bool
	Held      int
	Open      string
	High      string
	Low       string
	Volume    string
	MktCap    string
	Series    [5][]float64 // 1D, 5D, 1M, 6M, 1Y
}

type marketOrder struct {
	ID     string
	Side   string
	Kind   string
	Symbol string
	Shares int
	Price  float64
}

func sampleMarketQuotes() []marketQuote {
	return []marketQuote{
		{
			Symbol: "NVDA", Name: "NVIDIA Corp.", Price: 212.04, Change: "+3.73", ChangePct: "+1.79%", Up: true, Held: 120,
			Open: "208.10", High: "214.60", Low: "207.42", Volume: "134M", MktCap: "5.18T",
			Series: [5][]float64{
				{208.1, 208.8, 209.4, 208.9, 210.2, 211.4, 210.8, 212.9, 214.1, 212.04},
				{198.4, 201.2, 200.5, 203.8, 206.1, 205.4, 208.2, 210.6, 209.8, 212.04},
				{184.0, 189.5, 186.2, 194.8, 199.1, 195.4, 203.2, 207.8, 209.4, 212.04},
				{148.2, 156.0, 162.4, 158.9, 171.2, 184.5, 179.0, 196.4, 205.1, 212.04},
				{121.0, 134.5, 142.8, 138.0, 159.4, 168.2, 181.6, 194.0, 202.5, 212.04},
			},
		},
		{
			Symbol: "AAPL", Name: "Apple Inc.", Price: 268.14, Change: "-1.92", ChangePct: "-0.71%", Up: false, Held: 45,
			Open: "270.06", High: "271.20", Low: "266.85", Volume: "48M", MktCap: "4.04T",
			Series: [5][]float64{
				{270.1, 269.8, 270.4, 269.2, 268.9, 267.6, 268.4, 267.9, 268.3, 268.14},
				{271.8, 270.9, 272.1, 269.8, 268.5, 269.4, 268.2, 267.5, 268.6, 268.14},
				{258.4, 261.0, 264.2, 263.8, 267.1, 270.4, 272.2, 269.8, 269.0, 268.14},
				{232.0, 238.5, 245.1, 249.8, 254.0, 258.2, 261.9, 266.4, 271.0, 268.14},
				{212.4, 219.8, 226.1, 234.5, 241.0, 248.6, 255.2, 261.0, 269.4, 268.14},
			},
		},
		{
			Symbol: "MSFT", Name: "Microsoft Corp.", Price: 538.49, Change: "+6.80", ChangePct: "+1.28%", Up: true, Held: 22,
			Open: "531.69", High: "540.12", Low: "530.40", Volume: "24M", MktCap: "3.99T",
			Series: [5][]float64{
				{531.7, 532.8, 534.1, 533.5, 535.2, 536.9, 536.1, 537.8, 539.2, 538.49},
				{521.4, 524.0, 526.8, 525.9, 529.4, 532.1, 531.8, 534.9, 536.2, 538.49},
				{502.0, 508.5, 514.2, 511.8, 519.0, 524.6, 528.1, 531.9, 535.4, 538.49},
				{468.2, 476.0, 484.5, 491.0, 498.4, 506.2, 514.8, 522.1, 531.0, 538.49},
				{429.0, 441.5, 455.2, 468.0, 479.4, 492.8, 504.1, 518.6, 529.4, 538.49},
			},
		},
		{
			Symbol: "AMZN", Name: "Amazon.com Inc.", Price: 240.70, Change: "+4.16", ChangePct: "+1.76%", Up: true, Held: 35,
			Open: "236.54", High: "241.90", Low: "235.90", Volume: "41M", MktCap: "2.56T",
			Series: [5][]float64{
				{236.5, 237.2, 238.1, 237.8, 238.9, 239.6, 239.1, 240.2, 241.1, 240.70},
				{231.0, 233.4, 232.8, 235.1, 236.4, 237.9, 238.5, 239.2, 239.8, 240.70},
				{219.4, 222.8, 225.1, 224.0, 228.6, 231.4, 234.9, 237.2, 239.0, 240.70},
				{196.0, 202.4, 208.1, 212.5, 218.9, 224.2, 229.6, 234.0, 237.8, 240.70},
				{178.5, 186.2, 194.0, 201.8, 209.4, 217.2, 224.8, 231.0, 236.5, 240.70},
			},
		},
		{
			Symbol: "GOOGL", Name: "Alphabet Inc.", Price: 287.37, Change: "+4.27", ChangePct: "+1.51%", Up: true, Held: 30,
			Open: "283.10", High: "288.90", Low: "282.40", Volume: "29M", MktCap: "3.48T",
			Series: [5][]float64{
				{283.1, 283.8, 284.5, 284.0, 285.2, 286.1, 285.7, 286.8, 287.9, 287.37},
				{276.4, 278.9, 280.1, 279.6, 281.8, 283.4, 284.2, 285.6, 286.4, 287.37},
				{262.0, 266.4, 269.8, 271.2, 274.9, 278.1, 281.4, 283.8, 285.9, 287.37},
				{228.5, 236.0, 244.2, 251.8, 258.4, 265.1, 271.9, 278.4, 283.2, 287.37},
				{194.0, 206.5, 218.2, 229.4, 241.0, 252.8, 264.1, 273.5, 281.0, 287.37},
			},
		},
		{
			Symbol: "META", Name: "Meta Platforms", Price: 742.60, Change: "-6.29", ChangePct: "-0.84%", Up: false, Held: 12,
			Open: "748.89", High: "751.40", Low: "739.10", Volume: "16M", MktCap: "1.88T",
			Series: [5][]float64{
				{748.9, 747.8, 746.4, 747.1, 745.2, 744.0, 743.5, 742.1, 743.0, 742.60},
				{752.4, 750.1, 749.2, 747.8, 746.5, 745.1, 744.2, 743.8, 743.1, 742.60},
				{718.0, 726.4, 734.2, 741.8, 749.5, 754.0, 751.2, 747.8, 744.9, 742.60},
				{648.0, 664.2, 681.5, 698.0, 712.4, 728.6, 739.1, 748.2, 745.8, 742.60},
				{582.0, 608.4, 629.1, 652.0, 676.8, 698.4, 719.2, 736.0, 748.1, 742.60},
			},
		},
		{
			Symbol: "NFLX", Name: "Netflix Inc.", Price: 118.45, Change: "+1.25", ChangePct: "+1.07%", Up: true, Held: 60,
			Open: "117.20", High: "119.10", Low: "116.85", Volume: "21M", MktCap: "506B",
			Series: [5][]float64{
				{117.2, 117.5, 117.8, 117.4, 117.9, 118.2, 118.0, 118.3, 118.6, 118.45},
				{114.8, 115.4, 115.9, 116.2, 116.8, 117.1, 117.5, 117.9, 118.2, 118.45},
				{109.2, 110.8, 112.1, 111.6, 113.4, 114.9, 116.0, 116.8, 117.6, 118.45},
				{96.4, 99.8, 102.5, 105.1, 107.8, 110.4, 112.9, 115.1, 116.9, 118.45},
				{84.0, 88.2, 92.6, 96.4, 100.8, 104.5, 108.9, 112.4, 115.8, 118.45},
			},
		},
	}
}

func renderMarketTerminalScreen() {
	tokens := kit.CurrentTokens()
	win := ui.Current()
	quotes := sampleMarketQuotes()

	nav := ui.NewSignal("NVDA")
	activeSymbol := ui.NewSignal("NVDA")
	collapsed := ui.NewSignal(false)
	timeframe := ui.NewSignal(3) // 0=1D, 1=5D, 2=1M, 3=6M, 4=1Y
	side := ui.NewSignal(0)      // 0=Buy, 1=Sell
	orderType := ui.NewSignal(0) // 0=Market, 1=Limit
	shares := ui.NewSignal(10.0)
	limitPrice := ui.NewSignal(210.0)
	buyingPower := ui.NewSignal(24860.35)
	orderSeq := 2
	openOrders := ui.NewSignalFunc([]marketOrder{
		{ID: "ord-1", Side: "Sell", Kind: "Limit", Symbol: "MSFT", Shares: 4, Price: 545.00},
		{ID: "ord-2", Side: "Buy", Kind: "Limit", Symbol: "AAPL", Shares: 15, Price: 262.00},
	}, nil)

	initHoldings := make(map[string]int, len(quotes))
	for _, q := range quotes {
		initHoldings[q.Symbol] = q.Held
	}
	holdings := ui.NewSignalFunc(initHoldings, maps.Equal[map[string]int])

	findQuote := func(sym string) marketQuote {
		for _, q := range quotes {
			if q.Symbol == sym {
				return q
			}
		}
		return quotes[0]
	}

	ui.Watch(nav.Get, func(cur, _ string) {
		for _, q := range quotes {
			if q.Symbol == cur {
				activeSymbol.Set(cur)
				return
			}
		}
	})

	ui.Watch(activeSymbol.Get, func(sym, prev string) {
		if sym != prev {
			q := findQuote(sym)
			limitPrice.Set(q.Price)
		}
	})

	type marketChartKey struct {
		Symbol string
		TF     int
	}
	chartMemo := ui.NewMemoFunc(func() []marketChartKey {
		return []marketChartKey{{Symbol: activeSymbol.Get(), TF: timeframe.Get()}}
	}, nil)

	calcExecPrice := func(sym string, ordType int, lim float64) float64 {
		q := findQuote(sym)
		if ordType == 1 && lim > 0 {
			return lim
		}
		return q.Price
	}
	execPrice := func() float64 {
		return calcExecPrice(activeSymbol.Get(), orderType.Get(), limitPrice.Get())
	}
	estTotal := func() float64 {
		return shares.Get() * execPrice()
	}

	screenWindowFrame(680, func() {
		kit.Scaffold(kit.ScaffoldOptions{
			Embedded:          true,
			FullWidthTitleBar: false,
			SidebarWidth:      ui.NewSignal[float32](196),
			SidebarLimits:     ui.SplitLimits{FirstMin: 160, FirstMax: 240, SecondMin: 260},
			SidebarCollapsed:  collapsed,
			CompactWidth:      900,
			StartBar: kit.TitleBarOptions{
				Embedded:  true,
				MinHeight: 46,
				Leading: func() {
					ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(7)).Children(func() {
						ui.Icon(lucide.Briefcase()).BaseStyle(s.Size(15)).
							Style(s.TextColor(func() s.Color { return tokens().Foreground })).AccessHidden(true)
						ui.Text("Individual").BaseStyle(s.FontSize(13), s.FontWeight(kit.TypeScale.LabelWeight)).
							Style(s.TextColor(func() s.Color { return tokens().Foreground }))
					})
				},
			},
			TitleBar: kit.TitleBarOptions{
				Style:     []s.Attr{s.When(phone, s.Wrap(true), s.Padding(8), s.Gap(6))},
				Embedded:  true,
				MinHeight: 46,
				Leading: func() {
					kit.SidebarToggle(collapsed, "Toggle market sidebar", kit.Override{})
					ui.Text(func() string {
						q := findQuote(activeSymbol.Get())
						return q.Symbol + " · " + q.Name
					}).BaseStyle(s.FontSize(13.5), s.FontWeight(kit.TypeScale.HeadingWeight), s.SingleLine(true)).
						Style(s.TextColor(func() s.Color { return tokens().Foreground }))
				},
				Trailing: func() {
					ui.Text("NASDAQ · Market open").BaseStyle(s.FontSize(11.5), s.NoWrap(true)).
						Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
				},
			},
			Sidebar: func() {
				screenEmbeddedSidebar(nav, "Market watchlist", nil, func() {
					ui.Column().BaseStyle(s.Width(s.Fill), s.Padding(10, 12), s.Gap(8)).Children(func() {
						ui.Column().BaseStyle(s.Gap(1)).Children(func() {
							ui.Text("Account value").BaseStyle(s.FontSize(11)).
								Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
							ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Baseline), s.Justify(s.SpaceBetween), s.Width(s.Fill)).Children(func() {
								ui.Text("$97,034.95").BaseStyle(s.FontSize(14), s.FontWeight(kit.TypeScale.HeadingWeight), s.FontFeatures("tnum")).
									Style(s.TextColor(func() s.Color { return tokens().Foreground }))
								ui.Text("+1.11%").BaseStyle(s.FontSize(11), s.FontWeight(kit.TypeScale.LabelWeight), s.FontFeatures("tnum")).
									Style(s.TextColor(func() s.Color { return tokens().Success }))
							})
						})
						ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8)).Children(func() {
							kit.AvatarWith("Ava Mitchell", kit.AvatarOptions{Size: kit.AvatarSM, Status: kit.AvatarOnline})
							ui.Column().BaseStyle(s.MinWidth(0), s.Grow(1)).Children(func() {
								ui.Text("Ava Mitchell").BaseStyle(s.FontSize(12), s.FontWeight(kit.TypeScale.LabelWeight), s.SingleLine(true)).
									Style(s.TextColor(func() s.Color { return tokens().Foreground }))
								ui.Text("Margin enabled").BaseStyle(s.FontSize(10.5), s.SingleLine(true)).
									Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
							})
						})
					})
				}, func() {
					sidebarCountPill := func(label func() string) {
						ui.Box().
							BaseStyle(s.Padding(1, 7), s.Radius(999), s.BorderWidth(1), s.NoShrink(true)).
							Style(s.Dynamic(func() s.Attr {
								t := tokens()
								return s.Of(s.Background(t.SurfaceMuted), s.BorderColor(t.BorderSubtle))
							})).
							Children(func() {
								ui.Text(label).BaseStyle(s.FontSize(11), s.FontFeatures("tnum"), s.NoWrap(true)).
									Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
							})
					}
					kit.SidebarItem("Trade", "Trade", kit.SidebarItemOptions{Icon: lucide.CandlestickChart()})
					kit.SidebarItem("Positions", "Positions", kit.SidebarItemOptions{
						Icon: lucide.PieChart(),
						Trailing: func() {
							sidebarCountPill(func() string { return fmt.Sprintf("%d", len(quotes)) })
						},
					})
					kit.SidebarItem("Orders", "Orders", kit.SidebarItemOptions{
						Icon: lucide.ListChecks(),
						Trailing: func() {
							sidebarCountPill(func() string { return fmt.Sprintf("%d", len(openOrders.Get())) })
						},
					})

					screenSidebarHeading("Watchlist")
					for _, q := range quotes {
						item := q
						kit.SidebarItem(item.Symbol, item.Symbol, kit.SidebarItemOptions{
							Trailing: func() {
								ui.Column().BaseStyle(s.Align(s.End), s.NoShrink(true)).Children(func() {
									ui.Text(fmt.Sprintf("%.2f", item.Price)).
										BaseStyle(s.FontSize(11.5), s.FontFeatures("tnum"), s.FontWeight(kit.TypeScale.LabelWeight)).
										Style(s.TextColor(func() s.Color { return tokens().Foreground }))
									ui.Text(item.ChangePct).
										BaseStyle(s.FontSize(10.5), s.FontFeatures("tnum")).
										Style(s.TextColor(func() s.Color {
											t := tokens()
											if item.Up {
												return t.Success
											}
											return t.Danger
										}))
								})
							},
						})
					}
				})
			},
			Content: func() {
				kit.ScrollArea(kit.ScrollAreaOptions{
					FadeEdges: true,
					FadeColor: s.Palette.Background,
					Label:     "Market workspace",
					Style:     []s.Attr{s.Grow(1), s.Width(s.Fill), s.MinHeight(0)},
				}, func() {
					ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Wrap(true), s.Align(s.Start), s.Width(s.Fill), s.Padding(16), s.Gap(14), s.MinWidth(0)).Children(func() {
						// Left/Main quote + chart column
						ui.Column().BaseStyle(s.Grow(1), s.Basis(390), s.MinWidth(260), s.Gap(12)).Children(func() {
							// Price + OHLCV summary
							ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.End), s.Justify(s.SpaceBetween), s.Wrap(true), s.Width(s.Fill), s.Gap(10)).Children(func() {
								ui.Column().BaseStyle(s.Gap(2)).Children(func() {
									ui.Text(func() string { return findQuote(activeSymbol.Get()).Name }).
										BaseStyle(s.FontSize(12)).
										Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
									ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Baseline), s.Gap(8)).Children(func() {
										ui.Text(func() string {
											return fmt.Sprintf("$%.2f", findQuote(activeSymbol.Get()).Price)
										}).BaseStyle(s.FontSize(26), s.FontWeight(kit.TypeScale.HeadingWeight), s.FontFeatures("tnum"), s.LetterSpacing(-0.6)).
											Style(s.TextColor(func() s.Color { return tokens().Foreground }))
										ui.Text(func() string {
											q := findQuote(activeSymbol.Get())
											return fmt.Sprintf("%s (%s)", q.Change, q.ChangePct)
										}).BaseStyle(s.FontSize(12.5), s.FontWeight(kit.TypeScale.LabelWeight), s.FontFeatures("tnum")).
											Style(s.TextColor(func() s.Color {
												t := tokens()
												if findQuote(activeSymbol.Get()).Up {
													return t.Success
												}
												return t.Danger
											}))
									})
								})
								blockSegmentedControl(timeframe, "Chart timeframe", "1D", "5D", "1M", "6M", "1Y")
							})

							// OHLCV bar
							kit.SurfaceMuted(func() {
								ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Wrap(true), s.Justify(s.SpaceBetween), s.Width(s.Fill), s.Gap(10)).Children(func() {
									ohlcItem := func(k string, v func() string) {
										ui.Column().BaseStyle(s.Gap(1), s.NoShrink(true)).Children(func() {
											ui.Text(k).BaseStyle(s.FontSize(10.5)).
												Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
											ui.Text(v).BaseStyle(s.FontSize(12), s.FontWeight(kit.TypeScale.LabelWeight), s.FontFeatures("tnum")).
												Style(s.TextColor(func() s.Color { return tokens().Foreground }))
										})
									}
									ohlcItem("Open", func() string { return findQuote(activeSymbol.Get()).Open })
									ohlcItem("High", func() string { return findQuote(activeSymbol.Get()).High })
									ohlcItem("Low", func() string { return findQuote(activeSymbol.Get()).Low })
									ohlcItem("Volume", func() string { return findQuote(activeSymbol.Get()).Volume })
									ohlcItem("Mkt cap", func() string { return findQuote(activeSymbol.Get()).MktCap })
								})
							}, s.Width(s.Fill), s.Padding(10, 12), s.Radius(10))

							// Dual-series Price + MA 20 LineChart
							ui.For(chartMemo, func(k marketChartKey) string {
								return fmt.Sprintf("%s:%d", k.Symbol, k.TF)
							}, func(k marketChartKey) {
								q := findQuote(k.Symbol)
								tfNames := []string{"1D", "5D", "1M", "6M", "1Y"}
								tf := max(0, min(len(q.Series)-1, k.TF))
								raw := q.Series[tf]
								pts := make([]kit.LinePoint, len(raw))
								var sum float64
								for i, v := range raw {
									sum += v
									ma := sum / float64(i+1)
									lbl := fmt.Sprintf("T%d", i+1)
									pts[i] = kit.LinePoint{
										Label:     lbl,
										AxisLabel: lbl,
										Values:    map[string]float64{"price": v, "ma20": ma},
									}
								}
								kit.LineChart(pts, []kit.LineSeries{
									{Key: "price", Label: q.Symbol + " Price"},
									{Key: "ma20", Label: "MA 20", Dashed: true},
								}, kit.LineChartOptions{
									Title:       q.Symbol + " · " + tfNames[tf],
									Subtitle:    "Price vs 20-period moving average",
									Height:      235,
									FormatValue: func(v float64) string { return fmt.Sprintf("$%.2f", v) },
								})
							})
						})

						// Right Order Ticket + Open Orders
						ui.Column().BaseStyle(s.Grow(1), s.Basis(236), s.MinWidth(220), s.MaxWidth(340), s.Gap(12)).Children(func() {
							kit.Surface(func() {
								ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill)).Children(func() {
									ui.Text(func() string { return "Trade " + activeSymbol.Get() }).
										BaseStyle(s.FontSize(14), s.FontWeight(kit.TypeScale.HeadingWeight)).
										Style(s.TextColor(func() s.Color { return tokens().Foreground }))
									ui.Text(func() string { return fmt.Sprintf("%d shares held", holdings.Get()[activeSymbol.Get()]) }).
										BaseStyle(s.FontSize(11), s.FontFeatures("tnum")).
										Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
								})

								ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill), s.Gap(8), s.Wrap(true)).Children(func() {
									blockSegmentedControl(side, "Order side", "Buy", "Sell")
									blockSegmentedControl(orderType, "Order type", "Market", "Limit")
								})

								ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill)).Children(func() {
									ui.Text("Shares").BaseStyle(s.FontSize(12.5), s.FontWeight(kit.TypeScale.LabelWeight)).
										Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
									ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10), s.NoShrink(true)).Children(func() {
										ui.Text(func() string { return fmt.Sprintf("%.0f", shares.Get()) }).
											BaseStyle(s.FontSize(13), s.FontWeight(kit.TypeScale.LabelWeight), s.FontFeatures("tnum"), s.NoWrap(true)).
											Style(s.TextColor(func() s.Color { return tokens().Foreground }))
										kit.Stepper(shares, kit.NumberOptions{
											Label: "Order shares",
											Min:   1,
											Max:   500,
											Step:  1,
										})
									})
								})

								ui.Show(func() bool { return orderType.Get() == 1 }, func() {
									ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill)).Children(func() {
										ui.Text("Limit price").BaseStyle(s.FontSize(12.5), s.FontWeight(kit.TypeScale.LabelWeight)).
											Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
										kit.NumberInput(limitPrice, kit.NumberOptions{
											Label:  "Limit price",
											Prefix: "$",
											Min:    1,
											Max:    5000,
											Step:   0.5,
											Style:  []s.Attr{s.Width(132)},
										})
									})
								})

								kit.PropertyList(func() {
									kit.KeyValue("Market price", func() string {
										return fmt.Sprintf("$%.2f", findQuote(activeSymbol.Get()).Price)
									}, kit.Override{})
									kit.Separator()
									ui.Show(func() bool { return side.Get() == 1 }, func() {
										kit.KeyValue("Est. proceeds", func() string {
											return "$" + formatMoneyComma(estTotal())
										}, kit.Override{})
									}, func() {
										kit.KeyValue("Estimated cost", func() string {
											return "$" + formatMoneyComma(estTotal())
										}, kit.Override{})
									})
									kit.Separator()
									kit.KeyValue("Buying power", func() string {
										return "$" + formatMoneyComma(buyingPower.Get())
									}, kit.Override{})
								}, s.Padding(10, 12), s.Gap(8), s.Radius(10))

								kit.Button(func() string {
									verb := "Buy"
									if side.Get() == 1 {
										verb = "Sell"
									}
									return fmt.Sprintf("%s %.0f %s", verb, shares.Get(), activeSymbol.Get())
								}, kit.ButtonOptions{
									Variant: kit.Primary,
									Override: kit.Override{
										Style: []s.Attr{s.Width(s.Fill)},
									},
								}).OnClick(func() {
									verb := "Buy"
									if side.Peek() == 1 {
										verb = "Sell"
									}
									kind := "Market"
									if orderType.Peek() == 1 {
										kind = "Limit"
									}
									qty := int(shares.Peek())
									sym := activeSymbol.Peek()
									px := calcExecPrice(sym, orderType.Peek(), limitPrice.Peek())
									total := float64(qty) * px

									if verb == "Buy" {
										if total > buyingPower.Peek() {
											win.AddToast(ui.Toast{
												Title: fmt.Sprintf("Insufficient buying power ($%s needed)", formatMoneyComma(total)),
												Type:  "error",
											})
											return
										}
										buyingPower.Set(buyingPower.Peek() - total)
									} else {
										held := holdings.Peek()[sym]
										if qty > held {
											win.AddToast(ui.Toast{
												Title: fmt.Sprintf("Insufficient %s shares (%d held)", sym, held),
												Type:  "error",
											})
											return
										}
										nextH := maps.Clone(holdings.Peek())
										nextH[sym] = held - qty
										holdings.Set(nextH)
									}

									orderSeq++
									cur := slices.Clone(openOrders.Peek())
									cur = append([]marketOrder{{
										ID:     fmt.Sprintf("ord-%d", orderSeq),
										Side:   verb,
										Kind:   kind,
										Symbol: sym,
										Shares: qty,
										Price:  px,
									}}, cur...)
									openOrders.Set(cur)
									win.AddToast(ui.Toast{
										Title: fmt.Sprintf("%s %d %s (%s @ $%.2f)", verb, qty, sym, kind, px),
										Type:  "success",
									})
								})
							}, s.Width(s.Fill), s.Padding(14), s.Gap(12), s.Radius(12))

							// Open orders panel
							kit.Surface(func() {
								ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill)).Children(func() {
									ui.Text("Open orders").BaseStyle(s.FontSize(13), s.FontWeight(kit.TypeScale.HeadingWeight)).
										Style(s.TextColor(func() s.Color { return tokens().Foreground }))
									ui.Text(func() string { return fmt.Sprintf("%d", len(openOrders.Get())) }).
										BaseStyle(s.FontSize(11.5), s.FontFeatures("tnum")).
										Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
								})
								ui.Show(func() bool { return len(openOrders.Get()) == 0 }, func() {
									ui.Text("No active orders").BaseStyle(s.FontSize(12)).
										Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
								}, func() {
									ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(8)).Children(func() {
										ui.For(openOrders, func(o marketOrder) string { return o.ID }, func(o marketOrder) {
											ord := o
											ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill), s.Padding(8, 10), s.Radius(9), s.BorderWidth(1), s.Gap(8)).
												Style(s.Dynamic(func() s.Attr {
													t := tokens()
													return s.Of(s.Background(t.SurfaceMuted), s.BorderColor(t.BorderSubtle))
												})).
												Children(func() {
													ui.Column().BaseStyle(s.Gap(1), s.MinWidth(0), s.Grow(1)).Children(func() {
														ui.Text(fmt.Sprintf("%s %d %s", ord.Side, ord.Shares, ord.Symbol)).
															BaseStyle(s.FontSize(12), s.FontWeight(kit.TypeScale.LabelWeight), s.SingleLine(true)).
															Style(s.TextColor(func() s.Color { return tokens().Foreground }))
														ui.Text(fmt.Sprintf("%s @ $%.2f", ord.Kind, ord.Price)).
															BaseStyle(s.FontSize(11), s.FontFeatures("tnum"), s.SingleLine(true)).
															Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
													})
													kit.Button("Cancel", kit.ButtonOptions{
														Variant: kit.Ghost,
														Size:    kit.Small,
														Override: kit.Override{
															Style: []s.Attr{s.MinHeight(24), s.Height(24), s.Padding(0, 8), s.Radius(7)},
														},
													}).Label("Cancel " + ord.ID).OnClick(func() {
														cur := openOrders.Peek()
														idx := slices.IndexFunc(cur, func(x marketOrder) bool { return x.ID == ord.ID })
														if idx < 0 {
															return
														}
														canceled := cur[idx]
														next := slices.Delete(slices.Clone(cur), idx, idx+1)
														openOrders.Set(next)
														if canceled.Side == "Buy" {
															buyingPower.Set(buyingPower.Peek() + float64(canceled.Shares)*canceled.Price)
														} else {
															nextH := maps.Clone(holdings.Peek())
															nextH[canceled.Symbol] += canceled.Shares
															holdings.Set(nextH)
														}
														win.AddToast(ui.Toast{Title: "Canceled " + canceled.Side + " " + canceled.Symbol})
													})
												})
										})
									})
								})
							}, s.Width(s.Fill), s.Padding(14), s.Gap(10), s.Radius(12))
						})
					})
				})
			},
		})
	})
}

func formatMoneyComma(v float64) string {
	whole := int(v)
	cents := int((v-float64(whole))*100 + 0.5)
	if cents >= 100 {
		whole++
		cents -= 100
	}
	return fmt.Sprintf("%s.%02d", formatIntComma(whole), cents)
}
