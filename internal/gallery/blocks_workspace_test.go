package gallery

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/egoist/mygo/ui"
)

type testFieldErrors map[string]string

func (e testFieldErrors) Error() string                  { return "validation failed" }
func (e testFieldErrors) FieldErrors() map[string]string { return e }

func cleanupWorkspaceTester(t *testing.T, tester *ui.Tester) {
	t.Cleanup(func() {
		tester.Close()
		assertCleanDiagnostics(t, tester)
	})
}

// Drain the form action, its worker and the caller’s posted completion.
func flushSubmit(tester *ui.Tester) {
	for range 3 {
		synctest.Wait()
		tester.Frame()
	}
}

func TestWorkspaceTeamInviteFormAndFocus(t *testing.T) {
	tester := ui.NewTesterWith(renderTeamAccessBlock, 920, 760, ui.TesterOptions{ReduceMotion: true})
	cleanupWorkspaceTester(t, tester)
	tester.Frame()

	if err := tester.Click("Invite member"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()

	// Invalid email focuses Invite email and shows validation message.
	if err := tester.Click("Invite email"); err != nil {
		t.Fatal(err)
	}
	tester.Type("not-an-email")
	tester.Frame()
	if err := tester.Click("Send invite"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	emailInfo, ok := tester.AccessByRole(ui.RoleTextField, "Invite email")
	if !ok || !emailInfo.Focused || !emailInfo.Invalid || !tester.HasExactText("Enter a valid email address.") {
		t.Fatalf("expected Invite email focused and invalid, got %+v (ok=%v) texts=%v", emailInfo, ok, tester.Texts())
	}

	// Duplicate email is rejected without adding a duplicate row.
	tester.Key(ui.Cmd, ui.KeyA)
	tester.Key(0, ui.KeyBackspace)
	tester.Type("  elena@acme.dev  ")
	tester.Frame()
	if err := tester.Click("Send invite"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if !tester.HasExactText("This email is already a workspace member or invited.") {
		t.Fatalf("expected duplicate email error, texts=%v", tester.Texts())
	}

	// Valid email submits synchronously and closes the dialog.
	if err := tester.Click("Invite email"); err != nil {
		t.Fatal(err)
	}
	tester.Key(ui.Cmd, ui.KeyA)
	tester.Key(0, ui.KeyBackspace)
	tester.Type("  casey@acme.dev  ")
	tester.Frame()
	if err := tester.Click("Send invite"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if !tester.HasExactText("Casey") || tester.HasExactText("Invite team member") {
		t.Fatalf("expected Casey added and dialog closed, texts=%v", tester.Texts())
	}

	// Re-opening the dialog resets prior values and validation state cleanly.
	if err := tester.Click("Invite member"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if info, ok := tester.AccessByRole(ui.RoleTextField, "Invite email"); !ok || info.Value != "" || info.Invalid {
		t.Fatalf("expected reset Invite email on reopen, got %+v", info)
	}
	if err := tester.Click("Cancel"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
}

func TestWorkspaceSettingsFormAsyncValidationAndSave(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var saved []workspaceSettingsSnapshot
		saveStarted := make(chan context.Context, 1)
		releaseSave := make(chan error, 1)
		var pending context.Context
		t.Cleanup(func() {
			close(releaseSave)
			if pending != nil && pending.Err() == nil {
				t.Error("closing the tester left the save active")
			}
		})

		tester := ui.NewTesterWith(func() {
			renderWorkspaceSettingsBlockWith(workspaceSettingsHooks{
				save: func(ctx context.Context, snap workspaceSettingsSnapshot) error {
					saveStarted <- ctx
					select {
					case err, ok := <-releaseSave:
						if ok && err == nil {
							saved = append(saved, snap)
						}
						return err
					case <-ctx.Done():
						return ctx.Err()
					}
				},
			})
		}, 920, 860, ui.TesterOptions{ReduceMotion: true})
		cleanupWorkspaceTester(t, tester)
		tester.Frame()
		startSave := func() {
			t.Helper()
			if err := tester.Click("Save changes"); err != nil {
				t.Fatal(err)
			}
			tester.Frame()
			if err := tester.Click("Save"); err != nil {
				t.Fatal(err)
			}
			flushSubmit(tester) // Submit revalidates the name before starting the save.
			synctest.Wait()
			select {
			case pending = <-saveStarted:
			default:
				t.Fatalf("save did not start after validation, texts=%v", tester.Texts())
			}
		}

		// Defect 1a: Direct click on Save changes after editing to "X" (WITHOUT prior Tab) must not swallow click
		// and must focus Workspace name with its validation error.
		if err := tester.Click("Workspace name"); err != nil {
			t.Fatal(err)
		}
		tester.Key(ui.Cmd, ui.KeyA)
		tester.Key(0, ui.KeyBackspace)
		tester.Type("X")
		tester.Frame()
		if err := tester.Click("Save changes"); err != nil {
			t.Fatal(err)
		}
		tester.Frame()
		if !tester.HasExactText("Workspace name must be at least 2 characters.") || tester.HasExactText("Apply settings?") {
			t.Fatalf("expected inline error without confirmation prompt on direct click, texts=%v", tester.Texts())
		}
		if info, ok := tester.AccessByRole(ui.RoleTextField, "Workspace name"); !ok || !info.Focused || !info.Invalid {
			t.Fatalf("expected Workspace name focused and invalid on direct click, got %+v (ok=%v)", info, ok)
		}

		// Reserved name triggers debounced WithAsyncValidate after 150ms.
		tester.Key(ui.Cmd, ui.KeyA)
		tester.Key(0, ui.KeyBackspace)
		tester.Type("admin")
		tester.Advance(150 * time.Millisecond)
		flushSubmit(tester)
		if !tester.HasExactText(`Workspace name "admin" is reserved.`) {
			t.Fatalf("expected async reserved name error, texts=%v", tester.Texts())
		}

		// Defect 1c: Valid name passes, UseSubmit captures pure snapshot, AutoRebase clears dirty state,
		// and DoneLabel ("Saved") remains reachable before ResultTimeout expires.
		if err := tester.Click("Workspace name"); err != nil {
			t.Fatal(err)
		}
		tester.Key(ui.Cmd, ui.KeyA)
		tester.Key(0, ui.KeyBackspace)
		tester.Type("Acme Staging")
		tester.Advance(150 * time.Millisecond)
		flushSubmit(tester)

		startSave()
		tester.MoveTo(ui.Point{X: 10, Y: 10})
		tester.Advance(3 * time.Second)
		if !tester.HasExactText("Saving changes...") || !tester.HasExactText("Working...") || tester.HasExactText("Saved") {
			t.Fatalf("expected pending status until the save completes, texts=%v", tester.Texts())
		}
		releaseSave <- nil
		flushSubmit(tester)
		if len(saved) != 1 || saved[0].Name != "Acme Staging" {
			t.Fatalf("unexpected saved snapshot: %+v", saved)
		}
		if !tester.HasExactText("Saved") || !tester.HasExactText("All changes saved") || !tester.HasExactText("Workspace settings saved") || tester.HasExactText("Unsaved changes") {
			t.Fatalf("expected Saved pill and clean status after AutoRebase save, texts=%v", tester.Texts())
		}
		tester.Advance(2500 * time.Millisecond)
		flushSubmit(tester)
		if tester.HasExactText("Saved") || !tester.HasExactText("Save changes") {
			t.Fatalf("expected Saved pill to settle back to disabled Save changes, texts=%v", tester.Texts())
		}

		// Defect 1b & 1d: In-flight save must NOT be canceled when user edits to invalid "X" (CancelOnEdit=false),
		// and a non-field save error must be rendered in the form error banner.
		if err := tester.Click("Workspace name"); err != nil {
			t.Fatal(err)
		}
		tester.Key(ui.Cmd, ui.KeyA)
		tester.Key(0, ui.KeyBackspace)
		tester.Type("Acme Live")
		tester.Advance(150 * time.Millisecond)
		flushSubmit(tester)

		startSave()

		// Editing the name must keep the pending save alive.
		if err := tester.Click("Workspace name"); err != nil {
			t.Fatal(err)
		}
		tester.Key(ui.Cmd, ui.KeyA)
		tester.Key(0, ui.KeyBackspace)
		tester.Type("X")
		tester.Frame()
		if pending.Err() != nil {
			t.Fatalf("expected in-flight save NOT to be canceled on invalid edit, err=%v", pending.Err())
		}

		releaseSave <- errors.New("503 service unavailable")
		flushSubmit(tester)
		if !tester.HasExactText("503 service unavailable") || !tester.HasExactText("Retry") {
			t.Fatalf("expected non-field save error and Retry pill, texts=%v", tester.Texts())
		}

		// Edit and Discard restores rebased baseline ("Acme Staging").
		if err := tester.Click("Discard"); err != nil {
			t.Fatal(err)
		}
		flushSubmit(tester)
		if !tester.HasExactText("All changes saved") || tester.HasExactText("503 service unavailable") || tester.HasExactText("Retry") {
			t.Fatalf("expected Discard to restore clean state and clear error, texts=%v", tester.Texts())
		}
		if info, ok := tester.AccessByRole(ui.RoleTextField, "Workspace name"); !ok || info.Value != "Acme Staging" {
			t.Fatalf("expected Discard to restore Acme Staging, got %+v", info)
		}

		// Unmount with a save still pending, as on an early test failure.
		if err := tester.Click("Stream security audit events to webhook sink"); err != nil {
			t.Fatal(err)
		}
		startSave()
	})
}

func TestWorkspaceOnboardingWizardFSMAndScopes(t *testing.T) {
	t.Run("ValidationFocusWithMatchAndScopeIsolation", func(t *testing.T) {
		tester := ui.NewTesterWith(renderAuthOnboardingBlock, 860, 760, ui.TesterOptions{ReduceMotion: true})
		cleanupWorkspaceTester(t, tester)
		tester.Frame()

		// Invalid email focuses Work email.
		if err := tester.Click("Work email"); err != nil {
			t.Fatal(err)
		}
		tester.Key(ui.Cmd, ui.KeyA)
		tester.Key(0, ui.KeyBackspace)
		tester.Type("invalid")
		tester.Frame()
		if err := tester.Click("Continue"); err != nil {
			t.Fatal(err)
		}
		tester.Frame()
		if info, ok := tester.AccessByRole(ui.RoleTextField, "Work email"); !ok || !info.Focused || !info.Invalid {
			t.Fatalf("expected Work email focused on invalid submit, got %+v", info)
		}

		// Fix email; short password focuses Password.
		tester.Key(ui.Cmd, ui.KeyA)
		tester.Key(0, ui.KeyBackspace)
		tester.Type("ada@acme.dev")
		if err := tester.Click("Password"); err != nil {
			t.Fatal(err)
		}
		tester.Key(ui.Cmd, ui.KeyA)
		tester.Key(0, ui.KeyBackspace)
		tester.Type("short")
		tester.Frame()
		if err := tester.Click("Continue"); err != nil {
			t.Fatal(err)
		}
		tester.Frame()
		if info, ok := tester.AccessByRole(ui.RoleTextField, "Password"); !ok || !info.Focused || !info.Invalid {
			t.Fatalf("expected Password focused on short password, got %+v", info)
		}

		// Valid password with mismatched Confirm password triggers WithMatch and focuses Confirm password.
		tester.Key(ui.Cmd, ui.KeyA)
		tester.Key(0, ui.KeyBackspace)
		tester.Type("very-secure-pass")
		tester.Frame()
		if err := tester.Click("Continue"); err != nil {
			t.Fatal(err)
		}
		tester.Frame()
		if info, ok := tester.AccessByRole(ui.RoleTextField, "Confirm password"); !ok || !info.Focused || !info.Invalid || !tester.HasExactText("Passwords must match.") {
			t.Fatalf("expected Confirm password focused with mismatch error, got %+v texts=%v", info, tester.Texts())
		}

		// Match Confirm password -> Continue advances to Verify even though Step 1 OTP is empty.
		tester.Type("")
		tester.Key(ui.Cmd, ui.KeyA)
		tester.Key(0, ui.KeyBackspace)
		tester.Type("very-secure-pass")
		tester.Frame()
		if err := tester.Click("Continue"); err != nil {
			t.Fatal(err)
		}
		tester.Frame()
		if !tester.HasExactText("Verify your email") {
			t.Fatalf("expected Verify your email step, texts=%v", tester.Texts())
		}
	})

	t.Run("AsyncLeaveCancelDoubleClickStaleRejectAndEdges", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			deliverStarted := make(chan context.Context, 4)
			releaseDeliver := make(chan struct{}, 1)
			var deliverWait atomic.Bool
			deliverWait.Store(true)

			verifyStarted := make(chan context.Context, 4)
			releaseVerify := make(chan error, 4)
			// Stale-completion probes deliberately ignore cancellation.
			t.Cleanup(func() {
				close(releaseDeliver)
				close(releaseVerify)
			})
			var verifyCalls atomic.Int32
			var ignoreVerifyCancel atomic.Bool
			var deliverCalls atomic.Int32
			var provisionedName string
			var failProvisionOnce atomic.Bool

			tester := ui.NewTesterWith(func() {
				renderAuthOnboardingBlockWith(onboardingHooks{
					codeTTL: 10 * time.Second,
					deliverCode: func(ctx context.Context, _ string) error {
						deliverCalls.Add(1)
						deliverStarted <- ctx
						if deliverWait.Load() {
							<-releaseDeliver
						}
						return nil
					},
					verifyOTP: func(ctx context.Context, code string) error {
						verifyCalls.Add(1)
						verifyStarted <- ctx
						if ignoreVerifyCancel.Load() {
							return <-releaseVerify
						}
						select {
						case err := <-releaseVerify:
							return err
						case <-ctx.Done():
							return ctx.Err()
						}
					},
					provision: func(_ context.Context, wsName, _ string) error {
						if failProvisionOnce.Swap(false) {
							return errors.New("Region quota exceeded")
						}
						provisionedName = wsName
						return nil
					},
				})
			}, 860, 760, ui.TesterOptions{ReduceMotion: true})
			cleanupWorkspaceTester(t, tester)
			tester.Frame()

			// Step 0 -> Step 1 starts OnEnter async code delivery; leaving via Back cancels ctx and drops stale delivery.
			if err := tester.Click("Continue"); err != nil {
				t.Fatal(err)
			}
			tester.Frame()
			deliverCtx := <-deliverStarted
			if !tester.HasText("Sending 6-digit code") {
				t.Fatalf("expected sending code status, texts=%v", tester.Texts())
			}
			if err := tester.Click("Back"); err != nil {
				t.Fatal(err)
			}
			tester.Frame()
			if deliverCtx.Err() == nil {
				t.Fatal("expected OnEnter context to cancel when leaving Verify")
			}
			releaseDeliver <- struct{}{}
			synctest.Wait()
			tester.Frame()
			if !tester.HasExactText("Sign in to continue") {
				t.Fatalf("expected stale delivery to stay on SignIn, texts=%v", tester.Texts())
			}

			// Re-enter Step 1 without blocking delivery, verify After() expiry and Resend.
			deliverWait.Store(false)
			if err := tester.Click("Continue"); err != nil {
				t.Fatal(err)
			}
			<-deliverStarted
			synctest.Wait()
			tester.Frame()
			if !tester.HasText("Enter the 6-digit code sent to") {
				t.Fatalf("expected delivered message, texts=%v", tester.Texts())
			}
			tester.Advance(10 * time.Second)
			synctest.Wait()
			tester.Frame()
			if !tester.HasText("Verification code expired") {
				t.Fatalf("expected After() expiration notice, texts=%v", tester.Texts())
			}
			if err := tester.Click("Resend code"); err != nil {
				t.Fatal(err)
			}
			tester.Frame()
			if !tester.HasExactText("Resend (1)") {
				t.Fatalf("expected Resend (1) after internal resend event, texts=%v", tester.Texts())
			}

			// Incomplete OTP fails Verify code and focuses Verification code.
			if err := tester.Click("Verify code"); err != nil {
				t.Fatal(err)
			}
			flushSubmit(tester)
			if info, ok := tester.AccessByRole(ui.RoleTextField, "Verification code"); !ok || !info.Focused || !info.Invalid {
				t.Fatalf("expected Verification code focused and invalid, got %+v", info)
			}

			// Fill demo code, submit, and confirm double-click suppression + cancel on Back + stale completion rejection.
			if err := tester.Click("Fill demo code"); err != nil {
				t.Fatal(err)
			}
			tester.Frame()
			ignoreVerifyCancel.Store(true)
			if err := tester.Click("Verify code"); err != nil {
				t.Fatal(err)
			}
			flushSubmit(tester)
			verifyCtx1 := <-verifyStarted
			if !tester.HasExactText("Verifying...") {
				t.Fatalf("expected Verifying... state, texts=%v", tester.Texts())
			}
			// Double-click while submitting must be suppressed.
			_ = tester.Click("Verifying...")
			tester.Frame()
			if verifyCalls.Load() != 1 {
				t.Fatalf("expected double-click suppressed (1 call), got %d", verifyCalls.Load())
			}

			// Leaving Verify via Back cancels submission context and rejects late completion.
			if err := tester.Click("Back"); err != nil {
				t.Fatal(err)
			}
			tester.Frame()
			if verifyCtx1.Err() == nil {
				t.Fatal("expected submission context canceled on leaving Verify")
			}
			releaseVerify <- nil
			flushSubmit(tester)
			if !tester.HasExactText("Sign in to continue") {
				t.Fatalf("expected late verify completion not to advance after Back, texts=%v", tester.Texts())
			}
			ignoreVerifyCancel.Store(false)

			// Re-enter Verify, return non-field FormError once -> Back -> SSO must NOT leak stale FormError to Setup,
			// and Back from SSO Setup must return cleanly to SignIn (not Verify).
			if err := tester.Click("Continue"); err != nil {
				t.Fatal(err)
			}
			<-deliverStarted
			synctest.Wait()
			tester.Frame()
			if err := tester.Click("Verify code"); err != nil {
				t.Fatal(err)
			}
			flushSubmit(tester)
			<-verifyStarted
			releaseVerify <- errors.New("SMS gateway timeout")
			flushSubmit(tester)
			if !tester.HasExactText("SMS gateway timeout") || !tester.HasExactText("Verify your email") {
				t.Fatalf("expected non-field form error on Verify step, texts=%v", tester.Texts())
			}
			if err := tester.Click("Back"); err != nil {
				t.Fatal(err)
			}
			tester.Frame()
			deliverBeforeSSO := deliverCalls.Load()
			if err := tester.Click("Use Passkey / SSO"); err != nil {
				t.Fatal(err)
			}
			tester.Frame()
			if !tester.HasExactText("Configure workspace") || tester.HasExactText("SMS gateway timeout") {
				t.Fatalf("expected Setup without stale FormError from Verify, texts=%v", tester.Texts())
			}
			// Defect 3: Back from Setup after SSO must return directly to SignIn without invoking Verify/deliverCode.
			if err := tester.Click("Back"); err != nil {
				t.Fatal(err)
			}
			tester.Frame()
			if !tester.HasExactText("Sign in to continue") || deliverCalls.Load() != deliverBeforeSSO {
				t.Fatalf("expected Back after SSO to return to SignIn without deliverCode, deliverCalls=%d->%d texts=%v",
					deliverBeforeSSO, deliverCalls.Load(), tester.Texts())
			}

			// Re-enter Verify, return server FieldErrors once, then succeed to Setup.
			if err := tester.Click("Continue"); err != nil {
				t.Fatal(err)
			}
			<-deliverStarted
			synctest.Wait()
			tester.Frame()
			if err := tester.Click("Verify code"); err != nil {
				t.Fatal(err)
			}
			flushSubmit(tester)
			<-verifyStarted
			releaseVerify <- testFieldErrors{"verify.otp": "Code rejected by server."}
			flushSubmit(tester)
			if !tester.HasExactText("Code rejected by server.") || !tester.HasExactText("Verify your email") {
				t.Fatalf("expected server field error on Verify step, texts=%v", tester.Texts())
			}

			// Succeed verification -> Setup.
			if err := tester.Click("Verify code"); err != nil {
				t.Fatal(err)
			}
			flushSubmit(tester)
			<-verifyStarted
			releaseVerify <- nil
			flushSubmit(tester)
			if !tester.HasExactText("Configure workspace") {
				t.Fatalf("expected Setup step after verification, texts=%v", tester.Texts())
			}

			// Defect 2 (reverse): non-field error on Setup clears when navigating Back to Verify.
			failProvisionOnce.Store(true)
			if err := tester.Click("Launch workspace"); err != nil {
				t.Fatal(err)
			}
			flushSubmit(tester)
			if !tester.HasExactText("Region quota exceeded") {
				t.Fatalf("expected provision error on Setup, texts=%v", tester.Texts())
			}
			if err := tester.Click("Back"); err != nil {
				t.Fatal(err)
			}
			<-deliverStarted
			synctest.Wait()
			tester.Frame()
			if !tester.HasExactText("Verify your email") || tester.HasExactText("Region quota exceeded") {
				t.Fatalf("expected Back from Setup (non-SSO) to return to Verify without stale error, texts=%v", tester.Texts())
			}
			if err := tester.Click("Back"); err != nil {
				t.Fatal(err)
			}
			tester.Frame()

			// Use Passkey / SSO directly to Setup and complete flow -> Done shows SSO summary.
			if err := tester.Click("Use Passkey / SSO"); err != nil {
				t.Fatal(err)
			}
			tester.Frame()
			if !tester.HasExactText("Configure workspace") {
				t.Fatalf("expected SSO shortcut direct to Setup, texts=%v", tester.Texts())
			}

			// Empty workspace name on Setup fails and focuses input, valid name launches to Done.
			if err := tester.Click("Onboarding workspace name"); err != nil {
				t.Fatal(err)
			}
			tester.Key(ui.Cmd, ui.KeyA)
			tester.Key(0, ui.KeyBackspace)
			tester.Frame()
			if err := tester.Click("Launch workspace"); err != nil {
				t.Fatal(err)
			}
			flushSubmit(tester)
			if info, ok := tester.AccessByRole(ui.RoleTextField, "Onboarding workspace name"); !ok || !info.Focused || !info.Invalid {
				t.Fatalf("expected Onboarding workspace name focused and invalid, got %+v", info)
			}
			tester.Type("Nova Labs")
			tester.Frame()
			if err := tester.Click("Launch workspace"); err != nil {
				t.Fatal(err)
			}
			flushSubmit(tester)
			if provisionedName != "Nova Labs" || !tester.HasExactText("Workspace ready") || !tester.HasText("Verified via Passkey / SSO") {
				t.Fatalf("expected Done step with SSO summary for Nova Labs, provisioned=%q texts=%v", provisionedName, tester.Texts())
			}

			// Click completed Account step in Steps from Done/Setup to jump back, and Restart flow.
			if err := tester.Click("Restart flow"); err != nil {
				t.Fatal(err)
			}
			tester.Frame()
			if !tester.HasExactText("Sign in to continue") {
				t.Fatalf("expected Restart flow to return to SignIn, texts=%v", tester.Texts())
			}

			// Also verify Steps jump-back from non-SSO Setup -> Account.
			if err := tester.Click("Use Passkey / SSO"); err != nil {
				t.Fatal(err)
			}
			tester.Frame()
			if err := tester.Click("Account"); err != nil {
				t.Fatal(err)
			}
			tester.Frame()
			if !tester.HasExactText("Sign in to continue") {
				t.Fatalf("expected jump back to SignIn via Steps, texts=%v", tester.Texts())
			}
		})
	})
}
