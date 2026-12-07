package overlay

import (
	"math"
	"testing"
	"time"

	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestTeachingTipLeavesTheWindowUsableUntilDismissed(t *testing.T) {
	open := ui.NewSignal(true)
	pressed, dismissed := 0, 0
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Padding(16), s.Gap(200), s.Align(s.Start)).Children(func() {
			anchor := mygoui.Button(mygoui.ButtonOptions{Label: "Filters"})
			TeachingTip(anchor, open, TeachingTipOptions{
				Title: "Saved filters", Body: "Reuse a filter from here.",
				OnDismiss: func() { dismissed++ },
			})
			mygoui.Button(mygoui.ButtonOptions{Label: "Beneath", OnClick: func() { pressed++ }})
		})
	}, 480, 360)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	tt.Frame()

	tip, ok := tt.AccessByRole(ui.RoleDialog, "Saved filters")
	if !ok || tip.Description != "Reuse a filter from here." {
		t.Fatalf("tip is not exposed as a described dialog: %+v (found %v)", tip, ok)
	}
	if err := tt.Click("Beneath"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if pressed != 1 || !open.Peek() || !tt.Focused("Beneath") {
		t.Fatalf("outside press: pressed=%d open=%v", pressed, open.Peek())
	}
	// The tip takes no focus, so Escape outside it is not its key; it
	// follows its anchor in the Tab order.
	tt.Key(0, ui.KeyEscape)
	if !open.Peek() {
		t.Fatal("Escape outside the tip closed it")
	}
	if err := tt.Click("Filters"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if open.Peek() || dismissed != 1 || tt.HasText("Saved filters") {
		t.Fatalf("Escape inside the tip: open=%v dismissed=%d", open.Peek(), dismissed)
	}

	open.Set(true)
	tt.Frame()
	if err := tt.Click("Close"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if open.Peek() || dismissed != 2 {
		t.Fatalf("close button: open=%v dismissed=%d", open.Peek(), dismissed)
	}
}

func tourTester(state *TourState, reduce bool, o TourOptions, steps func(a, b *ui.Element) []TourStep, pressed *int) *ui.Tester {
	state.ensure()
	var first, second ui.Element
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Padding(16), s.Gap(200), s.Align(s.Start)).Children(func() {
			ui.Row().Style(s.Gap(240)).Children(func() {
				mygoui.Button(mygoui.ButtonOptions{Label: "Inbox", Ref: &first})
				mygoui.Button(mygoui.ButtonOptions{Label: "Archive", Ref: &second})
			})
			mygoui.Button(mygoui.ButtonOptions{Label: "Start", OnClick: func() {
				state.Step.Set(0)
				state.Open.Set(true)
				if pressed != nil {
					*pressed++
				}
			}})
			Tour(state, steps(&first, &second), o)
		})
	}, 640, 400)
	tt.SetPreferences(ui.Preferences{ReduceMotion: reduce, TextScale: 1})
	tt.Frame()
	return tt
}

func twoSteps(a, b *ui.Element) []TourStep {
	return []TourStep{
		{Anchor: a, Title: "Your inbox", Body: "New mail arrives here."},
		{Anchor: b, Title: "The archive", Body: "Mail you are done with."},
	}
}

