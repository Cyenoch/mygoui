package headless_test

import (
	"slices"
	"testing"
	"time"

	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func menuAssertFocus(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	if !tt.Focused(name) {
		t.Fatalf("expected focus on %q", name)
	}
}

func menuAssertCleanReactive(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if got := tt.Untracked(); len(got) != 0 {
		t.Errorf("untracked reads: %v", got)
	}
	if got := tt.OwnedWrites(); len(got) != 0 {
		t.Errorf("owned writes: %v", got)
	}
	if got := tt.StaticEffects(); len(got) != 0 {
		t.Errorf("static effects: %v", got)
	}
}

func TestMenuBehaviorAndGroups(t *testing.T) {
	open := ui.NewSignal(false)
	wrap := ui.NewSignal(false)
	theme := ui.NewSignal("light")
	var events []string

	tt := ui.NewTester(func() {
		ui.Column().Style(s.Padding(16), s.Align(s.Start)).Children(func() {
			m := headless.Menu(open, "Actions")
			m.Trigger.Children(func() { ui.Text("Actions") })
			m.Popup(func(panel ui.Element) {
				m.Item("Copy").OnClick(func() { events = append(events, "Copy") }).Children(func() { ui.Text("Copy") })
				m.Item("Delete").Disabled(true).Children(func() { ui.Text("Delete") })
				m.LinkItem("Docs").OnClick(func() { events = append(events, "Docs") }).Children(func() { ui.Text("Docs") })
				m.Separator()
				m.Group(func(g ui.Element) {
					m.GroupLabel(g, "View")
					m.CheckItem(wrap, "Wrap").KeepOpen().Children(func() { ui.Text("Wrap") })
				})
				m.RadioGroup(func(g ui.Element) {
					m.GroupLabel(g, "Theme")
					m.RadioItem(theme, "light", "Light").KeepOpen().Children(func() { ui.Text("Light") })
					m.RadioItem(theme, "dark", "Dark").KeepOpen().Children(func() { ui.Text("Dark") })
				})
			})
		})
	}, 400, 400)
	defer tt.Close()

	// Keyboard open moves focus to first enabled item.
	if err := tt.Focus("Actions"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown)
	if !open.Peek() {
		t.Fatal("Down did not open menu")
	}
	menuAssertFocus(t, tt, "Copy")
	if _, ok := tt.AccessByRole(ui.RoleGroup, "View"); !ok {
		t.Fatal("group has no accessible name")
	}

	if info, ok := tt.AccessByRole(ui.RoleMenuButton, "Actions"); !ok || !info.Expanded {
		t.Fatalf("unexpected trigger access info: ok=%v %+v", ok, info)
	}

	// Arrow skips disabled item and enters vertical Group seamlessly.
	tt.Key(0, ui.KeyDown)
	menuAssertFocus(t, tt, "Docs")
	tt.Key(0, ui.KeyDown)
	menuAssertFocus(t, tt, "Wrap")

	// CheckItem with KeepOpen toggles while keeping menu open and focused.
	tt.Key(0, ui.KeySpace)
	if !wrap.Peek() || !open.Peek() {
		t.Fatalf("expected wrap=true and open=true, got wrap=%v open=%v", wrap.Peek(), open.Peek())
	}
	menuAssertFocus(t, tt, "Wrap")

	// RadioItem with KeepOpen updates value without closing.
	tt.Key(0, ui.KeyDown)
	menuAssertFocus(t, tt, "Light")
	tt.Key(0, ui.KeyDown)
	menuAssertFocus(t, tt, "Dark")
	tt.Key(0, ui.KeyEnter)
	if theme.Peek() != "dark" || !open.Peek() {
		t.Fatalf("expected theme=dark open=true, got theme=%q open=%v", theme.Peek(), open.Peek())
	}

	// Home/End and activating LinkItem closes menu and runs handler.
	tt.Key(0, ui.KeyHome)
	menuAssertFocus(t, tt, "Copy")
	tt.Key(0, ui.KeyDown)
	menuAssertFocus(t, tt, "Docs")
	tt.Key(0, ui.KeyEnter)
	if open.Peek() || !slices.Equal(events, []string{"Docs"}) {
		t.Fatalf("expected closed and [Docs], got open=%v events=%v", open.Peek(), events)
	}
	menuAssertFocus(t, tt, "Actions")

	// Verify RoleMenuItem access info inside RoleGroup keeps PosInSet.
	tt.Click("Actions")
	if info, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, "Wrap"); !ok || !info.Checked {
		t.Fatalf("unexpected check item access info: ok=%v %+v", ok, info)
	}
	if info, ok := tt.AccessByRole(ui.RoleMenuItemRadio, "Dark"); !ok || !info.Checked {
		t.Fatalf("unexpected radio item access info: ok=%v %+v", ok, info)
	}
	tt.Key(0, ui.KeyEscape)
	if open.Peek() {
		t.Fatal("Escape did not close menu")
	}
	menuAssertCleanReactive(t, tt)
}

