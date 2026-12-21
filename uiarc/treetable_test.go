package uiarc_test

import (
	"cmp"
	"context"
	"errors"
	"math"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	kit "github.com/Cyenoch/mygoui/uiarc"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type ttNode struct {
	id       string
	name     string
	region   string
	owner    string
	res      int
	monthly  int
	children []*ttNode
	lazy     bool
}

func sampleTreeData() []*ttNode {
	return []*ttNode{
		{
			id: "platform", name: "Platform", owner: "Nathan", res: 48, monthly: 4450,
			children: []*ttNode{
				{
					id: "gateway", name: "API gateway", owner: "Daniel", res: 16, monthly: 2150,
					children: []*ttNode{
						{id: "api-prod", name: "api-prod", region: "us-east-1", owner: "Daniel", res: 12, monthly: 1840},
						{id: "api-staging", name: "api-staging", region: "us-east-1", owner: "Daniel", res: 4, monthly: 310},
					},
				},
				{
					id: "auth", name: "Auth service", owner: "Olivia", res: 8, monthly: 1180,
					children: []*ttNode{
						{id: "oauth", name: "oauth-core", owner: "Olivia", res: 8, monthly: 1180},
					},
				},
				{id: "runners", name: "Build runners", owner: "Marcus", res: 24, monthly: 1120},
			},
		},
		{
			id: "data", name: "Data", owner: "Chloe", res: 21, monthly: 4150,
			children: []*ttNode{
				{id: "warehouse", name: "warehouse", owner: "Chloe", res: 21, monthly: 4150},
			},
		},
	}
}

func TestTreeTableTriStateCascadeSortAndKeyboard(t *testing.T) {
	roots := sampleTreeData()
	expanded := ui.NewSet("platform", "gateway")
	selected := ui.NewSet[string]()
	sort := ui.NewSignal(ui.SortOrder{})
	cols := []kit.TreeTableColumn[*ttNode]{
		{
			ID: "name", Title: "Name", Sortable: true,
			Compare: func(l, r *ttNode) int { return strings.Compare(l.name, r.name) },
		},
		{ID: "owner", Title: "Owner", Width: 110},
		{
			ID: "monthly", Title: "Monthly", Width: 90, Align: s.End, Sortable: true,
			Compare: func(l, r *ttNode) int { return cmp.Compare(l.monthly, r.monthly) },
		},
	}
	tester := ui.NewTesterWith(func() {
		kit.TreeTable(roots, func(n *ttNode) string { return n.id }, func(n *ttNode) []*ttNode { return n.children }, cols,
			func(n *ttNode, col int, _ kit.TreeTableCell) {
				switch col {
				case 0:
					ui.Text(n.name)
				case 1:
					ui.Text(n.owner)
				case 2:
					ui.Textf("$%d", n.monthly)
				}
			},
			kit.TreeTableOptions[*ttNode, string]{
				Label:      "Services",
				Style:      []s.Attr{s.Height(360)},
				Selectable: true,
				Selected:   selected,
				Expanded:   expanded,
				Sort:       sort,
				RowLabel:   func(n *ttNode) string { return n.name },
				ShowFooter: true,
			},
		)
	}, 620, 460, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)

	// Check initial expanded visibility
	if !tester.HasExactText("api-prod") || !tester.HasExactText("Build runners") || tester.HasExactText("oauth-core") {
		t.Fatalf("unexpected initial tree visibility: %v", tester.Texts())
	}

	// Tri-state: select api-prod -> gateway becomes mixed (not selected), platform becomes mixed (not selected).
	if err := tester.Click("Select api-prod"); err != nil {
		t.Fatal(err)
	}
	if !selected.PeekHas("api-prod") || selected.PeekHas("gateway") || selected.PeekHas("platform") {
		t.Fatalf("single child check leaked to parents: %v", selected.PeekKeys())
	}
	// Select api-staging -> gateway now has ALL children selected so gateway becomes selected!
	if err := tester.Click("Select api-staging"); err != nil {
		t.Fatal(err)
	}
	if !selected.PeekHas("gateway") || selected.PeekHas("platform") {
		t.Fatalf("gateway did not auto-promote when all children checked: %v", selected.PeekKeys())
	}
	// Uncheck gateway -> unchecks gateway and both children!
	if err := tester.Click("Select API gateway"); err != nil {
		t.Fatal(err)
	}
	if selected.PeekHas("gateway") || selected.PeekHas("api-prod") || selected.PeekHas("api-staging") {
		t.Fatalf("parent uncheck did not cascade to descendants: %v", selected.PeekKeys())
	}

	// Hierarchy-preserving sort by Monthly ascending: Data ($4,150) comes before Platform ($4,450),
	// and inside Platform: Build runners ($1,120) < Auth service ($1,180) < API gateway ($2,150).
	if err := tester.Click("Monthly"); err != nil {
		t.Fatal(err)
	}
	assertVisibleOrder := func(names ...string) {
		t.Helper()
		known := []string{"Platform", "API gateway", "api-prod", "api-staging", "Auth service", "Build runners", "Data"}
		var got []string
		for _, node := range tester.AccessAll() {
			if node.Role == ui.RoleRow && slices.Contains(known, node.Name) {
				got = append(got, node.Name)
			}
		}
		if !slices.Equal(got, names) {
			t.Fatalf("order %v, want %v", got, names)
		}
	}
	assertVisibleOrder("Data", "Platform", "Build runners", "Auth service", "API gateway", "api-staging", "api-prod")

	// Clear button in footer clears selection
	tester.Click("Select Data")
	if selected.PeekLen() == 0 {
		t.Fatal("Data selection failed")
	}
	tester.Click("Clear")
	if selected.PeekLen() != 0 {
		t.Fatalf("Clear did not reset selection: %v", selected.PeekKeys())
	}

	// Keyboard navigation: focus treegrid, Down -> Data, Right -> expand Data, Down -> warehouse, Space -> select
	grid, ok := tester.AccessByRole(ui.RoleTreeGrid, "")
	if !ok {
		t.Fatal("missing treegrid")
	}
	tester.ClickAt(ui.Point{X: float32(grid.Bounds.X + 80), Y: float32(grid.Bounds.Y + 20)})
	tester.Key(0, ui.KeyHome)
	tester.Key(0, ui.KeyRight) // if Data was collapsed, expand it
	if !expanded.PeekHas("data") {
		t.Fatalf("KeyRight did not expand focused root: %v", expanded.PeekKeys())
	}
	tester.Key(0, ui.KeyRight) // move to first child (warehouse)
	tester.Key(0, ui.KeySpace) // select warehouse (only child -> promotes Data too!)
	if !selected.PeekHas("warehouse") || !selected.PeekHas("data") {
		t.Fatalf("keyboard Space did not cascade selection: %v", selected.PeekKeys())
	}
	tester.Key(0, ui.KeyLeft) // jump back to parent Data
	tester.Key(0, ui.KeyLeft) // collapse Data
	if expanded.PeekHas("data") {
		t.Fatal("KeyLeft did not collapse parent")
	}
}

func TestTreeTableDeepCascade(t *testing.T) {
	const depth = 10000
	keys := make([]int, depth)
	for i := range keys {
		keys[i] = i
	}
	selected := ui.NewSet(depth - 1)
	var table *kit.TreeTableElement[int, int]
	tester := ui.NewTesterWith(func() {
		table = kit.TreeTable(keys[:1], func(i int) int { return i }, func(i int) []int {
			return keys[i+1 : min(i+2, depth)]
		}, []kit.TreeTableColumn[int]{{Title: "Node"}}, func(i, _ int, ctx kit.TreeTableCell) {
			ui.Textf("Level %d", ctx.Depth)
		}, kit.TreeTableOptions[int, int]{
			Selectable: true, Selected: selected, Expanded: ui.NewSet(keys...), RowLabel: strconv.Itoa,
			Style: []s.Attr{s.Height(240)},
		})
	}, 320, 280, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	if err := tester.Click("Select 0"); err != nil || selected.PeekLen() != depth {
		t.Fatalf("root cascade selected %d rows: %v", selected.PeekLen(), err)
	}
	table.Rows.ScrollTo(depth-1, 0)
	tester.Advance(time.Second)
	leaf, found := tester.Find("Select 9999")
	grid, ok := tester.AccessByRole(ui.RoleTreeGrid, "")
	if !found || !ok {
		t.Fatal("missing deep leaf or grid")
	}
	// A guide near the right edge stays visible even when the label is far outside.
	x, y := int(grid.Bounds.X)+44+22+11*20, int(leaf.Center().Y)
	img := tester.Image()
	if img.RGBAAt(x, y) == img.RGBAAt(x-5, y) {
		t.Fatal("clipped a visible ancestor guide on the last row")
	}
	if err := tester.Click("Select 9999"); err != nil || selected.PeekLen() != 0 {
		t.Fatalf("leaf deselection left %d rows selected: %v", selected.PeekLen(), err)
	}
}

func TestTreeTableLazyLoadAndRetry(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		failFirst := true
		roots := []*ttNode{{id: "remote", name: "Remote cluster", lazy: true}}
		expanded := ui.NewSet[string]()
		selected := ui.NewSet("external")
		cols := []kit.TreeTableColumn[*ttNode]{{ID: "name", Title: "Name"}}
		tester := ui.NewTesterWith(func() {
			kit.TreeTable(roots, func(n *ttNode) string { return n.id }, nil, cols,
				func(n *ttNode, col int, _ kit.TreeTableCell) { ui.Text(n.name) },
				kit.TreeTableOptions[*ttNode, string]{
					Style:       []s.Attr{s.Height(240)},
					Selectable:  true,
					Selected:    selected,
					Expanded:    expanded,
					HasChildren: func(n *ttNode) bool { return n.lazy },
					LoadChildren: func(_ context.Context, n *ttNode) ([]*ttNode, error) {
						if failFirst {
							failFirst = false
							return nil, errors.New("network")
						}
						return []*ttNode{{id: "pod-1", name: "pod-1"}}, nil
					},
					RowLabel: func(n *ttNode) string { return n.name },
				},
			)
		}, 420, 280, ui.TesterOptions{ReduceMotion: true})
		checkRetained(t, tester)

		// Check parent before expanding; lazy child should inherit selection once loaded!
		if err := tester.Click("Select Remote cluster"); err != nil {
			t.Fatal(err)
		}
		if err := tester.Click("Remote cluster"); err != nil {
			t.Fatal(err)
		}
		// Wait for background goroutine Post
		synctest.Wait()
		tester.Frame()
		if !tester.HasExactText("Retry") {
			t.Fatalf("expected error retry row, got %v", tester.Texts())
		}
		if err := tester.Click("Retry"); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		tester.Frame()
		if !tester.HasExactText("pod-1") || !selected.PeekHas("pod-1") || !selected.PeekHas("external") {
			t.Fatalf("retry did not load or auto-select child: texts=%v sel=%v", tester.Texts(), selected.PeekKeys())
		}
	})
}

