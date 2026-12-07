package form

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func rangeSliderTester(low, high *ui.Signal[float64], o RangeSliderOptions) *ui.Tester {
	o.Label = "Price"
	return ui.NewTester(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(40)).Children(func() { RangeSlider(low, high, o) })
	}, 400, 160)
}

func TestRangeSliderKeyboardMovesFocusedThumb(t *testing.T) {
	low := ui.NewSignal(20.0)
	high := ui.NewSignal(60.0)
	changes := 0
	tt := rangeSliderTester(low, high, RangeSliderOptions{
		Max: 100, Step: 10, OnChange: func() { changes++ },
	})
	for _, name := range []string{"Price minimum", "Price maximum"} {
		if _, ok := tt.AccessByRole(ui.RoleSlider, name); !ok {
			t.Fatalf("no slider named %q", name)
		}
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	if low.Peek() != 30 || high.Peek() != 60 || changes != 1 {
		t.Fatalf("Right on the low thumb gave %v..%v with %d changes", low.Peek(), high.Peek(), changes)
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnd)
	if low.Peek() != 30 || high.Peek() != 100 {
		t.Fatalf("End on the high thumb gave %v..%v", low.Peek(), high.Peek())
	}
	tt.Key(0, ui.KeyHome)
	if low.Peek() != 30 || high.Peek() != 30 {
		t.Fatalf("Home on the high thumb gave %v..%v, want it stopped at the low thumb", low.Peek(), high.Peek())
	}
}

func TestRangeSliderMinGapStopsEitherThumb(t *testing.T) {
	low := ui.NewSignal(20.0)
	high := ui.NewSignal(60.0)
	changes := 0
	tt := rangeSliderTester(low, high, RangeSliderOptions{
		Max: 100, Step: 10, MinGap: 20, OnChange: func() { changes++ },
	})
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnd)
	if low.Peek() != 40 || high.Peek() != 60 {
		t.Fatalf("End on the low thumb gave %v..%v, want 40..60", low.Peek(), high.Peek())
	}
	changes = 0
	tt.Key(0, ui.KeyRight)
	if low.Peek() != 40 || changes != 0 {
		t.Fatalf("a thumb held at the gap moved to %v or reported %d changes", low.Peek(), changes)
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyHome)
	if low.Peek() != 40 || high.Peek() != 60 {
		t.Fatalf("Home on the high thumb gave %v..%v, want 40..60", low.Peek(), high.Peek())
	}
}

func TestRangeSliderDisabledIgnoresKeys(t *testing.T) {
	low := ui.NewSignal(20.0)
	high := ui.NewSignal(60.0)
	tt := rangeSliderTester(low, high, RangeSliderOptions{Max: 100, Disabled: true})
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	if low.Peek() != 20 || high.Peek() != 60 {
		t.Fatalf("a disabled range slider moved to %v..%v", low.Peek(), high.Peek())
	}
}
