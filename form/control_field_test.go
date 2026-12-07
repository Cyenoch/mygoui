package form

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestControlFieldSwitchRow(t *testing.T) {
	on := ui.NewSignal(false)
	var reports []bool
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Padding(20)).Children(func() {
			ControlField(ControlFieldOptions{
				Checked:     on,
				Label:       "Notifications",
				Description: "Receive account alerts",
				Kind:        ControlFieldSwitch,
				OnChange:    func(v bool) { reports = append(reports, v) },
			})
		})
	}, 360, 140)

	if !tt.HasText("Notifications") || !tt.HasText("Receive account alerts") {
		t.Fatalf("row texts: %q", tt.Texts())
	}
	if err := tt.Click("Notifications"); err != nil {
		t.Fatal(err)
	}
	if !on.Peek() {
		t.Fatal("the pressable row did not toggle the switch")
	}
	if len(reports) != 1 || !reports[0] {
		t.Fatalf("OnChange reported %v", reports)
	}
	tt.Key(0, ui.KeySpace)
	if on.Peek() {
		t.Fatal("Space did not toggle the row")
	}
}

func TestControlFieldCheckboxRowAndDisabled(t *testing.T) {
	agree := ui.NewSignal(false)
	locked := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Padding(20), s.Gap(12)).Children(func() {
			ControlField(ControlFieldOptions{
				Checked: agree,
				Label:   "I agree",
				Kind:    ControlFieldCheckbox,
			})
			ControlField(ControlFieldOptions{
				Checked:  locked,
				Label:    "Locked",
				Kind:     ControlFieldCheckbox,
				Disabled: true,
			})
		})
	}, 360, 180)

	if err := tt.Click("I agree"); err != nil {
		t.Fatal(err)
	}
	if !agree.Peek() {
		t.Fatal("the checkbox row did not check")
	}
	if err := tt.Click("Locked"); err != nil {
		t.Fatal(err)
	}
	if locked.Peek() {
		t.Fatal("a disabled control field toggled")
	}
}
