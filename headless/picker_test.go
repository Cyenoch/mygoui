package headless_test

import (
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Cyenoch/mygostack/selection"
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func focusedKey(m *selection.Model[string]) (string, bool) {
	var k string
	var ok bool
	ui.Untrack(func() bool {
		k, ok = m.Focused()
		return ok
	})
	return k, ok
}

func highlightedOf(cb *headless.ComboboxParts[string]) (string, bool) {
	var k string
	var ok bool
	ui.Untrack(func() bool {
		k, ok = cb.Highlighted()
		return ok
	})
	return k, ok
}

func assertCleanReactivity(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("unexpected untracked signal reads: %v", u)
	}
	if se := tt.StaticEffects(); len(se) > 0 {
		t.Errorf("unexpected static effects: %v", se)
	}
}

func TestListboxSingleKeyboardAndTypeahead(t *testing.T) {
	type item struct {
		id       string
		label    string
		disabled bool
	}
	items := []item{
		{id: "a", label: "Apple"},
		{id: "b", label: "Apricot"},
		{id: "c", label: "Banana", disabled: true},
		{id: "d", label: "Cherry"},
	}
	model := selection.New[string](selection.Options{Mode: selection.Single})
	selection.SyncItems(model, items, func(x item) string { return x.id }, func(x item) bool { return x.disabled })
	changes := 0

	var lb *headless.ListboxParts[string]
	tt := ui.NewTester(func() {
		ui.Column().BaseStyle(s.Gap(0)).Children(func() {
			lb = headless.Listbox(model)
			lb.Label("Fruits")
			lb.List.OnChange(func() { changes++ }).Style(s.Width(200)).Children(func() {
				for _, it := range items {
					el := lb.Item(it.id, it.label).Disabled(it.disabled).Style(s.Height(24))
					el.Children(func() {
						ui.Text(it.label)
						lb.ItemIndicator(it.id, func() { ui.Text("*") })
					})
				}
			})
		})
	}, 400, 400)
	defer tt.Close()

	// Verify listbox and option roles.
	if _, ok := tt.AccessByRole(ui.RoleList, "Fruits"); !ok {
		t.Fatalf("missing listbox role named Fruits in %+v", tt.AccessAll())
	}

	// Click label moves focus to the listbox.
	if err := tt.Click("Fruits"); err != nil {
		t.Fatal(err)
	}

	// ArrowDown moves highlight without changing selection when ActivateOnFocus=false.
	tt.Key(0, ui.KeyDown)
	if fk, ok := focusedKey(model); !ok || fk != "a" {
		t.Fatalf("after first ArrowDown, focused=%q ok=%v, want a", fk, ok)
	}
	if model.Count() != 0 {
		t.Fatalf("expected no selection when ActivateOnFocus=false, got %d", model.Count())
	}

	// ArrowDown twice skips disabled Banana -> lands on Cherry.
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	if fk, ok := focusedKey(model); !ok || fk != "d" {
		t.Fatalf("expected skip over disabled item to d, got %q (ok=%v)", fk, ok)
	}

	// Enter confirms selection.
	tt.Key(0, ui.KeyEnter)
	if !model.Set().PeekHas("d") || changes != 1 {
		t.Fatalf("after Enter: selected=%v changes=%d, want [d] and 1", model.Set().PeekKeys(), changes)
	}

	// Typeahead jumps to Apple, repeating 'a' cycles to Apricot.
	tt.Key(0, ui.KeyA)
	if fk, _ := focusedKey(model); fk != "a" {
		t.Fatalf("after typing 'a', focused=%q, want a", fk)
	}
	tt.Key(0, ui.KeyA)
	if fk, _ := focusedKey(model); fk != "b" {
		t.Fatalf("after repeating 'a', focused=%q, want b", fk)
	}
	tt.Advance(600 * time.Millisecond)
	tt.Key(0, ui.KeyC)
	if fk, _ := focusedKey(model); fk != "d" {
		t.Fatalf("after timeout + 'c', focused=%q, want d", fk)
	}

	// Escape must not clear selection in Listbox.
	tt.Key(0, ui.KeyEscape)
	if !model.Set().PeekHas("d") {
		t.Fatalf("Escape unexpectedly cleared listbox selection")
	}

	assertCleanReactivity(t, tt)
}

func TestListboxMultipleToggleAndActivateOnFocus(t *testing.T) {
	t.Run("ToggleOnClick", func(t *testing.T) {
		model := selection.New[string](selection.Options{Mode: selection.Multiple})
		model.Sync([]string{"a", "b", "c"})
		var lb *headless.ListboxParts[string]
		tt := ui.NewTester(func() {
			lb = headless.Listbox(model, headless.ListboxOptions{ToggleOnClick: true})
			lb.List.Label("Tags").Style(s.Width(200)).Children(func() {
				for _, k := range []string{"a", "b", "c"} {
					lb.Item(k, k).Style(s.Height(24)).Children(func() { ui.Text(k) })
				}
			})
		}, 300, 300)
		defer tt.Close()

		if info, ok := tt.AccessByRole(ui.RoleList, "Tags"); !ok || !info.Multiselectable {
			t.Fatalf("expected multiselectable listbox, got %+v ok=%v", info, ok)
		}
		if err := tt.Click("a"); err != nil {
			t.Fatal(err)
		}
		if err := tt.Click("c"); err != nil {
			t.Fatal(err)
		}
		if !model.Set().PeekHas("a") || !model.Set().PeekHas("c") || model.Count() != 2 {
			t.Fatalf("expected [a c], got %v", model.Set().PeekKeys())
		}
		if err := tt.Click("a"); err != nil {
			t.Fatal(err)
		}
		if model.Set().PeekHas("a") || !model.Set().PeekHas("c") {
			t.Fatalf("expected [c] after toggle off a, got %v", model.Set().PeekKeys())
		}
		tt.Key(ui.Cmd, ui.KeyA)
		if model.Count() != 3 {
			t.Fatalf("expected Cmd+A to select all 3, got %d", model.Count())
		}
		assertCleanReactivity(t, tt)
	})

	t.Run("ActivateOnFocus", func(t *testing.T) {
		model := selection.New[string](selection.Options{Mode: selection.Single})
		model.Sync([]string{"x", "y", "z"})
		tt := ui.NewTester(func() {
			lb := headless.Listbox(model, headless.ListboxOptions{ActivateOnFocus: true, Orientation: ui.Horizontal})
			lb.List.Label("Axis").Style(s.Width(300)).Children(func() {
				for _, k := range []string{"x", "y", "z"} {
					lb.Item(k, k).Style(s.Width(60), s.Height(24)).Children(func() { ui.Text(k) })
				}
			})
		}, 400, 200)
		defer tt.Close()

		if err := tt.Click("x"); err != nil {
			t.Fatal(err)
		}
		tt.Key(0, ui.KeyRight)
		if !model.Set().PeekHas("y") {
			t.Fatalf("expected Right with ActivateOnFocus to select y, got %v", model.Set().PeekKeys())
		}
		tt.Key(0, ui.KeyEnd)
		if !model.Set().PeekHas("z") {
			t.Fatalf("expected End with ActivateOnFocus to select z, got %v", model.Set().PeekKeys())
		}
		assertCleanReactivity(t, tt)
	})
}

