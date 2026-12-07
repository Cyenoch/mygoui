package color

import (
	"testing"

	"github.com/Cyenoch/mygoui/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TestColorPickerDismissalReturnsToTrigger checks the picker's panel:
// opening it moves focus in, and Escape closes it with focus back on the
// trigger, which reports whether the panel shows.
func TestColorPickerDismissalReturnsToTrigger(t *testing.T) {
	s := NewColorState(style.Hex("#ff0000"))
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme.Apply()
		ColorPicker(ColorPickerOptions{Label: "Fill", State: s, Open: open})
	}, 520, 760)
	expanded := func() bool {
		a, ok := tt.AccessByRole(ui.RoleColorWell, "Fill")
		if !ok {
			t.Fatal("the trigger is not a color well named Fill")
		}
		return a.Expanded
	}

	if err := tt.Click("Fill"); err != nil {
		t.Fatal(err)
	}
	if !open.Peek() || !expanded() {
		t.Fatal("the trigger did not open the panel")
	}
	if !tt.Focused("Color area") {
		t.Fatal("opening did not move focus into the panel")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if open.Peek() || expanded() || !tt.Focused("Fill") {
		t.Fatalf("Escape: open %v, focus on trigger %v", open.Peek(), tt.Focused("Fill"))
	}
	if s.Value != style.Hex("#ff0000") {
		t.Fatalf("dismissing changed the color to %v", s.Value)
	}
}
