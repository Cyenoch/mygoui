package mygoui_test

import (
	"strconv"
	"testing"
	"time"

	kit "github.com/Cyenoch/mygoui"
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
