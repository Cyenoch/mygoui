package uiarc_test

import (
	"slices"
	"testing"
	"time"

	"github.com/Cyenoch/mygostack/selection"
	kit "github.com/Cyenoch/mygoui/uiarc"
	style "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestSelectKeepsStoredValueAndReturnsFocus(test *testing.T) {
	unit := ui.NewSignal("km")
	theme := ui.NewSignal(kit.Palette(false, kit.Blue).Theme())
	labels := map[string]string{"km": "Kilometres", "mi": "Miles"}
	tester := ui.NewTesterWith(func() {
		kit.ThemeScope(theme, func() {
			kit.Select(unit, []string{"km", "mi"}, kit.SelectOptions{
				Label: "Distance", Name: func(value string) string { return labels[value] },
				Trigger: kit.Override{Style: []style.Attr{style.Width(180)}},
				Item: func(value string) kit.Override {
					return kit.Override{Trailing: func() { ui.Text(value) }}
				},
			})
		})
	}, 360, 260, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)
	if err := tester.Focus("Distance"); err != nil {
		test.Fatal(err)
	}
	tester.Key(0, ui.KeySpace)
	dark := kit.Palette(true, kit.Blue)
	theme.Set(dark.Theme())
	tester.Advance(time.Second)
	row, ok := tester.Find("Miles")
	if !ok {
		test.Fatal("missing option after local theme change")
	}
	tester.MoveTo(row.Center())
	tester.Advance(time.Second)
	checkColor(test, tester, int(row.X)+4, int(row.Center().Y), dark.SurfaceMuted)
	if !tester.HasExactText("mi") {
		test.Fatal("custom option missing")
	}
	tester.Key(0, ui.KeyEnd)
	tester.Key(0, ui.KeyEnter)
	trigger, found := tester.AccessByRole(ui.RolePopUpButton, "Distance")
	if !found || !trigger.Focused || trigger.Value != "Miles" || unit.Peek() != "mi" || trigger.Bounds.W != 180 {
		test.Fatalf("choice %q, trigger %+v", unit.Peek(), trigger)
	}
}

func TestMultiSelectKeepsPopupAndOptionOrder(test *testing.T) {
	labels := ui.NewSignalFunc([]string{}, slices.Equal[[]string])
	tester := ui.NewTesterWith(func() {
		kit.MultiSelect(labels, []string{"Bug", "Docs", "Task"}, kit.SelectOptions{Label: "Labels", Placeholder: "Any label"})
	}, 320, 300, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)
	if !tester.HasExactText("Any label") {
		test.Fatal("missing empty prompt")
	}
	if err := tester.Click("Labels"); err != nil {
		test.Fatal(err)
	}
	tester.Key(0, ui.KeyEnd)
	tester.Key(0, ui.KeySpace)
	tester.Key(0, ui.KeyHome)
	tester.Key(0, ui.KeySpace)
	tester.Key(0, ui.KeyEscape)
	if !slices.Equal(labels.Peek(), []string{"Bug", "Task"}) || !tester.Focused("Labels") {
		test.Fatalf("multiple selection %v", labels.Peek())
	}
}

func TestComboboxFiltersBeforeCommit(test *testing.T) {
	city := ui.NewSignal("")
	options := ui.NewSignalFunc([]string{"Taipei", "Tainan"}, slices.Equal[[]string])
	tester := ui.NewTesterWith(func() {
		kit.Combobox(city, options, kit.InputOptions{Label: "City"})
	}, 320, 240, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)
	if err := tester.Focus("City"); err != nil {
		test.Fatal(err)
	}
	tester.Type("Tai")
	options.Set([]string{"Taichung"})
	tester.Frame()
	if city.Peek() != "" || !tester.HasExactText("Taichung") {
		test.Fatal("query committed or live suggestion absent")
	}
	tester.Key(0, ui.KeyEnter)
	if city.Peek() != "Taichung" || !tester.Focused("City") {
		test.Fatalf("selection %q", city.Peek())
	}
}

func TestAutocompleteAcceptsFreeText(test *testing.T) {
	value := ui.NewSignal("")
	tester := ui.NewTesterWith(func() {
		kit.Autocomplete(value, []string{"Taipei"}, kit.InputOptions{Label: "Destination"})
	}, 320, 240, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)
	if err := tester.Focus("Destination"); err != nil {
		test.Fatal(err)
	}
	tester.Type("Tai")
	tester.Key(0, ui.KeyEscape)
	if value.Peek() != "Tai" {
		test.Fatal("dismissal lost free text")
	}
}

