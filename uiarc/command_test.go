package uiarc_test

import (
	"strconv"
	"testing"
	"time"

	kit "github.com/Cyenoch/mygoui/uiarc"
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
	checkWidth := func() {
		test.Helper()
		if panel, ok := tester.AccessByRole(ui.RoleDialog, "Actions"); !ok || panel.Bounds.W != 560 {
			test.Fatalf("palette width = %v", panel.Bounds)
		}
	}
	checkWidth()
	tester.Type("fls brw")
	checkWidth()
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

func TestCommandPaletteFuzzyPrefixExactEmptyIDAndHeaderSemantics(test *testing.T) {
	tokens := kit.Palette(false, kit.Neutral)
	state := command.NewState()
	chosenID := "<unset>"
	items := kit.GroupCommands(
		kit.CommandGroup{Label: "Other", Items: []command.Item{{ID: "slow", Title: "Go to open", Disabled: true}}},
		kit.CommandGroup{Label: "Recent", Items: []command.Item{
			{ID: "", Title: "Untitled workspace"},
			{ID: "nonprefix", Title: "Go to open symbol"},
			{ID: "prefix", Title: "Open recent"},
			{ID: "exact", Title: "open"},
			{ID: "tie", Title: "open"},
		}},
	)
	tester := ui.NewTesterWith(func() {
		kit.ThemeScope(tokens.Theme(), func() {
			kit.CommandPalette(state, items, func(id string) { chosenID = id })
		})
	}, 640, 440, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)

	// Open and enter item with empty ID "": key sentinel separation lets it execute and return "".
	tester.Key(ui.Cmd, ui.KeyK)
	tester.Advance(time.Second)
	if hdr, found := tester.Find("Recent"); !found {
		test.Fatal("missing group header")
	} else {
		_ = hdr
	}
	if acc, found := tester.AccessByRole(ui.RoleHeading, "Recent"); !found || acc.Disabled {
		test.Fatalf("group header should have heading role without disabled state: found=%v acc=%+v", found, acc)
	}
	tester.Key(0, ui.KeyEnter)
	if chosenID != "" {
		test.Fatalf("empty ID command did not invoke choose with empty string: %q", chosenID)
	}

	// Reopen and query "open": exact match "open" ranks above prefix "Open recent" and non-prefix "Go to open symbol".
	state.Open.Set(true)
	tester.Frame()
	tester.Type("open")
	tester.Frame()
	recent, ok := tester.Find("Recent")
	other, found := tester.Find("Other")
	if !ok || !found || recent.Y >= other.Y {
		test.Fatalf("groups did not follow their highest-scoring command: %v", tester.Texts())
	}
	tester.Key(0, ui.KeyEnter)
	if chosenID != "exact" {
		test.Fatalf("expected exact match 'open' to rank first, chose %q", chosenID)
	}
}

func TestCommandPaletteStickyHeaderFlushWithSearchBar(test *testing.T) {
	tokens := kit.Palette(false, kit.Neutral)
	state := command.NewState()
	state.Height = 200
	var g1Items, g2Items []command.Item
	for i := range 6 {
		g1Items = append(g1Items, command.Item{ID: "g1-" + strconv.Itoa(i), Title: "Avatar & Group " + strconv.Itoa(i)})
	}
	for i := range 10 {
		g2Items = append(g2Items, command.Item{ID: "g2-" + strconv.Itoa(i), Title: "Display Item " + strconv.Itoa(i)})
	}
	items := kit.GroupCommands(
		kit.CommandGroup{Label: "Avatar & Group", Items: g1Items},
		kit.CommandGroup{Label: "Display & Feedback", Items: g2Items},
	)
	tester := ui.NewTesterWith(func() {
		kit.ThemeScope(tokens.Theme(), func() {
			kit.CommandPalette(state, items, func(string) {})
		})
	}, 640, 480, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)

	tester.Key(ui.Cmd, ui.KeyK)
	tester.Advance(time.Second)

	listAcc, ok := tester.AccessByRole(ui.RoleList, "Command palette")
	if !ok {
		test.Fatal("missing Command palette listbox")
	}
	// Scroll past the first group so "Display & Feedback" becomes the sticky header.
	tester.Scroll(listAcc.Bounds.Center(), 0, 260)
	tester.Frame()

	hdrAcc, ok := tester.AccessByRole(ui.RoleHeading, "Display & Feedback")
	if !ok {
		test.Fatalf("missing sticky header Display & Feedback after scroll, texts=%v", tester.Texts())
	}
	// Sticky header container sits flush at list top (0px external gap), with internal padding centering text (~10px).
	if got := hdrAcc.Bounds.Y - listAcc.Bounds.Y; got < 8 || got > 11 {
		test.Fatalf("expected sticky header text flush inside 30px header at list top (0px gap), got offset=%.2f (hdr=%v list=%v)",
			got, hdrAcc.Bounds, listAcc.Bounds)
	}
	// Every pixel along the top edge of the list (including left/right corners) must be solid SurfaceRaised.
	img := tester.Image()
	topY := int(listAcc.Bounds.Y)
	want := tokens.SurfaceRaised
	for y := topY; y <= topY+2; y++ {
		for x := int(listAcc.Bounds.X) + 8; x < int(listAcc.Bounds.X+listAcc.Bounds.W)-8; x++ {
			px := img.RGBAAt(x, y)
			if px.R != want.R || px.G != want.G || px.B != want.B || px.A != want.A {
				test.Fatalf("scrolled content leaked at (%d,%d) above/around sticky header (hdr=%v list=%v y165..175=%v,%v,%v,%v,%v,%v,%v,%v,%v,%v,%v): got=%v want=%v",
					x, y, hdrAcc.Bounds, listAcc.Bounds,
					img.RGBAAt(x, topY-2), img.RGBAAt(x, topY-1), img.RGBAAt(x, topY), img.RGBAAt(x, topY+1),
					img.RGBAAt(x, topY+2), img.RGBAAt(x, topY+3), img.RGBAAt(x, topY+4), img.RGBAAt(x, topY+5),
					img.RGBAAt(x, topY+6), img.RGBAAt(x, topY+10), img.RGBAAt(x, topY+15),
					px, want)
			}
		}
	}
}
