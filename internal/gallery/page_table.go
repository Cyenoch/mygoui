package gallery

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/data"
	"github.com/Cyenoch/mygoui/navigation"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// tableDeployment is one in-memory fixture row.
type tableDeployment struct {
	ID          string
	Service     string
	Environment string
	Status      string
	Requests    int
}

// tableState owns the fixtures, the table's caller-owned state and the demo
// switches shown above the table.
type tableState struct {
	ready           bool
	Rows            []tableDeployment
	Table           data.TableState
	SortTable       data.TableState
	EmptyTable      data.TableState
	LockedTable     data.TableState
	SecondaryTable  data.TableState
	VisibilityTable data.TableState
	PageTable       data.TableState
	Page            *ui.Signal[int]
	ShowEnvironment *ui.Signal[bool]
	ShowRequests    *ui.Signal[bool]
	Note            *ui.Signal[string]
	selRev          *ui.Signal[uint64]
}

const tableLockedRow = 6

func (st *tableState) ensure() {
	if st.Page == nil {
		st.Page = ui.NewSignal(1)
	}
	if st.ShowEnvironment == nil {
		st.ShowEnvironment = ui.NewSignal(true)
	}
	if st.ShowRequests == nil {
		st.ShowRequests = ui.NewSignal(true)
	}
	if st.Note == nil {
		st.Note = ui.NewSignal("No row action yet")
	}
	if st.selRev == nil {
		st.selRev = ui.NewSignal[uint64](0)
	}
	if st.ready {
		return
	}
	st.ready = true
	st.Rows = []tableDeployment{
		{ID: "gateway", Service: "Gateway", Environment: "prod", Status: "Healthy", Requests: 9210},
		{ID: "billing", Service: "Billing", Environment: "prod", Status: "Degraded", Requests: 4312},
		{ID: "ledger", Service: "Ledger", Environment: "prod", Status: "Healthy", Requests: 1180},
		{ID: "search", Service: "Search", Environment: "staging", Status: "Healthy", Requests: 7740},
		{ID: "identity", Service: "Identity", Environment: "prod", Status: "Paused", Requests: 640},
		{ID: "notifications", Service: "Notifications", Environment: "staging", Status: "Healthy", Requests: 2305},
		{ID: "media", Service: "Media", Environment: "dev", Status: "Failed", Requests: 312},
		{ID: "analytics", Service: "Analytics", Environment: "prod", Status: "Healthy", Requests: 5521},
		{ID: "webhook", Service: "Webhook", Environment: "staging", Status: "Degraded", Requests: 1907},
		{ID: "scheduler", Service: "Scheduler", Environment: "prod", Status: "Healthy", Requests: 860},
		{ID: "reports", Service: "Reports", Environment: "dev", Status: "Paused", Requests: 95},
		{ID: "session", Service: "Session", Environment: "prod", Status: "Healthy", Requests: 12100},
		{ID: "audit", Service: "Audit", Environment: "staging", Status: "Healthy", Requests: 440},
		{ID: "exports", Service: "Exports", Environment: "dev", Status: "Healthy", Requests: 158},
		{ID: "payments", Service: "Payments", Environment: "prod", Status: "Degraded", Requests: 3320},
		{ID: "ingest", Service: "Ingest", Environment: "prod", Status: "Healthy", Requests: 6680},
		{ID: "recommendations", Service: "Recommendations", Environment: "staging", Status: "Healthy", Requests: 2290},
		{ID: "search-index", Service: "Search index", Environment: "dev", Status: "Failed", Requests: 720},
	}
	st.Table.Selection = data.TableSelection{
		Mode: data.TableSelectionMultiple,
		Row:  -1,
		Rows: ui.NewSet[any]("gateway", "search"),
	}
	st.Table.Revision = 1
	st.SortTable.Sort = data.TableSort{Column: "service"}
	st.SortTable.Selection = data.TableSelection{Mode: data.TableSelectionNone, Row: -1}
	st.EmptyTable.Selection = data.TableSelection{Mode: data.TableSelectionNone, Row: -1}
	st.LockedTable.Selection = data.TableSelection{Mode: data.TableSelectionNone, Row: -1}
	st.SecondaryTable.Selection = data.TableSelection{Mode: data.TableSelectionNone, Row: -1}
	st.VisibilityTable.Selection = data.TableSelection{Mode: data.TableSelectionNone, Row: -1}
	st.PageTable.Selection = data.TableSelection{Mode: data.TableSelectionNone, Row: -1}
}

