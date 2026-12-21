package headless

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestNumberFieldDisplayedPrecision(t *testing.T) {
	value := ui.NewSignal(268.14)
	tt := ui.NewTester(func() {
		field := NumberField(value, 1, 5000, .5, NumberFieldOptions{
			NumberInputMode: true,
			OnCommit:        func(v float64) { t.Fatalf("programmatic change committed %v", v) },
		})
		field.Root.Children(func() {
			field.Input().Label("Limit price")
			ui.Text(field.Draft)
		})
	}, 240, 100)
	defer tt.Close()
	if value.Peek() != 268.1 || !tt.HasExactText("268.1") {
		t.Fatalf("mount: value %v, text %v", value.Peek(), tt.Texts())
	}
	value.Set(212.06)
	tt.Frame()
	if value.Peek() != 212.1 || !tt.HasExactText("212.1") {
		t.Fatalf("replacement: value %v, text %v", value.Peek(), tt.Texts())
	}
	value.Set(212.14)
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleTextField, "Limit price")
	if !ok || info.Now != 212.1 || value.Peek() != 212.1 || !tt.HasExactText("212.1") {
		t.Fatalf("same text: model %v, accessible %v, text %v", value.Peek(), info.Now, tt.Texts())
	}
}

func TestNumberFieldFixedEnter(t *testing.T) {
	value := ui.NewSignal(1.0)
	var events []string
	tt := ui.NewTester(func() {
		field := NumberField(value, 0, 10, .1, NumberFieldOptions{
			NumberInputMode: true,
			OnCommit: func(v float64) {
				if v != 2.6 {
					t.Fatalf("commit %v", v)
				}
				events = append(events, "commit")
			},
		})
		input := field.Input()
		input.Label("Amount")
		input.OnSubmit(func() {
			events = append(events, "submit "+field.Draft())
		})
		ui.ButtonBase().Label("Outside").Style(s.Size(32))
	}, 240, 100)
	defer tt.Close()
	defer checkInputBindings(t, tt)
	if err := tt.Focus("Amount"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("2.56")
	tt.Key(0, ui.KeyEnter)
	if err := tt.Focus("Outside"); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(events, []string{"commit", "submit 2.6"}) {
		t.Fatalf("events %v", events)
	}
}

func TestNumberFieldFixedNarrowRange(t *testing.T) {
	value := ui.NewSignal(.25)
	tt := ui.NewTester(func() {
		field := NumberField(value, .2, .4, 1, NumberFieldOptions{NumberInputMode: true})
		field.Stepper().Label("Amount").Children(func() {
			field.Decrement().Style(s.Size(32))
			field.Increment().Style(s.Size(32))
		})
		ui.Text(field.Draft)
	}, 240, 150)
	defer tt.Close()
	defer checkInputBindings(t, tt)
	if err := tt.Focus("Amount"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyUp)
	if value.Peek() != .4 || !tt.HasExactText("0.4") {
		t.Fatalf("up %v, text %v", value.Peek(), tt.Texts())
	}
	tt.Key(0, ui.KeyDown)
	if value.Peek() != .2 || !tt.HasExactText("0.2") {
		t.Fatalf("down %v, text %v", value.Peek(), tt.Texts())
	}
	if err := tt.Click("Increase"); err != nil {
		t.Fatal(err)
	}
	if value.Peek() != .4 {
		t.Fatalf("increase %v", value.Peek())
	}
}

func TestNumberFieldEditModes(t *testing.T) {
	for _, tc := range []struct {
		name                    string
		fixed                   bool
		typed, stepped, blurred float64
	}{
		{"default", false, 2.56, 2.66, 9.75},
		{"number input", true, 2.6, 2.7, 2.7},
	} {
		t.Run(tc.name, func(t *testing.T) {
			value := ui.NewSignal(1.0)
			var commits []float64
			tt := ui.NewTester(func() {
				field := NumberField(value, .25, 9.75, .1, NumberFieldOptions{
					NumberInputMode: tc.fixed,
					OnCommit:        func(v float64) { commits = append(commits, v) },
				})
				field.Root.Children(func() {
					field.Input().Label("Amount")
					ui.Text(field.Draft)
					field.Increment().Style(s.Size(32))
				})
				ui.ButtonBase().Label("Outside").Style(s.Size(32))
			}, 300, 200)
			defer tt.Close()
			if err := tt.Focus("Amount"); err != nil {
				t.Fatal(err)
			}
			tt.Key(ui.Cmd, ui.KeyA)
			tt.Type("2.56")
			if value.Peek() != tc.typed || !tt.HasExactText("2.56") {
				t.Fatalf("typed %v, draft %v", value.Peek(), tt.Texts())
			}
			if err := tt.Click("Increase"); err != nil {
				t.Fatal(err)
			}
			if value.Peek() != tc.stepped || len(commits) == 0 || commits[len(commits)-1] != tc.stepped {
				t.Fatalf("step %v, commits %v", value.Peek(), commits)
			}
			if tc.fixed && !tt.Focused("Amount") {
				t.Fatal("step button took focus")
			}
			if err := tt.Focus("Amount"); err != nil {
				t.Fatal(err)
			}
			tt.Key(ui.Cmd, ui.KeyA)
			tt.Type("99")
			if err := tt.Click("Outside"); err != nil {
				t.Fatal(err)
			}
			if value.Peek() != tc.blurred || commits[len(commits)-1] != tc.blurred {
				t.Fatalf("blur %v, commits %v", value.Peek(), commits)
			}
			value.Set(3.5)
			tt.Frame()
			if !tt.HasExactText("3.5") {
				t.Fatalf("stale draft %v", tt.Texts())
			}
		})
	}
}