func TestTagInputRetainsMatchingSuggestionOnEdit(t *testing.T) {
	for _, tc := range []struct {
		name, suffix, want string
		external           bool
	}{
		{"builtin", "o", "Golang", false},
		{"external", "o", "Golang", true},
		{"filtered out", "op", "Gopher", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tags := ui.NewSignalFunc([]string{}, slices.Equal[[]string])
			query := ui.NewSignal("")
			tt := ui.NewTesterWith(func() {
				input := kit.TagInput(tags, []string{"Gopher", "Golang"}, kit.InputOptions{Label: "Topics"})
				if tc.external {
					input.Query(query)
				}
			}, 320, 240, ui.TesterOptions{ReduceMotion: true})
			checkRetained(t, tt)
			if err := tt.Focus("Topics"); err != nil {
				t.Fatal(err)
			}
			tt.Type("g")
			tt.Key(0, ui.KeyDown)
			tt.Type(tc.suffix)
			tt.Key(0, ui.KeyEnter)
			if !slices.Equal(tags.Peek(), []string{tc.want}) {
				t.Fatalf("committed %v, want %s", tags.Peek(), tc.want)
			}
		})
	}
}

func TestTagInputCommitsUniqueTokensAndRemovesLast(test *testing.T) {
	tags := ui.NewSignalFunc([]string{}, slices.Equal[[]string])
	tester := ui.NewTesterWith(func() {
		kit.TagInput(tags, []string{}, kit.InputOptions{Label: "Topics"})
	}, 320, 240, ui.TesterOptions{})
	checkRetained(test, tester)
	if err := tester.Focus("Topics"); err != nil {
		test.Fatal(err)
	}
	tester.Type("work, play, work,")
	if !slices.Equal(tags.Peek(), []string{"work", "play"}) {
		test.Fatalf("tags %v", tags.Peek())
	}
	tester.Key(0, ui.KeyBackspace)
	if !slices.Equal(tags.Peek(), []string{"work"}) || !tester.Focused("Topics") {
		test.Fatal("token removal or focus failed")
	}
}

func BenchmarkRetainedSelect(bench *testing.B) {
	units := []string{"km", "mi"}
	selected := ui.NewSignal(units[0])
	tester := ui.NewTesterWith(func() {
		kit.Select(selected, units, kit.SelectOptions{Label: "Distance"})
	}, 320, 240, ui.TesterOptions{ReduceMotion: true})
	bench.Cleanup(tester.Close)
	bench.ReportAllocs()
	index := 0
	for bench.Loop() {
		index = 1 - index
		selected.Set(units[index])
		tester.Frame()
	}
}

func TestSelectMatchesUiarcWithoutLeftBorder(test *testing.T) {
	for _, isDark := range []bool{false, true} {
		tokens := kit.Palette(isDark, kit.Violet)
		team := ui.NewSignal("Design")
		tester := ui.NewTesterWith(func() {
			kit.ThemeScope(tokens.Theme(), func() {
				ui.Column().Style(style.Width(320), style.Padding(16), style.Gap(8)).Children(func() {
					kit.Select(team, []string{"Design", "Engineering", "Research"}, kit.SelectOptions{
						Label:   "Team",
						Trigger: kit.Override{Style: []style.Attr{style.Width(240)}},
					})
				})
			})
		}, 340, 280, ui.TesterOptions{ReduceMotion: true})
		checkRetained(test, tester)

		trigger, ok := tester.Find("Team")
		if !ok || trigger.H != kit.ControlHeights.Medium {
			test.Fatalf("dark=%v: trigger=%v, want height %v", isDark, trigger, kit.ControlHeights.Medium)
		}
		if err := tester.Focus("Team"); err != nil {
			test.Fatal(err)
		}
		tester.Advance(time.Second)
		// Focused trigger border must stay neutral BorderStrong (never Violet Focus).
		checkColor(test, tester, int(trigger.Center().X), int(trigger.Y), tokens.BorderStrong)

		tester.Key(0, ui.KeySpace)
		tester.Advance(time.Second)

		row, ok := tester.Find("Design")
		if !ok {
			test.Fatal("open Select option row missing")
		}
		// Left edge of selected option row must NOT have a 2px purple/colored stripe.
		leftEdge := tester.Image().RGBAAt(int(row.X)+1, int(row.Center().Y))
		if (leftEdge.R == tokens.AccentStrong.R && leftEdge.G == tokens.AccentStrong.G && leftEdge.B == tokens.AccentStrong.B) ||
			(leftEdge.R == tokens.Accent.R && leftEdge.G == tokens.Accent.G && leftEdge.B == tokens.Accent.B) {
			test.Fatalf("dark=%v: unexpected colored left border on Select row: %v", isDark, leftEdge)
		}
		// Trailing side of selected option row renders check glyph in Foreground.
		img := tester.Image()
		foundCheckInk := false
		for y := int(row.Y) + 6; y < int(row.Y+row.H)-6; y++ {
			for x := int(row.X+row.W) - 28; x < int(row.X+row.W)-8; x++ {
				px := img.RGBAAt(x, y)
				if px.R == tokens.Foreground.R && px.G == tokens.Foreground.G && px.B == tokens.Foreground.B {
					foundCheckInk = true
					break
				}
			}
		}
		if !foundCheckInk {
			test.Fatalf("dark=%v: missing Foreground check glyph on trailing side of selected Select row", isDark)
		}
	}
}