func (st *tableState) columns(narrow bool) []data.TableColumnOptions {
	return tableColumns(narrow, st.Rows)
}

// tableColumns declares the four demo columns plus the controls the examples
// add. Widths leave room for the native library's header type and a soft chip at every
// text scale; the sum of MinWidth is the table's minimum width, so a narrower
// panel scrolls the table sideways instead of squeezing the headers. Below the
// gallery's compact breakpoint the optional columns are dropped instead.
func tableColumns(narrow bool, rows []tableDeployment) []data.TableColumnOptions {
	columns := []data.TableColumnOptions{
		{
			ID: "service", Header: "Service", Sortable: true, Resizable: true,
			MinWidth: theme.Scale(140),
			Cell: func(cell data.TableCell) ui.Element {
				return ui.Text(rows[cell.Row.Index].Service)
			},
		},
		{
			ID: "status", Header: "Status", Sortable: true, Resizable: true,
			Width: theme.Scale(104), MinWidth: theme.Scale(104),
			Cell: func(cell data.TableCell) ui.Element {
				status := rows[cell.Row.Index].Status
				return mygoui.Chip(mygoui.ChipOptions{
					Label: status, Color: tableStatusColor(status), Variant: mygoui.ChipSoft,
					Size: mygoui.ChipSmall,
				})
			},
		},
	}
	if !narrow {
		columns = append(columns,
			data.TableColumnOptions{
				ID: "environment", Header: "Environment", Sortable: true, Resizable: true, Hideable: true,
				MinWidth: theme.Scale(110),
				Cell: func(cell data.TableCell) ui.Element {
					return ui.Text(rows[cell.Row.Index].Environment)
				},
			},
			data.TableColumnOptions{
				ID: "requests", Header: "Requests", Sortable: true, Resizable: true, Hideable: true, Align: s.End,
				MinWidth: theme.Scale(88),
				Cell: func(cell data.TableCell) ui.Element {
					return ui.Text(fmt.Sprint(rows[cell.Row.Index].Requests))
				},
			},
		)
	}
	return columns
}

// tableExampleOptions builds the shared fixture table for one example.
func (st *tableState) tableExampleOptions(state *data.TableState, count int) data.TableOptions {
	c := ui.Current()
	width := c.Size().Peek().Width
	narrow := width < theme.Scale(980)
	return data.TableOptions{
		Label:   "Deployments",
		Variant: data.TablePrimary,
		Columns: st.columns(narrow),
		Rows:    count,
		State:   state,
		RowKey:  func(row int) any { return st.Rows[row].ID },
		Compare: func(a, b data.TableRow) int {
			left, right := st.Rows[a.Index], st.Rows[b.Index]
			switch state.Sort.Column {
			case "service":
				return strings.Compare(left.Service, right.Service)
			case "environment":
				return strings.Compare(left.Environment, right.Environment)
			case "status":
				return strings.Compare(left.Status, right.Status)
			case "requests":
				return cmp.Compare(left.Requests, right.Requests)
			}
			return 0
		},
	}
}

// tableExampleFrame sizes one table and its caption inside an example panel.
// Six whole rows: the native library's 32 DIP header, six 44 DIP rows, and the 4 DIP
// bottom frame. A fixed 320 DIP frame left part of a seventh row visible,
// which cut the next status chip at the viewport edge.
func tableExampleFrame(options data.TableOptions, caption func() string) {
	tableExampleFrameHeight(options, tableRowsHeight(6), caption)
}

// tableRowsHeight is the unscaled height of a primary table showing rows.
func tableRowsHeight(rows int) float32 {
	return theme.Space8 + theme.Space4 + float32(rows)*44
}

// tableExampleFrameHeight sizes a table of a given height above its caption.
func tableExampleFrameHeight(options data.TableOptions, height float32, caption func() string) {
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.Space12)).Children(func() {
		ui.Column().Style(s.Height(theme.Scale(height)), s.MinHeight(0)).Children(func() {
			data.Table(options).Style(s.Grow(1))
		})
		ui.DynamicOn(caption, func(text string) {
			if text != "" {
				mygoui.Typography(text, mygoui.TypographyOptions{Type: theme.TypeBodyXS, Muted: true})
			}
		})
	})
}

// tablePageSize mirrors the native library's four-row demo pages.
const tablePageSize = 4

