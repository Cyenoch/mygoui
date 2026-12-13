package mygoui_test

import (
	"math"
	"testing"
	"time"

	kit "github.com/Cyenoch/mygoui"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func luminance(color s.Color) float64 {
	linear := func(channel uint8) float64 {
		value := float64(channel) / 255
		if value <= .04045 {
			return value / 12.92
		}
		return math.Pow((value+.055)/1.055, 2.4)
	}
	return .2126*linear(color.R) + .7152*linear(color.G) + .0722*linear(color.B)
}

func TestContrast(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for accent := kit.Neutral; accent <= kit.Rose; accent++ {
			palette := kit.Palette(dark, accent)
			check := func(ink, fill s.Color) {
				t.Helper()
				foreground, background := luminance(ink), luminance(fill)
				if ratio := (max(foreground, background) + .05) / (min(foreground, background) + .05); ratio < 4.5 {
					t.Errorf("dark=%v accent=%v contrast %.2f for %v on %v", dark, accent, ratio, ink, fill)
				}
			}
			theme := palette.Theme()
			for _, fill := range []s.Color{theme.Accent, theme.AccentHover, theme.AccentPressed} {
				check(theme.AccentText, fill)
			}
			if accent == kit.Neutral {
				for _, surface := range []s.Color{palette.Background, palette.Surface, palette.SurfaceRaised, palette.SurfaceMuted} {
					for _, ink := range []s.Color{palette.Foreground, palette.TextSecondary, palette.TextMuted, palette.Danger, palette.Success, palette.Warning, palette.Info} {
						check(ink, surface)
					}
				}
			}
		}
	}
}

func TestOverriddenButtonKeepsKeyboardAndName(t *testing.T) {
	clicks := 0
	tester := ui.NewTesterWith(func() {
		kit.Button("Save", kit.ButtonOptions{Override: kit.Override{
			Style:    []s.Attr{s.Width(172)},
			Content:  kit.Slot{Render: func() ui.Element { return ui.Text("Commit") }, Style: []s.Attr{s.Width(92)}},
			Trailing: func() { ui.Text("⌘S") },
		}}).OnClick(func() { clicks++ })
	}, 320, 140, ui.TesterOptions{})
	t.Cleanup(tester.Close)
	root, ok := tester.Find("Save")
	label, found := tester.Find("Commit")
	if !ok || !found || root.W != 172 || label.W != 92 || !tester.HasExactText("⌘S") {
		t.Fatalf("button %v label %v texts %v", root, label, tester.Texts())
	}
	if err := tester.Focus("Save"); err != nil {
		t.Fatal(err)
	}
	tester.Key(0, ui.KeyEnter)
	if clicks != 1 {
		t.Fatalf("Enter fired %d times", clicks)
	}
}

func TestThemeSwitchPreservesContent(t *testing.T) {
	appearance := kit.NewAppearance(false, kit.Blue)
	tester := ui.NewTesterWith(func() {
		kit.KitProvider(appearance, func() {
			kit.ThemeSwitch(appearance, kit.Override{})
			kit.Button("Save", kit.ButtonOptions{}).Style(s.Width(120))
		})
	}, 320, 200, ui.TesterOptions{})
	t.Cleanup(tester.Close)
	before := tester.Stats().Made
	for reveal := kit.Crossfade; reveal <= kit.Rise; reveal++ {
		appearance.Reveal.Set(reveal)
		if err := tester.Click("Dark mode"); err != nil {
			t.Fatal(err)
		}
		tester.Advance(time.Second)
		if tester.Checked("Dark mode") != appearance.Dark.Peek() {
			t.Fatal("incorrect checked state")
		}
		if tester.Stats().Made != before {
			t.Fatal("appearance change remounted view")
		}
		checkColor(t, tester, 300, 180, kit.Palette(appearance.Dark.Peek(), kit.Blue).Background)
	}
	appearance.Accent.Set(kit.Rose)
	tester.Advance(time.Second)
	button, _ := tester.Find("Save")
	checkColor(t, tester, int(button.X)+12, int(button.Center().Y), kit.Palette(false, kit.Rose).Accent)
}

func checkColor(t *testing.T, tester *ui.Tester, x, y int, want s.Color) {
	t.Helper()
	got := tester.Image().RGBAAt(x, y)
	if got.R != want.R || got.G != want.G || got.B != want.B {
		t.Fatalf("at %d,%d got %v want %v", x, y, got, want)
	}
}

func TestReducedMotionSkipsPageReveal(t *testing.T) {
	for _, desktop := range []bool{false, true} {
		appearance := kit.NewAppearance(false, kit.Neutral)
		appearance.ReduceMotion.Set(!desktop)
		tester := ui.NewTesterWith(func() { kit.KitProvider(appearance, func() {}) }, 240, 120, ui.TesterOptions{ReduceMotion: desktop})
		t.Cleanup(tester.Close)
		appearance.Dark.Set(true)
		tester.Frame()
		checkColor(t, tester, 120, 60, kit.Palette(true, kit.Neutral).Background)
	}
}

func TestScopeTracksLocalThemeOnly(t *testing.T) {
	local := ui.NewSignal(kit.Palette(true, kit.Green).Theme())
	window := kit.NewAppearance(false, kit.Blue)
	tester := ui.NewTesterWith(func() {
		kit.KitProvider(window, func() {
			kit.ThemeScope(local, func() {
				ui.Box().Style(s.Size(60), s.Background(s.Palette.Accent))
			}).Style(s.Width(60), s.Height(60))
			ui.Box().Style(s.Size(60), s.Background(s.Palette.Accent))
		})
	}, 120, 140, ui.TesterOptions{ReduceMotion: true})
	t.Cleanup(tester.Close)
	checkColor(t, tester, 30, 30, kit.Palette(true, kit.Green).Accent)
	local.Set(kit.Palette(false, kit.Amber).Theme())
	tester.Frame()
	checkColor(t, tester, 30, 30, kit.Palette(false, kit.Amber).Accent)
	checkColor(t, tester, 30, 90, kit.Palette(false, kit.Blue).Accent)
}

func BenchmarkPalette(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		kit.Palette(true, kit.Violet)
	}
}

func BenchmarkRetainedButton(b *testing.B) {
	disabled := ui.NewSignal(false)
	tester := ui.NewTesterWith(func() {
		kit.Button("Apply", kit.ButtonOptions{}).Disabled(disabled)
	}, 240, 100, ui.TesterOptions{ReduceMotion: true})
	b.Cleanup(tester.Close)
	b.ReportAllocs()
	for b.Loop() {
		disabled.Set(!disabled.Peek())
		tester.Frame()
	}
}