func TestMenuSubmenuCloseParentOnEsc(t *testing.T) {
	open := ui.NewSignal(false)
	var picked string
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Padding(16), s.Align(s.Start)).Children(func() {
			m := headless.Menu(open, "File", headless.MenuOptions{CloseParentOnEsc: true})
			m.Trigger.Children(func() { ui.Text("File") })
			m.Popup(func(panel ui.Element) {
				m.Item("Open").Children(func() { ui.Text("Open") })
				sub := m.Submenu("Export")
				sub.Trigger.Children(func() { ui.Text("Export") })
				sub.Popup(func(subPanel ui.Element) {
					sub.Item("PDF").OnClick(func() { picked = "PDF" }).Children(func() { ui.Text("PDF") })
				})
			})
		})
	}, 400, 400)
	defer tt.Close()

	if err := tt.Focus("File"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown)
	menuAssertFocus(t, tt, "Open")
	tt.Key(0, ui.KeyDown)
	menuAssertFocus(t, tt, "Export")
	tt.Key(0, ui.KeyRight)
	menuAssertFocus(t, tt, "PDF")

	// Escape closes both submenu and root menu when CloseParentOnEsc is true.
	tt.Key(0, ui.KeyEscape)
	if open.Peek() || tt.HasText("PDF") || tt.HasText("Export") {
		t.Fatalf("expected entire menu tree closed, open=%v", open.Peek())
	}
	menuAssertFocus(t, tt, "File")

	// Choosing a submenu leaf item closes the entire tree.
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEnter)
	if open.Peek() || picked != "PDF" {
		t.Fatalf("expected closed and PDF picked, open=%v picked=%q", open.Peek(), picked)
	}
	menuAssertCleanReactive(t, tt)
}

func TestMenuSubmenuDefaultEscClosesOnlySubmenu(t *testing.T) {
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Padding(16), s.Align(s.Start)).Children(func() {
			m := headless.Menu(open, "File")
			m.Trigger.Children(func() { ui.Text("File") })
			m.Popup(func(panel ui.Element) {
				sub := m.Submenu("Share")
				sub.Trigger.Children(func() { ui.Text("Share") })
				sub.Popup(func(subPanel ui.Element) {
					sub.Item("Mail").Children(func() { ui.Text("Mail") })
				})
			})
		})
	}, 400, 400)
	defer tt.Close()

	if err := tt.Focus("File"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyRight)
	menuAssertFocus(t, tt, "Mail")

	tt.Key(0, ui.KeyEscape)
	if !open.Peek() || tt.HasText("Mail") {
		t.Fatalf("expected root menu open and submenu closed, open=%v", open.Peek())
	}
	menuAssertFocus(t, tt, "Share")
	tt.Key(0, ui.KeyEscape)
	if open.Peek() {
		t.Fatal("second Escape did not close root menu")
	}
	menuAssertCleanReactive(t, tt)
}

func TestMenuOnAndContextMenu(t *testing.T) {
	menuOpen := ui.NewSignal(false)
	ctxOpen := ui.NewSignal(false)
	var log []string

	tt := ui.NewTester(func() {
		ui.Column().Style(s.Padding(16), s.Gap(12), s.Align(s.Start)).Children(func() {
			custom := ui.ButtonBase().Label("Split")
			custom.Children(func() { ui.Text("Split") })
			m := headless.MenuOn(custom, menuOpen)
			m.Popup(func(panel ui.Element) {
				m.Item("Save As").OnClick(func() { log = append(log, "Save As") }).Children(func() { ui.Text("Save As") })
			})

			area := ui.Box().Focusable().Label("Canvas").Style(s.Width(200), s.Height(100))
			cm := headless.ContextMenu(area, ctxOpen)
			cm.Popup(func(panel ui.Element) {
				cm.Item("Paste").OnClick(func() { log = append(log, "Paste") }).Children(func() { ui.Text("Paste") })
			})
		})
	}, 400, 400)
	defer tt.Close()

	tt.Click("Split")
	if !menuOpen.Peek() {
		t.Fatal("MenuOn did not open")
	}
	tt.Click("Save As")
	if menuOpen.Peek() || !slices.Equal(log, []string{"Save As"}) {
		t.Fatalf("unexpected MenuOn result: open=%v log=%v", menuOpen.Peek(), log)
	}

	// Context menu opens on right-click at pointer.
	tt.RightClickAt(ui.Point{X: 80, Y: 100})
	if !ctxOpen.Peek() {
		t.Fatal("right click did not open context menu")
	}
	if r, ok := tt.Find("Paste"); !ok || r.X < 80 || r.Y < 100 {
		t.Fatalf("context menu item not positioned at pointer: ok=%v rect=%v", ok, r)
	}
	tt.Click("Paste")
	if ctxOpen.Peek() || !slices.Equal(log, []string{"Save As", "Paste"}) {
		t.Fatalf("unexpected ContextMenu result: open=%v log=%v", ctxOpen.Peek(), log)
	}

	// Context menu opens on Shift+F10 and focuses first item.
	if err := tt.Focus("Canvas"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Shift, ui.KeyF10)
	if !ctxOpen.Peek() {
		t.Fatal("Shift+F10 did not open context menu")
	}
	menuAssertFocus(t, tt, "Paste")
	canvas, _ := tt.Find("Canvas")
	if r, ok := tt.Find("Paste"); !ok || r.X != canvas.X || r.Y != canvas.Y+32 {
		t.Fatalf("keyboard menu at %v, expected canvas start at %v", r, canvas)
	}
	tt.Key(0, ui.KeyEscape)
	if ctxOpen.Peek() {
		t.Fatal("Escape did not close context menu")
	}
	menuAssertCleanReactive(t, tt)
}

