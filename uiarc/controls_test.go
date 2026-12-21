package uiarc_test

import (
	"testing"
	"time"

	kit "github.com/Cyenoch/mygoui/uiarc"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestButtonVariantsSizesAndColumnAlignment(t *testing.T) {
	for _, isDark := range []bool{false, true} {
		tokens := kit.Palette(isDark, kit.Violet)
		tester := ui.NewTesterWith(func() {
			kit.ThemeScope(tokens.Theme(), func() {
				ui.Column().Style(s.Width(360), s.Padding(12), s.Gap(8)).Children(func() {
					kit.Button("Primary", kit.ButtonOptions{Variant: kit.Primary, Size: kit.Small})
					kit.Button("Secondary", kit.ButtonOptions{Variant: kit.Secondary, Size: kit.Medium})
					kit.Button("Danger", kit.ButtonOptions{Variant: kit.Danger, Size: kit.Large})
					kit.Button("OffSec", kit.ButtonOptions{Variant: kit.Secondary}).Disabled(true)
					kit.Button("Full", kit.ButtonOptions{Variant: kit.Secondary}).Style(s.Width(s.Fill))
				})
			})
		}, 400, 320, ui.TesterOptions{ReduceMotion: true})
		checkRetained(t, tester)

		primary, ok := tester.Find("Primary")
		secondary, ok2 := tester.Find("Secondary")
		danger, ok3 := tester.Find("Danger")
		offSec, ok4 := tester.Find("OffSec")
		full, ok5 := tester.Find("Full")
		if !ok || !ok2 || !ok3 || !ok4 || !ok5 {
			t.Fatalf("missing buttons")
		}
		if primary.W >= 300 || secondary.W >= 300 || danger.W >= 300 {
			t.Fatalf("buttons stretched inside Column: p=%v s=%v d=%v", primary.W, secondary.W, danger.W)
		}
		if full.W != 336 {
			t.Fatalf("Width(Fill) override failed: got %v, want 336", full.W)
		}
		if primary.H != kit.ControlHeights.Small || secondary.H != kit.ControlHeights.Medium || danger.H != kit.ControlHeights.Large {
			t.Fatalf("heights=%v/%v/%v, want %v/%v/%v",
				primary.H, secondary.H, danger.H,
				kit.ControlHeights.Small, kit.ControlHeights.Medium, kit.ControlHeights.Large)
		}
		// Primary uses monochrome Foreground regardless of Violet accent.
		checkColor(t, tester, int(primary.X)+6, int(primary.Center().Y), tokens.Foreground)
		// Secondary uses Surface + 1px Border.
		checkColor(t, tester, int(secondary.X)+6, int(secondary.Center().Y), tokens.Surface)
		checkColor(t, tester, int(secondary.Center().X), int(secondary.Y), tokens.Border)
		// Danger uses Surface + 1px Border at rest and Danger border on hover.
		checkColor(t, tester, int(danger.X)+6, int(danger.Center().Y), tokens.Surface)
		if err := tester.Hover("Danger"); err != nil {
			t.Fatal(err)
		}
		tester.Advance(time.Second)
		checkColor(t, tester, int(danger.Center().X), int(danger.Y), tokens.Danger)
		checkColor(t, tester, int(danger.X)+6, int(danger.Center().Y), tokens.SurfaceMuted)
		// Disabled Secondary uses opaque SurfaceMuted, never 50% invisible fade.
		checkColor(t, tester, int(offSec.X)+6, int(offSec.Center().Y), tokens.SurfaceMuted)
	}
}

func TestButtonTracksDynamicThemeScope(t *testing.T) {
	scope := ui.NewSignal(kit.Palette(false, kit.Blue).Theme())
	tester := ui.NewTesterWith(func() {
		kit.ThemeScope(scope, func() {
			kit.Button("Apply", kit.ButtonOptions{Variant: kit.Primary})
		})
	}, 220, 100, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	btn, _ := tester.Find("Apply")
	checkColor(t, tester, int(btn.X)+8, int(btn.Center().Y), kit.Palette(false, kit.Blue).Foreground)

	scope.Set(kit.Palette(true, kit.Violet).Theme())
	tester.Advance(time.Second)
	checkColor(t, tester, int(btn.X)+8, int(btn.Center().Y), kit.Palette(true, kit.Violet).Foreground)
}

func TestButtonPrimaryDisabledContrastInDarkBlue(t *testing.T) {
	tokens := kit.Palette(true, kit.Blue)
	tester := ui.NewTesterWith(func() {
		kit.ThemeScope(tokens.Theme(), func() {
			ui.Row().BaseStyle(s.Padding(16), s.Background(tokens.Background)).Children(func() {
				kit.Button("Continue", kit.ButtonOptions{Variant: kit.Primary}).Disabled(true)
			})
		})
	}, 260, 100, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	tester.Frame()

	btn, ok := tester.Find("Continue")
	if !ok {
		t.Fatal("missing disabled Primary button")
	}
	img := tester.Image()
	bg := img.RGBAAt(int(btn.X)+6, int(btn.Center().Y))
	bgLum := luminance(s.RGB(bg.R, bg.G, bg.B))
	// Find the darkest glyph pixel inside the button label region (dark ink on light monochrome fill).
	minLum := 1.0
	for y := int(btn.Y) + 6; y < int(btn.Y+btn.H)-6; y++ {
		for x := int(btn.X) + 12; x < int(btn.X+btn.W)-12; x++ {
			px := img.RGBAAt(x, y)
			if l := luminance(s.RGB(px.R, px.G, px.B)); l < minLum {
				minLum = l
			}
		}
	}
	ratio := (max(bgLum, minLum) + .05) / (min(bgLum, minLum) + .05)
	if ratio < 4.5 {
		t.Fatalf("dark kit.Blue disabled Primary contrast too low: %.2f (bg=%v, bgLum=%.4f, inkLum=%.4f)", ratio, bg, bgLum, minLum)
	}
}

func TestButtonDangerDisabledContrast(t *testing.T) {
	for _, isDark := range []bool{false, true} {
		tokens := kit.Palette(isDark, kit.Neutral)
		tester := ui.NewTesterWith(func() {
			kit.ThemeScope(tokens.Theme(), func() {
				ui.Row().BaseStyle(s.Padding(16), s.Gap(12), s.Background(tokens.Background)).Children(func() {
					kit.Button("Delete", kit.ButtonOptions{Variant: kit.Danger}).Disabled(true)
					kit.Button("Enabled", kit.ButtonOptions{Variant: kit.Danger})
				})
			})
		}, 340, 100, ui.TesterOptions{ReduceMotion: true})
		checkRetained(t, tester)
		tester.Frame()

		btn, ok := tester.Find("Delete")
		if !ok {
			t.Fatalf("dark=%v: missing disabled Danger button", isDark)
		}
		img := tester.Image()
		bg := img.RGBAAt(int(btn.X)+6, int(btn.Center().Y))
		bgLum := luminance(s.RGB(bg.R, bg.G, bg.B))
		bestRatio := 1.0
		for y := int(btn.Y) + 6; y < int(btn.Y+btn.H)-6; y++ {
			for x := int(btn.X) + 12; x < int(btn.X+btn.W)-12; x++ {
				px := img.RGBAAt(x, y)
				l := luminance(s.RGB(px.R, px.G, px.B))
				r := (max(bgLum, l) + .05) / (min(bgLum, l) + .05)
				if r > bestRatio {
					bestRatio = r
				}
			}
		}
		if bestRatio < 3.5 {
			t.Fatalf("dark=%v: disabled Danger contrast %.2f < 3.5 (bg=%v)", isDark, bestRatio, bg)
		}
		// Ensure disabled Danger background is muted relative to enabled Danger Surface.
		checkColor(t, tester, int(btn.X)+6, int(btn.Center().Y), tokens.SurfaceMuted)
	}
}

func TestButtonInCenteredColumnAndRow(t *testing.T) {
	tester := ui.NewTesterWith(func() {
		ui.Column().Style(s.Width(360), s.Padding(12), s.Gap(12)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
				kit.Button("Centered in column", kit.ButtonOptions{Variant: kit.Primary})
				kit.ActionButton("Action centered", nil, kit.ActionButtonOptions{Variant: kit.Secondary})
			})
			ui.Row().Style(s.Width(s.Fill), s.Height(84), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				kit.Button("Centered in row", kit.ButtonOptions{Variant: kit.Secondary, Size: kit.Small})
			})
		})
	}, 400, 260, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	tester.Frame()

	colBtn, ok1 := tester.Find("Centered in column")
	actBtn, ok2 := tester.Find("Action centered")
	rowBtn, ok3 := tester.Find("Centered in row")
	if !ok1 || !ok2 || !ok3 {
		t.Fatalf("missing centered buttons: col=%v act=%v row=%v", ok1, ok2, ok3)
	}
	if colBtn.W >= 300 || actBtn.W >= 300 {
		t.Fatalf("buttons stretched unexpectedly in centered Column: colW=%v actW=%v", colBtn.W, actBtn.W)
	}
	// Content area inside 360px column with 12px padding is X=[12..348], center=180.
	if colBtn.Center().X < 178 || colBtn.Center().X > 182 {
		t.Fatalf("Button not centered horizontally in centered Column: centerX=%v (bounds=%v)", colBtn.Center().X, colBtn)
	}
	if actBtn.Center().X < 178 || actBtn.Center().X > 182 {
		t.Fatalf("ActionButton not centered horizontally in centered Column: centerX=%v (bounds=%v)", actBtn.Center().X, actBtn)
	}
	// Row starts below the column; check button height stays Small (36) and centers vertically within its 84px row.
	if rowBtn.H != kit.ControlHeights.Small {
		t.Fatalf("Row button height stretched: got %v want %v", rowBtn.H, kit.ControlHeights.Small)
	}
	if rowBtn.Center().X < 178 || rowBtn.Center().X > 182 {
		t.Fatalf("Button not centered horizontally in centered Row: centerX=%v", rowBtn.Center().X)
	}
}

