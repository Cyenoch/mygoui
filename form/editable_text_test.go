package form

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func editableTester(name *ui.Signal[string], changes *int) *ui.Tester {
	other := ui.NewSignal("")
	return ui.NewTester(func() {
		ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
			EditableText(name, EditableTextOptions{
				AriaLabel: "Name",
				OnChange:  func() { *changes++ },
			})
			Input(other, InputOptions{AriaLabel: "Other"})
		})
	}, 360, 200)
}

func TestEditableTextCommitsOnEnter(t *testing.T) {
	name := ui.NewSignal("Draft")
	changes := 0
	tt := editableTester(name, &changes)
	if err := tt.Click("Name"); err != nil {
		t.Fatal(err)
	}
	tt.Type(" two")
	if got := name.Peek(); got != "Draft" {
		t.Fatalf("typing wrote %q before the commit", got)
	}
	tt.Key(0, ui.KeyEnter)
	if got := name.Peek(); got != "Draft two" || changes != 1 {
		t.Fatalf("Enter left %q with %d changes, want \"Draft two\" and 1", got, changes)
	}
	// The text is shown again and keeps the focus, so F2 edits it anew.
	tt.Key(0, ui.KeyF2)
	tt.Type("!")
	tt.Key(0, ui.KeyEnter)
	if got := name.Peek(); got != "Draft two!" {
		t.Fatalf("F2 edit left %q, want \"Draft two!\"", got)
	}
}

func TestEditableTextCommitsOnBlur(t *testing.T) {
	name := ui.NewSignal("Draft")
	changes := 0
	tt := editableTester(name, &changes)
	if err := tt.Click("Name"); err != nil {
		t.Fatal(err)
	}
	tt.Type("ed")
	if err := tt.Click("Other"); err != nil {
		t.Fatal(err)
	}
	if got := name.Peek(); got != "Drafted" || changes != 1 {
		t.Fatalf("blur left %q with %d changes, want \"Drafted\" and 1", got, changes)
	}
}

func TestEditableTextEscapeCancels(t *testing.T) {
	name := ui.NewSignal("Draft")
	changes := 0
	tt := editableTester(name, &changes)
	if err := tt.Click("Name"); err != nil {
		t.Fatal(err)
	}
	tt.Type(" discarded")
	tt.Key(0, ui.KeyEscape)
	if got := name.Peek(); got != "Draft" || changes != 0 {
		t.Fatalf("Escape left %q with %d changes, want the value unchanged", got, changes)
	}
	if !tt.HasText("Draft") {
		t.Fatal("the text is not shown again after Escape")
	}
}