func TestTreeTableGuideLinesAndReduceMotion(t *testing.T) {
	roots := sampleTreeData()
	expanded := ui.NewSet("platform", "gateway")
	darkTokens := kit.Palette(true, kit.Neutral)
	tester := ui.NewTesterWith(func() {
		kit.ThemeScope(darkTokens.Theme(), func() {
			kit.TreeTable(roots, func(n *ttNode) string { return n.id }, func(n *ttNode) []*ttNode { return n.children },
				[]kit.TreeTableColumn[*ttNode]{{ID: "name", Title: "Name"}},
				func(n *ttNode, _ int, _ kit.TreeTableCell) { ui.Text(n.name) },
				kit.TreeTableOptions[*ttNode, string]{
					Style: []s.Attr{s.Height(260)}, Expanded: expanded,
				},
			)
		})
	}, 420, 300, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)

	row, ok := tester.Find("api-prod")
	if !ok {
		t.Fatal("missing nested row api-prod")
	}
	grid, _ := tester.AccessByRole(ui.RoleTreeGrid, "")
	guideX0 := int(grid.Bounds.X) + 10 + 12
	guideX1 := guideX0 + 20
	guideY := int(row.Y + row.H/2)
	bg := tester.Image().RGBAAt(guideX0-6, guideY)
	g0 := tester.Image().RGBAAt(guideX0, guideY)
	g1 := tester.Image().RGBAAt(guideX1, guideY)
	if g0 == bg || g1 == bg {
		t.Fatalf("missing vertical tree guide lines at (%d,%d)=%v and (%d,%d)=%v against bg=%v", guideX0, guideY, g0, guideX1, guideY, g1, bg)
	}
	// ReduceMotion: collapsing Platform removes children immediately without waiting for spring
	tester.Click("Platform")
	if tester.HasExactText("api-prod") {
		t.Fatalf("ReduceMotion collapse did not hide child immediately: %v", tester.Texts())
	}
}

