package form

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

// Escape discards an unfinished tag and keeps the committed ones.
func TestTagsInputEscapeClearsDraft(t *testing.T) {
	tags := ui.NewSignalFunc([]string{"go"}, slices.Equal)
	tt := formTextTester(t, func() {
		TagsInput(tags, TagsInputOptions{Label: "Tags"})
	})
	formTextClick(t, tt, "Tags")
	tt.Type("dra")
	tt.Key(0, ui.KeyEscape)
	info, _ := tt.AccessByRole(ui.RoleTextField, "Tags")
	if info.Value != "" || len(tags.Peek()) != 1 {
		t.Fatalf("after Escape the draft is %q and tags %v", info.Value, tags.Peek())
	}
}

// Escape leaves editing with the focus on the text, so Enter edits again.
func TestEditableTextEscapeReturnsFocusToText(t *testing.T) {
	name := ui.NewSignal("Draft")
	changes := 0
	tt := editableTester(name, &changes)
	formTextClick(t, tt, "Name")
	tt.Type("x")
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if !tt.Focused("Name") {
		t.Fatal("the focus did not return to the text after Escape")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if info, ok := tt.AccessByRole(ui.RoleTextField, "Name"); !ok || !info.Focused {
		t.Fatal("Enter on the text did not start editing again")
	}
}
