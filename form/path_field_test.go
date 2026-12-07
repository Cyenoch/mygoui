package form

import (
	"testing"

	"github.com/Cyenoch/mygoui/locale"
	"github.com/egoist/mygo/ui"
)

func TestPathFieldBrowseCallsCallerAndKeepsValue(t *testing.T) {
	value := ui.NewSignal("/tmp/report.pdf")
	browsed := 0
	tester := formTextTester(t, func() {
		PathField(value, PathFieldOptions{Label: "Output", OnBrowse: func() { browsed++ }})
	})
	formTextClick(t, tester, locale.M().Browse)
	if got := value.Peek(); browsed != 1 || got != "/tmp/report.pdf" {
		t.Fatalf("browse ran %d times and left %q", browsed, got)
	}
}

// The resting label that truncates a long path must not take the editor's
// input or its accessible value.
func TestPathFieldEditsAndReadsFullPathWhileTruncated(t *testing.T) {
	wantInit := "/Users/ada/Projects/mygoui/internal/gallery/component_pages_form_inputs"
	value := ui.NewSignal(wantInit)
	changes := 0
	tester := formTextTester(t, func() {
		PathField(value, PathFieldOptions{Label: "Output", OnChange: func() { changes++ }})
	})
	info, ok := tester.AccessByRole(ui.RoleTextField, "Output")
	if !ok || info.Value != wantInit {
		t.Fatalf("resting field reads %q (found %v), want the whole path", info.Value, ok)
	}
	formTextClick(t, tester, "Output")
	tester.Key(0, ui.KeyEnd)
	tester.Type(".go")
	if want, got := wantInit+".go", value.Peek(); got != want || changes == 0 {
		t.Fatalf("typed path = %q after %d changes", got, changes)
	}
}

func TestPathFieldReadOnlyStillBrowses(t *testing.T) {
	value := ui.NewSignal("/tmp/a")
	browsed := 0
	tester := formTextTester(t, func() {
		PathField(value, PathFieldOptions{Label: "Output", ReadOnly: true, OnBrowse: func() { browsed++ }})
	})
	formTextClick(t, tester, "Output")
	tester.Type("x")
	formTextClick(t, tester, locale.M().Browse)
	if got := value.Peek(); got != "/tmp/a" || browsed != 1 {
		t.Fatalf("read-only field holds %q after %d browses", got, browsed)
	}
}

func TestPathFieldDisabledDoesNotBrowse(t *testing.T) {
	value := ui.NewSignal("/tmp/a")
	browsed := 0
	tester := formTextTester(t, func() {
		PathField(value, PathFieldOptions{Label: "Output", Disabled: true, OnBrowse: func() { browsed++ }})
	})
	_ = tester.Click(locale.M().Browse)
	tester.Frame()
	if browsed != 0 {
		t.Fatal("a disabled path field browsed")
	}
}

func TestPathFieldDropSetsPathAndReports(t *testing.T) {
	value := ui.NewSignal("/tmp/old")
	changes := 0
	tester := formTextTester(t, func() {
		PathField(value, PathFieldOptions{Label: "Output", OnChange: func() { changes++ }})
	})
	rect, ok := tester.Find("/tmp/old")
	if !ok {
		t.Fatal("the path is not shown")
	}
	pt := ui.Point{X: rect.X + rect.W/2, Y: rect.Y + rect.H/2}
	if !tester.DropFiles(pt, "/data/a.csv", "/data/b.csv") {
		t.Fatal("the field did not take a dropped file")
	}
	tester.Frame()
	if got := value.Peek(); got != "/data/a.csv" || changes != 1 {
		t.Fatalf("drop left %q after %d changes, want the first file", got, changes)
	}

	roValue := ui.NewSignal("/tmp/old")
	roTester := formTextTester(t, func() {
		PathField(roValue, PathFieldOptions{Label: "Output", ReadOnly: true})
	})
	roRect, ok := roTester.Find("/tmp/old")
	if !ok {
		t.Fatal("the read-only path is not shown")
	}
	roPt := ui.Point{X: roRect.X + roRect.W/2, Y: roRect.Y + roRect.H/2}
	if roTester.DropFiles(roPt, "/data/c.csv") {
		t.Fatal("a read-only field took a drop")
	}
}
