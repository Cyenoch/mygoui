package headless

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestInputBehavior(t *testing.T) {
	val := ui.NewSignal("")
	readOnly := ui.NewSignal(false)
	changes := 0

	tt := ui.NewTester(func() {
		Input(val).ReadOnly(readOnly).OnChange(func() { changes++ }).Label("Name")
	}, 400, 200)

	if err := tt.Focus("Name"); err != nil {
		t.Fatalf("focus Name: %v", err)
	}
	tt.Type("Ada")
	tt.Frame()
	if val.Peek() != "Ada" || changes != 1 {
		t.Fatalf("expected Ada / 1 change, got %q / %d", val.Peek(), changes)
	}

	// Programmatic update does not trigger OnChange.
	val.Set("Grace")
	tt.Frame()
	if changes != 1 {
		t.Fatalf("expected programmatic Set not to fire OnChange, got %d", changes)
	}

	// ReadOnly blocks user edits.
	readOnly.Set(true)
	tt.Frame()
	tt.Type("!")
	tt.Frame()
	if val.Peek() != "Grace" {
		t.Fatalf("expected ReadOnly to keep Grace, got %q", val.Peek())
	}
}

func TestNumberFieldStepKeyboardBlurAndReadOnly(t *testing.T) {
	val := ui.NewSignal(5.0)
	readOnly := ui.NewSignal(false)
	var commits []float64

	tt := ui.NewTester(func() {
		nf := NumberField(val, 0, 20, 1, NumberFieldOptions{
			SmallStep: 0.5,
			LargeStep: 5,
			ReadOnly:  readOnly,
			OnCommit:  func(v float64) { commits = append(commits, v) },
		})
		nf.Root.Children(func() {
			nf.Group().Children(func() {
				nf.Decrement().Style(s.Width(24), s.Height(24))
				nf.Input().Label("Quantity")
				nf.Increment().Style(s.Width(24), s.Height(24))
			})
		})
		ui.ButtonBase().Label("Blur").Style(s.Width(60), s.Height(24))
	}, 400, 200)

	info, ok := tt.AccessByRole(ui.RoleTextField, "Quantity")
	if !ok {
		t.Fatalf("expected Quantity input")
	}
	if info.RoleDescription != "Number field" || info.Min != 0 || info.Max != 20 || info.Step != 1 {
		t.Fatalf("unexpected number field access info: %+v", info)
	}

	// Increment and Decrement buttons step and commit.
	if err := tt.Click("Increase"); err != nil {
		t.Fatalf("click Increase: %v", err)
	}
	tt.Frame()
	if val.Peek() != 6 || len(commits) != 1 || commits[0] != 6 {
		t.Fatalf("expected 6 committed once, got %v / %v", val.Peek(), commits)
	}

	// Keyboard stepping: Up, Alt+Up (small), Shift+Up (large), Home, End.
	if err := tt.Focus("Quantity"); err != nil {
		t.Fatalf("focus Quantity: %v", err)
	}
	tt.Key(0, ui.KeyUp)
	tt.Frame()
	if val.Peek() != 7 {
		t.Fatalf("expected 7 after KeyUp, got %v", val.Peek())
	}
	tt.Key(ui.Alt, ui.KeyUp)
	tt.Frame()
	if val.Peek() != 7.5 {
		t.Fatalf("expected 7.5 after Alt+KeyUp, got %v", val.Peek())
	}
	tt.Key(ui.Shift, ui.KeyUp)
	tt.Frame()
	if val.Peek() != 12.5 {
		t.Fatalf("expected 12.5 after Shift+KeyUp, got %v", val.Peek())
	}
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	if val.Peek() != 20 {
		t.Fatalf("expected 20 after KeyEnd, got %v", val.Peek())
	}
	inc, _ := tt.AccessByRole(ui.RoleButton, "Increase")
	if !inc.Disabled {
		t.Fatalf("expected Increase disabled at max")
	}
	tt.Key(0, ui.KeyHome)
	tt.Frame()
	if val.Peek() != 0 {
		t.Fatalf("expected 0 after KeyHome, got %v", val.Peek())
	}
	dec, _ := tt.AccessByRole(ui.RoleButton, "Decrease")
	if !dec.Disabled {
		t.Fatalf("expected Decrease disabled at min")
	}

	// Button click + blur must not double-commit.
	beforeCommits := len(commits)
	if err := tt.Click("Increase"); err != nil {
		t.Fatalf("click Increase: %v", err)
	}
	tt.Frame()
	if err := tt.Click("Blur"); err != nil {
		t.Fatalf("click Blur: %v", err)
	}
	tt.Frame()
	if len(commits) != beforeCommits+1 {
		t.Fatalf("expected single commit after button click + blur, got %d new commits (%v)", len(commits)-beforeCommits, commits[beforeCommits:])
	}

	// ReadOnly blocks button stepping and keyboard stepping.
	readOnly.Set(true)
	tt.Frame()
	tt.Focus("Quantity")
	tt.Key(0, ui.KeyUp)
	tt.Frame()
	if val.Peek() != 1 {
		t.Fatalf("expected ReadOnly to keep value 1, got %v", val.Peek())
	}
	inc, _ = tt.AccessByRole(ui.RoleButton, "Increase")
	if !inc.Disabled {
		t.Fatalf("expected Increase disabled while ReadOnly")
	}
}

