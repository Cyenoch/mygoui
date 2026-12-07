package form

import (
	"testing"

	"github.com/Cyenoch/mygoui/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestSliderDragAndKeyboard(t *testing.T) {
	value := ui.NewSignal(50.0)
	tt := ui.NewTester(func() {
		ui.Column().Style(style.Padding(20), style.Width(style.Fill)).Children(func() {
			Slider(SliderOptions{
				State: SliderState{Value: value},
				Label: "Volume",
				Min:   0,
				Max:   100,
				Step:  10,
				Marks: []SliderMark{{Value: 0, Label: "0"}, {Value: 50, Label: "50"}, {Value: 100, Label: "100"}},
			})
		})
	}, 360, 160)

	header, ok := tt.Find("Volume")
	if !ok {
		t.Fatal("the slider label is not rendered")
	}
	if !tt.HasText("50") {
		t.Fatalf("output missing: %q", tt.Texts())
	}
	const pad = float32(14)
	left, width := header.X, float32(360)-2*header.X
	y := header.Y + header.H + theme.Space4 + 10
	at := func(f float32) float32 { return left + pad + (width-2*pad)*f }
	// A press at 30% of the padded content box snaps to 30.
	tt.Press(ui.Point{X: at(0.3), Y: y}, 0)
	tt.Release(ui.Point{X: at(0.3), Y: y})
	if value.Peek() != 30 {
		t.Fatalf("a press at 30%% set %v", value.Peek())
	}
	// Dragging is live: a move before release changes the value.
	tt.Press(ui.Point{X: at(0.3), Y: y}, 0)
	tt.MoveTo(ui.Point{X: at(0.7), Y: y})
	if value.Peek() != 70 {
		t.Fatalf("a drag to 70%% set %v", value.Peek())
	}
	tt.Release(ui.Point{X: at(0.7), Y: y})
	// The arrows move by Step; Home and End go to the bounds.
	tt.Key(0, ui.KeyRight)
	if value.Peek() != 80 {
		t.Fatalf("Right set %v, want 80", value.Peek())
	}
	tt.Key(0, ui.KeyHome)
	if value.Peek() != 0 {
		t.Fatalf("Home set %v", value.Peek())
	}
	tt.Key(0, ui.KeyEnd)
	if value.Peek() != 100 {
		t.Fatalf("End set %v", value.Peek())
	}
}

func TestSliderMarksSitInTrackRow(t *testing.T) {
	value := ui.NewSignal(50.0)
	tt := ui.NewTester(func() {
		ui.Column().Style(style.Padding(20), style.Width(style.Fill)).Children(func() {
			Slider(SliderOptions{
				State: SliderState{Value: value}, Label: "Volume",
				HideOutput: true, Min: 0, Max: 100,
				Marks: []SliderMark{
					{Value: 0, Label: "0"},
					{Value: 50, Label: "50"},
					{Value: 100, Label: "100"},
				},
			})
		})
	}, 360, 200)

	header, ok := tt.Find("Volume")
	if !ok {
		t.Fatal("the slider label is not rendered")
	}
	const trackH, tickH, markH, pad = float32(20), float32(4), float32(24), float32(14)
	left, width := header.X, float32(360)-2*header.X
	markTop := header.Y + header.H + theme.Space4 + trackH + theme.Space4
	want := []float32{left + pad, left + width/2, left + width - pad}
	for i, s := range []string{"0", "50", "100"} {
		r, ok := tt.Find(s)
		if !ok {
			t.Fatalf("mark %q is not rendered", s)
		}
		// The label lies within the marks row right below the track, under
		// its tick rather than across it.
		if r.Y < markTop+tickH-0.5 || r.Y+r.H > markTop+markH+0.5 {
			t.Fatalf("mark %q sits at y %v..%v, want below the tick within %v..%v", s, r.Y, r.Y+r.H, markTop+tickH, markTop+markH)
		}
		// Its center lines up with the thumb at the same value, inside the
		// track's padded end.
		if c := r.X + r.W/2; c < want[i]-1.5 || c > want[i]+1.5 {
			t.Fatalf("mark %q center is %.1f, want %.1f", s, c, want[i])
		}
	}
}

func TestSliderDisabled(t *testing.T) {
	value := ui.NewSignal(40.0)
	tt := ui.NewTester(func() {
		ui.Column().Style(style.Padding(20), style.Width(style.Fill)).Children(func() {
			Slider(SliderOptions{
				State: SliderState{Value: value}, Label: "Locked",
				Min: 0, Max: 100, Disabled: true,
			})
		})
	}, 320, 140)
	header, ok := tt.Find("Locked")
	if !ok {
		t.Fatal("the slider label is not rendered")
	}
	y := header.Y + header.H + theme.Space4 + 10
	tt.ClickAt(ui.Point{X: header.X + (float32(320)-2*header.X)/2, Y: y})
	if value.Peek() != 40 {
		t.Fatalf("a disabled slider set %v", value.Peek())
	}
}

