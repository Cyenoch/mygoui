package mygoui_test

import (
	"testing"
	"time"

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

func TestIndicatorOverridesRespectCheckedState(t *testing.T) {
	on := ui.NewSignal(false)
	selected := ui.NewSignal(0)
	theme := kit.Palette(false, kit.Blue).Theme()
	rest, custom := s.Hex("#faf0da"), s.Hex("#7538c0")
	slot := kit.Slot{Style: []s.Attr{s.Background(rest), s.BorderColor(rest)}}
	tester := ui.NewTesterWith(func() {
		kit.ThemeScope(theme, func() {
			kit.Checkbox(on, "Archive", kit.CheckOptions{Indicator: slot})
			kit.Switch(on, "Sync", kit.CheckOptions{Indicator: slot})
			kit.RadioGroup(selected, kit.Choices{Label: "Mode", Items: []kit.Choice{
				{Label: "All"}, {Label: "Recent", RadioIndicator: slot},
			}})
			kit.Checkbox(on, "Pinned", kit.CheckOptions{Indicator: kit.Slot{Style: []s.Attr{
				s.Background(rest), s.Checked(s.Background(custom)),
			}}})
		})
	}, 240, 200, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	assertMarks := func(standard, pinned s.Color) {
		t.Helper()
		frame := tester.Image()
		for _, label := range []string{"Archive", "Sync", "Recent", "Pinned"} {
			row, found := tester.Find(label)
			if !found {
				t.Fatalf("missing %s", label)
			}
			want := standard
			offset := 2
			if label == "Pinned" {
				want = pinned
			}
			if label == "Sync" && !on.Peek() {
				offset = 30
			}
			pixel := frame.RGBAAt(int(row.X)+offset, int(row.Center().Y))
			if pixel.R != want.R || pixel.G != want.G || pixel.B != want.B {
				t.Errorf("%s: got %v, want %v", label, pixel, want)
			}
		}
	}
	assertMarks(rest, rest)
	on.Set(true)
	selected.Set(1)
	tester.Advance(time.Second)
	assertMarks(theme.Accent, custom)
}

func TestChoiceRowsKeepWidthUnderPressure(t *testing.T) {
	tester := ui.NewTesterWith(func() {
		ui.Row().Style(s.Width(s.Fill)).Children(func() {
			kit.Checkbox(ui.NewSignal(false), "Archive", kit.CheckOptions{}).Style(s.Width(100))
			kit.SegmentedControl(ui.NewSignal(0), kit.Choices{Label: "Time", Items: []kit.Choice{{Label: "Day"}}}).Style(s.Width(100))
		})
	}, 140, 100, ui.TesterOptions{})
	checkRetained(t, tester)
	for _, label := range []string{"Archive", "Time"} {
		if row, found := tester.Find(label); !found || row.W != 100 {
			t.Errorf("%s compressed to %v", label, row.W)
		}
	}
}

func TestChoiceSpacingTracksDensity(t *testing.T) {
	theme := kit.Palette(false, kit.Blue).Theme()
	current := ui.NewSignal(theme)
	tester := ui.NewTesterWith(func() {
		kit.ThemeScope(current, func() {
			kit.RadioCards(ui.NewSignal(0), kit.Choices{Label: "Mode", Items: []kit.Choice{
				{Label: "All", RadioIndicator: kit.Slot{Render: func() ui.Element { return ui.Box().Label("Mark").Style(s.Size(12)) }}},
				{Label: "Recent"},
			}})
			kit.Tabs(ui.NewSignal(0), kit.Choices{Label: "Time", Items: []kit.Choice{{Label: "Day"}, {Label: "Week"}}})
			kit.ChipGroup("Tags", []kit.ToggleItem{{Choice: kit.Choice{Label: "Work"}, On: ui.NewSignal(false)}, {Choice: kit.Choice{Label: "Home"}, On: ui.NewSignal(false)}})
		})
	}, 360, 340, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	bounds := func(label string) ui.Rect {
		box, found := tester.Find(label)
		if !found {
			t.Fatalf("missing %s", label)
		}
		return box
	}
	gaps := func() [4]float32 {
		card, tab, chip := bounds("All"), bounds("Day"), bounds("Work")
		return [4]float32{bounds("Mark").X - card.X, bounds("Recent").Y - card.Y - card.H,
			bounds("Week").X - tab.X - tab.W, bounds("Home").X - chip.X - chip.W}
	}
	initial := gaps()
	roomy := *theme
	roomy.Spacing = 5
	current.Set(&roomy)
	tester.Frame()
	for index, gap := range gaps() {
		if gap <= initial[index]+.5 {
			t.Errorf("spacing %d did not grow: %g -> %g", index, initial[index], gap)
		}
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
