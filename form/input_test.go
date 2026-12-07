package form

import (
	"testing"

	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// formTextTester runs a form specimen in a filled column and applies the
// configured theme, as an application's view root does.
func formTextTester(t *testing.T, build func()) *ui.Tester {
	t.Helper()
	return ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Gap(12)).Children(func() { build() })
	}, 360, 320)
}

func formTextClick(t *testing.T, tester *ui.Tester, label string) {
	t.Helper()
	if err := tester.Click(label); err != nil {
		t.Fatalf("click %q: %v", label, err)
	}
}

func TestInputCommitsTypedValue(t *testing.T) {
	value := ui.NewSignal("")
	tester := formTextTester(t, func() {
		Input(value, InputOptions{Label: "Name", Placeholder: "Your name"})
	})
	formTextClick(t, tester, "Name")
	tester.Type("Ada")
	if got := value.Peek(); got != "Ada" {
		t.Fatalf("input committed %q", got)
	}
}

// TestDisabledTextControlsTakeNoInput checks every text-entry control wires
// its Disabled option through to the native editor: a click focuses nothing
// and typing commits nothing.
func TestDisabledTextControlsTakeNoInput(t *testing.T) {
	for _, tc := range []struct {
		name, label string
		build       func() func() string
	}{
		{"input", "Locked", func() func() string {
			value := ui.NewSignal("")
			Input(value, InputOptions{Label: "Locked", Disabled: true})
			return value.Peek
		}},
		{"input group", "Locked", func() func() string {
			value := ui.NewSignal("")
			InputGroup(value, InputGroupOptions{Label: "Locked", Disabled: true})
			return value.Peek
		}},
		{"search field", "Find", func() func() string {
			value := ui.NewSignal("")
			SearchField(value, SearchFieldOptions{Label: "Find", Disabled: true})
			return value.Peek
		}},
		{"otp", "Verification code", func() func() string {
			var state OTPState
			InputOTP(&state, OTPOptions{Length: 4, Label: "Verification code", Disabled: true})
			return state.Value
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var value func() string
			tester := formTextTester(t, func() { value = tc.build() })
			formTextClick(t, tester, tc.label)
			tester.Type("ignored")
			if got := value(); got != "" {
				t.Fatalf("a disabled %s committed %q", tc.name, got)
			}
		})
	}
}

func TestInputInvalidAnnouncesErrorAndStaysEditable(t *testing.T) {
	value := ui.NewSignal("")
	tester := formTextTester(t, func() {
		Input(value, InputOptions{
			Label: "Email", Error: "Enter an email address", Invalid: true,
		})
	})
	if !tester.HasText("Enter an email address") {
		t.Fatal("invalid input shows no error")
	}
	formTextClick(t, tester, "Email")
	tester.Type("a@b")
	if got := value.Peek(); got != "a@b" {
		t.Fatalf("invalid input committed %q", got)
	}
}

func TestInputReadOnlyKeepsValue(t *testing.T) {
	value := ui.NewSignal("fixed")
	tester := formTextTester(t, func() {
		Input(value, InputOptions{Label: "Code", ReadOnly: true})
	})
	formTextClick(t, tester, "Code")
	tester.Type("x")
	if got := value.Peek(); got != "fixed" {
		t.Fatalf("read-only input committed %q", got)
	}
}

func TestInputErrorPaintsInvalidBorder(t *testing.T) {
	errorValue := ui.NewSignal("")
	invalidValue := ui.NewSignal("")
	tester := formTextTester(t, func() {
		Input(errorValue, InputOptions{AriaLabel: "Error input", Error: "Required", FullWidth: true})
		Input(invalidValue, InputOptions{AriaLabel: "Invalid input", Invalid: true, FullWidth: true})
	})
	errorInput, ok := tester.Find("Error input")
	if !ok {
		t.Fatal("error input missing")
	}
	invalidInput, ok := tester.Find("Invalid input")
	if !ok {
		t.Fatal("invalid input missing")
	}
	img := tester.Image()
	errorBorder := img.RGBAAt(int(errorInput.X), int(errorInput.Y+errorInput.H/2))
	invalidBorder := img.RGBAAt(int(invalidInput.X), int(invalidInput.Y+invalidInput.H/2))
	if errorBorder != invalidBorder {
		t.Fatalf("error without Invalid shows a different border: error %v, invalid %v", errorBorder, invalidBorder)
	}
}
