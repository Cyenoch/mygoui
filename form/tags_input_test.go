package form

import (
	"slices"
	"testing"

	"github.com/Cyenoch/mygoui/locale"
	"github.com/egoist/mygo/ui"
)

func tagsTester(t *testing.T, tags *ui.Signal[[]string], o TagsInputOptions) *ui.Tester {
	t.Helper()
	o.Label = "Tags"
	return formTextTester(t, func() { TagsInput(tags, o) })
}

func TestTagsInputCommitsOnEnterAndComma(t *testing.T) {
	tags := ui.NewSignalFunc([]string(nil), slices.Equal)
	changes := 0
	tester := tagsTester(t, tags, TagsInputOptions{OnChange: func() { changes++ }})
	formTextClick(t, tester, "Tags")
	tester.Type("go")
	tester.Key(0, ui.KeyEnter)
	tester.Type(" ui ,nat")
	if want, got := []string{"go", "ui"}, tags.Peek(); !slices.Equal(got, want) || changes != 2 {
		t.Fatalf("tags = %q after %d changes, want %q after 2", got, changes, want)
	}
	tester.Type("ive")
	tester.Key(0, ui.KeyEnter)
	if want, got := []string{"go", "ui", "native"}, tags.Peek(); !slices.Equal(got, want) {
		t.Fatalf("tags = %q, want %q: the text after a comma stays in the editor", got, want)
	}
	if _, ok := tester.AccessByRole(ui.RoleButton, locale.M().Remove+" native"); !ok {
		t.Fatal("a token has no named remove button")
	}
}

func TestTagsInputBackspaceRemovesLastOnlyWhenEmpty(t *testing.T) {
	tags := ui.NewSignalFunc([]string{"a", "b"}, slices.Equal)
	tester := tagsTester(t, tags, TagsInputOptions{})
	formTextClick(t, tester, "Tags")
	tester.Type("x")
	tester.Key(0, ui.KeyBackspace)
	if got := tags.Peek(); len(got) != 2 {
		t.Fatalf("Backspace over typed text removed a tag: %q", got)
	}
	tester.Key(0, ui.KeyBackspace)
	if want, got := []string{"a"}, tags.Peek(); !slices.Equal(got, want) {
		t.Fatalf("tags = %q, want %q", got, want)
	}
}

func TestTagsInputRemoveButtonRemovesItsToken(t *testing.T) {
	tags := ui.NewSignalFunc([]string{"a", "b", "c"}, slices.Equal)
	changes := 0
	tester := tagsTester(t, tags, TagsInputOptions{OnChange: func() { changes++ }})
	formTextClick(t, tester, locale.M().Remove+" b")
	if want, got := []string{"a", "c"}, tags.Peek(); !slices.Equal(got, want) || changes != 1 {
		t.Fatalf("tags = %q after %d changes, want %q after 1", got, changes, want)
	}
}

func TestTagsInputKeepsAndFlagsARefusedDraft(t *testing.T) {
	tags := ui.NewSignalFunc([]string{"a"}, slices.Equal)
	tester := tagsTester(t, tags, TagsInputOptions{})
	formTextClick(t, tester, "Tags")
	tester.Type("a")
	tester.Key(0, ui.KeyEnter)
	if info, _ := tester.AccessByRole(ui.RoleTextField, "Tags"); info.Value != "a" || len(tags.Peek()) != 1 {
		t.Fatalf("a duplicate left draft %q and tags %q, want the draft kept", info.Value, tags.Peek())
	}
	tester.Type("b")
	tester.Key(0, ui.KeyEnter)
	if want, got := []string{"a", "ab"}, tags.Peek(); !slices.Equal(got, want) {
		t.Fatalf("tags = %q, want %q after the draft changed", got, want)
	}
	// A comma refuses a duplicate the same way.
	tester.Type("a,")
	if info, _ := tester.AccessByRole(ui.RoleTextField, "Tags"); info.Value != "a" || len(tags.Peek()) != 2 {
		t.Fatalf("a comma after a duplicate left draft %q and tags %q", info.Value, tags.Peek())
	}
}

func TestTagsInputStopsAtMax(t *testing.T) {
	tags := ui.NewSignalFunc([]string{"a", "b"}, slices.Equal)
	tester := tagsTester(t, tags, TagsInputOptions{Max: 2})
	formTextClick(t, tester, "Tags")
	tester.Type("c")
	tester.Key(0, ui.KeyEnter)
	if got := tags.Peek(); len(got) != 2 {
		t.Fatalf("tags = %q, want no tag past Max", got)
	}
	tester.Key(0, ui.KeyBackspace)
	if want, got := []string{"a"}, tags.Peek(); !slices.Equal(got, want) {
		t.Fatalf("Backspace at Max left %q, want %q", got, want)
	}
	tester.Type("c")
	tester.Key(0, ui.KeyEnter)
	if want, got := []string{"a", "c"}, tags.Peek(); !slices.Equal(got, want) {
		t.Fatalf("tags = %q, want %q once there is room", got, want)
	}
}