func TestTreeTableDepthOneAlignmentAndTagCentering(t *testing.T) {
	roots := sampleTreeData()
	expanded := ui.NewSet("platform", "gateway")
	darkTokens := kit.Palette(true, kit.Neutral)
	tester := ui.NewTesterWith(func() {
		kit.ThemeScope(darkTokens.Theme(), func() {
			kit.TreeTable(roots, func(n *ttNode) string { return n.id }, func(n *ttNode) []*ttNode { return n.children },
				[]kit.TreeTableColumn[*ttNode]{
					{ID: "name", Title: "Name", Sortable: true},
					{ID: "status", Title: "Status", Width: 110},
				},
				func(n *ttNode, col int, _ kit.TreeTableCell) {
					if col == 0 {
						ui.Text(n.name)
					} else {
						kit.Tag("Healthy", kit.Override{})
					}
				},
				kit.TreeTableOptions[*ttNode, string]{
					Style: []s.Attr{s.Height(260)}, Expanded: expanded,
				},
			)
		})
	}, 460, 320, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)

	grid, _ := tester.AccessByRole(ui.RoleTreeGrid, "")
	platformText, okP := tester.Find("Platform")
	gwText, okG := tester.Find("API gateway")
	prodText, okProd := tester.Find("api-prod")
	tag, okTag := tester.Find("Healthy")
	if !okP || !okG || !okProd || !okTag {
		t.Fatalf("missing elements: %v %v %v %v", okP, okG, okProd, okTag)
	}
	// API gateway (depth=1) text starts exactly 20px right of Platform (depth=0) text (no extra Gap(4) before chevron).
	if gwText.X-platformText.X != 20 {
		t.Fatalf("depth=1 indent delta=%v, want 20 (Platform=%v, API gateway=%v)", gwText.X-platformText.X, platformText.X, gwText.X)
	}
	// level=1 guide line sits at grid.X + 10 + 20 + 12 = grid.X + 42.
	guideX1 := int(grid.Bounds.X) + 10 + 20 + 12
	guideY := int(prodText.Center().Y)
	bg := tester.Image().RGBAAt(guideX1-5, guideY)
	if got := tester.Image().RGBAAt(guideX1, guideY); got == bg {
		t.Fatalf("missing level=1 guide line at (%d,%d) against bg %v", guideX1, guideY, bg)
	}
	// Tag in column 1 is vertically centered on the Platform row.
	if diff := math.Abs(float64(tag.Center().Y - platformText.Center().Y)); diff > 1 {
		t.Fatalf("TreeTable col 1 Tag Center.Y=%v drifted from row text Center.Y=%v", tag.Center().Y, platformText.Center().Y)
	}
}

