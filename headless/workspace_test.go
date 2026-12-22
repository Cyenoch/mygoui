package headless

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestWorkspaceResizingAndCompactDrawer(t *testing.T) {
	left, right := ui.NewSignal[float32](200), ui.NewSignal[float32](180)
	hidden, open := ui.NewSignal(false), ui.NewSignal(false)
	mounts := 0
	tt := ui.NewTesterWith(func() {
		Workspace(WorkspaceOptions{
			Navigation:    NavigationOptions{Pane: PaneOptions{Width: left}, CompactDrawer: open},
			InspectorPane: PaneOptions{Width: right, Collapsed: hidden, Reset: 190},
			Sidebar:       func() { ui.Button("Folders") },
			Content:       func() { mounts++; ui.Text("Editor") },
			Inspector:     func() { ui.Button("Metadata") },
		})
	}, 960, 400, ui.TesterOptions{ReduceMotion: true})
	defer tt.Close()
	tt.Frame()
	tt.Drag(ui.Point{X: 200, Y: 130}, ui.Point{X: 234, Y: 130})
	tt.Drag(ui.Point{X: 780, Y: 130}, ui.Point{X: 750, Y: 130})
	if left.Peek() != 234 || right.Peek() != 210 {
		t.Fatalf("drag sizes %v, %v", left.Peek(), right.Peek())
	}
	tt.Key(0, ui.KeyLeft)
	if right.Peek() != 220 {
		t.Fatalf("inspector key width %v", right.Peek())
	}
	point := ui.Point{X: 740, Y: 130}
	tt.PressButton(point, 0, 2)
	tt.ReleaseButton(point, 0)
	if right.Peek() != 190 {
		t.Fatalf("reset width %v", right.Peek())
	}
	hidden.Set(true)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleSplitter, "Inspector divider"); ok {
		t.Fatal("collapsed inspector still accessible")
	}
	tt.Resize(560, 400)
	tt.Frame()
	if _, ok := tt.Find("Folders"); ok {
		t.Fatal("sidebar remained inline")
	}
	open.Set(true)
	tt.Advance(time.Second)
	if _, ok := tt.Find("Folders"); !ok {
		t.Fatal("drawer did not open")
	}
	tt.Key(0, ui.KeyEscape)
	if open.Peek() {
		t.Fatal("Escape did not dismiss drawer")
	}
	open.Set(true)
	tt.Frame()
	tt.Resize(960, 400)
	hidden.Set(false)
	tt.Advance(time.Second)
	if open.Peek() || mounts != 1 || left.Peek() != 234 || right.Peek() != 190 {
		t.Fatalf("restore drawer=%v mounts=%d widths=%v/%v", open.Peek(), mounts, left.Peek(), right.Peek())
	}
	if len(tt.Untracked())+len(tt.StaticEffects()) != 0 {
		t.Fatalf("bindings %v %v", tt.Untracked(), tt.StaticEffects())
	}
}

func TestWorkspaceResizableGroup(t *testing.T) {
	a, b := ui.NewSignal[float32](140), ui.NewSignal[float32](200)
	var end ui.Element
	tt := ui.NewTester(func() {
		ResizableGroup(false, []ResizablePanel{
			{Size: a, Min: 100, Content: func() { ui.Text("Files") }},
			{Size: b, Min: 120, Content: func() { ui.Text("Preview") }},
		}, 110, func() { end = ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)) })
	}, 600, 250)
	defer tt.Close()
	tt.Frame()
	tt.Drag(ui.Point{X: 341, Y: 80}, ui.Point{X: 391, Y: 80})
	if b.Peek() != 250 || a.Peek() != 140 {
		t.Fatalf("inner drag %v/%v", a.Peek(), b.Peek())
	}
	tt.Drag(ui.Point{X: 140, Y: 80}, ui.Point{X: 540, Y: 80})
	if a.Peek() != 368 || end.LayoutBounds().W != 110 {
		t.Fatalf("remaining minimum lost: %v, %v", a.Peek(), end.LayoutBounds())
	}
}

func TestWorkspaceSidebarTypeAhead(t *testing.T) {
	selected := ui.NewSignal("Inbox")
	tt := ui.NewTester(func() {
		nav := Sidebar(selected, "Mail")
		nav.Root.Children(func() {
			for _, name := range []string{"Inbox", "Drafts", "Done", "Later"} {
				nav.Item(name, name, SidebarItemOptions{Disabled: func() bool { return name == "Drafts" }}).Children(func() { ui.Text(name) })
			}
		})
	}, 240, 260)
	defer tt.Close()
	if err := tt.Focus("Mail"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyD)
	if selected.Peek() != "Done" {
		t.Fatal(selected.Peek())
	}
	tt.Advance(2 * time.Second)
	tt.Key(0, ui.KeyL)
	if selected.Peek() != "Later" {
		t.Fatal(selected.Peek())
	}
}

