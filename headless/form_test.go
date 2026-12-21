package headless

import (
	"context"
	"errors"
	"slices"
	"testing"
	"testing/synctest"

	"github.com/Cyenoch/mygostack/form"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestFormAndFieldValidationAndSubmit(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		fm := form.New()
		email := form.NewField(fm, "").WithName("email").WithValidate(form.Required("Email required"))
		submitted := 0
		var gotEmail string

		tt := ui.NewTester(func() {
			f := Form(fm, "Sign in", func() func(context.Context) error {
				address := email.Peek()
				return func(ctx context.Context) error {
					submitted++
					gotEmail = address
					if gotEmail == "taken@example.com" {
						return errors.New("server rejected")
					}
					return nil
				}
			})
			f.Root.Children(func() {
				ef := Field(email)
				ef.Root.Children(func() {
					ef.Label("Email")
					in := Input(email.Signal())
					ef.Control(in.Element)
					ef.Description("Work email address")
					ef.Error()
				})
				f.Error()
				f.Submit("Submit").Children(func() { ui.Text("Submit") })
			})
		}, 400, 300)

		// Form landmark has accessible role and name.
		if _, ok := tt.AccessByRole(ui.RoleForm, "Sign in"); !ok {
			t.Fatalf("expected RoleForm named %q", "Sign in")
		}

		// Control is named by Field.Label and described by Field.Description.
		inInfo, ok := tt.AccessByRole(ui.RoleTextField, "Email")
		if !ok {
			t.Fatalf("expected RoleTextField named %q", "Email")
		}
		if !slices.Contains(inInfo.DescribedBy, "Work email address") {
			t.Fatalf("expected DescribedBy to include description, got %v", inInfo.DescribedBy)
		}
		if inInfo.Invalid {
			t.Fatalf("expected field to start valid")
		}

		// Clicking Submit with empty required field shows error, marks invalid, focuses field.
		if err := tt.Click("Submit"); err != nil {
			t.Fatalf("click Submit: %v", err)
		}
		flushForm(tt)
		if submitted != 0 {
			t.Fatalf("expected 0 submissions on invalid form, got %d", submitted)
		}
		inInfo, ok = tt.AccessByRole(ui.RoleTextField, "Email")
		if !ok || !inInfo.Invalid {
			t.Fatalf("expected field to be invalid after failed submit, got %+v", inInfo)
		}
		if !slices.Contains(inInfo.ErrorMessage, "Email required") {
			t.Fatalf("expected ErrorMessage to contain %q, got %v", "Email required", inInfo.ErrorMessage)
		}
		if _, ok := tt.AccessByRole(ui.RoleAlert, "Email required"); !ok {
			t.Fatalf("expected visible alert with field error")
		}
		if !inInfo.Focused {
			t.Fatalf("expected FocusFirstError to focus invalid email field")
		}

		// Typing a value that fails on server shows form-level alert banner.
		tt.Type("taken@example.com")
		tt.Frame()
		if !email.Dirty() || !email.Touched() {
			t.Fatalf("expected dirty and touched after typing")
		}
		if err := tt.Click("Submit"); err != nil {
			t.Fatalf("click Submit (server error): %v", err)
		}
		flushForm(tt)
		if submitted != 1 {
			t.Fatalf("expected 1 submission, got %d", submitted)
		}
		if _, ok := tt.AccessByRole(ui.RoleAlert, "server rejected"); !ok {
			t.Fatalf("expected visible form error alert")
		}

		// Updating to a valid value and submitting succeeds.
		email.Set("alice@example.com")
		tt.Frame()
		if err := tt.Click("Submit"); err != nil {
			t.Fatalf("click Submit (success): %v", err)
		}
		flushForm(tt)
		if submitted != 2 || gotEmail != "alice@example.com" {
			t.Fatalf("expected 2 submissions with alice@example.com, got %d / %q", submitted, gotEmail)
		}
		if fm.PeekPhase() != form.FormSubmitted {
			t.Fatalf("expected FormSubmitted phase, got %v", fm.PeekPhase())
		}
	})
}

