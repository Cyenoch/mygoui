package form

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestCheckboxTogglesAndReports(t *testing.T) {
	checked := ui.NewSignal(false)
	var reports []bool
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Padding(20)).Children(func() {
			Checkbox(CheckboxOptions{
				Checked: checked,
				Label:   "Sync files",
				OnChange: func(v bool) {
					reports = append(reports, v)
				},
			})
		})
	}, 280, 120)

	if err := tt.Click("Sync files"); err != nil {
		t.Fatal(err)
	}
	if !checked.Peek() {
		t.Fatal("a click did not check the box")
	}
	if len(reports) != 1 || !reports[0] {
		t.Fatalf("OnChange reported %v, want [true]", reports)
	}
	if !tt.Focused("Sync files") {
		t.Fatal("the clicked box does not have the focus")
	}
	tt.Key(0, ui.KeySpace)
	if checked.Peek() {
		t.Fatal("Space did not uncheck the focused box")
	}
	if len(reports) != 2 || reports[1] {
		t.Fatalf("Space reported %v, want [true false]", reports)
	}
}

func TestCheckboxIndeterminateAndDisabled(t *testing.T) {
	checked := ui.NewSignal(false)
	mixed := ui.NewSignal(true)
	off := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Padding(20), s.Gap(8)).Children(func() {
			Checkbox(CheckboxOptions{
				Checked:       checked,
				Indeterminate: mixed,
				Label:         "All channels",
			})
			Checkbox(CheckboxOptions{
				Checked:  off,
				Label:    "Locked",
				Disabled: true,
			})
		})
	}, 280, 160)

	if err := tt.Click("All channels"); err != nil {
		t.Fatal(err)
	}
	if !checked.Peek() || mixed.Peek() {
		t.Fatalf("activating a mixed box: checked %v, mixed %v", checked.Peek(), mixed.Peek())
	}
	if err := tt.Click("Locked"); err != nil {
		t.Fatal(err)
	}
	if off.Peek() {
		t.Fatal("a disabled box toggled")
	}
}

func TestCheckboxGroupSelectAll(t *testing.T) {
	email := ui.NewSignal(false)
	sms := ui.NewSignal(false)
	state := &CheckboxGroupState{Items: []*ui.Signal[bool]{email, sms}}
	tt := ui.NewTester(func() {
		CheckboxGroup(CheckboxGroupOptions{
			Label:          "Channels",
			State:          state,
			SelectAllLabel: "All channels",
			Orientation:    GroupVertical,
		}, func() {
			Checkbox(CheckboxOptions{Checked: email, Label: "Email"})
			Checkbox(CheckboxOptions{Checked: sms, Label: "SMS"})
		})
	}, 320, 240)

	if err := tt.Click("Email"); err != nil {
		t.Fatal(err)
	}
	if !email.Peek() || sms.Peek() {
		t.Fatalf("first item: email %v, sms %v", email.Peek(), sms.Peek())
	}
	if state.Checked() || !state.Indeterminate() {
		t.Fatalf("one of two: checked %v, mixed %v", state.Checked(), state.Indeterminate())
	}
	if err := tt.Click("SMS"); err != nil {
		t.Fatal(err)
	}
	if !state.Checked() || state.Indeterminate() {
		t.Fatalf("both items: checked %v, mixed %v", state.Checked(), state.Indeterminate())
	}
	if err := tt.Click("All channels"); err != nil {
		t.Fatal(err)
	}
	if email.Peek() || sms.Peek() {
		t.Fatalf("select all did not clear: email %v, sms %v", email.Peek(), sms.Peek())
	}
}

func TestCheckboxGroupHorizontal(t *testing.T) {
	a := ui.NewSignal(true)
	b := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		CheckboxGroup(CheckboxGroupOptions{
			Label:       "Channels",
			Orientation: GroupHorizontal,
			Description: "Pick any",
		}, func() {
			Checkbox(CheckboxOptions{Checked: a, Label: "Email"})
			Checkbox(CheckboxOptions{Checked: b, Label: "SMS"})
		})
	}, 400, 160)
	if !tt.HasText("Channels") || !tt.HasText("Pick any") {
		t.Fatalf("group texts: %q", tt.Texts())
	}
	r1, ok1 := tt.Find("Email")
	r2, ok2 := tt.Find("SMS")
	if !ok1 || !ok2 {
		t.Fatal("group items are not rendered")
	}
	if r1.X == r2.X {
		t.Fatalf("horizontal items stack at %v and %v", r1, r2)
	}
}
