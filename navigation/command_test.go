package navigation

import (
	"fmt"
	"testing"
	"time"

	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestCommandFiltersAndActivatesFromKeyboardAndPointer(t *testing.T) {
	var state CommandState
	var selected []string
	items := []CommandItem{
		{Key: "archive", Label: "Archive", Keywords: "store"},
		{Key: "delete", Label: "Delete", Disabled: true},
		{Key: "duplicate", Label: "Duplicate"},
	}
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			Command(CommandOptions{State: &state, Label: "Commands", Items: items,
				OnSelect: func(key string) { selected = append(selected, key) }})
		})
	}, 400, 320)
	if err := tt.Click("Commands"); err != nil {
		t.Fatal(err)
	}
	tt.Type("sto")
	if !tt.HasText("Archive") || tt.HasText("Duplicate") {
		t.Fatalf("filtered items: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	if len(selected) != 1 || selected[0] != "archive" {
		t.Fatalf("keyboard selection: %v", selected)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("dupl")
	if err := tt.Click("Duplicate"); err != nil {
		t.Fatal(err)
	}
	if len(selected) != 2 || selected[1] != "duplicate" {
		t.Fatalf("pointer selection: %v", selected)
	}
}

func TestCommandArrowsSkipDisabledActions(t *testing.T) {
	var state CommandState
	var selected string
	tt := ui.NewTester(func() {
		theme.Apply()
		Command(CommandOptions{
			State: &state, Label: "Commands",
			Items: []CommandItem{
				{Key: "one", Label: "One"},
				{Key: "locked", Label: "Locked", Disabled: true},
				{Key: "three", Label: "Three"},
			},
			OnSelect: func(key string) { selected = key },
		})
	}, 400, 240)
	if err := tt.Click("Commands"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown)
	if state.List.HighlightKey() != "three" || !tt.Focused("Commands") {
		t.Fatalf("highlight %q, editor focused %v", state.List.HighlightKey(), tt.Focused("Commands"))
	}
	tt.Key(0, ui.KeyEnter)
	if selected != "three" {
		t.Fatalf("activated %q", selected)
	}
}

func TestCommandFiltersGroupedActions(t *testing.T) {
	var state CommandState
	var selected string
	tt := ui.NewTester(func() {
		theme.Apply()
		Command(CommandOptions{
			State: &state, Label: "Commands",
			Groups: []CommandGroup{
				{Label: "File", Items: []CommandItem{{Key: "save", Label: "Save"}}},
				{Label: "View", Items: []CommandItem{{Key: "zoom", Label: "Zoom", Keywords: "magnify"}}},
			},
			OnSelect: func(key string) { selected = key },
		})
	}, 400, 240)
	if err := tt.Click("Commands"); err != nil {
		t.Fatal(err)
	}
	tt.Type("magnify")
	if !tt.HasText("View") || !tt.HasText("Zoom") || tt.HasText("File") || tt.HasText("Save") {
		t.Fatalf("grouped filter: %v", tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	if selected != "zoom" {
		t.Fatalf("grouped activation selected %q", selected)
	}
}

func TestCommandPointerAndKeyboardShareHighlight(t *testing.T) {
	var state CommandState
	var colors theme.Palette
	var selected []string
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		colors = theme.Colors()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			Command(CommandOptions{
				State: &state, Label: "Commands",
				Items:    []CommandItem{{Key: "archive", Label: "Archive"}, {Key: "duplicate", Label: "Duplicate"}},
				OnSelect: func(key string) { selected = append(selected, key) },
			})
		})
	}, 400, 240)
	if err := tt.Click("Commands"); err != nil {
		t.Fatal(err)
	}
	archive, _ := tt.Find("Archive")
	duplicate, _ := tt.Find("Duplicate")
	tt.MoveTo(ui.Point{X: duplicate.X + duplicate.W/2, Y: duplicate.Y + duplicate.H/2})
	tt.Frame()
	if key := state.List.HighlightKey(); key != "duplicate" {
		t.Fatalf("pointer highlighted %q", key)
	}
	img := tt.Image()
	wantSegmentPixel(t, img.RGBAAt(int(duplicate.X)+4, int(duplicate.Y+duplicate.H/2)),
		colors.Accent.Over(colors.Popover), "hovered command")
	wantSegmentPixel(t, img.RGBAAt(int(archive.X)+4, int(archive.Y+archive.H/2)),
		colors.Popover, "previous command")
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyUp)
	if key := state.List.HighlightKey(); key != "archive" {
		t.Fatalf("keyboard highlighted %q", key)
	}
	img = tt.Image()
	wantSegmentPixel(t, img.RGBAAt(int(archive.X)+4, int(archive.Y+archive.H/2)),
		colors.Accent.Over(colors.Popover), "keyboard command")
	wantSegmentPixel(t, img.RGBAAt(int(duplicate.X)+4, int(duplicate.Y+duplicate.H/2)),
		colors.Popover, "stationary pointer command")
	tt.Key(0, ui.KeyEnter)
	if len(selected) != 2 || selected[0] != "duplicate" || selected[1] != "archive" {
		t.Fatalf("activated commands: %v", selected)
	}
}

