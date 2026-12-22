package headless

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestBottomSheetTracksSafeAreaAndHandle(t *testing.T) {
	open := ui.NewSignal(true)
	index := ui.NewSignal(0)
	var panel, handle ui.Element
	tt := ui.NewTesterWith(func() {
		sheet := BottomSheet(open, DrawerOptions{SnapPoints: []float32{.5, 1}, SnapPoint: index})
		sheet.Portal(func(back, box, grip ui.Element) {
			panel = box
			handle = grip.Style(s.Size(90, 32))
			sheet.Title("Details")
			ui.Column().Style(s.Overflow(s.Scroll), s.Grow(1)).Children(func() {
				for range 24 {
					ui.Text("Content").Style(s.Height(30))
				}
			})
		})
	}, 360, 600, ui.TesterOptions{ReduceMotion: true})
	defer tt.Close()
	tt.SetInsets(20, 0, 60, 0)
	tt.Frame()
	if got := panel.Bounds(); got.H != 260 || got.Y != 280 {
		t.Fatalf("half sheet: %v", got)
	}
	if err := tt.Focus("Resize sheet"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyUp)
	if index.Peek() != 1 || panel.Bounds().Y != 20 {
		t.Fatalf("expanded %v at %v", index.Peek(), panel.Bounds())
	}
	tt.SetInsets(20, 0, 200, 0)
	tt.Frame()
	if got := panel.Bounds(); got.H != 380 || got.Y != 20 {
		t.Fatalf("keyboard overlap: %v", got)
	}
	at := handle.Bounds().Center()
	tt.Drag(at, ui.Point{X: at.X, Y: at.Y + 160})
	if index.Peek() != 0 || !open.Peek() {
		t.Fatalf("handle release: index %d, open %t", index.Peek(), open.Peek())
	}
}

func TestActionSheetRespectsRefusedDismissal(t *testing.T) {
	open := ui.NewSignal(true)
	refused := true
	calls := 0
	tt := ui.NewTester(func() {
		ActionSheet(open, "Message", DrawerOptions{OnOpenChange: func(on bool, d *ChangeDetails) {
			if !on && refused {
				d.Cancel()
			}
		}}, func(_, panel ui.Element, action func(string, func()) ui.Element) {
			panel.Style(s.Width(220))
			caption(action("Archive", func() { calls++ }), "Archive")
		})
	}, 340, 410)
	defer tt.Close()
	tt.Advance(time.Second)
	for _, locked := range []bool{true, false} {
		refused = locked
		if err := tt.Click("Archive"); err != nil {
			t.Fatal(err)
		}
		if open.Peek() != locked || locked && calls != 0 {
			t.Fatal("action did not honor the close request")
		}
	}
	if calls != 1 {
		t.Fatalf("action ran %d times", calls)
	}
}

func TestOverlayStackDismissesOneLayer(t *testing.T) {
	open, child := ui.NewSignal(true), ui.NewSignal(false)
	var stack OverlayStack
	tt := ui.NewTester(func() {
		stack = Overlays()
		Dialog(open).Portal(func(_, panel ui.Element) {
			caption := ui.Button("Options")
			Popover(child).Attach(caption, func(ui.Element) { ui.Button("Item") })
		})
	}, 320, 240)
	defer tt.Close()
	child.Set(true)
	tt.Frame()
	if stack.Depth() != 2 || !stack.DismissTop() {
		t.Fatalf("depth %d", stack.Depth())
	}
	tt.Frame()
	if !open.Peek() || child.Peek() || stack.Depth() != 1 {
		t.Fatal("dismissed the wrong layer")
	}
	if !stack.DismissTop() {
		t.Fatal("could not dismiss parent")
	}
	tt.Advance(time.Second)
	if stack.Depth() != 0 || stack.DismissTop() {
		t.Fatal("stale overlay")
	}
}