func TestFieldLinkOrderAndBlurValidation(t *testing.T) {
	fm := form.New()
	name := form.NewField(fm, "").WithName("name").WithValidate(form.Required("Name required"))

	tt := ui.NewTester(func() {
		ef := Field(name)
		ef.Root.Children(func() {
			// Put Error and Description BEFORE Control, and Label AFTER Control.
			ef.Error()
			ef.Description("Your full name")
			ef.Control(Input(name.Signal()).Element)
			ef.Label("Full name")
		})
		ui.ButtonBase().Label("Outside").Style(s.Width(80), s.Height(24))
	}, 400, 300)

	// Clicking the label focuses the linked control.
	if err := tt.Click("Full name"); err != nil {
		t.Fatalf("click label: %v", err)
	}
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleTextField, "Full name")
	if !ok {
		t.Fatalf("expected RoleTextField named %q", "Full name")
	}
	if !info.Focused {
		t.Fatalf("expected clicking label to focus control")
	}
	if !slices.Contains(info.DescribedBy, "Your full name") {
		t.Fatalf("expected DescribedBy linked even when Description precedes Control, got %v", info.DescribedBy)
	}

	// Moving focus outside Field.Root blurs the field and triggers validation.
	if err := tt.Click("Outside"); err != nil {
		t.Fatalf("click Outside: %v", err)
	}
	tt.Frame()
	if !name.Blurred() || !name.Touched() {
		t.Fatalf("expected field to be blurred and touched after focus leaves Root")
	}
	info, _ = tt.AccessByRole(ui.RoleTextField, "Full name")
	if !info.Invalid || !slices.Contains(info.ErrorMessage, "Name required") {
		t.Fatalf("expected invalid + ErrorMessage after blur, got %+v", info)
	}
}

func TestFormSubmitDisabledWhileSubmitting(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		fm := form.New()
		email := form.NewField(fm, "a@b.com").WithName("email")
		release := make(chan struct{})

		tt := ui.NewTester(func() {
			f := Form(fm, "Async form", func() func(context.Context) error {
				return func(ctx context.Context) error {
					<-release
					return nil
				}
			})
			f.Root.Children(func() {
				ef := Field(email)
				ef.Root.Children(func() {
					ef.Label("Email")
					ef.Control(Input(email.Signal()).Element)
				})
				f.Submit("Save").Children(func() { ui.Text("Save") })
			})
		}, 400, 300)

		if err := tt.Click("Save"); err != nil {
			t.Fatalf("click Save: %v", err)
		}
		flushForm(tt)
		if !fm.IsSubmitting() {
			t.Fatalf("expected form to be submitting")
		}
		btn, ok := tt.AccessByRole(ui.RoleButton, "Save")
		if !ok || !btn.Disabled {
			t.Fatalf("expected Submit button disabled while submitting, got %+v", btn)
		}
		close(release)
		flushForm(tt)
	})
}

// UseSubmit posts validation to the UI, then the worker posts completion
// and the waiting action releases the submit button.
func flushForm(tt *ui.Tester) {
	for range 3 {
		synctest.Wait()
		tt.Frame()
	}
}

func TestFormNumberEnterSettlesBeforePrepare(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		fm := form.New()
		amount := form.NewField(fm, 5.0)
		var submitted, commits []float64
		tt := ui.NewTester(func() {
			f := Form(fm, "Order", func() func(context.Context) error {
				submitted = append(submitted, amount.Peek())
				return nil
			})
			f.Root.Children(func() {
				field := Field(amount)
				field.Root.Children(func() {
					n := NumberField(amount.Signal(), 0, 10, 1, NumberFieldOptions{
						OnCommit: func(v float64) { commits = append(commits, v) },
					})
					n.Root.Children(func() {
						in := n.Input().OnSubmit(f.SubmitForm)
						in.Label("Amount")
						field.Control(in.Element)
					})
				})
				f.Submit("Save").Style(s.Width(60), s.Height(24))
			})
		}, 300, 200)
		defer tt.Close()
		defer checkInputBindings(t, tt)
		if err := tt.Focus("Amount"); err != nil {
			t.Fatal(err)
		}
		tt.Key(ui.Cmd, ui.KeyA)
		tt.Type("99")
		tt.Key(0, ui.KeyEnter)
		// A second Enter before the queued attempt starts must be ignored.
		tt.Key(0, ui.KeyEnter)
		flushForm(tt)
		if err := tt.Click("Save"); err != nil {
			t.Fatal(err)
		}
		flushForm(tt)
		if !slices.Equal(submitted, []float64{10, 10}) || !slices.Equal(commits, []float64{10}) {
			t.Fatalf("submitted %v, commits %v", submitted, commits)
		}
	})
}

