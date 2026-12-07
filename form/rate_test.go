package form

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func rateTester(value *ui.Signal[float64], o RateOptions) *ui.Tester {
	o.AriaLabel = "Rating"
	return ui.NewTester(func() {
		ui.Column().Style(s.Padding(16)).Children(func() { Rate(value, o) })
	}, 240, 120)
}

// rateClick clicks the given fraction across the rating's width.
func rateClick(t *testing.T, tt *ui.Tester, fraction float32) {
	t.Helper()
	r, ok := tt.Find("Rating")
	if !ok {
		t.Fatal("the rating is not rendered")
	}
	tt.ClickAt(ui.Point{X: r.X + r.W*fraction, Y: r.Y + r.H/2})
}

func TestRateArrowsStepWithinBounds(t *testing.T) {
	value := ui.NewSignal(4.0)
	changes := 0
	tt := rateTester(value, RateOptions{OnChange: func() { changes++ }})
	rateClick(t, tt, 0.7) // focuses; the fourth star keeps the value
	tt.Key(0, ui.KeyRight)
	if value.Peek() != 5 || changes != 1 {
		t.Fatalf("Right gave %v with %d changes, want 5 and 1", value.Peek(), changes)
	}
	tt.Key(0, ui.KeyRight)
	if value.Peek() != 5 || changes != 1 {
		t.Fatalf("Right past the last star gave %v with %d changes", value.Peek(), changes)
	}
	tt.Key(0, ui.KeyLeft)
	if value.Peek() != 4 {
		t.Fatalf("Left gave %v, want 4", value.Peek())
	}
	tt.Key(0, ui.KeyHome)
	if value.Peek() != 0 {
		t.Fatalf("Home gave %v, want 0", value.Peek())
	}
	tt.Key(0, ui.KeyEnd)
	if value.Peek() != 5 {
		t.Fatalf("End gave %v, want 5", value.Peek())
	}
}

func TestRateArrowsFollowDirection(t *testing.T) {
	value := ui.NewSignal(2.0)
	tt := rateTester(value, RateOptions{AllowHalf: true})
	tt.SetDirection(ui.RightToLeft)
	rateClick(t, tt, 0.5)
	start := value.Peek()
	tt.Key(0, ui.KeyLeft)
	if value.Peek() != start+0.5 {
		t.Fatalf("Left in a right-to-left layout moved %v to %v, want a half step up", start, value.Peek())
	}
	// The first star is at the right edge.
	rateClick(t, tt, 0.95)
	if value.Peek() != 0.5 {
		t.Fatalf("a click at the right edge of a right-to-left rating gave %v, want 0.5", value.Peek())
	}
}

func TestRateClickChoosesStarAndHalf(t *testing.T) {
	value := ui.NewSignal(0.0)
	tt := rateTester(value, RateOptions{AllowHalf: true, AllowClear: true})
	rateClick(t, tt, 0.95)
	if value.Peek() != 5 {
		t.Fatalf("a click on the last star's far half gave %v, want 5", value.Peek())
	}
	rateClick(t, tt, 0.05)
	if value.Peek() != 0.5 {
		t.Fatalf("a click on the first star's near half gave %v, want 0.5", value.Peek())
	}
	rateClick(t, tt, 0.05)
	if value.Peek() != 0 {
		t.Fatalf("a click on the current rating gave %v, want it cleared", value.Peek())
	}
}

func TestRateReadOnlyIgnoresInput(t *testing.T) {
	value := ui.NewSignal(2.0)
	tt := rateTester(value, RateOptions{ReadOnly: true})
	rateClick(t, tt, 0.95)
	tt.Key(0, ui.KeyRight)
	if value.Peek() != 2 {
		t.Fatalf("a read-only rating changed to %v", value.Peek())
	}
}

// Enter and Space on the focused rating must not pick the star the pointer
// happens to rest on.
func TestRateKeyboardActivationIgnoresRestingPointer(t *testing.T) {
	value := ui.NewSignal(4.0)
	tt := rateTester(value, RateOptions{})
	rateClick(t, tt, 0.7) // focuses; the fourth star keeps the value
	r, _ := tt.Find("Rating")
	tt.MoveTo(ui.Point{X: r.X + r.W*0.1, Y: r.Y + r.H/2})
	tt.Frame()
	tt.Key(0, ui.KeySpace)
	tt.Key(0, ui.KeyEnter)
	if value.Peek() != 4 {
		t.Fatalf("Space and Enter with the pointer on the first star gave %v, want 4", value.Peek())
	}
}

// PageUp and PageDown move a rating by a whole star, from a half star too.
func TestRatePageKeysMoveAWholeStar(t *testing.T) {
	stars := ui.NewSignal(1.0)
	tt := formTextTester(t, func() {
		Rate(stars, RateOptions{AriaLabel: "Stars", AllowHalf: true})
	})
	formTextClick(t, tt, "Stars")
	stars.Set(1)
	tt.Frame()
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyPageUp)
	if stars.Peek() != 2.5 {
		t.Fatalf("Right then PageUp rated %v, want 2.5", stars.Peek())
	}
	tt.Key(0, ui.KeyPageDown)
	if stars.Peek() != 1.5 {
		t.Fatalf("PageDown rated %v, want 1.5", stars.Peek())
	}
}
