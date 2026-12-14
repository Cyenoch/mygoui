package mygoui_test

import (
	"strconv"
	"testing"
	"time"

	kit "github.com/Cyenoch/mygoui"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/command"
)

func TestCommandPaletteGroupSearch(test *testing.T) {
	state := command.NewState()
	state.Label = "Actions"
	shortcut := ui.KeyShortcut{Mods: ui.Cmd, Key: ui.KeyO}
	files := []command.Item{{ID: "open", Title: "Open", Detail: "From disk", Keywords: "browse", Shortcut: shortcut}}
	items := kit.GroupCommands(
		kit.CommandGroup{Label: "Workspace", Items: []command.Item{{ID: "recent", Title: "Open recent"}}},
		kit.CommandGroup{Label: "Files", Items: files},
	)
	chosen := ""
	tester := ui.NewTesterWith(func() {
		ui.Button("Editor")
		kit.CommandPalette(state, items, func(id string) { chosen = id })
	}, 720, 480, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)
	if err := tester.Focus("Editor"); err != nil {
		test.Fatal(err)
	}
	tester.Key(ui.Cmd, ui.KeyK)
	tester.Type("fls brw")
	if !tester.HasExactText("Files") || !tester.HasExactText("From disk") || tester.HasExactText("Files · From disk") || !tester.HasExactText(shortcut.String()) || tester.HasExactText("Open recent") {
		test.Fatalf("unexpected filtered results: %v", tester.Texts())
	}
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	if chosen != "open" || state.Open.Peek() || state.Query.Peek() != "" || !tester.Focused("Editor") {
		test.Fatalf("command did not execute and restore focus: %q", chosen)
	}
	if files[0].Detail != "From disk" || files[0].Keywords != "browse" {
		test.Fatal("grouping changed the shared command catalog")
	}
}

func commandCatalog(count int) []command.Item {
	items := make([]command.Item, count)
	for index := range items {
		id := strconv.Itoa(index)
		items[index] = command.Item{ID: id, Title: "Action " + id, Disabled: index == 1}
	}
	return items
}

func TestCommandPaletteFollowsSelection(test *testing.T) {
	state := command.NewState()
	state.Height = 120
	chosen := ""
	tester := ui.NewTesterWith(func() {
		kit.CommandPalette(state, commandCatalog(1000), func(id string) { chosen = id })
	}, 640, 420, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)
	tester.Key(ui.Cmd, ui.KeyK)
	if tester.HasExactText("Action 999") {
		test.Fatal("mounted offscreen commands")
	}
	tester.Key(0, ui.KeyPageDown)
	tester.Frame()
	if !tester.HasExactText("Action 9") || !tester.TextInputState().Active {
		test.Fatalf("selection scrolled out of view or lost input focus: %v", tester.Texts())
	}
	tester.Key(0, ui.KeyEnter)
	if chosen != "9" {
		test.Fatalf("paging failed to skip disabled action: %q", chosen)
	}
}

func BenchmarkCommandNavigation(bench *testing.B) {
	state := command.NewState()
	tester := ui.NewTesterWith(func() {
		kit.CommandPalette(state, commandCatalog(1000), func(string) {})
	}, 720, 480, ui.TesterOptions{ReduceMotion: true})
	bench.Cleanup(tester.Close)
	tester.Key(ui.Cmd, ui.KeyK)
	bench.ReportAllocs()
	for bench.Loop() {
		tester.Key(0, ui.KeyDown)
		tester.Key(0, ui.KeyUp)
	}
}

func TestCommandPaletteNeutralHighlightEscAndEmptyState(test *testing.T) {
	tokens := kit.Palette(false, kit.Violet)
	state := command.NewState()
	items := kit.GroupCommands(
		kit.CommandGroup{Label: "Navigation", Items: []command.Item{
			{ID: "home", Title: "Go to overview", Detail: "Dashboard"},
		}},
	)
	tester := ui.NewTesterWith(func() {
		kit.ThemeScope(tokens.Theme(), func() {
			kit.CommandPalette(state, items, func(string) {})
		})
	}, 640, 440, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)

	tester.Key(ui.Cmd, ui.KeyK)
	tester.Advance(time.Second)
	if !state.Open.Peek() || !tester.HasExactText("Navigation") || !tester.HasExactText("ESC") {
		test.Fatalf("palette did not render group header and ESC keycap: %v", tester.Texts())
	}
	rowRect, okRow := tester.Find("Go to overview")
	if !okRow {
		test.Fatal("missing command row")
	}
	// Selected command row must use neutral SurfaceMuted, never Violet accent.
	checkColor(test, tester, int(rowRect.X+rowRect.W-20), int(rowRect.Center().Y), tokens.SurfaceMuted)

	tester.Type("zzzzz")
	if !tester.HasExactText("No results") {
		test.Fatalf("missing empty state: %v", tester.Texts())
	}
	if err := tester.Click("ESC"); err != nil {
		test.Fatal(err)
	}
	if state.Open.Peek() {
		test.Fatal("ESC button did not close palette")
	}
}