func TestMultiSelectChipsOverflowAndClear(test *testing.T) {
	changes := 0
	labels := ui.NewSignalFunc([]string{"Bug", "Docs", "Task"}, slices.Equal[[]string])
	tester := ui.NewTesterWith(func() {
		ui.Column().Style(style.Padding(16)).Children(func() {
			kit.MultiSelect(labels, []string{"Bug", "Docs", "Task", "Perf"}, kit.SelectOptions{
				Label: "Labels", Placeholder: "Any label",
				Trigger: kit.Override{Style: []style.Attr{style.Width(280)}},
			}).OnChange(func() { changes++ })
		})
	}, 360, 200, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)

	if !tester.HasExactText("Bug") || !tester.HasExactText("Docs") || !tester.HasExactText("+1") {
		test.Fatalf("expected 2 chips + +1 overflow, got texts %v", tester.Texts())
	}
	if err := tester.Click("Remove Bug"); err != nil {
		test.Fatal(err)
	}
	if changes != 1 || !slices.Equal(labels.Peek(), []string{"Docs", "Task"}) {
		test.Fatalf("chip remove failed: %v", labels.Peek())
	}
	if err := tester.Click("Clear selection"); err != nil {
		test.Fatal(err)
	}
	if changes != 2 {
		test.Fatalf("expected one change per removal and clear, got %d", changes)
	}
	if len(labels.Peek()) != 0 || !tester.HasExactText("Any label") {
		test.Fatalf("clear selection failed: %v, texts=%v", labels.Peek(), tester.Texts())
	}
}

func TestComboboxPopupMatchesShellWidthAndNeutralHighlight(test *testing.T) {
	tokens := kit.Palette(false, kit.Violet)
	theme := ui.NewSignal(tokens.Theme())
	city := ui.NewSignal("Taipei")
	tester := ui.NewTesterWith(func() {
		kit.ThemeScope(theme, func() {
			ui.Column().Style(style.Padding(16)).Children(func() {
				kit.Combobox(city, []string{"Taipei", "Tainan", "Taichung"}, kit.InputOptions{
					Label: "City", Style: []style.Attr{style.Width(240)},
				})
			})
		})
	}, 340, 260, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)

	if err := tester.Click("Toggle options"); err != nil {
		test.Fatal(err)
	}
	tester.Advance(time.Second)

	panel, ok := tester.AccessByRole(ui.RoleList, "")
	if !ok {
		test.Fatal("missing Combobox listbox popup")
	}
	if panel.Bounds.W != 240 || panel.Bounds.X != 16 {
		test.Fatalf("popup bounds %v do not match 240px shell at x=16", panel.Bounds)
	}
	row, ok := tester.Find("Taipei")
	if !ok {
		test.Fatal("missing highlighted option")
	}
	checkColor(test, tester, int(row.X)+4, int(row.Center().Y), tokens.SurfaceMuted)
	dark := kit.Palette(true, kit.Violet)
	theme.Set(dark.Theme())
	tester.Advance(time.Second)
	checkColor(test, tester, int(row.X)+4, int(row.Center().Y), dark.SurfaceMuted)
}