func TestMenuMotionAndExitFocus(t *testing.T) {
	open := ui.NewSignal(false)
	var panel ui.Element
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Size(180), s.Background(s.RGB(0, 0, 0))).Children(func() {
			menu := headless.Menu(open, "Actions")
			menu.Trigger.Style(s.Width(80), s.Height(30))
			menu.Popup(func(el ui.Element) {
				panel = el.Style(s.Size(80), s.Background(s.RGB(255, 255, 255)))
				menu.Item("Copy").Style(s.Height(20))
			})
		})
	}, 180, 180)
	defer tt.Close()
	if err := tt.Focus("Actions"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown)
	menuAssertFocus(t, tt, "Copy")
	center := panel.LayoutBounds().Center()
	brightness := func() uint8 { return tt.Image().RGBAAt(int(center.X), int(center.Y)).R }
	tt.Advance(40 * time.Millisecond)
	enter := brightness()
	tt.Advance(200 * time.Millisecond)
	if full := brightness(); enter == 0 || enter >= full || full != 255 {
		t.Fatalf("menu entry brightness %d -> %d", enter, full)
	}
	tt.Key(0, ui.KeyEscape)
	menuAssertFocus(t, tt, "Actions")
	if open.Peek() || tt.HasText("Copy") {
		t.Fatal("closing menu still exposes its items")
	}
	tt.Advance(32 * time.Millisecond)
	exit := brightness()
	tt.Advance(200 * time.Millisecond)
	if gone := brightness(); exit == 255 || exit <= gone || gone != 0 {
		t.Fatalf("menu exit brightness %d -> %d", exit, gone)
	}
	menuAssertCleanReactive(t, tt)
}

func TestMenuRadioRowHorizontalNavigation(t *testing.T) {
	open := ui.NewSignal(false)
	mode := ui.NewSignal("auto")
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Padding(16), s.Align(s.Start)).Children(func() {
			m := headless.Menu(open, "Options")
			m.Trigger.Children(func() { ui.Text("Options") })
			m.Popup(func(panel ui.Element) {
				m.Item("Top").Children(func() { ui.Text("Top") })
				m.RadioRow("Theme", func(row ui.Element) {
					m.RadioItem(mode, "light", "Light").KeepOpen().Children(func() { ui.Text("Light") })
					m.RadioItem(mode, "dark", "Dark").KeepOpen().Children(func() { ui.Text("Dark") })
					m.RadioItem(mode, "auto", "Auto").KeepOpen().Children(func() { ui.Text("Auto") })
				})
				m.Item("Bottom").Children(func() { ui.Text("Bottom") })
			})
		})
	}, 400, 400)
	defer tt.Close()

	if err := tt.Focus("Options"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown)
	menuAssertFocus(t, tt, "Top")
	// Down enters RadioRow at its checked item ("Auto").
	tt.Key(0, ui.KeyDown)
	menuAssertFocus(t, tt, "Auto")
	// Right wraps to "Light".
	tt.Key(0, ui.KeyRight)
	menuAssertFocus(t, tt, "Light")
	tt.Key(0, ui.KeySpace)
	if mode.Peek() != "light" || !open.Peek() {
		t.Fatalf("expected mode=light open=true, got %q %v", mode.Peek(), open.Peek())
	}
	tt.Key(0, ui.KeyDown)
	menuAssertFocus(t, tt, "Bottom")
	menuAssertCleanReactive(t, tt)
}
