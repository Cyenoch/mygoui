package headless

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestOTPFilteredInputDoesNotDeleteFilledSlot(t *testing.T) {
	code := ui.NewSignal("1234")
	tt := ui.NewTester(func() {
		parts := OTPField(code, 4)
		parts.Root.Children(func() {
			for i := range 4 {
				parts.Input(i)
			}
		})
	}, 400, 120)
	defer tt.Close()
	if err := tt.Focus("Digit 2 of 4"); err != nil {
		t.Fatal(err)
	}
	tt.Type(" ")
	if got := code.Peek(); got != "1234" {
		t.Fatalf("space changed code to %q", got)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Key(0, ui.KeyBackspace)
	if got := code.Peek(); got != "134" {
		t.Fatalf("deleting the second digit left %q", got)
	}
}

func TestOTPEditorsShareValidationAndCompletion(t *testing.T) {
	for _, mode := range []string{"native", "slots"} {
		t.Run(mode, func(t *testing.T) {
			code := ui.NewSignal("")
			var completed []string
			complete := func(s string) { completed = append(completed, s) }
			tt := ui.NewTester(func() {
				if mode == "native" {
					NativeOTPField(code, NativeOTPOptions{
						Validation: OTPValidationAlpha, Length: 4, OnComplete: complete,
					}).Label("Code")
					return
				}
				parts := OTPField(code, 4, OTPFieldOptions{Validation: OTPValidationAlpha, OnComplete: complete})
				parts.Root.Children(func() {
					parts.Input(0).Label("Code")
					for i := 1; i < 4; i++ {
						parts.Input(i)
					}
				})
			}, 400, 120)
			defer tt.Close()
			defer checkInputBindings(t, tt)
			if err := tt.Focus("Code"); err != nil {
				t.Fatal(err)
			}
			tt.Type("１A-")
			if code.Peek() != "A" || len(completed) != 0 {
				t.Fatalf("partial code %q, completions %q", code.Peek(), completed)
			}
			for _, text := range []string{"ａＢ 2c-d", "Q-R SＴ"} {
				tt.SetClipboard(text)
				tt.Key(ui.Cmd, ui.KeyV)
			}
			code.Set("ABCD")
			tt.Frame()
			if !slices.Equal(completed, []string{"aBcd", "QRST"}) {
				t.Fatalf("completions %q", completed)
			}
		})
	}
}