func TestTagInputVerticalAlignmentAndNeutralFocus(test *testing.T) {
	for _, isDark := range []bool{false, true} {
		tokens := kit.Palette(isDark, kit.Violet)
		tags := ui.NewSignalFunc([]string{"Lea"}, slices.Equal[[]string])
		tester := ui.NewTesterWith(func() {
			kit.ThemeScope(tokens.Theme(), func() {
				ui.Column().Style(style.Padding(16)).Children(func() {
					kit.TagInput(tags, []string{"Alex", "Lea", "Sam"}, kit.InputOptions{
						Label:       "Collaborators",
						Placeholder: "Add collaborator",
						Style:       []style.Attr{style.Width(300)},
					})
				})
			})
		}, 360, 200, ui.TesterOptions{ReduceMotion: true})
		checkRetained(test, tester)

		chipText, ok1 := tester.Find("Lea")
		removeBtn, ok2 := tester.Find("Remove Lea")
		editor, ok3 := tester.Find("Collaborators")
		if !ok1 || !ok2 || !ok3 {
			test.Fatalf("dark=%v: missing tag input parts: chip=%v remove=%v editor=%v", isDark, ok1, ok2, ok3)
		}
		if editor.H != 28 {
			test.Fatalf("dark=%v: editor height=%v, want 28", isDark, editor.H)
		}
		if chipText.Center().Y != editor.Center().Y || removeBtn.Center().Y != editor.Center().Y {
			test.Fatalf("dark=%v: tag alignment mismatch: chipY=%v removeY=%v editorY=%v",
				isDark, chipText.Center().Y, removeBtn.Center().Y, editor.Center().Y)
		}
		if err := tester.Focus("Collaborators"); err != nil {
			test.Fatal(err)
		}
		tester.Advance(time.Second)
		// Focus border on 44px shell (y=16, height=44) must be Foreground, never Violet.
		checkColor(test, tester, 16+150, 16, tokens.Foreground)
		checkColor(test, tester, 16+150, 16+43, tokens.Foreground)
	}
}

func TestComboboxStaysClosedAfterSelectionClearAndExternalCommit(test *testing.T) {
	fruit := ui.NewSignal("")
	tester := ui.NewTesterWith(func() {
		ui.Column().Style(style.Padding(16)).Children(func() {
			kit.Combobox(fruit, []string{"Apple", "Banana", "Cherry"}, kit.InputOptions{
				Label: "Fruit", Style: []style.Attr{style.Width(240)},
			})
		})
	}, 340, 260, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)

	if err := tester.Focus("Fruit"); err != nil {
		test.Fatal(err)
	}
	tester.Type("b")
	tester.Advance(time.Second)
	if _, ok := tester.AccessByRole(ui.RoleList, ""); !ok {
		test.Fatal("typing filter did not open Combobox popup")
	}

	// Regression 1: selecting with Enter after filtering must keep popup closed.
	tester.Key(0, ui.KeyEnter)
	tester.Advance(time.Second)
	if fruit.Peek() != "Banana" {
		test.Fatalf("Enter selected %q, want Banana", fruit.Peek())
	}
	if _, open := tester.AccessByRole(ui.RoleList, ""); open {
		test.Fatal("Combobox popup reopened after Enter selection")
	}
	if info, ok := tester.AccessByRole(ui.RoleComboBox, "Fruit"); !ok || info.Expanded {
		test.Fatalf("Combobox Expanded=%v after Enter selection, want false", info.Expanded)
	}

	// Regression 2: filtering again and clicking an option must keep popup closed.
	for range 6 {
		tester.Key(0, ui.KeyBackspace)
	}
	tester.Type("ch")
	tester.Advance(time.Second)
	if err := tester.Click("Cherry"); err != nil {
		test.Fatal(err)
	}
	tester.Advance(time.Second)
	if fruit.Peek() != "Cherry" {
		test.Fatalf("click selected %q, want Cherry", fruit.Peek())
	}
	if _, open := tester.AccessByRole(ui.RoleList, ""); open {
		test.Fatal("Combobox popup reopened after click selection")
	}

	// External commit while focused must update text without popping open.
	fruit.Set("Apple")
	tester.Advance(time.Second)
	if _, open := tester.AccessByRole(ui.RoleList, ""); open {
		test.Fatal("Combobox popup opened after external commit")
	}
	if info, ok := tester.AccessByRole(ui.RoleComboBox, "Fruit"); !ok || info.Value != "Apple" {
		test.Fatalf("Combobox Value=%q after external commit, want Apple", info.Value)
	}
}

func TestComboboxReadOnlyWhileOpen(t *testing.T) {
	fruit := ui.NewSignal("Apple")
	readOnly := ui.NewSignal(false)
	tt := ui.NewTesterWith(func() {
		kit.Combobox(fruit, []string{"Apple", "Banana"}, kit.InputOptions{Label: "Fruit"}).ReadOnly(readOnly)
	}, 320, 240, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tt)
	if err := tt.Click("Fruit"); err != nil {
		t.Fatal(err)
	}
	readOnly.Set(true)
	tt.Frame()
	if err := tt.Click("Banana"); err != nil {
		t.Fatal(err)
	}
	if fruit.Peek() != "Apple" {
		t.Fatalf("read-only selection changed to %q", fruit.Peek())
	}
	readOnly.Set(false)
	tt.Frame()
	if err := tt.Click("Banana"); err != nil {
		t.Fatal(err)
	}
	if fruit.Peek() != "Banana" {
		t.Fatalf("editable selection %q", fruit.Peek())
	}
}

