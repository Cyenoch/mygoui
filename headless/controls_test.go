package headless

import (
	"testing"
	"time"

	"github.com/Cyenoch/mygostack/selection"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func caption(el ui.Element, text string) {
	el.Children(func() { ui.Text(text) })
}

func TestButtonFitsContentUnlessStretched(t *testing.T) {
	var compact, full, label ui.Element
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(300)).Children(func() {
			compact = Button("Save").Style(s.PaddingX(12)).Children(func() { label = ui.Text("Save") })
			full = Button("Continue").Style(s.Width(s.Fill))
			caption(full, "Continue")
		})
	}, 400, 150)
	defer tt.Close()
	tt.Frame()
	if got, want := compact.LayoutBounds().W, label.LayoutBounds().W+24; got != want {
		t.Fatalf("button width %g, want label plus padding %g", got, want)
	}
	if got := full.LayoutBounds().W; got != 300 {
		t.Fatalf("explicit fill width %g, want 300", got)
	}
}

func TestControlsKeyboardAndExternalState(t *testing.T) {
	on := ui.NewSignal(false)
	state := ui.NewSignal(ui.CheckMixed)
	mode := ui.NewSignal(0)
	tt := ui.NewTester(func() {
		ui.Column().Children(func() {
			caption(Button("Reset").OnClick(func() { on.Set(false) }), "Reset")
			caption(Checkbox(on, "Check"), "Check")
			caption(Switch(on, "Switch"), "Switch")
			caption(Toggle(on, "Toggle"), "Toggle")
			caption(TriStateCheckbox(state, "Mixed"), "Mixed")
			RadioGroup(mode, "Mode", func(item func(int, string) ui.Element) {
				caption(item(0, "First"), "First")
				caption(item(1, "Second"), "Second")
			})
		})
	}, 320, 300)
	if err := tt.Focus("Check"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeySpace)
	for _, role := range []ui.AccessRole{ui.RoleSwitch, ui.RoleToggleButton} {
		if got, ok := tt.AccessByRole(role, ""); !ok || !got.Checked {
			t.Fatalf("role %v out of sync: %+v", role, got)
		}
	}
	if err := tt.Click("Reset"); err != nil || on.Peek() {
		t.Fatalf("reset: %v", err)
	}
	if err := tt.Click("Mixed"); err != nil || state.Peek() != ui.CheckOn {
		t.Fatalf("mixed: %v", err)
	}
	if err := tt.Focus("First"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown)
	if mode.Peek() != 1 {
		t.Fatal("arrow did not select next radio")
	}
}

func TestGroupSelection(t *testing.T) {
	m := selection.New[int]()
	m.SyncDisabled([]int{0, 1, 2}, func(_ int, k int) bool { return k == 1 })
	tt := ui.NewTester(func() {
		g := CheckboxGroup(m, "Colors")
		g.Root.Children(func() {
			caption(g.Parent("All"), "All")
			caption(g.Item(0, "Red"), "Red")
			caption(g.Item(1, "Green").Disabled(true), "Green")
			caption(g.Item(2, "Blue"), "Blue")
		})
	}, 260, 240)
	if err := tt.Click("Red"); err != nil {
		t.Fatal(err)
	}
	if got, ok := tt.AccessByRole(ui.RoleCheckBox, "All"); !ok || !got.Mixed {
		t.Fatalf("expected partial: %+v", got)
	}
	if err := tt.Click("All"); err != nil || m.Set().PeekLen() != 2 || m.Set().PeekHas(1) {
		t.Fatalf("select enabled: %v %v", err, m.Set().PeekKeys())
	}
	if err := tt.Click("All"); err != nil || m.Set().PeekLen() != 0 {
		t.Fatalf("clear: %v", err)
	}
}

