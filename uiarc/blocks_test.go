package uiarc_test

import (
	"strconv"
	"testing"

	kit "github.com/Cyenoch/mygoui/uiarc"
	style "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestDashboardBlocksRetainValues(test *testing.T) {
	count := ui.NewSignal("12")
	refreshed := false
	tester := ui.NewTesterWith(func() {
		kit.PageHeader("Overview", "Last hour", kit.Override{Trailing: func() {
			kit.Button("Refresh", kit.ButtonOptions{}).OnClick(func() { refreshed = true })
		}})
		kit.StatCard("Requests", count, kit.StatOptions{Card: kit.CardOptions{Footer: func() { ui.Text("Hourly") }}})
		kit.PropertyList(func() {
			kit.KeyValue("Region", "East", kit.Override{})
			kit.KeyValue("Total", count, kit.Override{})
		})
	}, 540, 420, ui.TesterOptions{})
	checkRetained(test, tester)
	if _, found := tester.AccessByRole(ui.RoleHeading, "Overview"); !found || !tester.HasExactText("Hourly") {
		test.Fatal("heading or card footer missing")
	}
	tester.Click("Refresh")
	before := tester.Stats().Made
	count.Set("42")
	tester.Frame()
	updated := 0
	for _, text := range tester.Texts() {
		if text == "42" {
			updated++
		}
	}
	if updated != 2 || !refreshed || tester.Stats().Made != before {
		test.Fatalf("dashboard failed to update in place: %v", tester.Texts())
	}
}

func TestStatCardTrendAndPageHeaderWithBreadcrumb(test *testing.T) {
	crumb := -1
	tester := ui.NewTesterWith(func() {
		ui.Column().Style(style.Padding(12), style.Gap(12)).Children(func() {
			kit.PageHeaderWith("Deployments", kit.PageHeaderOptions{
				Breadcrumb:   []string{"Workspace", "Production", "Deployments"},
				OnBreadcrumb: func(i int) { crumb = i },
				Description:  "Live release status",
			})
			kit.StatCard("Throughput", "12,480", kit.StatOptions{
				Delta:   "+14.2%",
				Caption: "Compared to last week",
			})
			kit.SettingsSection("Security", kit.CardOptions{Description: "Manage workspace keys"}, func() {
				ui.Text("Keys active")
			})
		})
	}, 520, 420, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)

	if !tester.HasExactText("+14.2%") || !tester.HasExactText("Compared to last week") || !tester.HasExactText("Manage workspace keys") {
		test.Fatalf("missing stat/header/section elements: %v", tester.Texts())
	}
	if err := tester.Click("Production"); err != nil {
		test.Fatal(err)
	}
	if crumb != 1 {
		test.Fatalf("breadcrumb click got %d, want 1", crumb)
	}
}

func TestSettingsShellKeepsNavigation(test *testing.T) {
	selected := ui.NewSignal("general")
	alerts := ui.NewSignal(false)
	tester := ui.NewTesterWith(func() {
		kit.SettingsShell(ui.NewSignal[float32](180), selected, kit.SettingsOptions{Label: "Settings"}, func(sidebar *kit.SidebarItems) {
			sidebar.Item("general", "General", kit.SidebarItemOptions{})
			sidebar.Item("mail", "Mail", kit.SidebarItemOptions{})
		}, func() {
			ui.Show(func() bool { return selected.Get() == "mail" }, func() {
				kit.SettingsSection("Notifications", kit.CardOptions{}, func() {
					kit.Switch(alerts, "Alerts", kit.CheckOptions{})
				})
			})
		})
	}, 640, 360, ui.TesterOptions{})
	checkRetained(test, tester)
	tester.Click("Mail")
	tester.Click("Alerts")
	tester.Click("General")
	if !alerts.Peek() || selected.Peek() != "general" || tester.HasExactText("Notifications") {
		test.Fatalf("settings did not preserve external values: %v", tester.Texts())
	}
}