func TestComboboxReadOnlyAndDisabledGuards(test *testing.T) {
	roFruit := ui.NewSignal("Apple")
	disFruit := ui.NewSignal("Banana")
	tester := ui.NewTesterWith(func() {
		ui.Column().Style(style.Padding(16), style.Gap(12)).Children(func() {
			kit.Combobox(roFruit, []string{"Apple", "Banana"}, kit.InputOptions{
				Label: "RO Fruit", Style: []style.Attr{style.Width(240)},
			}).ReadOnly(true)
			kit.Combobox(disFruit, []string{"Apple", "Banana"}, kit.InputOptions{
				Label: "Dis Fruit", Style: []style.Attr{style.Width(240)},
			}).Disabled(true)
		})
	}, 340, 260, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)

	// Guard key navigation, Clear, and Toggle on ReadOnly Combobox.
	if err := tester.Focus("RO Fruit"); err != nil {
		test.Fatal(err)
	}
	tester.Key(0, ui.KeyDown)
	tester.Key(0, ui.KeyEnter)
	tester.Advance(time.Second)
	if _, open := tester.AccessByRole(ui.RoleList, ""); open {
		test.Fatal("ReadOnly Combobox opened on KeyDown")
	}
	roClear, _ := tester.Find("Clear")
	roToggle, _ := tester.Find("Toggle options")
	tester.ClickAt(roToggle.Center())
	tester.Advance(time.Second)
	if _, open := tester.AccessByRole(ui.RoleList, ""); open {
		test.Fatal("ReadOnly Combobox opened on Toggle click")
	}
	tester.ClickAt(roClear.Center())
	tester.Advance(time.Second)
	if roFruit.Peek() != "Apple" {
		test.Fatalf("ReadOnly Combobox Clear modified committed to %q", roFruit.Peek())
	}

	// Guard Clear and Toggle on Disabled Combobox.
	if disBox, ok := tester.Find("Dis Fruit"); ok {
		tester.ClickAt(ui.Point{X: roClear.Center().X, Y: disBox.Center().Y})
		tester.ClickAt(ui.Point{X: roToggle.Center().X, Y: disBox.Center().Y})
		tester.Advance(time.Second)
	}
	if disFruit.Peek() != "Banana" {
		test.Fatalf("Disabled Combobox Clear modified committed to %q", disFruit.Peek())
	}
	if _, open := tester.AccessByRole(ui.RoleList, ""); open {
		test.Fatal("Disabled Combobox opened popup")
	}
}

func TestTagInputInFieldBindingAndAsyncQueryReopen(test *testing.T) {
	tags := ui.NewSignalFunc([]string{"ada"}, slices.Equal[[]string])
	suggestions := ui.NewSignalFunc([]string(nil), slices.Equal[[]string])
	query := ui.NewSignal("")
	var state *kit.FieldState
	tester := ui.NewTesterWith(func() {
		state = kit.NewField(query, func(_ string) string {
			if len(tags.Get()) < 2 {
				return "Need at least two tags"
			}
			return ""
		})
		ui.Column().Style(style.Padding(16), style.Gap(12)).Children(func() {
			kit.Button("Before", kit.ButtonOptions{})
			kit.Form(func() {
				kit.Field("Tags", kit.FieldOptions{State: state, Style: []style.Attr{style.Width(300)}}, func() {
					kit.TagInput(tags, suggestions, kit.InputOptions{Placeholder: "Add"}).Query(query)
				})
			})
		})
	}, 360, 280, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)

	state.Touch()
	tester.Frame()

	// Chip remove button must not be focusable or steal Field binding from editor.
	if rm, ok := tester.AccessByRole(ui.RoleButton, "Remove ada"); !ok || rm.Focusable || rm.Invalid {
		test.Fatalf("chip remove button must be non-focusable and not Field-bound: %+v ok=%v", rm, ok)
	}
	if ed, ok := tester.AccessByRole(ui.RoleComboBox, "Tags"); !ok || !ed.Invalid || len(ed.ErrorMessage) == 0 {
		test.Fatalf("Field did not bind label/invalid/error to TagInput editor: %+v ok=%v", ed, ok)
	}

	// Tab from Before must land directly on Tags editor, skipping chip remove buttons.
	if err := tester.Focus("Before"); err != nil {
		test.Fatal(err)
	}
	tester.Key(0, ui.KeyTab)
	if ed, ok := tester.AccessByRole(ui.RoleComboBox, "Tags"); !ok || !ed.Focused {
		test.Fatalf("Tab did not land directly on Tags editor: %+v ok=%v", ed, ok)
	}

	// Typing while suggestions are empty keeps open=true; async results open popup & Expanded=true.
	tester.Type("g")
	tester.Advance(time.Second)
	if query.Peek() != "g" {
		test.Fatalf("Query signal=%q, want g", query.Peek())
	}
	if ed, ok := tester.AccessByRole(ui.RoleComboBox, "Tags"); !ok || ed.Expanded {
		test.Fatal("empty suggestions reported as expanded")
	}
	if _, open := tester.AccessByRole(ui.RoleList, ""); open {
		test.Fatal("empty async suggestions should not show popup yet")
	}

	suggestions.Set([]string{"ada", "Ada", "go", "golang"})
	tester.Advance(time.Second)
	if _, open := tester.AccessByRole(ui.RoleList, ""); !open || !tester.HasExactText("golang") {
		test.Fatalf("async suggestions arrival did not open TagInput popup; texts=%v", tester.Texts())
	}
	if ed, ok := tester.AccessByRole(ui.RoleComboBox, "Tags"); !ok || !ed.Expanded {
		test.Fatalf("TagInput Query did not reflect Expanded=true: %+v ok=%v", ed, ok)
	}
	tester.Key(0, ui.KeyEnter)
	if !slices.Equal(tags.Peek(), []string{"ada", "Ada"}) {
		test.Fatalf("expected first suggestion with distinct case, got %v", tags.Peek())
	}
}