func TestSelectExternalSignalsAndClear(t *testing.T) {
	selected := ui.NewSignal("")
	open := ui.NewSignal(false)
	changes := 0

	tt := ui.NewTester(func() {
		ui.Column().Style(s.Padding(20), s.Gap(8), s.Align(s.Start)).Children(func() {
			sel := headless.Select(selected, open)
			sel.Label("Plan")
			ui.Row().Style(s.Gap(8)).Children(func() {
				sel.Trigger.OnChange(func() { changes++ }).Style(s.Height(28)).Children(func() {
					sel.Value(func(v string) string { return v }, "Choose plan")
				})
				sel.Clear("Clear plan").Style(s.Height(28)).Children(func() { ui.Text("Clear") })
			})
			sel.Popup(func(panel ui.Element) {
				panel.Style(s.Width(160)).Children(func() {
					sel.Group("Tiers", func(ui.Element) {
						sel.GroupLabel("Tiers")
						for _, tier := range []string{"Free", "Pro", "Team"} {
							sel.Item(tier, tier).Style(s.Height(24)).Children(func() {
								ui.Text(tier)
								sel.ItemIndicator(tier, func() { ui.Text("✓") })
							})
						}
					})
					sel.Separator()
				})
			})
		})
	}, 400, 400)
	defer tt.Close()

	if !tt.HasText("Choose plan") {
		t.Fatalf("expected placeholder, got texts %q", tt.Texts())
	}
	// External open signal controls popup.
	open.Set(true)
	tt.Frame()
	if !tt.HasText("Pro") {
		t.Fatalf("external open=true did not show popup: %q", tt.Texts())
	}
	// Keyboard down to Free -> Pro, Enter selects Pro and closes popup.
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if selected.Peek() != "Pro" || open.Peek() {
		t.Fatalf("after Enter: selected=%q open=%v", selected.Peek(), open.Peek())
	}
	if !tt.HasText("Pro") || changes != 1 {
		t.Fatalf("trigger value/changes mismatch: texts=%q changes=%d", tt.Texts(), changes)
	}
	// Clear resets selected to zero.
	if err := tt.Click("Clear plan"); err != nil {
		t.Fatal(err)
	}
	if selected.Peek() != "" || !tt.HasText("Choose plan") {
		t.Fatalf("after clear: selected=%q texts=%q", selected.Peek(), tt.Texts())
	}

	assertCleanReactivity(t, tt)
}

func TestSelectOptionMotion(t *testing.T) {
	selected := ui.NewSignalFunc([]string(nil), slices.Equal[[]string])
	width := ui.NewSignal(float32(120))
	var panel, option, mark ui.Element
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Align(s.Start)).Children(func() {
			sel := headless.SelectMultiple(selected)
			sel.Trigger.Label("Labels").Style(s.Width(width), s.Height(28))
			sel.Popup(func(el ui.Element) {
				panel = el.Style(ui.Animate(nil))
				option = sel.Item("bug", "Bug").Style(s.Width(80), s.Height(32), s.Checked(s.X(10)))
				option.Children(func() {
					sel.ItemIndicator("bug", func() {
						mark = ui.Box().Style(s.Size(16), headless.IndicatorMotion().Attr())
					})
				})
			})
		})
	}, 240, 180)
	defer tt.Close()
	if err := tt.Click("Labels"); err != nil {
		t.Fatal(err)
	}
	if panel.Bounds() != panel.LayoutBounds() || panel.Bounds().W != 120 {
		t.Fatalf("unanimated panel %v, layout %v", panel.Bounds(), panel.LayoutBounds())
	}
	width.Set(160)
	tt.Frame()
	tt.Frame()
	if panel.Bounds().W != 160 {
		t.Fatalf("panel did not follow the trigger width: %v", panel.Bounds())
	}
	if err := tt.Click("Bug"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(32 * time.Millisecond)
	dx := option.Bounds().X - option.LayoutBounds().X
	if dx <= 0 || dx >= 10 || mark.Bounds().W <= 0 || mark.Bounds().W >= 16 {
		t.Fatalf("expected intermediate option and indicator, dx=%v mark=%v", dx, mark.Bounds())
	}
	tt.Advance(200 * time.Millisecond)
	if option.Bounds().X != option.LayoutBounds().X+10 || mark.Bounds().W != 16 {
		t.Fatalf("unsettled option %v or indicator %v", option.Bounds(), mark.Bounds())
	}
	assertCleanReactivity(t, tt)
}

func TestSelectMultiple(t *testing.T) {
	selected := ui.NewSignalFunc([]string(nil), slices.Equal[[]string])
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Padding(20), s.Align(s.Start)).Children(func() {
			sel := headless.SelectMultiple(selected)
			sel.Trigger.Label("Labels").Style(s.Height(28)).Children(func() {
				sel.ValueMany(func(vals []string) string { return strings.Join(vals, ", ") }, "Any")
			})
			sel.Popup(func(panel ui.Element) {
				panel.Style(s.Width(160)).Children(func() {
					for _, v := range []string{"Bug", "Docs", "Feature"} {
						sel.Item(v, v).Style(s.Height(24)).Children(func() { ui.Text(v) })
					}
				})
			})
		})
	}, 400, 400)
	defer tt.Close()

	if err := tt.Click("Labels"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Feature"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Bug"); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(selected.Peek(), []string{"Bug", "Feature"}) {
		t.Fatalf("expected [Bug Feature], got %v", selected.Peek())
	}
	tt.Key(0, ui.KeyEscape)
	if tt.HasText("Docs") {
		t.Fatalf("Escape did not close SelectMultiple popup")
	}
	assertCleanReactivity(t, tt)
}

