package headless_test

import (
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/Cyenoch/mygostack/selection"
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func collectionKey(n int) int { return n }

func TestVirtualListDragAndReconcile(t *testing.T) {
	rows := ui.NewSignalFunc([]int{0, 1, 2, 3, 4}, slices.Equal)
	model := selection.New[int]()
	tt := ui.NewTester(func() {
		headless.VirtualList(rows, collectionKey, func(n int, _ ui.ListRow) { ui.Text(strconv.Itoa(n)) },
			headless.CollectionOptions[int, int]{Label: "Files", ItemLabel: strconv.Itoa, Multiple: model, Unfocused: -1}).RowHeight(36).Style(s.Height(180))
	}, 320, 200)
	defer tt.Close()
	if err := tt.Focus("Files"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown)
	if !model.Set().PeekHas(0) {
		t.Fatal("first arrow skipped zero")
	}
	tt.Drag(ui.Point{X: 60, Y: 55}, ui.Point{X: 60, Y: 128})
	if got := model.SelectedInOrder(); !slices.Equal(got, []int{1, 2, 3}) {
		t.Fatalf("drag chose %v", got)
	}
	rows.Set([]int{3, 1, 4})
	tt.Frame()
	if got := model.SelectedInOrder(); !slices.Equal(got, []int{3, 1}) || model.Set().PeekLen() != 2 {
		t.Fatalf("after filtering: %v", got)
	}
	assertCleanReactivity(t, tt)
}

func TestBoxSelectVirtualGrid(t *testing.T) {
	rows := make([]int, 10000)
	for i := range rows {
		rows[i] = i + 1
	}
	model := selection.New[int]()
	built := 0
	var grid *ui.GridElement[int, int]
	var painted ui.Rect
	tt := ui.NewTesterWith(func() {
		box := headless.BoxSelect(model)
		grid = headless.VirtualGrid(rows, collectionKey, func(n int, r ui.ListRow) {
			built++
			box.Item(n, r.Element())
			ui.Text(strconv.Itoa(n))
		}, headless.CollectionOptions[int, int]{Label: "Assets", ItemLabel: strconv.Itoa, Multiple: model}).CellSize(90, 50).Style(s.Height(160), s.Gap(4))
		box.Attach(grid.Element, func(_ *ui.Painter, box ui.Rect) { painted = box })
	}, 300, 200, ui.TesterOptions{ReduceMotion: true})
	defer tt.Close()
	center := func(n int) ui.Point {
		t.Helper()
		item, ok := tt.AccessByRole(ui.RoleListItem, strconv.Itoa(n))
		if !ok {
			t.Fatalf("missing item %d", n)
		}
		return item.Bounds.Center()
	}
	check := func(want ...int) {
		t.Helper()
		if got := model.SelectedInOrder(); !slices.Equal(got, want) {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
	tt.PressButton(center(1), 0, 1)
	tt.MoveTo(center(5))
	check(1, 2, 4, 5)
	if painted.Empty() {
		t.Fatal("missing marquee")
	}
	tt.MoveTo(center(4))
	check(1, 4)
	tt.ReleaseButton(center(4), 0)
	tt.Key(0, ui.KeyRight)
	check(5)
	tt.HoldModifiers(ui.Cmd)
	tt.PressButton(center(3), 0, 1)
	tt.MoveTo(center(6))
	check(3, 5, 6)
	tt.Key(0, ui.KeyEscape)
	tt.ReleaseButton(center(6), 0)
	tt.HoldModifiers(0)
	check(5)
	tt.Key(0, ui.KeyRight)
	check(6)
	// Start in the horizontal gap between rows, then drag backwards.
	gutter := center(5)
	gutter.Y = (gutter.Y + center(8).Y) / 2
	tt.Drag(gutter, center(1))
	check(1, 2, 4, 5)
	grid.ScrollTo(9000, s.Start)
	tt.Frame()
	tt.Drag(center(9001), center(9005))
	check(9001, 9002, 9004, 9005)
	if built > 60 {
		t.Fatalf("built %d cells", built)
	}
	assertCleanReactivity(t, tt)
	if writes := tt.OwnedWrites(); len(writes) > 0 {
		t.Fatalf("writes in view: %v", writes)
	}
}

func TestTreeViewDisclosureAndAccessibleSelection(t *testing.T) {
	expanded := ui.NewSet[int]()
	selected := ui.NewSignal(1)
	var arrow ui.Element
	tt := ui.NewTesterWith(func() {
		headless.TreeView([]int{1}, collectionKey, func(id int) []int {
			if id == 1 {
				return []int{2}
			}
			return nil
		}, func(id int, _ ui.TreeRow) {
			ui.Text(strconv.Itoa(id))
		}, headless.TreeOptions[int, int]{
			Label: "Folders", ItemLabel: strconv.Itoa, Expanded: expanded,
			Prefix: func(row ui.TreeRow) {
				if row.HasChildren() {
					arrow = row.Arrow().Style(s.Size(24))
				}
			},
		}).Select(selected).RowHeight(32)
	}, 240, 120, ui.TesterOptions{ReduceMotion: true})
	defer tt.Close()
	tt.ClickAt(arrow.Bounds().Center())
	root, ok := tt.AccessByRole(ui.RoleTreeItem, "1")
	if !ok || !root.Expandable || !root.Expanded || !expanded.PeekHas(1) {
		t.Fatal("disclosure did not expand the accessible tree item")
	}
	if err := tt.Focus("Folders"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyRight)
	child, ok := tt.AccessByRole(ui.RoleTreeItem, "2")
	if !ok || !child.Selected || selected.Peek() != 2 {
		t.Fatal("keyboard selection did not reach the child")
	}
	tt.ClickAt(arrow.Bounds().Center())
	if expanded.PeekHas(1) || selected.Peek() != 1 || tt.HasExactText("2") {
		t.Fatal("collapse did not restore selection to the parent")
	}
	assertCleanReactivity(t, tt)
}

func TestCollectionReorderCallback(t *testing.T) {
	chosen := ui.NewSignal(2)
	rows := ui.NewSignalFunc([]int{1, 2, 3}, slices.Equal)
	moves := 0
	tt := ui.NewTester(func() {
		headless.ReorderableList(rows.Get, collectionKey, func(n int, _ ui.ListRow) { ui.Text(strconv.Itoa(n)) },
			headless.ReorderableOptions[int, int]{Label: "Queue", Selected: chosen, OnReorder: func(indices []int, gap int) {
				moves++
				rows.Set(ui.MoveItems(rows.Peek(), indices, gap))
			}}).RowHeight(36)
	}, 240, 180)
	defer tt.Close()
	if err := tt.Focus("Queue"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Alt, ui.KeyDown)
	tt.Key(ui.Alt, ui.KeyDown)
	if moves != 1 || !slices.Equal(rows.Peek(), []int{1, 3, 2}) {
		t.Fatalf("moves=%d order=%v", moves, rows.Peek())
	}
	tt.Key(ui.Alt, ui.KeyUp)
	if moves != 2 || !slices.Equal(rows.Peek(), []int{1, 2, 3}) || !tt.Focused("Queue") {
		t.Fatal("reverse move lost order or focus")
	}
	assertCleanReactivity(t, tt)
}

func TestBoxSelectAutoScroll(t *testing.T) {
	rows := make([]int, 60)
	for i := range rows {
		rows[i] = i + 1
	}
	model := selection.New[int]()
	scroll := ui.NewScrollState()
	var edits int
	var lastEdit []int
	tt := ui.NewTesterWith(func() {
		box := headless.BoxSelect(model).AutoScroll(scroll)
		grid := headless.VirtualGrid(rows, collectionKey, func(n int, r ui.ListRow) {
			box.Item(n, r.Element())
		}, headless.CollectionOptions[int, int]{Multiple: model, ItemLabel: strconv.Itoa}).
			CellSize(90, 50).Style(s.Height(160), s.Gap(4))
		box.Attach(grid.Element, nil)
		grid.OnChange(func() {
			edits++
			lastEdit = model.SelectedInOrder()
		})
	}, 300, 200, ui.TesterOptions{ReduceMotion: true})
	defer tt.Close()
	idle := func() {
		t.Helper()
		tt.Advance(3 * time.Second)
		if !slices.Equal(lastEdit, model.SelectedInOrder()) {
			t.Fatalf("last edit %v, selection %v", lastEdit, model.SelectedInOrder())
		}
		if tt.FrameRequested() {
			t.Fatal("idle grid still requests frames")
		}
	}
	check := func(want ...int) {
		t.Helper()
		if got := model.SelectedInOrder(); !slices.Equal(got, want) {
			t.Fatalf("at offset %v got %v, want %v", scroll.Y(), got, want)
		}
	}
	idle()
	start := ui.Point{X: 40, Y: 25}
	bottom := ui.Point{X: 150, Y: 180}
	top := ui.Point{X: 40, Y: -10}
	tt.PressButton(start, 0, 1)
	tt.MoveTo(bottom)
	idle()
	if scroll.Y() == 0 || scroll.Y() != scroll.MaxY() {
		t.Fatalf("stopped at %v of %v", scroll.Y(), scroll.MaxY())
	}
	var two, one []int
	for i := 1; i <= len(rows); i += 3 {
		two = append(two, i, i+1)
		one = append(one, i)
	}
	check(two...)
	tt.MoveTo(ui.Point{X: 40, Y: 159})
	check(one...)
	tt.MoveTo(top)
	idle()
	check(1)
	tt.ReleaseButton(top, 0)
	tt.HoldModifiers(ui.Cmd)
	tt.PressButton(ui.Point{X: 150, Y: 25}, 0, 1)
	tt.MoveTo(bottom)
	tt.Advance(400 * time.Millisecond)
	if !model.Set().PeekHas(1) || !model.Set().PeekHas(14) {
		t.Fatalf("additive drag selected %v", model.SelectedInOrder())
	}
	tt.CancelPress()
	stopped := scroll.Y()
	afterCancel := edits
	idle()
	check(1)
	if edits != afterCancel {
		t.Fatal("selection notifications continued after cancel")
	}
	if scroll.Y() != stopped {
		t.Fatal("continued scrolling after cancellation")
	}
	tt.HoldModifiers(0)
	model.Focus(1)
	tt.PressButton(start, 0, 1)
	tt.MoveTo(bottom)
	tt.Advance(120 * time.Millisecond)
	tt.MoveTo(ui.Point{X: 150, Y: 80})
	paused := scroll.Y()
	idle()
	if paused <= stopped || scroll.Y() != paused {
		t.Fatalf("leaving the edge should pause scrolling, got %v -> %v -> %v", stopped, paused, scroll.Y())
	}
	tt.MoveTo(bottom)
	tt.Advance(120 * time.Millisecond)
	tt.Key(0, ui.KeyEscape)
	tt.ReleaseButton(bottom, 0)
	stopped = scroll.Y()
	idle()
	check(1)
	if focus, ok := model.Focused(); !ok || focus != 1 || stopped <= paused || scroll.Y() != stopped {
		t.Fatalf("Escape left focus %v (%v), offsets %v -> %v -> %v", focus, ok, paused, stopped, scroll.Y())
	}
	tt.PressButton(start, 0, 1)
	tt.MoveTo(bottom)
	tt.Advance(120 * time.Millisecond)
	tt.ReleaseButton(bottom, 0)
	stopped = scroll.Y()
	selected := model.SelectedInOrder()
	idle()
	check(selected...)
	if scroll.Y() != stopped || len(selected) < 4 {
		t.Fatalf("release at %v moved to %v, selected %v", stopped, scroll.Y(), selected)
	}
	assertCleanReactivity(t, tt)
}

func TestVirtualCollectionSelectionRules(t *testing.T) {
	for _, kind := range []string{"list", "grid"} {
		t.Run(kind, func(t *testing.T) {
			model := selection.New[int](selection.Options{DisallowEmpty: true})
			var edits, accepted [][]int
			onEdit := func() { edits = append(edits, model.SelectedInOrder()) }
			tt := ui.NewTesterWith(func() {
				headless.WatchCollectionSelection(model, func() {
					accepted = append(accepted, model.SelectedInOrder())
				})
				items := []int{1, 2, 3, 4}
				opts := headless.CollectionOptions[int, int]{Multiple: model, ItemLabel: strconv.Itoa}
				row := func(n int, r ui.ListRow) { ui.Text(strconv.Itoa(n)) }
				if kind == "list" {
					headless.VirtualList(items, collectionKey, row, opts).RowHeight(40).Style(s.Height(180)).OnChange(onEdit)
					return
				}
				box := headless.BoxSelect(model)
				grid := headless.VirtualGrid(items, collectionKey, func(n int, r ui.ListRow) {
					box.Item(n, r.Element())
					row(n, r)
				}, opts).CellSize(120, 50).Style(s.Height(160), s.Gap(12))
				box.Attach(grid.Element, nil)
				grid.OnChange(onEdit)
			}, 300, 200, ui.TesterOptions{ReduceMotion: true})
			defer tt.Close()
			item := func(n int) ui.Rect {
				t.Helper()
				a, ok := tt.AccessByRole(ui.RoleListItem, strconv.Itoa(n))
				if !ok {
					t.Fatalf("missing %d", n)
				}
				return a.Bounds
			}
			check := func(editCount, acceptedCount int, want ...int) {
				t.Helper()
				if len(edits) != editCount || !slices.Equal(edits[len(edits)-1], want) {
					t.Errorf("OnChange %v, want %d calls ending with %v", edits, editCount, want)
				}
				if len(accepted) != acceptedCount || !slices.Equal(accepted[len(accepted)-1], want) {
					t.Errorf("accepted %v, want %d calls ending with %v", accepted, acceptedCount, want)
				}
				if got := model.SelectedInOrder(); !slices.Equal(got, want) {
					t.Fatalf("selected %v, want %v", got, want)
				}
				for n := 1; n <= 4; n++ {
					a, ok := tt.AccessByRole(ui.RoleListItem, strconv.Itoa(n))
					if !ok || a.Selected != slices.Contains(want, n) {
						t.Fatalf("native item %d selected=%v, want %v", n, a.Selected, want)
					}
				}
			}
			tt.ClickAt(item(2).Center())
			check(1, 2, 2) // DisallowEmpty initially chose 1.
			tt.HoldModifiers(ui.Cmd)
			tt.ClickAt(item(2).Center())
			tt.HoldModifiers(0)
			check(2, 2, 2) // MyGo already dispatched the rejected edit.
			tt.Key(ui.Cmd, ui.KeyA)
			check(3, 3, 1, 2, 3, 4)
			tt.Key(0, ui.KeySpace)
			check(4, 4, 1, 3, 4)
			tt.Key(0, ui.KeyEscape)
			check(5, 5, 1)
			tt.Key(0, ui.KeyHome)
			tt.Key(0, ui.KeySpace)
			check(5, 5, 1)
			if kind == "grid" {
				gap := (item(1).Center().X + item(2).Center().X) / 2
				tt.Drag(ui.Point{X: gap, Y: 10}, ui.Point{X: gap, Y: 40})
				check(5, 5, 1)
				tt.PressButton(item(2).Center(), 0, 1)
				check(6, 6, 2)
				tt.MoveTo(item(4).Center())
				check(7, 7, 2, 4)
				tt.MoveTo(ui.Point{X: item(4).Center().X, Y: item(4).Center().Y + 2})
				check(7, 7, 2, 4)
				tt.Key(0, ui.KeyEscape)
				tt.ReleaseButton(item(4).Center(), 0)
				check(8, 8, 1)
			}
			assertCleanReactivity(t, tt)
		})
	}
}

func TestVirtualCollectionSharedSelection(t *testing.T) {
	items := []int{0, 1, 2}
	model := selection.New[int]()
	model.Sync(items)
	model.Replace(1)
	var listEdits, gridEdits, changes int
	tt := ui.NewTesterWith(func() {
		headless.WatchCollectionSelection(model, func() { changes++ })
		row := func(n int, r ui.ListRow) { ui.Text(strconv.Itoa(n)) }
		opts := headless.CollectionOptions[int, int]{Multiple: model, Unfocused: -1}
		opts.ItemLabel = func(n int) string { return "row" + strconv.Itoa(n) }
		list := headless.VirtualList(items, collectionKey, row, opts).RowHeight(32).Style(s.Height(100))
		list.OnChange(func() { listEdits++ })
		opts.ItemLabel = func(n int) string { return "cell" + strconv.Itoa(n) }
		grid := headless.VirtualGrid(items, collectionKey, row, opts).CellSize(80, 40).Style(s.Height(80))
		grid.OnChange(func() { gridEdits++ })
	}, 300, 200, ui.TesterOptions{ReduceMotion: true})
	defer tt.Close()
	item := func(name string) ui.Point {
		t.Helper()
		a, ok := tt.AccessByRole(ui.RoleListItem, name)
		if !ok {
			t.Fatalf("missing %s", name)
		}
		return a.Bounds.Center()
	}
	check := func(list, grid, accepted int, want ...int) {
		t.Helper()
		if listEdits != list || gridEdits != grid || changes != accepted {
			t.Fatalf("list/grid/model calls = %d/%d/%d, want %d/%d/%d", listEdits, gridEdits, changes, list, grid, accepted)
		}
		for _, prefix := range []string{"row", "cell"} {
			for _, n := range items {
				name := prefix + strconv.Itoa(n)
				a, ok := tt.AccessByRole(ui.RoleListItem, name)
				if !ok || a.Selected != slices.Contains(want, n) {
					t.Fatalf("%s selected=%v, want %v", name, a.Selected, want)
				}
			}
		}
	}
	check(0, 0, 0, 1)
	tt.ClickAt(item("row0"))
	check(1, 0, 1, 0)
	tt.Key(0, ui.KeySpace)
	check(2, 0, 2)
	tt.ClickAt(item("cell2"))
	check(2, 1, 3, 2)
	tt.Key(0, ui.KeyEscape)
	check(2, 2, 4)
	model.Replace(0, 2)
	tt.Frame()
	check(2, 2, 5, 0, 2)
	assertCleanReactivity(t, tt)
}
