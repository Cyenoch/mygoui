package mygoui_test

import (
	"testing"

	kit "github.com/Cyenoch/mygoui"
	style "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestTextInputEditing(t *testing.T) {
	name := ui.NewSignal("")
	locked := ui.NewSignal(false)
	var submitted string
	tester := ui.NewTesterWith(func() {
		kit.TextInput(name, kit.InputOptions{Label: "Project", Placeholder: "Name", Style: []style.Attr{style.Width(180)}}).
			ReadOnly(locked).OnSubmit(func() { submitted = name.Peek() })
	}, 320, 120, ui.TesterOptions{})
	checkRetained(t, tester)
	if field, ok := tester.AccessByRole(ui.RoleTextField, "Project"); !ok || field.Placeholder != "Name" || field.Bounds.W != 180 {
		t.Fatalf("unexpected field: %+v", field)
	}
	if err := tester.Focus("Project"); err != nil {
		t.Fatal(err)
	}
	tester.Type("東京")
	tester.Key(0, ui.KeyEnter)
	locked.Set(true)
	tester.Frame()
	tester.Type("!")
	if submitted != "東京" || name.Peek() != submitted {
		t.Fatal("submit or read-only editing failed")
	}
}

func TestSearchClearsBeforeEscapeBubbles(t *testing.T) {
	query := ui.NewSignal("")
	locked := ui.NewSignal(false)
	var escaped bool
	tester := ui.NewTesterWith(func() {
		ui.Column().OnKey(func(key ui.KeyEvent) bool {
			escaped = key.Key == ui.KeyEscape
			return escaped
		}).Children(func() {
			kit.SearchInput(query, kit.InputOptions{Label: "Filter"}).ReadOnly(locked)
		})
	}, 320, 120, ui.TesterOptions{})
	checkRetained(t, tester)
	if field, ok := tester.AccessByRole(ui.RoleTextField, "Filter"); !ok || !field.Search {
		t.Fatal("not a search field")
	}
	if err := tester.Focus("Filter"); err != nil {
		t.Fatal(err)
	}
	tester.Type("north")
	tester.Key(0, ui.KeyEscape)
	if escaped || query.Peek() != "" || !tester.Focused("Filter") {
		t.Fatal("first Escape should only clear the search")
	}
	tester.Key(0, ui.KeyEscape)
	if !escaped {
		t.Fatal("empty search swallowed Escape")
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	if query.Peek() != "north" {
		t.Fatal("clear was not undoable")
	}
	locked.Set(true)
	tester.Frame()
	tester.Key(0, ui.KeyEscape)
	if query.Peek() != "north" {
		t.Fatal("cleared a read-only query")
	}
}

func TestPasswordRevealCentersInTallInput(t *testing.T) {
	tester := ui.NewTesterWith(func() {
		kit.PasswordInput(ui.NewSignal(""), kit.PasswordOptions{
			InputOptions: kit.InputOptions{Label: "Password", Style: []style.Attr{style.Height(52)}},
			Reveal:       kit.Override{Style: []style.Attr{style.Size(24)}},
		})
	}, 320, 120, ui.TesterOptions{})
	checkRetained(t, tester)
	field, foundField := tester.Find("Password")
	reveal, foundReveal := tester.Find("Show password")
	if !foundField || !foundReveal || field.H != 52 || reveal.H != 24 || field.Center().Y != reveal.Center().Y {
		t.Fatalf("expected centered reveal button, got field %v and button %v", field, reveal)
	}
}

func TestPasswordRevealKeepsEditor(t *testing.T) {
	value := ui.NewSignal("sample")
	tester := ui.NewTesterWith(func() {
		kit.PasswordInput(value, kit.PasswordOptions{
			InputOptions: kit.InputOptions{Label: "Password"},
			Reveal:       kit.Override{Content: kit.Slot{Render: func() ui.Element { return ui.Text("+") }}},
		})
	}, 320, 120, ui.TesterOptions{})
	checkRetained(t, tester)
	if err := tester.Focus("Password"); err != nil {
		t.Fatal(err)
	}
	tester.SetClipboard("unchanged")
	tester.Key(ui.Cmd, ui.KeyA)
	tester.Key(ui.Cmd, ui.KeyC)
	if tester.Clipboard() != "unchanged" {
		t.Fatal("masked password copied")
	}
	before := tester.Stats().Made
	for step, revealed := range []bool{false, true, false} {
		if step > 0 {
			if err := tester.Click("Show password"); err != nil {
				t.Fatal(err)
			}
		}
		field, found := tester.AccessByRole(ui.RoleTextField, "Password")
		toggle, ok := tester.AccessByRole(ui.RoleToggleButton, "Show password")
		if !found || !ok || toggle.Checked != revealed || field.Password == revealed || !field.Focused || (field.Value == value.Peek()) != revealed {
			t.Fatalf("password visibility or accessibility mismatch, revealed=%v", revealed)
		}
		if tester.Stats().Made != before {
			t.Fatal("reveal remounted the editor")
		}
	}
}

func TestTextAreaKeepsLineBreaks(t *testing.T) {
	value := ui.NewSignal("")
	tester := ui.NewTesterWith(func() {
		kit.TextArea(value, kit.InputOptions{Label: "Notes"}).Lines(1, 4)
	}, 300, 240, ui.TesterOptions{})
	checkRetained(t, tester)
	if err := tester.Focus("Notes"); err != nil {
		t.Fatal(err)
	}
	tester.Type("One")
	tester.Key(0, ui.KeyEnter)
	tester.Type("Two")
	if field, ok := tester.AccessByRole(ui.RoleTextField, "Notes"); !ok || !field.Multiline || value.Peek() != "One\nTwo" {
		t.Fatal("multiline editing failed")
	}
}

func BenchmarkRetainedTextInput(bench *testing.B) {
	value := ui.NewSignal("")
	tester := ui.NewTesterWith(func() {
		kit.TextInput(value, kit.InputOptions{Label: "Name"})
	}, 300, 100, ui.TesterOptions{ReduceMotion: true})
	bench.Cleanup(tester.Close)
	if err := tester.Focus("Name"); err != nil {
		bench.Fatal(err)
	}
	bench.ReportAllocs()
	for bench.Loop() {
		tester.Type("a")
		tester.Key(0, ui.KeyBackspace)
	}
}