func TestTreeTableExpandPreservesRowAndPlaysChevronSpring(t *testing.T) {
	roots := sampleTreeData()
	expanded := ui.NewSet[string]()
	platformBuilds := 0
	tester := ui.NewTesterWith(func() {
		kit.TreeTable(roots, func(n *ttNode) string { return n.id }, func(n *ttNode) []*ttNode { return n.children },
			[]kit.TreeTableColumn[*ttNode]{{ID: "name", Title: "Name"}},
			func(n *ttNode, _ int, _ kit.TreeTableCell) {
				if n.id == "platform" {
					platformBuilds++
				}
				ui.Text(n.name)
			},
			kit.TreeTableOptions[*ttNode, string]{
				Style: []s.Attr{s.Height(260)}, Expanded: expanded,
			},
		)
	}, 420, 300, ui.TesterOptions{ReduceMotion: false})
	checkRetained(t, tester)

	if platformBuilds != 1 {
		t.Fatalf("initial platformBuilds=%d, want 1", platformBuilds)
	}
	if err := tester.Click("Platform"); err != nil {
		t.Fatal(err)
	}
	if !expanded.PeekHas("platform") || platformBuilds != 1 {
		t.Fatalf("expanding rebuilt parent row: expanded=%v builds=%d", expanded.PeekHas("platform"), platformBuilds)
	}
	if !tester.Animating() {
		t.Fatal("expected chevron/row spring animation when ReduceMotion is false")
	}
	tester.Advance(time.Second)
	if !tester.HasExactText("API gateway") {
		t.Fatal("missing expanded child after animation")
	}
}

