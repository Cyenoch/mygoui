package uiarc_test

import (
	"math"
	"testing"
	"time"

	kit "github.com/Cyenoch/mygoui/uiarc"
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
					for _, ink := range []s.Color{palette.Foreground, palette.TextSecondary, palette.Danger, palette.Success, palette.Warning, palette.Info} {
						check(ink, surface)
					}
					foreground, background := luminance(palette.TextMuted), luminance(surface)
					if ratio := (max(foreground, background) + .05) / (min(foreground, background) + .05); ratio < 3.5 {
						t.Errorf("dark=%v accent=%v TextMuted contrast %.2f for %v on %v", dark, accent, ratio, palette.TextMuted, surface)
					}
				}
			}
			// Control glyph on Control.On stays legible across every accent (uiarc uses white on mid-tones >= 2.5:1, dark ink on Amber).
			fgLum, bgLum := luminance(palette.Control.Glyph), luminance(palette.Control.On)
			if ratio := (max(fgLum, bgLum) + .05) / (min(fgLum, bgLum) + .05); ratio < 2.5 {
				t.Errorf("dark=%v accent=%v Control.Glyph contrast %.2f for %v on %v", dark, accent, ratio, palette.Control.Glyph, palette.Control.On)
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
			ui.Box().Label("Swatch").Style(s.Size(24), s.Background(s.Palette.Accent))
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
	checkColor(t, tester, int(button.X)+12, int(button.Center().Y), kit.Palette(false, kit.Rose).Foreground)
	swatch, _ := tester.Find("Swatch")
	checkColor(t, tester, int(swatch.Center().X), int(swatch.Center().Y), kit.Palette(false, kit.Rose).Accent)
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

func TestControlTokensMatchUiarc(t *testing.T) {
	for _, isDark := range []bool{false, true} {
		for accent := kit.Neutral; accent <= kit.Rose; accent++ {
			p := kit.Palette(isDark, accent)
			for _, field := range []struct {
				name string
				c    s.Color
			}{
				{"Control.On", p.Control.On},
				{"Control.Glyph", p.Control.Glyph},
				{"Control.Track", p.Control.Track},
				{"Control.TrackHover", p.Control.TrackHover},
				{"Control.Thumb", p.Control.Thumb},
				{"Control.ThumbOn", p.Control.ThumbOn},
				{"Control.Fill", p.Control.Fill},
				{"Control.OnSubtle", p.Control.OnSubtle},
				{"AccentBorder", p.AccentBorder},
				{"SurfaceHover", p.SurfaceHover},
			} {
				if field.c.A == 0 {
					t.Errorf("dark=%v accent=%v: %s has zero alpha", isDark, accent, field.name)
				}
			}
			for i, sh := range p.Control.ThumbShadow {
				if sh.Color.A == 0 {
					t.Errorf("dark=%v accent=%v: Control.ThumbShadow[%d] has zero alpha", isDark, accent, i)
				}
			}
			if p.Control.Track == p.Control.TrackHover {
				t.Errorf("dark=%v: Control.Track == Control.TrackHover", isDark)
			}
		}
	}

	lightNeutral := kit.Palette(false, kit.Neutral)
	if lightNeutral.Control.Thumb != s.Hex("#ffffff") || lightNeutral.Control.ThumbOn != s.Hex("#ffffff") || lightNeutral.Control.Glyph != s.Hex("#ffffff") {
		t.Fatalf("light neutral thumbs/glyph must be white, got %+v", lightNeutral.Control)
	}

	darkNeutral := kit.Palette(true, kit.Neutral)
	if luminance(darkNeutral.Control.On) <= luminance(darkNeutral.Control.ThumbOn) {
		t.Fatalf("dark neutral must invert: bright Control.On (%v) with dark Control.ThumbOn (%v)", darkNeutral.Control.On, darkNeutral.Control.ThumbOn)
	}
	if darkNeutral.Control.Fill == darkNeutral.Control.On {
		t.Fatalf("dark neutral Control.Fill (%v) must stay mid-grey distinct from Control.On (%v)", darkNeutral.Control.Fill, darkNeutral.Control.On)
	}
	if luminance(darkNeutral.Control.Thumb) <= 0.85 {
		t.Fatalf("dark neutral off Control.Thumb must stay near-white, got %v", darkNeutral.Control.Thumb)
	}

	darkViolet := kit.Palette(true, kit.Violet)
	if darkViolet.Control.On != s.Hex("#8a66ff") || darkViolet.Control.Glyph != s.Hex("#ffffff") || darkViolet.Control.ThumbOn != s.Hex("#ffffff") {
		t.Fatalf("dark violet controls mismatch uiarc: got %+v", darkViolet.Control)
	}

	lightAmber := kit.Palette(false, kit.Amber)
	darkAmber := kit.Palette(true, kit.Amber)
	if lightAmber.Control.Glyph != s.Hex("#2a1c03") || darkAmber.Control.Glyph != s.Hex("#241803") {
		t.Fatalf("amber Control.Glyph must stay dark ink, got light=%v dark=%v", lightAmber.Control.Glyph, darkAmber.Control.Glyph)
	}
}

func TestSurfaceAndBorderTiers(t *testing.T) {
	light := kit.Palette(false, kit.Neutral)
	if light.Background != light.Surface || light.Surface != light.SurfaceRaised {
		t.Fatalf("light Background/Surface/SurfaceRaised must match pure white, got %v/%v/%v", light.Background, light.Surface, light.SurfaceRaised)
	}
	if light.SurfaceMuted == light.Surface || luminance(light.SurfaceMuted) >= luminance(light.Surface) {
		t.Fatalf("light SurfaceMuted (%v) must be darker than Surface (%v)", light.SurfaceMuted, light.Surface)
	}
	if !(luminance(light.BorderSubtle) > luminance(light.Border) && luminance(light.Border) > luminance(light.BorderStrong)) {
		t.Fatalf("light borders must descend: subtle=%v border=%v strong=%v", light.BorderSubtle, light.Border, light.BorderStrong)
	}
	if light.TextMuted != kit.NeutralScale()[7] {
		t.Fatalf("light TextMuted %v != NeutralScale()[7] %v", light.TextMuted, kit.NeutralScale()[7])
	}

	dark := kit.Palette(true, kit.Neutral)
	if !(luminance(dark.Background) < luminance(dark.Surface) && luminance(dark.Surface) < luminance(dark.SurfaceRaised) && luminance(dark.SurfaceRaised) < luminance(dark.SurfaceMuted)) {
		t.Fatalf("dark 4-tier surfaces must ascend strictly: bg=%v surf=%v raised=%v muted=%v", dark.Background, dark.Surface, dark.SurfaceRaised, dark.SurfaceMuted)
	}
	if !(luminance(dark.BorderSubtle) < luminance(dark.Border) && luminance(dark.Border) < luminance(dark.BorderStrong)) {
		t.Fatalf("dark borders must ascend: subtle=%v border=%v strong=%v", dark.BorderSubtle, dark.Border, dark.BorderStrong)
	}
	if dark.TextMuted != s.Oklch(.64, 0, 0) {
		t.Fatalf("dark TextMuted %v != oklch(64%% 0 0)", dark.TextMuted)
	}
}

func TestThemeFocusAndRadiusAndMotion(t *testing.T) {
	for _, isDark := range []bool{false, true} {
		for accent := kit.Neutral; accent <= kit.Rose; accent++ {
			palette := kit.Palette(isDark, accent)
			theme := palette.Theme()
			if theme.Focus == palette.AccentStrong {
				t.Fatalf("dark=%v accent=%v: theme.Focus must not equal AccentStrong (%v)", isDark, accent, palette.AccentStrong)
			}
			if accent != kit.Neutral && theme.Focus == palette.Accent {
				t.Fatalf("dark=%v accent=%v: theme.Focus must not equal colored Accent (%v)", isDark, accent, palette.Accent)
			}
			if theme.Focus.R != theme.Focus.G || theme.Focus.G != theme.Focus.B || theme.Focus.A != 255 {
				t.Fatalf("dark=%v accent=%v: theme.Focus must be opaque neutral gray, got %v", isDark, accent, theme.Focus)
			}
			if theme.Radius != 6 {
				t.Fatalf("dark=%v accent=%v: theme.Radius = %v, want 6", isDark, accent, theme.Radius)
			}
			if theme.FontSize != 14 || theme.Spacing != 4 {
				t.Fatalf("dark=%v accent=%v: FontSize=%v Spacing=%v, want 14/4", isDark, accent, theme.FontSize, theme.Spacing)
			}
		}
	}

	m := kit.MotionTokens()
	if m.Spring.Responsive.Spring.Stiffness != 520 || m.Spring.Responsive.Spring.Damping != 44 {
		t.Fatalf("Responsive spring = %+v, want stiffness 520 damping 44", m.Spring.Responsive.Spring)
	}
	if m.Spring.Gentle.Spring.Stiffness != 340 || m.Spring.Gentle.Spring.Damping != 34 {
		t.Fatalf("Gentle spring = %+v, want stiffness 340 damping 34", m.Spring.Gentle.Spring)
	}
	if m.Blur != (kit.Blurs{Subtle: 2, Soft: 4, Text: 8}) {
		t.Fatalf("Blur = %+v, want {2, 4, 8}", m.Blur)
	}
}

func TestNestedThemeScopeDynamicTokens(t *testing.T) {
	window := kit.NewAppearance(false, kit.Blue)
	outer := ui.NewSignal(kit.Palette(true, kit.Violet).Theme())
	inner := ui.NewSignal(kit.Palette(false, kit.Neutral).Theme())
	showDeferred := ui.NewSignal(false)

	tester := ui.NewTesterWith(func() {
		kit.KitProvider(window, func() {
			wt := kit.CurrentTokens()
			ui.Box().Style(s.Size(40), s.Background(func() s.Color { return wt().Control.On }))
			kit.ThemeScope(outer, func() {
				ot := kit.CurrentTokens()
				ui.Box().Style(s.Size(40), s.Background(func() s.Color { return ot().SurfaceRaised }))
				ui.Box().Style(s.Size(40), s.Background(func() s.Color { return ot().Control.On }))
				ui.Box().Style(s.Size(40)).Draw(func(p *ui.Painter, r ui.Rect) {
					p.Fill(r, kit.TokensOf(p.Theme()).Control.Glyph, 0)
				})
				kit.ThemeScope(inner, func() {
					it := kit.CurrentTokens()
					ui.Box().Style(s.Size(40), s.Background(func() s.Color { return it().Control.On }))
					ui.Show(showDeferred.Get, func() {
						dt := kit.CurrentTokens()
						ui.Box().Style(s.Size(40), s.Background(func() s.Color { return dt().Control.On }))
					})
				}).Style(s.Width(40), s.Height(80))
			}).Style(s.Width(40), s.Height(200))
		})
	}, 120, 260, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)

	// Initial state: window=Light+Blue, outer=Dark+Violet, inner=Light+Neutral.
	checkColor(t, tester, 20, 20, kit.Palette(false, kit.Blue).Control.On)
	checkColor(t, tester, 20, 60, kit.Palette(true, kit.Violet).SurfaceRaised)
	checkColor(t, tester, 20, 100, kit.Palette(true, kit.Violet).Control.On)
	checkColor(t, tester, 20, 140, kit.Palette(true, kit.Violet).Control.Glyph)
	checkColor(t, tester, 20, 180, kit.Palette(false, kit.Neutral).Control.On)

	// Mutate outer -> Dark+Amber, inner -> Dark+Violet, and reveal deferred child.
	outer.Set(kit.Palette(true, kit.Amber).Theme())
	inner.Set(kit.Palette(true, kit.Violet).Theme())
	showDeferred.Set(true)
	tester.Frame()

	checkColor(t, tester, 20, 20, kit.Palette(false, kit.Blue).Control.On)
	checkColor(t, tester, 20, 60, kit.Palette(true, kit.Amber).SurfaceRaised)
	checkColor(t, tester, 20, 100, kit.Palette(true, kit.Amber).Control.On)
	checkColor(t, tester, 20, 140, kit.Palette(true, kit.Amber).Control.Glyph)
	checkColor(t, tester, 20, 180, kit.Palette(true, kit.Violet).Control.On)
	checkColor(t, tester, 20, 220, kit.Palette(true, kit.Violet).Control.On)

	// Second mutation after showDeferred is open must stay bound to inner, never falling back to window.
	inner.Set(kit.Palette(true, kit.Amber).Theme())
	tester.Frame()
	checkColor(t, tester, 20, 180, kit.Palette(true, kit.Amber).Control.On)
	checkColor(t, tester, 20, 220, kit.Palette(true, kit.Amber).Control.On)
}

func TestStaticThemeScopeDeferredIgnoresWindowThemeChange(t *testing.T) {
	window := kit.NewAppearance(false, kit.Blue)
	show := ui.NewSignal(false)

	tester := ui.NewTesterWith(func() {
		kit.KitProvider(window, func() {
			kit.ThemeScope(kit.Palette(true, kit.Green).Theme(), func() {
				ui.Show(show.Get, func() {
					dt := kit.CurrentTokens()
					ui.Box().Style(s.Size(40), s.Background(func() s.Color { return dt().Control.On }))
				})
			}).Style(s.Width(40), s.Height(40))
		})
	}, 120, 100, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)

	show.Set(true)
	tester.Frame()
	checkColor(t, tester, 20, 20, kit.Palette(true, kit.Green).Control.On)

	window.Dark.Set(true)
	window.Accent.Set(kit.Rose)
	tester.Frame()
	checkColor(t, tester, 20, 20, kit.Palette(true, kit.Green).Control.On)
}

func TestFuncThemeScopeDeferredFollowsUpdates(t *testing.T) {
	source := ui.NewSignal(kit.Palette(false, kit.Blue).Theme())
	show := ui.NewSignal(false)

	tester := ui.NewTesterWith(func() {
		kit.ThemeScope(func() *ui.Theme { return source.Get() }, func() {
			ui.Show(show.Get, func() {
				dt := kit.CurrentTokens()
				ui.Box().Style(s.Size(40), s.Background(func() s.Color { return dt().Control.On }))
			})
		}).Style(s.Width(40), s.Height(40))
	}, 120, 100, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)

	show.Set(true)
	tester.Frame()
	checkColor(t, tester, 20, 20, kit.Palette(false, kit.Blue).Control.On)

	source.Set(kit.Palette(true, kit.Rose).Theme())
	tester.Frame()
	checkColor(t, tester, 20, 20, kit.Palette(true, kit.Rose).Control.On)
}

func TestThemeScopeNilFallbackWithoutKitProvider(t *testing.T) {
	local := ui.NewSignal(kit.Palette(true, kit.Violet).Theme())

	tester := ui.NewTesterWith(func() {
		ui.Current().SetTheme(kit.Palette(false, kit.Blue).Theme())
		kit.ThemeScope(local, func() {
			tokens := kit.CurrentTokens()
			ui.Box().Style(s.Size(40), s.Background(func() s.Color { return tokens().Control.On }))
		}).Style(s.Width(40), s.Height(40))
	}, 120, 100, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)

	checkColor(t, tester, 20, 20, kit.Palette(true, kit.Violet).Control.On)
	local.Set(nil)
	tester.Frame()
	checkColor(t, tester, 20, 20, kit.Palette(false, kit.Blue).Control.On)
}

func TestSiblingThemeScopesSharingPointerIsolateUpdatesAndCleanup(t *testing.T) {
	shared := kit.Palette(true, kit.Violet).Theme()
	sigA := ui.NewSignal(shared)
	sigB := ui.NewSignal(shared)
	showA := ui.NewSignal(true)
	revealA := ui.NewSignal(true)
	revealB := ui.NewSignal(false)

	tester := ui.NewTesterWith(func() {
		ui.Current().SetTheme(kit.Palette(false, kit.Amber).Theme())
		ui.Column().Children(func() {
			ui.Show(showA.Get, func() {
				kit.ThemeScope(sigA, func() {
					ui.Show(revealA.Get, func() {
						ta := kit.CurrentTokens()
						ui.Box().Style(s.Size(40), s.Background(func() s.Color { return ta().Control.On }))
					})
				}).Style(s.Width(40), s.Height(40))
			})
			kit.ThemeScope(sigB, func() {
				ui.Show(revealB.Get, func() {
					tb := kit.CurrentTokens()
					ui.Box().Style(s.Size(40), s.Background(func() s.Color { return tb().Control.On }))
				})
			}).Style(s.Width(40), s.Height(40))
		})
	}, 120, 120, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)

	checkColor(t, tester, 20, 20, kit.Palette(true, kit.Violet).Control.On)

	// Updating sigB must not alter sigA's deferred child.
	sigB.Set(kit.Palette(false, kit.Blue).Theme())
	tester.Frame()
	checkColor(t, tester, 20, 20, kit.Palette(true, kit.Violet).Control.On)

	// Reset sigB back to shared, unmount A, then reveal B's deferred child:
	// unmounting A must not delete B's byRef mapping.
	sigB.Set(shared)
	tester.Frame()
	showA.Set(false)
	tester.Frame()
	revealB.Set(true)
	tester.Frame()
	// Now B is at top (y=20) since A unmounted.
	checkColor(t, tester, 20, 20, kit.Palette(true, kit.Violet).Control.On)

	sigB.Set(kit.Palette(true, kit.Green).Theme())
	tester.Frame()
	checkColor(t, tester, 20, 20, kit.Palette(true, kit.Green).Control.On)
}

func TestTokensOfPreservesCustomThemeSurfaceRoles(t *testing.T) {
	// Built-in 8 palettes must remain 100% identical when round-tripped through TokensOf(p.Theme()).
	for _, isDark := range []bool{false, true} {
		for accent := kit.Neutral; accent <= kit.Rose; accent++ {
			want := kit.Palette(isDark, accent)
			got := kit.TokensOf(want.Theme())
			if got.Background != want.Background || got.Surface != want.Surface ||
				got.SurfaceRaised != want.SurfaceRaised || got.SurfaceMuted != want.SurfaceMuted ||
				got.SurfaceHover != want.SurfaceHover || got.BorderSubtle != want.BorderSubtle ||
				got.Border != want.Border || got.BorderStrong != want.BorderStrong ||
				got.Foreground != want.Foreground || got.TextSecondary != want.TextSecondary ||
				got.TextMuted != want.TextMuted {
				t.Fatalf("built-in palette mismatch for dark=%v accent=%v: got=%+v want=%+v", isDark, accent, got, want)
			}
		}
	}

	// Catppuccin-style Dark (Mocha) and Light (Latte) custom themes must derive neutral roles
	// from their own surface/text/border ramps rather than falling back to Neutral gray.
	mocha := &ui.Theme{
		Dark:         true,
		Background:   s.Hex("#1e1e2e"),
		Surface:      s.Hex("#313244"),
		SurfaceHover: s.Hex("#45475a"),
		Border:       s.Hex("#585b70"),
		Text:         s.Hex("#cdd6f4"),
		TextMuted:    s.Hex("#a6adc8"),
		Accent:       s.Hex("#cba6f7"),
	}
	mochaTokens := kit.TokensOf(mocha)
	neutralDark := kit.Palette(true, kit.Neutral)
	if mochaTokens.SurfaceRaised == neutralDark.SurfaceRaised ||
		mochaTokens.SurfaceMuted == neutralDark.SurfaceMuted ||
		mochaTokens.SurfaceHover == neutralDark.SurfaceHover ||
		mochaTokens.BorderSubtle == neutralDark.BorderSubtle ||
		mochaTokens.BorderStrong == neutralDark.BorderStrong ||
		mochaTokens.TextSecondary == neutralDark.TextSecondary ||
		mochaTokens.TextMuted == neutralDark.TextMuted {
		t.Fatalf("Catppuccin Mocha tokens fell back to Neutral grays: %+v", mochaTokens)
	}
	if mochaTokens.SurfaceMuted != s.Hex("#45475a") {
		t.Fatalf("expected custom SurfaceHover to inform SurfaceMuted, got %v", mochaTokens.SurfaceMuted)
	}

	latte := &ui.Theme{
		Dark:       false,
		Background: s.Hex("#eff1f5"),
		Surface:    s.Hex("#e6e9ef"),
		Border:     s.Hex("#ccd0da"),
		Text:       s.Hex("#4c4f69"),
		Accent:     s.Hex("#8839ef"),
	}
	latteTokens := kit.TokensOf(latte)
	neutralLight := kit.Palette(false, kit.Neutral)
	if latteTokens.SurfaceRaised == neutralLight.SurfaceRaised ||
		latteTokens.SurfaceMuted == neutralLight.SurfaceMuted ||
		latteTokens.SurfaceHover == neutralLight.SurfaceHover ||
		latteTokens.BorderSubtle == neutralLight.BorderSubtle ||
		latteTokens.BorderStrong == neutralLight.BorderStrong ||
		latteTokens.TextSecondary == neutralLight.TextSecondary ||
		latteTokens.TextMuted == neutralLight.TextMuted {
		t.Fatalf("Catppuccin Latte tokens fell back to Neutral grays: %+v", latteTokens)
	}
}