func TestComboboxSingleFuzzyFilterAndRestore(t *testing.T) {
	type lang struct {
		id    string
		label string
	}
	all := []lang{
		{id: "go", label: "Go"},
		{id: "rs", label: "Rust"},
		{id: "ts", label: "TypeScript"},
		{id: "py", label: "Python"},
	}
	byID := map[string]string{}
	for _, l := range all {
		byID[l.id] = l.label
	}
	selected := ui.NewSignal("")
	query := ui.NewSignal("")
	open := ui.NewSignal(false)

	var cb *headless.ComboboxParts[string]
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Padding(20), s.Gap(8), s.Align(s.Start)).Children(func() {
			ui.Row().Role(ui.RoleGroup).Style(s.Gap(4)).Children(func() {
				cb = headless.Combobox(selected, query, open, headless.ComboboxOptions[string]{
					AutoHighlight: true,
					LoopFocus:     true,
					FormatLabel:   func(id string) string { return byID[id] },
				})
				cb.Input.Label("Language").Style(s.Width(180), s.Height(28))
				cb.Trigger("Toggle languages").Style(s.Width(28), s.Height(28)).Children(func() { ui.Text("v") })
				cb.Clear("Clear language").Style(s.Height(28)).Children(func() { ui.Text("x") })
			})
			cb.Label("Language field")
			cb.Popup(func(panel ui.Element) {
				panel.Style(s.Width(180)).Children(func() {
					ids := make([]string, len(all))
					for i, l := range all {
						ids[i] = l.id
					}
					matches := func() []headless.FilteredItem[string] {
						return cb.Filtered(ids, func(id string) string { return byID[id] })
					}
					ui.For(matches, func(it headless.FilteredItem[string]) string { return it.Value }, func(it headless.FilteredItem[string]) {
						cb.Item(it.Value, it.Label).Style(s.Height(24)).Children(func() {
							ui.Spans(headless.HighlightSpans(it.Label, it.Ranges, s.Of()))
						})
					})
					cb.Empty(func() { ui.Text("No matches") })
				})
			})
			ui.Button("Outside").Style(s.Height(28))
		})
	}, 400, 400)
	defer tt.Close()

	// Click the label focuses input without forcing popup open?
	// (Separate click on input opens popup.)
	if err := tt.Click("Language field"); err != nil {
		t.Fatal(err)
	}
	// Now click input directly.
	if err := tt.Click("Language"); err != nil {
		t.Fatal(err)
	}
	if !open.Peek() {
		t.Fatalf("clicking Combobox input did not open popup")
	}
	tt.Type("ts")
	if !tt.HasText("TypeScript") || tt.HasText("Python") {
		t.Fatalf("fuzzy filter for 'ts' produced %q", tt.Texts())
	}
	if hi, ok := highlightedOf(cb); !ok || hi != "ts" {
		t.Fatalf("expected auto-highlight on 'ts', got %q ok=%v", hi, ok)
	}
	// Enter commits ID "ts" and displays label "TypeScript" (not "ts").
	tt.Key(0, ui.KeyEnter)
	if selected.Peek() != "ts" || query.Peek() != "TypeScript" || open.Peek() {
		t.Fatalf("after Enter: selected=%q query=%q open=%v", selected.Peek(), query.Peek(), open.Peek())
	}

	// Free-form text without choosing restores "TypeScript" on blur.
	if err := tt.Click("Language"); err != nil {
		t.Fatal(err)
	}
	tt.Type("zz")
	if !tt.HasText("No matches") {
		t.Fatalf("expected empty state 'No matches', got %q", tt.Texts())
	}
	if err := tt.Click("Outside"); err != nil {
		t.Fatal(err)
	}
	if query.Peek() != "TypeScript" || selected.Peek() != "ts" {
		t.Fatalf("expected restore to TypeScript on blur, got query=%q selected=%q", query.Peek(), selected.Peek())
	}

	// Clear resets both selected and query.
	if err := tt.Click("Clear language"); err != nil {
		t.Fatal(err)
	}
	if selected.Peek() != "" || query.Peek() != "" {
		t.Fatalf("after clear: selected=%q query=%q", selected.Peek(), query.Peek())
	}

	assertCleanReactivity(t, tt)
}

func TestComboboxMultipleChipsAndBackspace(t *testing.T) {
	changes := 0
	selected := ui.NewSignalFunc([]string(nil), slices.Equal[[]string])
	query := ui.NewSignal("")
	open := ui.NewSignal(false)
	all := []string{"Alpha", "Beta", "Gamma"}

	tt := ui.NewTester(func() {
		ui.Column().Style(s.Padding(20), s.Gap(8), s.Align(s.Start)).Children(func() {
			var cb *headless.ComboboxParts[string]
			ui.Row().Role(ui.RoleGroup).Style(s.Gap(4)).Children(func() {
				cb = headless.ComboboxMultiple(selected, query, open, headless.ComboboxOptions[string]{
					AutoHighlight: true,
				})
				cb.Input.OnChange(func() { changes++ })
				cb.Input.Label("Items").Style(s.Width(180), s.Height(28))
				cb.Chips(func(ui.Element) {
					ui.For(selected, func(v string) string { return v }, func(v string) {
						cb.Chip(v, v).Style(s.Gap(4)).Children(func() {
							ui.Text(v)
							cb.ChipRemove(v, "remove "+v).Style(s.Height(24)).Children(func() { ui.Text("x") })
						})
					})
				})
			})
			cb.Popup(func(panel ui.Element) {
				panel.Style(s.Width(180)).Children(func() {
					matches := func() []headless.FilteredItem[string] {
						return cb.Filtered(all, func(v string) string { return v })
					}
					ui.For(matches, func(it headless.FilteredItem[string]) string { return it.Value }, func(it headless.FilteredItem[string]) {
						cb.Item(it.Value, it.Label).Style(s.Height(24)).Children(func() { ui.Text(it.Label) })
					})
				})
			})
		})
	}, 400, 400)
	defer tt.Close()

	if err := tt.Click("Items"); err != nil {
		t.Fatal(err)
	}
	tt.Type("al")
	changes = 0
	tt.Key(0, ui.KeyEnter)
	if changes != 1 {
		t.Errorf("multiple pick changes = %d, want 1", changes)
	}
	if !slices.Equal(selected.Peek(), []string{"Alpha"}) || query.Peek() != "" || !open.Peek() {
		t.Fatalf("after first pick: selected=%v query=%q open=%v", selected.Peek(), query.Peek(), open.Peek())
	}
	tt.Type("ga")
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(selected.Peek(), []string{"Alpha", "Gamma"}) {
		t.Fatalf("after second pick: selected=%v", selected.Peek())
	}
	// Backspace on empty input removes last chip (Gamma).
	tt.Key(0, ui.KeyBackspace)
	if !slices.Equal(selected.Peek(), []string{"Alpha"}) {
		t.Fatalf("after Backspace: selected=%v, want [Alpha]", selected.Peek())
	}
	// ChipRemove button removes Alpha (outside press dismisses popup via PopoverBase).
	if err := tt.Click("remove Alpha"); err != nil {
		t.Fatal(err)
	}
	if len(selected.Peek()) != 0 {
		t.Fatalf("after ChipRemove: selected=%v, want empty", selected.Peek())
	}

	assertCleanReactivity(t, tt)
}

