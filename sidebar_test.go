package mygoui_test

import (
	"bytes"
	"fmt"
	"testing"
	"time"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TestSidebarSelectionKeepsTheRowSize pins that choosing an item changes its
// face, not its text: the row keeps its size at every text scale.
func TestSidebarSelectionKeepsTheRowSize(t *testing.T) {
	for _, scale := range []float32{1, 2} {
		t.Run(fmt.Sprint(scale), func(t *testing.T) {
			selected, collapsed := ui.NewSignal(""), ui.NewSignal(false)
			build := func() {
				theme.ApplyMode(false)
				mygoui.Sidebar(mygoui.SidebarOptions{
					Selected: selected, Collapsed: collapsed, Width: 130,
					Groups: []mygoui.SidebarGroupOptions{{Items: []mygoui.SidebarItemOptions{
						{ID: "settings", Label: "Settings and preferences", Icon: lucide.Settings()},
					}}},
				})
			}
			tt := ui.NewTesterWith(build, 300, 240, ui.TesterOptions{Preferences: ui.Preferences{TextScale: scale, ReduceMotion: true}})
			before := findRect(t, tt, "Settings and preferences")
			selected.Set("settings")
			tt.Frame()
			tt.Advance(300 * time.Millisecond)
			after := findRect(t, tt, "Settings and preferences")
			if after != before {
				t.Fatalf("selection resized the sidebar row: before=%+v after=%+v", before, after)
			}
			fresh := ui.NewTesterWith(build, 300, 240, ui.TesterOptions{Preferences: ui.Preferences{TextScale: scale, ReduceMotion: true}})
			// A row selected late paints exactly like one built selected.
			if !bytes.Equal(tt.Image().Pix, fresh.Image().Pix) {
				t.Fatal("a row selected late paints unlike one built selected")
			}
		})
	}
}

func TestSidebarSelectionAndDisabledItems(t *testing.T) {
	selected, collapsed := ui.NewSignal("home"), ui.NewSignal(false)
	var selections []string
	var actions []string
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		mygoui.Sidebar(mygoui.SidebarOptions{
			Selected: selected, Collapsed: collapsed,
			Groups: []mygoui.SidebarGroupOptions{{
				Label: "Workspace",
				Items: []mygoui.SidebarItemOptions{
					{ID: "home", Label: "Home", Icon: lucide.House()},
					{ID: "locked", Label: "Locked", Icon: lucide.Lock(), Disabled: true,
						OnClick: func() { actions = append(actions, "locked") }},
					{ID: "settings", Label: "Settings", Icon: lucide.Settings(),
						OnClick: func() { actions = append(actions, selected.Peek()) }},
				},
			}},
			OnSelect: func(id string) { selections = append(selections, id) },
		})
	}, 400, 320)

	if err := tt.Click("Locked"); err != nil {
		t.Fatal(err)
	}
	if selected.Get() != "home" || len(selections) != 0 || len(actions) != 0 {
		t.Fatalf("disabled click changed navigation: selected=%q selections=%v actions=%v", selected.Get(), selections, actions)
	}

	if err := tt.Click("Settings"); err != nil {
		t.Fatal(err)
	}
	if selected.Get() != "settings" || len(selections) != 1 || selections[0] != "settings" ||
		len(actions) != 1 || actions[0] != "settings" || !tt.Focused("Settings") {
		t.Fatalf("pointer activation: selected=%q selections=%v actions=%v focus=%v",
			selected.Get(), selections, actions, tt.Focused("Settings"))
	}
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeySpace)
	if len(selections) != 3 || len(actions) != 3 {
		t.Fatalf("keyboard reactivation: selections=%v actions=%v", selections, actions)
	}

	if err := tt.Click("Home"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Settings") {
		t.Fatalf("Tab did not skip disabled item: %v", tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	if selected.Get() != "settings" || len(selections) != 5 || len(actions) != 4 {
		t.Fatalf("keyboard navigation: selected=%q selections=%v actions=%v", selected.Get(), selections, actions)
	}
}

func TestSidebarCollapseAndSlots(t *testing.T) {
	selected, collapsed := ui.NewSignal("home"), ui.NewSignal(false)
	var changes []bool
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		mygoui.Sidebar(mygoui.SidebarOptions{
			Selected: selected, Collapsed: collapsed,
			Label: "Navigation", ToggleLabel: "Show navigation",
			Width: 200, CollapsedWidth: 64,
			Header: func() {
				ui.Show(func() bool { return !collapsed.Get() }, func() {
					ui.Text("Account")
				})
			},
			Footer: func() {
				ui.Show(func() bool { return !collapsed.Get() }, func() {
					ui.Text("Profile")
				})
			},
			Groups: []mygoui.SidebarGroupOptions{{
				Label: "Workspace",
				Items: []mygoui.SidebarItemOptions{
					{ID: "home", Label: "Home", Icon: lucide.House()},
					{ID: "settings", Label: "Settings", Icon: lucide.Settings()},
				},
			}},
			OnCollapseChange: func(value bool) { changes = append(changes, value) },
		})
	}, 400, 320)
	tt.SetReduceMotion(true)

	box, ok := tt.Find("Navigation")
	workspaceLabels := 0
	for _, label := range tt.Texts() {
		if label == "Workspace" {
			workspaceLabels++
		}
	}
	if workspaceLabels != 2 {
		t.Fatalf("expanded group is missing its visible label: %v", tt.Texts())
	}
	if !ok || box.W != 200 || !tt.HasText("Workspace") || !tt.HasText("Account") || !tt.HasText("Profile") {
		t.Fatalf("expanded sidebar: bounds=%+v text=%v", box, tt.Texts())
	}
	if err := tt.Click("Show navigation"); err != nil {
		t.Fatal(err)
	}
	box, ok = tt.Find("Navigation")
	workspaceLabels = 0
	for _, label := range tt.Texts() {
		if label == "Workspace" {
			workspaceLabels++
		}
	}
	if workspaceLabels != 1 {
		t.Fatalf("collapsed group should retain only its accessible name: %v", tt.Texts())
	}
	if !ok || box.W != 64 || !collapsed.Get() || len(changes) != 1 || !changes[0] {
		t.Fatalf("collapsed sidebar: bounds=%+v collapsed=%v changes=%v", box, collapsed.Get(), changes)
	}
	if tt.HasText("Account") || tt.HasText("Profile") {
		t.Fatalf("collapsed content did not adapt: %v", tt.Texts())
	}
	if _, ok := tt.Find("Settings"); !ok {
		t.Fatal("collapsed icon lost its accessible label")
	}
	if err := tt.Click("Settings"); err != nil {
		t.Fatal(err)
	}
	if selected.Get() != "settings" {
		t.Fatalf("collapsed navigation selected %q", selected.Get())
	}
	if err := tt.Click("Show navigation"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeySpace)
	box, ok = tt.Find("Navigation")
	if !ok || box.W != 64 || !collapsed.Get() || len(changes) != 3 || changes[1] || !changes[2] {
		t.Fatalf("keyboard toggle: bounds=%+v collapsed=%v changes=%v", box, collapsed.Get(), changes)
	}

	collapsed.Set(false)
	tt.Frame()
	box, ok = tt.Find("Navigation")
	if !ok || box.W != 200 || !tt.HasText("Workspace") || selected.Get() != "settings" {
		t.Fatalf("caller expansion: bounds=%+v selected=%q text=%v", box, selected.Get(), tt.Texts())
	}
}

