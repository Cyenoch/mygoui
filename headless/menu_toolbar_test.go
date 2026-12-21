package headless_test

import (
	"testing"

	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestToolbarFocusGroupTogglesAndDisabled(t *testing.T) {
	bold := ui.NewSignal(false)
	italic := ui.NewSignal(true)
	query := ui.NewSignal("")
	var actions int

	tt := ui.NewTester(func() {
		ui.Column().Style(s.Padding(16), s.Align(s.Start)).Children(func() {
			tb := headless.Toolbar("Format")
			tb.Root.Style(s.Gap(4)).Children(func() {
				g := tb.Group("Text style")
				g.Root.Style(s.Gap(4)).Children(func() {
					g.Toggle(bold, "Bold").Children(func() { ui.Text("B") })
					g.Toggle(italic, "Italic").Children(func() { ui.Text("I") })
				})
				tb.Separator()
				tb.Button("Cut", func() { actions++ }).Children(func() { ui.Text("Cut") })
				// Default focusableWhenDisabled=true keeps Paste focusable but inert.
				tb.Toggle(bold, "Locked", headless.ToolbarItemOptions{Disabled: true}).Children(func() { ui.Text("Lock") })
				// Opt out of focusableWhenDisabled.
				tb.Button("Skipped", nil, headless.ToolbarItemOptions{
					Disabled:                 true,
					NotFocusableWhenDisabled: true,
				}).Children(func() { ui.Text("Skip") })
				tb.Link("Help", nil).Children(func() { ui.Text("Help") })
				tb.Input(query, "Search").Style(s.Width(80))
			})
			ui.ButtonBase().Label("Outside").Children(func() { ui.Text("Outside") })
		})
	}, 600, 300)
	defer tt.Close()

	if info, ok := tt.AccessByRole(ui.RoleToolbar, "Format"); !ok || !info.Horizontal {
		t.Fatalf("unexpected toolbar info: ok=%v %+v", ok, info)
	}
	// Horizontal toolbar separator defaults to vertical orientation.
	if info, ok := tt.AccessByRole(ui.RoleSeparator, ""); !ok || !info.Vertical {
		t.Fatalf("expected vertical separator in horizontal toolbar, ok=%v %+v", ok, info)
	}

	// Single tab stop enters at first item ("Bold"), NOT checked "Italic".
	tt.Key(0, ui.KeyTab)
	menuAssertFocus(t, tt, "Bold")

	// Arrow keys rove across group, keep focusable-when-disabled "Locked", skip "Skipped".
	tt.Key(0, ui.KeyRight)
	menuAssertFocus(t, tt, "Italic")
	tt.Key(0, ui.KeyRight)
	menuAssertFocus(t, tt, "Cut")
	tt.Key(0, ui.KeyEnter)
	if actions != 1 {
		t.Fatalf("expected actions=1, got %d", actions)
	}

	tt.Key(0, ui.KeyRight)
	menuAssertFocus(t, tt, "Locked")
	if info, ok := tt.AccessByRole(ui.RoleToggleButton, "Locked"); !ok || !info.Disabled {
		t.Fatalf("expected Locked to report Disabled, ok=%v %+v", ok, info)
	}
	tt.Key(0, ui.KeySpace)
	if bold.Peek() {
		t.Fatal("disabled focusable toggle should not activate via Space")
	}
	if err := tt.Click("Locked"); err != nil {
		t.Fatal(err)
	}
	if bold.Peek() {
		t.Fatal("disabled focusable toggle should not activate via Click")
	}

	tt.Key(0, ui.KeyRight)
	menuAssertFocus(t, tt, "Help") // skipped NotFocusableWhenDisabled "Skipped"

	// Tab remembers last focused control across leave/re-enter.
	tt.Key(0, ui.KeyTab)
	menuAssertFocus(t, tt, "Outside")
	tt.Key(ui.Shift, ui.KeyTab)
	menuAssertFocus(t, tt, "Help")

	// End/Home jump cleanly.
	tt.Key(0, ui.KeyEnd)
	menuAssertFocus(t, tt, "Search")
	// Text input keeps arrow keys for editing rather than jumping toolbar focus.
	tt.Type("ab")
	tt.Key(0, ui.KeyLeft)
	menuAssertFocus(t, tt, "Search")
	if query.Peek() != "ab" {
		t.Fatalf("expected query=ab, got %q", query.Peek())
	}
	menuAssertCleanReactive(t, tt)
}

func TestToolbarVerticalNoLoopAndGroupDisabled(t *testing.T) {
	bold := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ui.Row().Style(s.Padding(16), s.Align(s.Start)).Children(func() {
			tb := headless.Toolbar("Tools", headless.ToolbarOptions{
				Orientation: ui.Vertical,
				NoLoop:      true,
			})
			tb.Root.Children(func() {
				tb.Button("Select", nil).Children(func() { ui.Text("Select") })
				tb.Separator()
				g := tb.Group("Locked Group", headless.ToolbarItemOptions{Disabled: true})
				g.Root.Children(func() {
					g.Toggle(bold, "Draw").Children(func() { ui.Text("Draw") })
				})
			})
		})
	}, 400, 400)
	defer tt.Close()

	if info, ok := tt.AccessByRole(ui.RoleSeparator, ""); !ok || !info.Horizontal {
		t.Fatalf("expected horizontal separator in vertical toolbar, ok=%v %+v", ok, info)
	}
	if err := tt.Focus("Select"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyUp)
	menuAssertFocus(t, tt, "Select") // NoLoop
	tt.Key(0, ui.KeyDown)
	menuAssertFocus(t, tt, "Draw")
	tt.Key(0, ui.KeyDown)
	menuAssertFocus(t, tt, "Draw") // NoLoop
	tt.Key(0, ui.KeySpace)
	if bold.Peek() {
		t.Fatal("toggle inside disabled group should not activate")
	}
	menuAssertCleanReactive(t, tt)
}

