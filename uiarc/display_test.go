package uiarc_test

import (
	"math"
	"testing"

	"github.com/Cyenoch/mygoicons/lucide"
	kit "github.com/Cyenoch/mygoui/uiarc"
	style "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestCardRetainsContentAcrossThemeChanges(test *testing.T) {
	compact := kit.Palette(false, kit.Blue).Theme()
	compact.Spacing = 3
	roomy := kit.Palette(true, kit.Blue).Theme()
	roomy.Spacing = 5
	theme := ui.NewSignal(compact)
	status := ui.NewSignal("Draft")
	tester := ui.NewTesterWith(func() {
		kit.ThemeScope(theme, func() {
			kit.Card("Project", kit.CardOptions{
				Description: "Core settings",
				Heading:     kit.Override{Trailing: func() { kit.Badge(status, kit.Override{}) }},
				Footer:      func() { kit.Button("Publish", kit.ButtonOptions{}).OnClick(func() { status.Set("Public") }) },
			}, func() {
				kit.Surface(func() { ui.Text("Inside") }, style.Padding(0))
			})
		})
	}, 420, 320, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)
	before, found := tester.Find("Inside")
	if !found || !tester.HasExactText("Draft") || !tester.HasExactText("Core settings") {
		test.Fatal("missing card content")
	}
	mounted := tester.Stats().Made
	if err := tester.Click("Publish"); err != nil {
		test.Fatal(err)
	}
	theme.Set(roomy)
	tester.Frame()
	after, found := tester.Find("Inside")
	if !found || after.X <= before.X || !tester.HasExactText("Public") || tester.Stats().Made != mounted {
		test.Fatalf("card content failed to follow density and status: %v -> %v", before, after)
	}
}

func TestDisplaySlotsAndAccessibleNames(test *testing.T) {
	tester := ui.NewTesterWith(func() {
		ui.Column().Children(func() {
			kit.Avatar("Ada Lovelace", nil, style.Size(40))
			kit.Separator()
			kit.Kbd(ui.KeyShortcut{Mods: ui.Cmd, Key: ui.KeyK}, kit.Override{})
			kit.Tag("Issue", kit.Override{Content: kit.Slot{Render: func() ui.Element { return ui.Text("#42") }}})
		})
	}, 320, 240, ui.TesterOptions{})
	checkRetained(test, tester)
	avatar, found := tester.AccessByRole(ui.RoleImage, "Ada Lovelace")
	if !found || avatar.Bounds.W != 40 || avatar.Bounds.H != 40 {
		test.Fatalf("unexpected avatar %+v", avatar)
	}
	if _, found := tester.AccessByRole(ui.RoleSeparator, ""); !found {
		test.Fatal("missing native separator")
	}
	if !tester.HasExactText(ui.ShortcutText(ui.Cmd, ui.KeyK)) || !tester.HasExactText("#42") {
		test.Fatal("missing platform shortcut or custom tag")
	}
}

func TestKbdVerticalCenterInButtonRowAndFlatBorder(test *testing.T) {
	for _, subtle := range []bool{false, true} {
		tokens := kit.Palette(true, kit.Violet)
		shortcut := ui.KeyShortcut{Mods: ui.Cmd, Key: ui.KeyK}
		tester := ui.NewTesterWith(func() {
			kit.ThemeScope(tokens.Theme(), func() {
				kit.Button("Find", kit.ButtonOptions{
					Size:    kit.Small,
					Variant: kit.Secondary,
					Override: kit.Override{
						Trailing: func() {
							if subtle {
								kit.KbdSubtle(shortcut, kit.Override{})
							} else {
								kit.Kbd(shortcut, kit.Override{})
							}
						},
					},
				})
			})
		}, 240, 80, ui.TesterOptions{ReduceMotion: true})
		checkRetained(test, tester)

		btn, okBtn := tester.Find("Find")
		kbd, okKbd := tester.Find(shortcut.String())
		if !okBtn || !okKbd {
			test.Fatalf("missing Find button or Kbd: btn=%v kbd=%v", okBtn, okKbd)
		}
		if diff := math.Abs(float64(kbd.Center().Y - btn.Center().Y)); diff > 1.5 {
			test.Fatalf("subtle=%v: Kbd is not vertically centered in Find button: btn=%v kbd=%v (diff=%.2f)", subtle, btn, kbd, diff)
		}
		if kbd.Y <= btn.Y+2 {
			test.Fatalf("subtle=%v: Kbd pinned to top of button: btn=%v kbd=%v", subtle, btn, kbd)
		}
		if !subtle {
			// Verify flat 1px border (bottom border pixel is 1px, not 2px thick skeuomorphic lip).
			checkColor(test, tester, int(kbd.Center().X), int(kbd.Y), tokens.Border)
			checkColor(test, tester, int(kbd.Center().X), int(kbd.Y+kbd.H-2), tokens.SurfaceMuted)
		}
	}
}