func TestNumberFieldAllowOutOfRangeAndWheelScrub(t *testing.T) {
	val := ui.NewSignal(5.0)
	var committed float64
	var rect ui.Rect

	tt := ui.NewTester(func() {
		nf := NumberField(val, 0, 10, 1, NumberFieldOptions{
			AllowOutOfRange: true,
			AllowWheelScrub: true,
			OnCommit:        func(v float64) { committed = v },
		})
		nf.Root.Children(func() {
			nf.Input().Label("Score")
		})
		ui.ButtonBase().Label("Out").Style(s.Width(60), s.Height(24))
	}, 400, 200)

	rect, _ = tt.Find("Score")
	if err := tt.Focus("Score"); err != nil {
		t.Fatalf("focus Score: %v", err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("25")
	tt.Frame()
	if val.Peek() != 25 {
		t.Fatalf("expected AllowOutOfRange to accept 25, got %v", val.Peek())
	}
	if err := tt.Click("Out"); err != nil {
		t.Fatalf("click Out: %v", err)
	}
	tt.Frame()
	if val.Peek() != 25 || committed != 25 {
		t.Fatalf("expected blur to keep and commit 25, got val=%v committed=%v", val.Peek(), committed)
	}

	// Wheel scrubbing while focused steps value (negative DY scrolls up = increment).
	tt.Focus("Score")
	val.Set(5)
	tt.Frame()
	tt.Scroll(ui.Point{X: rect.X + rect.W/2, Y: rect.Y + rect.H/2}, 0, -40)
	tt.Frame()
	if val.Peek() != 6 {
		t.Fatalf("expected wheel up to increment to 6, got %v", val.Peek())
	}
}

func TestNumberFieldScrubArea(t *testing.T) {
	val := ui.NewSignal(10.0)
	scrubbing := ui.NewSignal(false)
	var committed float64

	tt := ui.NewTester(func() {
		nf := NumberField(val, math.Inf(-1), math.Inf(1), 1, NumberFieldOptions{
			Scrubbing: scrubbing,
			OnCommit:  func(v float64) { committed = v },
		})
		nf.Root.Children(func() {
			nf.ScrubArea().Label("Drag label").Children(func() {
				ui.Text("X")
			})
			nf.Input().Label("X value")
		})
	}, 400, 200)

	r, ok := tt.Find("Drag label")
	if !ok {
		t.Fatalf("expected Drag label")
	}
	start := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
	tt.Press(start, 0)
	if !scrubbing.Peek() {
		t.Fatalf("expected scrubbing true while pressed")
	}
	tt.MoveTo(ui.Point{X: start.X + 10, Y: start.Y})
	tt.Release(ui.Point{X: start.X + 10, Y: start.Y})
	tt.Frame()
	if scrubbing.Peek() {
		t.Fatalf("expected scrubbing false after release")
	}
	if val.Peek() <= 10 || committed != val.Peek() {
		t.Fatalf("expected positive scrub and commit, got val=%v committed=%v", val.Peek(), committed)
	}
}

func TestOTPFieldTypingPasteNavigationAndValidation(t *testing.T) {
	code := ui.NewSignal("")
	mask := ui.NewSignal(false)
	var completed []string
	var invalid []string

	tt := ui.NewTester(func() {
		otp := OTPField(code, 4, OTPFieldOptions{
			Mask:       mask,
			OnComplete: func(v string) { completed = append(completed, v) },
			OnInvalid:  func(v string) { invalid = append(invalid, v) },
		})
		otp.Root.Children(func() {
			otp.Input(0)
			otp.Input(1)
			otp.Separator()
			otp.Input(2)
			otp.Input(3)
		})
	}, 400, 200)

	if _, ok := tt.AccessByRole(ui.RoleSeparator, ""); !ok {
		t.Fatalf("expected RoleSeparator inside OTPField")
	}

	// Slot 0 carries AutofillOneTimeCode.
	if err := tt.Focus("Digit 1 of 4"); err != nil {
		t.Fatalf("focus slot 0: %v", err)
	}
	tt.Frame()
	if tt.TextInputState().Traits.Autofill != ui.AutofillOneTimeCode {
		t.Fatalf("expected AutofillOneTimeCode on slot 0, got %v", tt.TextInputState().Traits.Autofill)
	}

	// Invalid character is rejected and reported.
	tt.Type("a")
	tt.Frame()
	if code.Peek() != "" || len(invalid) != 1 || invalid[0] != "a" {
		t.Fatalf("expected rejected 'a', got code=%q invalid=%v", code.Peek(), invalid)
	}

	// Typing digits advances focus through slots and fires OnComplete at slot 4.
	tt.Type("1")
	tt.Frame()
	if !tt.Focused("Digit 2 of 4") {
		t.Fatalf("expected focus to advance to slot 2")
	}
	tt.Type("2")
	tt.Frame()
	tt.Type("3")
	tt.Frame()
	tt.Type("4")
	tt.Frame()
	if code.Peek() != "1234" {
		t.Fatalf("expected code 1234, got %q", code.Peek())
	}
	if len(completed) != 1 || completed[0] != "1234" {
		t.Fatalf("expected OnComplete(1234), got %v", completed)
	}

	// Mask propagates to slot inputs.
	mask.Set(true)
	tt.Frame()
	if !tt.TextInputState().Traits.Secure {
		t.Fatalf("expected secure trait when Mask is true")
	}
	mask.Set(false)
	tt.Frame()

	// Pasting a full formatted code replaces the value and fires OnComplete.
	tt.SetClipboard("98-76")
	tt.Key(ui.Cmd, ui.KeyV)
	tt.Frame()
	if code.Peek() != "9876" {
		t.Fatalf("expected pasted 9876, got %q", code.Peek())
	}
	if len(completed) != 2 || completed[1] != "9876" {
		t.Fatalf("expected OnComplete(9876) on paste, got %v", completed)
	}

	// Navigation arrows and Backspace on empty slot.
	code.Set("12")
	tt.Frame()
	tt.Focus("Digit 3 of 4")
	tt.Key(0, ui.KeyBackspace)
	tt.Frame()
	if code.Peek() != "1" || !tt.Focused("Digit 2 of 4") {
		t.Fatalf("expected backspace on empty slot 3 to delete digit 2 and focus slot 2, got code=%q", code.Peek())
	}
	tt.Key(0, ui.KeyLeft)
	tt.Frame()
	if !tt.Focused("Digit 1 of 4") {
		t.Fatalf("expected KeyLeft to focus slot 1")
	}
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	if !tt.Focused("Digit 4 of 4") {
		t.Fatalf("expected KeyEnd to focus slot 4")
	}
}

func TestPasswordFieldToggleControlsAndAutofill(t *testing.T) {
	pw := ui.NewSignal("secret")
	revealed := ui.NewSignal(false)

	tt := ui.NewTester(func() {
		pf := PasswordField(pw, revealed, PasswordFieldOptions{NewPassword: true})
		pf.Group().Children(func() {
			// Construct Toggle BEFORE Input to verify order-independent Controls linking.
			pf.Toggle("Show password").Children(func() {
				pf.ToggleIndicator(true).Children(func() { ui.Text("Hide") })
				pf.ToggleIndicator(false).Children(func() { ui.Text("Show") })
			})
			pf.Input().Label("Password")
		})
	}, 400, 200)

	// Toggle is linked to Input via Controls.
	tgl, ok := tt.AccessByRole(ui.RoleToggleButton, "Show password")
	if !ok {
		t.Fatalf("expected Show password toggle")
	}
	if tgl.Checked {
		t.Fatalf("expected toggle initially unchecked")
	}
	foundControl := false
	for _, c := range tgl.Controls {
		if c == "Password" {
			foundControl = true
		}
	}
	if !foundControl {
		t.Fatalf("expected toggle Controls to include Password, got %v", tgl.Controls)
	}

	// Hidden password reports Secure + AutofillNewPassword.
	if err := tt.Focus("Password"); err != nil {
		t.Fatalf("focus Password: %v", err)
	}
	tt.Frame()
	if !tt.TextInputState().Traits.Secure {
		t.Fatalf("expected password input to be secure while hidden")
	}
	if tt.TextInputState().Traits.Autofill != ui.AutofillNewPassword {
		t.Fatalf("expected AutofillNewPassword while hidden, got %v", tt.TextInputState().Traits.Autofill)
	}

	// Toggling reveals text and turns Autofill off.
	if err := tt.Click("Show password"); err != nil {
		t.Fatalf("click Show password: %v", err)
	}
	tt.Frame()
	if !revealed.Peek() {
		t.Fatalf("expected revealed signal true after toggle click")
	}
	tgl, _ = tt.AccessByRole(ui.RoleToggleButton, "Show password")
	if !tgl.Checked {
		t.Fatalf("expected toggle checked when revealed")
	}
	tt.Focus("Password")
	tt.Frame()
	if tt.TextInputState().Traits.Secure {
		t.Fatalf("expected password input not secure while revealed")
	}
	if tt.TextInputState().Traits.Autofill != ui.AutofillNone {
		t.Fatalf("expected AutofillNone while revealed, got %v", tt.TextInputState().Traits.Autofill)
	}
}

func TestNumberFieldClampRevertAndSnap(t *testing.T) {
	val := ui.NewSignal(3.0)
	var committed []float64

	tt := ui.NewTester(func() {
		nf := NumberField(val, 0, 10, 2, NumberFieldOptions{
			SnapOnStep: true,
			OnCommit:   func(v float64) { committed = append(committed, v) },
		})
		nf.Root.Children(func() {
			nf.Input().Label("Even")
		})
		ui.ButtonBase().Label("Outside").Style(s.Width(60), s.Height(24))
	}, 400, 200)

	// SnapOnStep snaps 3+2=5 to nearest step multiple from 0 -> 6.
	if err := tt.Focus("Even"); err != nil {
		t.Fatalf("focus Even: %v", err)
	}
	tt.Key(0, ui.KeyUp)
	tt.Frame()
	if val.Peek() != 6 {
		t.Fatalf("expected SnapOnStep to land on 6, got %v", val.Peek())
	}

	// Out-of-range direct input clamps on blur.
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("99")
	tt.Frame()
	if val.Peek() != 6 {
		t.Fatalf("expected out-of-range value rejected while AllowOutOfRange=false, got %v", val.Peek())
	}
	if err := tt.Click("Outside"); err != nil {
		t.Fatalf("click Outside: %v", err)
	}
	tt.Frame()
	if val.Peek() != 10 {
		t.Fatalf("expected blur to clamp 99 to max 10, got %v", val.Peek())
	}

	// Unparseable text reverts to current value on blur.
	tt.Focus("Even")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("abc")
	tt.Frame()
	tt.Click("Outside")
	tt.Frame()
	if val.Peek() != 10 {
		t.Fatalf("expected invalid text to revert to 10, got %v", val.Peek())
	}
	if len(committed) == 0 {
		t.Fatalf("expected commits recorded")
	}
}

func TestOTPFieldAlphanumericNormalizeAndReadOnly(t *testing.T) {
	code := ui.NewSignal("ab")
	readOnly := ui.NewSignal(false)
	var completed string

	tt := ui.NewTester(func() {
		otp := OTPField(code, 4, OTPFieldOptions{
			Validation: OTPValidationAlphanumeric,
			Normalize:  strings.ToUpper,
			ReadOnly:   readOnly,
			OnComplete: func(v string) { completed = v },
		})
		otp.Root.Children(func() {
			for i := range 4 {
				otp.Input(i)
			}
		})
	}, 400, 200)

	// Initial value is normalized.
	if code.Peek() != "AB" {
		t.Fatalf("expected normalized initial AB, got %q", code.Peek())
	}

	if err := tt.Focus("Character 3 of 4"); err != nil {
		t.Fatalf("focus slot 3: %v", err)
	}
	tt.Type("c9")
	tt.Frame()
	if code.Peek() != "ABC9" || completed != "ABC9" {
		t.Fatalf("expected ABC9 completed, got code=%q completed=%q", code.Peek(), completed)
	}

	// ReadOnly blocks subsequent pastes/edits.
	readOnly.Set(true)
	tt.Frame()
	tt.SetClipboard("ZZZZ")
	tt.Key(ui.Cmd, ui.KeyV)
	tt.Frame()
	if code.Peek() != "ABC9" {
		t.Fatalf("expected ReadOnly to keep ABC9, got %q", code.Peek())
	}
}

func TestNumberFieldFractionalLimits(t *testing.T) {
	value := ui.NewSignal(9.0)
	var commits []float64
	tt := ui.NewTester(func() {
		n := NumberField(value, .25, 9.75, 1, NumberFieldOptions{
			OnCommit: func(v float64) { commits = append(commits, v) },
		})
		n.Root.Children(func() {
			n.Input().Label("Amount")
			n.Increment().Style(s.Width(40), s.Height(24))
			n.Decrement().Style(s.Width(40), s.Height(24))
		})
	}, 300, 200)
	defer tt.Close()
	defer checkInputBindings(t, tt)
	if err := tt.Focus("Amount"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnd)
	if !slices.Equal(commits, []float64{9.75, .25, 9.75}) {
		t.Fatalf("boundary commits %v", commits)
	}
	if err := tt.Click("Decrease"); err != nil {
		t.Fatal(err)
	}
	if value.Peek() != 8.75 {
		t.Fatalf("decrement %v", value.Peek())
	}
	if err := tt.Click("Increase"); err != nil {
		t.Fatal(err)
	}
	if value.Peek() != 9.75 {
		t.Fatalf("increment %v", value.Peek())
	}
}

func TestNumberFieldDraftLifetime(t *testing.T) {
	value := ui.NewSignal(3.14159)
	visible, readOnly := ui.NewSignal(true), ui.NewSignal(true)
	commits := 0
	tt := ui.NewTester(func() {
		n := NumberField(value, 0, 10, 1, NumberFieldOptions{
			ReadOnly: readOnly,
			Format:   func(v float64) string { return fmt.Sprintf("%.2f", v) },
			OnCommit: func(float64) { commits++ },
		})
		n.Root.Children(func() { ui.Show(visible, func() { n.Input().Label("Amount") }) })
		ui.ButtonBase().Label("Outside").Style(s.Width(60), s.Height(24))
	}, 300, 200)
	defer tt.Close()
	defer checkInputBindings(t, tt)
	focus := func() {
		if err := tt.Focus("Amount"); err != nil {
			t.Fatal(err)
		}
	}
	blur := func() {
		if err := tt.Click("Outside"); err != nil {
			t.Fatal(err)
		}
	}
	focus()
	blur()
	if value.Peek() != 3.14159 || commits != 0 {
		t.Errorf("read-only blur wrote %v (%d commits)", value.Peek(), commits)
	}
	readOnly.Set(false)
	tt.Frame()
	focus()
	blur()
	if value.Peek() != 3.14159 || commits != 0 {
		t.Errorf("unedited blur wrote %v (%d commits)", value.Peek(), commits)
	}
	value.Set(5)
	tt.Frame()
	focus()
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("99")
	visible.Set(false)
	tt.Frame()
	visible.Set(true)
	tt.Frame()
	focus()
	if got := tt.TextInputState().Text; got != "5.00" {
		t.Errorf("remounted draft %q", got)
	}
	blur()
	if value.Peek() != 5 || commits != 0 {
		t.Errorf("stale edit %v (%d commits)", value.Peek(), commits)
	}
}

func TestNumberFieldScrubSnapAndState(t *testing.T) {
	value := ui.NewSignal(3.0)
	active := ui.NewSignal(false)
	var field NumberFieldParts
	var from, to, commit float64
	tt := ui.NewTester(func() {
		field = NumberField(value, 0, 10, 2, NumberFieldOptions{
			SnapOnStep: true,
			OnCommit:   func(v float64) { commit = v },
		})
		field.Root.Children(func() {
			field.ScrubArea(ui.ScrubOptions{
				Scrubbing: active,
				OnScrubEnd: func(a, b float64) {
					if active.Peek() || field.Scrubbing() {
						t.Error("still dragging in OnScrubEnd")
					}
					from, to = a, b
				},
			}).Label("Drag").Style(s.Width(100), s.Height(24))
			field.Input().Label("Amount")
		})
	}, 300, 200)
	defer tt.Close()
	defer checkInputBindings(t, tt)
	r, ok := tt.Find("Drag")
	if !ok {
		t.Fatal("missing scrub area")
	}
	start := r.Center()
	end := ui.Point{X: start.X + 2, Y: start.Y}
	tt.Press(start, 0)
	if !active.Peek() || !field.Scrubbing() {
		t.Error("missing press state")
	}
	tt.MoveTo(end)
	if value.Peek() != 6 {
		t.Errorf("live value %v", value.Peek())
	}
	tt.Release(end)
	if active.Peek() || field.Scrubbing() || from != 3 || to != 6 || commit != 6 {
		t.Fatalf("scrub %v -> %v, commit %v", from, to, commit)
	}
	from, to, commit = 0, 0, 0
	tt.Press(start, 0)
	tt.MoveTo(end)
	tt.CancelPress()
	if value.Peek() != 6 || active.Peek() || field.Scrubbing() || from != 0 || to != 0 || commit != 0 {
		t.Fatalf("canceled scrub value %v, callbacks %v -> %v, commit %v", value.Peek(), from, to, commit)
	}
}

func TestNumberFieldScrubNotifications(t *testing.T) {
	value := ui.NewSignal(10.0)
	var changes, commits, ends []float64
	tt := ui.NewTester(func() {
		field := NumberField(value, 0, 10, 1, NumberFieldOptions{
			OnCommit: func(v float64) { commits = append(commits, v) },
		})
		field.Root.Children(func() {
			field.ScrubArea(ui.ScrubOptions{
				OnScrubEnd: func(_, to float64) { ends = append(ends, to) },
			}).Label("Drag").Style(s.Width(100), s.Height(24)).
				OnChange(func() { changes = append(changes, value.Peek()) })
		})
	}, 300, 200)
	defer tt.Close()
	defer checkInputBindings(t, tt)
	r, ok := tt.Find("Drag")
	if !ok {
		t.Fatal("missing scrub area")
	}
	start := r.Center()
	right := ui.Point{X: start.X + 2, Y: start.Y}
	tt.Press(start, 0)
	tt.MoveTo(right)
	tt.Release(right)
	if len(changes) != 0 {
		t.Errorf("changes at upper bound %v", changes)
	}
	changes = nil
	tt.Press(start, 0)
	tt.MoveTo(ui.Point{X: start.X - 2, Y: start.Y})
	tt.CancelPress()
	if value.Peek() != 10 || !slices.Equal(changes, []float64{9, 10}) {
		t.Errorf("cancel value %v, changes %v", value.Peek(), changes)
	}
	tt.Press(start, 0)
	value.Set(7)
	tt.Release(start)
	if len(commits) != 0 || len(ends) != 0 {
		t.Errorf("unexpected commits %v, scrub ends %v", commits, ends)
	}
}

func TestOTPFieldCompletionOrder(t *testing.T) {
	code := ui.NewSignal("")
	var events []string
	tt := ui.NewTester(func() {
		otp := OTPField(code, 2, OTPFieldOptions{
			OnComplete: func(v string) { events = append(events, "complete="+v) },
		})
		otp.Root.Children(func() {
			for i := range 2 {
				otp.Input(i).OnChange(func() { events = append(events, "change="+code.Peek()) })
			}
		})
	}, 300, 200)
	defer tt.Close()
	defer checkInputBindings(t, tt)
	if err := tt.Focus("Digit 1 of 2"); err != nil {
		t.Fatal(err)
	}
	tt.Type("1")
	tt.Type("2")
	tt.SetClipboard("34")
	tt.Key(ui.Cmd, ui.KeyV)
	if !slices.Equal(events, []string{"change=1", "change=12", "complete=12", "change=34", "complete=34"}) {
		t.Fatalf("events %v", events)
	}
}

func TestOTPFieldChangeAndRepeatPaste(t *testing.T) {
	code := ui.NewSignal("")
	var changes, completed []string
	tt := ui.NewTester(func() {
		otp := OTPField(code, 4, OTPFieldOptions{
			OnComplete: func(v string) { completed = append(completed, v) },
		})
		otp.Root.Children(func() {
			for i := range 4 {
				otp.Input(i).OnChange(func() { changes = append(changes, code.Peek()) })
			}
		})
	}, 400, 200)
	defer tt.Close()
	defer checkInputBindings(t, tt)
	if err := tt.Focus("Digit 1 of 4"); err != nil {
		t.Fatal(err)
	}
	tt.Type("1")
	tt.Key(0, ui.KeyBackspace)
	tt.Type("1")
	tt.Key(0, ui.KeyLeft)
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Key(0, ui.KeyBackspace)
	paste := func(v string) {
		tt.SetClipboard(v)
		tt.Key(ui.Cmd, ui.KeyV)
	}
	paste("1234")
	if err := tt.Focus("Digit 2 of 4"); err != nil {
		t.Fatal(err)
	}
	paste("9---")
	paste("19 34")
	if !slices.Equal(changes, []string{"1", "", "1", "", "1234", "1934"}) {
		t.Errorf("changes %q", changes)
	}
	if !slices.Equal(completed, []string{"1234", "1934"}) {
		t.Errorf("completions %q", completed)
	}
}

func checkInputBindings(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if reads := tt.Untracked(); len(reads) > 0 {
		t.Errorf("untracked signal reads: %v", reads)
	}
	if effects := tt.StaticEffects(); len(effects) > 0 {
		t.Errorf("static effects: %v", effects)
	}
}

func TestScrubAreaPointerComposition(t *testing.T) {
	value := ui.NewSignal(5.0)
	var clicks, presses int
	tt := ui.NewTester(func() {
		field := NumberField(value, 0, 10, 1)
		field.Root.Children(func() {
			field.ScrubArea().OnChange(nil).Label("Drag").Style(s.Size(100)).
				OnClick(func() { clicks++ }).
				OnPointer(func(ev ui.PointerEvent) {
					if ev.Kind == ui.PointerPress {
						presses++
					}
				})
		})
	}, 300, 200)
	defer tt.Close()
	if err := tt.Click("Drag"); err != nil {
		t.Fatal(err)
	}
	box, _ := tt.Find("Drag")
	start := box.Center()
	tt.Drag(start, ui.Point{X: start.X + 4, Y: start.Y})
	if clicks != 1 || presses != 2 || value.Peek() != 7 {
		t.Fatalf("clicks %d presses %d value %v", clicks, presses, value.Peek())
	}
}

func TestOTPCompletionCancelledOnUnmount(t *testing.T) {
	value := ui.NewSignal("")
	show := ui.NewSignal(true)
	calls := 0
	tt := ui.NewTester(func() {
		ui.Show(show, func() {
			otp := OTPField(value, 1, OTPFieldOptions{OnComplete: func(string) { calls++ }})
			otp.Root.Children(func() {
				otp.Input(0).OnChange(func() { show.Set(false); value.Set("") })
			})
		})
	}, 300, 200)
	defer tt.Close()
	if err := tt.Focus("Digit 1 of 1"); err != nil {
		t.Fatal(err)
	}
	tt.Type("1")
	tt.Frame()
	if show.Peek() || calls != 0 {
		t.Fatalf("show %v completions %d", show.Peek(), calls)
	}
}
