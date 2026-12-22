package headless

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestControlMotionReversesAndSleeps(t *testing.T) {
	on := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		Toggle(on, "Pin").Style(s.Size(48), s.Background(s.RGB(0, 0, 0)), s.Checked(s.Background(s.RGB(255, 255, 255))))
	}, 48, 48)
	defer tt.Close()
	value := func() uint8 { return tt.Image().RGBAAt(20, 20).R }
	if got := value(); got != 0 || tt.Animating() {
		t.Fatalf("initial frame = %v", got)
	}
	on.Set(true)
	tt.Frame()
	tt.Advance(64 * time.Millisecond)
	rising := value()
	on.Set(false)
	tt.Frame()
	tt.Advance(32 * time.Millisecond)
	falling := value()
	tt.Advance(time.Second)
	if rising == 255 || falling >= rising || falling == 0 || value() != 0 {
		t.Fatalf("reversal = %v -> %v -> %v", rising, falling, value())
	}
	if tt.Animating() || tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatal("idle toggle kept requesting work")
	}
}

func TestMotionOverride(t *testing.T) {
	open := ui.NewSignal(false)
	var panel ui.Element
	tt := ui.NewTester(func() {
		ui.Box().Style(s.Size(160), s.Background(s.RGB(0, 0, 0)))
		Dialog(open).Portal(func(back, el ui.Element) {
			m := FadeMotion()
			m.Transition.Animation.Duration = time.Second
			m.Transition.ExitDuration = 400 * time.Millisecond
			panel = m.Apply(el).Style(s.Size(80), s.Background(s.RGB(255, 255, 255)))
		})
	}, 160, 160)
	defer tt.Close()
	open.Set(true)
	tt.Frame()
	tt.Advance(240 * time.Millisecond)
	if panel.Bounds() != panel.LayoutBounds() {
		t.Fatalf("fade inherited dialog transform: %v vs %v", panel.Bounds(), panel.LayoutBounds())
	}
	value := func() uint8 { return tt.Image().RGBAAt(80, 80).R }
	if got := value(); got == 0 || got == 255 {
		t.Fatalf("slow entry = %v", got)
	}
	tt.Advance(time.Second)
	open.Set(false)
	tt.Frame()
	tt.Advance(208 * time.Millisecond)
	if got := value(); got == 0 || got == 255 {
		t.Fatalf("custom exit = %v", got)
	}
	tt.Advance(240 * time.Millisecond)
	if got := value(); got != 0 {
		t.Fatalf("after exit = %v", got)
	}
}

func TestAlertExitAndReversal(t *testing.T) {
	message := ui.NewSignal("")
	var below ui.Element
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Size(180), s.Gap(8), s.Background(s.RGB(0, 0, 0))).Children(func() {
			ui.Box().Style(s.Height(12))
			validationAlert(message.Get).Style(s.TextColor(s.RGB(255, 255, 255)))
			below = ui.Box().Style(s.Height(12))
		})
	}, 180, 180)
	defer tt.Close()
	initial := below.Bounds().Y
	message.Set("Required")
	tt.Frame()
	tt.Advance(time.Second)
	full := below.Bounds().Y
	message.Set("")
	tt.Frame()
	tt.Advance(64 * time.Millisecond)
	mid := below.Bounds().Y
	if _, ok := tt.AccessByRole(ui.RoleAlert, "Required"); ok || !(initial < mid && mid < full) {
		t.Fatalf("leaving alert accessible=%v, positions %v %v %v", ok, initial, mid, full)
	}
	message.Set("Invalid")
	tt.Frame()
	tt.Advance(time.Second)
	if _, ok := tt.AccessByRole(ui.RoleAlert, "Invalid"); !ok || below.Bounds().Y != full {
		t.Fatal("replacement alert lost")
	}
	message.Set("")
	tt.Frame()
	tt.Advance(time.Second)
	if below.Bounds().Y != initial || tt.HasText("Invalid") {
		t.Fatalf("alert did not retire: %v", below.Bounds())
	}
	displayNoReactivityWarnings(t, tt)
}

func TestAnimatedNumberRetarget(t *testing.T) {
	target := ui.NewSignal(1e12)
	var read func() float64
	tt := ui.NewTester(func() {
		read = AnimatedNumber(target.Get, ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.Linear})
	}, 100, 100)
	defer tt.Close()
	target.Set(1e12 + 100)
	tt.Frame()
	tt.Advance(80 * time.Millisecond)
	mid := ui.Untrack(read)
	target.Set(1e12 - 10)
	if mid <= 1e12 || mid >= 1e12+100 || ui.Untrack(read) != mid {
		t.Fatalf("discontinuous retarget: %v -> %v", mid, ui.Untrack(read))
	}
	tt.Advance(time.Second)
	if ui.Untrack(read) != target.Peek() {
		t.Fatal("lost precision at rest")
	}
	displayNoReactivityWarnings(t, tt)
}

func TestFadeReplacesPopupMotion(t *testing.T) {
	open := ui.NewSignal(false)
	var panel ui.Element
	tt := ui.NewTester(func() {
		pop := Popover(open)
		anchor := pop.Trigger("More").Style(s.Size(40))
		pop.Attach(anchor, func(el ui.Element) { panel = FadeMotion().Apply(el).Style(s.Size(80)) })
	}, 220, 220)
	defer tt.Close()
	open.Set(true)
	tt.Frame()
	if !panel.Valid() || panel.Bounds() != panel.LayoutBounds() {
		t.Fatalf("fade inherited popup transform: %v vs %v", panel.Bounds(), panel.LayoutBounds())
	}
}
