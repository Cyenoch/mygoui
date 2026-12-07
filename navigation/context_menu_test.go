package navigation

import (
	"runtime"
	"slices"
	"testing"

	"github.com/Cyenoch/mygoui/form"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestPopoverMenuKeyboardSelectionAndFocus(t *testing.T) {
	selected := ui.NewSignalFunc([]string{"name"}, slices.Equal[[]string])
	var calls int
	tt := ui.NewTester(func() {
		theme.Apply()
		anchor := ui.ButtonBase().Label("Document").Style(s.Width(140), s.Height(40))
		PopoverMenu(anchor, MenuOptions{
			Selection: MenuSelectSingle, Selected: selected,
			Sections: []MenuSectionOptions{{Items: []MenuItemOptions{
				{Key: "name", Label: "Name"},
				{Label: "Locked", Disabled: true, OnSelect: func() { t.Error("disabled item activated") }},
				{Key: "date", Label: "Date", OnSelect: func() { calls++ }},
			}}},
			OnSelect: func(string) { calls++ },
		})
	}, 400, 260)
	if err := tt.Click("Document"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Shift, ui.KeyF10)
	if !tt.HasText("Date") {
		t.Fatal("keyboard did not open the drawn menu")
	}
	tt.Key(0, ui.KeyDown)
	if runtime.GOOS == "windows" {
		// Windows drawn menus allow arrow keys onto disabled items so tooltips
		// stay reachable, leaving Enter inert until another KeyDown advances.
		tt.Key(0, ui.KeyEnter)
		if !slices.Equal(selected.Get(), []string{"name"}) || calls != 0 || !tt.HasText("Date") {
			t.Fatalf("Enter on disabled item: selection %v, callbacks %d, menu open=%v", selected.Get(), calls, tt.HasText("Date"))
		}
		tt.Key(0, ui.KeyDown)
	}
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(selected.Get(), []string{"date"}) || calls != 2 {
		t.Fatalf("selection %v, callbacks %d; want [date] and one callback per scope", selected.Get(), calls)
	}
	if tt.HasText("Date") || !tt.Focused("Document") {
		t.Fatal("choosing an item did not close the menu and restore anchor focus")
	}
	tt.Key(0, ui.KeyContextMenu)
	tt.Key(0, ui.KeyDown)
	if runtime.GOOS == "windows" {
		tt.Key(0, ui.KeyDown)
	}
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(selected.Get(), []string{"date"}) || calls != 4 {
		t.Fatalf("reselecting a single choice: selection %v, callbacks %d", selected.Get(), calls)
	}
}

func TestPopoverMenuPointerSubmenuAndDismissal(t *testing.T) {
	var chosen []string
	tt := ui.NewTester(func() {
		theme.Apply()
		anchor := ui.ButtonBase().Label("Document").Style(s.Width(140), s.Height(40))
		PopoverMenu(anchor, MenuOptions{
			Selection: MenuSelectMultiple,
			Sections: []MenuSectionOptions{{Items: []MenuItemOptions{
				{Label: "Move", Submenu: []MenuItemOptions{{Key: "folder", Label: "Folder"}}},
				{Label: "Unavailable", Disabled: true},
			}}},
			OnSelect: func(key string) { chosen = append(chosen, key) },
		})
	}, 500, 300)
	if err := tt.RightClick("Document"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Unavailable"); err != nil {
		t.Fatal(err)
	}
	if len(chosen) != 0 || !tt.HasText("Move") {
		t.Fatalf("disabled item changed the menu: choices %v", chosen)
	}
	if err := tt.Click("Move"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Folder"); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(chosen, []string{"folder"}) || tt.HasText("Move") {
		t.Fatalf("submenu choice %v; menu visible %v", chosen, tt.HasText("Move"))
	}
	if err := tt.RightClick("Document"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEscape)
	if tt.HasText("Move") || len(chosen) != 1 {
		t.Fatal("Escape did not dismiss without another activation")
	}
}

func TestContextMenuOpensAtNativeTriggerAndActivates(t *testing.T) {
	var chosen []string
	tt := ui.NewTester(func() {
		anchor := ui.ButtonBase().Label("Document").Style(s.Width(140), s.Height(60))
		anchor.Children(func() { ui.Text("Document") })
		ContextMenu(anchor, MenuOptions{
			Sections: []MenuSectionOptions{{Items: []MenuItemOptions{
				{Key: "rename", Label: "Rename"},
				{Label: "Move", Submenu: []MenuItemOptions{{Key: "folder", Label: "Folder"}}},
			}}},
			OnSelect: func(key string) { chosen = append(chosen, key) },
		})
	}, 320, 200)
	if err := tt.RightClick("Document"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("Move", "Folder"); err != nil {
		t.Fatal(err)
	}
	if len(chosen) != 1 || chosen[0] != "folder" {
		t.Fatalf("right-click selection: %v", chosen)
	}
	if err := tt.Click("Document"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyContextMenu)
	if err := tt.ChooseMenuItem("Rename"); err != nil {
		t.Fatal(err)
	}
	if len(chosen) != 2 || chosen[1] != "rename" {
		t.Fatalf("keyboard selection: %v", chosen)
	}
}

func TestContextMenuTogglesCallerSelection(t *testing.T) {
	selected := ui.NewSignalFunc[[]string](nil, slices.Equal[[]string])
	tt := ui.NewTester(func() {
		anchor := ui.ButtonBase().Label("Document").Style(s.Width(140), s.Height(60))
		ContextMenu(anchor, MenuOptions{
			Selection: MenuSelectMultiple, Selected: selected,
			Sections: []MenuSectionOptions{{Items: []MenuItemOptions{
				{Key: "pinned", Label: "Pinned"},
			}}},
		})
	}, 320, 200)
	for _, wantSelected := range []bool{true, false} {
		if err := tt.RightClick("Document"); err != nil {
			t.Fatal(err)
		}
		if err := tt.ChooseMenuItem("Pinned"); err != nil {
			t.Fatal(err)
		}
		cur := selected.Get()
		if got := len(cur) == 1 && cur[0] == "pinned"; got != wantSelected {
			t.Fatalf("selection %v, want pinned %v", cur, wantSelected)
		}
	}
}

func TestContextMenuOnInteractiveChild(t *testing.T) {
	var primary, chosen int
	tt := ui.NewTester(func() {
		anchor := ui.Column().Style(s.Width(180), s.Height(80))
		anchor.Children(func() {
			ui.ButtonBase().Label("Child").Style(s.Width(100), s.Height(40)).
				OnClick(func() { primary++ })
		})
		ContextMenu(anchor, MenuOptions{
			Sections: []MenuSectionOptions{{Items: []MenuItemOptions{
				{Label: "Open"},
				{Label: "Unavailable", Disabled: true},
				{Label: "Locked", Disabled: true, Submenu: []MenuItemOptions{{Label: "Inside"}}},
			}}},
			OnSelect: func(string) { chosen++ },
		})
	}, 320, 200)

	if err := tt.RightClick("Child"); err != nil {
		t.Fatal(err)
	}
	if primary != 0 {
		t.Fatalf("secondary click triggered primary click (%d times)", primary)
	}
	if err := tt.ChooseMenuItem("Unavailable"); err == nil {
		t.Fatal("disabled menu item was selectable")
	}
	if err := tt.ChooseMenuItem("Locked", "Inside"); err == nil {
		t.Fatal("disabled submenu was selectable")
	}
	if chosen != 0 {
		t.Fatalf("disabled item invoked %d callbacks", chosen)
	}
	if err := tt.ChooseMenuItem("Open"); err != nil {
		t.Fatal(err)
	}
	if chosen != 1 {
		t.Fatalf("right-click activation invoked %d callbacks, want 1", chosen)
	}

	if err := tt.Click("Child"); err != nil {
		t.Fatal(err)
	}
	if primary != 1 || !tt.Focused("Child") {
		t.Fatalf("primary clicks %d, child focused %v", primary, tt.Focused("Child"))
	}
	tt.Key(ui.Shift, ui.KeyF10)
	if err := tt.ChooseMenuItem("Open"); err != nil {
		t.Fatalf("Shift+F10: %v", err)
	}
	if chosen != 2 || !tt.Focused("Child") {
		t.Fatalf("keyboard activations %d, child focused %v", chosen, tt.Focused("Child"))
	}
	if err := tt.RightClick("Child"); err != nil {
		t.Fatal(err)
	}
	tt.CloseMenu()
	tt.Frame()
	if chosen != 2 {
		t.Fatalf("closing the menu invoked a callback: %d activations", chosen)
	}
}

func TestContextMenuKeepsTextSelection(t *testing.T) {
	value := ui.NewSignal("hello world")
	tt := ui.NewTester(func() {
		anchor := ui.TextInputBase(value).Element.Label("Editor").Style(s.Width(180), s.Height(40))
		ContextMenu(anchor, MenuOptions{
			Sections: []MenuSectionOptions{{Items: []MenuItemOptions{{Label: "Inspect"}}}},
		})
	}, 320, 200)

	if err := tt.Click("Editor"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	bounds, ok := tt.Find("Editor")
	if !ok {
		t.Fatal("editor not found")
	}
	tt.RightClickAt(ui.Point{X: bounds.X + 5, Y: bounds.Y + bounds.H/2})
	if !tt.Focused("Editor") {
		t.Fatal("opening the menu moved focus from the editor")
	}
	if err := tt.ChooseMenuItem("Inspect"); err != nil {
		t.Fatal(err)
	}
	tt.Type("replacement")
	if value.Get() != "replacement" {
		t.Fatalf("typing after the menu produced %q; selection was not preserved", value.Get())
	}
}

func TestContextMenuAnchorCanLeaveAndReturn(t *testing.T) {
	visible := ui.NewSignal(true)
	selected := ui.NewSignalFunc[[]string](nil, slices.Equal[[]string])
	var calls int
	tt := ui.NewTester(func() {
		ui.Show(visible.Get, func() {
			anchor := ui.ButtonBase().Label("Document").Style(s.Width(140), s.Height(60))
			ContextMenu(anchor, MenuOptions{
				Selection: MenuSelectMultiple, Selected: selected,
				Sections: []MenuSectionOptions{{Items: []MenuItemOptions{{Key: "pin", Label: "Pin"}}}},
				OnSelect: func(string) { calls++ },
			})
		})
	}, 320, 200)

	if err := tt.RightClick("Document"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("Pin"); err != nil {
		t.Fatal(err)
	}
	visible.Set(false)
	tt.Frame()
	visible.Set(true)
	tt.Frame()
	if cur := selected.Get(); len(cur) != 1 || cur[0] != "pin" {
		t.Fatalf("selection lost after rebuilding anchor: %v", cur)
	}
	if err := tt.RightClick("Document"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("Pin"); err != nil {
		t.Fatal(err)
	}
	if cur := selected.Get(); len(cur) != 0 || calls != 2 {
		t.Fatalf("selection %v, callbacks %d after anchor returned", cur, calls)
	}
}

func TestPopoverMenuShowsDescriptionAndShortcut(t *testing.T) {
	tt := ui.NewTester(func() {
		theme.Apply()
		anchor := ui.ButtonBase().Label("Document").Style(s.Width(140), s.Height(40))
		PopoverMenu(anchor, MenuOptions{Sections: []MenuSectionOptions{{Items: []MenuItemOptions{
			{Label: "Delete", Description: "Removes the file", Shortcut: "⌘⌫", Variant: MenuItemDanger},
		}}}})
	}, 400, 260)
	if err := tt.Click("Document"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Shift, ui.KeyF10)
	if !tt.HasText("Removes the file") || !tt.HasText("⌘⌫") {
		t.Fatalf("menu texts = %q, want the description and shortcut", tt.Texts())
	}
}

func TestPopoverMenuAcceleratorAndCheckable(t *testing.T) {
	var chosen string
	tt := ui.NewTester(func() {
		theme.Apply()
		anchor := ui.ButtonBase().Label("Document").Style(s.Width(140), s.Height(40))
		PopoverMenu(anchor, MenuOptions{
			Sections: []MenuSectionOptions{{Items: []MenuItemOptions{
				{Key: "dup", Label: "Duplicate", Accelerator: form.Hotkey{Mods: ui.Cmd, Key: ui.KeyD}},
				{Key: "wrap", Label: "Wrap lines", Checkable: true},
			}}},
			OnSelect: func(key string) { chosen = key },
		})
	}, 400, 260)
	if err := tt.Click("Document"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Shift, ui.KeyF10)
	dup, ok := tt.AccessByRole(ui.RoleMenuItem, "Duplicate")
	if !ok || dup.KeyShortcuts == "" {
		t.Fatalf("Duplicate item = %+v (ok=%v), want KeyShortcuts from Accelerator", dup, ok)
	}
	wrap, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, "Wrap lines")
	if !ok || wrap.Checked {
		t.Fatalf("Wrap lines item = %+v (ok=%v), want unchecked menuitemcheckbox", wrap, ok)
	}
	if err := tt.Click("Duplicate"); err != nil {
		t.Fatal(err)
	}
	if chosen != "dup" {
		t.Fatalf("chosen = %q, want dup", chosen)
	}
}
