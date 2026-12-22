package headless_test

import (
	"slices"
	"testing"
	"time"

	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestNavigationStackInteractiveBack(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		router := ui.NewRouter("/notes")
		block := ui.NewSignal(false)
		attempts := 0
		var stack headless.NavigationStackParts
		tt := ui.NewTesterWith(func() {
			stack = headless.NavigationStack(router, "History", func(r *ui.Route) {
				r.Title(r.Path())
				r.PreventPop(block)
				r.OnPopAttempt(func() { attempts++ })
				ui.Text("Page " + r.Path())
			})
		}, 400, 240, ui.TesterOptions{ReduceMotion: reduced})
		t.Cleanup(func() { tt.Close(); assertCleanReactivity(t, tt) })
		router.Push("/edit")
		tt.Advance(time.Second)
		title := stack.Title.Bounds()
		start := ui.Point{X: title.X + 4, Y: title.Y + title.H/2}
		end := ui.Point{X: start.X + title.W*.75, Y: start.Y}
		tt.Press(start, 0)
		tt.MoveTo(end)
		if tt.HasExactText("Page /notes") == reduced {
			t.Fatalf("unexpected back preview with reduced motion %v", reduced)
		}
		tt.CancelPress()
		tt.Advance(time.Second)
		tt.Drag(start, ui.Point{X: start.X + title.W*.25, Y: start.Y})
		tt.Advance(time.Second)
		if router.Path() != "/edit" || tt.HasExactText("Page /notes") {
			t.Fatal("cancelled gesture left the previous page visible")
		}
		block.Set(true)
		tt.Frame()
		tt.Drag(start, end)
		if router.Path() != "/edit" || attempts != 1 {
			t.Fatal("gesture bypassed the route guard")
		}
		block.Set(false)
		tt.Frame()
		tt.Drag(start, end)
		tt.Advance(time.Second)
		if router.Path() != "/notes" || !router.CanGoForward() {
			t.Fatal("gesture did not commit one history step")
		}
		tt.Key(0, ui.KeyForward)
		tt.Advance(time.Second)
		tt.Press(start, 0)
		router.Push("/other")
		tt.Frame()
		tt.Release(end)
		if router.Path() != "/other" {
			t.Fatal("stale gesture popped the new route")
		}
	}
}

