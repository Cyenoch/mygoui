package uiarc_test

import (
	"bytes"
	"math"
	"testing"
	"time"

	"github.com/Cyenoch/mygostack/selection"
	kit "github.com/Cyenoch/mygoui/uiarc"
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
		{"underline", kit.TabsUnderline, ui.RoleTab},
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

func TestSwitchBorderlessAndThumbPalette(t *testing.T) {
	for _, tc := range []struct {
		dark   bool
		accent kit.Accent
	}{
		{false, kit.Neutral},
		{false, kit.Violet},
		{true, kit.Neutral},
		{true, kit.Violet},
	} {
		tokens := kit.Palette(tc.dark, tc.accent)
		on := ui.NewSignal(false)
		tester := ui.NewTesterWith(func() {
			kit.ThemeScope(tokens.Theme(), func() {
				ui.Box().Style(s.Padding(12), s.Background(tokens.Background)).Children(func() {
					kit.Switch(on, "Sync", kit.CheckOptions{})
				})
			})
		}, 200, 80, ui.TesterOptions{ReduceMotion: true})
		checkRetained(t, tester)
		sw, found := tester.Find("Sync")
		if !found {
			t.Fatal("missing Switch")
		}
		// OFF: right side of 42x24 track (x+35) uses Control.Track (borderless); thumb at x+12 uses Control.Thumb (white).
		checkColor(t, tester, int(sw.X)+35, int(sw.Center().Y), tokens.Control.Track)
		checkColor(t, tester, int(sw.X)+12, int(sw.Center().Y), tokens.Control.Thumb)

		on.Set(true)
		tester.Advance(time.Second)
		// ON: track uses Control.On; thumb at x+30 uses Control.ThumbOn.
		checkColor(t, tester, int(sw.X)+2, int(sw.Center().Y), tokens.Control.On)
		checkColor(t, tester, int(sw.X)+30, int(sw.Center().Y), tokens.Control.ThumbOn)
	}
}

func TestCheckboxMarkTransitions(t *testing.T) {
	state := ui.NewSignal(ui.CheckOn)
	tt := ui.NewTester(func() {
		kit.CheckboxState(state, "", kit.CheckOptions{})
	}, 28, 28)
	checkRetained(t, tt)
	steady := make(map[ui.CheckState][]byte)
	states := []ui.CheckState{ui.CheckOn, ui.CheckMixed, ui.CheckOff}
	for _, value := range states {
		state.Set(value)
		tt.Frame()
		tt.Advance(time.Second)
		steady[value] = tt.Image().Pix
	}
	// A disappearing stroke changes a whole pixel even if the face is still fading.
	peakChange := func(a, b []byte) float64 {
		var peak float64
		for i, v := range a {
			peak = max(peak, math.Abs(float64(v)-float64(b[i])))
		}
		return peak
	}
	for _, from := range states {
		for _, to := range states {
			if from == to {
				continue
			}
			state.Set(from)
			tt.Frame()
			tt.Advance(time.Second)
			state.Set(to)
			tt.Frame()
			first := tt.Image().Pix
			tt.Advance(48 * time.Millisecond)
			mid := tt.Image().Pix
			limit := peakChange(steady[from], steady[to]) / 2
			if peakChange(first, steady[from]) > limit || bytes.Equal(mid, steady[from]) || bytes.Equal(mid, steady[to]) {
				t.Errorf("%v -> %v jumped or skipped intermediate frames", from, to)
			}
			state.Set(from)
			tt.Frame()
			if peakChange(tt.Image().Pix, mid) > limit {
				t.Errorf("%v -> %v jumped on reversal", from, to)
			}
			tt.Advance(time.Second)
			if !bytes.Equal(tt.Image().Pix, steady[from]) {
				t.Errorf("%v -> %v did not reverse cleanly", from, to)
			}
		}
	}
}

func TestCheckboxDescriptionAlignmentAndMixedMark(t *testing.T) {
	tokens := kit.Palette(true, kit.Violet)
	mixed := ui.NewSignal(ui.CheckMixed)
	tester := ui.NewTesterWith(func() {
		kit.ThemeScope(tokens.Theme(), func() {
			kit.CheckboxState(mixed, "Select all", kit.CheckOptions{
				Description: "Applies across all workspace folders",
			})
		})
	}, 320, 120, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	row, found := tester.Find("Select all")
	if !found {
		t.Fatal("missing checkbox")
	}
	// Box top-left corner at x+2, y+2 should be Control.On (not transparent).
	checkColor(t, tester, int(row.X)+2, int(row.Y)+3, tokens.Control.On)
	// Center of 18x18 box (x+9, y+10) has the Control.Glyph mixed dash.
	checkColor(t, tester, int(row.X)+9, int(row.Y)+10, tokens.Control.Glyph)
}

func TestTabsSegmentedAndToggleGroupLayoutAndVisualDistinction(t *testing.T) {
	tokens := kit.Palette(false, kit.Violet)
	tab := ui.NewSignal(0)
	seg := ui.NewSignal(0)
	tog := ui.NewSignal(true)
	tester := ui.NewTesterWith(func() {
		kit.ThemeScope(tokens.Theme(), func() {
			ui.Column().Style(s.Width(420), s.Padding(12), s.Gap(12), s.Background(tokens.Background)).Children(func() {
				kit.Tabs(tab, kit.Choices{Label: "Tabs", Items: []kit.Choice{{Label: "Code"}, {Label: "Issues"}}})
				kit.SegmentedControl(seg, kit.Choices{Label: "Seg", Items: []kit.Choice{{Label: "Day"}, {Label: "Week"}}})
				kit.ToggleGroup("Tog", []kit.ToggleItem{
					{Choice: kit.Choice{Label: "Bold"}, On: tog},
					{Choice: kit.Choice{Label: "Italic"}, On: ui.NewSignal(false)},
				})
			})
		})
	}, 460, 260, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)

	for _, name := range []string{"Tabs", "Seg", "Tog"} {
		bounds, ok := tester.Find(name)
		if !ok {
			t.Fatalf("missing %s", name)
		}
		if bounds.W >= 380 {
			t.Fatalf("%s stretched in Column: W=%v", name, bounds.W)
		}
	}
	// Tabs active item ("Code") is raised Surface, tray padding at (X+3, Y+3) is SurfaceMuted.
	tabsBounds, _ := tester.Find("Tabs")
	codeBounds, _ := tester.Find("Code")
	checkColor(t, tester, int(codeBounds.X+codeBounds.W)+2, int(tabsBounds.Y)+10, tokens.SurfaceMuted)
	checkColor(t, tester, int(codeBounds.X)+6, int(codeBounds.Y)+6, tokens.Surface)

	// SegmentedControl tray is SurfaceMuted while ToggleGroup tray is Surface (distinct containers).
	weekBounds, _ := tester.Find("Week")
	togBounds, _ := tester.Find("Tog")
	boldBounds, _ := tester.Find("Bold")
	checkColor(t, tester, int(weekBounds.X)+4, int(weekBounds.Center().Y), tokens.SurfaceMuted)
	checkColor(t, tester, int(togBounds.X)+3, int(togBounds.Center().Y), tokens.Surface)
	// ToggleGroup active item uses sunken Control.OnSubtle (different from SegmentedControl's Surface).
	boldPixel := tester.Image().RGBAAt(int(boldBounds.X)+4, int(boldBounds.Y)+4)
	if boldPixel.R == tokens.Surface.R && boldPixel.G == tokens.Surface.G && boldPixel.B == tokens.Surface.B {
		t.Fatalf("ToggleGroup active fill should be tinted Control.OnSubtle, got pure Surface %v", boldPixel)
	}
}

func TestChipGroupCheckIconAndRadioCardsMeta(t *testing.T) {
	tokens := kit.Palette(false, kit.Violet)
	design := ui.NewSignal(true)
	plan := ui.NewSignal(1)
	tester := ui.NewTesterWith(func() {
		kit.ThemeScope(tokens.Theme(), func() {
			ui.Column().Style(s.Width(360), s.Padding(12), s.Gap(12), s.Background(tokens.Background)).Children(func() {
				kit.ChipGroup("Tags", []kit.ToggleItem{
					{Choice: kit.Choice{Label: "Design"}, On: design},
					{Choice: kit.Choice{Label: "API"}, On: ui.NewSignal(false)},
				})
				kit.RadioCards(plan, kit.Choices{Label: "Plans", Items: []kit.Choice{
					{Label: "Starter", Description: "For small projects", Meta: "$0"},
					{Label: "Pro", Description: "Unlimited workspaces", Meta: "$24"},
				}})
			})
		})
	}, 400, 320, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)

	// Selected chip keeps identical width (0px layout shift) and switches to AccentSubtle fill.
	selChip, _ := tester.Find("Design")
	wSelected := selChip.W
	design.Set(false)
	tester.Frame()
	unselChip, _ := tester.Find("Design")
	if wSelected != unselChip.W {
		t.Fatalf("chip width changed on toggle: selected=%v unselected=%v", wSelected, unselChip.W)
	}

	// RadioCards renders Meta and Description, and selected card uses Control.On border.
	if !tester.HasExactText("$24") || !tester.HasExactText("Unlimited workspaces") {
		t.Fatalf("missing RadioCards description or meta: %v", tester.Texts())
	}
	proCard, _ := tester.Find("Pro")
	checkColor(t, tester, int(proCard.Center().X), int(math.Round(float64(proCard.Y)))+1, tokens.Control.On)
}

func TestToggleGroupAdjacentSelectionJoinsCorners(t *testing.T) {
	tokens := kit.Palette(false, kit.Violet)
	boldOn := ui.NewSignal(true)
	italicOn := ui.NewSignal(true)
	codeOn := ui.NewSignal(false)
	tester := ui.NewTesterWith(func() {
		kit.ThemeScope(tokens.Theme(), func() {
			ui.Box().Style(s.Padding(12), s.Background(tokens.Background)).Children(func() {
				kit.ToggleGroup("Style", []kit.ToggleItem{
					{Choice: kit.Choice{Label: "Bold"}, On: boldOn},
					{Choice: kit.Choice{Label: "Italic"}, On: italicOn},
					{Choice: kit.Choice{Label: "Code"}, On: codeOn},
				})
			})
		})
	}, 360, 120, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)

	wantFill := tokens.Surface.MixOklab(tokens.Control.On, .11)
	bold, ok1 := tester.Find("Bold")
	italic, ok2 := tester.Find("Italic")
	if !ok1 || !ok2 {
		t.Fatalf("missing toggle items: bold=%v italic=%v", ok1, ok2)
	}
	// Outer corners stay rounded (15px), so pixels at (+2,+2) outside the arc show tray Surface.
	checkColor(t, tester, int(bold.X)+2, int(bold.Y)+2, tokens.Surface)
	checkColor(t, tester, int(italic.X+italic.W)-3, int(italic.Y)+2, tokens.Surface)
	// Facing corners merge to 0px, so corner pixels are filled with the active Oklab wash.
	checkColor(t, tester, int(bold.X+bold.W)-2, int(bold.Y)+2, wantFill)
	checkColor(t, tester, int(italic.X)+1, int(italic.Y)+2, wantFill)

	// Deselecting Italic restores Bold's right corner radius (15px -> corner shows tray Surface).
	italicOn.Set(false)
	tester.Advance(time.Second)
	checkColor(t, tester, int(bold.X+bold.W)-2, int(bold.Y)+2, tokens.Surface)
}

func TestBorderedRadioGroupHasGapAndCenterAlignment(t *testing.T) {
	tokens := kit.Palette(false, kit.Neutral)
	selected := ui.NewSignal(0)
	tester := ui.NewTesterWith(func() {
		kit.ThemeScope(tokens.Theme(), func() {
			kit.RadioGroup(selected, kit.Choices{
				Label:    "Shipping",
				Bordered: true,
				Items: []kit.Choice{
					{Label: "Standard", Description: "3-5 business days"},
					{Label: "Express", Description: "Next morning delivery"},
				},
			})
		})
	}, 320, 180, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	first, ok1 := tester.Find("Standard")
	second, ok2 := tester.Find("Express")
	if !ok1 || !ok2 {
		t.Fatal("missing bordered radio rows")
	}
	if gap := second.Y - (first.Y + first.H); math.Abs(float64(gap-8)) > 0.5 {
		t.Fatalf("bordered RadioGroup gap = %v, want 8", gap)
	}
}

func TestTabsAndSegmentedSlidingIndicator(t *testing.T) {
	for _, reduceMotion := range []bool{false, true} {
		mode := "Animated"
		if reduceMotion {
			mode = "ReduceMotion"
		}
		t.Run(mode, func(t *testing.T) {
			tokens := kit.Palette(false, kit.Neutral)
			tab := ui.NewSignal(0)
			ul := ui.NewSignal(0)
			seg := ui.NewSignal(0)
			tester := ui.NewTesterWith(func() {
				kit.ThemeScope(tokens.Theme(), func() {
					ui.Column().Style(s.Padding(12), s.Gap(12), s.Background(tokens.Background)).Children(func() {
						kit.Tabs(tab, kit.Choices{Label: "Tabs", Items: []kit.Choice{{Label: "Preview"}, {Label: "Code"}}})
						kit.TabsUnderline(ul, kit.Choices{Label: "UL", Items: []kit.Choice{{Label: "Overview"}, {Label: "Activity"}}})
						kit.SegmentedControl(seg, kit.Choices{Label: "Seg", Items: []kit.Choice{{Label: "Day"}, {Label: "Week"}}})
					})
				})
			}, 420, 260, ui.TesterOptions{ReduceMotion: reduceMotion})
			checkRetained(t, tester)
			tester.Frame()

			tab.Set(1)
			ul.Set(1)
			seg.Set(1)
			tester.Frame()
			if !reduceMotion && !tester.FrameRequested() {
				t.Fatal("expected sliding indicator animation when ReduceMotion=false")
			}
			codeBounds, _ := tester.Find("Code")
			weekBounds, _ := tester.Find("Week")
			if reduceMotion {
				// Under ReduceMotion, position/size indicator jumps immediately on the very next frame.
				checkColor(t, tester, int(codeBounds.X)+6, int(codeBounds.Y)+6, tokens.Surface)
				checkColor(t, tester, int(weekBounds.X)+6, int(weekBounds.Y)+6, tokens.Surface)
			}
			tester.Advance(time.Second)

			checkColor(t, tester, int(codeBounds.X)+6, int(codeBounds.Y)+6, tokens.Surface)
			checkColor(t, tester, int(weekBounds.X)+6, int(weekBounds.Y)+6, tokens.Surface)
		})
	}
}

func TestRadioCardsAndChipGroupZeroLayoutShift(t *testing.T) {
	plan := ui.NewSignal(0)
	c1 := ui.NewSignal(false)
	c2 := ui.NewSignal(false)
	c3 := ui.NewSignal(false)
	c4 := ui.NewSignal(false)
	tester := ui.NewTesterWith(func() {
		ui.Column().Style(s.Width(280), s.Padding(12), s.Gap(12)).Children(func() {
			kit.ChipGroup("Tags", []kit.ToggleItem{
				{Choice: kit.Choice{Label: "Backend"}, On: c1},
				{Choice: kit.Choice{Label: "Frontend"}, On: c2},
				{Choice: kit.Choice{Label: "Security"}, On: c3},
				{Choice: kit.Choice{Label: "Infra"}, On: c4},
			})
			kit.RadioCards(plan, kit.Choices{Label: "Plans", Items: []kit.Choice{
				{Label: "Starter", Description: "For small projects", Meta: "$0"},
				{Label: "Pro", Description: "Unlimited workspaces", Meta: "$24"},
			}})
		})
	}, 320, 340, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	tester.Frame()

	chipsBefore, ok1 := tester.AccessByRole(ui.RoleGroup, "Tags")
	infraBefore, ok2 := tester.Find("Infra")
	proBefore, ok3 := tester.Find("Pro")
	starterBefore, ok4 := tester.Find("Starter")
	if !ok1 || !ok2 || !ok3 || !ok4 {
		t.Fatalf("missing elements: %v %v %v %v", ok1, ok2, ok3, ok4)
	}

	// Toggle multiple chips across wrapped rows and switch RadioCards selection.
	c1.Set(true)
	c2.Set(true)
	c3.Set(true)
	c4.Set(true)
	plan.Set(1)
	tester.Frame()

	chipsAfter, _ := tester.AccessByRole(ui.RoleGroup, "Tags")
	infraAfter, _ := tester.Find("Infra")
	proAfter, _ := tester.Find("Pro")
	starterAfter, _ := tester.Find("Starter")
	if chipsAfter.Bounds != chipsBefore.Bounds || infraAfter != infraBefore {
		t.Fatalf("ChipGroup geometry shifted on toggle: group %v->%v infra %v->%v",
			chipsBefore.Bounds, chipsAfter.Bounds, infraBefore, infraAfter)
	}
	if starterAfter.H != starterBefore.H || proAfter.Y != proBefore.Y || proAfter.H != proBefore.H {
		t.Fatalf("RadioCards geometry shifted on selection: starter %v->%v pro %v->%v",
			starterBefore, starterAfter, proBefore, proAfter)
	}
}

func TestCheckboxGroupBulkAndIndividualChanges(t *testing.T) {
	model := selection.New[string]()
	model.SyncDisabled([]string{"a", "b", "c"}, func(_ int, k string) bool { return k == "c" })
	model.Select("a")
	tt := ui.NewTesterWith(func() {
		kit.CheckboxGroup(model, "Backup", "All", []kit.CheckboxOption[string]{
			{Key: "a", Label: "Photos"},
			{Key: "b", Label: "Videos"},
			{Key: "c", Label: "Documents", Disabled: func() bool { return true }},
		})
	}, 260, 200, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tt)
	if node, ok := tt.AccessByRole(ui.RoleCheckBox, "All"); !ok || !node.Mixed {
		t.Fatal("missing partial selection")
	}
	if err := tt.Click("All"); err != nil {
		t.Fatal(err)
	}
	if model.Set().PeekLen() != 2 || model.Set().PeekHas("c") {
		t.Fatal("expected enabled items only")
	}
	if err := tt.Focus("Photos"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeySpace)
	if model.Set().PeekHas("a") || !model.Set().PeekHas("b") {
		t.Fatal("Space did not toggle just Photos")
	}
	model.Reset([]string{"a", "b"})
	tt.Frame()
	if node, ok := tt.AccessByRole(ui.RoleCheckBox, "All"); !ok || node.Mixed || node.Checked {
		t.Fatal("external reset not reflected in parent")
	}
}

func TestToggleGroupVerticalKeys(t *testing.T) {
	bold, italic := ui.NewSignal(false), ui.NewSignal(false)
	tt := ui.NewTester(func() {
		kit.ToggleGroup("Formatting", []kit.ToggleItem{
			{Choice: kit.Choice{Label: "Bold"}, On: bold},
			{Choice: kit.Choice{Label: "Italic"}, On: italic},
		})
	}, 260, 90)
	checkRetained(t, tt)
	if err := tt.Focus("Bold"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeySpace)
	tt.Key(0, ui.KeyUp)
	if !tt.Focused("Bold") || bold.Peek() || !italic.Peek() {
		t.Fatal("Up and Down must move focus without selecting")
	}
}