func TestPickerAnimationsAndReduceMotion(test *testing.T) {
	for _, reduceMotion := range []bool{false, true} {
		fruit := ui.NewSignal("")
		multi := ui.NewSignalFunc([]string{"A"}, slices.Equal[[]string])
		tags := ui.NewSignalFunc([]string(nil), slices.Equal[[]string])
		tester := ui.NewTesterWith(func() {
			ui.Column().Style(style.Padding(16), style.Gap(12)).Children(func() {
				kit.Select(fruit, []string{"Apple", "Banana"}, kit.SelectOptions{Label: "Fruit", Placeholder: "Pick"})
				kit.MultiSelect(multi, []string{"A", "B"}, kit.SelectOptions{Label: "Tags", Placeholder: "Add"})
				kit.TagInput(tags, []string{"Alex", "Lea"}, kit.InputOptions{Label: "People", Style: []style.Attr{style.Width(260)}})
			})
		}, 340, 280, ui.TesterOptions{ReduceMotion: reduceMotion})
		checkRetained(test, tester)

		// 1. Opening Select triggers Enter scale/slide in normal mode; spatial pose settles at frame 0 under ReduceMotion.
		if err := tester.Click("Fruit"); err != nil {
			test.Fatal(err)
		}
		if !reduceMotion && !tester.Animating() {
			test.Fatal("expected Select panel animation")
		}
		initialList, ok := tester.AccessByRole(ui.RoleList, "")
		if !ok {
			test.Fatal("missing Select listbox")
		}
		tester.Advance(time.Second)
		if tester.Animating() {
			test.Fatalf("reduceMotion=%v: Select enter animation did not settle", reduceMotion)
		}
		settledList, _ := tester.AccessByRole(ui.RoleList, "")
		if reduceMotion && initialList.Bounds != settledList.Bounds {
			test.Fatalf("ReduceMotion panel moved/scaled (%v -> %v)", initialList.Bounds, settledList.Bounds)
		}
		if !reduceMotion && initialList.Bounds == settledList.Bounds {
			test.Fatalf("expected Select Enter pose change (%v)", settledList.Bounds)
		}
		tester.Key(0, ui.KeyEscape)
		tester.Advance(time.Second)

		// 2. Adding a TagInput chip scales in under normal motion, zero spatial scale under ReduceMotion.
		tags.Set([]string{"Alex"})
		tester.Frame()
		if !reduceMotion && !tester.Animating() {
			test.Fatal("expected TagInput chip enter animation")
		}
		initialChip, _ := tester.Find("Alex")
		tester.Advance(time.Second)
		settledChip, _ := tester.Find("Alex")
		if reduceMotion && initialChip != settledChip {
			test.Fatalf("ReduceMotion chip moved/scaled (%v -> %v)", initialChip, settledChip)
		}
		if !reduceMotion && initialChip == settledChip {
			test.Fatalf("expected TagInput chip Enter scale change (%v)", settledChip)
		}

		// 3. Removing a MultiSelect chip runs exit animation and settles cleanly.
		if err := tester.Click("Remove A"); err != nil {
			test.Fatal(err)
		}
		tester.Advance(time.Second)
		if tester.Animating() {
			test.Fatalf("reduceMotion=%v: chip removal animation did not settle", reduceMotion)
		}
	}
}