func TestSidebarCollapsedTextOnlyNavigation(t *testing.T) {
	selected, collapsed := ui.NewSignal(""), ui.NewSignal(true)
	build := func() {
		theme.ApplyMode(false)
		mygoui.Sidebar(mygoui.SidebarOptions{
			Selected: selected, Collapsed: collapsed,
			Groups: []mygoui.SidebarGroupOptions{{Items: []mygoui.SidebarItemOptions{
				{ID: "help", Label: "Help"},
			}}},
		})
	}
	tt := ui.NewTester(build, 300, 200)
	box, ok := tt.Find("Sidebar")
	if !ok || box.W != 48 {
		t.Fatalf("collapsed default width: %+v", box)
	}
	if err := tt.Click("Help"); err != nil {
		t.Fatal(err)
	}
	if selected.Get() != "help" {
		t.Fatalf("collapsed text-only item selected %q", selected.Get())
	}
	selected.Set("")
	tt = ui.NewTesterWith(build, 300, 200, ui.TesterOptions{Preferences: ui.Preferences{TextScale: 2}})
	box, ok = tt.Find("Sidebar")
	if !ok || box.W != 96 {
		t.Fatalf("collapsed width at enlarged text scale: %+v", box)
	}
	if err := tt.Click("Help"); err != nil {
		t.Fatal(err)
	}
	if selected.Get() != "help" {
		t.Fatalf("enlarged collapsed item selected %q", selected.Get())
	}
}

