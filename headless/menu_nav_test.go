package headless_test

import (
	"slices"
	"testing"
	"time"

	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestNavigationMenuDisabledDuringHover(t *testing.T) {
	active := ui.NewSignal("")
	disabled := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		nm := headless.NavigationMenu(active, "Main", headless.NavigationMenuOptions{Delay: 100 * time.Millisecond})
		nm.List.Children(func() {
			nm.Trigger("a", "Products").Disabled(disabled).Children(func() { ui.Text("Products") })
			nm.Content("a", func(*headless.NavigationMenuPanel) { ui.Text("Overview") })
			nm.Trigger("b", "Docs").Children(func() { ui.Text("Docs") })
			nm.Content("b", func(*headless.NavigationMenuPanel) { ui.Text("Guides") })
		})
	}, 400, 300)
	defer tt.Close()
	if err := tt.Hover("Products"); err != nil {
		t.Fatal(err)
	}
	disabled.Set(true)
	tt.Frame()
	tt.Advance(120 * time.Millisecond)
	if active.Peek() != "" || tt.HasText("Overview") {
		t.Fatal("pending hover opened a trigger disabled during the delay")
	}
	if err := tt.Hover("Docs"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(120 * time.Millisecond)
	if err := tt.Hover("Products"); err != nil {
		t.Fatal(err)
	}
	if active.Peek() != "b" {
		t.Fatalf("disabled trigger interrupted Docs: %q", active.Peek())
	}
	tt.Advance(80 * time.Millisecond)
	if active.Peek() != "" {
		t.Fatal("disabled trigger prevented Docs from closing")
	}
	disabled.Set(false)
	tt.MoveTo(ui.Point{X: 350, Y: 250})
	if err := tt.Hover("Products"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(120 * time.Millisecond)
	if active.Peek() != "a" || !tt.HasText("Overview") {
		t.Fatal("hover failed after re-enabling Products")
	}
	disabled.Set(true)
	tt.Frame()
	if active.Peek() != "" || tt.HasText("Overview") {
		t.Fatal("disabling an open trigger left its panel active")
	}
	menuAssertCleanReactive(t, tt)
}

func TestNavigationMenuCancelsStaleHover(t *testing.T) {
	const delay = 300 * time.Millisecond
	active := ui.NewSignal("")
	show, disabled := ui.NewSignal(true), ui.NewSignal(false)
	tt := ui.NewTester(func() {
		nm := headless.NavigationMenu(active, "Main", headless.NavigationMenuOptions{Delay: delay})
		nm.List.Children(func() {
			ui.Show(show, func() {
				nm.Trigger("a", "Products").Disabled(disabled).Children(func() { ui.Text("Products") })
				nm.Content("a", func(*headless.NavigationMenuPanel) { ui.Text("Overview") })
			})
		})
	}, 400, 300)
	defer tt.Close()
	if err := tt.Hover("Products"); err != nil {
		t.Fatal(err)
	}
	disabled.Set(true)
	tt.Frame()
	disabled.Set(false)
	tt.Frame()
	tt.Advance(delay)
	if active.Peek() != "" {
		t.Fatal("re-enabling revived a pending hover")
	}
	tt.MoveTo(ui.Point{X: 350, Y: 250})
	if err := tt.Hover("Products"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(150 * time.Millisecond)
	show.Set(false)
	tt.Frame()
	show.Set(true)
	tt.Frame()
	if err := tt.Hover("Products"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(160 * time.Millisecond)
	if active.Peek() != "" {
		t.Fatal("the old timer opened the replacement trigger")
	}
	tt.Advance(150 * time.Millisecond)
	if active.Peek() != "a" {
		t.Fatal("replacement trigger did not open after its own delay")
	}
}

func TestNavigationMenuHoverDelaysAndKeyboard(t *testing.T) {
	active := ui.NewSignal("")
	var navigated string

	tt := ui.NewTester(func() {
		ui.Column().Style(s.Padding(16), s.Align(s.Start)).Children(func() {
			nm := headless.NavigationMenu(active, "Main", headless.NavigationMenuOptions{
				Delay:      100 * time.Millisecond,
				CloseDelay: 120 * time.Millisecond,
			})
			nm.Root.Children(func() {
				nm.List.Style(s.Gap(12)).Children(func() {
					nm.Trigger("products", "Products").Children(func() { ui.Text("Products") })
					nm.Content("products", func(panel *headless.NavigationMenuPanel) {
						panel.Style(s.Padding(8))
						panel.Link("Overview", true, func() { navigated = "Overview" }).Children(func() { ui.Text("Overview") })
						panel.Link("Pricing", false, func() { navigated = "Pricing" }).Children(func() { ui.Text("Pricing") })
					})

					nm.Trigger("docs", "Docs").Children(func() { ui.Text("Docs") })
					nm.Content("docs", func(panel *headless.NavigationMenuPanel) {
						panel.Style(s.Padding(8))
						panel.Link("Guides", true, func() { navigated = "Guides" }).Children(func() { ui.Text("Guides") })
					})

					nm.Link("Blog", false, nil).Current(ui.CurrentPage).Children(func() { ui.Text("Blog") })
				})
			})
		})
	}, 500, 400)
	defer tt.Close()

	if _, ok := tt.AccessByRole(ui.RoleNavigation, "Main"); !ok {
		t.Fatal("missing RoleNavigation landmark")
	}
	if info, ok := tt.AccessByRole(ui.RoleLink, "Blog"); !ok || info.Current != ui.CurrentPage {
		t.Fatalf("unexpected Blog link info: ok=%v %+v", ok, info)
	}

	// Hover opens only after Delay (ui.Tester.Frame advances clock by ~16ms).
	if err := tt.Hover("Products"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(20 * time.Millisecond)
	if active.Peek() != "" {
		t.Fatalf("opened too early: %q", active.Peek())
	}
	tt.Advance(90 * time.Millisecond)
	if active.Peek() != "products" || !tt.HasText("Overview") {
		t.Fatalf("did not open after delay: active=%q", active.Peek())
	}

	// Moving onto Content cancels close timer and keeps panel open.
	if err := tt.Hover("Overview"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(150 * time.Millisecond)
	if active.Peek() != "products" {
		t.Fatalf("closed while hovering content: active=%q", active.Peek())
	}

	// Switching to another trigger while open happens immediately without delay.
	if err := tt.Hover("Docs"); err != nil {
		t.Fatal(err)
	}
	if active.Peek() != "docs" || !tt.HasText("Guides") {
		t.Fatalf("expected immediate switch to docs, got %q", active.Peek())
	}

	// Leaving closes after CloseDelay.
	tt.MoveTo(ui.Point{X: 450, Y: 350})
	tt.Advance(20 * time.Millisecond)
	if active.Peek() != "docs" {
		t.Fatalf("closed before CloseDelay: active=%q", active.Peek())
	}
	tt.Advance(110 * time.Millisecond)
	if active.Peek() != "" {
		t.Fatalf("did not close after CloseDelay: active=%q", active.Peek())
	}

	// Keyboard: arrow across List, Down opens and focuses first Link, Escape closes.
	if err := tt.Focus("Products"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyRight)
	menuAssertFocus(t, tt, "Docs")
	tt.Key(0, ui.KeyRight)
	menuAssertFocus(t, tt, "Blog")
	tt.Key(0, ui.KeyRight)
	menuAssertFocus(t, tt, "Products")
	tt.Key(0, ui.KeyDown)
	if active.Peek() != "products" {
		t.Fatalf("Down did not open products: active=%q", active.Peek())
	}
	menuAssertFocus(t, tt, "Overview")

	// Activating closeOnClick=true link via Enter closes menu and fires handler.
	tt.Key(0, ui.KeyEnter)
	if active.Peek() != "" || navigated != "Overview" {
		t.Fatalf("expected closed and Overview navigated, active=%q navigated=%q", active.Peek(), navigated)
	}

	// Open again, click closeOnClick=true link, verify both handler and close.
	navigated = ""
	tt.Key(0, ui.KeyDown)
	menuAssertFocus(t, tt, "Overview")
	if err := tt.Click("Overview"); err != nil {
		t.Fatal(err)
	}
	if active.Peek() != "" || navigated != "Overview" {
		t.Fatalf("expected click closed and Overview navigated, active=%q navigated=%q", active.Peek(), navigated)
	}

	// Open again and close with Escape.
	tt.Key(0, ui.KeyDown)
	menuAssertFocus(t, tt, "Overview")
	tt.Key(0, ui.KeyEscape)
	if active.Peek() != "" {
		t.Fatalf("Escape did not close navigation menu: active=%q", active.Peek())
	}
	menuAssertFocus(t, tt, "Products")
	menuAssertCleanReactive(t, tt)
}

func TestNavigationMenuNestedAndNoLoop(t *testing.T) {
	active := ui.NewSignal("")
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Padding(16), s.Align(s.Start)).Children(func() {
			nm := headless.NavigationMenu(active, "Sub", headless.NavigationMenuOptions{
				Nested: true,
				NoLoop: true,
				Delay:  -1,
			})
			nm.Root.Children(func() {
				nm.List.Children(func() {
					nm.Link("One", false, nil).Children(func() { ui.Text("One") })
					nm.Link("Two", false, nil).Children(func() { ui.Text("Two") })
				})
			})
		})
	}, 400, 400)
	defer tt.Close()

	if _, ok := tt.AccessByRole(ui.RoleNavigation, "Sub"); ok {
		t.Fatal("nested NavigationMenu should not emit RoleNavigation landmark")
	}
	if err := tt.Focus("One"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyLeft)
	menuAssertFocus(t, tt, "One") // NoLoop
	tt.Key(0, ui.KeyRight)
	menuAssertFocus(t, tt, "Two")
	tt.Key(0, ui.KeyRight)
	menuAssertFocus(t, tt, "Two") // NoLoop
	menuAssertCleanReactive(t, tt)
}

func TestNavigationMenuUnmountAndControlledChanges(t *testing.T) {
	active, show := ui.NewSignal(""), ui.NewSignal(true)
	tt := ui.NewTester(func() {
		nm := headless.NavigationMenu(active, "Site", headless.NavigationMenuOptions{Delay: 200 * time.Millisecond})
		nm.List.Children(func() {
			nm.Trigger("b", "Docs").Children(func() { ui.Text("Docs") })
			nm.Content("b", func(panel *headless.NavigationMenuPanel) { ui.Text("Guides") })
			ui.Show(show, func() {
				nm.Trigger("a", "Products").Children(func() { ui.Text("Products") })
				nm.Content("a", func(panel *headless.NavigationMenuPanel) {
					panel.Link("Disabled", false, nil).Disabled(true).Children(func() { ui.Text("Disabled") })
					panel.Link("Overview", true, nil).Children(func() { ui.Text("Overview") })
				})
			})
		})
	}, 360, 240)
	defer tt.Close()
	if err := tt.Hover("Products"); err != nil {
		t.Fatal(err)
	}
	active.Set("b")
	tt.Advance(300 * time.Millisecond)
	if active.Peek() != "b" {
		t.Fatalf("hover overwrote external change: %q", active.Peek())
	}
	active.Set("")
	tt.MoveTo(ui.Point{X: 340, Y: 220})
	if err := tt.Hover("Products"); err != nil {
		t.Fatal(err)
	}
	show.Set(false)
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	if active.Peek() != "" {
		t.Fatalf("unmounted trigger reopened: %q", active.Peek())
	}
	show.Set(true)
	tt.Frame()
	if err := tt.Focus("Products"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown)
	menuAssertFocus(t, tt, "Overview")
	if err := tt.Hover("Overview"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Overview"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Hover("Products"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(300 * time.Millisecond)
	if active.Peek() != "a" {
		t.Fatal("trigger did not reopen")
	}
	tt.MoveTo(ui.Point{X: 340, Y: 220})
	tt.Advance(200 * time.Millisecond)
	if active.Peek() != "" {
		t.Fatal("stale panel hover blocked closing")
	}
}

func TestNavigationMenuLateLink(t *testing.T) {
	active := ui.NewSignal("")
	ready := ui.NewSignal(false)
	links := ui.NewSignalFunc([]string{"Help", "Guide"}, slices.Equal[[]string])
	tt := ui.NewTester(func() {
		nav := headless.NavigationMenu(active, "Main", headless.NavigationMenuOptions{NoLoop: true})
		nav.List.Children(func() {
			ui.Show(ready, func() { nav.Link("Home", false, nil).Children(func() { ui.Text("Home") }) })
			nav.Trigger("docs", "Docs").Children(func() { ui.Text("Docs") })
			nav.Content("docs", func(panel *headless.NavigationMenuPanel) {
				panel.Style(s.Padding(8))
				ui.Show(ready, func() {
					ui.For(links, func(name string) string { return name }, func(name string) {
						panel.Link(name, true, nil).Children(func() { ui.Text(name) })
					})
				})
			})
		})
	}, 400, 300)
	defer tt.Close()
	if err := tt.Focus("Docs"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	if active.Peek() != "docs" {
		t.Fatal("Enter did not open Docs")
	}
	ready.Set(true)
	tt.Frame()
	links.Set([]string{"Guide", "Help"})
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	menuAssertFocus(t, tt, "Guide")
	tt.Key(0, ui.KeyEnter)
	if active.Peek() != "" {
		t.Fatal("link left panel open")
	}
	tt.Key(0, ui.KeyLeft)
	menuAssertFocus(t, tt, "Home")
	tt.Key(0, ui.KeyLeft)
	menuAssertFocus(t, tt, "Home")
	menuAssertCleanReactive(t, tt)
}
