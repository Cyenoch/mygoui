package uiarc_test

import (
	"testing"

	kit "github.com/Cyenoch/mygoui/uiarc"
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
		kit.Pagination(pages, kit.PaginationOptions{Label: "Results", Compact: true})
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

func TestPaginationPageButtonsAndEllipsis(test *testing.T) {
	count := ui.NewSignal(200) // 20 pages of 10
	var pages *kit.PaginationState
	tokens := kit.Palette(false, kit.Neutral)
	tester := ui.NewTesterWith(func() {
		kit.ThemeScope(tokens.Theme(), func() {
			pages = kit.NewPagination(count, 10)
			kit.Pagination(pages, kit.PaginationOptions{Label: "Pages"})
		})
	}, 460, 100, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)
	made := tester.Stats().Made

	// On page 1 of 20: 1 2 3 4 5 … 20.
	if !tester.HasExactText("1") || !tester.HasExactText("5") || !tester.HasExactText("…") || !tester.HasExactText("20") {
		test.Fatalf("missing initial ellipsis page buttons: %v", tester.Texts())
	}
	p1, found := tester.AccessByRole(ui.RoleButton, "Page 1")
	if !found || p1.Current != ui.CurrentPage {
		test.Fatalf("page 1 missing CurrentPage: %+v", p1)
	}

	// Jump to page 6: 1 … 5 6 7 … 20.
	pages.GoTo(6)
	tester.Frame()
	for _, want := range []string{"1", "5", "6", "7", "20"} {
		if !tester.HasExactText(want) {
			test.Fatalf("missing %q at page 6: %v", want, tester.Texts())
		}
	}
	madeAt6 := tester.Stats().Made
	if err := tester.Click("Page 7"); err != nil {
		test.Fatal(err)
	}
	if pages.Page() != 7 || tester.Stats().Made != madeAt6 {
		test.Fatalf("clicking Page 7 selected %d or remounted slots (%d -> %d)", pages.Page(), madeAt6, tester.Stats().Made)
	}
	_ = made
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