func TestSidebarTokenPaintAndFocus(t *testing.T) {
	for _, dark := range []bool{false, true} {
		t.Run(fmt.Sprintf("dark=%v", dark), func(t *testing.T) {
			selected, collapsed := ui.NewSignal("home"), ui.NewSignal(false)
			var colors theme.Palette
			tt := ui.NewTester(func() {
				theme.ApplyMode(dark)
				colors = theme.Colors()
				mygoui.Sidebar(mygoui.SidebarOptions{
					Selected: selected, Collapsed: collapsed,
					Groups: []mygoui.SidebarGroupOptions{{Items: []mygoui.SidebarItemOptions{
						{ID: "home", Label: "Home"},
						{ID: "settings", Label: "Settings"},
					}}},
				})
			}, 400, 240)

			home, _ := tt.Find("Home")
			settings, _ := tt.Find("Settings")
			toggle, _ := tt.Find("Toggle sidebar")
			img := tt.Image()
			wantPixel(t, img, 100, 8, colors.Sidebar, "sidebar background")
			wantPixel(t, img, 100, int(home.Y+home.H/2),
				colors.SidebarAccent.Over(colors.Sidebar), "selected item")
			wantPixel(t, img, 100, int(settings.Y+settings.H/2), colors.Sidebar, "unselected item")

			tt.MoveTo(ui.Point{X: 100, Y: settings.Y + settings.H/2})
			tt.Frame()
			wantPixel(t, tt.Image(), 100, int(settings.Y+settings.H/2),
				colors.SidebarAccent.Over(colors.Sidebar), "hovered item")

			tt.Key(0, ui.KeyTab)
			if !tt.Focused("Toggle sidebar") {
				t.Fatal("toggle not keyboard focused")
			}
			wantPixel(t, tt.Image(), int(toggle.X+toggle.W/2), int(toggle.Y)+1,
				colors.SidebarRing.Over(colors.Sidebar), "sidebar focus ring")
		})
	}
}

func TestSidebarUsesInjectedTokens(t *testing.T) {
	old := theme.PreferencesSnapshot()
	defer theme.Configure(old)
	background := s.RGB(210, 230, 240)
	accent := s.RGB(30, 90, 160)
	border := s.RGB(200, 80, 70)
	ring := s.RGB(40, 180, 80)
	prefs := old
	prefs.Palette.Light = &theme.PalettePatch{
		Sidebar: &background, SidebarAccent: &accent, SidebarBorder: &border, SidebarRing: &ring,
	}
	theme.Configure(prefs)

	selected, collapsed := ui.NewSignal("home"), ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		mygoui.Sidebar(mygoui.SidebarOptions{
			Selected: selected, Collapsed: collapsed,
			Groups: []mygoui.SidebarGroupOptions{{Items: []mygoui.SidebarItemOptions{
				{ID: "home", Label: "Home"},
			}}},
		})
	}, 400, 200)
	home, _ := tt.Find("Home")
	toggle, _ := tt.Find("Toggle sidebar")
	img := tt.Image()
	wantPixel(t, img, 100, 8, background, "injected sidebar background")
	wantPixel(t, img, 100, int(home.Y+home.H/2), accent, "injected sidebar accent")
	wantPixel(t, img, 255, 100, border, "injected sidebar border")
	tt.Key(0, ui.KeyTab)
	wantPixel(t, tt.Image(), int(toggle.X+toggle.W/2), int(toggle.Y)+1, ring, "injected sidebar ring")
}

func TestSidebarFocusFollowsStableItems(t *testing.T) {
	selected, collapsed := ui.NewSignal(""), ui.NewSignal(false)
	groups := []mygoui.SidebarGroupOptions{
		{Key: "first", Label: "First", Items: []mygoui.SidebarItemOptions{
			{ID: "alpha", Label: "Alpha"}, {ID: "beta", Label: "Beta"},
		}},
		{Key: "second", Label: "Second", Items: []mygoui.SidebarItemOptions{
			{ID: "gamma", Label: "Gamma"},
		}},
	}
	rev := ui.NewSignal(0)
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		mygoui.Sidebar(mygoui.SidebarOptions{
			Selected: selected, Collapsed: collapsed,
			GroupsFunc: func() []mygoui.SidebarGroupOptions {
				_ = rev.Get()
				out := make([]mygoui.SidebarGroupOptions, len(groups))
				copy(out, groups)
				return out
			},
		})
	}, 400, 400)
	if err := tt.Click("Beta"); err != nil {
		t.Fatal(err)
	}
	groups[0].Items[0], groups[0].Items[1] = groups[0].Items[1], groups[0].Items[0]
	groups[0], groups[1] = groups[1], groups[0]
	rev.Set(1)
	tt.Frame()
	if !tt.Focused("Beta") {
		t.Fatal("focus was lost or moved when keyed items reordered")
	}
	tt.Key(0, ui.KeyEnter)
	if selected.Get() != "beta" {
		t.Fatalf("reordered focus activated %q", selected.Get())
	}
}

