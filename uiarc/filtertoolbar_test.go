package uiarc_test

import (
	"fmt"
	"slices"
	"testing"

	kit "github.com/Cyenoch/mygoui/uiarc"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestFilterToolbarSearchAddRemoveClear(t *testing.T) {
	query := ui.NewSignal("")
	filters := ui.NewSignalFunc([]kit.FilterChip{
		{ID: "status", Label: "Status", Value: "Active"},
	}, slices.Equal)
	fields := []kit.FilterField{
		{
			ID: "status", Label: "Status",
			Options: []kit.FilterOption{{Value: "Active", Hint: "8"}, {Value: "Paused", Hint: "4"}},
		},
		{
			ID: "region", Label: "Region",
			Options: []kit.FilterOption{{Value: "us-east-1"}, {Value: "eu-west-1"}},
		},
	}

	tester := ui.NewTesterWith(func() {
		kit.FilterToolbar(filters, kit.FilterToolbarOptions{
			Label:  "Service filters",
			Query:  query,
			Search: kit.InputOptions{Label: "Filter services", Placeholder: "Filter services"},
			Fields: fields,
			ResultCount: func() string {
				return fmt.Sprintf("%d filters", len(filters.Get()))
			},
		})
	}, 720, 260, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)

	if !tester.HasExactText("Status") || !tester.HasExactText("Active") || !tester.HasExactText("1 filters") {
		t.Fatalf("initial chip or count missing: %v", tester.Texts())
	}

	// Open Add filter -> choose Region -> choose us-east-1
	if err := tester.Click("Add filter"); err != nil {
		t.Fatal(err)
	}
	if err := tester.Click("Region"); err != nil {
		t.Fatal(err)
	}
	if err := tester.Click("us-east-1"); err != nil {
		t.Fatal(err)
	}
	if len(filters.Peek()) != 2 || !tester.HasExactText("us-east-1") || !tester.HasExactText("2 filters") {
		t.Fatalf("adding filter failed: filters=%v texts=%v", filters.Peek(), tester.Texts())
	}

	// Remove Status chip
	if err := tester.Click("Remove Status"); err != nil {
		t.Fatal(err)
	}
	if len(filters.Peek()) != 1 || tester.HasExactText("Active") {
		t.Fatalf("removing chip failed: filters=%v texts=%v", filters.Peek(), tester.Texts())
	}

	// Type query then click Clear -> clears both query and remaining filter chips
	if err := tester.Click("Filter services"); err != nil {
		t.Fatal(err)
	}
	tester.Type("api")
	if query.Peek() != "api" {
		t.Fatalf("query=%q, want api", query.Peek())
	}
	if err := tester.Click("Clear all"); err != nil {
		t.Fatal(err)
	}
	if len(filters.Peek()) != 0 || query.Peek() != "" || !tester.HasExactText("0 filters") {
		t.Fatalf("Clear did not reset state: filters=%v query=%q texts=%v", filters.Peek(), query.Peek(), tester.Texts())
	}
}

func TestFilterToolbarNarrowChineseTextScaleNoOverflow(t *testing.T) {
	query := ui.NewSignal("")
	filters := ui.NewSignalFunc([]kit.FilterChip{
		{ID: "env", Label: "环境", Value: "生产集群"},
		{ID: "owner", Label: "负责人", Value: "张伟"},
	}, slices.Equal)

	tester := ui.NewTesterWith(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(16)).Children(func() {
			kit.FilterToolbar(filters, kit.FilterToolbarOptions{
				Label:  "筛选栏",
				Query:  query,
				Search: kit.InputOptions{Label: "搜索", Placeholder: "搜索服务"},
				Fields: []kit.FilterField{{ID: "env", Label: "环境", Options: []kit.FilterOption{{Value: "生产集群"}}}},
				ResultCount: func() string {
					return fmt.Sprintf("共 %d 项", len(filters.Get()))
				},
			})
		})
	}, 640, 320, ui.TesterOptions{
		ReduceMotion: true,
		Preferences:  ui.Preferences{TextScale: 1.5},
	})
	checkRetained(t, tester)

	for _, name := range []string{"Add filter", "Clear all", "Remove 环境", "共 2 项"} {
		bounds, ok := tester.Find(name)
		if !ok {
			t.Fatalf("missing control %q in narrow 1.5x layout: %v", name, tester.Texts())
		}
		if bounds.X < 0 || bounds.X+bounds.W > 640 || bounds.Y+bounds.H > 320 {
			t.Fatalf("%q overflowed 640px viewport at 1.5x text scale: %v", name, bounds)
		}
	}
}