func TestSelectOnChangeFiresOnlyOnUserSelection(test *testing.T) {
	role := ui.NewSignal("viewer")
	var changes []string
	tester := ui.NewTesterWith(func() {
		ui.Box().Style(style.Padding(16)).Children(func() {
			kit.Select(role, []string{"viewer", "editor", "admin"}, kit.SelectOptions{
				Label: "Role",
				OnChange: func(next string) {
					changes = append(changes, next)
				},
			})
		})
	}, 320, 260, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)
	tester.Frame()

	// Programmatic signal updates must not trigger OnChange.
	role.Set("editor")
	tester.Frame()
	if len(changes) != 0 {
		test.Fatalf("programmatic Set triggered OnChange: %v", changes)
	}

	// Selecting a different option via UI fires OnChange once with the new value.
	if err := tester.Click("Role"); err != nil {
		test.Fatal(err)
	}
	tester.Frame()
	if err := tester.Click("admin"); err != nil {
		test.Fatal(err)
	}
	tester.Frame()
	if !slices.Equal(changes, []string{"admin"}) || role.Peek() != "admin" {
		test.Fatalf("expected OnChange([admin]) and role=admin, got changes=%v role=%q", changes, role.Peek())
	}

	// Re-selecting the already chosen option does not fire OnChange.
	if err := tester.Click("Role"); err != nil {
		test.Fatal(err)
	}
	tester.Frame()
	if err := tester.Click("admin"); err != nil {
		test.Fatal(err)
	}
	tester.Frame()
	if len(changes) != 1 {
		test.Fatalf("re-selecting current option fired OnChange: %v", changes)
	}
}

func TestChipRemoveHitSlop(test *testing.T) {
	picked := ui.NewSignalFunc([]string{"go", "rust"}, nil)
	tags := ui.NewSignalFunc([]string{"alpha", "beta"}, nil)
	tester := ui.NewTesterWith(func() {
		ui.Column().Style(style.Width(320), style.Padding(16), style.Gap(12)).Children(func() {
			kit.MultiSelect(picked, []string{"go", "rust", "zig"}, kit.SelectOptions{Label: "Langs"})
			kit.TagInput(tags, []string(nil), kit.InputOptions{Label: "Tags"})
		})
	}, 360, 200, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)
	tester.Frame()

	rmMulti, ok := tester.Find("Remove go")
	if !ok {
		test.Fatal("missing Remove go button")
	}
	tester.ClickAt(ui.Point{X: rmMulti.Center().X, Y: rmMulti.Y - 2})
	tester.Frame()
	if !slices.Equal(picked.Peek(), []string{"rust"}) {
		test.Fatalf("expected HitSlop on MultiSelect remove to remove go, got %v", picked.Peek())
	}

	rmTag, ok := tester.Find("Remove alpha")
	if !ok {
		test.Fatal("missing Remove alpha button")
	}
	tester.ClickAt(ui.Point{X: rmTag.Center().X, Y: rmTag.Y - 2})
	tester.Frame()
	if !slices.Equal(tags.Peek(), []string{"beta"}) {
		test.Fatalf("expected HitSlop on TagInput remove to remove alpha, got %v", tags.Peek())
	}
}

func TestListboxRevealsKeyboardFocus(t *testing.T) {
	values := []string{"Apple", "Banana", "Cherry", "Date", "Fig", "Grape", "Kiwi", "Pear"}
	model := selection.New[string](selection.Options{Mode: selection.Single})
	tt := ui.NewTesterWith(func() {
		kit.Listbox(model, values, "Fruit").Style(style.Height(130))
		ui.Current().After(0, func() { model.Sync(values) })
	}, 320, 360, ui.TesterOptions{})
	checkRetained(t, tt)
	tt.Frame()
	if err := tt.Click("Apple"); err != nil {
		t.Fatal(err)
	}
	first, ok := tt.AccessByRole(ui.RoleListItem, "Apple")
	if !ok || first.Bounds.H <= 0 {
		t.Fatalf("first option bounds %v", first.Bounds)
	}
	tt.Key(0, ui.KeyEnd)
	tt.Advance(time.Second)
	list, ok := tt.AccessByRole(ui.RoleList, "Fruit")
	if !ok || list.Bounds.H != 130 {
		t.Fatalf("list bounds %v", list.Bounds)
	}
	last, ok := tt.AccessByRole(ui.RoleListItem, "Pear")
	if !ok || last.Bounds.H != first.Bounds.H || last.Bounds.Y < list.Bounds.Y || last.Bounds.Y+last.Bounds.H > list.Bounds.Y+list.Bounds.H {
		t.Fatalf("last option %v outside list %v", last.Bounds, list.Bounds)
	}
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(model.SelectedInOrder(), []string{"Pear"}) {
		t.Fatalf("selection %v", model.SelectedInOrder())
	}
}