func TestSidebarCollapsePreservesFocusedItem(t *testing.T) {
	selected, collapsed := ui.NewSignal(""), ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		mygoui.Sidebar(mygoui.SidebarOptions{
			Selected: selected, Collapsed: collapsed,
			Groups: []mygoui.SidebarGroupOptions{{Label: "Main", Items: []mygoui.SidebarItemOptions{
				{ID: "home", Label: "Home", Icon: lucide.House()},
			}}},
		})
	}, 320, 200)
	if err := tt.Click("Home"); err != nil {
		t.Fatal(err)
	}
	collapsed.Set(true)
	tt.Frame()
	if !tt.Focused("Home") {
		t.Fatal("collapsing lost navigation focus")
	}
	tt.Key(0, ui.KeyEnter)
	if selected.Get() != "home" {
		t.Fatalf("focused icon selected %q", selected.Get())
	}
	collapsed.Set(false)
	tt.Frame()
	if !tt.Focused("Home") {
		t.Fatal("expanding lost navigation focus")
	}
}

func TestSidebarScrollsGroupsAndKeepsFooter(t *testing.T) {
	selected, collapsed := ui.NewSignal(""), ui.NewSignal(false)
	items := make([]mygoui.SidebarItemOptions, 12)
	for i := range items {
		items[i] = mygoui.SidebarItemOptions{ID: fmt.Sprint(i), Label: fmt.Sprintf("Page %d", i)}
	}
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		mygoui.Sidebar(mygoui.SidebarOptions{
			Selected: selected, Collapsed: collapsed,
			Groups: []mygoui.SidebarGroupOptions{{Items: items}},
			Footer: func() { ui.Text("Footer") },
		})
	}, 400, 220)
	footer, ok := tt.Find("Footer")
	if !ok {
		t.Fatal("footer missing")
	}
	tt.Scroll(ui.Point{X: 100, Y: 100}, 0, 1000)
	if err := tt.Click("Page 11"); err != nil {
		t.Fatal(err)
	}
	after, ok := tt.Find("Footer")
	if selected.Get() != "11" || !ok || after != footer {
		t.Fatalf("scrolling navigation: selected=%q footer=%+v, was %+v", selected.Get(), after, footer)
	}
}

func TestSidebarTabRevealsOffscreenItem(t *testing.T) {
	selected, collapsed := ui.NewSignal(""), ui.NewSignal(false)
	items := make([]mygoui.SidebarItemOptions, 10)
	for i := range items {
		items[i] = mygoui.SidebarItemOptions{ID: fmt.Sprint(i), Label: fmt.Sprintf("Item %d", i)}
	}
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		mygoui.Sidebar(mygoui.SidebarOptions{
			Selected: selected, Collapsed: collapsed,
			Groups: []mygoui.SidebarGroupOptions{{Items: items}},
		})
	}, 320, 160)
	for range 11 {
		tt.Key(0, ui.KeyTab)
	}
	last, ok := tt.Find("Item 9")
	if !ok || !tt.Focused("Item 9") || last.Y < 0 || last.Y+last.H > 160 {
		t.Fatalf("offscreen item was not revealed: focused=%v bounds=%+v", tt.Focused("Item 9"), last)
	}
	tt.Key(0, ui.KeyEnter)
	if selected.Get() != "9" {
		t.Fatalf("keyboard selected %q", selected.Get())
	}
}

// TestSidebarCollapseMovesThroughWidths pins the coss width transition and
// its reduced-motion snap.
func TestSidebarCollapseMovesThroughWidths(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		collapsed, selected := ui.NewSignal(false), ui.NewSignal("")
		tt := ui.NewTester(func() {
			theme.ApplyMode(false)
			ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				mygoui.Sidebar(mygoui.SidebarOptions{
					Label: "Navigation", Selected: selected, Collapsed: collapsed, Width: 200, CollapsedWidth: 48,
					Groups: []mygoui.SidebarGroupOptions{{Items: []mygoui.SidebarItemOptions{
						{ID: "home", Label: "Home", Icon: lucide.House()},
					}}},
				})
			})
		}, 400, 240)
		tt.SetReduceMotion(reduced)
		width := func() float32 { return findRect(t, tt, "Navigation").W }
		if w := width(); w != 200 {
			t.Fatalf("expanded width %v, want 200", w)
		}
		collapsed.Set(true)
		tt.Frame()
		tt.Advance(100 * time.Millisecond)
		mid := width()
		tt.Advance(300 * time.Millisecond)
		if end := width(); end != 48 {
			t.Fatalf("reduced=%v: collapsed width %v, want 48", reduced, end)
		}
		if moving := mid > 48 && mid < 200; moving == reduced {
			t.Fatalf("reduced=%v: width after 100 ms is %v", reduced, mid)
		}
	}
}
