package form

import (
	"testing"
	"time"

	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestSwitchTogglesAndReports(t *testing.T) {
	on := ui.NewSignal(false)
	var reports []bool
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Padding(20)).Children(func() {
			Switch(SwitchOptions{
				On:       on,
				Label:    "Wi-Fi",
				Size:     SwitchMedium,
				OnChange: func(v bool) { reports = append(reports, v) },
			})
		})
	}, 280, 120)

	if err := tt.Click("Wi-Fi"); err != nil {
		t.Fatal(err)
	}
	if !on.Peek() {
		t.Fatal("a click did not turn the switch on")
	}
	if len(reports) != 1 || !reports[0] {
		t.Fatalf("OnChange reported %v, want [true]", reports)
	}
	if !tt.Focused("Wi-Fi") {
		t.Fatal("the switch does not have the focus")
	}
	tt.Key(0, ui.KeySpace)
	if on.Peek() || len(reports) != 2 || reports[1] {
		t.Fatalf("Space: on %v, reports %v", on.Peek(), reports)
	}
}

func TestSwitchLabelPositionAndDisabled(t *testing.T) {
	small := ui.NewSignal(false)
	large := ui.NewSignal(true)
	locked := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Padding(20), s.Gap(12)).Children(func() {
			Switch(SwitchOptions{On: small, Label: "Small", Size: SwitchSmall})
			Switch(SwitchOptions{
				On: large, Label: "Before", Size: SwitchLarge,
				LabelPosition: SwitchLabelBefore,
			})
			Switch(SwitchOptions{On: locked, Label: "Locked", Disabled: true})
		})
	}, 320, 220)

	if err := tt.Click("Locked"); err != nil {
		t.Fatal(err)
	}
	if locked.Peek() {
		t.Fatal("a disabled switch toggled")
	}
	// The label-before row still toggles from the label.
	if err := tt.Click("Before"); err != nil {
		t.Fatal(err)
	}
	if large.Peek() {
		t.Fatal("the label-before switch did not toggle")
	}
}

func TestSwitchGroup(t *testing.T) {
	a := ui.NewSignal(false)
	b := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		SwitchGroup(SwitchGroupOptions{
			Label:       "Alerts",
			Description: "Choose alerts",
			Orientation: GroupVertical,
		}, func() {
			Switch(SwitchOptions{On: a, Label: "Email"})
			Switch(SwitchOptions{On: b, Label: "SMS"})
		})
	}, 320, 240)
	if !tt.HasText("Alerts") {
		t.Fatalf("group label missing: %q", tt.Texts())
	}
	if err := tt.Click("Email"); err != nil {
		t.Fatal(err)
	}
	if !a.Peek() {
		t.Fatal("a group switch did not toggle")
	}
}

// TestSwitchThumbStretchesWhilePressed pins coss press feedback: a held
// switch widens its thumb over the track, and reduced motion still shows the
// held state without animating it.
func TestSwitchThumbStretchesWhilePressed(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		on := ui.NewSignal(false)
		tt := ui.NewTester(func() {
			theme.ApplyMode(false)
			ui.Column().Style(s.Padding(20)).Children(func() {
				Switch(SwitchOptions{On: on, Label: "Wi-Fi"})
			})
		}, 280, 120)
		tt.SetPreferences(ui.Preferences{TextScale: 1, ReduceMotion: reduced})
		r, ok := tt.Find("Wi-Fi")
		if !ok {
			t.Fatal("switch not found")
		}
		y := r.Y + r.H/2
		// Track pixels visible beside the thumb shrink as the thumb widens.
		trackPixels := func() int {
			img, n := tt.Image(), 0
			for x := int(r.X); x < int(r.X)+40; x++ {
				if v := img.RGBAAt(x, int(y)).R; v > 200 && v < 240 {
					n++
				}
			}
			return n
		}
		rest := trackPixels()
		tt.Press(ui.Point{X: r.X + 8, Y: y}, 0)
		tt.Advance(300 * time.Millisecond)
		held := trackPixels()
		tt.Release(ui.Point{X: r.X + 8, Y: y})
		tt.Advance(300 * time.Millisecond)
		if held >= rest {
			t.Fatalf("reduced=%v: held thumb did not widen: track pixels rest=%d held=%d", reduced, rest, held)
		}
	}
}

// A held thumb takes the slider's press treatment: 1.2 times its width
// within the State duration, with no delay.
func TestSwitchHeldThumbGrowsAsASliderThumb(t *testing.T) {
	on := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		ui.Column().Style(s.Padding(20)).Children(func() {
			Switch(SwitchOptions{On: on, Label: "Wi-Fi"})
		})
	}, 280, 120)
	r, ok := tt.Find("Wi-Fi")
	if !ok {
		t.Fatal("switch not found")
	}
	y := int(r.Y + r.H/2)
	trackPixels := func() int {
		img, n := tt.Image(), 0
		for x := int(r.X); x < int(r.X)+40; x++ {
			if v := img.RGBAAt(x, y).R; v > 200 && v < 240 {
				n++
			}
		}
		return n
	}
	rest := trackPixels()
	tt.Press(ui.Point{X: r.X + 8, Y: float32(y)}, 0)
	tt.Advance(theme.Motion().State)
	covered := rest - trackPixels()
	tt.Release(ui.Point{X: r.X + 8, Y: float32(y)})
	// The 16-pixel thumb grows by 3.2 pixels over the track.
	if covered < 2 || covered > 4 {
		t.Fatalf("held thumb covers %d more track pixels, want 3", covered)
	}
}

// TestSwitchLoadingKeepsValueAndBlocksPress pins the pending contract: the
// value stays, no change is reported, the row stays focusable and busy.
func TestSwitchLoadingKeepsValueAndBlocksPress(t *testing.T) {
	on := ui.NewSignal(true)
	loading := ui.NewSignal(true)
	var reports int
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Padding(20)).Children(func() {
			Switch(SwitchOptions{
				On: on, Label: "Sync", LoadingFunc: loading.Get,
				OnChange: func(bool) { reports++ },
			})
		})
	}, 280, 120)
	tt.Advance(200 * time.Millisecond)
	if err := tt.Click("Sync"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeySpace)
	if !on.Peek() || reports != 0 {
		t.Fatalf("pending switch: on=%v reports=%d", on.Peek(), reports)
	}
	if a, ok := tt.AccessByRole(ui.RoleSwitch, "Sync"); !ok || !a.Busy {
		t.Fatalf("pending switch busy=%v found=%v", a.Busy, ok)
	}
	if _, ok := tt.Find(locale.M().Loading); !ok {
		t.Fatal("no spinner on the thumb")
	}
	loading.Set(false)
	tt.Frame()
	if err := tt.Click("Sync"); err != nil {
		t.Fatal(err)
	}
	if on.Peek() || reports != 1 {
		t.Fatalf("after loading: on=%v reports=%d", on.Peek(), reports)
	}
}
