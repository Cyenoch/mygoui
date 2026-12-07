package form_test

import (
	"testing"
	"time"

	"github.com/Cyenoch/mygoui/form"
	"github.com/Cyenoch/mygoui/list"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func comboItems() []list.ListBoxItem {
	return []list.ListBoxItem{{Key: "a", Label: "Alpha"}, {Key: "b", Label: "Beta"}}
}

func TestComboBoxPointerChoosesOnce(t *testing.T) {
	var state form.ComboBoxState
	state.SetOpen(true)
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		form.ComboBox(form.ComboBoxOptions{
			Label: "Letters", Items: comboItems(), State: &state,
			Selection: list.SelectionMultiple,
		})
	}, 360, 420)
	if err := tt.Click("Alpha"); err != nil {
		t.Fatal(err)
	}
	keys := state.SelectedKeys()
	if len(keys) != 1 || keys[0] != "a" {
		t.Fatalf("multiple ComboBox pointer selection = %v, want one key", keys)
	}
}

func TestAutocompletePointerChoosesOnce(t *testing.T) {
	var state form.AutocompleteState
	state.SetOpen(true)
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		form.Autocomplete(form.AutocompleteOptions{
			Label: "Letters", Items: comboItems(), State: &state,
			Selection: list.SelectionMultiple,
		})
	}, 360, 480)
	if err := tt.Click("Alpha"); err != nil {
		t.Fatal(err)
	}
	keys := state.SelectedKeys()
	if len(keys) != 1 || keys[0] != "a" {
		t.Fatalf("multiple Autocomplete pointer selection = %v, want one key", keys)
	}
}

func TestComboBoxEscapeClosesAndStaysClosed(t *testing.T) {
	state := form.ComboBoxState{}
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			form.ComboBox(form.ComboBoxOptions{
				Label: "Letters", Items: comboItems(), State: &state,
			})
		})
	}, 360, 480)

	// The label focuses the editor, which opens the popup while focused.
	if err := tt.Click("Letters"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !state.Open() {
		t.Fatal("label click did not focus the editor")
	}
	tt.Type("Al")
	if state.Text() != "Al" {
		t.Fatalf("typing after label click committed %q", state.Text())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if state.Open() {
		t.Fatal("Escape reopened the popup it closed")
	}
	// The editor keeps the focus; typing opens the popup again.
	tt.Type("p")
	if state.Text() != "Alp" || !state.Open() {
		t.Fatalf("after Escape: text %q, open %v", state.Text(), state.Open())
	}
}

func TestComboBoxKeyboardChoosesAndKeepsFocus(t *testing.T) {
	var state form.ComboBoxState
	var changed []string
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			form.ComboBox(form.ComboBoxOptions{
				Label: "Letters", Items: comboItems(), State: &state,
				OnChange: func(keys []string) { changed = keys },
			})
		})
	}, 360, 480)
	if err := tt.Click("Letters"); err != nil {
		t.Fatal(err)
	}
	tt.Type("Be")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if state.Text() != "Beta" || state.Open() || !state.Input.Focused() || len(changed) != 1 || changed[0] != "b" {
		t.Fatalf("keyboard choice: text %q open %v focused %v callback %v", state.Text(), state.Open(), state.Input.Focused(), changed)
	}
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if !state.Open() || !tt.HasText("Alpha") || !tt.HasText("Beta") {
		t.Fatalf("reopened choices: open %v text %q", state.Open(), tt.Texts())
	}
}

func TestComboBoxSelectionCallbackCanEditText(t *testing.T) {
	var state form.ComboBoxState
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		form.ComboBox(form.ComboBoxOptions{
			Label: "Letters", Items: comboItems(), State: &state,
			OnChange: func([]string) { state.SetText("custom") },
		})
	}, 360, 480)
	if err := tt.Click("Letters"); err != nil {
		t.Fatal(err)
	}
	tt.Type("Al")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if state.Text() != "custom" {
		t.Fatalf("text after callback = %q", state.Text())
	}
}

