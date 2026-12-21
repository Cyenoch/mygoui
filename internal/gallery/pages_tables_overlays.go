package gallery

import (
	"cmp"
	"fmt"
	"path"
	"slices"
	"strings"
	"sync/atomic"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygostack/action"
	styled "github.com/Cyenoch/mygoui/internal/gallery/uiarcexamples"
	kit "github.com/Cyenoch/mygoui/uiarc"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/command"
)

type spendNode struct {
	ID        string
	Name      string
	Region    string
	Owner     string
	OwnerTone s.Color
	Resources int
	Monthly   int
	Children  []spendNode
}

func sampleSpendTree() []spendNode {
	return []spendNode{
		{
			ID: "platform", Name: "Platform", Owner: "Nathan", OwnerTone: s.Hex("#5eead4"), Resources: 48, Monthly: 4450,
			Children: []spendNode{
				{
					ID: "api-gw", Name: "API gateway", Owner: "Daniel", OwnerTone: s.Hex("#7dd3fc"), Resources: 16, Monthly: 2150,
					Children: []spendNode{
						{ID: "api-prod", Name: "api-prod", Region: "us-east-1", Owner: "Daniel", OwnerTone: s.Hex("#7dd3fc"), Resources: 12, Monthly: 1840},
						{ID: "api-staging", Name: "api-staging", Region: "us-east-1", Owner: "Daniel", OwnerTone: s.Hex("#7dd3fc"), Resources: 4, Monthly: 310},
					},
				},
				{
					ID: "auth", Name: "Auth service", Owner: "Olivia", OwnerTone: s.Hex("#c4b5fd"), Resources: 8, Monthly: 1180,
					Children: []spendNode{
						{ID: "oauth-edge", Name: "oauth-edge", Region: "global", Owner: "Olivia", OwnerTone: s.Hex("#c4b5fd"), Resources: 5, Monthly: 720},
						{ID: "token-signer", Name: "token-signer", Region: "us-east-1", Owner: "Olivia", OwnerTone: s.Hex("#c4b5fd"), Resources: 3, Monthly: 460},
					},
				},
				{ID: "runners", Name: "Build runners", Owner: "Marcus", OwnerTone: s.Hex("#f9a8d4"), Resources: 24, Monthly: 1120},
			},
		},
		{
			ID: "data", Name: "Data", Owner: "Chloe", OwnerTone: s.Hex("#86efac"), Resources: 21, Monthly: 4150,
			Children: []spendNode{
				{ID: "warehouse-pg", Name: "warehouse-pg", Region: "us-west-2", Owner: "Chloe", OwnerTone: s.Hex("#86efac"), Resources: 14, Monthly: 2950},
				{ID: "stream-ingest", Name: "stream-ingest", Region: "us-west-2", Owner: "Chloe", OwnerTone: s.Hex("#86efac"), Resources: 7, Monthly: 1200},
			},
		},
		{
			ID: "growth", Name: "Growth", Owner: "Ava", OwnerTone: s.Hex("#fde047"), Resources: 7, Monthly: 600,
			Children: []spendNode{
				{ID: "analytics-events", Name: "analytics-events", Region: "eu-west-1", Owner: "Ava", OwnerTone: s.Hex("#fde047"), Resources: 7, Monthly: 600},
			},
		},
		{
			ID: "legacy", Name: "Legacy services", Owner: "Nathan", OwnerTone: s.Hex("#a7f3d0"), Resources: 4, Monthly: 635,
			Children: []spendNode{
				{ID: "billing-v1", Name: "billing-v1", Region: "us-east-1", Owner: "Nathan", OwnerTone: s.Hex("#a7f3d0"), Resources: 4, Monthly: 635},
			},
		},
	}
}