func TestBadgeTonesContrastAndNotSolidAccent(test *testing.T) {
	tones := []kit.BadgeTone{
		kit.BadgeNeutral, kit.BadgeInfo, kit.BadgeSuccess, kit.BadgeWarning, kit.BadgeDanger,
		kit.BadgeTeal, kit.BadgeSky, kit.BadgeOrchid, kit.BadgeViolet, kit.BadgeRose, kit.BadgeAmber, kit.BadgeGreen,
	}
	for _, isDark := range []bool{false, true} {
		tokens := kit.Palette(isDark, kit.Violet)
		tester := ui.NewTesterWith(func() {
			kit.ThemeScope(tokens.Theme(), func() {
				ui.Row().Style(style.Wrap(true), style.Gap(6), style.Padding(10)).Children(func() {
					for i, tone := range tones {
						kit.BadgeWith(string(rune('A'+i)), kit.BadgeOptions{
							Tone:    tone,
							Outline: i%2 == 0,
							Pill:    i%3 == 0,
							Dot:     i%2 == 1,
						})
					}
				})
			})
		}, 520, 140, ui.TesterOptions{ReduceMotion: true})
		checkRetained(test, tester)
		first, ok := tester.Find("A")
		if !ok {
			test.Fatal("missing badge A")
		}
		frame := tester.Image()
		bg := frame.RGBAAt(int(first.X)+4, int(first.Y)+4)
		// Neutral badge must NOT be solid Violet Accent.
		if bg.R == tokens.Accent.R && bg.G == tokens.Accent.G && bg.B == tokens.Accent.B {
			test.Fatalf("dark=%v: badge painted with solid Accent %v", isDark, bg)
		}
	}
}

func TestTagCloseAvatarGroupBadgeAnchorStatusDotAndLink(test *testing.T) {
	closed := 0
	count := ui.NewSignal(105)
	appearance := kit.NewAppearance(false, kit.Neutral)
	tester := ui.NewTesterWith(func() {
		kit.KitProvider(appearance, func() {
			ui.Column().Style(style.Padding(12), style.Gap(10)).Children(func() {
				ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
					kit.TagWith("Closable", kit.TagOptions{Tone: kit.BadgeSky, OnClose: func() { closed++ }})
					kit.BadgeAnchor(kit.BadgeAnchorOptions{Count: count, HideZero: true, Max: 99}, func() {
						kit.AvatarWith("Ada Lovelace", kit.AvatarOptions{Size: kit.AvatarLG, Status: kit.AvatarOnline})
					})
					kit.AvatarGroup([]kit.AvatarItem{
						{Name: "Ada Lovelace"},
						{Name: "Maya Lin"},
						{Name: "Alan Turing"},
						{Name: "Grace Hopper"},
					}, kit.AvatarGroupOptions{Max: 2})
				})
				kit.StatusDot(kit.StatusDotOptions{Tone: kit.BadgeSuccess, Label: "Operational", Pulse: true})
				kit.Link("Documentation", "https://example.com", kit.LinkOptions{External: true})
				kit.SurfaceRaised(func() { ui.Text("Raised") }, style.Padding(8))
				kit.SurfaceMuted(func() { ui.Text("Muted") }, style.Padding(8))
			})
		})
	}, 480, 320, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)

	if !tester.HasExactText("99+") || !tester.HasExactText("+2") || !tester.HasExactText("Operational") || !tester.HasExactText("Documentation") {
		test.Fatalf("missing light display components: %v", tester.Texts())
	}
	if err := tester.Click("Remove"); err != nil {
		test.Fatal(err)
	}
	if closed != 1 {
		test.Fatalf("expected tag close click, got %d", closed)
	}
	count.Set(0)
	tester.Frame()
	if tester.HasExactText("99+") || tester.HasExactText("0") {
		test.Fatal("BadgeAnchor did not hide zero count")
	}
	if _, found := tester.AccessByRole(ui.RoleLink, "Documentation"); !found {
		test.Fatal("missing RoleLink on Link")
	}
	if err := tester.Click("Documentation"); err != nil {
		test.Fatal(err)
	}
	if lucide.Check() == nil {
		test.Fatal("unexpected nil icon")
	}
}