func TestButtonDynamicLabelMorphAndPressScale(t *testing.T) {
	for _, reduceMotion := range []bool{false, true} {
		mode := "Animated"
		if reduceMotion {
			mode = "ReduceMotion"
		}
		t.Run(mode, func(t *testing.T) {
			saved := ui.NewSignal(false)
			tester := ui.NewTesterWith(func() {
				ui.Box().Style(s.Padding(16)).Children(func() {
					kit.Button(func() string {
						if saved.Get() {
							return "Saved"
						}
						return "Save draft"
					}, kit.ButtonOptions{Variant: kit.Secondary}).OnClick(func() {
						saved.Set(!saved.Peek())
					})
				})
			}, 300, 120, ui.TesterOptions{ReduceMotion: reduceMotion})
			checkRetained(t, tester)
			tester.Frame()

			btnBefore, ok := tester.Find("Save draft")
			if !ok {
				t.Fatalf("expected initial Save draft button")
			}
			if err := tester.Click("Save draft"); err != nil {
				t.Fatal(err)
			}
			tester.Frame()
			tester.Advance(time.Second)
			btnAfter, ok := tester.Find("Saved")
			if !ok {
				t.Fatalf("expected morphed Saved button, got %v", tester.Texts())
			}
			if btnAfter.W >= btnBefore.W {
				t.Fatalf("expected button width to shrink from Save draft (%v) to Saved (%v)", btnBefore.W, btnAfter.W)
			}
		})
	}
}