func TestExclusiveToggleAndAccordion(t *testing.T) {
	m := selection.New[int](selection.Options{Mode: selection.Single, DisallowEmpty: true})
	m.Sync([]int{0, 1})
	changes := 0
	tt := ui.NewTester(func() {
		ui.Column().Children(func() {
			g := ToggleGroup(m, "View", ui.Horizontal)
			g.Root.Children(func() {
				caption(g.Item(0, "A"), "A")
				caption(g.Item(1, "B").OnChange(func() { changes++ }), "B")
			})
			a := Accordion(m, "Details")
			a.Root.Children(func() {
				for i, name := range []string{"One", "Two"} {
					part := a.Item(i, name)
					caption(part.Trigger, name)
					part.Panel(func(ui.Element) { ui.Text("Panel " + name) })
				}
			})
		})
	}, 300, 300)
	if err := tt.Focus("A"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyRight)
	if !m.Set().PeekHas(0) {
		t.Fatal("focus changed selection")
	}
	tt.Key(0, ui.KeySpace)
	tt.Key(0, ui.KeySpace)
	if _, ok := tt.Find("Panel Two"); !ok || changes != 1 {
		t.Fatalf("expected one selection change and open second panel, changes=%d", changes)
	}
	if err := tt.Click("One"); err != nil {
		t.Fatal(err)
	}
	if _, ok := tt.Find("Panel Two"); ok || !m.Set().PeekHas(0) {
		t.Fatal("previous panel still open")
	}
	m.SelectOnly(1)
	tt.Frame()
	if _, ok := tt.Find("Panel Two"); !ok {
		t.Fatal("external selection lost")
	}
	if len(tt.Untracked())+len(tt.StaticEffects()) != 0 {
		t.Fatal(tt.Untracked(), tt.StaticEffects())
	}
}

func TestDisclosureAndTabs(t *testing.T) {
	open := ui.NewSignal(false)
	index := ui.NewSignal(0)
	tt := ui.NewTester(func() {
		ui.Column().Children(func() {
			c := Collapsible(open, "Options")
			caption(c.Trigger, "Options")
			c.Panel(func(ui.Element) {
				tabs := Tabs(index, "Pages")
				var first, second ui.Element
				tabs.List.Children(func() {
					first = tabs.Tab().Label("First")
					caption(first, "First")
					second = tabs.Tab().Label("Second")
					caption(second, "Second")
				})
				caption(tabs.Panel(0, first, "First"), "Page A")
				caption(tabs.Panel(1, second, "Second"), "Page B")
			})
		})
	}, 300, 300)
	if err := tt.Click("Options"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Focus("First"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(250 * time.Millisecond)
	if err := tt.Click("Second"); err != nil || index.Peek() != 1 {
		t.Fatalf("click tab: %v, selected %d", err, index.Peek())
	}
	for _, key := range []ui.Key{ui.KeySpace, ui.KeyEnter} {
		index.Set(1)
		tt.Frame()
		if err := tt.Focus("First"); err != nil {
			t.Fatal(err)
		}
		tt.Key(0, key)
		if index.Peek() != 0 {
			t.Fatalf("tab activation with %v failed", key)
		}
	}
	if err := tt.Focus("First"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyRight)
	if _, ok := tt.Find("Page B"); !ok || index.Peek() != 1 {
		t.Fatal("second page missing")
	}
	if _, ok := tt.Find("Page A"); ok {
		t.Fatal("first page still visible")
	}
	if _, ok := tt.AccessByRole(ui.RoleTabPanel, "Second"); !ok {
		t.Fatal("panel missing accessible name")
	}
}

func TestToggleGroupSignalSelectionNoLoop(t *testing.T) {
	items := []*ui.Signal[bool]{ui.NewSignal(false), ui.NewSignal(true)}
	tt := ui.NewTester(func() {
		group := ToggleGroup(ToggleSignals[int](func(i int) *ui.Signal[bool] { return items[i] }), "Style", ui.Horizontal, ToggleGroupOptions{NoLoop: true})
		group.Root.Children(func() {
			caption(group.Item(0, "Bold"), "Bold")
			caption(group.Item(1, "Italic"), "Italic")
		})
	}, 240, 90)
	defer tt.Close()
	if err := tt.Focus("Bold"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyLeft)
	if !tt.Focused("Bold") {
		t.Fatal("wrapped before first item")
	}
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeySpace)
	if !tt.Focused("Italic") || items[1].Peek() || items[0].Peek() {
		t.Fatal("selection or end boundary lost")
	}
}