func TestTreeTableInitialExpandedLazyAndStaleSelection(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		roots := []*ttNode{{id: "remote", name: "Remote cluster", lazy: true}}
		expanded := ui.NewSet("remote")
		selected := ui.NewSet("stale-missing-key")
		darkTokens := kit.Palette(false, kit.Blue)
		cols := []kit.TreeTableColumn[*ttNode]{{ID: "name", Title: "Name"}}
		tester := ui.NewTesterWith(func() {
			kit.ThemeScope(darkTokens.Theme(), func() {
				kit.TreeTable(roots, func(n *ttNode) string { return n.id }, nil, cols,
					func(n *ttNode, _ int, _ kit.TreeTableCell) { ui.Text(n.name) },
					kit.TreeTableOptions[*ttNode, string]{
						Style:       []s.Attr{s.Height(240)},
						Selectable:  true,
						Selected:    selected,
						Expanded:    expanded,
						HasChildren: func(n *ttNode) bool { return n.lazy },
						LoadChildren: func(_ context.Context, n *ttNode) ([]*ttNode, error) {
							return []*ttNode{{id: "pod-1", name: "pod-1"}}, nil
						},
					},
				)
			})
		}, 420, 280, ui.TesterOptions{ReduceMotion: true})
		checkRetained(t, tester)

		// Stale key must NOT put Select all rows header checkbox into indeterminate state.
		headCheck, ok := tester.AccessByRole(ui.RoleColumnHeader, "Select all rows")
		if !ok {
			t.Fatal("missing Select all rows header")
		}
		checkColor(t, tester, int(headCheck.Bounds.Center().X)+3, int(headCheck.Bounds.Center().Y), darkTokens.Surface)

		// Initial Expanded("remote") must trigger LoadChildren automatically.
		synctest.Wait()
		tester.Frame()
		if !tester.HasExactText("pod-1") {
			t.Fatalf("initially expanded lazy node never loaded: %v", tester.Texts())
		}
		// Equal-sized replacements move the header through mixed, on, then off.
		x, y := int(headCheck.Bounds.Center().X)+3, int(headCheck.Bounds.Center().Y)
		selected.Replace("pod-1")
		tester.Advance(time.Second)
		mixed := tester.Image().RGBAAt(x, y)
		selected.Replace("remote")
		tester.Advance(time.Second)
		on := tester.Image().RGBAAt(x, y)
		selected.Replace("external")
		tester.Advance(time.Second)
		off := tester.Image().RGBAAt(x, y)
		if mixed == off || on == mixed || on == off {
			t.Fatalf("header did not distinguish mixed, on, off: %v %v %v", mixed, on, off)
		}
		checkColor(t, tester, x, y, darkTokens.Surface)
	})
}