func TestSliderRangeKeepsThumbsOrdered(t *testing.T) {
	low := ui.NewSignal(20.0)
	high := ui.NewSignal(80.0)
	tt := ui.NewTester(func() {
		ui.Column().Style(style.Padding(20), style.Width(style.Fill)).Children(func() {
			Slider(SliderOptions{
				State: SliderState{Low: low, High: high},
				Label: "Price",
				Min:   0,
				Max:   100,
				Step:  10,
			})
		})
	}, 360, 140)

	header, ok := tt.Find("Price")
	if !ok {
		t.Fatal("the range labels are not rendered")
	}
	left, width := header.X, float32(360)-2*header.X
	y := header.Y + header.H + theme.Space4 + 10
	// Pressing at 60% moves the nearest knob, the high one.
	tt.ClickAt(ui.Point{X: left + 10 + (width-20)*0.6, Y: y})
	if low.Peek() != 20 || high.Peek() != 60 {
		t.Fatalf("a click at 60%%: low %v high %v", low.Peek(), high.Peek())
	}
	// The high knob has the focus; Right moves it by Step.
	tt.Key(0, ui.KeyRight)
	if high.Peek() != 70 {
		t.Fatalf("Right on the high knob: %v", high.Peek())
	}
	if low.Peek() > high.Peek() {
		t.Fatalf("thumbs crossed: low %v high %v", low.Peek(), high.Peek())
	}
	// Dragging the low knob past the high one stops at it.
	lowX := left + 10 + (width-20)*(float32(low.Peek())/100)
	tt.Press(ui.Point{X: lowX, Y: y}, 0)
	tt.MoveTo(ui.Point{X: left + width - 10, Y: y})
	tt.Release(ui.Point{X: left + width - 10, Y: y})
	if low.Peek() > high.Peek() {
		t.Fatalf("drag crossed the thumbs: low %v high %v", low.Peek(), high.Peek())
	}
	if low.Peek() != high.Peek() {
		t.Fatalf("the low knob stopped at %v, high is %v", low.Peek(), high.Peek())
	}
}

func TestSliderVertical(t *testing.T) {
	value := ui.NewSignal(25.0)
	tt := ui.NewTester(func() {
		ui.Column().Style(style.Padding(20), style.Align(style.Center)).Children(func() {
			Slider(SliderOptions{
				State: SliderState{Value: value}, Label: "Level",
				Min: 0, Max: 100, Vertical: true, Height: 120,
			})
		})
	}, 240, 260)
	r, ok := tt.Find("Level")
	if !ok {
		t.Fatal("the vertical slider is not rendered")
	}
	if r.H <= r.W {
		t.Fatalf("vertical slider is %v, want taller than wide", r)
	}
	// The bottom of the padded content box is lo, the top is hi.
	pt := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H - 14}
	tt.Press(pt, 0)
	tt.Release(pt)
	if value.Peek() != 0 {
		t.Fatalf("the bottom set %v", value.Peek())
	}
	tt.Key(0, ui.KeyUp)
	if value.Peek() != 1 {
		t.Fatalf("Up set %v, want 1", value.Peek())
	}
	tt.Key(0, ui.KeyEnd)
	if value.Peek() != 100 {
		t.Fatalf("End set %v", value.Peek())
	}
}

func TestSliderFormatAndDescription(t *testing.T) {
	value := ui.NewSignal(0.0)
	tt := ui.NewTester(func() {
		ui.Column().Style(style.Padding(20), style.Width(style.Fill)).Children(func() {
			Slider(SliderOptions{
				State:       SliderState{Value: value},
				Label:       "Opacity",
				Description: "How solid it looks",
				Min:         0,
				Max:         1,
				Step:        0.1,
				Format:      func(v float64) string { return sliderNumberFormat(0.1)(v) + "%" },
			})
		})
	}, 320, 160)
	if !tt.HasText("How solid it looks") {
		t.Fatalf("description missing: %q", tt.Texts())
	}
	if !tt.HasText("0.0%") {
		t.Fatalf("formatted output missing: %q", tt.Texts())
	}
}

func TestSliderShowsFractionalStepExactly(t *testing.T) {
	value := ui.NewSignal(0.25)
	tt := ui.NewTester(func() {
		Slider(SliderOptions{State: SliderState{Value: value}, Label: "Gain", Max: 1, Step: 0.25})
	}, 360, 120)
	if !tt.HasText("0.25") {
		t.Fatalf("value text = %q, want 0.25", tt.Texts())
	}
}