func TestCommandKeyUsesEditorTextBeforeBoundValueCatchesUp(t *testing.T) {
	var state CommandState
	options := CommandOptions{
		State: &state, Label: "Commands",
		Items: []CommandItem{
			{Key: "archive", Label: "Archive"},
			{Key: "duplicate", Label: "Duplicate"},
			{Key: "duplex", Label: "Duplex"},
		},
	}
	tt := ui.NewTester(func() {
		theme.Apply()
		Command(options)
	}, 400, 200)
	if err := tt.Click("Commands"); err != nil {
		t.Fatal(err)
	}
	if state.Query.Get() != "" || state.List.HighlightKey() != "archive" {
		t.Fatalf("initial query %q, highlight %q", state.Query.Get(), state.List.HighlightKey())
	}
	if got := commandKeySelection(options, &state, "dup", ui.KeyDown); got != "duplex" {
		t.Fatalf("Down after pending text highlighted %q", got)
	}
	if got := commandKeySelection(options, &state, "dup", ui.KeyEnter); got != "duplex" {
		t.Fatalf("Enter after pending text would activate %q", got)
	}
	if got := commandKeySelection(options, &state, "missing", ui.KeyEnter); got != "" {
		t.Fatalf("Enter with no match would activate %q", got)
	}
}

func TestCommandPendingHighlightSurvivesRepeatedActivation(t *testing.T) {
	state := CommandState{Query: ui.NewSignal("arc")}
	options := CommandOptions{
		State: &state, Label: "Commands",
		Items: []CommandItem{
			{Key: "archive", Label: "Archive"},
			{Key: "duplicate", Label: "Duplicate"},
			{Key: "duplex", Label: "Duplex"},
		},
	}
	tt := ui.NewTester(func() {
		theme.Apply()
		Command(options)
	}, 400, 200)
	if err := tt.Click("Commands"); err != nil {
		t.Fatal(err)
	}
	if got := commandKeySelection(options, &state, "dup", ui.KeyDown); got != "duplex" {
		t.Fatalf("Down after pending text highlighted %q", got)
	}
	state.Query.Set("dup")
	for range 2 {
		if got := commandKeySelection(options, &state, "dup", ui.KeyEnter); got != "duplex" {
			t.Fatalf("repeated Enter would activate %q", got)
		}
	}
}

func TestCommandSelectionCanClearQuery(t *testing.T) {
	var state CommandState
	var queryAtSelection string
	tt := ui.NewTester(func() {
		theme.Apply()
		Command(CommandOptions{
			State: &state, Label: "Commands",
			Items: []CommandItem{{Key: "duplicate", Label: "Duplicate"}},
			OnSelect: func(string) {
				queryAtSelection = state.Query.Peek()
				state.Query.Set("")
			},
		})
	}, 400, 200)
	if err := tt.Click("Commands"); err != nil {
		t.Fatal(err)
	}
	tt.Type("dupl")
	tt.Key(0, ui.KeyEnter)
	if queryAtSelection != "dupl" || state.Query.Get() != "" {
		t.Fatalf("query at selection %q, after selection %q", queryAtSelection, state.Query.Get())
	}
	if !tt.HasText("Duplicate") || !tt.Focused("Commands") {
		t.Fatalf("clearing query lost the command list or input focus: %v", tt.Texts())
	}
}

func TestCommandFollowsQueryNewItemsAndRevision(t *testing.T) {
	var state CommandState
	items := ui.NewSignalFunc([]CommandItem{{Key: "archive", Label: "Archive"}, {Key: "duplicate", Label: "Duplicate"}}, nil)
	tt := ui.NewTester(func() {
		theme.Apply()
		Command(CommandOptions{State: &state, Label: "Commands", ItemsFunc: items.Get})
	}, 400, 240)
	tt.Frame()
	state.Query.Set("dup")
	tt.Frame()
	if tt.HasText("Archive") || !tt.HasText("Duplicate") {
		t.Fatalf("query: %q", tt.Texts())
	}
	state.Query.Set("")
	tt.Frame()
	items.Set([]CommandItem{{Key: "rename", Label: "Rename"}, {Key: "duplicate", Label: "Duplicate"}})
	tt.Frame()
	if !tt.HasText("Rename") || tt.HasText("Archive") {
		t.Fatalf("new slice: %q", tt.Texts())
	}
	cur := items.Peek()
	cur[0].Label = "Move"
	state.BumpRevision()
	tt.Frame()
	if !tt.HasText("Move") || tt.HasText("Rename") {
		t.Fatalf("in-place edit after Revision: %q", tt.Texts())
	}
}