func TestAutocompleteModesAndFreeForm(t *testing.T) {
	t.Run("ListModeFreeForm", func(t *testing.T) {
		val := ui.NewSignal("")
		open := ui.NewSignal(false)
		submitted := ""
		cities := []string{"San Francisco", "Seattle", "Austin"}

		tt := ui.NewTester(func() {
			ui.Column().Style(s.Padding(20), s.Align(s.Start)).Children(func() {
				ac := headless.Autocomplete[string](val, open)
				ac.Input.OnSubmit(func() {
					submitted = val.Peek()
				})
				ac.Input.Label("City").Style(s.Width(200), s.Height(28))
				ac.Popup(func(panel ui.Element) {
					panel.Style(s.Width(200)).Children(func() {
						matches := func() []headless.FilteredItem[string] {
							return ac.Filtered(cities, func(v string) string { return v })
						}
						ui.For(matches, func(it headless.FilteredItem[string]) string { return it.Value }, func(it headless.FilteredItem[string]) {
							ac.Item(it.Value, it.Label).Style(s.Height(24)).Children(func() { ui.Text(it.Label) })
						})
					})
				})
			})
		}, 400, 400)
		defer tt.Close()

		// OpenOnInputClick defaults to false.
		if err := tt.Click("City"); err != nil {
			t.Fatal(err)
		}
		if open.Peek() {
			t.Fatalf("Autocomplete unexpectedly opened on input click with default options")
		}
		// Typing free-form value with no highlight allows Enter to submit it.
		tt.Type("Tokyo")
		tt.Key(0, ui.KeyEnter)
		if submitted != "Tokyo" || val.Peek() != "Tokyo" {
			t.Fatalf("expected free-form submit Tokyo, got submitted=%q val=%q", submitted, val.Peek())
		}
		assertCleanReactivity(t, tt)
	})

	t.Run("BothModeInlinePreviewAndEscapeRestore", func(t *testing.T) {
		val := ui.NewSignal("")
		open := ui.NewSignal(false)
		words := []string{"Apple", "Apricot", "Banana"}

		var ac *headless.AutocompleteParts[string]
		tt := ui.NewTester(func() {
			ui.Column().Style(s.Padding(20), s.Align(s.Start)).Children(func() {
				ac = headless.Autocomplete[string](val, open, headless.AutocompleteOptions[string]{
					Mode:      headless.AutocompleteBoth,
					LoopFocus: true,
				})
				ac.Input.Label("Fruit").Style(s.Width(200), s.Height(28))
				ac.Popup(func(panel ui.Element) {
					panel.Style(s.Width(200)).Children(func() {
						matches := func() []headless.FilteredItem[string] {
							return ac.Filtered(words, func(v string) string { return v })
						}
						ui.For(matches, func(it headless.FilteredItem[string]) string { return it.Value }, func(it headless.FilteredItem[string]) {
							ac.Item(it.Value, it.Label).Style(s.Height(24)).Children(func() { ui.Text(it.Label) })
						})
					})
				})
			})
		}, 400, 400)
		defer tt.Close()

		if err := tt.Click("Fruit"); err != nil {
			t.Fatal(err)
		}
		tt.Type("ap")
		if !tt.HasText("Apple") || tt.HasText("Banana") {
			t.Fatalf("expected filtered results for 'ap', got %q", tt.Texts())
		}
		// ArrowDown previews "Apple" inline with suffix "ple" selected.
		tt.Key(0, ui.KeyDown)
		if val.Peek() != "Apple" {
			t.Fatalf("expected inline preview 'Apple', got %q", val.Peek())
		}
		start, end := ac.Input.TextSelection()
		if start != 2 || end != 5 {
			t.Fatalf("expected suffix selection [2,5), got [%d,%d)", start, end)
		}
		// ArrowDown again moves to Apricot (filtering still uses base query "ap"!).
		tt.Key(0, ui.KeyDown)
		if val.Peek() != "Apricot" {
			t.Fatalf("expected inline preview 'Apricot', got %q", val.Peek())
		}
		// Escape restores base query "ap" and closes popup.
		tt.Key(0, ui.KeyEscape)
		if val.Peek() != "ap" || open.Peek() {
			t.Fatalf("after Escape: val=%q open=%v, want ap/false", val.Peek(), open.Peek())
		}
		assertCleanReactivity(t, tt)
	})
}

func TestFuzzyFilterLimitAndExternal(t *testing.T) {
	items := []string{"alpha", "beta", "alphabet", "almanac"}
	limited := headless.FuzzyFilter(items, "al", func(v string) string { return v }, headless.FuzzyOptions{Limit: 2})
	if len(limited) != 2 {
		t.Fatalf("expected limit 2, got %d (%+v)", len(limited), limited)
	}
	if len(limited[0].Ranges) == 0 {
		t.Fatalf("expected non-empty fuzzy highlight ranges")
	}
	spans := headless.HighlightSpans(limited[0].Label, limited[0].Ranges, s.Of())
	if len(spans) == 0 {
		t.Fatalf("expected spans from HighlightSpans")
	}
}

func TestComboboxInlineAndExternalFilter(t *testing.T) {
	selected := ui.NewSignal("")
	query := ui.NewSignal("")
	open := ui.NewSignal(false)
	external := ui.NewSignalFunc([]string{"One", "Two"}, slices.Equal[[]string])

	var cb *headless.ComboboxParts[string]
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Padding(20), s.Gap(8), s.Align(s.Start)).Children(func() {
			cb = headless.Combobox(selected, query, open, headless.ComboboxOptions[string]{
				AutoHighlight:  true,
				ExternalFilter: true,
			})
			cb.Input.Label("Pick").Style(s.Width(180), s.Height(28))
			cb.Inline(func(panel ui.Element) {
				panel.Style(s.Width(180)).Children(func() {
					matches := func() []headless.FilteredItem[string] {
						return cb.Filtered(external.Get(), func(v string) string { return v })
					}
					ui.For(matches, func(it headless.FilteredItem[string]) string { return it.Value }, func(it headless.FilteredItem[string]) {
						cb.Item(it.Value, it.Label).Style(s.Height(24)).Children(func() { ui.Text(it.Label) })
					})
					cb.Empty(func() { ui.Text("None") })
				})
			})
		})
	}, 400, 400)
	defer tt.Close()

	if !cb.Open() {
		t.Fatalf("inline combobox should report Open()=true")
	}
	if info, ok := tt.AccessByRole(ui.RoleComboBox, "Pick"); !ok || !info.Expanded {
		t.Fatalf("expected expanded RoleComboBox named Pick, got %+v ok=%v", info, ok)
	}
	if err := tt.Click("Pick"); err != nil {
		t.Fatal(err)
	}
	// External filter keeps server-supplied item even when query doesn't match its text.
	tt.Type("xyz")
	external.Set([]string{"Server Result"})
	tt.Frame()
	if !tt.HasText("Server Result") {
		t.Fatalf("expected external result, got %q", tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	if selected.Peek() != "Server Result" || !cb.Open() {
		t.Fatalf("after Enter on inline external item: selected=%q open=%v", selected.Peek(), cb.Open())
	}
	assertCleanReactivity(t, tt)
}

func TestAutocompleteAccessibilityAndGroup(t *testing.T) {
	val := ui.NewSignal("")
	open := ui.NewSignal(false)

	tt := ui.NewTester(func() {
		ui.Column().Style(s.Padding(20), s.Align(s.Start)).Children(func() {
			ac := headless.Autocomplete[string](val, open, headless.AutocompleteOptions[string]{
				OpenOnInputClick: true,
			})
			ac.Input.Label("Search").Style(s.Width(200), s.Height(28))
			ac.Popup(func(panel ui.Element) {
				panel.Style(s.Width(200)).Children(func() {
					recent := ac.Group("Recent")
					recent.Children(func() {
						ac.GroupLabel("Recent")
						recent.Item("go", "Go").Style(s.Height(24)).Children(func() { ui.Text("Go") })
					})
					ac.Separator()
					ac.Status(func() { ui.Text("1 result") })
				})
			})
		})
	}, 400, 400)
	defer tt.Close()

	if err := tt.Click("Search"); err != nil {
		t.Fatal(err)
	}
	if info, ok := tt.AccessByRole(ui.RoleComboBox, "Search"); !ok || !info.Expanded {
		t.Fatalf("expected expanded combobox Search, got %+v ok=%v", info, ok)
	}
	if _, ok := tt.AccessByRole(ui.RoleGroup, "Recent"); !ok {
		t.Fatalf("missing Recent group in %+v", tt.AccessAll())
	}
	assertCleanReactivity(t, tt)
}

func TestComboboxKeyboardOpenAndDisabled(t *testing.T) {
	for _, key := range []ui.Key{ui.KeyDown, ui.KeyUp} {
		selected, query, open := ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal(false)
		disabled := ui.NewSignal(false)
		var cb *headless.ComboboxParts[string]
		tt := ui.NewTester(func() {
			cb = headless.Combobox(selected, query, open)
			cb.Input.Label("Animal").Style(s.Width(180), s.Height(28))
			cb.Popup(func(panel ui.Element) {
				panel.Style(s.Width(180)).Children(func() {
					cb.Item("a", "Ant").Disabled(func() bool { return !disabled.Get() }).Style(s.Height(24))
					cb.Item("b", "Bat").Disabled(disabled).Style(s.Height(24))
					cb.Item("c", "Cat").Style(s.Height(24))
				})
			})
		}, 400, 400)
		defer tt.Close()
		tt.Key(0, ui.KeyTab)
		tt.Key(0, key)
		want := "b"
		if key == ui.KeyUp {
			want = "c"
		}
		if v, ok := highlightedOf(cb); !open.Peek() || !ok || v != want {
			t.Errorf("first arrow %v: open=%v highlight=%q, want %q", key, open.Peek(), v, want)
		}
		if key == ui.KeyDown {
			disabled.Set(true)
			tt.Frame()
			tt.Key(0, ui.KeyEnter)
			if selected.Peek() != "" || !open.Peek() {
				t.Fatal("Enter committed a disabled item")
			}
			tt.Key(0, ui.KeyDown)
			if value, ok := highlightedOf(cb); !ok || value != "a" {
				t.Fatalf("re-enabled first item is missing: %q", value)
			}
			tt.Key(0, ui.KeyDown)
		}
		tt.Key(0, ui.KeyEnter)
		if selected.Peek() != "c" || open.Peek() {
			t.Errorf("commit after arrow %v: selected=%q open=%v", key, selected.Peek(), open.Peek())
		}
		assertCleanReactivity(t, tt)
	}
}

func TestComboboxTriggerAndControlledLabel(t *testing.T) {
	selected, query, open := ui.NewSignal("b"), ui.NewSignal("Bat"), ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ui.Row().Children(func() {
			cb := headless.Combobox(selected, query, open, headless.ComboboxOptions[string]{LoopFocus: true})
			cb.Input.Label("Animal").Style(s.Width(180), s.Height(28))
			cb.Trigger("Toggle").Style(s.Width(32), s.Height(28))
			cb.Popup(func(panel ui.Element) {
				panel.Style(s.Width(180)).Children(func() {
					cb.Item("b", "Bat").Style(s.Height(24))
					cb.Item("c", "Cat").Style(s.Height(24))
				})
			})
		})
	}, 400, 400)
	defer tt.Close()
	if query.Peek() != "Bat" {
		t.Errorf("initial label %q", query.Peek())
	}
	for _, step := range []struct {
		name string
		want bool
	}{{"Animal", true}, {"Toggle", false}, {"Toggle", true}} {
		if err := tt.Click(step.name); err != nil {
			t.Fatal(err)
		}
		if open.Peek() != step.want || query.Peek() != "Bat" {
			t.Errorf("%s: open=%v query=%q", step.name, open.Peek(), query.Peek())
		}
	}
	for range 3 {
		tt.Key(0, ui.KeyDown)
	}
	tt.Key(0, ui.KeyEnter)
	if selected.Peek() != "b" || !open.Peek() {
		t.Fatal("Enter on the input after looping committed an option")
	}
	tt.Key(0, ui.KeyEscape)
	selected.Set("c")
	tt.Frame()
	if err := tt.Click("Toggle"); err != nil {
		t.Fatal(err)
	}
	if query.Peek() != "Cat" {
		t.Errorf("mounted label %q", query.Peek())
	}
	assertCleanReactivity(t, tt)
}