type ttKey int

func (ttKey) String() string { return "same" }

func TestTreeTableDistinctStringerKeys(t *testing.T) {
	tester := ui.NewTesterWith(func() {
		kit.TreeTable([]int{1, 2}, func(i int) ttKey { return ttKey(i) }, nil,
			[]kit.TreeTableColumn[int]{{Title: "Node"}}, func(i, _ int, _ kit.TreeTableCell) {
				ui.Text(strconv.Itoa(i))
			}, kit.TreeTableOptions[int, ttKey]{Style: []s.Attr{s.Height(210)}})
	}, 320, 240, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	if !tester.HasExactText("1") || !tester.HasExactText("2") {
		t.Fatalf("lost row: %v", tester.Texts())
	}
}

func TestTreeTableRetainedCellState(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		expanded := ui.NewSet[int]()
		result := make(chan error)
		var attempts atomic.Int32
		order := ui.NewSignal(ui.SortOrder{})
		builds := 0
		tester := ui.NewTesterWith(func() {
			kit.TreeTable([]int{1}, func(i int) int { return i }, nil,
				[]kit.TreeTableColumn[int]{{Title: "Node"}, {Title: "State"}}, func(i, col int, c kit.TreeTableCell) {
					if i != 1 {
						ui.Text("child")
						return
					}
					builds++
					ui.Text(func() string {
						state := "closed"
						switch {
						case c.Loading():
							state = "busy"
						case c.LoadError():
							state = "failed"
						case c.Expanded():
							state = "open"
						}
						return strconv.Itoa(col) + state
					})
				}, kit.TreeTableOptions[int, int]{
					Style: []s.Attr{s.Height(240)}, Expanded: expanded, Sort: order,
					HasChildren: func(i int) bool { return i == 1 },
					LoadChildren: func(ctx context.Context, i int) ([]int, error) {
						attempts.Add(1)
						select {
						case err := <-result:
							return []int{2}, err
						case <-ctx.Done():
							return nil, ctx.Err()
						}
					},
				})
		}, 420, 280, ui.TesterOptions{ReduceMotion: true})
		checkRetained(t, tester)
		check := func(state string) {
			t.Helper()
			synctest.Wait()
			tester.Frame()
			if builds != 2 || !tester.HasExactText("0"+state) || !tester.HasExactText("1"+state) {
				t.Errorf("want %s in retained columns, got %v builds=%d", state, tester.Texts(), builds)
			}
		}
		check("closed")
		expanded.Set(1, true)
		check("busy")
		result <- errors.New("offline")
		check("failed")
		if err := tester.Click("Retry"); err != nil {
			t.Fatal(err)
		}
		check("busy")
		// Recompute the visible rows while the retry is still in flight.
		order.Set(ui.SortOrder{Column: "Node"})
		check("busy")
		result <- nil
		check("open")
		if got := attempts.Load(); got != 2 {
			t.Fatalf("expected one load and one retry, got %d calls", got)
		}
		expanded.Clear()
		check("closed")
	})
}

func TestTreeTableExternalChildren(t *testing.T) {
	expanded := ui.NewSet[string]()
	children := ui.NewSignalFunc([]string(nil), slices.Equal[[]string])
	tt := ui.NewTester(func() {
		kit.TreeTable([]string{"root"}, func(name string) string { return name }, func(name string) []string {
			if name == "root" {
				return children.Get()
			}
			return nil
		}, []kit.TreeTableColumn[string]{{Title: "Name"}}, func(name string, _ int, _ kit.TreeTableCell) {
			ui.Text(name)
		}, kit.TreeTableOptions[string, string]{
			Expanded:    expanded,
			HasChildren: func(name string) bool { return name == "root" },
			Style:       []s.Attr{s.Height(220)},
		})
	}, 320, 260)
	checkRetained(t, tt)
	if err := tt.Click("Toggle expand"); err != nil || !expanded.PeekHas("root") {
		t.Fatalf("cannot request children through Expanded: %v", err)
	}
	children.Set([]string{"child"})
	tt.Frame()
	if !tt.HasExactText("child") {
		t.Fatalf("missing externally loaded child: %v", tt.Texts())
	}
}