func TestWorkspaceInspectorLocalRTL(t *testing.T) {
	width := ui.NewSignal[float32](200)
	tt := ui.NewTester(func() {
		ui.Column().Direction(ui.RightToLeft).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			Inspector(PaneOptions{Width: width}, func() { ui.Text("Document") }, func() { ui.Text("Properties") })
		})
	}, 780, 300)
	defer tt.Close()
	tt.Frame()
	tt.Drag(ui.Point{X: 200, Y: 120}, ui.Point{X: 225, Y: 120})
	if width.Peek() != 225 {
		t.Fatalf("RTL drag width %v", width.Peek())
	}
	tt.Key(0, ui.KeyLeft)
	if width.Peek() != 215 {
		t.Fatalf("RTL key width %v", width.Peek())
	}
	checkDivider := func(now, min, max float64, value string) {
		t.Helper()
		node, ok := tt.AccessByRole(ui.RoleSplitter, "Inspector divider")
		if !ok || node.Now != now || node.Min != min || node.Max != max || node.Value != value {
			t.Fatalf("expected %v in [%v, %v], got %v in [%v, %v] with value %q", now, min, max, node.Now, node.Min, node.Max, node.Value)
		}
	}
	checkDivider(565, 460, 600, "565")
	tt.Resize(600, 300)
	tt.Frame()
	checkDivider(385, 360, 420, "385")
	if len(tt.Untracked())+len(tt.StaticEffects()) != 0 {
		t.Fatalf("bindings %v %v", tt.Untracked(), tt.StaticEffects())
	}
}

func TestWorkspaceDrawerRTL(t *testing.T) {
	for _, scope := range []string{"window", "local", "compact"} {
		t.Run(scope, func(t *testing.T) {
			open := ui.NewSignal(false)
			width := float32(960)
			if scope == "compact" {
				width = 560
			}
			tt := ui.NewTesterWith(func() {
				parent := ui.Column().Style(workspaceFill)
				if scope == "local" {
					parent.Direction(ui.RightToLeft)
				}
				parent.Children(func() {
					NavigationSplitView(NavigationOptions{CompactDrawer: open},
						func() { ui.Box().Label("Folders").Style(workspaceFill) }, func() { ui.Text("Editor") })
				})
			}, width, 400, ui.TesterOptions{ReduceMotion: true})
			defer tt.Close()
			if scope != "local" {
				tt.SetDirection(ui.RightToLeft)
			}
			tt.Resize(560, 400)
			tt.Frame()
			open.Set(true)
			tt.Advance(time.Second)
			if r, ok := tt.Find("Folders"); !ok || r.X != 280 || r.W != 280 {
				t.Fatalf("expected drawer on the right, got %v", r)
			}
		})
	}
}

func TestWorkspaceInitialDrawer(t *testing.T) {
	for _, tc := range []struct {
		name            string
		window          float32
		open, collapsed bool
	}{
		{"narrow container", 950, true, false},
		{"collapsed sidebar", 500, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open, collapsed := ui.NewSignal(tc.open), ui.NewSignal(tc.collapsed)
			width := ui.NewSignal[float32](500)
			tt := ui.NewTesterWith(func() {
				ui.Column().Style(s.Width(width), s.Height(s.Fill)).Children(func() {
					NavigationSplitView(NavigationOptions{CompactDrawer: open, Pane: PaneOptions{Collapsed: collapsed}},
						func() { ui.Button("Folders") }, func() { ui.Text("Editor") })
				})
			}, tc.window, 400, ui.TesterOptions{ReduceMotion: true})
			defer tt.Close()
			check := func(want bool) {
				t.Helper()
				tt.Advance(time.Second)
				if _, visible := tt.Find("Folders"); visible != want || open.Peek() != want {
					t.Fatalf("want drawer %v, got open=%v visible=%v", want, open.Peek(), visible)
				}
			}
			check(tc.open)
			collapsed.Set(!tc.collapsed)
			check(!tc.open)
			open.Set(true)
			check(true)
			tt.Resize(950, 400)
			width.Set(900)
			tt.Frame()
			width.Set(500)
			check(false)
		})
	}
}