func TestTourIsModalAndDrivenByTheKeyboard(t *testing.T) {
	var state TourState
	finished, dismissed, pressed := 0, 0, 0
	tt := tourTester(&state, true, TourOptions{
		OnFinish: func() { finished++ }, OnDismiss: func() { dismissed++ },
	}, twoSteps, &pressed)
	if err := tt.Click("Start"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Your inbox"); !ok || !tt.Focused("Next") {
		t.Fatalf("start: dialog shown and Next focused: %v", tt.Texts())
	}
	if _, ok := tt.Find("Back"); ok {
		t.Fatal("the first step offers Back")
	}
	// The page waits: a press beside the panel reaches nothing.
	behind, _ := tt.Find("Start")
	tt.ClickAt(ui.Point{X: behind.X + behind.W/2, Y: behind.Y + behind.H/2})
	tt.Frame()
	if pressed != 1 || state.Step.Peek() != 0 || !state.Open.Peek() {
		t.Fatalf("outside press: pressed=%d open=%v step=%d", pressed, state.Open.Peek(), state.Step.Peek())
	}
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if state.Step.Peek() != 1 || !tt.HasText("Done") || !tt.Focused("Done") {
		t.Fatalf("Right: step=%d, Done focused=%v", state.Step.Peek(), tt.Focused("Done"))
	}
	tt.Key(0, ui.KeyLeft)
	tt.Frame()
	if state.Step.Peek() != 0 || !tt.Focused("Next") {
		t.Fatalf("Left: step=%d, Next focused=%v", state.Step.Peek(), tt.Focused("Next"))
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if state.Open.Peek() || dismissed != 1 || finished != 0 || !tt.Focused("Start") {
		t.Fatalf("Escape: open=%v dismissed=%d, focus back on Start=%v", state.Open.Peek(), dismissed, tt.Focused("Start"))
	}

	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if state.Open.Peek() || finished != 1 || pressed != 2 {
		t.Fatalf("Done: open=%v finished=%d pressed=%d", state.Open.Peek(), finished, pressed)
	}
}

// A step whose target is not on screen must not strand the tour open with
// nothing to press.
func TestTourStepWithoutTargetIsCentred(t *testing.T) {
	state := TourState{Open: ui.NewSignal(true)}
	tt := ui.NewTester(func() {
		theme.Apply()
		Tour(&state, []TourStep{{Title: "Hidden panel"}, {Title: "Next one"}}, TourOptions{})
	}, 640, 360)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	tt.Frame()
	tt.Frame()
	tip, ok := tt.AccessByRole(ui.RoleDialog, "Hidden panel")
	b := tip.Bounds
	if !ok || math.Abs(float64(b.X+b.W/2-320)) > 1 || math.Abs(float64(b.Y+b.H/2-180)) > 1 {
		t.Fatalf("unanchored step: %+v (found %v)", b, ok)
	}
	if err := tt.Click("Next"); err != nil {
		t.Fatal(err)
	}
	if state.Step.Peek() != 1 {
		t.Fatalf("step=%d", state.Step.Peek())
	}
}

// A step change is one motion: the panel shows in every frame and moves
// steadily toward the next target, then rests without asking for frames.
func TestTourTravelsContinuouslyToTheNextStep(t *testing.T) {
	state := TourState{Open: ui.NewSignal(true)}
	tt := tourTester(&state, false, TourOptions{}, twoSteps, nil)
	tt.Advance(time.Second)
	start, _ := tt.AccessByRole(ui.RoleDialog, "Your inbox")
	if err := tt.Click("Next"); err != nil {
		t.Fatal(err)
	}
	last := start.Bounds.X
	for frame := range 24 {
		tt.Advance(16 * time.Millisecond)
		panel, ok := tt.AccessByRole(ui.RoleDialog, "The archive")
		if !ok || panel.Bounds.W <= 0 {
			t.Fatalf("panel missing mid-travel at frame %d", frame)
		}
		if panel.Bounds.X < last {
			t.Fatalf("panel went back: %v after %v", panel.Bounds.X, last)
		}
		last = panel.Bounds.X
	}
	end, _ := tt.AccessByRole(ui.RoleDialog, "The archive")
	if end.Bounds.X <= start.Bounds.X+150 || tt.FrameRequested() {
		t.Fatalf("panel x %v -> %v, frames pending at rest %v", start.Bounds.X, end.Bounds.X, tt.FrameRequested())
	}
}

func TestTourStepsInPlaceUnderReducedMotion(t *testing.T) {
	state := TourState{Open: ui.NewSignal(true)}
	tt := tourTester(&state, true, TourOptions{}, twoSteps, nil)
	tt.Frame()
	if err := tt.Click("Next"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	now, _ := tt.AccessByRole(ui.RoleDialog, "The archive")
	tt.Advance(time.Second)
	end, _ := tt.AccessByRole(ui.RoleDialog, "The archive")
	if now.Bounds.X != end.Bounds.X {
		t.Fatalf("reduced motion moved the panel: %v then %v", now.Bounds.X, end.Bounds.X)
	}
}
