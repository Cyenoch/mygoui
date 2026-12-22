package uiarc_test

import (
	"testing"
	"time"

	kit "github.com/Cyenoch/mygoui/uiarc"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestTextRevealMotionAndReduceMotion(t *testing.T) {
	t.Run("Animated", func(t *testing.T) {
		replay := ui.NewSignal(0)
		tester := ui.NewTesterWith(func() {
			ui.Column().Style(s.Padding(16), s.Gap(12)).Children(func() {
				kit.TextReveal("Crafted native motion", kit.TextRevealOptions{
					Replay: replay,
				})
				kit.TextReveal("First line\nSecond line", kit.TextRevealOptions{
					Mode:   kit.RevealByLine,
					Replay: replay,
				})
			})
		}, 420, 220, ui.TesterOptions{ReduceMotion: false})
		checkRetained(t, tester)
		tester.Frame()

		// Mid-animation: animated chunks are still moving toward settled state.
		tester.Advance(40 * time.Millisecond)
		if !tester.HasText("Crafted") || !tester.HasText("First line") {
			t.Fatalf("missing revealed text tokens: %v", tester.Texts())
		}
		tester.Advance(time.Second)

		// Replay restarts animation cleanly without recreating elements.
		madeBefore := tester.Stats().Made
		replay.Set(replay.Peek() + 1)
		tester.Frame()
		if !tester.FrameRequested() {
			t.Fatal("expected Replay signal to re-trigger TextReveal animation")
		}
		tester.Advance(time.Second)
		if tester.Stats().Made != madeBefore {
			t.Fatalf("Replay recreated elements: before=%d after=%d", madeBefore, tester.Stats().Made)
		}
	})

	t.Run("ReduceMotion", func(t *testing.T) {
		replay := ui.NewSignal(0)
		tester := ui.NewTesterWith(func() {
			ui.Column().Style(s.Padding(16), s.Gap(12)).Children(func() {
				kit.TextReveal("Immediate visible words", kit.TextRevealOptions{
					Replay: replay,
				})
			})
		}, 420, 160, ui.TesterOptions{ReduceMotion: true})
		checkRetained(t, tester)
		tester.Frame()

		if tester.FrameRequested() || tester.Timers() != 0 {
			t.Fatalf("ReduceMotion kept TextReveal animating: frameReq=%v timers=%d", tester.FrameRequested(), tester.Timers())
		}
		if !tester.HasText("Immediate") || !tester.HasText("words") {
			t.Fatalf("missing TextReveal words under ReduceMotion: %v", tester.Texts())
		}
		replay.Set(1)
		tester.Frame()
		if tester.FrameRequested() {
			t.Fatal("ReduceMotion animated on TextReveal replay")
		}
	})
}

func TestOutgoingLabelKeepsItsWidth(t *testing.T) {
	for _, kind := range []string{"morph", "slot"} {
		t.Run(kind, func(t *testing.T) {
			label := ui.NewSignal("Save draft")
			var next ui.Element
			tt := ui.NewTester(func() {
				ui.Row().Children(func() {
					if kind == "morph" {
						kit.TextMorph(label.Get)
					} else {
						kit.SlotText(label.Get)
					}
					next = ui.Text("Next")
				})
			}, 300, 100)
			checkRetained(t, tt)
			tt.Advance(time.Second)
			start := next.LayoutBounds().X
			label.Set("Saved")
			for frame := range 6 {
				tt.Frame()
				if x := next.LayoutBounds().X; x < start-1 {
					t.Fatalf("frame %d: adjacent text moved over fading glyphs (%g to %g)", frame, start, x)
				}
			}
			tt.Advance(2 * time.Second)
			if next.LayoutBounds().X >= start || tt.Animating() {
				t.Fatal("label did not settle at its new width")
			}
		})
	}
}

func TestTextMorphTransitionAndReduceMotion(t *testing.T) {
	for _, reduceMotion := range []bool{false, true} {
		mode := "Animated"
		if reduceMotion {
			mode = "ReduceMotion"
		}
		t.Run(mode, func(t *testing.T) {
			saved := ui.NewSignal(false)
			tester := ui.NewTesterWith(func() {
				ui.Box().Style(s.Padding(16)).Children(func() {
					kit.TextMorph(func() string {
						if saved.Get() {
							return "Saved"
						}
						return "Save draft"
					})
				})
			}, 320, 120, ui.TesterOptions{ReduceMotion: reduceMotion})
			checkRetained(t, tester)
			tester.Frame()

			if !tester.HasExactText("Save draft") {
				t.Fatalf("expected initial Save draft, got %v", tester.Texts())
			}
			saved.Set(true)
			tester.Frame()
			if !reduceMotion && !tester.FrameRequested() {
				t.Fatal("expected TextMorph to animate transition when ReduceMotion=false")
			}
			tester.Advance(time.Second)
			if !tester.HasExactText("Saved") {
				t.Fatalf("expected morphed Saved text, got %v", tester.Texts())
			}
		})
	}
}

func TestSlotTextVerticalRollAndReduceMotion(t *testing.T) {
	t.Run("Animated", func(t *testing.T) {
		count := ui.NewSignal(128)
		tester := ui.NewTesterWith(func() {
			ui.Box().Style(s.Padding(16)).Children(func() {
				kit.SlotText(func() string {
					if count.Get() == 128 {
						return "128"
					}
					return "129"
				})
			})
		}, 240, 100, ui.TesterOptions{ReduceMotion: false})
		checkRetained(t, tester)
		tester.Frame()

		if !tester.HasExactText("128") {
			t.Fatalf("expected initial 128, got %v", tester.Texts())
		}
		count.Set(129)
		tester.Frame()
		if !tester.FrameRequested() {
			t.Fatal("expected SlotText to animate vertical roll when ReduceMotion=false")
		}
		tester.Advance(time.Second)
		if !tester.HasExactText("129") {
			t.Fatalf("expected settled 129, got %v", tester.Texts())
		}
	})

	t.Run("ReduceMotion", func(t *testing.T) {
		status := ui.NewSignal("Idle")
		tester := ui.NewTesterWith(func() {
			ui.Box().Style(s.Padding(16)).Children(func() {
				kit.SlotText(status.Get, kit.SlotTextOptions{Direction: kit.SlotDown})
			})
		}, 240, 100, ui.TesterOptions{ReduceMotion: true})
		checkRetained(t, tester)
		tester.Frame()

		status.Set("Ready")
		tester.Frame()
		if tester.FrameRequested() {
			t.Fatal("expected immediate replacement without frame loop under ReduceMotion")
		}
		if !tester.HasExactText("Ready") || tester.HasExactText("Idle") {
			t.Fatalf("expected Ready to replace Idle immediately, got %v", tester.Texts())
		}
	})

	t.Run("NilCallbackAndEmptyTextRevealZeroStaticEffects", func(t *testing.T) {
		tester := ui.NewTesterWith(func() {
			ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
				kit.SlotText(nil)
				kit.TextReveal("", kit.TextRevealOptions{Mode: kit.RevealByLine})
			})
		}, 240, 100, ui.TesterOptions{ReduceMotion: false})
		checkRetained(t, tester)
		tester.Frame()
		if len(tester.StaticEffects()) != 0 {
			t.Fatalf("expected 0 StaticEffects for SlotText(nil), got %v", tester.StaticEffects())
		}
	})
}
