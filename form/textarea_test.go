package form

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestTextAreaTypesMultipleLines(t *testing.T) {
	value := ui.NewSignal("")
	tester := formTextTester(t, func() {
		TextArea(value, TextAreaOptions{Label: "Notes", MinLines: 2, MaxLines: 5})
	})
	formTextClick(t, tester, "Notes")
	tester.Type("one\ntwo")
	if got := value.Peek(); got != "one\ntwo" {
		t.Fatalf("textarea committed %q", got)
	}
}

func TestTextAreaReadOnlyKeepsValue(t *testing.T) {
	value := ui.NewSignal("kept")
	tester := formTextTester(t, func() {
		TextArea(value, TextAreaOptions{Label: "Notes", ReadOnly: true})
	})
	formTextClick(t, tester, "Notes")
	tester.Type("more")
	if got := value.Peek(); got != "kept" {
		t.Fatalf("read-only textarea committed %q", got)
	}
}