// tableDeploymentLess orders deployments for one sort column.
func tableDeploymentLess(sort data.TableSort) func(a, b tableDeployment) int {
	return func(a, b tableDeployment) int {
		var order int
		switch sort.Column {
		case "service":
			order = strings.Compare(a.Service, b.Service)
		case "environment":
			order = strings.Compare(a.Environment, b.Environment)
		case "status":
			order = strings.Compare(a.Status, b.Status)
		case "requests":
			order = cmp.Compare(a.Requests, b.Requests)
		}
		if sort.Descending {
			return -order
		}
		return order
	}
}

// tablePaginatedExample mirrors the native library's paginated table: four columns, four
// rows a page, and the footer summary with previous, page and next controls.
func tablePaginatedExample(st *tableState) {
	st.ensure()
	c := ui.Current()
	sortRev := ui.NewSignal(0)
	ui.Dynamic(func() {
		_ = sortRev.Get()
		all := st.Rows[:8]
		sorted := append([]tableDeployment(nil), all...)
		if st.PageTable.Sort.Column != "" {
			slices.SortStableFunc(sorted, tableDeploymentLess(st.PageTable.Sort))
		}
		pages := (len(sorted) + tablePageSize - 1) / tablePageSize
		cur := min(max(st.Page.Get(), 1), pages)
		start := (cur - 1) * tablePageSize
		end := min(start+tablePageSize, len(sorted))
		pageRows := sorted[start:end]
		narrow := c.Size().Get().Width < theme.Scale(980)
		options := data.TableOptions{
			Label:   "Deployments",
			Variant: data.TablePrimary,
			Columns: tableColumns(narrow, pageRows),
			Rows:    len(pageRows),
			State:   &st.PageTable,
			RowKey:  func(row int) any { return pageRows[row].ID },
			OnSort: func(data.TableSort) {
				st.Page.Set(1)
				sortRev.Set(sortRev.Peek() + 1)
			},
			Footer: func() ui.Element {
				return navigation.Pagination(navigation.PaginationOptions{
					Page:          st.Page,
					Pages:         pages,
					Size:          navigation.PaginationSmall,
					Label:         "Deployments pages",
					PreviousLabel: "Prev",
					Summary: func() {
						ui.Textf("%d to %d of %d results", start+1, end, len(sorted))
					},
				})
			},
		}
		tableExampleFrameHeight(options, 320, func() string {
			return fmt.Sprintf("Page %d of %d; %d deployments in four-row pages.", cur, pages, len(sorted))
		})
	})
}

// tableSelectionExample chooses rows and runs a row action.
func tableSelectionExample(st *tableState) {
	st.ensure()
	c := ui.Current()
	ui.DynamicOn(func() bool { return c.Size().Get().Width < theme.Scale(980) }, func(bool) {
		options := st.tableExampleOptions(&st.Table, len(st.Rows))
		options.OnSelectionChange = func(data.TableSelection) {
			st.selRev.Set(st.selRev.Peek() + 1)
		}
		options.OnRowActivate = func(row data.TableRow) {
			st.Note.Set("Opened " + st.Rows[row.Index].Service)
		}
		options.RowActions = func(row data.TableRow) ui.Element {
			name := st.Rows[row.Index].Service
			return mygoui.Button(mygoui.ButtonOptions{
				Label: "Restart " + name, Icon: lucide.Play(), IconOnly: true,
				Variant: mygoui.ButtonGhost, Size: theme.ButtonSmall,
				OnClick: func() { st.Note.Set("Restarted " + name) },
			})
		}
		options.ActionsHeader = "Run"
		options.ActionsWidth = theme.Scale(64)
		tableExampleFrame(options, func() string {
			_ = st.selRev.Get()
			return "Selection: " + st.selectionSummary()
		})
	})
}

// tableSortingExample starts sorted by service.
func tableSortingExample(st *tableState) {
	st.ensure()
	c := ui.Current()
	sortRev := ui.NewSignal(0)
	ui.DynamicOn(func() bool { return c.Size().Get().Width < theme.Scale(980) }, func(bool) {
		options := st.tableExampleOptions(&st.SortTable, len(st.Rows))
		options.OnSort = func(data.TableSort) {
			sortRev.Set(sortRev.Peek() + 1)
		}
		tableExampleFrame(options, func() string {
			_ = sortRev.Get()
			if st.SortTable.Sort.Column == "" {
				return "Unsorted; click a header to sort"
			}
			return "Sorted by " + st.SortTable.Sort.Column
		})
	})
}

