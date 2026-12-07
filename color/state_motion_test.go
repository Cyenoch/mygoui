package color

import (
	"image"
	"testing"
	"time"

	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// greenSum adds the green channel of every pixel, a measure of how much of
// the chosen colour the picker shows against the light page.
func greenSum(img *image.RGBA) int {
	n := 0
	for i := 1; i < len(img.Pix); i += 4 {
		n += int(img.Pix[i])
	}
	return n
}

// TestSwatchPickerChoiceBorderFades pins the chosen swatch's border
// arriving through a fade, not at once.
func TestSwatchPickerChoiceBorderFades(t *testing.T) {
	value := ui.NewSignal(s.Hex("#0a64b5"))
	colors := []s.Color{s.Hex("#e0010f"), s.Hex("#0a64b5")}
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			ColorSwatchPicker(ColorSwatchPickerOptions{
				Label: "Palette", Colors: colors, Names: []string{"Crimson", "Ocean"}, Value: value,
			})
		})
	}, 240, 120)
	tt.Frame()
	value.Set(colors[0])
	tt.Frame()
	tt.Advance(40 * time.Millisecond)
	mid := greenSum(tt.Image())
	tt.Advance(300 * time.Millisecond)
	end := greenSum(tt.Image())
	tt2 := ui.NewTester(func() {
		theme.ApplyMode(false)
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			ColorSwatchPicker(ColorSwatchPickerOptions{
				Label: "Palette", Colors: colors, Names: []string{"Crimson", "Ocean"}, Value: value,
			})
		})
	}, 240, 120)
	tt2.Frame()
	if built := greenSum(tt2.Image()); built != end {
		t.Fatalf("a palette built with a choice shows %d, want %d at once", built, end)
	}
	if mid == end {
		t.Fatal("the border reached its final colour at once")
	}
}

// TestSwatchTickDrawsInWhenSelected pins the marked swatch's tick drawing in.
func TestSwatchTickDrawsInWhenSelected(t *testing.T) {
	selected := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			ColorSwatch(ColorSwatchOptions{Color: s.Hex("#e0010f"), Label: "chip", SelectedFunc: selected.Get, Size: SwatchXL})
		})
	}, 160, 160)
	tt.Frame()
	none := greenSum(tt.Image())
	selected.Set(true)
	tt.Frame()
	tt.Advance(40 * time.Millisecond)
	mid := greenSum(tt.Image())
	tt.Advance(300 * time.Millisecond)
	end := greenSum(tt.Image())
	if mid <= none || mid >= end {
		t.Fatalf("tick ink: none %d, mid %d, settled %d", none, mid, end)
	}
}
