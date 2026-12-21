package uiarc_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/Cyenoch/mygostack/form"
	kit "github.com/Cyenoch/mygoui/uiarc"
	style "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestBoundFieldTextInputBlurAndLayout(t *testing.T) {
	f := form.New()
	name := form.NewField(f, "").WithName("name").WithValidate(form.Required("Enter your name"))

	tester := ui.NewTesterWith(func() {
		kit.Form(func() {
			kit.BoundField("Name", name, "Shown on your profile", func(sig *ui.Signal[string]) {
				kit.TextInput(sig, kit.InputOptions{Placeholder: "Ada"})
			}, style.Width(320))
			kit.Button("Next", kit.ButtonOptions{})
		})
	}, 400, 240, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	tester.Frame()

	fieldInfo := func() ui.AccessInfo {
		t.Helper()
		info, found := tester.AccessByRole(ui.RoleTextField, "Name")
		if !found {
			t.Fatal("missing named text field")
		}
		return info
	}

	if info := fieldInfo(); info.Invalid || !strings.Contains(info.Description, "Shown on your profile") {
		t.Fatalf("unexpected initial access info: %+v", info)
	}

	if err := tester.Click("Name"); err != nil {
		t.Fatal(err)
	}
	if !fieldInfo().Focused {
		t.Fatal("clicking label did not focus text input")
	}

	tester.Key(0, ui.KeyTab)
	tester.Frame()
	if info := fieldInfo(); !info.Invalid || !strings.Contains(info.Description, "Enter your name") {
		t.Fatalf("expected invalid error after blur: %+v", info)
	}

	labelBox, ok1 := tester.Find("Name")
	descBox, ok2 := tester.Find("Shown on your profile")
	errBox, ok3 := tester.Find("Enter your name")
	editorBox := fieldInfo().Bounds
	if !ok1 || !ok2 || !ok3 {
		t.Fatalf("missing vertical field elements: label=%v desc=%v err=%v", ok1, ok2, ok3)
	}
	if labelBox.X != editorBox.X || labelBox.Y >= editorBox.Y ||
		editorBox.Y+editorBox.H > descBox.Y || descBox.Y >= errBox.Y {
		t.Fatalf("expected vertical label -> editor -> description -> error stack, got label=%v editor=%v desc=%v err=%v",
			labelBox, editorBox, descBox, errBox)
	}

	tester.Key(ui.Shift, ui.KeyTab)
	tester.Type("Ada")
	tester.Frame()
	if fieldInfo().Invalid || tester.HasExactText("Enter your name") {
		t.Fatal("expected valid edit to clear error")
	}
}

