package uiarc_test

import (
	"bytes"
	"math"
	"strconv"
	"testing"
	"time"

	kit "github.com/Cyenoch/mygoui/uiarc"
	style "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestScrubInputSharesNumberAndUndoBoundary(test *testing.T) {
	width := ui.NewSignal(10.0)
	var edits [][2]float64
	tester := ui.NewTesterWith(func() {
		kit.ScrubInput(width, kit.ScrubInputOptions{
			NumberOptions: kit.NumberOptions{Label: "Width", Min: 0, Max: 100, Step: .5},
			Handle:        kit.Slot{Render: func() ui.Element { return ui.Text("W") }},
			Drag: ui.ScrubOptions{OnScrubEnd: func(from, to float64) {
				edits = append(edits, [2]float64{from, to})
			}},
		})
	}, 360, 80, ui.TesterOptions{})
	checkRetained(test, tester)
	handle, found := tester.Find("W")
	if !found {
		test.Fatal("missing custom drag handle")
	}
	start := handle.Center()
	tester.Drag(start, ui.Point{X: start.X + 20, Y: start.Y})
	if len(edits) != 1 || edits[0] != [2]float64{10, 15} || width.Peek() != 15 {
		test.Fatalf("drag gave %v and edits %v", width.Peek(), edits)
	}
	tester.Key(0, ui.KeyTab)
	tester.Key(0, ui.KeyUp)
	if width.Peek() != 15.5 {
		test.Fatalf("number editor stepped from stale value: %v", width.Peek())
	}
}

func TestDecimalInputRejectsExcessPrecision(test *testing.T) {
	amount := ui.NewSignal("0.10")
	tester := ui.NewTesterWith(func() {
		kit.DecimalInput(amount, kit.DecimalOptions{Label: "Amount", Min: "0", Step: "0.01"})
	}, 300, 100, ui.TesterOptions{})
	checkRetained(test, tester)
	tester.Key(0, ui.KeyTab)
	tester.Key(ui.Cmd, ui.KeyA)
	tester.Type("0.125")
	field, found := tester.AccessByRole(ui.RoleTextField, "Amount")
	if !found || !field.Invalid || amount.Peek() != "0.10" {
		test.Fatalf("invalid amount committed or not announced: %q, %+v", amount.Peek(), field)
	}
	tester.Key(ui.Cmd, ui.KeyA)
	tester.Type("1,234.50")
	tester.Key(0, ui.KeyUp)
	if amount.Peek() != "1234.51" {
		test.Fatalf("decimal step: %q", amount.Peek())
	}
}

func TestSliderTracksKeyboardWithoutLayout(test *testing.T) {
	value := ui.NewSignal(25.0)
	tester := ui.NewTesterWith(func() {
		kit.Slider(value, kit.NumberOptions{Label: "Gain", Max: 100, Step: 5, Style: []style.Attr{style.Width(200)}})
	}, 320, 100, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)
	if err := tester.Focus("Gain"); err != nil {
		test.Fatal(err)
	}
	before := tester.Stats()
	tester.Key(0, ui.KeyRight)
	after := tester.Stats()
	if after.Made != before.Made || after.Arranged != before.Arranged {
		test.Fatal("slider step rebuilt or reflowed the view")
	}
	info, found := tester.AccessByRole(ui.RoleSlider, "Gain")
	if !found || info.Now != 30 || info.Step != 5 || info.Bounds.W != 200 {
		test.Fatalf("unexpected slider %+v", info)
	}
	tester.SetDirection(ui.RightToLeft)
	tester.Key(0, ui.KeyRight)
	if value.Peek() != 25 {
		test.Fatal("Right should decrease gain in RTL")
	}
}

func TestRangeStopsAtSiblingThumb(test *testing.T) {
	low, high := ui.NewSignal(2.0), ui.NewSignal(8.0)
	tester := ui.NewTesterWith(func() {
		kit.RangeSlider(low, high, kit.NumberOptions{Label: "Price", Max: 10, Step: 1})
	}, 300, 100, ui.TesterOptions{})
	checkRetained(test, tester)
	tester.Key(0, ui.KeyTab)
	tester.Key(0, ui.KeyEnd)
	if low.Peek() != 8 || high.Peek() != 8 {
		test.Fatal("minimum crossed maximum")
	}
	tester.Key(0, ui.KeyTab)
	tester.Key(0, ui.KeyEnd)
	if low.Peek() != 8 || high.Peek() != 10 {
		test.Fatal("maximum not independently reachable")
	}
}