func TestMasterDetailFilterAndRestore(test *testing.T) {
	rows := numberedRows(10_000)
	selected := ui.NewSignal(-1)
	query := ui.NewSignal("")
	reads := 0
	tester := ui.NewTesterWith(func() {
		kit.MasterDetail(ui.NewSignal[float32](220), kit.Collection[int, int]{
			Items: func() []int { reads++; return rows }, Key: rowKey, Name: strconv.Itoa,
			Selected: selected, Query: query, Search: kit.InputOptions{Label: "Filter"},
			List: kit.ListOptions{RowHeight: 32}, Empty: "No matches",
		}, kit.DetailOptions{
			Present: func() bool { return selected.Get() >= 0 }, Empty: "Choose a row",
			Content: func() { ui.Text(func() string { return "Detail " + strconv.Itoa(selected.Get()) }) },
		})
	}, 620, 340, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)
	if !tester.HasExactText("Choose a row") || tester.HasExactText("9999") {
		test.Fatal("initial detail or virtual viewport incorrect")
	}
	tester.Click("Filter")
	tester.Type("9999")
	before := reads
	tester.Click("9999")
	if !tester.HasExactText("Detail 9999") || reads != before {
		test.Fatal("choosing a row lost detail or reran filtering")
	}
	query.Set("missing")
	tester.Frame()
	if !tester.HasExactText("No matches") || !tester.HasExactText("Detail 9999") {
		test.Fatalf("empty filter lost the selected detail: %v", tester.Texts())
	}
	query.Set("")
	tester.Frame()
	if !tester.HasExactText("0") || tester.HasExactText("No matches") {
		test.Fatal("clearing search did not restore list")
	}
}

func TestConfirmFlowGuardsAction(test *testing.T) {
	locked := ui.NewSignal(false)
	deleted := 0
	tester := ui.NewTesterWith(func() {
		kit.ConfirmFlow("Remove", kit.ConfirmOptions{
			Title: "Remove file?", Confirm: "Delete", Cancel: "Keep", Destructive: true, Disabled: locked.Get,
			Trigger: kit.ButtonOptions{Variant: kit.Danger, Override: kit.Override{Style: []style.Attr{style.Width(140)}}},
		}, func() { deleted++; locked.Set(true) })
	}, 540, 360, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)
	tester.Click("Remove")
	tester.Key(0, ui.KeyEnter)
	if deleted != 0 || tester.HasExactText("Delete") {
		test.Fatal("Enter did not default to cancellation")
	}
	tester.Click("Remove")
	locked.Set(true)
	tester.Frame()
	tester.Click("Delete")
	if deleted != 0 || tester.HasExactText("Delete") {
		test.Fatal("action remained available after disabling")
	}
	locked.Set(false)
	tester.Frame()
	tester.Click("Remove")
	tester.Click("Delete")
	tester.Click("Remove")
	if deleted != 1 || tester.HasExactText("Delete") {
		test.Fatal("busy action ran twice or reopened")
	}
}

func TestFilterableCollectionHighlightsQueryMatches(test *testing.T) {
	query := ui.NewSignal("gate")
	items := []string{"Platform", "API gateway", "Build runners"}
	tokens := kit.Palette(false, kit.Blue)
	tester := ui.NewTesterWith(func() {
		kit.ThemeScope(tokens.Theme(), func() {
			kit.FilterableCollection(kit.Collection[string, string]{
				Items: func() []string { return items },
				Key:   func(s string) string { return s },
				Name:  func(s string) string { return s },
				Query: query,
				List:  kit.ListOptions{Label: "Services", Style: []style.Attr{style.Height(160)}},
			})
		})
	}, 360, 260, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)

	match, ok := tester.Find("API gateway")
	if !ok {
		test.Fatal("missing filtered item API gateway")
	}
	// newMatchHighlight paints Accent-tinted highlight under "gate" (under Blue accent, B > R + 8).
	hasHighlight := false
	img := tester.Image()
	for x := int(match.X); x < int(match.X+match.W); x++ {
		c := img.RGBAAt(x, int(match.Center().Y))
		if int(c.B) > int(c.R)+8 {
			hasHighlight = true
			break
		}
	}
	if !hasHighlight {
		test.Fatalf("expected themed Accent TextHighlight tint in %q row", "API gateway")
	}
}

func BenchmarkFilteredCollectionSelection(bench *testing.B) {
	rows := numberedRows(10_000)
	selected := ui.NewSignal(100)
	tester := ui.NewTesterWith(func() {
		kit.FilterableCollection(kit.Collection[int, int]{
			Items: func() []int { return rows }, Key: rowKey, Name: strconv.Itoa,
			Selected: selected, Query: ui.NewSignal("10"), List: kit.ListOptions{RowHeight: 32},
		})
	}, 360, 360, ui.TesterOptions{})
	bench.Cleanup(tester.Close)
	bench.ReportAllocs()
	for bench.Loop() {
		selected.Set(201 - selected.Peek())
		tester.Frame()
	}
}