func TestFormOTPFocusFirstError(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		fm := form.New()
		code := form.NewField(fm, "").WithValidate(form.Required("Required"))
		var first *ui.TextInputElement
		tt := ui.NewTester(func() {
			f := Form(fm, "Sign in", nil)
			f.Root.Children(func() {
				field := Field(code)
				field.Root.Children(func() {
					otp := OTPField(code.Signal(), 4)
					otp.Root.Children(func() {
						first = otp.Input(0)
						for i := 1; i < 4; i++ {
							otp.Input(i)
						}
					})
					field.Control(otp.Root)
				})
				f.Submit("Save").Style(s.Width(60), s.Height(24))
			})
		}, 400, 200)
		defer tt.Close()
		defer checkInputBindings(t, tt)
		if err := tt.Click("Save"); err != nil {
			t.Fatal(err)
		}
		flushForm(tt)
		if !first.Element.Focused() {
			t.Error("first OTP slot did not receive focus")
		}
		tt.Type("1")
		if code.Peek() != "1" {
			t.Errorf("code %q", code.Peek())
		}
	})
}

func TestFormUnmountCancelsSubmit(t *testing.T) {
	for _, bound := range []bool{false, true} {
		name := "without controls"
		if bound {
			name = "with control"
		}
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				visible := ui.NewSignal(true)
				fm := form.New()
				value := form.NewField(fm, "")
				started := make(chan context.Context, 1)
				release := make(chan struct{})
				defer close(release)
				tt := ui.NewTester(func() {
					ui.Show(visible, func() {
						f := Form(fm, "Save", func() func(context.Context) error {
							return func(ctx context.Context) error {
								started <- ctx
								select {
								case <-ctx.Done():
									return ctx.Err()
								case <-release:
									return nil
								}
							}
						})
						f.Root.Children(func() {
							if bound {
								field := Field(value)
								field.Root.Children(func() { field.Control(Input(value.Signal()).Element) })
							}
							f.Submit("Send").Style(s.Width(60), s.Height(24))
						})
					})
				}, 300, 200)
				defer tt.Close()
				defer checkInputBindings(t, tt)
				if err := tt.Click("Send"); err != nil {
					t.Fatal(err)
				}
				flushForm(tt)
				var ctx context.Context
				select {
				case ctx = <-started:
				default:
					t.Fatal("submission did not start")
				}
				if !fm.IsSubmitting() {
					t.Fatal("expected in-flight submission")
				}
				visible.Set(false)
				tt.Frame()
				synctest.Wait()
				if fm.IsSubmitting() || ctx.Err() != context.Canceled {
					t.Fatalf("phase %v, context %v", fm.PeekPhase(), ctx.Err())
				}
			})
		})
	}
}

func TestFieldCompositeFocusTarget(t *testing.T) {
	fm := form.New()
	code := form.NewField(fm, "").WithValidate(form.Required("Required"))
	var target ui.Element
	tt := ui.NewTester(func() {
		field := Field(code)
		field.Root.Children(func() {
			field.Label("Phone")
			field.Description("Local number")
			group := ui.Row().Role(ui.RoleGroup)
			group.Children(func() {
				Input(ui.NewSignal("+1")).Label("Prefix")
				target = Input(code.Signal()).Element
			})
			if field.Control(group, target) != group {
				t.Fatal("Control must return the group")
			}
			field.Error()
		})
	}, 400, 200)
	defer tt.Close()
	defer checkInputBindings(t, tt)
	fm.SubmitWith(nil)
	tt.Frame()
	if !target.Focused() {
		t.Fatal("expected explicit focus target")
	}
	info, ok := tt.AccessByRole(ui.RoleTextField, "Phone")
	if !ok || !info.Focused || !info.Invalid || !slices.Contains(info.DescribedBy, "Local number") ||
		!slices.Contains(info.ErrorMessage, "Required") {
		t.Errorf("phone accessibility: %+v", info)
	}
	if err := tt.Focus("Prefix"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Phone"); err != nil {
		t.Fatal(err)
	}
	if !target.Focused() {
		t.Fatal("label did not focus phone")
	}
	tt.Type("5")
	if code.Peek() != "5" {
		t.Fatalf("code %q", code.Peek())
	}
}