func TestTagsInputCommitsDraftWhenFocusLeaves(t *testing.T) {
	for _, keep := range []bool{false, true} {
		tags := ui.NewSignalFunc([]string(nil), slices.Equal)
		tester := formTextTester(t, func() {
			Input(ui.NewSignal(""), InputOptions{Label: "Other"})
			TagsInput(tags, TagsInputOptions{Label: "Tags", KeepDraftOnBlur: keep})
		})
		formTextClick(t, tester, "Tags")
		tester.Type("draft")
		formTextClick(t, tester, "Other")
		tester.Frame()
		if got := len(tags.Peek()) == 1; got == keep {
			t.Fatalf("KeepDraftOnBlur=%v left tags %q", keep, tags.Peek())
		}
	}
}

func TestTagsInputPasteSplitsAtCommasTabsAndLines(t *testing.T) {
	tags := ui.NewSignalFunc([]string(nil), slices.Equal)
	tester := tagsTester(t, tags, TagsInputOptions{})
	formTextClick(t, tester, "Tags")
	tester.SetClipboard("alpha\nbeta, gamma\tdelta")
	tester.Key(ui.Cmd, ui.KeyV)
	tester.Frame()
	if want, got := []string{"alpha", "beta", "gamma", "delta"}, tags.Peek(); !slices.Equal(got, want) {
		t.Fatalf("tags = %q, want %q", got, want)
	}
	tester.SetClipboard("plain")
	tester.Key(ui.Cmd, ui.KeyV)
	if got := tags.Peek(); len(got) != 4 {
		t.Fatalf("a paste without separators committed a tag: %q", got)
	}
}

func TestTagsInputKeyboardWalksTheTokens(t *testing.T) {
	tags := ui.NewSignalFunc([]string{"a", "b", "c"}, slices.Equal)
	tester := tagsTester(t, tags, TagsInputOptions{})
	formTextClick(t, tester, "Tags")
	tester.Key(0, ui.KeyLeft)
	tester.Key(0, ui.KeyLeft)
	tester.Key(0, ui.KeyBackspace)
	if want, got := []string{"a", "c"}, tags.Peek(); !slices.Equal(got, want) {
		t.Fatalf("Backspace on the middle token left %q, want %q", got, want)
	}
	tester.Key(0, ui.KeyRight)
	tester.Key(0, ui.KeyRight)
	tester.Type("z")
	tester.Key(0, ui.KeyEnter)
	if want, got := []string{"a", "c", "z"}, tags.Peek(); !slices.Equal(got, want) {
		t.Fatalf("typing after walking out gave %q, want %q: the focus did not return to the editor", got, want)
	}
	tester.Key(0, ui.KeyLeft)
	tester.Key(0, ui.KeyDelete)
	tester.Key(0, ui.KeyRight)
	tester.Type("y")
	tester.Key(0, ui.KeyEnter)
	if want, got := []string{"a", "c", "y"}, tags.Peek(); !slices.Equal(got, want) {
		t.Fatalf("Delete on the last token then typing gave %q, want %q", got, want)
	}
}

func TestTagsInputDeleteWalksDuplicateTokens(t *testing.T) {
	tags := ui.NewSignalFunc([]string{"a", "a", "b"}, slices.Equal)
	tester := tagsTester(t, tags, TagsInputOptions{AllowDuplicates: true})
	formTextClick(t, tester, "Tags")
	tester.Key(0, ui.KeyLeft)
	tester.Key(0, ui.KeyLeft)
	tester.Key(0, ui.KeyLeft)
	tester.Key(0, ui.KeyDelete)
	if want, got := []string{"a", "b"}, tags.Peek(); !slices.Equal(got, want) {
		t.Fatalf("Delete on the first duplicate left %q, want %q", got, want)
	}
}

func TestTagsInputRefusedPiecesStayInTheEditor(t *testing.T) {
	tags := ui.NewSignalFunc([]string{"dup"}, slices.Equal)
	tester := tagsTester(t, tags, TagsInputOptions{})
	formTextClick(t, tester, "Tags")
	tester.SetClipboard("dup, b")
	tester.Key(ui.Cmd, ui.KeyV)
	tester.Frame()
	if info, _ := tester.AccessByRole(ui.RoleTextField, "Tags"); !slices.Equal(tags.Peek(), []string{"dup", "b"}) || info.Value != "dup" {
		t.Fatalf("paste left tags %q and draft %q, want the refused dup kept in the editor", tags.Peek(), info.Value)
	}
}

func TestTagsInputTagsAreItemsOfASet(t *testing.T) {
	tags := ui.NewSignalFunc([]string{"go", "ui"}, slices.Equal)
	tt := formTextTester(t, func() {
		TagsInput(tags, TagsInputOptions{Label: "Tags"})
	})
	info, ok := tt.AccessByRole(ui.RoleListItem, "ui")
	if !ok || info.PosInSet != 2 || info.SetSize != 2 {
		t.Fatalf("tag ui: found %v, %d of %d", ok, info.PosInSet, info.SetSize)
	}
}
