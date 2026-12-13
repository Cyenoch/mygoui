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

func TestBaseTokensInitializeAllSemanticColors(t *testing.T) {
	for _, isDark := range []bool{false, true} {
		base := kit.BaseTokens(isDark)
		if base.Dark != isDark {
			t.Fatalf("isDark=%v: got Dark=%v", isDark, base.Dark)
		}
		nonAccent := []struct {
			name  string
			color s.Color
		}{
			{"Background", base.Background},
			{"Surface", base.Surface},
			{"SurfaceRaised", base.SurfaceRaised},
			{"SurfaceMuted", base.SurfaceMuted},
			{"BorderSubtle", base.BorderSubtle},
			{"Border", base.Border},
			{"BorderStrong", base.BorderStrong},
			{"Foreground", base.Foreground},
			{"TextSecondary", base.TextSecondary},
			{"TextMuted", base.TextMuted},
			{"Success", base.Success},
			{"Warning", base.Warning},
			{"Danger", base.Danger},
			{"Info", base.Info},
			{"Tones.Teal", base.Tones.Teal},
			{"Tones.Sky", base.Tones.Sky},
			{"Tones.Orchid", base.Tones.Orchid},
			{"Tones.Violet", base.Tones.Violet},
			{"Tones.Rose", base.Tones.Rose},
			{"Tones.Amber", base.Tones.Amber},
			{"Tones.Green", base.Tones.Green},
			{"Resting.Color", base.Resting.Color},
			{"Raised.Color", base.Raised.Color},
			{"Floating.Color", base.Floating.Color},
		}
		for _, field := range nonAccent {
			if field.color.A == 0 {
				t.Errorf("isDark=%v: %s has zero alpha (%v)", isDark, field.name, field.color)
			}
		}
		if base.Success != base.Tones.Green || base.Warning != base.Tones.Amber ||
			base.Danger != base.Tones.Rose || base.Info != base.Tones.Sky {
			t.Errorf("isDark=%v: semantic tokens (%v, %v, %v, %v) do not match Tones (%v, %v, %v, %v)",
				isDark, base.Success, base.Warning, base.Danger, base.Info,
				base.Tones.Green, base.Tones.Amber, base.Tones.Rose, base.Tones.Sky)
		}
		for accent := kit.Neutral; accent <= kit.Rose; accent++ {
			palette := kit.Palette(isDark, accent)
			for _, field := range []struct {
				name  string
				color s.Color
			}{
				{"Accent", palette.Accent},
				{"AccentStrong", palette.AccentStrong},
				{"AccentSubtle", palette.AccentSubtle},
				{"AccentForeground", palette.AccentForeground},
			} {
				if field.color.A == 0 {
					t.Errorf("isDark=%v accent=%v: %s has zero alpha (%v)", isDark, accent, field.name, field.color)
				}
			}
			if palette.Success != base.Tones.Green || palette.Warning != base.Tones.Amber ||
				palette.Danger != base.Tones.Rose || palette.Info != base.Tones.Sky {
				t.Errorf("isDark=%v accent=%v: palette semantic tokens mismatch Tones", isDark, accent)
			}
		}
	}
}

func TestUnknownAccentName(t *testing.T) {
	if got := kit.Accent(255).String(); got != "Accent(255)" {
		t.Fatalf("unexpected accent name %q", got)
	}
}

func TestCustomLightInkKeepsContrastOnPress(t *testing.T) {
	palette := kit.Palette(false, kit.Blue)
	palette.AccentForeground = s.Hex("#fefefe")
	theme := palette.Theme()
	if luminance(theme.AccentHover) > luminance(theme.Accent) || luminance(theme.AccentPressed) > luminance(theme.Accent) {
		t.Fatal("interaction makes the light label harder to read")
	}
}

func checkRetained(t *testing.T, tester *ui.Tester) {
	t.Helper()
	t.Cleanup(tester.Close)
	t.Cleanup(func() {
		for name, diagnostics := range map[string][]string{
			"Untracked": tester.Untracked(), "OwnedWrites": tester.OwnedWrites(),
			"StaticEffects": tester.StaticEffects(), "DisposedMemos": tester.DisposedMemos(),
		} {
			if len(diagnostics) != 0 {
				t.Errorf("%s: %v", name, diagnostics)
			}
		}
		for _, remake := range tester.Remakes() {
			if remake.Remade() {
				t.Errorf("unexpected dynamic remake: %v", remake)
			}
		}
	})
}

func TestIconOnlyButtonCentersItsSlot(t *testing.T) {
	tester := ui.NewTesterWith(func() {
		kit.Button("", kit.ButtonOptions{Override: kit.Override{
			Leading: func() { ui.Box().Label("icon").Style(s.Size(16)) },
		}}).Label("Archive").Style(s.Width(80))
	}, 160, 100, ui.TesterOptions{})
	checkRetained(t, tester)
	button, found := tester.Find("Archive")
	icon, visible := tester.Find("icon")
	if !found || !visible || button.Center().X != icon.Center().X {
		t.Fatalf("icon %v off center in button %v", icon, button)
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
	checkRetained(t, tester)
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
	checkRetained(t, tester)
	before := tester.Stats().Made
	for reveal := kit.Crossfade; reveal <= kit.Rise; reveal++ {
		appearance.Reveal.Set(reveal)
		if err := tester.Click("Dark mode"); err != nil {
			t.Fatal(err)
		}
		tester.Frame()
		background := kit.Palette(appearance.Dark.Peek(), kit.Blue).Background
		pixel := tester.Image().RGBAAt(312, 88)
		if pixel.R == background.R || pixel.R == kit.Palette(!appearance.Dark.Peek(), kit.Blue).Background.R {
			t.Errorf("reveal %d: expected blended background, got %v", reveal, pixel)
		}
		tester.Advance(time.Second)
		if toggle, found := tester.AccessByRole(ui.RoleToggleButton, "Dark mode"); !found || toggle.Checked != appearance.Dark.Peek() {
			t.Fatal("missing accessible toggle or incorrect checked state")
		}
		if tester.Stats().Made != before {
			t.Fatal("appearance change remounted view")
		}
		checkColor(t, tester, 312, 88, background)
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

func TestThemeSubscriptionsIgnoreMotionButFollowTextScale(t *testing.T) {
	appearance := kit.NewAppearance(false, kit.Blue)
	var theme *ui.Theme
	tester := ui.NewTesterWith(func() {
		kit.KitProvider(appearance, func() {
			window := ui.Current()
			ui.Effect(func() { theme = window.Theme() })
		})
	}, 240, 120, ui.TesterOptions{})
	checkRetained(t, tester)
	original := theme
	appearance.ReduceMotion.Set(true)
	tester.Frame()
	if theme != original {
		t.Error("motion change invalidated theme subscribers")
	}
	tester.SetPreferences(ui.Preferences{TextScale: 1.5})
	if theme.FontSize != original.FontSize*1.5 {
		t.Errorf("font size %v did not follow text scale", theme.FontSize)
	}
}

func TestReducedMotionSkipsPageReveal(t *testing.T) {
	for _, desktop := range []bool{false, true} {
		appearance := kit.NewAppearance(false, kit.Neutral)
		appearance.ReduceMotion.Set(!desktop)
		tester := ui.NewTesterWith(func() { kit.KitProvider(appearance, func() {}) }, 240, 120, ui.TesterOptions{ReduceMotion: desktop})
		checkRetained(t, tester)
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
	checkRetained(t, tester)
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