func TestEditablePopupKeyboardFiltersGroupedOptions(t *testing.T) {
	for _, kind := range []string{"autocomplete", "combobox"} {
		t.Run(kind, func(t *testing.T) {
			var autocomplete form.AutocompleteState
			var combo form.ComboBoxState
			var changed []string
			items := []list.ListBoxItem{
				{Key: "a", Label: "Alpha"},
				{Key: "disabled", Label: "Bee", Disabled: true},
			}
			sections := []list.ListBoxSection{{
				Label: "Group",
				Items: []list.ListBoxItem{{Key: "b", Label: "Beta"}, {Key: "c", Label: "Bravo"}},
			}}
			tt := ui.NewTester(func() {
				theme.ApplyMode(false)
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
					onChange := func(keys []string) { changed = keys }
					if kind == "autocomplete" {
						form.Autocomplete(form.AutocompleteOptions{
							Label: "Fruit", State: &autocomplete, Items: items, Sections: sections, OnChange: onChange,
						})
					} else {
						form.ComboBox(form.ComboBoxOptions{
							Label: "Fruit", State: &combo, Items: items, Sections: sections, OnChange: onChange,
						})
					}
				})
			}, 360, 480)
			if err := tt.Click("Fruit"); err != nil {
				t.Fatal(err)
			}
			tt.Type("b")
			tt.Key(0, ui.KeyDown)
			tt.Key(0, ui.KeyEnter)
			if len(changed) != 1 || changed[0] != "c" {
				t.Fatalf("filtered keyboard selection = %v, want Bravo", changed)
			}
		})
	}
}

func TestComboboxesOutsideClickClosesAndStaysClosed(t *testing.T) {
	for _, kind := range []string{"combobox", "autocomplete"} {
		t.Run(kind, func(t *testing.T) {
			combo := form.ComboBoxState{}
			auto := form.AutocompleteState{}
			open := func() bool { return combo.Open() || auto.Open() }
			tt := ui.NewTester(func() {
				theme.Apply()
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
					if kind == "combobox" {
						form.ComboBox(form.ComboBoxOptions{Label: "Letters", Items: comboItems(), State: &combo})
					} else {
						form.Autocomplete(form.AutocompleteOptions{Label: "Letters", Items: comboItems(), State: &auto})
					}
				})
			}, 360, 420)
			if err := tt.Click("Letters"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if !open() {
				t.Fatal("focusing the field did not open the list")
			}
			tt.ClickAt(ui.Point{X: 340, Y: 400})
			for range 5 {
				tt.Advance(100 * time.Millisecond)
				tt.Frame()
			}
			if open() {
				t.Fatal("the list reopened after an outside click")
			}
		})
	}
}

func TestComboBoxListFollowsQueryAndNewOptions(t *testing.T) {
	var state form.ComboBoxState
	items := ui.NewSignalFunc(comboItems(), nil)
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			form.ComboBox(form.ComboBoxOptions{Label: "Letters", ItemsFunc: items.Get, State: &state})
		})
	}, 360, 480)
	if err := tt.Click("Letters"); err != nil {
		t.Fatal(err)
	}
	tt.Type("Al")
	if !tt.HasText("Alpha") || tt.HasText("Beta") {
		t.Fatalf("query Al shows %q", tt.Texts())
	}
	tt.Key(0, ui.KeyBackspace)
	tt.Key(0, ui.KeyBackspace)
	tt.Type("Be")
	if !tt.HasText("Beta") || tt.HasText("Alpha") {
		t.Fatalf("query Be shows %q", tt.Texts())
	}
	// A new slice is noticed without a revision, at the same length too.
	items.Set([]list.ListBoxItem{{Key: "a", Label: "Alpha"}, {Key: "b", Label: "Bet"}})
	tt.Frame()
	if !tt.HasText("Bet") || tt.HasText("Beta") {
		t.Fatalf("same-length replacement shows %q", tt.Texts())
	}
	next := append([]list.ListBoxItem(nil), items.Peek()...)
	next = append(next, list.ListBoxItem{Key: "c", Label: "Better"})
	items.Set(next)
	tt.Frame()
	if !tt.HasText("Better") {
		t.Fatalf("appended option missing: %q", tt.Texts())
	}
}

func TestComboBoxFilterRunsOnlyWhenInputsChange(t *testing.T) {
	var state form.ComboBoxState
	items := comboItems()
	calls := 0
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			form.ComboBox(form.ComboBoxOptions{
				Label: "Letters", Items: items, State: &state,
				Filter: func(string, *list.ListBoxItem) bool { calls++; return true },
			})
		})
	}, 360, 480)
	if err := tt.Click("Letters"); err != nil {
		t.Fatal(err)
	}
	tt.Type("a")
	before := calls
	tt.Frame()
	tt.Frame()
	if calls != before {
		t.Fatalf("unchanged frames ran Filter %d more times", calls-before)
	}
	state.BumpRevision()
	tt.Frame()
	if calls == before {
		t.Fatal("a new revision did not run Filter")
	}
}