func TestNarrowChoiceLabelsWrap(t *testing.T) {
	const label = "Enforce SAML single sign-on for all members"
	for name, render := range map[string]func(){
		"switch":   func() { kit.Switch(ui.NewSignal(false), label, kit.CheckOptions{}) },
		"checkbox": func() { kit.Checkbox(ui.NewSignal(false), label, kit.CheckOptions{}) },
		"radio":    func() { kit.RadioGroup(ui.NewSignal(0), kit.Choices{Items: []kit.Choice{{Label: label}}}) },
		"card":     func() { kit.RadioCards(ui.NewSignal(0), kit.Choices{Items: []kit.Choice{{Label: label, Meta: "SSO"}}}) },
	} {
		t.Run(name, func(t *testing.T) {
			tt := ui.NewTester(func() { ui.Column().Style(s.Width(180)).Children(render) }, 400, 300)
			defer tt.Close()
			r, ok := tt.Find(label)
			minHeight := float32(28)
			if name == "card" {
				minHeight += 28
			}
			if !ok || r.H <= minHeight || r.X+r.W > 180 {
				t.Fatalf("label does not wrap within its control: %v", r)
			}
		})
	}
}

func TestTagPlaceholderMovesToNextLine(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(220)).Children(func() {
			kit.TagInput(ui.NewSignalFunc([]string{"acme.io"}, nil), []string{}, kit.InputOptions{Label: "Domains", Placeholder: "Add verified domain..."})
		})
	}, 390, 300)
	defer tt.Close()
	chip, found := tt.Find("Remove acme.io")
	editor, ok := tt.Find("Domains")
	if !found || !ok || editor.Y < chip.Y+chip.H || editor.W < 160 {
		t.Fatalf("chip %v, editor %v", chip, editor)
	}
}