func TestTreeTableBoundedExpansion(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		keys := []int{1, 2, 3, 4, 5, 6, 7, 8}
		started := make(chan int, len(keys))
		cancelled := make(chan int, len(keys))
		mounted := ui.NewSignal(true)
		expanded := ui.NewSet[int]()
		tester := ui.NewTesterWith(func() {
			ui.Show(mounted.Get, func() {
				kit.TreeTable(keys, func(i int) int { return i }, nil, []kit.TreeTableColumn[int]{{Title: "Node"}},
					func(i, _ int, _ kit.TreeTableCell) { ui.Text(strconv.Itoa(i)) },
					kit.TreeTableOptions[int, int]{
						Expanded: expanded, Style: []s.Attr{s.Height(220)}, HasChildren: func(int) bool { return true },
						LoadChildren: func(ctx context.Context, i int) ([]int, error) {
							started <- i
							<-ctx.Done()
							cancelled <- i
							return nil, ctx.Err()
						},
					})
			})
		}, 320, 260, ui.TesterOptions{ReduceMotion: true})
		checkRetained(t, tester)
		if err := tester.Click("Expand or collapse all"); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		if got := len(started); got != 4 {
			t.Errorf("started %d loads, want 4", got)
		}
		expanded.Set(1, false)
		tester.Frame()
		synctest.Wait()
		tester.Frame()
		synctest.Wait()
		if len(cancelled) != 1 || <-cancelled != 1 || len(started) != 5 {
			t.Fatalf("collapse failed to free a slot: started=%d cancelled=%d", len(started), len(cancelled))
		}
		mounted.Set(false)
		tester.Frame()
		synctest.Wait()
		tester.Frame()
		if len(cancelled) != 4 || len(started) != 5 {
			t.Fatalf("after unmount started=%d cancelled=%d", len(started), len(cancelled))
		}
	})
}

func TestTreeTableReopenIgnoresPostedResult(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		// Keep a second key expanded so this is a single-branch cancellation.
		expanded := ui.NewSet(1, 99)
		started := make(chan int, 3)
		finish := make(chan []int)
		defer close(finish)
		var window *ui.Context
		builds := 0
		tester := ui.NewTesterWith(func() {
			window = ui.Current()
			kit.TreeTable([]int{1}, func(i int) int { return i }, nil, []kit.TreeTableColumn[int]{{Title: "Node"}},
				func(i, _ int, c kit.TreeTableCell) {
					builds++
					ui.Text(func() string {
						if !c.HasChildren() {
							return "leaf"
						}
						if c.Loading() {
							return "busy"
						}
						return "branch"
					})
				}, kit.TreeTableOptions[int, int]{
					Expanded: expanded, Style: []s.Attr{s.Height(220)}, HasChildren: func(i int) bool { return i == 1 },
					LoadChildren: func(_ context.Context, key int) ([]int, error) {
						started <- key
						return <-finish, nil
					},
				})
		}, 320, 260, ui.TesterOptions{ReduceMotion: true})
		checkRetained(t, tester)
		synctest.Wait()
		<-started
		// Queue both events before the old result, then let the loader finish
		// before the UI consumes any of them.
		window.Post(func() { expanded.Delete(1) })
		window.Post(func() { expanded.Add(1) })
		finish <- []int{2}
		synctest.Wait()
		tester.Frame()
		synctest.Wait()
		if len(started) != 1 || !tester.HasExactText("busy") {
			t.Fatalf("reopen: starts=%d texts=%v", len(started), tester.Texts())
		}
		finish <- nil
		synctest.Wait()
		tester.Frame()
		if builds != 1 || !tester.HasExactText("leaf") || tester.HasExactText("Toggle expand") {
			t.Fatalf("empty result: builds=%d texts=%v", builds, tester.Texts())
		}
	})
}