func TestAutocompleteLoopAndAccessMode(t *testing.T) {
	for _, mode := range []headless.AutocompleteMode{headless.AutocompleteInline, headless.AutocompleteNone} {
		value := ui.NewSignal("A")
		var ac *headless.AutocompleteParts[string]
		tt := ui.NewTester(func() {
			ac = headless.Autocomplete(value, nil, headless.AutocompleteOptions[string]{Mode: mode, LoopFocus: true, OpenOnInputClick: true})
			ac.Input.Label("Search").Style(s.Width(180), s.Height(28))
			ac.Popup(func(panel ui.Element) {
				panel.Style(s.Width(180)).Children(func() {
					ac.Item("a", "Ant").Style(s.Height(24))
					ac.Item("b", "Bat").Style(s.Height(24))
				})
			})
		}, 400, 400)
		defer tt.Close()
		if err := tt.Click("Search"); err != nil {
			t.Fatal(err)
		}
		if info, ok := tt.AccessByRole(ui.RoleComboBox, "Search"); !ok || mode == headless.AutocompleteNone && info.AutoComplete != ui.AutoCompleteNone {
			t.Errorf("mode %v exposed %v", mode, info.AutoComplete)
		}
		for _, key := range []ui.Key{ui.KeyDown, ui.KeyUp} {
			tt.Key(0, key)
			if mode == headless.AutocompleteInline && value.Peek() == "A" {
				t.Error("missing preview")
			}
			tt.Key(0, key)
			tt.Key(0, key)
			if ui.Untrack(func() bool { _, ok := ac.Highlighted(); return ok }) || value.Peek() != "A" {
				t.Errorf("loop %v did not restore input: %q", key, value.Peek())
			}
		}
		assertCleanReactivity(t, tt)
	}
}

func TestListboxShiftAndReorder(t *testing.T) {
	model := selection.New[string](selection.Options{Mode: selection.Single})
	rows := ui.NewSignalFunc([]string{"a", "b", "c"}, slices.Equal[[]string])
	model.Sync(rows.Peek())
	changes := 0
	tt := ui.NewTester(func() {
		lb := headless.Listbox(model, headless.ListboxOptions{Orientation: ui.Horizontal, PageSize: 1})
		lb.List.OnChange(func() { changes++ }).Children(func() {
			ui.For(rows, func(k string) string { return k }, func(k string) {
				lb.Item(k, "Apple "+k).Style(s.Width(80), s.Height(28))
			})
		})
	}, 400, 400)
	defer tt.Close()
	if err := tt.Click("Apple a"); err != nil {
		t.Fatal(err)
	}
	check := func(mods ui.Modifiers, key ui.Key, want string, count int) {
		t.Helper()
		tt.Key(mods, key)
		if got, ok := focusedKey(model); !ok || got != want || changes != count {
			t.Errorf("key %v focus=%q changes=%d, want %q/%d", key, got, changes, want, count)
		}
	}
	check(ui.Shift, ui.KeyDown, "a", 1)
	check(ui.Shift, ui.KeyRight, "b", 2)
	check(ui.Shift, ui.KeyPageUp, "a", 3)
	if !model.Set().PeekHas("a") {
		t.Fatal("single selection did not follow Shift navigation")
	}
	rows.Set([]string{"c", "b", "a"})
	model.Sync(rows.Peek())
	tt.Frame()
	check(0, ui.KeyHome, "c", 3)
	check(0, ui.KeyA, "b", 3)
	check(0, ui.KeyEnd, "a", 3)
	rows.Set([]string{"d", "b"})
	model.Sync(rows.Peek())
	tt.Frame()
	check(0, ui.KeyHome, "d", 3)
	check(0, ui.KeyA, "b", 3)
	assertCleanReactivity(t, tt)
}