func TestStepperAndRatingBounds(test *testing.T) {
	copies, stars := ui.NewSignal(1.0), ui.NewSignal(3)
	tester := ui.NewTesterWith(func() {
		ui.Column().Children(func() {
			kit.Stepper(copies, kit.NumberOptions{Label: "Copies", Min: 1, Max: 3, Step: 1})
			kit.Rating(stars, 5, "Quality")
		})
	}, 300, 140, ui.TesterOptions{})
	checkRetained(test, tester)
	if err := tester.Focus("Copies"); err != nil {
		test.Fatal(err)
	}
	tester.Key(0, ui.KeyEnd)
	tester.Key(0, ui.KeyUp)
	if copies.Peek() != 3 {
		test.Fatal("stepper exceeded maximum")
	}
	tester.Key(0, ui.KeyTab)
	tester.Key(0, ui.KeyHome)
	if stars.Peek() != 0 {
		test.Fatal("rating could not be cleared by keyboard")
	}
}

func BenchmarkRetainedSlider(bench *testing.B) {
	value := ui.NewSignal(0.0)
	tester := ui.NewTesterWith(func() {
		kit.Slider(value, kit.NumberOptions{Label: "Opacity", Max: 1})
	}, 260, 80, ui.TesterOptions{ReduceMotion: true})
	bench.Cleanup(tester.Close)
	bench.ReportAllocs()
	for bench.Loop() {
		value.Set(1 - value.Peek())
		tester.Frame()
	}
}

func TestNumberInputUnifiedShellAndBounds(test *testing.T) {
	tokens := kit.Palette(false, kit.Violet)
	count := ui.NewSignal(1.0)
	tester := ui.NewTesterWith(func() {
		kit.ThemeScope(tokens.Theme(), func() {
			ui.Column().Style(style.Padding(16)).Children(func() {
				kit.NumberInput(count, kit.NumberOptions{Label: "Copies", Min: 1, Max: 3, Step: 1, Style: []style.Attr{style.Width(180)}})
			})
		})
	}, 260, 100, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)

	editor, ok1 := tester.Find("Copies")
	dec, ok2 := tester.Find("Decrease")
	inc, ok3 := tester.Find("Increase")
	if !ok1 || !ok2 || !ok3 {
		test.Fatalf("missing number input parts")
	}
	if dec.H != 34 || inc.H != 34 || dec.Center().Y != editor.Center().Y || inc.Center().Y != editor.Center().Y ||
		!(dec.X < editor.X && editor.X+editor.W <= inc.X) {
		test.Fatalf("unified number layout mismatch: dec=%v editor=%v inc=%v", dec, editor, inc)
	}
	// 44px shell: 1px border + 4px pad above 34px buttons -> top border at dec.Y - 5, bottom at dec.Y + 38.
	checkColor(test, tester, int(editor.Center().X), int(dec.Y)-5, tokens.BorderStrong)
	checkColor(test, tester, int(editor.Center().X), int(dec.Y)+38, tokens.BorderStrong)
	if err := tester.Click("Increase"); err != nil {
		test.Fatal(err)
	}
	if count.Peek() != 2 {
		test.Fatalf("Increase gave %v, want 2", count.Peek())
	}
}

