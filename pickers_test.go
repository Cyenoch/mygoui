package mygoui_test

import (
	"slices"
	"testing"

	kit "github.com/Cyenoch/mygoui"
	style "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestSelectKeepsStoredValueAndReturnsFocus(test *testing.T) {
	unit := ui.NewSignal("km")
	labels := map[string]string{"km": "Kilometres", "mi": "Miles"}
	tester := ui.NewTesterWith(func() {
		kit.Select(unit, []string{"km", "mi"}, kit.SelectOptions{
			Label: "Distance", Name: func(value string) string { return labels[value] },
			Trigger: kit.Override{Style: []style.Attr{style.Width(180)}},
			Item: func(value string) kit.Override {
				return kit.Override{Trailing: func() { ui.Text(value) }}
			},
		})
	}, 360, 260, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)
	if err := tester.Focus("Distance"); err != nil {
		test.Fatal(err)
	}
	tester.Key(0, ui.KeySpace)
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