func TestBoundedToolbarLayout(t *testing.T) {
	show := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		tb := headless.Toolbar("Tools", headless.ToolbarOptions{NoLoop: true})
		tb.Root.Direction(ui.RightToLeft).Children(func() {
			ui.Show(show, func() { tb.Button("First", nil).Children(func() { ui.Text("First") }) })
			tb.Button("Second", nil).Children(func() { ui.Text("Second") })
			tb.Button("Third", nil).Children(func() { ui.Text("Third") })
			tb.Button("Last", nil).Disabled(true).Children(func() { ui.Text("Last") })
		})
	}, 360, 200)
	defer tt.Close()
	show.Set(true)
	tt.Frame()
	if err := tt.Focus("Second"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyRight)
	menuAssertFocus(t, tt, "First")
	tt.Key(0, ui.KeyRight)
	menuAssertFocus(t, tt, "First")
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyLeft)
	menuAssertFocus(t, tt, "Third")
}

func TestMenuOnDisabledToolbar(t *testing.T) {
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		tb := headless.Toolbar("Tools", headless.ToolbarOptions{Disabled: true})
		tb.Root.Children(func() {
			trigger := tb.Button("Actions", nil).OnFocus(func(bool) {}).Children(func() { ui.Text("Actions") })
			m := headless.MenuOn(trigger, open)
			m.Popup(func(panel ui.Element) { m.Item("Run").Children(func() { ui.Text("Run") }) })
		})
	}, 300, 200)
	defer tt.Close()
	if err := tt.Click("Actions"); err != nil {
		t.Fatal(err)
	}
	if open.Peek() {
		t.Fatal("disabled toolbar activated a menu")
	}
	open.Set(true)
	tt.Frame()
	if !tt.HasText("Run") {
		t.Fatal("external open did not show popup")
	}
	if _, ok := tt.AccessByRole(ui.RoleMenu, "Actions"); !ok {
		t.Fatal("controlled menu missing trigger name")
	}
}

func TestBoundedToolbarNativeChildAndDisabledMenu(t *testing.T) {
	open := ui.NewSignal(false)
	on := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		tb := headless.Toolbar("Tools", headless.ToolbarOptions{NoLoop: true})
		tb.Root.Children(func() {
			tb.Button("First", nil).Children(func() { ui.Text("First") })
			tb.Item(ui.ButtonBase().Label("Native")).Children(func() { ui.Text("Native") })
			disabled := headless.ToolbarItemOptions{Disabled: true}
			tb.Button("Disabled", nil, disabled).Children(func() { ui.Text("Disabled") })
			locked := tb.Toggle(on, "Locked", disabled).Children(func() { ui.Text("Locked") })
			m := headless.MenuOn(locked, open)
			m.Popup(func(panel ui.Element) { m.Item("Run").Children(func() { ui.Text("Run") }) })
		})
	}, 360, 200)
	defer tt.Close()
	tt.Key(0, ui.KeyTab)
	for _, target := range []string{"Native", "Disabled", "Locked", "Locked"} {
		tt.Key(0, ui.KeyRight)
		menuAssertFocus(t, tt, target)
	}
	tt.Key(0, ui.KeyEnter)
	if open.Peek() {
		t.Fatal("disabled toggle opened menu via Enter")
	}
	if err := tt.Click("Locked"); err != nil {
		t.Fatal(err)
	}
	if open.Peek() || on.Peek() {
		t.Fatal("disabled toggle activated")
	}
}

func TestToolbarRegisteredBoundary(t *testing.T) {
	visits := 0
	tt := ui.NewTester(func() {
		tb := headless.Toolbar("Tools", headless.ToolbarOptions{NoLoop: true})
		tb.Root.Children(func() {
			tb.Item(ui.ButtonBase().Label("Native")).OnFocus(func(in bool) {
				if in {
					visits++
				}
			}).Children(func() { ui.Text("Native") })
			tb.Button("Last", nil).Children(func() { ui.Text("Last") })
		})
	}, 300, 200)
	defer tt.Close()
	if err := tt.Focus("Last"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyRight)
	menuAssertFocus(t, tt, "Last")
	if visits != 0 {
		t.Fatal("focus wrapped transiently")
	}
	tt.Key(0, ui.KeyLeft)
	menuAssertFocus(t, tt, "Native")
	tt.Key(0, ui.KeyLeft)
	menuAssertFocus(t, tt, "Native")
}
