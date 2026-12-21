package headless

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestFieldsetAccessibleNameAndDisabled(t *testing.T) {
	disabled := ui.NewSignal(false)
	company := ui.NewSignal("")
	tax := ui.NewSignal("")

	tt := ui.NewTester(func() {
		fs := Fieldset("Billing details")
		fs.Root.Disabled(disabled).Children(func() {
			fs.Legend()
			Input(company).Label("Company")
			Input(tax).Label("Tax ID")
		})
	}, 400, 300)

	// Group itself owns the legend name; child inputs keep their own names.
	if _, ok := tt.AccessByRole(ui.RoleGroup, "Billing details"); !ok {
		t.Fatalf("expected RoleGroup named %q", "Billing details")
	}
	cInfo, ok := tt.AccessByRole(ui.RoleTextField, "Company")
	if !ok {
		t.Fatalf("expected child Company input to retain its own name")
	}
	if cInfo.Disabled {
		t.Fatalf("expected Company input enabled initially")
	}

	// Disabling Fieldset.Root disables descendant inputs and prevents focus.
	disabled.Set(true)
	tt.Frame()
	cInfo, _ = tt.AccessByRole(ui.RoleTextField, "Company")
	tInfo, _ := tt.AccessByRole(ui.RoleTextField, "Tax ID")
	if !cInfo.Disabled || !tInfo.Disabled {
		t.Fatalf("expected descendant inputs disabled when Fieldset.Root is disabled")
	}
	_ = tt.Focus("Company")
	tt.Frame()
	cInfo, _ = tt.AccessByRole(ui.RoleTextField, "Company")
	if cInfo.Focused {
		t.Fatalf("expected disabled input not to be focused")
	}
}