func TestCommandStateCanMoveBetweenFrames(t *testing.T) {
	var saved CommandState
	items := []CommandItem{{Key: "copy", Label: "Copy", Shortcut: "⌘C"}}
	tt := ui.NewTester(func() {
		theme.Apply()
		Command(CommandOptions{State: &saved, Label: "Commands", Items: items})
	}, 400, 200)
	tt.Frame()
	if !tt.HasText("⌘C") {
		t.Fatalf("shortcut after build: %q", tt.Texts())
	}
}

// A list whose viewport grows builds the rows it lacks during layout, after
// Command returned; their shortcuts must still draw.
func TestCommandDrawsShortcutsOfRowsBuiltDuringLayout(t *testing.T) {
	var state CommandState
	items := make([]CommandItem, 200)
	for i := range items {
		items[i] = CommandItem{Key: fmt.Sprint("k", i), Label: fmt.Sprint("Item ", i), Shortcut: fmt.Sprint("S", i)}
	}
	height := ui.NewSignal(float32(200))
	tt := ui.NewTester(func() {
		theme.Apply()
		Command(CommandOptions{State: &state, Label: "Commands", Items: items, MaxHeightFunc: height.Get})
	}, 400, 900)
	tt.Frame()
	height.Set(800)
	tt.Frame()
	if !tt.HasText("S15") {
		t.Fatalf("no shortcut in a row the taller list added: %q", tt.Texts())
	}
}

func TestCommandLoadingKeepsInputEditableAndResultsInert(t *testing.T) {
	var state CommandState
	var selected []string
	loading := true
	items := []CommandItem{{Key: "archive", Label: "Archive"}, {Key: "duplicate", Label: "Duplicate"}}
	tt := ui.NewTester(func() {
		theme.Apply()
		Command(CommandOptions{State: &state, Label: "Commands", Items: items, Empty: "No matches", Loading: loading,
			OnSelect: func(key string) { selected = append(selected, key) }})
	}, 400, 320)
	tt.Advance(400 * time.Millisecond)
	if err := tt.Click("Commands"); err != nil {
		t.Fatal(err)
	}
	tt.Type("arc")
	if state.Query.Get() != "arc" || !tt.HasText("Archive") || tt.HasText("Duplicate") {
		t.Fatalf("input not editable while loading: query %q texts %v", state.Query.Get(), tt.Texts())
	}
	_ = tt.Click("Archive")
	tt.Key(0, ui.KeyEnter)
	if len(selected) != 0 {
		t.Fatalf("a stale result ran while loading: %v", selected)
	}
	tt.Type("zzz")
	if tt.HasText("No matches") {
		t.Fatalf("empty message shown while loading: %v", tt.Texts())
	}
}

// TestCommandInputIsTheOneTabStopAndEscapeClearsTheQuery protects the
// combobox pattern of the command: Tab passes from the input over the list,
// which the input controls, and Escape empties a query, showing every action
// again.
func TestCommandInputIsTheOneTabStopAndEscapeClearsTheQuery(t *testing.T) {
	var state CommandState
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			Command(CommandOptions{State: &state, Label: "Commands", Items: []CommandItem{
				{Key: "archive", Label: "Archive"}, {Key: "duplicate", Label: "Duplicate"},
			}})
			ui.Button("After")
		})
	}, 400, 320)
	if err := tt.Click("Commands"); err != nil {
		t.Fatal(err)
	}
	if a, _ := tt.AccessByRole(ui.RoleTextField, "Commands"); len(a.Controls) != 1 || a.Controls[0] != "Commands" {
		t.Fatalf("the input controls %q", a.Controls)
	}
	tt.Type("arch")
	tt.Key(0, ui.KeyEscape)
	if state.Query.Get() != "" || !tt.HasText("Duplicate") || !tt.Focused("Commands") {
		t.Fatalf("Escape left the query %q, Duplicate shown %v", state.Query.Get(), tt.HasText("Duplicate"))
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("After") {
		t.Fatal("Tab from the input stopped before the next control")
	}
}

// TestCommandInputPointsAtTheHighlightedRow pins the active descendant: the
// input keeps the focus and names the row the arrows are on.
func TestCommandInputPointsAtTheHighlightedRow(t *testing.T) {
	var state CommandState
	tt := ui.NewTester(func() {
		theme.Apply()
		Command(CommandOptions{State: &state, Label: "Commands", Items: []CommandItem{
			{Key: "archive", Label: "Archive"}, {Key: "duplicate", Label: "Duplicate"},
		}})
	}, 400, 320)
	if err := tt.Click("Commands"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if row, _ := tt.AccessByRole(ui.RoleListItem, "Duplicate"); !row.Focused {
		t.Fatalf("Down from the input: Duplicate is not the active descendant (%+v)", row)
	}
	if !tt.Focused("Commands") {
		t.Fatal("the input lost the focus to the list")
	}
}