func TestComboboxDelayedResultsAndSelectedLabel(t *testing.T) {
	selected, query, open := ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal(false)
	results := ui.NewSignalFunc([]string(nil), slices.Equal[[]string])
	tt := ui.NewTester(func() {
		cb := headless.Combobox(selected, query, open, headless.ComboboxOptions[string]{ExternalFilter: true})
		cb.Input.Label("Animal").Style(s.Width(180), s.Height(28))
		cb.Popup(func(panel ui.Element) {
			panel.Style(s.Width(180)).Children(func() {
				matches := func() []headless.FilteredItem[string] {
					return cb.Filtered(results.Get(), strings.ToUpper)
				}
				ui.For(matches, func(it headless.FilteredItem[string]) string { return it.Value }, func(it headless.FilteredItem[string]) {
					cb.Item(it.Value, it.Label).Style(s.Height(24))
				})
			})
		})
	}, 400, 400)
	defer tt.Close()
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyUp)
	results.Set([]string{"ant", "bat"})
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if selected.Peek() != "bat" || query.Peek() != "BAT" || open.Peek() {
		t.Fatalf("delayed results selected=%q query=%q open=%v", selected.Peek(), query.Peek(), open.Peek())
	}
	tt.Type("c")
	results.Set([]string{"cat"})
	tt.Frame()
	if !open.Peek() || !tt.HasText("CAT") {
		t.Fatalf("replacement results %v", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	if query.Peek() != "BAT" {
		t.Errorf("lost selected label after replacing results: %q", query.Peek())
	}
	assertCleanReactivity(t, tt)
}

func TestAutocompleteExternalResults(t *testing.T) {
	results := ui.NewSignalFunc([]int(nil), slices.Equal[[]int])
	labels := 0
	value := ui.NewSignal("")
	tt := ui.NewTester(func() {
		ac := headless.Autocomplete(value, nil, headless.AutocompleteOptions[int]{ExternalFilter: true, Limit: 2, AutoHighlight: true})
		ac.Input.Label("Search").Style(s.Width(180), s.Height(28))
		ac.Popup(func(panel ui.Element) {
			panel.Style(s.Width(180)).Children(func() {
				matches := func() []headless.FilteredItem[int] {
					return ac.Filtered(results.Get(), func(v int) string {
						labels++
						return strconv.Itoa(v)
					})
				}
				ui.For(matches, func(it headless.FilteredItem[int]) int { return it.Value }, func(it headless.FilteredItem[int]) {
					ac.Item(it.Value, it.Label).Disabled(it.Value%2 == 0).Style(s.Height(24))
				})
			})
		})
	}, 400, 400)
	defer tt.Close()
	if err := tt.Click("Search"); err != nil {
		t.Fatal(err)
	}
	tt.Type("q")
	for batch := range 100 {
		next := make([]int, 100)
		for i := range next {
			next[i] = 100*batch + i
		}
		results.Set(next)
		tt.Frame()
	}
	if labels != 200 {
		t.Errorf("formatted %d labels for 200 displayed results", labels)
	}
	if info, ok := tt.AccessByRole(ui.RoleListItem, "9900"); !ok || !info.Disabled || info.Focused {
		t.Fatalf("disabled result %+v", info)
	}
	if err := tt.Click("9900"); err != nil {
		t.Fatal(err)
	}
	if value.Peek() != "q" {
		t.Fatal("click chose disabled result")
	}
	tt.Key(0, ui.KeyEnter)
	if value.Peek() != "9901" {
		t.Fatalf("auto-highlight chose %q", value.Peek())
	}
	assertCleanReactivity(t, tt)
}

func TestListboxShiftRangeAndNotifications(t *testing.T) {
	model := selection.New[string](selection.Options{Mode: selection.Multiple})
	keys := []string{"a", "b", "c", "d"}
	model.SyncDisabled(keys, func(_ int, k string) bool { return k == "b" })
	changes := 0
	tt := ui.NewTester(func() {
		lb := headless.Listbox(model, headless.ListboxOptions{PageSize: 2})
		lb.List.OnChange(func() { changes++ }).Style(s.Width(120)).Children(func() {
			for _, key := range keys {
				lb.Item(key, key).Disabled(key == "b").Style(s.Height(24))
			}
		})
	}, 300, 300)
	defer tt.Close()
	if err := tt.Click("a"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Shift, ui.KeyPageDown)
	if !slices.Equal(model.SelectedInOrder(), []string{"a", "c"}) || changes != 2 {
		t.Fatalf("range %v changes=%d", model.SelectedInOrder(), changes)
	}
	tt.Key(ui.Shift, ui.KeyEnd)
	tt.Key(ui.Shift, ui.KeyEnd)
	if !slices.Equal(model.SelectedInOrder(), []string{"a", "c", "d"}) || changes != 3 {
		t.Fatalf("end range %v changes=%d", model.SelectedInOrder(), changes)
	}
	tt.Key(ui.Shift, ui.KeyHome)
	if !slices.Equal(model.SelectedInOrder(), []string{"a"}) || changes != 4 {
		t.Fatalf("home range %v changes=%d", model.SelectedInOrder(), changes)
	}
	assertCleanReactivity(t, tt)
}
func TestSuggestionGroupKeyboardAndPreview(t *testing.T) {
	disabled := ui.NewSignal(false)
	value := ui.NewSignal("")
	var picker *headless.AutocompleteParts[string]
	tt := ui.NewTester(func() {
		picker = headless.Autocomplete(value, nil, headless.AutocompleteOptions[string]{Mode: headless.AutocompleteInline, AutoHighlight: true})
		picker.Input.Label("Animal").Style(s.Width(180), s.Height(28))
		picker.Popup(func(panel ui.Element) {
			panel.Style(s.Width(180))
			picker.Item("x", "Aardvark").Label("Aardvark").Disabled(true).Style(s.Height(24))
			picker.Item("a", "Ant").Style(s.Height(24))
			group := picker.Group("Primates")
			group.Disabled(disabled).Children(func() {
				group.Item("b", "Ape").Style(s.Height(24))
			})
		})
	}, 320, 220)
	defer tt.Close()
	if err := tt.Focus("Animal"); err != nil {
		t.Fatal(err)
	}
	tt.Type("A")
	tt.Key(0, ui.KeyDown)
	if value.Peek() != "Ape" {
		t.Fatalf("preview %q", value.Peek())
	}
	disabled.Set(true)
	tt.Frame()
	if value.Peek() != "A" {
		t.Fatalf("stale disabled preview %q", value.Peek())
	}
	if info, ok := tt.AccessByRole(ui.RoleListItem, "Ape"); !ok || !info.Disabled {
		t.Fatalf("group disabled state %+v", tt.AccessAll())
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if value.Peek() != "Ant" {
		t.Fatalf("committed %q", value.Peek())
	}
	assertCleanReactivity(t, tt)
}

func TestComboboxFirstArrowWithDisabledGroupMember(t *testing.T) {
	for _, kind := range []string{"item", "signal", "group"} {
		t.Run(kind, func(t *testing.T) {
			selected := ui.NewSignal("")
			tt := ui.NewTester(func() {
				picker := headless.Combobox(selected, nil, nil)
				picker.Input.Style(s.Width(180), s.Height(28))
				picker.Popup(func(panel ui.Element) {
					panel.Style(s.Width(180))
					group := picker.Group("Recent")
					group.Children(func() {
						item := group.Item("a", "Ant").Style(s.Height(24))
						switch kind {
						case "item":
							item.Disabled(true)
						case "signal":
							item.Disabled(ui.NewSignal(true))
						}
					})
					if kind == "group" {
						group.Disabled(true)
					}
					picker.Item("b", "Bat").Style(s.Height(24))
				})
			}, 320, 220)
			defer tt.Close()
			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeyDown)
			tt.Key(0, ui.KeyEnter)
			if selected.Peek() != "b" {
				t.Fatalf("selected %q", selected.Peek())
			}
		})
	}
}

func TestSelectZeroAndOpenResult(t *testing.T) {
	var single, multiple *headless.SelectParts[int]
	tt := ui.NewTester(func() {
		ui.Column().Children(func() {
			single = headless.Select(ui.NewSignal(0), nil)
			single.Trigger.Children(func() { single.Value(strconv.Itoa, "Empty") })
			single.Popup(func(ui.Element) { single.Item(0, "Zero").Children(func() { ui.Text("Zero") }) })
			multiple = headless.SelectMultiple(ui.NewSignalFunc([]int{}, slices.Equal[[]int]))
			multiple.Trigger.Label("Many").Children(func() { ui.Text("Many") })
			multiple.Popup(func(ui.Element) { multiple.Item(1, "One").Children(func() { ui.Text("One") }) })
		})
	}, 320, 260)
	defer tt.Close()
	if !tt.HasExactText("0") || !ui.Untrack(func() bool { return single.IsSelected(0) }) {
		t.Fatalf("zero label %v", tt.Texts())
	}
	if !single.SetOpen(true) {
		t.Fatal("single open failed")
	}
	tt.Frame()
	if !tt.HasExactText("Zero") {
		t.Fatal("missing zero option")
	}
	single.Close()
	tt.Frame()
	if multiple.SetOpen(true) {
		t.Fatal("reported a successful open for a closed multi-select")
	}
	tt.Frame()
	if tt.HasExactText("One") {
		t.Fatal("unexpected open")
	}
	if err := tt.Click("Many"); err != nil {
		t.Fatal(err)
	}
	if !multiple.SetOpen(true) || !tt.HasExactText("One") || !multiple.SetOpen(false) {
		t.Fatal("multi-select open state mismatch")
	}
	tt.Frame()
	assertCleanReactivity(t, tt)
}

func TestComboboxZeroAndInlineBlur(t *testing.T) {
	selected, query := ui.NewSignal(0), ui.NewSignal("")
	var cb *headless.ComboboxParts[int]
	tt := ui.NewTester(func() {
		ui.Column().Children(func() {
			cb = headless.Combobox(selected, query, nil, headless.ComboboxOptions[int]{FormatLabel: strconv.Itoa})
			cb.Input.Label("Number").Style(s.Width(160), s.Height(28))
			cb.Value(strconv.Itoa, "Empty")
			cb.Clear("Reset").Style(s.Size(60, 28))
			cb.Inline(func(panel ui.Element) {
				panel.Children(func() {
					cb.Item(0, "Zero").Style(s.Height(24))
					cb.Item(1, "One").Style(s.Height(24))
				})
			})
			ui.Button("Next")
		})
	}, 320, 240)
	defer tt.Close()
	if !tt.HasExactText("0") || query.Peek() != "Zero" || !ui.Untrack(func() bool { return cb.IsSelected(0) }) {
		t.Errorf("initial zero: %q, %v", query.Peek(), tt.Texts())
	}
	if err := tt.Focus("Number"); err != nil {
		t.Fatal(err)
	}
	tt.Type("x")
	selected.Set(1)
	tt.Frame()
	if !ui.Untrack(cb.Filtering) || !strings.Contains(query.Peek(), "x") {
		t.Fatalf("draft lost: %q", query.Peek())
	}
	if err := tt.Focus("Next"); err != nil {
		t.Fatal(err)
	}
	if ui.Untrack(cb.Filtering) || ui.Untrack(cb.FilterQuery) != "" || !ui.Untrack(cb.Open) || query.Peek() != "One" {
		t.Errorf("after blur: filtering=%v query=%q", ui.Untrack(cb.Filtering), query.Peek())
	}
	selected.Set(0)
	tt.Frame()
	if query.Peek() != "Zero" {
		t.Errorf("controlled update: %q", query.Peek())
	}
	if err := tt.Click("Reset"); err != nil {
		t.Fatal(err)
	}
	if query.Peek() != "Zero" {
		t.Errorf("reset to current zero lost its label: %q", query.Peek())
	}
	assertCleanReactivity(t, tt)
}

func TestInlineComboboxHoverAndEquivalentReset(t *testing.T) {
	selected := ui.NewSignalFunc("GO", strings.EqualFold)
	query := ui.NewSignal("")
	var cb *headless.ComboboxParts[string]
	tt := ui.NewTester(func() {
		ui.Column().Children(func() {
			cb = headless.Combobox(selected, query, nil)
			cb.Input.Label("Language").Style(s.Size(160, 28))
			cb.Clear("Reset", "go").Style(s.Size(60, 28))
			cb.Inline(func(panel ui.Element) {
				panel.Children(func() {
					cb.Item("GO", "Go").Style(s.Size(160, 24))
				})
			})
		})
	}, 320, 240)
	defer tt.Close()
	if err := tt.Hover("Go"); err != nil {
		t.Fatal(err)
	}
	if key, ok := highlightedOf(cb); !ok || key != "GO" || cb.Input.Focused() {
		t.Error("hover should highlight the row without focusing the editor")
	}
	if err := tt.Focus("Language"); err != nil {
		t.Fatal(err)
	}
	tt.Type("rust")
	if err := tt.Click("Reset"); err != nil {
		t.Fatal(err)
	}
	if selected.Peek() != "GO" || query.Peek() != "Go" || ui.Untrack(cb.Filtering) {
		t.Fatalf("reset: selection=%q query=%q", selected.Peek(), query.Peek())
	}
}

func TestComboboxDynamicReadOnly(t *testing.T) {
	for _, action := range []string{"Enter", "Backspace", "Two", "Remove", "Clear", "Toggle"} {
		t.Run(action, func(t *testing.T) {
			selected := ui.NewSignalFunc([]int{1}, slices.Equal[[]int])
			locked := ui.NewSignal(false)
			open := ui.NewSignal(false)
			tt := ui.NewTester(func() {
				ui.Column().Children(func() {
					cb := headless.ComboboxMultiple(selected, nil, open)
					cb.Input.ReadOnly(locked).Label("Number").Style(s.Width(160), s.Height(28))
					cb.ChipRemove(1, "Remove").Style(s.Size(60, 28))
					cb.Clear("Clear").Style(s.Size(60, 28))
					cb.Trigger("Toggle").Style(s.Size(60, 28))
					cb.Popup(func(panel ui.Element) {
						panel.Style(s.Width(160)).Children(func() {
							cb.Item(2, "Two").Style(s.Height(24))
						})
					})
				})
			}, 320, 300)
			defer tt.Close()
			if action == "Enter" || action == "Two" || action == "Backspace" {
				if err := tt.Focus("Number"); err != nil {
					t.Fatal(err)
				}
				tt.Key(0, ui.KeyDown)
			}
			locked.Set(true)
			tt.Frame()
			switch action {
			case "Enter":
				tt.Key(0, ui.KeyEnter)
			case "Backspace":
				tt.Key(0, ui.KeyBackspace)
			default:
				if err := tt.Click(action); err != nil {
					t.Fatal(err)
				}
			}
			if !slices.Equal(selected.Peek(), []int{1}) || action == "Toggle" && open.Peek() {
				t.Fatalf("locked: selected=%v open=%v", selected.Peek(), open.Peek())
			}
			locked.Set(false)
			tt.Frame()
			tt.Key(0, ui.KeyEscape)
			if err := tt.Click("Remove"); err != nil {
				t.Fatal(err)
			}
			if len(selected.Peek()) != 0 {
				t.Fatalf("unlocked: %v", selected.Peek())
			}
			assertCleanReactivity(t, tt)
		})
	}
}

func TestComboboxKeepQueryAfterUnmount(t *testing.T) {
	rows := ui.NewSignalFunc([]string{"Bat", "Cat", "Rat", "Sat"}, slices.Equal[[]string])
	query := ui.NewSignal("")
	selected := ui.NewSignalFunc([]string(nil), slices.Equal[[]string])
	var cb *headless.ComboboxParts[string]
	tt := ui.NewTester(func() {
		cb = headless.ComboboxMultiple(selected, query, nil, headless.ComboboxOptions[string]{KeepQueryOnSelect: true})
		cb.Input.Label("Word").Style(s.Width(160), s.Height(28))
		cb.Inline(func(panel ui.Element) {
			panel.Children(func() {
				ui.For(rows, func(v string) string { return v }, func(v string) {
					cb.Item(v, v).Style(s.Height(24))
				})
			})
		})
	}, 320, 240)
	defer tt.Close()
	if err := tt.Focus("Word"); err != nil {
		t.Fatal(err)
	}
	tt.Type("at")
	rows.Set([]string{"Cat", "Rat", "Sat"})
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(selected.Peek(), []string{"Cat"}) || ui.Untrack(cb.FilterQuery) != "at" {
		t.Fatalf("selected=%v filter=%q", selected.Peek(), ui.Untrack(cb.FilterQuery))
	}
	assertCleanReactivity(t, tt)
}

func TestAutocompleteInlineBlurRestoresFreeText(t *testing.T) {
	value := ui.NewSignal("")
	var ac *headless.AutocompleteParts[string]
	tt := ui.NewTester(func() {
		ui.Column().Children(func() {
			ac = headless.Autocomplete(value, nil, headless.AutocompleteOptions[string]{Mode: headless.AutocompleteBoth})
			ac.Input.Label("City").Style(s.Width(160), s.Height(28))
			ac.Inline(func(panel ui.Element) {
				panel.Children(func() { ac.Item("Taipei", "Taipei").Style(s.Height(24)) })
			})
			ui.Button("Next")
		})
	}, 320, 240)
	defer tt.Close()
	if err := tt.Focus("City"); err != nil {
		t.Fatal(err)
	}
	tt.Type("Ta")
	tt.Key(0, ui.KeyDown)
	if value.Peek() != "Taipei" || ui.Untrack(ac.FilterQuery) != "Ta" {
		t.Fatalf("preview=%q filter=%q", value.Peek(), ui.Untrack(ac.FilterQuery))
	}
	if err := tt.Focus("Next"); err != nil {
		t.Fatal(err)
	}
	if value.Peek() != "Ta" || ui.Untrack(ac.Filtering) || !ui.Untrack(ac.Open) {
		t.Fatalf("after blur: %q filtering=%v", value.Peek(), ui.Untrack(ac.Filtering))
	}
	assertCleanReactivity(t, tt)
}

func TestAutocompleteRepeatedValues(t *testing.T) {
	value := ui.NewSignal("")
	disabled := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ac := headless.Autocomplete(value, nil, headless.AutocompleteOptions[int]{Mode: headless.AutocompleteInline})
		ac.Input.Label("Search").Style(s.Width(180), s.Height(28))
		ac.Inline(func(ui.Element) {
			items := ui.Untrack(func() []headless.FilteredItem[int] {
				return ac.Filtered([]int{1, 2, 1}, strconv.Itoa)
			})
			ac.Item(items[0].Value, "First").Disabled(disabled)
			ac.Item(items[1].Value, "Middle")
			ac.Item(items[2].Value, "Last")
		})
	}, 320, 240)
	defer tt.Close()
	if err := tt.Focus("Search"); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"First", "Middle", "Last"} {
		tt.Key(0, ui.KeyDown)
		if got := value.Peek(); got != want {
			t.Fatalf("preview = %q, want %q", got, want)
		}
	}
	disabled.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyUp)
	if got := value.Peek(); got != "Middle" {
		t.Fatalf("disabled first occurrence moved the last one ahead of Middle: %q", got)
	}
	disabled.Set(false)
	tt.Frame()
	tt.Key(0, ui.KeyUp)
	if got := value.Peek(); got != "First" {
		t.Fatalf("re-enabled preview = %q", got)
	}
	assertCleanReactivity(t, tt)
}