func TestNavigationDocumentRecovery(t *testing.T) {
	files := ui.NewSignalFunc([]headless.DocumentTab{
		{Key: "pin", Title: "Pinned", Pinned: true},
		{Key: "a", Title: "Draft", Dirty: true},
		{Key: "b", Title: "Locked", Disabled: true},
		{Key: "c", Title: "Notes"},
	}, nil)
	selected := ui.NewSignal(3)
	var docs *headless.DocumentTabParts
	tt := ui.NewTesterWith(func() {
		docs = headless.DocumentTabs(files, selected, headless.DocumentTabsOptions{Label: "Files"})
		docs.List.Children(func() {
			ui.For(files, func(row headless.DocumentTab) string { return row.Key }, func(row headless.DocumentTab) {
				docs.Tab(row).Style(s.Padding(6)).Children(func() {
					ui.Text(row.Title)
					docs.CloseButton(row).Label("Close " + row.Title).Children(func() { ui.Text("×") })
				})
			})
		})
	}, 500, 300, ui.TesterOptions{ReduceMotion: true})
	t.Cleanup(func() { tt.Close(); assertCleanReactivity(t, tt) })
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		tt.Advance(time.Second)
	}
	click("Close Draft")
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if len(files.Peek()) != 4 || selected.Peek() != 3 || docs.CanRestore() || tt.HasExactText("Cancel") {
		t.Fatal("cancel changed the active document or left the prompt open")
	}
	if err := tt.Focus("Draft"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDelete)
	tt.Frame()
	files.Set(ui.MoveItems(files.Peek(), []int{1}, 4))
	selected.Set(2)
	tt.Frame()
	click("Close without saving")
	if len(files.Peek()) != 3 || selected.Peek() != 2 || files.Peek()[2].Key != "c" || !docs.CanRestore() {
		t.Fatalf("confirmation lost document identity: %v, selected %d", files.Peek(), selected.Peek())
	}
	if err := tt.Focus("Notes"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Cmd|ui.Shift, ui.KeyT)
	tt.Frame()
	if len(files.Peek()) != 4 || !files.Peek()[3].Dirty || selected.Peek() != 3 || docs.CanRestore() {
		t.Fatal("keyboard recovery lost the dirty draft")
	}
	click("Close Draft")
	updated := slices.Clone(files.Peek())
	updated[3].Disabled = true
	files.Set(updated)
	tt.Frame()
	tt.Advance(time.Second)
	if tt.HasExactText("Cancel") || len(files.Peek()) != 4 || docs.CanRestore() {
		t.Fatal("a newly disabled tab was closed")
	}

	files.Set([]headless.DocumentTab{
		{Key: "c", Title: "Notes"},
		{Key: "b", Title: "Locked", Disabled: true},
		{Key: "d", Title: "Index"},
	})
	selected.Set(0)
	tt.Frame()
	if err := tt.Focus("Notes"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyBackspace)
	tt.Frame()
	if selected.Peek() != 1 || !tt.Focused("Index") {
		t.Fatal("keyboard close did not skip the disabled neighbor")
	}
	files.Set(slices.Clone(files.Peek()[1:]))
	selected.Set(0)
	tt.Frame()
	click("Close Index")
	if len(files.Peek()) != 0 || selected.Peek() != -1 {
		t.Fatal("closing the last tab left an active index")
	}
	docs.Restore()
	tt.Frame()
	docs.Restore()
	tt.Frame()
	if len(files.Peek()) != 2 || files.Peek()[0].Key != "c" || files.Peek()[1].Key != "d" || docs.CanRestore() {
		t.Fatal("reopening multiple documents lost their order")
	}
}

func TestNavigationBreadcrumb(t *testing.T) {
	path := ui.NewSignalFunc([]string{"Home", "Folder", "File"}, nil)
	tt := ui.NewTester(func() {
		headless.Breadcrumb(path, "Location", func(i int) { path.Set(path.Peek()[:i+1]) }, nil, nil)
	}, 320, 80)
	t.Cleanup(func() { tt.Close(); assertCleanReactivity(t, tt) })
	if err := tt.Focus("Folder"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if item, ok := tt.AccessByRole(ui.RoleText, "Folder"); !ok || item.Current != ui.CurrentPage || item.Focusable || tt.HasExactText("File") {
		t.Fatal("the chosen ancestor did not become the current page")
	}
}

func TestNavigationDocumentCloseInPlace(t *testing.T) {
	tabs := ui.NewSignalFunc([]headless.DocumentTab{
		{Key: "a", Title: "A"}, {Key: "b", Title: "B"}, {Key: "c", Title: "C"},
	}, nil)
	selected := ui.NewSignal(1)
	tt := ui.NewTester(func() {
		docs := headless.DocumentTabs(tabs, selected, headless.DocumentTabsOptions{
			OnClose: func(i int, _ headless.DocumentTab) {
				tabs.Set(slices.Delete(tabs.Peek(), i, i+1))
			},
		})
		docs.List.Children(func() {
			ui.For(tabs, func(tab headless.DocumentTab) string { return tab.Key }, func(tab headless.DocumentTab) {
				docs.Tab(tab).Children(func() {
					ui.Text(tab.Title)
					docs.CloseButton(tab).Label("Close " + tab.Title).Children(func() { ui.Text("×") })
				})
			})
		})
	}, 500, 300)
	defer tt.Close()
	if err := tt.Click("Close A"); err != nil {
		t.Fatal(err)
	}
	if len(tabs.Peek()) != 2 || selected.Peek() != 0 || tabs.Peek()[0].Key != "b" {
		t.Fatalf("expected B to stay selected after closing A, got %v at %d", tabs.Peek(), selected.Peek())
	}
}