func TestBoundFieldPasswordMatchCheckboxSwitchAndFocusFirstError(t *testing.T) {
	f := form.New()
	email := form.NewField(f, "").WithName("email").WithValidate(form.Email("Enter a valid email"))
	pw := form.NewField(f, "").WithName("password").WithValidate(form.MinLen(8, "Password must be at least 8 characters"))
	confirm := form.NewField(f, "").WithName("confirm").WithMatch(pw, "Passwords must match")
	terms := form.NewField(f, false).WithName("terms").WithValidate(func(v bool) string {
		if !v {
			return "Accept the terms"
		}
		return ""
	})
	updates := form.NewField(f, false).WithName("updates").WithValidate(func(v bool) string {
		if !v {
			return "Enable notifications"
		}
		return ""
	})

	submitted := 0
	tester := ui.NewTesterWith(func() {
		kit.Form(func() {
			kit.BoundField("Email", email, "", func(sig *ui.Signal[string]) {
				kit.TextInput(sig, kit.InputOptions{Placeholder: "ada@acme.dev"})
			}, style.Width(320))
			kit.BoundField("Password", pw, "", func(sig *ui.Signal[string]) {
				kit.PasswordInput(sig, kit.PasswordOptions{InputOptions: kit.InputOptions{Placeholder: "Secret"}})
			}, style.Width(320))
			kit.BoundField("Confirm password", confirm, "", func(sig *ui.Signal[string]) {
				kit.PasswordInput(sig, kit.PasswordOptions{InputOptions: kit.InputOptions{Placeholder: "Repeat secret"}})
			}, style.Width(320))
			kit.BoundField("Terms", terms, "", func(sig *ui.Signal[bool]) {
				kit.Checkbox(sig, "Accept terms", kit.CheckOptions{})
			})
			kit.BoundField("Updates", updates, "", func(sig *ui.Signal[bool]) {
				kit.Switch(sig, "Receive release notes", kit.CheckOptions{})
			})
			kit.Button("Create account", kit.ButtonOptions{}).OnClick(func() {
				if f.Submit(nil) {
					submitted++
				}
			})
		})
	}, 460, 620, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	tester.Frame()

	// Invalid submit focuses the first invalid control (Email).
	if err := tester.Click("Create account"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if submitted != 0 {
		t.Fatalf("expected 0 submissions on invalid form, got %d", submitted)
	}
	emailInfo, ok := tester.AccessByRole(ui.RoleTextField, "Email")
	if !ok || !emailInfo.Focused || !emailInfo.Invalid {
		t.Fatalf("expected Email field focused and invalid, got %+v (ok=%v)", emailInfo, ok)
	}

	// Fix email; confirm PasswordInput invalid border and FocusFirstError moves to Password.
	tester.Type("ada@acme.dev")
	tester.Frame()
	if err := tester.Click("Create account"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	pwInfo, ok := tester.AccessByRole(ui.RoleTextField, "Password")
	if !ok || !pwInfo.Focused || !pwInfo.Invalid {
		t.Fatalf("expected Password field focused and invalid, got %+v (ok=%v)", pwInfo, ok)
	}

	// Type valid password; Confirm password fails WithMatch and gets focused on submit.
	tester.Type("correct-horse")
	tester.Frame()
	if err := tester.Click("Create account"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	confirmInfo, ok := tester.AccessByRole(ui.RoleTextField, "Confirm password")
	if !ok || !confirmInfo.Focused || !confirmInfo.Invalid || !tester.HasExactText("Passwords must match") {
		t.Fatalf("expected Confirm password focused with mismatch error, got %+v (ok=%v)", confirmInfo, ok)
	}

	// Reveal toggle uses KeepFocus so blurring doesn't steal focus prematurely, and matching clears error.
	if err := tester.Click("Show password"); err != nil {
		t.Fatal(err)
	}
	tester.Type("correct-horse")
	tester.Frame()
	if confirmInfo, _ := tester.AccessByRole(ui.RoleTextField, "Confirm password"); confirmInfo.Invalid || tester.HasExactText("Passwords must match") {
		t.Fatalf("expected matching password to clear mismatch error, got %+v", confirmInfo)
	}

	// Changing Password after Confirm password is valid must immediately revalidate Confirm via WithMatch.
	if err := tester.Click("Password"); err != nil {
		t.Fatal(err)
	}
	tester.Type("!")
	tester.Frame()
	if !tester.HasExactText("Passwords must match") {
		t.Fatal("expected WithMatch to revalidate Confirm password when Password changed")
	}

	// Fix Confirm password, toggle Checkbox and Switch, and submit successfully.
	if err := tester.Click("Confirm password"); err != nil {
		t.Fatal(err)
	}
	tester.Type("!")
	if err := tester.Click("Accept terms"); err != nil {
		t.Fatal(err)
	}
	if err := tester.Click("Receive release notes"); err != nil {
		t.Fatal(err)
	}
	if err := tester.Click("Create account"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if submitted != 1 || f.PeekPhase() != form.FormSubmitted {
		t.Fatalf("expected successful submission, submitted=%d phase=%v", submitted, f.PeekPhase())
	}
}

func TestBoundFormEnterValidationPendingAndRetry(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		model := form.New()
		name := form.NewField(model, "").WithValidate(form.Required("Name required"))
		result := make(chan error)
		var snapshots []string
		prepare := func() func(context.Context) error {
			snapshots = append(snapshots, name.Peek())
			return func(ctx context.Context) error {
				select {
				case err := <-result:
					return err
				case <-ctx.Done():
					return ctx.Err()
				}
			}
		}
		tt := ui.NewTester(func() {
			kit.BoundForm("Profile", model, prepare, func(submit func(), pending func() bool) {
				kit.BoundField("Name", name, "", func(value *ui.Signal[string]) {
					kit.TextInput(value, kit.InputOptions{}).OnSubmit(submit)
				})
				kit.Button("Save", kit.ButtonOptions{}).OnClick(submit).Disabled(pending)
			})
		}, 400, 300)
		defer tt.Close()
		checkRetained(t, tt)
		flush := func() {
			for range 3 {
				settleForm(tt)
			}
		}
		if _, ok := tt.AccessByRole(ui.RoleForm, "Profile"); !ok {
			t.Fatal("missing named form")
		}
		if err := tt.Click("Save"); err != nil {
			t.Fatal(err)
		}
		flush()
		if info, ok := tt.AccessByRole(ui.RoleTextField, "Name"); !ok || !info.Invalid || !info.Focused || len(snapshots) != 0 {
			t.Fatalf("invalid submission: field=%+v snapshots=%v", info, snapshots)
		}
		tt.Type("Ada")
		tt.Key(0, ui.KeyEnter)
		tt.Key(0, ui.KeyEnter)
		flush()
		if info, ok := tt.AccessByRole(ui.RoleButton, "Save"); !ok || !info.Disabled || len(snapshots) != 1 || snapshots[0] != "Ada" {
			t.Fatalf("pending submission: button=%+v snapshots=%v", info, snapshots)
		}
		result <- errors.New("Offline")
		flush()
		if _, ok := tt.AccessByRole(ui.RoleAlert, "Offline"); !ok {
			t.Fatal("missing submission error")
		}
		if err := tt.Click("Save"); err != nil {
			t.Fatal(err)
		}
		flush()
		if len(snapshots) != 2 {
			t.Fatalf("retry: snapshots=%v", snapshots)
		}
		result <- nil
		flush()
		if model.PeekPhase() != form.FormSubmitted || tt.HasExactText("Offline") {
			t.Fatal("retry did not clear failure")
		}
	})
}