func tablesAndListsPages() []*docPage {
	return []*docPage{
		{
			ID:       "TreeTable",
			Title:    "Tree table",
			Summary:  "A table with nested rows, tri-state selection, hierarchy-preserving sort, and lazy-loaded children.",
			Keywords: "tree table hierarchy nested sort tri-state spend",
			Code: `expanded := ui.NewSet("platform", "api-gw")
selected := ui.NewSet[string]()

kit.TreeTable(roots, func(n spendNode) string { return n.ID }, func(n spendNode) []spendNode {
	return n.Children
}, cols, func(n spendNode, col int, _ kit.TreeTableCell) {
	switch col {
	case 0:
		ui.Text(n.Name)
	case 1:
		ui.Text(n.Owner)
	case 2:
		ui.Textf("%d", n.Resources)
	case 3:
		ui.Textf("$%s", formatIntComma(n.Monthly))
	}
}, kit.TreeTableOptions[spendNode, string]{
	Label:      "Service spend",
	Selectable: true,
	Expanded:   expanded,
	Selected:   selected,
	ShowFooter: true,
	Summary: func(keys []string) string {
		if len(keys) == 0 {
			return "Select rows to total their spend"
		}
		return fmt.Sprintf("%d selected", len(keys))
	},
})`,
			WhenToUse: []string{
				"Display structured parent-child data where columns (owners, counts, budgets) must stay aligned.",
				"Roll up tri-state selection totals across nested groups without double-counting parent rows.",
			},
			WhenNotToUse: []string{
				"Use TreeView when rows only contain a label and optional icon without multi-column metrics.",
				"Use DataTable for flat datasets of thousands of rows with inline cell editing.",
			},
			API: []apiRow{
				{"roots", "ui.ListValue[Item]", "", "Top-level slice or reactive signal of root items"},
				{"children", "func(Item) []Item", "", "Returns immediate child slice for an item"},
				{"Selectable", "bool", "", "Enables cascading tri-state selection checkboxes"},
				{"Expanded / Selected", "*ui.Set[Key]", "", "Caller-owned sets for expansion and selection state"},
				{"LoadChildren", "func(Item) ([]Item, error)", "", "Optional async lazy-loading hook with error retry"},
				{"ShowFooter / Summary", "bool / func([]Key) string", "", "Bottom selection summary bar with Clear and Reset"},
			},
			Keyboard: []keyRow{
				{"↑ / ↓", "Move focus across visible tree rows"},
				{"← / →", "Collapse / expand row or move to parent / first child"},
				{"Space", "Toggle tri-state selection of focused row"},
				{"Enter", "Toggle expansion or trigger OnActivate"},
				{"Cmd+A", "Select or clear all rows"},
			},
			A11yNote: "Exposed with RoleTreeGrid and RoleRow headers; hierarchy depth and expanded states synchronize cleanly.",
			Preview: func(_ int) {
				tokens := kit.CurrentTokens()
				roots := sampleSpendTree()
				leafSpend := map[string]int{}
				var walk func([]spendNode)
				walk = func(nodes []spendNode) {
					for _, n := range nodes {
						if len(n.Children) == 0 {
							leafSpend[n.ID] = n.Monthly
						} else {
							walk(n.Children)
						}
					}
				}
				walk(roots)

				expanded := ui.NewSet("platform", "api-gw")
				selected := ui.NewSet[string]()
				sortOrder := ui.NewSignal(ui.SortOrder{})

				cols := []kit.TreeTableColumn[spendNode]{
					{
						ID: "Name", Title: "Name", MinWidth: 180, Sortable: true,
						Compare: func(a, b spendNode) int { return strings.Compare(a.Name, b.Name) },
					},
					{ID: "Owner", Title: "Owner", Width: 118},
					{
						ID: "Resources", Title: "Resources", Width: 118, Align: s.End, Sortable: true,
						Compare: func(a, b spendNode) int { return cmp.Compare(a.Resources, b.Resources) },
					},
					{
						ID: "Monthly", Title: "Monthly", Width: 98, Align: s.End, Sortable: true,
						Compare: func(a, b spendNode) int { return cmp.Compare(a.Monthly, b.Monthly) },
					},
				}

				tableViewport(628, func() {
					kit.TreeTable(roots, func(n spendNode) string { return n.ID }, func(n spendNode) []spendNode {
						return n.Children
					}, cols, func(n spendNode, col int, cell kit.TreeTableCell) {
						switch col {
						case 0:
							weight := kit.TypeScale.BodyWeight
							if cell.Depth == 0 {
								weight = kit.TypeScale.LabelWeight
							}
							ui.Text(n.Name).BaseStyle(s.FontSize(kit.TypeScale.SM), s.FontWeight(weight), s.SingleLine(true)).
								Style(s.TextColor(func() s.Color { return tokens().Foreground }))
							if n.Region != "" {
								ui.Text(n.Region).BaseStyle(s.FontSize(kit.TypeScale.XS), s.SingleLine(true)).
									Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
							}
						case 1:
							ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.MinWidth(0)).Children(func() {
								ui.Box().BaseStyle(s.Size(20), s.Radius(999), s.NoShrink(true), s.Background(n.OwnerTone))
								ui.Text(n.Owner).BaseStyle(s.FontSize(kit.TypeScale.SM), s.SingleLine(true)).
									Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
							})
						case 2:
							ui.Textf("%d", n.Resources).BaseStyle(s.FontSize(kit.TypeScale.SM), s.FontFeatures("tnum")).
								Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
						case 3:
							ui.Textf("$%s", formatIntComma(n.Monthly)).BaseStyle(s.FontSize(kit.TypeScale.SM), s.FontFeatures("tnum")).
								Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
						}
					}, kit.TreeTableOptions[spendNode, string]{
						Label:      "Service spend tree",
						Selectable: true,
						Expanded:   expanded,
						Selected:   selected,
						Sort:       sortOrder,
						ShowFooter: true,
						RowLabel:   func(n spendNode) string { return n.Name },
						Style:      []s.Attr{s.Height(442)},
						Summary: func(keys []string) string {
							if len(keys) == 0 {
								return "Select rows to total their spend"
							}
							total := 0
							leafCount := 0
							for _, k := range keys {
								if v, ok := leafSpend[k]; ok {
									total += v
									leafCount++
								}
							}
							if leafCount == 0 {
								return fmt.Sprintf("%d selected", len(keys))
							}
							return fmt.Sprintf("%d service(s) selected · $%s/mo", leafCount, formatIntComma(total))
						},
						OnReset: func() {
							selected.Clear()
							sortOrder.Set(ui.SortOrder{})
							expanded.Replace("platform", "api-gw")
						},
					})
				})
			},
			Variants: func(_ int) {
				demoPanel("Lazy-loaded branch with retry", func() {
					type lazyFolder struct {
						ID, Name, Kind string
						HasKids        bool
					}
					roots := []lazyFolder{
						{ID: "cluster-a", Name: "us-east-prod", Kind: "Cluster", HasKids: true},
						{ID: "cluster-b", Name: "eu-west-edge", Kind: "Cluster", HasKids: true},
					}
					var clusterBAttempts atomic.Int32
					kit.TreeTable(roots, func(f lazyFolder) string { return f.ID }, nil, []kit.TreeTableColumn[lazyFolder]{
						{ID: "Name", Title: "Cluster", MinWidth: 180},
						{ID: "Kind", Title: "Type", Width: 110},
					}, func(f lazyFolder, col int, _ kit.TreeTableCell) {
						if col == 0 {
							ui.Text(f.Name).BaseStyle(s.FontSize(kit.TypeScale.SM))
						} else {
							kit.BadgeWith(f.Kind, kit.BadgeOptions{Tone: kit.BadgeNeutral})
						}
					}, kit.TreeTableOptions[lazyFolder, string]{
						Label:       "Lazy clusters",
						Style:       []s.Attr{s.Height(210)},
						HasChildren: func(f lazyFolder) bool { return f.HasKids },
						LoadChildren: func(f lazyFolder) ([]lazyFolder, error) {
							if f.ID == "cluster-b" && clusterBAttempts.Add(1) == 1 {
								return nil, fmt.Errorf("timeout")
							}
							return []lazyFolder{
								{ID: f.ID + "-1", Name: f.ID + "-node-01", Kind: "Worker"},
								{ID: f.ID + "-2", Name: f.ID + "-node-02", Kind: "Worker"},
							}, nil
						},
					})
				})
			},
		},
		{
			ID:       "DataTable",
			Title:    "Data table",
			Summary:  "Virtualized 10,000-row table with sortable headers, restrained selection wash, and inline EditableText.",
			Keywords: "datatable table sort edit 10000 virtual",
			Code: `rows := kit.TableRows(items, match, order.Get(), compare)
table := kit.DataTable(rows, keyFn, columns, cellFn, kit.TableOptions{
	Label: "Records",
	Style: []s.Attr{s.Height(360)},
}).Sort(order).Select(selected).TypeToEdit()`,
			WhenToUse: []string{
				"Render large flat datasets (1,000+ rows) with sorting, filtering, and keyboard selection.",
			},
			API: []apiRow{
				{"DataTable", "func(Items, key, cols, cell, TableOptions)", "", "Virtualized table with 48px default row height"},
				{"TableRows", "func([]Item, match, SortOrder, compare)", "", "Filters and stably sorts rows without mutating input"},
			},
			Keyboard: []keyRow{
				{"↑ / ↓", "Navigate table rows"},
				{"Type", "Jump to matching row or begin inline edit"},
			},
			Preview: func(_ int) {
				const total = 10_000
				items := make([]int, total)
				names := make([]*ui.Signal[string], total+1)
				for i := range items {
					idx := i + 1
					items[i] = idx
					names[idx] = ui.NewSignal(fmt.Sprintf("Record %05d", idx))
				}
				query := ui.NewSignal("")
				order := ui.NewSignal(ui.SortOrder{})
				var table *ui.TableElement[int, int]
				rows := func() []int {
					term := strings.ToLower(strings.TrimSpace(query.Get()))
					var match func(int) bool
					if term != "" {
						match = func(idx int) bool {
							return strings.Contains(strings.ToLower(names[idx].Get()), term)
						}
					}
					return kit.TableRows(items, match, order.Get(), func(col string, left, right int) int {
						if col == "Name" {
							return strings.Compare(names[left].Get(), names[right].Get())
						}
						return cmp.Compare(left, right)
					})
				}
				cols := []ui.TableColumn{
					{Title: "Name", Sortable: true, MinWidth: 160},
					{Title: "Team", Width: 130},
					{Title: "ID", Width: 90, Align: s.End, Sortable: true},
				}
				demoStack(func() {
					demoRow(func() {
						kit.SearchInput(query, kit.InputOptions{
							Label: "Filter records", Placeholder: "Filter 10,000 records...",
							Style: []s.Attr{s.Width(220), s.MinHeight(36), s.Height(36)},
						})
						ui.Spacer()
						kit.Button("First row", kit.ButtonOptions{Size: kit.Small, Variant: kit.Secondary}).OnClick(func() {
							table.Rows.ScrollTo(0, s.Start)
						})
						kit.Button("Last row", kit.ButtonOptions{Size: kit.Small, Variant: kit.Secondary}).OnClick(func() {
							table.Rows.ScrollToEnd()
						})
					})
					tableViewport(382, func() {
						table = kit.DataTable(rows, func(i int) int { return i }, cols, func(idx, col int) {
							switch col {
							case 0:
								ui.EditableText(names[idx])
							case 1:
								ui.Text([]string{"Design", "Platform", "Security"}[idx%3])
							case 2:
								ui.Textf("%d", idx)
							}
						}, kit.TableOptions{
							Label: "Records",
							Style: []s.Attr{s.Height(340)},
							Empty: func() { kit.EmptyState("No matching records", kit.NoticeOptions{}) },
						}).Sort(order).Select(ui.NewSignal(1)).TypeToEdit()
					})
				})
			},
		},
		{
			ID:       "VirtualList",
			Title:    "Virtual list",
			Summary:  "Bordered 10,000-row virtualized list with subtle dividers, smooth selection, and programmatic scroll-to.",
			Keywords: "list virtual 10000 scroll",
			Code: `list := kit.VirtualList(items, keyFn, func(item int, row ui.ListRow) {
	ui.Textf("Record %05d", item)
}, kit.ListOptions{Label: "Results", RowHeight: 40}).Select(selected)`,
			WhenToUse: []string{
				"Render large vertical collections without allocating DOM/element nodes for offscreen rows.",
			},
			API: []apiRow{
				{"RowHeight", "float32", "", "Fixed virtual row height in DIPs"},
				{"Borderless", "bool", "", "Omits outer 1px border container"},
			},
			Keyboard: []keyRow{
				{"↑ / ↓ / Home / End", "Move row selection and scroll into view"},
			},
			Preview: func(_ int) {
				items := make([]int, 10_000)
				for i := range items {
					items[i] = i + 1
				}
				selected := ui.NewSignal(1)
				var list *ui.ListElement[int, int]
				demoStack(func() {
					demoRow(func() {
						kit.Button("Jump to top", kit.ButtonOptions{Size: kit.Small, Variant: kit.Secondary}).OnClick(func() { list.ScrollTo(0, s.Start) })
						kit.Button("Jump to #5000", kit.ButtonOptions{Size: kit.Small, Variant: kit.Secondary}).OnClick(func() { list.ScrollTo(4999, s.Center) })
						kit.Button("Jump to end", kit.ButtonOptions{Size: kit.Small, Variant: kit.Secondary}).OnClick(func() { list.ScrollToEnd() })
					})
					list = kit.VirtualList(items, func(i int) int { return i }, func(idx int, _ ui.ListRow) {
						ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill)).Children(func() {
							ui.Textf("Deployment #%05d", idx).BaseStyle(s.FontSize(kit.TypeScale.SM), s.FontFeatures("tnum"))
							kit.BadgeWith([]string{"Ready", "Synced", "Active"}[idx%3], kit.BadgeOptions{Tone: kit.BadgeNeutral})
						})
					}, kit.ListOptions{Label: "Virtual rows", RowHeight: 40, Style: []s.Attr{s.Height(260)}}).
						Select(selected).
						RowLabel(func(idx int) string { return fmt.Sprintf("Deployment #%05d", idx) })
				})
			},
		},
		{
			ID:       "TreeView",
			Title:    "Tree view",
			Summary:  "Expandable hierarchical file/category tree with 1px ancestor guide lines and keyboard navigation.",
			Keywords: "tree view files folders hierarchy",
			Code: `kit.TreeView(roots, keyFn, childrenFn, func(name string, row ui.TreeRow) {
	ui.Text(name)
}, kit.ListOptions{Label: "Project files"}).Expanded(expanded)`,
			WhenToUse: []string{
				"Browse hierarchical file trees, workspaces, or nested categories.",
			},
			API: []apiRow{
				{"roots", "ui.ListValue[Item]", "", "Root nodes"},
				{"children", "func(Item) []Item", "", "Child resolver per node"},
			},
			Keyboard: []keyRow{
				{"← / →", "Collapse or expand tree nodes"},
				{"↑ / ↓", "Move between visible nodes"},
			},
			Preview: func(_ int) {
				folders := map[string][]string{
					"mygoui":           {"cmd", "internal", "titlebar.go", "treetable.go"},
					"cmd":              {"cmd/gallery"},
					"internal":         {"internal/gallery"},
					"internal/gallery": {"chrome.go", "stage.go"},
				}
				kit.TreeView([]string{"mygoui"}, func(n string) string { return n }, func(n string) []string {
					return folders[n]
				}, func(n string, _ ui.TreeRow) {
					ui.Text(path.Base(n)).BaseStyle(s.FontSize(kit.TypeScale.SM))
				}, kit.ListOptions{Label: "Repository tree", Style: []s.Attr{s.Height(240)}}).
					Select(ui.NewSignal("mygoui")).
					Expanded(ui.NewSet("mygoui", "cmd", "internal", "internal/gallery"))
			},
		},
		{
			ID:       "ReorderableList",
			Title:    "Reorderable list",
			Summary:  "Drag-handle and Alt+Up/Down keyboard-reorderable list with neighbor displacement animations.",
			Keywords: "reorderable drag sort list priority",
			Code: `kit.ReorderableList(items, keyFn, rowFn, kit.ReorderableOptions[taskItem, string]{
	Label:        "Priority queue",
	ShowPosition: true,
	OnReorder:    applyReorder,
})`,
			WhenToUse: []string{
				"Let users prioritize queues, playlists, or navigation sections.",
			},
			API: []apiRow{
				{"OnReorder", "func(rows []int, to int)", "", "Callback invoked when items are moved"},
				{"ShowPosition", "bool", "", "Displays 1-based tabular-nums rank badge"},
			},
			Keyboard: []keyRow{
				{"Alt+↑ / Alt+↓", "Move focused row up or down"},
			},
			Preview: func(_ int) {
				items := ui.NewSignalFunc([]string{"Audit tokens", "Unify titlebar chrome", "Build 3-column stage", "Verify 2x Retina"}, slices.Equal)
				kit.ReorderableList(items, func(s string) string { return s }, func(item string, _ ui.ListRow) {
					ui.Text(item).BaseStyle(s.FontSize(kit.TypeScale.SM))
				}, kit.ReorderableOptions[string, string]{
					Label:        "Milestone checklist",
					ShowPosition: true,
					Style:        []s.Attr{s.Height(248)},
					OnReorder: func(rows []int, to int) {
						cur := slices.Clone(items.Peek())
						if len(rows) == 1 && rows[0] >= 0 && rows[0] < len(cur) && to >= 0 && to < len(cur) {
							moved := cur[rows[0]]
							cur = slices.Delete(cur, rows[0], rows[0]+1)
							cur = slices.Insert(cur, to, moved)
							items.Set(cur)
						}
					},
				})
			},
		},
		{
			ID:       "FilterToolbar",
			Title:    "Filter toolbar",
			Summary:  "Unified search input, attribute filter menu, active filter chips, tabular result count, and reset action.",
			Keywords: "filter toolbar search chips facet",
			Code: `filters := ui.NewSignal([]kit.FilterChip{{ID: "status", Label: "Status", Value: "Active"}})
kit.FilterToolbar(filters, kit.FilterToolbarOptions{
	Query:  query,
	Fields: fields,
})`,
			WhenToUse: []string{
				"Combine free-text search with multi-facet structured filter chips above a table or list.",
			},
			API: []apiRow{
				{"filters", "*ui.Signal[[]FilterChip]", "", "Active filter chips"},
				{"Fields", "[]FilterField", "", "Available attributes and option values"},
				{"ResultCount", "func() string", "", "Right-aligned tabular-nums summary"},
			},
			Keyboard: []keyRow{
				{"Backspace / Click X", "Remove active filter chip"},
			},
			Preview: func(_ int) {
				query := ui.NewSignal("")
				filters := ui.NewSignalFunc([]kit.FilterChip{
					{ID: "status", Label: "Status", Value: "Active"},
				}, slices.Equal)
				fields := []kit.FilterField{
					{ID: "status", Label: "Status", Options: []kit.FilterOption{
						{Value: "Active"}, {Value: "Paused"}, {Value: "Archived"},
					}},
					{ID: "region", Label: "Region", Options: []kit.FilterOption{
						{Value: "us-east-1"}, {Value: "eu-west-1"},
					}},
				}
				kit.FilterToolbar(filters, kit.FilterToolbarOptions{
					Label:  "Service filters",
					Query:  query,
					Fields: fields,
					ResultCount: func() string {
						return fmt.Sprintf("%d filter(s) active", len(filters.Get()))
					},
				})
			},
		},
		{
			ID:       "FilterableCollection",
			Title:    "Filterable collection",
			Summary:  "Ready-made SearchInput paired with a virtualized list and automatic query match highlighting.",
			Keywords: "collection filterable search list",
			Code: `kit.FilterableCollection(kit.Collection[string, string]{
	Items:    func() []string { return items },
	Key:      func(s string) string { return s },
	Name:     func(s string) string { return s },
	Selected: selected,
	Query:    query,
})`,
			WhenToUse: []string{
				"Scaffold searchable side lists or master-detail item pickers with zero boilerplate.",
			},
			API: []apiRow{
				{"Collection", "Collection[Item, Key]", "", "Data source, key/name mappers, Selected & Query signals"},
			},
			Keyboard: []keyRow{
				{"↑ / ↓", "Navigate filtered list items"},
			},
			Preview: func(_ int) {
				items := []string{"TreeTable", "DataTable", "FilterToolbar", "CommandPalette", "ToastStack", "ScrollArea", "TitleBar"}
				selected := ui.NewSignal("TreeTable")
				query := ui.NewSignal("")
				kit.FilterableCollection(kit.Collection[string, string]{
					Items:    func() []string { return items },
					Key:      func(v string) string { return v },
					Name:     func(v string) string { return v },
					Selected: selected,
					Query:    query,
					Search:   kit.InputOptions{Label: "Search components", Placeholder: "Filter list..."},
					List:     kit.ListOptions{Label: "Components", Style: []s.Attr{s.Height(210)}},
					Empty:    "No matching component",
				})
			},
		},
	}
}