// tableEmptyExample shows the empty state.
func tableEmptyExample(st *tableState) {
	c := ui.Current()
	ui.DynamicOn(func() bool { return c.Size().Get().Width < theme.Scale(980) }, func(bool) {
		options := st.tableExampleOptions(&st.EmptyTable, 0)
		options.Empty = func() ui.Element {
			return mygoui.EmptyState(mygoui.EmptyStateOptions{
				Title:       "No deployments",
				Description: "Deployments you create appear here.",
				Icon:        lucide.Box(),
			})
		}
		tableExampleFrame(options, func() string {
			return "The empty builder replaces the row area."
		})
	})
}

// tableDisabledExample disables one row.
func tableDisabledExample(st *tableState) {
	c := ui.Current()
	ui.DynamicOn(func() bool { return c.Size().Get().Width < theme.Scale(980) }, func(bool) {
		options := st.tableExampleOptions(&st.LockedTable, len(st.Rows))
		options.RowDisabled = func(row int) bool { return row == tableLockedRow }
		tableExampleFrame(options, func() string {
			return fmt.Sprintf("Row %d is disabled and cannot be selected.", tableLockedRow+1)
		})
	})
}

// tableSecondaryExample keeps the header outside the rounded card body.
func tableSecondaryExample(st *tableState) {
	c := ui.Current()
	ui.DynamicOn(func() bool { return c.Size().Get().Width < theme.Scale(980) }, func(bool) {
		options := st.tableExampleOptions(&st.SecondaryTable, len(st.Rows))
		options.Variant = data.TableSecondary
		tableExampleFrame(options, func() string {
			return ""
		})
	})
}

// tableVisibilityExample hides columns through the caller-owned state; the
// hidden columns keep their widths and sort state while they are out of view.
func tableVisibilityExample(st *tableState) {
	st.ensure()
	syncCol := func(id string, show bool) {
		if show {
			st.VisibilityTable.ShowColumn(id)
		} else {
			st.VisibilityTable.HideColumn(id)
		}
	}
	syncCol("environment", st.ShowEnvironment.Peek())
	syncCol("requests", st.ShowRequests.Peek())
	options := st.tableExampleOptions(&st.VisibilityTable, len(st.Rows))
	// This example keeps every column so the toggles always have something
	// to hide; a narrow window scrolls the table sideways instead.
	options.Columns = st.columns(false)
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.Space12)).Children(func() {
		ui.Row().Style(s.Gap(theme.Space8)).Children(func() {
			mygoui.ToggleButton(mygoui.ToggleButtonOptions{
				Label: "Environment", Size: theme.ButtonSmall, Selected: st.ShowEnvironment,
				OnChange: func(on bool) { syncCol("environment", on) },
			})
			mygoui.ToggleButton(mygoui.ToggleButtonOptions{
				Label: "Requests", Size: theme.ButtonSmall, Selected: st.ShowRequests,
				OnChange: func(on bool) { syncCol("requests", on) },
			})
		})
		tableExampleFrame(options, func() string {
			var hidden []string
			if !st.ShowEnvironment.Get() {
				hidden = append(hidden, "Environment")
			}
			if !st.ShowRequests.Get() {
				hidden = append(hidden, "Requests")
			}
			if len(hidden) == 0 {
				return "All columns shown; hide one with the toggles above."
			}
			return "Hidden: " + strings.Join(hidden, ", ")
		})
	})
}

func (st *tableState) selectionSummary() string {
	selection := st.Table.Selection
	switch selection.Mode {
	case data.TableSelectionNone:
		return "disabled"
	case data.TableSelectionSingle:
		if selection.Row < 0 {
			return "no row"
		}
		return fmt.Sprintf("row %d", selection.Row+1)
	}
	var names []string
	for _, row := range st.Rows {
		if selection.HasKey(row.ID) {
			names = append(names, row.Service)
		}
	}
	if len(names) == 0 {
		return "no rows"
	}
	if len(names) > 3 {
		return fmt.Sprintf("%d rows", len(names))
	}
	return strings.Join(names, ", ")
}

func tableStatusColor(status string) mygoui.StatusColor {
	switch status {
	case "Healthy":
		return mygoui.ColorSuccess
	case "Degraded":
		return mygoui.ColorWarning
	case "Failed":
		return mygoui.ColorDanger
	}
	return mygoui.ColorDefault
}
