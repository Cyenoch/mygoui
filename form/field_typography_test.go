package form

import (
	"image"
	"math"
	"testing"

	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestFieldNativeHelpTypographyAndFocus(t *testing.T) {
	for _, tc := range []struct {
		name  string
		scale float32
	}{
		{name: "default", scale: 1},
		{name: "larger text", scale: 1.5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			value := ui.NewSignal("")
			other := ui.NewSignal("")
			var inputEl ui.Element
			var originalFont, restoredFont float32
			tt := ui.NewTester(func() {
				c := ui.Current()
				theme.ApplyMode(false)
				originalFont = c.Theme().FontSize
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Gap(10)).Children(func() {
					Field(FieldOptions{
						Label: "Account", Description: "Helpful description", Error: "Invalid input",
					}, func() {
						ui.TextInputBase(value).Style(s.Width(220), s.Height(28)).Ref(&inputEl)
					})
					Field(FieldOptions{Label: "Second", Description: "Another description"}, func() {
						ui.TextInputBase(other).Style(s.Width(220), s.Height(28))
					})
					restoredFont = c.Theme().FontSize
					ui.Text("Neighbor text")
				})
			}, 400, 350)
			tt.SetPreferences(ui.Preferences{TextScale: tc.scale})
			if originalFont != restoredFont {
				t.Fatalf("field changed theme font size from %v to %v", originalFont, restoredFont)
			}

			for _, text := range []struct {
				value  string
				size   float32
				weight int
				color  func(*ui.Theme) s.Color
			}{
				{"Account", 14 * tc.scale, theme.WeightMedium, func(t *ui.Theme) s.Color { return t.Text }},
				{"Helpful description", 12 * tc.scale, theme.WeightNormal, func(t *ui.Theme) s.Color { return t.TextMuted }},
				{"Invalid input", 12 * tc.scale, theme.WeightNormal, func(t *ui.Theme) s.Color { return t.Danger }},
				{"Another description", 12 * tc.scale, theme.WeightNormal, func(t *ui.Theme) s.Color { return t.TextMuted }},
				{"Neighbor text", originalFont, theme.WeightNormal, func(t *ui.Theme) s.Color { return t.Text }},
			} {
				ref := ui.NewTester(func() {
					c := ui.Current()
					theme.ApplyMode(false)
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
						ui.Text(text.value).Style(
							s.FontSize(text.size),
							s.FontWeight(s.Weight(text.weight)),
							s.TextColor(func() s.Color { return text.color(c.Theme()) }),
						)
					})
				}, 400, 100)
				ref.SetPreferences(ui.Preferences{TextScale: tc.scale})
				actual, actualOK := tt.Find(text.value)
				expected, expectedOK := ref.Find(text.value)
				if !actualOK || !expectedOK {
					t.Fatalf("missing text %q", text.value)
				}
				if math.Abs(float64(actual.W-expected.W)) > 0.5 || math.Abs(float64(actual.H-expected.H)) > 0.5 {
					t.Fatalf("%q bounds %+v, want size %v x %v", text.value, actual, expected.W, expected.H)
				}
				gotInk := fieldTextInk(tt.Image(), actual)
				wantInk := fieldTextInk(ref.Image(), expected)
				if wantInk == 0 || math.Abs(gotInk-wantInk) > wantInk*0.08 {
					t.Fatalf("%q ink %.0f differs from expected regular/medium face %.0f", text.value, gotInk, wantInk)
				}
			}

			if err := tt.Click("Account"); err != nil {
				t.Fatal(err)
			}
			if !inputEl.Focused() {
				t.Fatal("clicking the field label did not focus its native editor")
			}
			tt.Type("ok")
			if got := value.Peek(); got != "ok" {
				t.Fatalf("focused editor received %q", got)
			}
		})
	}
}

func fieldTextInk(img *image.RGBA, r ui.Rect) float64 {
	var ink float64
	for y := int(r.Y); y < int(math.Ceil(float64(r.Y+r.H))); y++ {
		for x := int(r.X); x < int(math.Ceil(float64(r.X+r.W))); x++ {
			p := img.RGBAAt(x, y)
			ink += float64(255 - int(p.R) + 255 - int(p.G) + 255 - int(p.B))
		}
	}
	return ink
}
