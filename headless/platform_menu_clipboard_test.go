package headless

import (
	"errors"
	"slices"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
)

func TestNormalizeMenuItems(t *testing.T) {
	input := []*mygo.MenuItem{
		nil,
		mygo.Separator(),
		{ID: "hidden", Label: "Hidden", Hidden: true},
		mygo.Separator(),
		{ID: "open", Label: "Open"},
		mygo.Separator(),
		mygo.Separator(),
		{ID: "empty-sub", Label: "Empty", Type: mygo.MenuItemSubmenu, Submenu: []*mygo.MenuItem{
			{ID: "h1", Label: "H1", Hidden: true},
			mygo.Separator(),
		}},
		{ID: "recent", Label: "Open Recent", Role: mygo.RoleOpenRecent, Type: mygo.MenuItemSubmenu},
		{ID: "tools", Label: "Tools", Submenu: []*mygo.MenuItem{
			mygo.Separator(),
			{ID: "lint", Label: "Lint"},
			mygo.Separator(),
		}},
		mygo.Separator(),
	}

	got := NormalizeMenuItems(input)
	if len(got) != 4 {
		t.Fatalf("expected 4 normalized top-level items, got %d: %+v", len(got), got)
	}
	if got[0].ID != "open" || got[1].Type != mygo.MenuItemSeparator || got[2].ID != "recent" || got[3].ID != "tools" {
		t.Fatalf("unexpected normalized order: %s, %s, %s, %s", got[0].ID, got[1].Type, got[2].ID, got[3].ID)
	}
	if len(got[3].Submenu) != 1 || got[3].Submenu[0].ID != "lint" {
		t.Fatalf("expected submenu separators to be collapsed, got %+v", got[3].Submenu)
	}
	// Input slice must not be mutated.
	if len(input[9].Submenu) != 3 {
		t.Fatalf("input submenu was mutated: %+v", input[9].Submenu)
	}
}

func TestSyncMenuActionsWritesLabelsAndBooleanDiffs(t *testing.T) {
	menu := mygo.NewMenu([]*mygo.MenuItem{
		{ID: "save", Label: "Save"},
		{ID: "wrap", Label: "Word Wrap", Type: mygo.MenuItemCheckbox},
	})
	enabled := false
	checked := true
	label := "Save*"
	actions := []MenuAction{
		{ID: "save", Enabled: func() bool { return enabled }, Label: func() string { return label }},
		{ID: "wrap", Checked: func() bool { return checked }},
		{ID: "missing", Enabled: func() bool { return true }},
	}

	if n := SyncMenuActions(menu, actions); n != 3 {
		t.Fatalf("expected 3 updates on first sync, got %d", n)
	}
	if n := SyncMenuActions(menu, actions); n != 1 {
		t.Fatalf("expected only the label write when state unchanged, got %d", n)
	}
	if menu.ItemByID("save").IsEnabled() || !menu.ItemByID("wrap").IsChecked() || menu.ItemByID("save").Label != "Save*" {
		t.Fatal("menu item state did not reflect synced actions")
	}
}

