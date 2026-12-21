package uiarc_test

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"

	kit "github.com/Cyenoch/mygoui/uiarc"
	"github.com/egoist/mygo/ui"
)

func settleForm(tester *ui.Tester) {
	synctest.Wait()
	tester.Frame()
}

func TestAsyncFieldDoesNotSuspendForm(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		name := ui.NewSignal("Ada")
		tester := ui.NewTesterWith(func() {
			ui.Loading(func() { ui.Text("Loading profile") }, func() {
				field := kit.NewAsyncField(name, requiredName, func(ctx context.Context, _ string) string {
					<-ctx.Done()
					return ""
				})
				kit.Field("Name", kit.FieldOptions{State: field}, func() { kit.TextInput(name, kit.InputOptions{}) })
			})
		}, 320, 160, ui.TesterOptions{})
		checkRetained(test, tester)
		if tester.HasExactText("Loading profile") {
			test.Fatal("validation suspended the enclosing form")
		}
		if err := tester.Click("Name"); err != nil {
			test.Fatal(err)
		}
		tester.Key(ui.Cmd, ui.KeyA)
		tester.Type("Grace")
		if name.Peek() != "Grace" {
			test.Fatal("editor unavailable during validation")
		}
	})
}

func TestSubmissionDropsLateResultAfterUnmount(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		visible := ui.NewSignal(true)
		name := ui.NewSignal("Ada")
		started := make(chan context.Context, 1)
		release := make(chan struct{})
		var save *kit.Submission
		tester := ui.NewTesterWith(func() {
			ui.Show(visible, func() {
				form := kit.NewForm(kit.NewField(name, requiredName))
				save = kit.NewSubmission(form, name.Get, func(ctx context.Context, _ string) error {
					started <- ctx
					<-release
					return errors.New("late result")
				})
			})
		}, 320, 120, ui.TesterOptions{})
		checkRetained(test, tester)
		save.Submit()
		tester.Frame()
		request := <-started
		visible.Set(false)
		tester.Frame()
		if request.Err() == nil {
			test.Error("unmount did not cancel submission")
		}
		visible.Set(true)
		tester.Frame()
		close(release)
		settleForm(tester)
		if save.Phase() != kit.SubmitIdle || save.Err() != nil {
			test.Fatal("late result reached the remounted form")
		}
	})
}

func TestAsyncFieldRejectsObsoleteValidation(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		name := ui.NewSignal("first")
		started := make(chan context.Context, 1)
		release := make(chan struct{})
		var form *kit.FormState
		tester := ui.NewTesterWith(func() {
			field := kit.NewAsyncField(name, requiredName, func(ctx context.Context, value string) string {
				if value == "first" {
					started <- ctx
					<-release
					return "Taken"
				}
				if value == "reserved" {
					return "Reserved name"
				}
				return ""
			})
			form = kit.NewForm(field)
			kit.Field("Name", kit.FieldOptions{State: field}, func() { kit.TextInput(name, kit.InputOptions{}) })
		}, 320, 160, ui.TesterOptions{})
		checkRetained(test, tester)
		first := <-started
		if form.Validate() || !form.Pending() {
			test.Error("pending request allowed submission")
		}
		name.Set("second")
		tester.Frame()
		settleForm(tester)
		if first.Err() == nil || form.Pending() || !form.Valid() {
			test.Error("replacement did not supersede the pending check")
		}
		close(release)
		settleForm(tester)
		if !form.Valid() || tester.HasExactText("Taken") {
			test.Fatal("stale error applied to the new name")
		}
		name.Set("reserved")
		if form.Validate() {
			test.Fatal("previous success validated an unchecked value")
		}
		tester.Frame()
		settleForm(tester)
		if form.Valid() || form.Pending() || !tester.HasExactText("Reserved name") {
			test.Fatal("remote rejection did not reach the field")
		}
		name.Set("")
		tester.Frame()
		if form.Pending() || form.Valid() || !tester.HasExactText("Enter your name") {
			test.Fatal("local errors must bypass the remote check")
		}
	})
}

func TestSubmissionGuardsSnapshotAndRetry(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		name := ui.NewSignal("")
		started := make(chan context.Context, 1)
		release := make(chan struct{})
		failure := errors.New("offline")
		var save *kit.Submission
		tester := ui.NewTesterWith(func() {
			form := kit.NewForm(kit.NewField(name, requiredName))
			save = kit.NewSubmission(form, name.Get, func(ctx context.Context, value string) error {
				switch value {
				case "slow":
					started <- ctx
					<-release
				case "fail":
					return failure
				}
				return nil
			})
			ui.Text(name)
		}, 320, 120, ui.TesterOptions{})
		checkRetained(test, tester)
		if save.Submit() || save.Phase() != kit.SubmitIdle {
			test.Fatal("invalid submission started")
		}
		name.Set("slow")
		tester.Frame()
		if !save.Submit() || save.Submit() || save.Phase() != kit.SubmitRunning {
			test.Fatal("expected exactly one running submission")
		}
		tester.Frame()
		first := <-started
		name.Set("fail")
		tester.Frame()
		if first.Err() == nil || save.Phase() != kit.SubmitIdle {
			test.Error("editing did not cancel the old snapshot")
		}
		save.Submit()
		tester.Frame()
		settleForm(tester)
		close(release)
		settleForm(tester)
		if save.Phase() != kit.SubmitFailed || !errors.Is(save.Err(), failure) {
			test.Fatal("stale success replaced the submission failure")
		}
		name.Set("ready")
		tester.Frame()
		save.Submit()
		tester.Frame()
		settleForm(tester)
		if save.Phase() != kit.SubmitSucceeded || save.Err() != nil {
			test.Fatal("corrected retry did not succeed")
		}
	})
}

func TestSubmissionCancelAndRetrySameSnapshot(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		name := ui.NewSignal("Ada")
		started := make(chan context.Context, 2)
		var save *kit.Submission
		tester := ui.NewTesterWith(func() {
			form := kit.NewForm(kit.NewField(name, requiredName))
			save = kit.NewSubmission(form, name.Get, func(ctx context.Context, value string) error {
				started <- ctx
				<-ctx.Done()
				return ctx.Err()
			})
		}, 320, 120, ui.TesterOptions{})
		checkRetained(test, tester)
		save.Submit()
		tester.Frame()
		first := <-started
		save.Cancel()
		if save.Phase() != kit.SubmitIdle || !save.Submit() {
			test.Fatal("canceled request prevented immediate retry")
		}
		tester.Frame()
		second := <-started
		settleForm(tester)
		if first.Err() == nil || second.Err() != nil || save.Phase() != kit.SubmitRunning || save.Err() != nil {
			test.Fatal("cancellation leaked into the retry")
		}
		save.Cancel()
		tester.Frame()
		settleForm(tester)
		if second.Err() == nil || save.Phase() != kit.SubmitIdle {
			test.Fatal("canceled request published its result")
		}
	})
}