func TestSliderUsesCircularThumbAndControlTokens(test *testing.T) {
	tokens := kit.Palette(true, kit.Neutral)
	value := ui.NewSignal(50.0)
	tester := ui.NewTesterWith(func() {
		kit.ThemeScope(tokens.Theme(), func() {
			ui.Column().Style(style.Padding(16)).Children(func() {
				kit.Slider(value, kit.NumberOptions{Label: "Level", Max: 100, Step: 10, Style: []style.Attr{style.Width(222)}})
			})
		})
	}, 280, 80, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)

	sl, ok := tester.Find("Level")
	if !ok {
		test.Fatal("missing slider")
	}
	// Center of 222px slider at value=50 holds the 22x22 circular Control.Thumb.
	checkColor(test, tester, int(sl.Center().X), int(sl.Center().Y), tokens.Control.Thumb)
	// Left side of track holds Control.Fill, right side holds Control.Track.
	checkColor(test, tester, int(sl.X)+24, int(sl.Center().Y), tokens.Control.Fill)
	checkColor(test, tester, int(sl.X+sl.W)-24, int(sl.Center().Y), tokens.Control.Track)

	tester.Drag(sl.Center(), ui.Point{X: sl.X + sl.W - 11, Y: sl.Center().Y})
	tester.Advance(time.Second)
	if value.Peek() != 100 {
		test.Fatalf("drag to end gave %v, want 100", value.Peek())
	}
}

func TestSliderTicksStayInteriorToRoundedCapsAndRangeSnapsCleanly(test *testing.T) {
	tokens := kit.Palette(false, kit.Violet)
	val := ui.NewSignal(50.0)
	lo := ui.NewSignal(0.0)
	hi := ui.NewSignal(1.0)
	tester := ui.NewTesterWith(func() {
		kit.ThemeScope(tokens.Theme(), func() {
			ui.Column().Style(style.Padding(16), style.Gap(12)).Children(func() {
				kit.Slider(val, kit.NumberOptions{Label: "Ticks", Min: 0, Max: 100, Step: 25, Style: []style.Attr{style.Width(222)}})
				kit.RangeSlider(lo, hi, kit.NumberOptions{Label: "Alpha", Min: 0, Max: 1, Step: 0.1, Style: []style.Attr{style.Width(222)}})
			})
		})
	}, 280, 140, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)

	sl, ok := tester.Find("Ticks")
	if !ok {
		test.Fatal("missing slider")
	}
	// Left track cap starts at sl.X+11. Pixel at sl.X+10 (1px outside left cap) must remain Surface,
	// never polluted by an endpoint tick dot poking out of the rounded cap.
	checkColor(test, tester, int(sl.X)+10, int(sl.Center().Y), tokens.Surface)
	checkColor(test, tester, int(sl.X+sl.W)-10, int(sl.Center().Y), tokens.Surface)

	if err := tester.Focus("Alpha minimum"); err != nil {
		test.Fatal(err)
	}
	tester.Key(0, ui.KeyRight)
	tester.Key(0, ui.KeyRight)
	tester.Key(0, ui.KeyRight)
	if got := strconv.FormatFloat(lo.Peek(), 'f', -1, 64); got != "0.3" {
		test.Fatalf("RangeSlider 3x 0.1 steps gave %s, want clean 0.3", got)
	}
}

func TestSliderAndRatingAnimationsAndAmberGhostPreview(test *testing.T) {
	for _, reduceMotion := range []bool{false, true} {
		tokens := kit.Palette(false, kit.Violet)
		vol := ui.NewSignal(50.0)
		stars := ui.NewSignal(4)
		tester := ui.NewTesterWith(func() {
			kit.ThemeScope(tokens.Theme(), func() {
				ui.Column().Style(style.Padding(16), style.Gap(16)).Children(func() {
					kit.Slider(vol, kit.NumberOptions{Label: "Volume", Max: 100, Style: []style.Attr{style.Width(222)}})
					kit.Rating(stars, 5, "Score")
				})
			})
		}, 280, 160, ui.TesterOptions{ReduceMotion: reduceMotion})
		checkRetained(test, tester)

		sl, ok1 := tester.Find("Volume")
		rat, ok2 := tester.Find("Score")
		if !ok1 || !ok2 {
			test.Fatalf("missing controls: sl=%v rat=%v", ok1, ok2)
		}

		// 1. Hovering Slider triggers thumbMotion spring in normal mode, zero frames under ReduceMotion.
		tester.MoveTo(sl.Center())
		if got := tester.Animating(); got != !reduceMotion {
			test.Fatalf("reduceMotion=%v: hovering Slider Animating=%v, want %v", reduceMotion, got, !reduceMotion)
		}
		tester.Advance(time.Second)
		if tester.Animating() {
			test.Fatalf("reduceMotion=%v: Slider hover animation did not settle", reduceMotion)
		}

		// 2. Hovering star 0 (< current 4) animates scale/tint in normal mode, settles,
		// and renders dimmed Amber.Alpha(.30) ghost on star 2.
		tester.MoveTo(ui.Point{X: rat.X + 16, Y: rat.Center().Y})
		if !reduceMotion && !tester.Animating() {
			test.Fatal("expected Rating hover animation")
		}
		tester.Advance(time.Second)
		if tester.Animating() {
			test.Fatalf("reduceMotion=%v: Rating hover animation did not settle", reduceMotion)
		}
		// Star index 2 (center x = rat.X + 2*(32+2) + 16) is above hovered star 0 but < rated 4 -> Amber.Alpha(.30) ghost over Surface.
		star2 := tester.Image().RGBAAt(int(rat.X)+2*34+16, int(rat.Center().Y))
		if star2.R <= star2.B+20 || star2.B <= tokens.Tones.Amber.B+40 {
			test.Fatalf("reduceMotion=%v: expected dimmed amber ghost on star 2, got RGBA %v (full amber %v)",
				reduceMotion, star2, tokens.Tones.Amber)
		}
	}
}