func TestFocusScopeRestoresLastAvailableMember(t *testing.T) {
	disabled := ui.NewSignal(false)
	var scope *FocusScope
	tt := ui.NewTester(func() {
		row := ui.Row()
		scope = NewFocusScope(row, ui.Horizontal)
		row.Children(func() {
			scope.Item(ui.Button("First"))
			scope.Item(ui.Button("Last").Disabled(disabled))
		})
		ui.Button("Outside")
	}, 320, 240)
	defer tt.Close()
	for _, name := range []string{"Last", "Outside"} {
		if err := tt.Focus(name); err != nil {
			t.Fatal(err)
		}
	}
	if !scope.Restore() || !tt.Focused("Last") {
		t.Fatal("lost last focus")
	}
	if err := tt.Focus("Outside"); err != nil {
		t.Fatal(err)
	}
	disabled.Set(true)
	tt.Frame()
	if !scope.Restore() || !tt.Focused("First") {
		t.Fatal("did not skip disabled control")
	}
}

func TestFloatingPanelConstrainedAndRestored(t *testing.T) {
	open := ui.NewSignal(true)
	preferred := ui.NewSignal(ui.Rect{X: 90, Y: 80, W: 260, H: 160})
	var box, move, resize ui.Element
	tt := ui.NewTesterWith(func() {
		panel := FloatingPanel(open, preferred, ui.Size{Width: 150, Height: 100})
		panel.Portal(func(root, grip, edge ui.Element) {
			box = root
			move = grip.Style(s.Height(30))
			resize = edge.Style(s.Size(25), s.Position(s.Absolute), s.Right(0), s.Bottom(0))
		})
	}, 500, 400, ui.TesterOptions{ReduceMotion: true})
	defer tt.Close()
	if box.Bounds() != preferred.Peek() {
		t.Fatalf("initial rectangle %v", box.Bounds())
	}
	tt.Drag(move.Bounds().Center(), ui.Point{X: 470, Y: 380})
	if got := box.Bounds(); got.X+got.W != 500 || got.Y+got.H != 400 {
		t.Fatalf("move outside viewport: %v", got)
	}
	at := resize.Bounds().Center()
	tt.Drag(at, ui.Point{X: at.X - 60, Y: at.Y - 30})
	saved := preferred.Peek()
	if saved.W != 200 || saved.H != 130 {
		t.Fatalf("resize: %v", saved)
	}
	tt.Resize(140, 90)
	tt.Frame()
	if got := box.Bounds(); got.W > 140 || got.H > 90 || got.X < 0 || got.Y < 0 {
		t.Fatalf("small window: %v", got)
	}
	at = move.Bounds().Center()
	tt.Press(at, 0)
	tt.MoveTo(ui.Point{X: at.X + 30, Y: at.Y})
	tt.Key(0, ui.KeyEscape)
	tt.Release(at)
	tt.Resize(500, 400)
	tt.Frame()
	if box.Bounds() != saved {
		t.Fatalf("lost preferred bounds: %v", box.Bounds())
	}
}

func TestQuickPreviewTracksSelection(t *testing.T) {
	keys := ui.NewSignalFunc([]string{"One", "Two"}, nil)
	selected, open := ui.NewSignal("One"), ui.NewSignal(false)
	tt := ui.NewTester(func() {
		anchor := ui.Column().Focusable().Label("Documents")
		QuickPreview(anchor, keys.Get, selected, open, func(panel ui.Element, key string) {
			panel.Label("Preview")
			ui.Text(key)
		})
	}, 360, 300)
	defer tt.Close()
	if err := tt.Focus("Documents"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeySpace)
	if !open.Peek() || !tt.HasExactText("One") {
		t.Fatal("preview did not open")
	}
	tt.Key(0, ui.KeyRight)
	if selected.Peek() != "Two" || !tt.HasExactText("Two") {
		t.Fatal("preview did not follow selection")
	}
	keys.Set([]string{"One"})
	tt.Advance(time.Second)
	if open.Peek() || !tt.Focused("Documents") {
		t.Fatalf("removed item did not close and restore focus: %v", tt.Texts())
	}
}

func TestQuickPreviewChildActivation(t *testing.T) {
	open := ui.NewSignal(false)
	hits := 0
	tt := ui.NewTester(func() {
		anchor := ui.Column().Focusable().Label("Files")
		QuickPreview(anchor, func() []string { return []string{"file"} }, ui.NewSignal("file"), open, func(panel ui.Element, key string) {
			ui.Button("Save").OnClick(func() { hits++ })
		})
	}, 360, 300)
	defer tt.Close()
	if err := tt.Focus("Files"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeySpace)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeySpace)
	if hits != 1 || !open.Peek() {
		t.Fatalf("hits %d, open %v", hits, open.Peek())
	}
}