func TestNormalizeFilePaths(t *testing.T) {
	if _, err := NormalizeFilePaths(nil); err == nil {
		t.Fatal("expected error for empty path list")
	}
	if _, err := NormalizeFilePaths([]string{"relative/file.txt"}); err == nil {
		t.Fatal("expected error for relative path")
	}
	if _, err := NormalizeFilePaths([]string{"/tmp/bad\x00file"}); err == nil {
		t.Fatal("expected error for NUL byte")
	}
	got, err := NormalizeFilePaths([]string{"/tmp/a/../b.txt", "/tmp/b.txt", "/tmp/c.txt/"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !slices.Equal(got, []string{"/tmp/b.txt", "/tmp/c.txt"}) {
		t.Fatalf("unexpected normalized paths: %v", got)
	}
}

type fakeTransferClipboard struct {
	data transfer.Data
}

func (f *fakeTransferClipboard) Formats() []transfer.Format { return f.data.Formats() }
func (f *fakeTransferClipboard) ReadData(formats []transfer.Format) (transfer.Data, error) {
	if len(formats) == 0 {
		return f.data, nil
	}
	return f.data.Materialize(formats)
}
func (f *fakeTransferClipboard) WriteData(data transfer.Data, _ bool, released func()) error {
	f.data = data.Snapshot()
	if released != nil {
		released()
	}
	return nil
}

func TestFileClipboardCutCopyPasteAndExternalChange(t *testing.T) {
	fake := &fakeTransferClipboard{}
	fc := NewFileClipboard(fake)

	if err := fc.CutFiles("/tmp/a.txt", "/tmp/dir/../b.txt", "/tmp/a.txt"); err != nil {
		t.Fatalf("CutFiles: %v", err)
	}
	if !fc.IsCut("/tmp/b.txt") || !slices.Equal(fc.PendingCut(), []string{"/tmp/a.txt", "/tmp/b.txt"}) {
		t.Fatalf("unexpected pending cut: %v", fc.PendingCut())
	}

	paste, err := fc.TakePaste()
	if err != nil {
		t.Fatalf("TakePaste: %v", err)
	}
	if !paste.Cut || !slices.Equal(paste.Paths, []string{"/tmp/a.txt", "/tmp/b.txt"}) {
		t.Fatalf("expected cut paste result, got %+v", paste)
	}
	// Consumed cut should clear pending state.
	if len(fc.PendingCut()) != 0 {
		t.Fatalf("expected pending cut to be cleared after TakePaste, got %v", fc.PendingCut())
	}

	// External clipboard overwrite invalidates cut even without NotifyClipboardChanged.
	if err := fc.CutFiles("/tmp/one.txt"); err != nil {
		t.Fatalf("CutFiles: %v", err)
	}
	other, _ := transfer.FileData("/tmp/other.txt")
	_ = fake.WriteData(other, false, nil)
	paste, err = fc.TakePaste()
	if err != nil || paste.Cut || !slices.Equal(paste.Paths, []string{"/tmp/other.txt"}) {
		t.Fatalf("expected mismatch to suppress Cut flag, got %+v err=%v", paste, err)
	}

	// NotifyClipboardChanged also invalidates pending cut immediately.
	if err := fc.CutFiles("/tmp/two.txt"); err != nil {
		t.Fatalf("CutFiles: %v", err)
	}
	fc.NotifyClipboardChanged()
	if fc.IsCut("/tmp/two.txt") {
		t.Fatal("expected NotifyClipboardChanged to clear cut intent")
	}

	// Empty / non-file clipboard returns (nil, nil).
	_ = fake.WriteData(transfer.TextData("plain text"), false, nil)
	if files, err := fc.ReadFiles(); err != nil || files != nil {
		t.Fatalf("expected (nil, nil) for text clipboard, got %v err=%v", files, err)
	}

	// CopyFiles works via UIClipboardAdapter with ui.Tester without touching OS clipboard.
	var testerCB ui.Clipboard
	tester := ui.NewTesterWith(func() {
		testerCB = ui.Current().Clipboard()
	}, 100, 60, ui.TesterOptions{ReduceMotion: true})
	_ = tester
	uiFC := NewFileClipboard(UIClipboardAdapter(testerCB))
	if err := uiFC.CopyFiles("/tmp/from-tester.txt"); err != nil {
		t.Fatalf("CopyFiles via ui.Tester: %v", err)
	}
	gotFiles, err := uiFC.ReadFiles()
	if err != nil || !slices.Equal(gotFiles, []string{"/tmp/from-tester.txt"}) {
		t.Fatalf("ReadFiles via ui.Tester: got=%v err=%v", gotFiles, err)
	}
}

type changingClipboard struct {
	fakeTransferClipboard
	afterRead func()
}

func (cb *changingClipboard) ReadData(formats []transfer.Format) (transfer.Data, error) {
	data, err := cb.fakeTransferClipboard.ReadData(formats)
	cb.afterRead()
	return data, err
}

func TestFileClipboardPasteDuringNewCut(t *testing.T) {
	cb := &changingClipboard{}
	fc := NewFileClipboard(cb)
	if err := fc.CopyFiles("/tmp/file"); err != nil {
		t.Fatal(err)
	}
	cb.afterRead = func() {
		if err := fc.CutFiles("/tmp/file"); err != nil {
			t.Fatal(err)
		}
	}
	if paste, err := fc.TakePaste(); !errors.Is(err, mygo.ErrClipboardChanged) || paste.Cut || !fc.IsCut("/tmp/file") {
		t.Fatalf("stale paste consumed a new cut: %+v, %v", paste, err)
	}
}

func TestFileClipboardUnavailableUIClipboard(t *testing.T) {
	fc := NewFileClipboard(UIClipboardAdapter(ui.Clipboard{}))
	if err := fc.CutFiles("/tmp/file"); err == nil || len(fc.PendingCut()) != 0 {
		t.Fatal("unavailable clipboard accepted cut")
	}
}

func TestSyncMenuActionsConcurrentSetLabel(t *testing.T) {
	menu := mygo.NewMenu([]*mygo.MenuItem{{ID: "save", Label: "Save"}})
	item := menu.ItemByID("save")
	actions := []MenuAction{{ID: "save", Label: func() string { return "Save" }}}
	done := make(chan struct{})
	go func() {
		defer close(done)
		for range 1000 {
			item.SetLabel("Save as")
		}
	}()
	for range 1000 {
		SyncMenuActions(menu, actions)
	}
	<-done
	item.SetLabel("Save as")
	SyncMenuActions(menu, actions)
	if item.Label != "Save" {
		t.Fatal("sync failed to restore externally changed label")
	}
}
