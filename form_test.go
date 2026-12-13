package mygoui_test

import (
	"strings"
	"testing"

	kit "github.com/Cyenoch/mygoui"
	style "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func requiredName(value string) string {
	if strings.TrimSpace(value) == "" {
		return "Enter your name"
	}
	return ""
}

func TestFieldDefersErrorUntilBlur(test *testing.T) {
	name := ui.NewSignal("")
	tester := ui.NewTesterWith(func() {
		state := kit.NewField(name, requiredName)
		kit.Form(func() {
			kit.Field("Name", kit.FieldOptions{
				State: state, Description: "Shown on your profile", Style: []style.Attr{style.Width(320)},
			}, func() { kit.TextInput(name, kit.InputOptions{}) })
			kit.Button("Next", kit.ButtonOptions{})
		})
	}, 400, 220, ui.TesterOptions{})
	checkRetained(test, tester)
	field := func() ui.AccessInfo {
		test.Helper()
		info, found := tester.AccessByRole(ui.RoleTextField, "Name")
		if !found {
			test.Fatal("missing named editor")
		}
		return info
	}
	if info := field(); info.Invalid || !strings.Contains(info.Description, "Shown on your profile") {
		test.Fatalf("unexpected initial state: %+v", info)
	}
	if err := tester.Click("Name"); err != nil {
		test.Fatal(err)
	}
	if !field().Focused {
		test.Fatal("label click did not focus the editor")
	}
	tester.Key(0, ui.KeyTab)
	if info := field(); !info.Invalid || !strings.Contains(info.Description, "Enter your name") {
		test.Fatalf("missing accessible error after blur: %+v", info)
	}
	tester.Key(ui.Shift, ui.KeyTab)
	tester.Type("Ada")
	if field().Invalid || tester.HasExactText("Enter your name") {
		test.Fatal("valid edit left a stale error")
	}
}

func TestFormValidatesAllFieldsAndRestoresBaseline(test *testing.T) {
	name, accepted := ui.NewSignal(""), ui.NewSignal(false)
	var state *kit.FormState
	submissions := 0
	tester := ui.NewTesterWith(func() {
		identity := kit.NewField(name, requiredName)
		terms := kit.NewField(accepted, func(value bool) string {
			if !value {
				return "Accept the terms"
			}
			return ""
		})
		state = kit.NewForm(identity, terms)
		kit.Form(func() {
			kit.Fieldset("Account", func() {
				kit.Field("Name", kit.FieldOptions{State: identity}, func() { kit.TextInput(name, kit.InputOptions{}) })
				kit.Field("Terms", kit.FieldOptions{State: terms}, func() { kit.Checkbox(accepted, "Accept", kit.CheckOptions{}) })
			})
			kit.Button("Save", kit.ButtonOptions{}).OnClick(func() {
				if state.Validate() {
					submissions++
				}
			})
			kit.Button("Reset", kit.ButtonOptions{}).OnClick(state.Reset)
		})
	}, 440, 420, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)
	click := func(label string) {
		test.Helper()
		if err := tester.Click(label); err != nil {
			test.Fatal(err)
		}
	}
	click("Save")
	if submissions != 0 || state.Dirty() || !tester.HasExactText("Enter your name") || !tester.HasExactText("Accept the terms") {
		test.Fatal("invalid submission did not expose both errors without changing values")
	}
	name.Set("Ada")
	tester.Frame()
	click("Accept")
	click("Save")
	if submissions != 1 || !state.Valid() || !state.Dirty() {
		test.Fatal("corrected form was not accepted")
	}
	click("Reset")
	if name.Peek() != "" || accepted.Peek() || state.Dirty() || state.Valid() || tester.HasExactText("Enter your name") || tester.HasExactText("Accept the terms") {
		test.Fatal("reset did not restore untouched initial values")
	}
}

func BenchmarkRetainedValidation(bench *testing.B) {
	name := ui.NewSignal("")
	tester := ui.NewTesterWith(func() {
		field := kit.NewField(name, requiredName)
		form := kit.NewForm(field)
		kit.Button("Save", kit.ButtonOptions{}).Disabled(func() bool { return !form.Valid() })
	}, 260, 100, ui.TesterOptions{ReduceMotion: true})
	bench.Cleanup(tester.Close)
	bench.ReportAllocs()
	for bench.Loop() {
		if name.Peek() == "" {
			name.Set("Ada")
		} else {
			name.Set("")
		}
		tester.Frame()
	}
}
