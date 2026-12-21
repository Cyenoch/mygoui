package uiarc_test

import (
	"testing"
	"time"

	kit "github.com/Cyenoch/mygoui/uiarc"
	style "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestTextInputEditing(t *testing.T) {
	name := ui.NewSignal("")
	locked := ui.NewSignal(false)
	var submitted string
	tester := ui.NewTesterWith(func() {
		kit.TextInput(name, kit.InputOptions{Label: "Project", Placeholder: "Name", Style: []style.Attr{style.Width(180)}}).
			ReadOnly(locked).OnSubmit(func() { submitted = name.Peek() })
	}, 320, 120, ui.TesterOptions{})
	checkRetained(t, tester)
	if field, ok := tester.AccessByRole(ui.RoleTextField, "Project"); !ok || field.Placeholder != "Name" || field.Bounds.W != 180 {
		t.Fatalf("unexpected field: %+v", field)
	}
	if err := tester.Focus("Project"); err != nil {
		t.Fatal(err)
	}
	tester.Type("東京")
	tester.Key(0, ui.KeyEnter)
	locked.Set(true)
	tester.Frame()
	tester.Type("!")
	if submitted != "東京" || name.Peek() != submitted {
		t.Fatal("submit or read-only editing failed")
	}
}

func TestSearchClearsBeforeEscapeBubbles(t *testing.T) {
	query := ui.NewSignal("")
	locked := ui.NewSignal(false)
	var escaped bool
	tester := ui.NewTesterWith(func() {
		ui.Column().OnKey(func(key ui.KeyEvent) bool {
			escaped = key.Key == ui.KeyEscape
			return escaped
		}).Children(func() {
			kit.SearchInput(query, kit.InputOptions{Label: "Filter"}).ReadOnly(locked)
		})
	}, 320, 120, ui.TesterOptions{})
	checkRetained(t, tester)
	if field, ok := tester.AccessByRole(ui.RoleTextField, "Filter"); !ok || !field.Search {
		t.Fatal("not a search field")
	}
	if err := tester.Focus("Filter"); err != nil {
		t.Fatal(err)
	}
	tester.Type("north")
	tester.Key(0, ui.KeyEscape)
	if escaped || query.Peek() != "" || !tester.Focused("Filter") {
		t.Fatal("first Escape should only clear the search")
	}
	tester.Key(0, ui.KeyEscape)
	if !escaped {
		t.Fatal("empty search swallowed Escape")
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	if query.Peek() != "north" {
		t.Fatal("clear was not undoable")
	}
	locked.Set(true)
	tester.Frame()
	tester.Key(0, ui.KeyEscape)
	if query.Peek() != "north" {
		t.Fatal("cleared a read-only query")
	}
}

func TestPasswordRevealCentersInTallInput(t *testing.T) {
	tester := ui.NewTesterWith(func() {
		kit.PasswordInput(ui.NewSignal(""), kit.PasswordOptions{
			InputOptions: kit.InputOptions{Label: "Password", Style: []style.Attr{style.Height(52)}},
			Reveal:       kit.Override{Style: []style.Attr{style.Size(24)}},
		})
	}, 320, 120, ui.TesterOptions{})
	checkRetained(t, tester)
	field, foundField := tester.Find("Password")
	reveal, foundReveal := tester.Find("Show password")
	if !foundField || !foundReveal || field.H != 50 || reveal.H != 24 || field.Center().Y != reveal.Center().Y {
		t.Fatalf("expected centered reveal button inside 52px shell, got field %v and button %v", field, reveal)
	}
}

func TestPasswordRevealPreservesAutofill(t *testing.T) {
	for _, kind := range []ui.AutofillKind{ui.AutofillNone, ui.AutofillNewPassword, ui.AutofillPassword} {
		tt := ui.NewTester(func() {
			kit.PasswordInput(ui.NewSignal(""), kit.PasswordOptions{
				InputOptions: kit.InputOptions{Label: "Password"},
			}).Autofill(kind)
		}, 320, 120)
		checkRetained(t, tt)
		if err := tt.Focus("Password"); err != nil {
			t.Fatal(err)
		}
		for range 2 {
			if err := tt.Click("Show password"); err != nil {
				t.Fatal(err)
			}
		}
		if got := tt.TextInputState().Traits.Autofill; got != kind {
			t.Errorf("after hiding password got autofill %v, want %v", got, kind)
		}
	}
}

func TestPasswordRevealKeepsEditor(t *testing.T) {
	value := ui.NewSignal("sample")
	tester := ui.NewTesterWith(func() {
		kit.PasswordInput(value, kit.PasswordOptions{
			InputOptions: kit.InputOptions{Label: "Password"},
			Reveal:       kit.Override{Content: kit.Slot{Render: func() ui.Element { return ui.Text("+") }}},
		})
	}, 320, 120, ui.TesterOptions{})
	checkRetained(t, tester)
	if err := tester.Focus("Password"); err != nil {
		t.Fatal(err)
	}
	tester.SetClipboard("unchanged")
	tester.Key(ui.Cmd, ui.KeyA)
	tester.Key(ui.Cmd, ui.KeyC)
	if tester.Clipboard() != "unchanged" {
		t.Fatal("masked password copied")
	}
	before := tester.Stats().Made
	for step, revealed := range []bool{false, true, false} {
		if step > 0 {
			if err := tester.Click("Show password"); err != nil {
				t.Fatal(err)
			}
		}
		field, found := tester.AccessByRole(ui.RoleTextField, "Password")
		toggle, ok := tester.AccessByRole(ui.RoleToggleButton, "Show password")
		if !found || !ok || toggle.Checked != revealed || field.Password == revealed || !field.Focused || (field.Value == value.Peek()) != revealed {
			t.Fatalf("password visibility or accessibility mismatch, revealed=%v", revealed)
		}
		if tester.Stats().Made != before {
			t.Fatal("reveal remounted the editor")
		}
	}
}

func TestTextAreaKeepsLineBreaks(t *testing.T) {
	value := ui.NewSignal("")
	tester := ui.NewTesterWith(func() {
		kit.TextArea(value, kit.InputOptions{Label: "Notes"}).Lines(1, 4)
	}, 300, 240, ui.TesterOptions{})
	checkRetained(t, tester)
	if err := tester.Focus("Notes"); err != nil {
		t.Fatal(err)
	}
	tester.Type("One")
	tester.Key(0, ui.KeyEnter)
	tester.Type("Two")
	if field, ok := tester.AccessByRole(ui.RoleTextField, "Notes"); !ok || !field.Multiline || value.Peek() != "One\nTwo" {
		t.Fatal("multiline editing failed")
	}
}

func BenchmarkRetainedTextInput(bench *testing.B) {
	value := ui.NewSignal("")
	tester := ui.NewTesterWith(func() {
		kit.TextInput(value, kit.InputOptions{Label: "Name"})
	}, 300, 100, ui.TesterOptions{ReduceMotion: true})
	bench.Cleanup(tester.Close)
	if err := tester.Focus("Name"); err != nil {
		bench.Fatal(err)
	}
	bench.ReportAllocs()
	for bench.Loop() {
		tester.Type("a")
		tester.Key(0, ui.KeyBackspace)
	}
}

func TestInputsUseNeutralFocusBordersAndFlexSearchClear(t *testing.T) {
	for _, isDark := range []bool{false, true} {
		tokens := kit.Palette(isDark, kit.Violet)
		text := ui.NewSignal("")
		query := ui.NewSignal("")
		notes := ui.NewSignal("")
		tester := ui.NewTesterWith(func() {
			kit.ThemeScope(tokens.Theme(), func() {
				ui.Column().Style(style.Width(320), style.Padding(16), style.Gap(12)).Children(func() {
					kit.TextInput(text, kit.InputOptions{Label: "Title", Placeholder: "Title"})
					kit.SearchInput(query, kit.InputOptions{Label: "Find", Placeholder: "Find"})
					kit.TextArea(notes, kit.InputOptions{Label: "Notes", Placeholder: "Notes"})
				})
			})
		}, 360, 320, ui.TesterOptions{ReduceMotion: true})
		checkRetained(t, tester)

		titleBox, _ := tester.Find("Title")
		notesBox, _ := tester.Find("Notes")
		if titleBox.H != kit.ControlHeights.Medium {
			t.Fatalf("dark=%v: TextInput height=%v, want %v", isDark, titleBox.H, kit.ControlHeights.Medium)
		}
		if notesBox.H < 110 {
			t.Fatalf("dark=%v: TextArea height=%v, want >= 110", isDark, notesBox.H)
		}
		// Resting border is BorderStrong, never purple.
		checkColor(t, tester, int(titleBox.Center().X), int(titleBox.Y), tokens.BorderStrong)

		if err := tester.Focus("Title"); err != nil {
			t.Fatal(err)
		}
		tester.Advance(time.Second)
		checkColor(t, tester, int(titleBox.Center().X), int(titleBox.Y), tokens.Foreground)

		if err := tester.Focus("Find"); err != nil {
			t.Fatal(err)
		}
		tester.Type("arc")
		if err := tester.Click("Clear"); err != nil {
			t.Fatal(err)
		}
		if query.Peek() != "" {
			t.Fatalf("Clear button did not clear search query: %q", query.Peek())
		}
	}
}

func TestSearchInputReadOnlyAndDisabledClear(t *testing.T) {
	roQuery := ui.NewSignal("keep-ro")
	disQuery := ui.NewSignal("keep-dis")
	tester := ui.NewTesterWith(func() {
		ui.Column().Style(style.Width(320), style.Padding(16), style.Gap(12)).Children(func() {
			kit.SearchInput(roQuery, kit.InputOptions{Label: "RO Search"}).ReadOnly(true)
			kit.SearchInput(disQuery, kit.InputOptions{Label: "Disabled Search"}).Disabled(true)
		})
	}, 360, 180, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)

	// Unfocused read-only Clear must not modify query; focused read-only Clear must not either.
	roClear, ok := tester.Find("Clear")
	if !ok {
		t.Fatal("missing Clear button")
	}
	tester.ClickAt(roClear.Center())
	tester.Frame()
	if roQuery.Peek() != "keep-ro" {
		t.Fatalf("read-only unfocused Clear modified query to %q", roQuery.Peek())
	}
	tester.ClickAt(roClear.Center())
	tester.Frame()
	if roQuery.Peek() != "keep-ro" {
		t.Fatalf("read-only focused Clear modified query to %q", roQuery.Peek())
	}

	// Disabled SearchInput must not clear via Clear button click.
	if disBox, ok := tester.Find("Disabled Search"); ok {
		tester.ClickAt(ui.Point{X: roClear.Center().X, Y: disBox.Center().Y})
		tester.Frame()
	}
	if disQuery.Peek() != "keep-dis" {
		t.Fatalf("disabled Clear modified query to %q", disQuery.Peek())
	}
}

func TestSearchInputCustomClearLabel(t *testing.T) {
	q := ui.NewSignal("hello")
	tester := ui.NewTesterWith(func() {
		kit.SearchInput(q, kit.InputOptions{
			Label:      "搜索",
			ClearLabel: "清空搜索",
		})
	}, 320, 100, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	tester.Frame()

	if _, ok := tester.Find("清空搜索"); !ok {
		t.Fatalf("expected custom ClearLabel 清空搜索 to be accessible")
	}
	if err := tester.Click("清空搜索"); err != nil {
		t.Fatal(err)
	}
	if q.Peek() != "" {
		t.Fatalf("expected custom clear button to clear query, got %q", q.Peek())
	}
}

func TestSearchInputClearHitSlop(t *testing.T) {
	q := ui.NewSignal("hello")
	tester := ui.NewTesterWith(func() {
		kit.SearchInput(q, kit.InputOptions{Label: "Find", Style: []style.Attr{style.Width(240)}})
	}, 280, 80, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	tester.Frame()

	clearBox, ok := tester.Find("Clear")
	if !ok {
		t.Fatal("missing Clear button")
	}
	tester.ClickAt(ui.Point{X: clearBox.Center().X, Y: clearBox.Y - 2})
	tester.Frame()
	if q.Peek() != "" {
		t.Fatalf("expected HitSlop above Clear button to clear query, got %q", q.Peek())
	}
}

func TestOTPInputNativeMaskedEditingAndSubmit(t *testing.T) {
	value := ui.NewSignal("")
	var completed []string
	submitted := ""
	tt := ui.NewTester(func() {
		kit.OTPInput(value, kit.OTPInputOptions{
			Label: "Code", Length: 6, Groups: []int{2, 2}, Alphanumeric: true, Masked: true,
			OnComplete: func(code string) { completed = append(completed, code) },
			OnSubmit:   func() { submitted = value.Peek() },
		})
	}, 320, 120)
	defer tt.Close()
	checkRetained(t, tt)
	if err := tt.Focus("Code"); err != nil {
		t.Fatal(err)
	}
	if traits := tt.TextInputState().Traits; traits.Autofill != ui.AutofillOneTimeCode || traits.Keyboard != ui.KeyboardDefault {
		t.Fatalf("native traits: %+v", traits)
	}
	for _, raw := range []string{"Ａ１-ｂ2", "xY-34"} {
		tt.SetClipboard(raw)
		tt.Key(ui.Cmd, ui.KeyV)
	}
	if len(completed) != 2 || completed[0] != "A1b2" || completed[1] != "xY34" {
		t.Fatalf("unexpected completion sequence %v", completed)
	}
	tt.Key(0, ui.KeyLeft)
	tt.Type("Z")
	tt.Key(0, ui.KeyEnter)
	if submitted != "xYZ4" {
		t.Fatalf("submitted %q after caret edit", submitted)
	}
	tt.SetClipboard("unchanged")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Key(ui.Cmd, ui.KeyC)
	if tt.Clipboard() != "unchanged" {
		t.Fatal("copied masked code")
	}
	value.Set("0000")
	tt.Frame()
	if len(completed) != 2 {
		t.Fatalf("unexpected completions %v", completed)
	}
}