func overlaysAndMenusPages() []*docPage {
	return []*docPage{
		{
			ID:       "Dialog",
			Title:    "Dialog",
			Summary:  "SurfaceRaised modal dialog with structured header, close button, Escape dismissal, and spring entrance.",
			Keywords: "dialog modal overlay popup",
			Code: `open := ui.NewSignal(false)
kit.Button("Open dialog", kit.ButtonOptions{}).OnClick(func() { open.Set(true) })
kit.Dialog(open, kit.ModalOptions{
	Title:       "Invite member",
	Description: "Send a workspace invitation via email.",
	Footer: func() {
		kit.Button("Send invite", kit.ButtonOptions{}).OnClick(func() { open.Set(false) })
	},
}, func() {
	kit.TextInput(ui.NewSignal(""), kit.InputOptions{Placeholder: "teammate@company.com"})
})`,
			WhenToUse: []string{
				"Present focused tasks, forms, or confirmations that require user attention before returning.",
			},
			API: []apiRow{
				{"open", "*ui.Signal[bool]", "", "Controls dialog visibility"},
				{"Title / Description", "string", "", "Structured header text"},
				{"Footer", "func()", "", "Right-aligned footer action slot"},
			},
			Keyboard: []keyRow{
				{"Escape", "Dismiss dialog and restore trigger focus"},
			},
			Preview: func(_ int) {
				open := ui.NewSignal(false)
				email := ui.NewSignal("olivia@uiarc.dev")
				kit.Button("Open Dialog", kit.ButtonOptions{Variant: kit.Primary}).OnClick(func() { open.Set(true) })
				kit.Dialog(open, kit.ModalOptions{
					Title:       "Invite collaborator",
					Description: "Collaborators receive read/write access to this project.",
					Footer: func() {
						kit.Button("Cancel", kit.ButtonOptions{Variant: kit.Secondary}).OnClick(func() { open.Set(false) })
						kit.Button("Send invite", kit.ButtonOptions{Variant: kit.Primary}).OnClick(func() {
							open.Set(false)
							ui.Current().AddToast(ui.Toast{Title: "Invitation sent to " + email.Peek()})
						})
					},
				}, func() {
					kit.TextInput(email, kit.InputOptions{Label: "Email address", Placeholder: "name@company.com"})
				})
			},
		},
		{
			ID:       "AlertDialog",
			Title:    "Alert dialog",
			Summary:  "Blocking confirmation modal that prevents accidental backdrop/Escape dismissal on destructive paths.",
			Keywords: "alert dialog confirm destructive delete",
			Code: `open := ui.NewSignal(false)
kit.AlertDialog(open, "Delete project?", "This permanently removes all deployments.",
	ui.AlertButton{Label: "Cancel"},
	ui.AlertButton{Label: "Delete", Destructive: true, OnClick: deleteFn},
)`,
			WhenToUse: []string{
				"Require deliberate confirmation before irreversible operations.",
			},
			API: []apiRow{
				{"buttons", "...ui.AlertButton", "", "Cancel and Primary/Destructive action buttons"},
			},
			Keyboard: []keyRow{
				{"Tab", "Cycle between Cancel and confirm buttons"},
			},
			Preview: func(_ int) {
				open := ui.NewSignal(false)
				kit.Button("Trigger AlertDialog", kit.ButtonOptions{Variant: kit.Danger}).OnClick(func() { open.Set(true) })
				kit.AlertDialog(open, "Archive workspace?", "Archived workspaces become read-only for all members.",
					ui.AlertButton{Label: "Cancel"},
					ui.AlertButton{Label: "Archive", Destructive: true, OnClick: notifyAction("Workspace archived")},
				)
			},
		},
		{
			ID:       "Sheet",
			Title:    "Sheet",
			Summary:  "Bottom-anchored SurfaceRaised sheet with drag grabber pill and structured header/footer.",
			Keywords: "sheet bottom modal drawer grabber",
			Code: `open := ui.NewSignal(false)
kit.Sheet(open, kit.ModalOptions{Title: "Export snapshot"}, func() {
	ui.Text("Choose SVG, PNG, or PDF.")
})`,
			WhenToUse: []string{
				"Present contextual actions or previews rising smoothly from the bottom edge.",
			},
			API: []apiRow{
				{"ModalOptions", "ModalOptions", "", "Title, Description, Footer, HideClose"},
			},
			Keyboard: []keyRow{
				{"Escape", "Close sheet"},
			},
			Preview: func(_ int) {
				open := ui.NewSignal(false)
				kit.Button("Open Sheet", kit.ButtonOptions{Variant: kit.Secondary}).OnClick(func() { open.Set(true) })
				kit.Sheet(open, kit.ModalOptions{
					Title:       "Export release bundle",
					Description: "Select artifacts to bundle for distribution.",
					Footer: func() {
						kit.Button("Close", kit.ButtonOptions{Variant: kit.Secondary}).OnClick(func() { open.Set(false) })
						kit.Button("Export", kit.ButtonOptions{Variant: kit.Primary}).OnClick(func() {
							open.Set(false)
							ui.Current().AddToast(ui.Toast{Title: "Bundle exported"})
						})
					},
				}, func() {
					kit.Checkbox(ui.NewSignal(true), "Include macOS universal binary", kit.CheckOptions{})
					kit.Checkbox(ui.NewSignal(true), "Include WebAssembly build", kit.CheckOptions{})
				})
			},
		},
		{
			ID:       "Drawer",
			Title:    "Drawer",
			Summary:  "Four-edge sliding drawer (Left, Right, Top, Bottom) with SurfaceRaised elevation and responsive scrim.",
			Keywords: "drawer slide panel left right top bottom",
			Code: `open := ui.NewSignal(false)
kit.Drawer(open, kit.ModalOptions{
	Side:  kit.DrawerRight,
	Title: "Inspector",
}, func() {
	ui.Text("Inspector details")
})`,
			WhenToUse: []string{
				"Show secondary navigation on compact viewports or slide-over detail inspectors.",
			},
			API: []apiRow{
				{"Side", "DrawerSide", "", "DrawerRight, DrawerLeft, DrawerTop, or DrawerBottom"},
			},
			Keyboard: []keyRow{
				{"Escape", "Dismiss drawer"},
			},
			Preview: func(_ int) {
				demoRow(func() {
					for _, side := range []struct {
						name string
						s    kit.DrawerSide
					}{
						{"Right drawer", kit.DrawerRight},
						{"Left drawer", kit.DrawerLeft},
					} {
						open := ui.NewSignal(false)
						kit.Button(side.name, kit.ButtonOptions{Variant: kit.Secondary}).OnClick(func() { open.Set(true) })
						kit.Drawer(open, kit.ModalOptions{
							Side:        side.s,
							Title:       side.name,
							Description: "Slide-over panel with SurfaceRaised contrast.",
							Footer: func() {
								kit.Button("Done", kit.ButtonOptions{}).OnClick(func() { open.Set(false) })
							},
						}, func() {
							demoMutedNote("Press Escape or click Done to close.")
						})
					}
				})
			},
		},
		{
			ID:       "Popover",
			Title:    "Popover",
			Summary:  "Anchor-positioned floating panel with SurfaceRaised background, 12 placements, and outside-click dismissal.",
			Keywords: "popover floating anchored panel",
			Code: `open := ui.NewSignal(false)
anchor := kit.Button("Configure", kit.ButtonOptions{}).OnClick(func() { open.Set(!open.Peek()) })
kit.Popover(anchor, open, kit.PopoverOptions{Placement: ui.Placement{Side: ui.SideBottom, Align: s.Start}}, func() {
	ui.Text("Popover content")
})`,
			WhenToUse: []string{
				"Host rich interactive settings or quick forms anchored directly to a button.",
			},
			API: []apiRow{
				{"Placement", "ui.Placement", "", "BottomStart, BottomEnd, Top, Right, etc."},
			},
			Keyboard: []keyRow{
				{"Escape", "Close popover and return focus to anchor"},
			},
			Preview: func(_ int) {
				open := ui.NewSignal(false)
				anchor := kit.Button("Open Popover", kit.ButtonOptions{Variant: kit.Secondary}).OnClick(func() {
					open.Set(!open.Peek())
				})
				kit.Popover(anchor, open, kit.PopoverOptions{
					Placement: ui.Placement{Side: ui.SideBottom, Align: s.Start, Offset: 6},
					Style:     []s.Attr{s.Width(260), s.Gap(10)},
				}, func() {
					ui.Text("Quick limits").BaseStyle(s.FontSize(kit.TypeScale.SM), s.FontWeight(kit.TypeScale.LabelWeight))
					kit.Switch(ui.NewSignal(true), "Rate limiting", kit.CheckOptions{})
					kit.Button("Apply", kit.ButtonOptions{Size: kit.Small}).OnClick(func() { open.Set(false) })
				})
			},
		},
		{
			ID:       "Popconfirm",
			Title:    "Popconfirm",
			Summary:  "Lightweight anchored confirmation bubble for quick inline actions without darkening the entire screen.",
			Keywords: "popconfirm confirm popover destructive inline",
			Code: `open := ui.NewSignal(false)
anchor := kit.Button("Revoke key", kit.ButtonOptions{Variant: kit.Danger}).OnClick(func() { open.Set(true) })
kit.Popconfirm(anchor, open, kit.PopconfirmOptions{
	Title:       "Revoke this API key?",
	Destructive: true,
	OnConfirm:   revokeFn,
})`,
			WhenToUse: []string{
				"Confirm single-item deletions or resets inline while keeping page context visible.",
			},
			API: []apiRow{
				{"Destructive", "bool", "", "Shows warning indicator and Danger confirm styling"},
				{"Loading", "func() bool", "", "Optional busy state during async confirmation"},
			},
			Keyboard: []keyRow{
				{"Escape", "Cancel and dismiss"},
			},
			Preview: func(_ int) {
				open := ui.NewSignal(false)
				anchor := kit.Button("Revoke token", kit.ButtonOptions{Variant: kit.Danger}).OnClick(func() { open.Set(true) })
				kit.Popconfirm(anchor, open, kit.PopconfirmOptions{
					Title:        "Revoke token?",
					Description:  "Active clients using this token will immediately lose access.",
					ConfirmLabel: "Revoke",
					Destructive:  true,
					OnConfirm:    notifyAction("Token revoked"),
				})
			},
		},
		{
			ID:       "HoverCard",
			Title:    "Hover card",
			Summary:  "Rich preview card shown on pointer hover or keyboard focus without stealing focus.",
			Keywords: "hover card preview profile card",
			Code: `anchor := kit.Link("@mygoui", "https://github.com/Cyenoch/mygoui", kit.LinkOptions{})
kit.HoverCard(anchor, ui.PreviewCardOptions{}, func() {
	ui.Text("mygoui · Native Go UI Kit")
})`,
			WhenToUse: []string{
				"Reveal supplementary profile, repository, or metric previews on hover.",
			},
			API: []apiRow{
				{"options", "ui.PreviewCardOptions", "", "Hover open/close delays and placement"},
			},
			Keyboard: []keyRow{
				{"Tab / Focus", "Reveal card for keyboard users"},
			},
			Preview: func(_ int) {
				anchor := kit.Button("Hover for profile card", kit.ButtonOptions{Variant: kit.Secondary})
				kit.HoverCard(anchor, ui.PreviewCardOptions{}, func() {
					demoStack(func() {
						demoRow(func() {
							kit.AvatarWith("Nathaniel Cole", kit.AvatarOptions{Size: kit.AvatarMD, Status: kit.AvatarOnline})
							ui.Column().BaseStyle(s.Gap(2)).Children(func() {
								ui.Text("Nathaniel Cole").BaseStyle(s.FontSize(kit.TypeScale.SM), s.FontWeight(kit.TypeScale.LabelWeight))
								demoMutedNote("Staff UI Engineer · Platform")
							})
						})
						demoMutedNote("Maintains TreeTable, TitleBar, and Oklab design tokens.")
					})
				})
			},
		},
		{
			ID:       "Tooltip",
			Title:    "Tooltip",
			Summary:  "High-contrast floating hint supporting directional placement and pointer-following mode.",
			Keywords: "tooltip hint hover label",
			Code: `btn := kit.Button("Sync", kit.ButtonOptions{Variant: kit.Secondary})
kit.Tooltip(btn, "Synchronize remote branches", kit.Override{})`,
			WhenToUse: []string{
				"Explain icon-only buttons or truncated labels concisely.",
			},
			API: []apiRow{
				{"Tooltip", "func(Element, Text, Override)", "", "Standard anchored tooltip"},
				{"TooltipWith", "func(Element, Text, TooltipOptions)", "", "Custom Placement or FollowsPointer"},
			},
			Keyboard: []keyRow{
				{"Focus", "Displays tooltip after hover/focus delay"},
			},
			Preview: func(_ int) {
				demoRow(func() {
					kit.Tooltip(kit.Button("Hover me", kit.ButtonOptions{Variant: kit.Secondary}), "Instant keyboard & pointer tooltip", kit.Override{})
					kit.TooltipWith(kit.Button("Follow pointer", kit.ButtonOptions{Variant: kit.Ghost}), "Tracks cursor position", kit.TooltipOptions{FollowsPointer: true})
				})
			},
		},
		styledPage("Menu", "Menu", styled.Menu,
			"Choose a command from a UIArc popup with optional check items and submenus.",
			[]apiRow{
				{"label", "string", "required", "Trigger text."},
				{"build", "func(*MenuItems)", "required", "Build commands, check items, separators and submenus when the menu opens."},
			}, keyRow{"↑ / ↓", "Navigate commands."}, keyRow{"Escape", "Dismiss the menu."}),
		styledPage("Menubar", "Menubar", styled.Menubar,
			"Organize document actions into menus along a shared keyboard navigation row.",
			[]apiRow{
				{"label", "string", "required", "Accessible name of the menu bar."},
				{"build", "func(*MenubarItems)", "required", "Add named menus with their own command lists."},
			}, keyRow{"← / →", "Move between menus."}),
		{
			ID:       "DropdownMenu",
			Title:    "Dropdown menu",
			Summary:  "Menu trigger with SurfaceRaised panel, neutral hover wash, checkable MenuCheckbox, and radio MenuRadio items.",
			Keywords: "dropdown menu checkbox radio submenu",
			Code: `kit.DropdownMenu("Options", func(m *ui.Menu) {
	kit.MenuCheckbox(m, "Show hidden files", showHidden)
	m.Separator()
	m.Item("Export CSV").OnClick(exportCSV)
}, kit.DropdownOptions{Trigger: kit.ButtonOptions{Variant: kit.Secondary}})`,
			WhenToUse: []string{
				"Group secondary commands, toggles, or submenus behind a single button.",
			},
			API: []apiRow{
				{"Trigger", "ButtonOptions", "", "Styles the menu trigger button"},
				{"MenuCheckbox / MenuRadio", "helpers", "", "Stateful check and radio rows inside *ui.Menu"},
			},
			Keyboard: []keyRow{
				{"↑ / ↓ / → / ←", "Navigate items and open submenus"},
				{"Enter", "Invoke selected menu item"},
			},
			Preview: func(_ int) {
				showHidden := ui.NewSignal(true)
				density := ui.NewSignal("Regular")
				kit.DropdownMenu("View options", func(m *ui.Menu) {
					kit.MenuCheckbox(m, "Show line numbers", showHidden)
					m.Separator()
					kit.MenuRadio(m, "Compact", density, "Compact")
					kit.MenuRadio(m, "Regular", density, "Regular")
					kit.MenuRadio(m, "Relaxed", density, "Relaxed")
					m.Separator()
					m.Submenu("Export as", func(sub *ui.Menu) {
						sub.Item("PNG (2x Retina)").OnClick(notifyAction("Exported PNG"))
						sub.Item("SVG vector").OnClick(notifyAction("Exported SVG"))
					})
				}, kit.DropdownOptions{Trigger: kit.ButtonOptions{Variant: kit.Secondary}})
			},
		},
		{
			ID:       "ContextMenu",
			Examples: []exampleSpec{compiledExample("uiarcexamples", "DrawnContextMenu", "Right-click the file for a UIArc menu", styled.DrawnContextMenu)},
			Title:    "Context menu",
			Summary:  "Right-click / Shift+F10 context menu with clean SurfaceRaised styling and zero purple selection bars.",
			Keywords: "context menu right click popup",
			Code: `target := kit.Surface(func() { ui.Text("Right-click here") }, s.Padding(16))
kit.ContextMenu(target, func(m *ui.Menu) {
	m.Item("Duplicate").OnClick(duplicateFn)
	m.Item("Archive").OnClick(archiveFn)
})`,
			WhenToUse: []string{
				"Provide contextual row or canvas actions on secondary click.",
			},
			API: []apiRow{
				{"target", "ui.Element", "", "Element receiving right-click context menu"},
				{"build", "func(*ui.Menu)", "", "Populates menu items on open"},
			},
			Keyboard: []keyRow{
				{"Shift+F10 / ContextMenu key", "Open context menu via keyboard"},
			},
			Preview: func(_ int) {
				target := kit.SurfaceMuted(func() {
					demoRow(func() {
						ui.Icon(lucide.MousePointerClick()).BaseStyle(s.Size(16))
						ui.Text("Right-click anywhere on this surface").BaseStyle(s.FontSize(kit.TypeScale.SM))
					})
				}, s.Padding(18, 22), s.Radius(14))
				kit.ContextMenu(target, func(m *ui.Menu) {
					m.Item("Copy reference").OnClick(notifyAction("Copied reference"))
					m.Item("Duplicate item").OnClick(notifyAction("Duplicated item"))
					m.Separator()
					m.Item("Delete").OnClick(notifyAction("Deleted item"))
				})
			},
		},
		{
			ID:       "SplitButton",
			Title:    "Split button",
			Summary:  "Joined primary action button and attached dropdown chevron sharing matching height and SurfaceRaised menu.",
			Keywords: "split button action menu export",
			Code: `kit.SplitButton("Deploy", deployFn, func(m *ui.Menu) {
	m.Item("Deploy to Staging").OnClick(stagingFn)
	m.Item("Schedule Rollout").OnClick(scheduleFn)
}, kit.SplitButtonOptions{Primary: true})`,
			WhenToUse: []string{
				"Pair one default high-frequency action with alternative variants in a menu.",
			},
			API: []apiRow{
				{"Primary", "bool", "", "Uses monochrome Primary styling instead of Secondary"},
				{"Size", "Size", "", "Small, Medium, or Large"},
			},
			Keyboard: []keyRow{
				{"Tab", "Focus primary button or dropdown arrow independently"},
			},
			Preview: func(_ int) {
				demoRow(func() {
					kit.SplitButton("Deploy", notifyAction("Deployed to Production"), func(m *ui.Menu) {
						m.Item("Deploy to Staging").OnClick(notifyAction("Deployed to Staging"))
						m.Item("Dry run").OnClick(notifyAction("Dry run completed"))
					}, kit.SplitButtonOptions{Primary: true})
					kit.SplitButton("Export", notifyAction("Exported CSV"), func(m *ui.Menu) {
						m.Item("Export JSON").OnClick(notifyAction("Exported JSON"))
						m.Item("Export Parquet").OnClick(notifyAction("Exported Parquet"))
					}, kit.SplitButtonOptions{})
				})
			},
		},
		{
			ID:       "CommandPalette",
			Title:    "Command palette",
			Summary:  "Grouped fuzzy search palette (Cmd+K) with GroupCommands section headings and zero purple focus artifacts.",
			Keywords: "command palette search cmd+k shortcuts",
			Code: `palette := command.NewState()
items := kit.GroupCommands(
	kit.CommandGroup{Label: "Actions", Items: []command.Item{{ID: "new", Title: "New project"}}},
)
kit.CommandPalette(palette, items, handleCommand)`,
			WhenToUse: []string{
				"Give keyboard-first users instant navigation and command execution across the entire app.",
			},
			API: []apiRow{
				{"CommandPalette", "func(*command.State, Items, func(string))", "", "Renders global modal palette"},
				{"GroupCommands", "func(...CommandGroup) []command.Item", "", "Attaches section headers and group keywords"},
			},
			Keyboard: []keyRow{
				{"Cmd+K", "Open CommandPalette"},
				{"↑ / ↓", "Move selection"},
				{"Enter / Escape", "Run command or dismiss"},
			},
			Preview: func(_ int) {
				localPalette := command.NewState()
				localPalette.Placeholder = "Search workspace actions..."
				localRegistry := action.NewRegistry()
				run := func(c action.ExecContext) {
					ui.Current().AddToast(ui.Toast{Title: "Executed command: " + string(c.ID)})
				}
				ui.OnCleanup(localRegistry.RegisterAll(
					action.Spec{ID: "deploy", Label: "Deploy release", Category: "Workspace", Keywords: "ship publish", Run: run},
					action.Spec{ID: "invite", Label: "Invite teammate", Category: "Workspace", Keywords: "member share", Run: run},
					action.Spec{ID: "theme", Label: "Toggle theme", Category: "Appearance", Keywords: "dark light", Run: run},
				))
				demoRow(func() {
					kit.Button("Open local CommandPalette", kit.ButtonOptions{
						Variant: kit.Primary,
						Override: kit.Override{
							Leading: func() { ui.Icon(lucide.Terminal()).BaseStyle(s.Size(15)) },
						},
					}).OnClick(func() { localPalette.Open.Set(true) })
					demoMutedNote("Or press Cmd+K anywhere for Gallery's global palette.")
				})
				kit.ActionPalette(localPalette, localRegistry)
			},
		},
	}
}
