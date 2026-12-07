package form

import (
	"testing"

	"github.com/Cyenoch/mygoui/list"
	"github.com/Cyenoch/mygoui/theme"
	"github.com/egoist/mygo/ui"
)

// The radio group is one Tab stop that enters at the chosen radio; Home, End
// and the arrows choose, and the arrows wrap.
func TestRadioGroupTabEntersAtChoiceAndKeysChoose(t *testing.T) {
	choice := ui.NewSignal("pro")
	state := &RadioGroupState[string]{Selected: choice}
	tt := formTextTester(t, func() {
		before := ui.NewSignal("")
		Input(before, InputOptions{Label: "Before"})
		RadioGroup(RadioGroupOptions{Label: "Plan"}, func() {
			Radio(RadioOptions[string]{State: state, Value: "free", Label: "Free"})
			Radio(RadioOptions[string]{State: state, Value: "pro", Label: "Pro"})
			Radio(RadioOptions[string]{State: state, Value: "team", Label: "Team"})
		})
	})
	formTextClick(t, tt, "Before")
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Pro") {
		t.Fatal("Tab did not enter the group at the chosen radio")
	}
	tt.Key(0, ui.KeyEnd)
	if got := choice.Peek(); got != "team" || !tt.Focused("Team") {
		t.Fatalf("End chose %q", got)
	}
	tt.Key(0, ui.KeyHome)
	if got := choice.Peek(); got != "free" {
		t.Fatalf("Home chose %q", got)
	}
	tt.Key(0, ui.KeyUp)
	if got := choice.Peek(); got != "team" {
		t.Fatalf("Up from the first radio chose %q, want the last", got)
	}
	tt.Key(0, ui.KeyTab)
	if tt.Focused("Team") {
		t.Fatal("Tab stayed inside the group")
	}
}

// A closed single select opens on Down at the first option and on Up at the
// last, and a letter chooses without opening it.
func TestSelectClosedKeysOpenAtEndsAndLettersChoose(t *testing.T) {
	state := &SelectState{}
	items := []list.ListBoxItem{{Key: "a", Label: "Alpha"}, {Key: "b", Label: "Beta"}, {Key: "c", Label: "Charlie"}}
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		before := ui.NewSignal("")
		Input(before, InputOptions{Label: "Before"})
		Select(SelectOptions{Label: "Fruit", Placeholder: "Pick", Items: items, State: state})
	}, 360, 480)
	formTextClick(t, tt, "Before")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyB)
	if state.List.SelectedKey() != "b" || state.Open() {
		t.Fatalf("B chose %q, open %v", state.List.SelectedKey(), state.Open())
	}
	tt.Key(0, ui.KeyUp)
	tt.Frame()
	if !state.Open() || state.List.HighlightKey() != "c" {
		t.Fatalf("Up: open %v, highlight %q, want the last option", state.Open(), state.List.HighlightKey())
	}
}

// Enter on a resting hotkey recorder starts recording, as a click does.
func TestHotkeyInputEnterStartsRecording(t *testing.T) {
	value := ui.NewSignal(Hotkey{Mods: ui.Alt, Key: ui.KeyP})
	changes := 0
	tt := hotkeyTester(value, &changes)
	formTextClick(t, tt, "Shortcut")
	tt.Key(0, ui.KeyEscape)
	tt.Key(0, ui.KeyEnter)
	tt.Key(ui.Ctrl, ui.KeyJ)
	if want, got := (Hotkey{Mods: ui.Ctrl, Key: ui.KeyJ}), value.Peek(); got != want || changes != 1 {
		t.Fatalf("recorded %+v with %d changes, want %+v", got, changes, want)
	}
}