func TestNumberInputSymmetricButtonsAndCenteredAffix(test *testing.T) {
	tokens := kit.Palette(false, kit.Blue)
	for _, tc := range []struct {
		name   string
		width  float32
		prefix string
		suffix string
	}{
		{name: "narrow_suffix", width: 116, suffix: "px"},
		{name: "wide_prefix_suffix", width: 180, prefix: "$", suffix: "k"},
	} {
		test.Run(tc.name, func(t *testing.T) {
			val := ui.NewSignal(24.0)
			tester := ui.NewTesterWith(func() {
				kit.ThemeScope(tokens.Theme(), func() {
					ui.Column().Style(style.Padding(16)).Children(func() {
						kit.NumberInput(val, kit.NumberOptions{
							Label:  "Pad",
							Min:    0,
							Max:    100,
							Step:   2,
							Prefix: tc.prefix,
							Suffix: tc.suffix,
							Style:  []style.Attr{style.Width(tc.width)},
						})
					})
				})
			}, 260, 100, ui.TesterOptions{ReduceMotion: true})
			checkRetained(t, tester)

			dec, ok1 := tester.Find("Decrease")
			inc, ok2 := tester.Find("Increase")
			ed, ok3 := tester.Find("Pad")
			if !ok1 || !ok2 || !ok3 {
				t.Fatalf("missing number input controls: dec=%v inc=%v ed=%v", ok1, ok2, ok3)
			}
			// Shell starts at padding x=16 with exact width tc.width; verify top/bottom borders and symmetric insets.
			shell := ui.Rect{X: 16, Y: dec.Y - 5, W: tc.width, H: 44}
			checkColor(t, tester, int(shell.Center().X), int(shell.Y), tokens.BorderStrong)
			checkColor(t, tester, int(shell.Center().X), int(shell.Y+shell.H)-1, tokens.BorderStrong)
			if dec.W != 34 || inc.W != 34 || dec.H != 34 || inc.H != 34 {
				t.Fatalf("step buttons not uniform 34x34: dec=%v inc=%v", dec, inc)
			}
			leftInset := dec.X - shell.X
			rightInset := (shell.X + shell.W) - (inc.X + inc.W)
			if math.Abs(float64(leftInset-rightInset)) > 0.5 || rightInset < 4.5 || inc.X+inc.W > shell.X+shell.W-4 {
				t.Fatalf("asymmetric or clipped step buttons: leftInset=%.1f rightInset=%.1f shell=%v dec=%v inc=%v",
					leftInset, rightInset, shell, dec, inc)
			}

			// Measure combined [Prefix] [Value] [Suffix] span and assert it is centered inside the shell.
			spanLeft, spanRight := ed.X, ed.X+ed.W
			if tc.prefix != "" {
				if pr, ok := tester.Find(tc.prefix); ok {
					spanLeft = min(spanLeft, pr.X)
				}
			}
			if tc.suffix != "" {
				if sf, ok := tester.Find(tc.suffix); ok {
					spanRight = max(spanRight, sf.X+sf.W)
				}
			}
			midCenter := (spanLeft + spanRight) / 2
			if math.Abs(float64(midCenter-shell.Center().X)) > 2.5 {
				t.Fatalf("affix+value group not centered: midCenter=%.1f shellCenter=%.1f (span=%.1f..%.1f)",
					midCenter, shell.Center().X, spanLeft, spanRight)
			}
		})
	}
}

