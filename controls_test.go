package mygoui_test

import (
	"testing"
	"time"

	kit "github.com/Cyenoch/mygoui"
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
