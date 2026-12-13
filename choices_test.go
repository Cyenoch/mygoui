package mygoui_test

import (
	"testing"

	kit "github.com/Cyenoch/mygoui"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestCheckControls(t *testing.T) {
	checked, enabled := ui.NewSignal(false), ui.NewSignal(true)
	all := ui.NewSignal(ui.CheckMixed)
	tester := ui.NewTesterWith(func() {
		ui.Column().Children(func() {
			kit.Checkbox(checked, "Archive", kit.CheckOptions{})
			kit.CheckboxState(all, "Everything", kit.CheckOptions{})
			kit.Switch(enabled, "Alerts", kit.CheckOptions{
				Indicator: kit.Slot{Render: func() ui.Element { return ui.Text("Custom") }},
			})
		})
	}, 320, 200, ui.TesterOptions{})
	checkRetained(t, tester)
	if item, found := tester.AccessByRole(ui.RoleCheckBox, "Everything"); !found || !item.Mixed {
		t.Fatal("partial selection not announced")
	}
	if err := tester.Click("Everything"); err != nil {
		t.Fatal(err)
	}
	if all.Peek() != ui.CheckOn {
		t.Fatal("mixed checkbox did not select all")
	}
	if err := tester.Focus("Archive"); err != nil {
		t.Fatal(err)
	}
	tester.Key(0, ui.KeySpace)
	if !checked.Peek() {
		t.Fatal("space did not toggle checkbox")
	}
	if err := tester.Click("Custom"); err != nil {
		t.Fatal(err)
	}
	if item, found := tester.AccessByRole(ui.RoleSwitch, "Alerts"); !found || item.Checked || enabled.Peek() {
		t.Fatal("replacement indicator lost switch behavior")
	}
}

func TestSwitchThumbFollowsSignal(t *testing.T) {
	on := ui.NewSignal(false)
	tester := ui.NewTesterWith(func() {
		kit.Switch(on, "Sync", kit.CheckOptions{})
	}, 200, 80, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	before := tester.Image()
	on.Set(true)
	tester.Frame()
	after := tester.Image()
	if string(before.Pix) == string(after.Pix) {
		t.Fatal("switch did not repaint on external change")
	}
}

func TestExclusiveChoiceNavigation(t *testing.T) {
	for _, group := range []struct {
		name  string
		build func(*ui.Signal[int], kit.Choices) ui.Element
		role  ui.AccessRole
	}{
		{"tabs", kit.Tabs, ui.RoleTab},
		{"segments", kit.SegmentedControl, ui.RoleRadio},
		{"radio", kit.RadioGroup, ui.RoleRadio},
		{"cards", kit.RadioCards, ui.RoleRadio},
	} {
		t.Run(group.name, func(t *testing.T) {
			selected := ui.NewSignal(0)
			unavailable := ui.NewSignal(true)
			tester := ui.NewTesterWith(func() {
				group.build(selected, kit.Choices{Label: "Schedule", Items: []kit.Choice{
					{Label: "Day"}, {Label: "Week", Disabled: unavailable.Get},
					{Label: "Month", Override: kit.Override{Content: kit.Slot{Render: func() ui.Element { return ui.Text("30 days") }}}},
				}})
			}, 420, 300, ui.TesterOptions{})
			checkRetained(t, tester)
			if err := tester.Focus("Day"); err != nil {
				t.Fatal(err)
			}
			tester.Key(0, ui.KeyRight)
			item, found := tester.AccessByRole(group.role, "Month")
			chosen := item.Checked
			if group.role == ui.RoleTab {
				chosen = item.Selected
			}
			if !found || !chosen || !item.Focused || selected.Peek() != 2 || !tester.HasExactText("30 days") {
				t.Fatalf("selection after skipping disabled item: %d, accessibility: %+v", selected.Peek(), item)
			}
			unavailable.Set(false)
			tester.Frame()
			tester.Key(0, ui.KeyLeft)
			if selected.Peek() != 1 {
				t.Fatal("enabled choice not reachable")
			}
		})
	}
}

func TestIndependentToggles(t *testing.T) {
	for _, group := range []struct {
		name  string
		build func(string, []kit.ToggleItem, ...s.Attr) ui.Element
	}{{"chips", kit.ChipGroup}, {"toggles", kit.ToggleGroup}} {
		t.Run(group.name, func(t *testing.T) {
			first, second := ui.NewSignal(true), ui.NewSignal(false)
			tester := ui.NewTesterWith(func() {
				group.build("Filters", []kit.ToggleItem{
					{Choice: kit.Choice{Label: "Open"}, On: first},
					{Choice: kit.Choice{Label: "Mine"}, On: second},
				})
			}, 320, 100, ui.TesterOptions{})
			checkRetained(t, tester)
			if err := tester.Focus("Open"); err != nil {
				t.Fatal(err)
			}
			tester.Key(0, ui.KeyRight)
			if !tester.Focused("Mine") || second.Peek() {
				t.Fatal("arrow should move focus only")
			}
			tester.Key(0, ui.KeySpace)
			item, found := tester.AccessByRole(ui.RoleToggleButton, "Mine")
			if !found || !item.Checked || !first.Peek() || !second.Peek() {
				t.Fatal("independent selection lost")
			}
		})
	}
}

func BenchmarkRetainedSegments(b *testing.B) {
	selected := ui.NewSignal(0)
	tester := ui.NewTesterWith(func() {
		kit.SegmentedControl(selected, kit.Choices{Label: "Range", Items: []kit.Choice{{Label: "Day"}, {Label: "Week"}, {Label: "Month"}}})
	}, 320, 100, ui.TesterOptions{ReduceMotion: true})
	b.Cleanup(tester.Close)
	b.ReportAllocs()
	for b.Loop() {
		selected.Set((selected.Peek() + 1) % 3)
		tester.Frame()
	}
}