func TestListboxUsesCallerSelection(t *testing.T) {
	model := selection.New[string](selection.Options{Mode: selection.Single})
	values := []string{"Apple", "Banana", "Cherry"}
	syncItems := func() { model.SyncDisabled(values, func(_ int, v string) bool { return v == "Banana" }) }
	tt := ui.NewTesterWith(func() {
		kit.Listbox(model, values, "Fruit")
		ui.Current().After(0, syncItems)
	}, 320, 240, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tt)
	tt.Frame()
	if err := tt.Click("Apple"); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(model.SelectedInOrder(), []string{"Apple"}) {
		t.Fatal("click did not select Apple")
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(model.SelectedInOrder(), []string{"Cherry"}) {
		t.Fatalf("selection %v", model.SelectedInOrder())
	}
	if err := tt.Click("Banana"); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(model.SelectedInOrder(), []string{"Cherry"}) {
		t.Fatal("disabled item changed selection")
	}
}

func TestAutocompleteRanksPrefixAndSkipsExactMatch(t *testing.T) {
	value := ui.NewSignal("")
	tt := ui.NewTesterWith(func() {
		kit.Autocomplete(value, []string{"Potato", "Ta", "Taipei", "Tainan"}, kit.InputOptions{Label: "City"})
	}, 320, 260, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tt)
	if err := tt.Focus("City"); err != nil {
		t.Fatal(err)
	}
	tt.Type("ta")
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if value.Peek() != "Tainan" || !tt.Focused("City") {
		t.Fatalf("committed %q", value.Peek())
	}
}

func TestComboboxOpensAtSelectionAndRestoresOnBlur(t *testing.T) {
	value := ui.NewSignal("Tainan")
	tt := ui.NewTesterWith(func() {
		ui.Column().Children(func() {
			kit.Combobox(value, []string{"Taipei", "Tainan", "Tokyo"}, kit.InputOptions{Label: "City"})
			kit.Button("Next", kit.ButtonOptions{})
		})
	}, 340, 320, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tt)
	if err := tt.Focus("City"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if value.Peek() != "Tokyo" {
		t.Fatalf("selection %q", value.Peek())
	}
	if err := tt.Click("City"); err != nil {
		t.Fatal(err)
	}
	tt.Type("Tai")
	tt.Key(0, ui.KeyEscape)
	if info, _ := tt.AccessByRole(ui.RoleComboBox, "City"); info.Value != "Tai" || info.Expanded {
		t.Fatalf("dismissed draft %q expanded %v", info.Value, info.Expanded)
	}
	if err := tt.Focus("Next"); err != nil {
		t.Fatal(err)
	}
	if info, _ := tt.AccessByRole(ui.RoleComboBox, "City"); info.Value != "Tokyo" || info.Expanded {
		t.Fatalf("blurred value %q expanded %v", info.Value, info.Expanded)
	}
}

func TestComboboxClearAndToggleKeepEditorFocus(t *testing.T) {
	value := ui.NewSignal("Taipei")
	tt := ui.NewTesterWith(func() {
		kit.Combobox(value, []string{"Taipei", "Tainan"}, kit.InputOptions{Label: "City"})
	}, 320, 260, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tt)
	for _, action := range []string{"Clear", "Toggle options", "Toggle options"} {
		wasOpen := tt.HasExactText("Tainan")
		if err := tt.Click(action); err != nil {
			t.Fatal(err)
		}
		if value.Peek() != "" || !tt.Focused("City") || tt.HasExactText("Tainan") == wasOpen {
			t.Fatalf("%s value %q focus %v texts %v", action, value.Peek(), tt.Focused("City"), tt.Texts())
		}
	}
}

func TestListboxSelectionSemantics(t *testing.T) {
	items := []string{"Apple", "Banana", "Cherry"}
	disabled := func(_ int, v string) bool { return v == "Banana" }
	model := selection.New[string](selection.Options{Mode: selection.Multiple})
	model.SyncDisabled(items, disabled)
	tt := ui.NewTester(func() {
		kit.Listbox(model, items, "Fruit", kit.ListboxOptions{Multiselectable: true, ItemDisabled: disabled})
	}, 300, 220)
	checkRetained(t, tt)
	if list, ok := tt.AccessByRole(ui.RoleList, "Fruit"); !ok || !list.Multiselectable {
		t.Fatal("list lacks multi-selection semantics")
	}
	if item, ok := tt.AccessByRole(ui.RoleListItem, "Banana"); !ok || !item.Disabled {
		t.Fatal("disabled option announced as enabled")
	}
	if err := tt.Click("Apple"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	if model.Set().PeekLen() != 2 || model.Set().PeekHas("Banana") {
		t.Fatal("select-all included a disabled option")
	}
}
