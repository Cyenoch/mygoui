package mygoui_test

import (
	"testing"

	kit "github.com/Cyenoch/mygoui"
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
				Heading: kit.Override{Trailing: func() { kit.Badge(status, kit.Override{}) }},
				Footer:  func() { kit.Button("Publish", kit.ButtonOptions{}).OnClick(func() { status.Set("Public") }) },
			}, func() {
				kit.Surface(func() { ui.Text("Inside") }, style.Padding(0))
			})
		})
	}, 420, 300, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)
	before, found := tester.Find("Inside")
	if !found || !tester.HasExactText("Draft") {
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