func TestExternalLinkStaysTogetherInSpaceBetween(test *testing.T) {
	tester := ui.NewTesterWith(func() {
		ui.Row().BaseStyle(style.Direction(style.Horizontal), style.Width(420), style.Justify(style.SpaceBetween), style.Align(style.Center)).Children(func() {
			ui.Text("Changelog")
			kit.Link("Release notes", "https://example.com", kit.LinkOptions{External: true})
		})
	}, 440, 80, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)

	link, found := tester.AccessByRole(ui.RoleLink, "Release notes")
	if !found {
		test.Fatal("missing RoleLink for Release notes")
	}
	leftRect, ok := tester.Find("Changelog")
	if !ok {
		test.Fatal("missing Changelog text rect")
	}
	trailingSpace := 420 - (link.Bounds.X + link.Bounds.W)
	if leftRect.X > 20 || link.Bounds.W > 180 || link.Bounds.X < 250 || trailingSpace < 10 || trailingSpace > 24 {
		test.Fatalf("external link torn apart in SpaceBetween row: left=%+v link=%+v trailingSpace=%.2f", leftRect, link.Bounds, trailingSpace)
	}
}

func TestReducedMotionStatusDotRests(test *testing.T) {
	tester := ui.NewTesterWith(func() {
		ui.Column().Children(func() {
			kit.StatusDot(kit.StatusDotOptions{Tone: kit.BadgeSuccess, Label: "Operational", Pulse: true})
			kit.StatusDot(kit.StatusDotOptions{Tone: kit.BadgeWarning, Label: "Connecting", Breathe: true})
		})
	}, 240, 100, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)
	tester.Frame()
	if tester.Timers() != 0 || tester.FrameRequested() {
		test.Fatalf("ReduceMotion did not keep StatusDot still: timers=%d frame=%v", tester.Timers(), tester.FrameRequested())
	}
}

func BenchmarkRetainedBadge(bench *testing.B) {
	status := ui.NewSignal("Draft")
	tester := ui.NewTesterWith(func() { kit.Badge(status, kit.Override{}) }, 160, 64, ui.TesterOptions{})
	bench.Cleanup(tester.Close)
	bench.ReportAllocs()
	for bench.Loop() {
		if status.Peek() == "Draft" {
			status.Set("Ready")
		} else {
			status.Set("Draft")
		}
		tester.Frame()
	}
}

func TestSeparatorFollowsRowDirection(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Row().Style(style.Height(40)).Children(func() { kit.Separator() })
	}, 160, 80)
	checkRetained(t, tt)
	node, ok := tt.AccessByRole(ui.RoleSeparator, "")
	if !ok || !node.Vertical || node.Horizontal {
		t.Fatalf("vertical separator: %+v", node)
	}
}
