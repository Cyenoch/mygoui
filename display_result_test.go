package mygoui_test

import (
	"testing"

	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/theme"
	"github.com/egoist/mygo/ui"
)

// TestResultShowsOutcomeAndActions pins the outcome page: a bare status is
// only its icon, and caller copy and actions appear and work.
func TestResultShowsOutcomeAndActions(t *testing.T) {
	retried := 0
	detailed := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		ui.Dynamic(func() {
			o := mygoui.ResultOptions{Status: mygoui.ColorDanger}
			if detailed.Get() {
				o.Title, o.Description = "Payment failed", "The card was declined."
				o.Actions = func() {
					mygoui.Button(mygoui.ButtonOptions{Label: "Retry", OnClick: func() { retried++ }})
				}
				o.Content = func() { ui.Text("Code 402") }
			}
			mygoui.Result(o).Label("Outcome")
		})
	}, 480, 400)
	// A bare status names the result and its status, nothing more.
	if got := tt.Texts(); len(got) != 2 {
		t.Fatalf("a bare status shows %v", got)
	}
	detailed.Set(true)
	tt.Frame()
	for _, text := range []string{"Payment failed", "The card was declined.", "Code 402"} {
		if !tt.HasText(text) {
			t.Fatalf("result shows %v, want %q", tt.Texts(), text)
		}
	}
	title, action, detail := findRect(t, tt, "Payment failed"), findRect(t, tt, "Retry"), findRect(t, tt, "Code 402")
	if title.Y >= action.Y || action.Y >= detail.Y {
		t.Fatalf("order: title=%+v action=%+v detail=%+v", title, action, detail)
	}
	if err := tt.Click("Retry"); err != nil {
		t.Fatal(err)
	}
	if retried != 1 {
		t.Fatalf("action fired %d times", retried)
	}
}
