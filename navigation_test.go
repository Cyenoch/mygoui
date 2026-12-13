package mygoui_test

import (
	"testing"

	kit "github.com/Cyenoch/mygoui"
	style "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestCollapsibleMountsOnlyWhileExpanded(test *testing.T) {
	open := ui.NewSignal(false)
	mounts, cleanups := 0, 0
	tester := ui.NewTesterWith(func() {
		kit.Collapsible(kit.Disclosure{
			Title: "Advanced", Open: open,
			Trigger:    kit.Override{Content: kit.Slot{Render: func() ui.Element { return ui.Text("More") }}},
			PanelStyle: []style.Attr{style.Padding(0)},
			Content: func() {
				mounts++
				ui.OnCleanup(func() { cleanups++ })
				ui.Text("Details")
			},
		})
	}, 360, 200, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)
	if mounts != 0 || !tester.HasExactText("More") {
		test.Fatal("panel mounted before opening or custom trigger missing")
	}
	if err := tester.Focus("Advanced"); err != nil {
		test.Fatal(err)
	}
	tester.Key(0, ui.KeySpace)
	trigger, found := tester.AccessByRole(ui.RoleDisclosure, "Advanced")
	if !found || !trigger.Expanded || mounts != 1 || !tester.HasExactText("Details") {
		test.Fatal("Space did not expand the named disclosure")
	}
	open.Set(false)
	tester.Frame()
	if cleanups != 1 || tester.HasExactText("Details") {
		test.Fatal("closing did not dispose panel content")
	}
}

func TestAccordionSkipsDisabledWithoutClosingOtherSections(test *testing.T) {
	first, last := ui.NewSignal(true), ui.NewSignal(false)
	tester := ui.NewTesterWith(func() {
		kit.Accordion([]kit.Disclosure{
			{Title: "General", Open: first, Content: func() { ui.Text("Language") }},
			{Title: "Admin", Open: ui.NewSignal(false), Disabled: func() bool { return true }, Content: func() { ui.Text("Users") }},
			{Title: "Storage", Open: last, Content: func() { ui.Text("Usage") }},
		})
	}, 400, 340, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)
	if err := tester.Focus("General"); err != nil {
		test.Fatal(err)
	}
	tester.Key(0, ui.KeyDown)
	tester.Key(0, ui.KeyEnter)
	if !tester.Focused("Storage") || !first.Peek() || !last.Peek() {
		test.Fatal("arrow navigation or independent expansion failed")
	}
	tester.Key(0, ui.KeyHome)
	if !tester.Focused("General") {
		test.Fatal("Home did not return to first trigger")
	}
}

func TestBreadcrumbNavigatesAncestorsOnly(test *testing.T) {
	chosen := -1
	tester := ui.NewTesterWith(func() {
		kit.Breadcrumb([]string{"Home", "Team", "Settings"}, "Path", func(index int) { chosen = index })
	}, 420, 80, ui.TesterOptions{})
	checkRetained(test, tester)
	if err := tester.Focus("Team"); err != nil {
		test.Fatal(err)
	}
	tester.Key(0, ui.KeyEnter)
	current, found := tester.AccessByRole(ui.RoleText, "Settings")
	if chosen != 1 || !found || current.Current != ui.CurrentPage || current.Focusable {
		test.Fatalf("ancestor %d, current page %+v", chosen, current)
	}
}

func TestPaginationTracksShrinkingCollection(test *testing.T) {
	count := ui.NewSignal(21)
	var pages *kit.PaginationState
	tester := ui.NewTesterWith(func() {
		pages = kit.NewPagination(count, 10)
		kit.Pagination(pages, kit.PaginationOptions{Label: "Results"})
	}, 360, 100, ui.TesterOptions{})
	checkRetained(test, tester)
	made := tester.Stats().Made
	for range 2 {
		if err := tester.Click("Next page"); err != nil {
			test.Fatal(err)
		}
	}
	start, end := pages.Bounds()
	if start != 20 || end != 21 || pages.Page() != 3 || !tester.HasExactText("3 / 3") {
		test.Fatalf("last page %d, slice [%d:%d]", pages.Page(), start, end)
	}
	count.Set(3)
	tester.Frame()
	previous, found := tester.AccessByRole(ui.RoleButton, "Previous page")
	if !found || !previous.Disabled || pages.Page() != 1 {
		test.Fatal("shrinking results left an unreachable page selected")
	}
	count.Set(0)
	tester.Frame()
	start, end = pages.Bounds()
	if start != 0 || end != 0 || !tester.HasExactText("0 / 0") || tester.Stats().Made != made {
		test.Fatal("empty collection must have empty bounds without remounting")
	}
	count.Set(21)
	tester.Frame()
	if pages.Page() != 1 {
		test.Fatal("restoring results resurrected an out-of-range page")
	}
}

func BenchmarkRetainedPagination(bench *testing.B) {
	var pages *kit.PaginationState
	tester := ui.NewTesterWith(func() {
		pages = kit.NewPagination(ui.NewSignal(1000000), 10)
		kit.Pagination(pages, kit.PaginationOptions{Label: "Results"})
	}, 360, 100, ui.TesterOptions{ReduceMotion: true})
	bench.Cleanup(tester.Close)
	bench.ReportAllocs()
	for bench.Loop() {
		pages.GoTo(5 - pages.Page())
		tester.Frame()
	}
}
