package form

import (
	"testing"
	"time"

	"github.com/Cyenoch/mygoui/list"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Checked choice controls use the primary face immediately, including when
// reduced motion is enabled.
func TestChoiceFacesUsePrimary(t *testing.T) {
	for _, reduce := range []bool{false, true} {
		checked := ui.NewSignal(false)
		var colors theme.Palette
		tt := ui.NewTester(func() {
			c := ui.Current()
			theme.ApplyMode(false)
			colors = theme.Colors()
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Background(func() s.Color { return theme.ColorsFor(c).Background })).Children(func() {
				Checkbox(CheckboxOptions{Checked: checked, Label: "Accept"})
			})
		}, 400, 140)
		if reduce {
			tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
		}
		row, _ := tt.Find("Accept")
		if err := tt.Click("Accept"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(200 * time.Millisecond)
		x, y := int(row.X)+8, int(row.Y+(row.H-16)/2)+13
		wantFormHoverPixel(t, tt.Image(), x, y, colors.Primary, "checked face")
	}
}

// TestSwitchThumbSlidesAndSettles checks the thumb travel reaches the
// far end and reduced motion arrives there at once.
func TestSwitchThumbSlidesAndSettles(t *testing.T) {
	for _, reduce := range []bool{false, true} {
		name := "motion"
		if reduce {
			name = "reduced motion"
		}
		t.Run(name, func(t *testing.T) {
			var colors theme.Palette
			on := ui.NewSignal(false)
			tt := ui.NewTester(func() {
				c := ui.Current()
				theme.ApplyMode(false)
				colors = theme.Colors()
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Background(func() s.Color { return theme.ColorsFor(c).Background })).Children(func() {
					Switch(SwitchOptions{On: on, Label: "Wifi"})
				})
			}, 400, 140)
			if reduce {
				tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
			}

			row, ok := tt.Find("Wifi")
			if !ok {
				t.Fatal("switch missing")
			}
			// Inside the thumb's resting place, left of its settled track position.
			x, y := int(row.X)+9, int(row.Y+row.H/2)
			wantFormHoverPixel(t, tt.Image(), x, y, s.RGB(255, 255, 255),
				"thumb at rest")

			if err := tt.Click("Wifi"); err != nil {
				t.Fatal(err)
			}
			if reduce {
				// Reduced motion moves the thumb to the end at once; color fades settle after Motion().State.
				wantFormHoverPixel(t, tt.Image(), int(row.X)+20, y, s.RGB(255, 255, 255),
					"reduced motion thumb at end")
				tt.Advance(theme.Motion().State)
				wantFormHoverPixel(t, tt.Image(), x, y, colors.Primary,
					"reduced motion track")
				return
			}
			wantFormHoverPixel(t, tt.Image(), x, y, s.RGB(255, 255, 255),
				"thumb before it slides")
			tt.Advance(400 * time.Millisecond)
			wantFormHoverPixel(t, tt.Image(), x, y, colors.Primary,
				"settled track under the thumb's old place")
		})
	}
}

// The track's colour settles with the thumb, in the shared State duration.
func TestSwitchTrackSettlesWithTheThumb(t *testing.T) {
	var colors theme.Palette
	on := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		c := ui.Current()
		theme.ApplyMode(false)
		colors = theme.Colors()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Background(func() s.Color { return theme.ColorsFor(c).Background })).Children(func() {
			Switch(SwitchOptions{On: on, Label: "Wifi"})
		})
	}, 400, 140)
	row, ok := tt.Find("Wifi")
	if !ok {
		t.Fatal("switch missing")
	}
	if err := tt.Click("Wifi"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(theme.Motion().State)
	x, y := int(row.X)+5, int(row.Y+row.H/2)
	// Exact: the last part of a longer fade differs by a few levels only.
	if got := tt.Image().RGBAAt(x, y); got.R != colors.Primary.R || got.G != colors.Primary.G || got.B != colors.Primary.B {
		t.Fatalf("track when the thumb arrives = %v, want %v", got, colors.Primary)
	}
}

// TestSelectKeyboardCommitReturnsFocus checks the popup takes the keyboard
// after the trigger opens it and returns focus to the trigger on a choice.
func TestSelectKeyboardCommitReturnsFocus(t *testing.T) {
	state := &SelectState{}
	items := []list.ListBoxItem{
		{Key: "a", Label: "Alpha"},
		{Key: "b", Label: "Beta"},
	}
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		Select(SelectOptions{
			Label: "Fruit", Placeholder: "Pick a fruit",
			Items: items, State: state,
		})
	}, 360, 480)

	if err := tt.Click("Pick a fruit"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !state.Open() {
		t.Fatal("the trigger did not open the popup")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if state.List.SelectedKey() != "a" || state.Open() {
		t.Fatalf("keyboard commit: key %q, open %v", state.List.SelectedKey(), state.Open())
	}
	tt.Frame()
	if !state.Trigger.Focused() {
		t.Fatal("focus did not return to the trigger after the choice")
	}
}

// TestSelectDisabledDoesNotOpen checks that a disabled trigger ignores presses.
func TestSelectDisabledDoesNotOpen(t *testing.T) {
	state := &SelectState{}
	items := []list.ListBoxItem{{Key: "a", Label: "Alpha"}}
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		Select(SelectOptions{
			Label: "Fruit", Placeholder: "Pick a fruit",
			Items: items, State: state, Disabled: true,
		})
	}, 360, 480)
	if err := tt.Click("Pick a fruit"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if state.Open() {
		t.Fatal("a disabled select opened its popup")
	}
}

// TestComboBoxFilterFoldsCaseAndNewOptions checks the default filter ignores
// case, handles a non-ASCII label, and picks up replaced options.
func TestComboBoxFilterFoldsCaseAndNewOptions(t *testing.T) {
	state := &ComboBoxState{}
	items := ui.NewSignalFunc([]list.ListBoxItem{
		{Key: "a", Label: "Alpha"},
		{Key: "b", Label: "Beta"},
		{Key: "c", Label: "Bogotá"},
	}, nil)
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		ComboBox(ComboBoxOptions{
			Label: "Language", Placeholder: "Pick a language",
			ItemsFunc: items.Get, State: state,
		})
	}, 360, 520)

	if err := tt.Click("Language"); err != nil {
		t.Fatal(err)
	}
	tt.Type("al")
	tt.Frame()
	if !tt.HasText("Alpha") {
		t.Fatalf("a lowercase query did not match its label: %q", tt.Texts())
	}
	if tt.HasText("Beta") {
		t.Fatalf("a non-matching option stayed in the list: %q", tt.Texts())
	}

	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("BOG")
	tt.Frame()
	if !tt.HasText("Bogotá") {
		t.Fatalf("a non-ASCII label did not match BOG: %q", tt.Texts())
	}

	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("alp")
	tt.Frame()
	if !tt.HasText("Alpha") {
		t.Fatalf("the old options did not match alp: %q", tt.Texts())
	}

	items.Set([]list.ListBoxItem{
		{Key: "d", Label: "Alpaca"},
		{Key: "e", Label: "Beaver"},
		{Key: "f", Label: "Bison"},
	})
	tt.Frame()
	if !tt.HasText("Alpaca") {
		t.Fatalf("replaced options were not filtered: %q", tt.Texts())
	}
	if tt.HasText("Alpha") {
		t.Fatalf("the old filtered result survived the option change: %q", tt.Texts())
	}
}