func TestRangeSliderThumbHitAndOverlap(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		low, high := ui.NewSignal(2.5), ui.NewSignal(7.5)
		tt := ui.NewTester(func() {
			kit.RangeSlider(low, high, kit.NumberOptions{Label: "Price", Max: 10, Step: .1, Style: []style.Attr{style.Width(222)}})
		}, 222, 80)
		defer tt.Close()
		tt.SetDirection(direction)
		tt.Frame()
		sign := float32(1)
		if direction == ui.RightToLeft {
			sign = -1
		}
		track, ok := tt.Find("Price")
		if !ok {
			t.Fatal("missing track")
		}
		thumb, ok := tt.Find("Price minimum")
		if !ok || thumb.W != 22 || thumb.Center().X != track.Center().X-50*sign {
			t.Fatalf("thumb %v, track %v", thumb, track)
		}
		grab := thumb.Center()
		grab.X += 6 * sign
		tt.ClickAt(grab)
		if low.Peek() != 2.5 || high.Peek() != 7.5 {
			t.Fatalf("thumb jumped on press: %v..%v", low.Peek(), high.Peek())
		}
		tt.Drag(grab, ui.Point{X: grab.X + 20*sign, Y: grab.Y})
		if low.Peek() != 3.5 || high.Peek() != 7.5 {
			t.Fatalf("thumb drag lost grab offset: %v..%v", low.Peek(), high.Peek())
		}
		tt.Key(0, ui.KeyEnd)
		if low.Peek() != 7.5 {
			t.Fatalf("minimum lost focus: %v", low.Peek())
		}
		start := ui.Point{X: track.Center().X + 50*sign, Y: thumb.Center().Y}
		tt.Drag(start, ui.Point{X: start.X - 40*sign, Y: start.Y})
		if low.Peek() != 5.5 || high.Peek() != 7.5 {
			t.Fatalf("overlap drag: %v..%v", low.Peek(), high.Peek())
		}
		tt.Key(0, ui.KeyRight)
		if low.Peek() != 5.5+float64(sign)*.1 {
			t.Fatalf("logical arrow: %v", low.Peek())
		}
		low.Set(5)
		high.Set(5.4)
		tt.Frame()
		start = track.Center()
		tt.Drag(start, ui.Point{X: start.X - 40*sign, Y: start.Y})
		if low.Peek() != 3 || high.Peek() != 5.4 || !tt.Focused("Price minimum") {
			t.Fatalf("partial overlap (%v): %v..%v", direction, low.Peek(), high.Peek())
		}
	}
}

// Both drags end at the same values with the lower thumb held. Its pressed
// appearance must not depend on which thumb's hit box received the press.
func TestRangeSliderPressedThumb(t *testing.T) {
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		drag := func(initial float64) []byte {
			tt := ui.NewTesterWith(func() {
				kit.RangeSlider(ui.NewSignal(initial), ui.NewSignal(5.4), kit.NumberOptions{
					Label: "Price", Max: 10, Step: .1, Style: []style.Attr{style.Width(222)},
				})
			}, 222, 80, ui.TesterOptions{ReduceMotion: false})
			defer tt.Close()
			tt.SetDirection(dir)
			tt.Frame()
			thumb, ok := tt.Find("Price minimum")
			if !ok {
				t.Fatal("missing lower thumb")
			}
			end := thumb.Center()
			distance := float32(initial-3) * 20
			if dir == ui.RightToLeft {
				distance = -distance
			}
			end.X -= distance
			tt.Press(thumb.Center(), 0)
			tt.MoveTo(end)
			tt.Advance(time.Second)
			return bytes.Clone(tt.Image().Pix)
		}
		if !bytes.Equal(drag(4), drag(5)) {
			t.Fatalf("press feedback changed when thumbs overlapped in direction %v", dir)
		}
	}
}