func TestComboboxKeyedReorderAndRemoval(t *testing.T) {
	items := ui.NewSignalFunc([]string{"A", "B", "C"}, slices.Equal[[]string])
	var cb *headless.ComboboxParts[string]
	tt := ui.NewTester(func() {
		cb = headless.Combobox[string](nil, nil, nil)
		cb.Input.Label("Search").Style(s.Width(180), s.Height(28))
		cb.Inline(func(ui.Element) {
			ui.For(func() []headless.FilteredItem[string] {
				return cb.Filtered(items.Get(), func(v string) string { return v })
			}, func(it headless.FilteredItem[string]) string { return it.Value }, func(it headless.FilteredItem[string]) {
				cb.Item(it.Value, it.Label)
			})
		})
	}, 320, 240)
	defer tt.Close()
	if err := tt.Focus("Search"); err != nil {
		t.Fatal(err)
	}
	down := func(want string) {
		t.Helper()
		tt.Key(0, ui.KeyDown)
		if got, ok := highlightedOf(cb); !ok || got != want {
			t.Fatalf("highlight = %q, want %q", got, want)
		}
	}
	down("A")
	items.Set([]string{"A", "C", "B"})
	tt.Frame()
	down("C")
	items.Set([]string{"B", "A"})
	tt.Frame()
	down("B")
	assertCleanReactivity(t, tt)
}

func TestStringAutocompleteKeyedReorder(t *testing.T) {
	items := ui.NewSignalFunc([]string{"qA", "qB", "qC"}, slices.Equal[[]string])
	value := ui.NewSignal("")
	tt := ui.NewTester(func() {
		list := headless.StringAutocomplete(value, items.Get)
		list.Input.Label("Search").Style(s.Width(180), s.Height(28))
		list.Popup(list.Input.Element, func(panel ui.Element) { panel.Style(s.Width(180)) },
			func(row ui.Element, _ string) { row.Style(s.Height(24)) })
	}, 320, 240)
	defer tt.Close()
	if err := tt.Focus("Search"); err != nil {
		t.Fatal(err)
	}
	tt.Type("q")
	items.Set([]string{"qA", "qC", "qB"})
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if got := value.Peek(); got != "qC" {
		t.Fatalf("selected %q after reorder", got)
	}
	assertCleanReactivity(t, tt)
}
