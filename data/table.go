package data

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/internal/busy"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/theme"
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TableVariant selects a Coss plain or card table.
type TableVariant uint8

const (
	// TablePrimary is COSS's plain table on the parent background.
	TablePrimary TableVariant = iota
	// TableSecondary puts the table body on a rounded card surface.
	TableSecondary
)

// TableSelectionMode says whether and how rows can be chosen.
type TableSelectionMode uint8

const (
	// TableSelectionNone does not let the user choose rows.
	TableSelectionNone TableSelectionMode = iota
	// TableSelectionSingle chooses one row, by its position.
	TableSelectionSingle
	// TableSelectionMultiple chooses rows by their stable keys.
	TableSelectionMultiple
)

// TableSort is the column a table's rows are sorted by and its direction.
// Column is a column ID: TableColumnOptions.ID, or its Header when ID is
// empty. The zero value means unsorted.
type TableSort struct {
	Column     string
	Descending bool
}

// TableSelection is the rows chosen in a table. Mode is the selection mode;
// Row is the chosen row (single mode) or the row the keys move from (multiple
// mode), -1 for none; Rows holds the chosen keys in multiple mode.
//
// A caller-owned TableSelection keeps its selection across frames. The zero
// value chooses row 0 in single mode because Row is an int; set Row to -1 to
// start with no row chosen.
type TableSelection struct {
	Mode TableSelectionMode
	Row  int
	Rows *ui.Set[any]
}

func (s *TableSelection) ensure() {
	if s.Rows == nil {
		s.Rows = ui.NewSet[any]()
	}
}

// Clear chooses no row.
func (s *TableSelection) Clear() {
	s.Row = -1
	if s.Rows != nil {
		s.Rows.Clear()
	}
}

// HasKey reports whether the row of key k is chosen in multiple mode.
func (s *TableSelection) HasKey(k any) bool {
	return s.Rows != nil && s.Rows.Has(k)
}

// TableState is a table's caller-owned state: its native column layout, cell
// selection, selection mode, sort, hidden columns, and a revision for in-place
// data changes.
//
// Call BumpRevision when row data, a comparator's behavior, or RowDisabled
// changes in place without the row count changing.
type TableState struct {
	// CellSelect enables native spreadsheet-style cell selection in
	// TableSelectionMultiple mode.
	CellSelect bool
	// Cells holds the chosen column range when CellSelect is true.
	Cells *ui.Signal[ui.ColumnRange]
	// CellsStyle colors native cell selection (CellSelect). TablePrimary
	// forwards it to ui.Table; TableSecondary paints it inside the rounded
	// card so fills do not spill past card corners.
	CellsStyle ui.CellsStyle
	// Columns keeps the column order and widths resized or moved by the user.
	Columns *ui.Signal[ui.TableLayout]
	// RowHeight fixes each row's height in DIPs; 0 auto-measures rows
	// (minimum 32 DIPs).
	RowHeight float32
	// Selection says whether and how rows are chosen.
	Selection TableSelection
	// Sort is the column the rows are sorted by. Header clicks update it;
	// use SetSort to sort or clear the sort from app code.
	Sort TableSort
	// Hidden holds the IDs of columns the caller hid, including columns that
	// are not Hideable. Persist and restore it with the app's settings.
	Hidden map[string]bool
	// Revision tells the table that row data or a comparator changed in
	// place. Prefer BumpRevision() to notify reactive consumers immediately.
	Revision uint64

	order         []tableRowEntry
	disabledSet   map[int]struct{}
	disabledKeys  map[any]struct{}
	sortSig       *ui.Signal[ui.SortOrder]
	selKey        *ui.Signal[any]
	revSig        *ui.Signal[uint64]
	hiddenRev     *ui.Signal[uint64]
	modeSig       *ui.Signal[TableSelectionMode]
	cellsStyleSig *ui.Signal[ui.CellsStyle]
	rows          *ui.ListElement[tableRowEntry, any]
	tb            *ui.TableElement[tableRowEntry, any]

	lastSort    TableSort
	leadUnder   int
	leadKey     any
	leadHas     bool
	snapshot    []any
	snapshotSet map[any]struct{}
	snapshotLen int
	snapshotOK  bool
}

// Visible returns the first and last row indices visible in the viewport, or
// (0, -1) before rows are attached.
func (s *TableState) Visible() (int, int) {
	if s.rows == nil {
		return 0, -1
	}
	return s.rows.Visible()
}

// CellSelected reports whether displayed row pos and visible column col are
// selected in CellSelect mode.
func (s *TableState) CellSelected(row, col int) bool {
	if s.tb == nil || row < 0 || row >= len(s.order) {
		return false
	}
	return s.tb.CellSelected(s.order[row].key, col)
}

// BumpRevision notifies the table that underlying row data, RowDisabled, or a
// comparator changed in place.
func (s *TableState) BumpRevision() {
	s.Revision++
	if s.revSig != nil {
		s.revSig.Set(s.Revision)
	}
}

// SetSort updates Sort programmatically and triggers re-sorting.
func (s *TableState) SetSort(sort TableSort) {
	s.Sort = sort
	s.lastSort = sort
	if s.sortSig != nil {
		s.sortSig.Set(ui.SortOrder{Column: sort.Column, Descending: sort.Descending})
	}
}

// SetSelectionMode changes the table selection mode reactively.
func (s *TableState) SetSelectionMode(mode TableSelectionMode) {
	s.Selection.Mode = mode
	if s.modeSig != nil {
		s.modeSig.Set(mode)
	}
}

// SetCellsStyle updates CellsStyle and notifies TableSecondary cells to repaint.
func (s *TableState) SetCellsStyle(cs ui.CellsStyle) {
	s.CellsStyle = cs
	if s.cellsStyleSig != nil {
		s.cellsStyleSig.Set(cs)
	}
}

// HideColumn hides the column of id, if it is shown.
func (s *TableState) HideColumn(id string) {
	if s.Hidden == nil {
		s.Hidden = map[string]bool{}
	}
	if s.Hidden[id] {
		return
	}
	s.Hidden[id] = true
	if s.hiddenRev != nil {
		s.hiddenRev.Set(s.hiddenRev.Peek() + 1)
	}
}

// ShowColumn shows the column of id again.
func (s *TableState) ShowColumn(id string) {
	if !s.Hidden[id] {
		return
	}
	delete(s.Hidden, id)
	if s.hiddenRev != nil {
		s.hiddenRev.Set(s.hiddenRev.Peek() + 1)
	}
}

// ToggleColumn hides the column of id, or shows it when it is hidden.
func (s *TableState) ToggleColumn(id string) {
	if s.Hidden[id] {
		s.ShowColumn(id)
		return
	}
	s.HideColumn(id)
}

// ColumnHidden reports whether the caller hid the column of id.
func (s *TableState) ColumnHidden(id string) bool {
	if s.hiddenRev != nil {
		_ = s.hiddenRev.Get()
	}
	return s.Hidden[id]
}

// TableColumnOptions declares a column. ID is its stable identity, for the
// sort and for the hidden set; Header is its title and the fallback ID. Width
// 0 shares the room the other columns leave, MinWidth and MaxWidth bound it,
// and Cell builds a body cell. A nil Cell falls back to TableOptions.Cell.
// Cells inherit the table's 14 DIP size and 20 DIP line box; a builder that
// applies its own type role keeps that role's metrics.
type TableColumnOptions struct {
	ID       string
	Header   string
	Align    mygostyle.Alignment
	Width    float32
	MinWidth float32
	MaxWidth float32
	// Sortable makes a header click sort by this column.
	Sortable bool
	// Resizable lets the user drag the column's edge. It also keeps the
	// column movable; a non-resizable column is fixed, because the native
	// table expresses both with one flag.
	Resizable bool
	// Hideable marks the column as one the caller may hide. The table does not
	// add a visibility menu; callers use TableState.HideColumn and friends.
	Hideable bool
	// Hidden hides the column regardless of TableState.Hidden.
	Hidden bool
	Cell   func(cell TableCell) ui.Element
}

// TableColumn is the resolved form of a column, passed to cell builders. Index
// is its position among the visible columns.
type TableColumn struct {
	Index      int
	ID         string
	Header     string
	Align      mygostyle.Alignment
	Width      float32
	MinWidth   float32
	MaxWidth   float32
	Sortable   bool
	Resizable  bool
	Hideable   bool
	Sorted     bool
	Descending bool
}

// TableRow identifies a body row while building. Index is the caller's row
// index, Key is TableOptions.RowKey's value (the index when RowKey is nil),
// and Selected and Disabled are the row's current state.
type TableRow struct {
	Index    int
	Key      any
	Selected bool
	Disabled bool
}

// TableCell is one body cell passed to a cell builder.
type TableCell struct {
	Row    TableRow
	Column TableColumn
}

// TableOptions configures a table.
type TableOptions struct {
	// Label is the table's accessible name.
	Label string
	// Variant selects the plain (default) or card body surface.
	Variant TableVariant
	// Columns declares the columns, left to right. Hidden columns are
	// skipped. IDs must be unique.
	Columns []TableColumnOptions
	// Rows is the number of caller rows, built only as they scroll into view.
	Rows int
	// RowsFunc supplies a reactive row count. When non-nil, it overrides Rows.
	RowsFunc func() int
	// State is the caller-owned state. When nil the table keeps a private
	// state for one window: it still scrolls and its headers still sort, but
	// the app cannot read or set its selection or sort.
	State *TableState
	// Cell builds a cell for a column whose Cell is nil.
	Cell func(cell TableCell) ui.Element
	// RowKey returns a stable, comparable identity for caller row i. Without
	// it, the row's index is its key and the selection moves with positions
	// when rows are inserted above it.
	RowKey func(row int) any
	// RowDisabled reports whether caller row i is disabled. Disabled rows are
	// dimmed, their cell content is disabled, and a selection that lands on
	// one is corrected.
	RowDisabled func(row int) bool
	// Compare orders rows for State.Sort, returning a negative number when a
	// comes first. It is stable and is not called when there is no sort. Call
	// State.BumpRevision when its results change without the row count changing.
	Compare func(a, b TableRow) int
	// OnSort reports a sort the user chose by clicking a header.
	OnSort func(sort TableSort)
	// OnSelectionChange reports a selection the user changed. State.Selection
	// is authoritative and is updated before the callback.
	OnSelectionChange func(selection TableSelection)
	// OnRowActivate reports a double click or Enter on the chosen row. The
	// native table reports this only while rows are selectable, so it requires
	// TableSelectionSingle or TableSelectionMultiple.
	OnRowActivate func(row TableRow)
	// RowActions builds a trailing, fixed actions cell. The table adds the
	// column itself; ActionsHeader and ActionsWidth configure it.
	RowActions func(row TableRow) ui.Element
	// RowMenu builds a row's context menu.
	RowMenu func(m *ui.Menu, row TableRow)
	// ActionsHeader titles the actions column.
	ActionsHeader string
	// ActionsWidth is the width of the actions column in DIPs; 0 uses 64.
	ActionsWidth float32
	// Empty builds the empty state shown when Rows is 0 or every column is
	// hidden. Without it, the table shows the localized empty message.
	Empty func() ui.Element
	// Loading marks the rows as on their way. With no rows the table shows
	// LoadingRows placeholder rows under the real header; with rows it dims
	// them, ignores input and draws a progress line along the top edge.
	Loading bool
	// LoadingFunc supplies a reactive loading state.
	LoadingFunc func() bool
	// LoadingRows is the number of placeholder rows; 0 shows 5.
	LoadingRows int
	// Disabled dims the table, takes it out of the Tab order and stops
	// every key and click; the rows keep their state.
	Disabled bool
	// DisabledFunc supplies a reactive disabled state.
	DisabledFunc func() bool
	// Footer builds the row under the body with vertical centering. Use it for a
	// result summary and pagination; Grow or Width(Fill) its element to span the row.
	Footer func() ui.Element
}

// Table creates a COSS-style table. Rows are virtualized and the header is fixed
// while the rows scroll through ui.Table. The caller sizes the table or grows
// it in its parent:
//
//	state := data.TableState{Selection: data.TableSelection{Mode: data.TableSelectionMultiple, Row: -1}}
//	data.Table(data.TableOptions{
//		Label:   "Files",
//		Columns: []data.TableColumnOptions{{ID: "name", Header: "Name", Sortable: true, Cell: ...}},
//		Rows:    len(files),
//		State:   &state,
//	}).Grow(1)
func Table(o TableOptions) ui.Element {
	c := ui.Current()
	st := o.State
	if st == nil {
		st = &TableState{Selection: TableSelection{Row: -1}}
	}
	st.init()

	t := theme.ColorsFor(c)
	root := ui.Column().Style(
		mygostyle.Width(mygostyle.Fill),
		mygostyle.MinWidth(0),
		mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).Foreground }),
	)

	rowCount := func() int {
		if o.RowsFunc != nil {
			return o.RowsFunc()
		}
		return o.Rows
	}
	isLoading := func() bool {
		if o.LoadingFunc != nil {
			return o.LoadingFunc()
		}
		return o.Loading
	}
	isDisabled := func() bool {
		if o.DisabledFunc != nil {
			return o.DisabledFunc()
		}
		return o.Disabled
	}

	// Build initial order so initial Selection.Row >= 0 seeds st.selKey cleanly.
	initialSort := TableSort{Column: st.sortSig.Peek().Column, Descending: st.sortSig.Peek().Descending}
	var initKey any = noSelection{}
	if n0 := rowCount(); n0 > 0 {
		entries0, disSet0, disKeys0 := buildEntries(&o, n0, initialSort, st.revSig.Peek())
		st.order = entries0
		st.disabledSet = disSet0
		st.disabledKeys = disKeys0
		if (st.Selection.Mode == TableSelectionSingle || st.Selection.Mode == TableSelectionMultiple) && st.Selection.Row >= 0 {
			initKey = st.keyAt(st.Selection.Row)
		}
		st.removeDisabledKeys()
		st.takeSnapshot()
		st.leadUnder = st.underlying(st.Selection.Row)
		st.rememberLead(&o, st.leadUnder)
	}
	if st.selKey == nil {
		st.selKey = ui.NewSignal[any](initKey)
	}

	// Order memo: computes the sorted row entries whenever row count, revision, or sort changes.
	type rowsModel struct {
		entries      []tableRowEntry
		disabledSet  map[int]struct{}
		disabledKeys map[any]struct{}
	}
	rowsMemo := ui.NewMemoFunc(func() rowsModel {
		n := rowCount()
		rev := st.revSig.Get()
		so := st.sortSig.Get()
		if n <= 0 {
			return rowsModel{}
		}
		sort := TableSort{Column: so.Column, Descending: so.Descending}
		entries, disSet, disKeys := buildEntries(&o, n, sort, rev)
		return rowsModel{entries: entries, disabledSet: disSet, disabledKeys: disKeys}
	}, nil)

	isSkeleton := ui.NewMemo(func() bool {
		return isLoading() && rowCount() <= 0
	})
	entriesList := ui.NewMemoFunc(func() []tableRowEntry {
		if isSkeleton.Get() {
			return buildSkeletonEntries(loadingRows(o.LoadingRows))
		}
		return rowsMemo.Get().entries
	}, func(a, b []tableRowEntry) bool { return slices.Equal(a, b) })

	syncOrder := func() {
		if isSkeleton.Get() {
			st.order = nil
			st.disabledSet = nil
			st.disabledKeys = nil
			return
		}
		m := rowsMemo.Get()
		st.order = m.entries
		st.disabledSet = m.disabledSet
		st.disabledKeys = m.disabledKeys
		st.removeDisabledKeys()
	}

	// Sync order, selection index mapping, and drop any disabled keys on data/sort/set changes.
	ui.WatchFunc(func() struct{} {
		_ = entriesList.Get()
		if st.Selection.Rows != nil {
			_ = st.Selection.Rows.Len()
			_ = st.Selection.Rows.Keys()
		}
		_ = st.revSig.Get()
		return struct{}{}
	}, func(_, _ struct{}) {
		syncOrder()
		if !isSkeleton.Get() && st.Selection.Mode != TableSelectionNone {
			pos := st.positionOfKey(st.selKey.Peek())
			st.Selection.Row = pos
			st.leadUnder = st.underlying(pos)
			st.rememberLead(&o, st.leadUnder)
			st.takeSnapshot()
		}
	}, nil)

	shown := busy.Show(func() bool {
		return !isSkeleton.Get() && isLoading()
	})

	visibleColSpec := ui.NewMemo(func() string {
		_ = st.hiddenRev.Get()
		var b strings.Builder
		for _, co := range o.Columns {
			id := co.ID
			if id == "" {
				id = co.Header
			}
			if co.Hidden || st.Hidden[id] {
				continue
			}
			b.WriteString(id)
			b.WriteByte('\x00')
		}
		return b.String()
	})

	viewKey := ui.NewMemo(func() string {
		colSpec := visibleColSpec.Get()
		mode := st.modeSig.Get()
		skel := isSkeleton.Get()
		empty := rowCount() <= 0 && !skel
		if colSpec == "" {
			return fmt.Sprintf("nocols|%d", mode)
		}
		if empty {
			return fmt.Sprintf("empty|%d|%s", mode, colSpec)
		}
		if skel {
			return fmt.Sprintf("skel|%d|%s", mode, colSpec)
		}
		return fmt.Sprintf("rows|%d|%s", mode, colSpec)
	})

	viewKeys := ui.NewMemoFunc(func() []string {
		return []string{viewKey.Get()}
	}, slices.Equal)

	root.Children(func() {
		ui.For(viewKeys, func(k string) string { return k }, func(k string) {
			tl := newTableLayout(o, st, theme.ColorsFor(c))
			cols := tl.nativeColumns()
			if len(tl.columns) == 0 {
				st.rows, st.tb = nil, nil
				buildEmpty(o, st, tl, nil, tableChrome(o, theme.ColorsFor(c), false), isLoading)
				return
			}
			if strings.HasPrefix(k, "empty|") {
				st.rows, st.tb = nil, nil
				buildEmpty(o, st, tl, cols, tableChrome(o, theme.ColorsFor(c), true), isLoading)
				return
			}
			skel := strings.HasPrefix(k, "skel|")
			tl.skeleton = skel
			chrome := tableChrome(o, theme.ColorsFor(c), true)

			var boardRect ui.Rect
			buildPopulated := func() {
				buildTable(c, o, st, tl, cols, entriesList, syncOrder, skel, &boardRect, isLoading, isDisabled, shown)
			}
			buildContent := func() {
				if skel {
					mygoui.SkeletonGroup(mygoui.SkeletonGroupOptions{}, buildPopulated).Style(mygostyle.Grow(1), mygostyle.MinWidth(0))
				} else {
					buildPopulated()
				}
			}
			if chrome != nil {
				board := ui.Column().Style(mygostyle.Grow(1), mygostyle.MinWidth(0))
				board.Draw(func(p *ui.Painter, r ui.Rect) {
					boardRect = r
					tl.body = tableBody(r, true)
					chrome(p, r)
				})
				board.Children(buildContent)
			} else {
				buildContent()
			}
		})

		ui.Show(func() bool { return (!isSkeleton.Get() && isLoading()) || shown.Get() > 0 }, func() {
			busy.Line(shown, tableCorner(o))
		})
	})

	buildTableFooter(o, root)
	_ = t
	return root
}

func buildTable(
	c *ui.Context,
	o TableOptions,
	st *TableState,
	tl *tableLayout,
	cols []ui.TableColumn,
	entriesList *ui.Memo[[]tableRowEntry],
	syncOrder func(),
	skel bool,
	boardRect *ui.Rect,
	isLoading func() bool,
	isDisabled func() bool,
	shown *ui.Animated,
) {
	original := c.Theme()
	mode := st.Selection.Mode
	cellSelection := !skel && st.CellSelect && mode == TableSelectionMultiple
	hoverY := ui.NewSignal[float32](-1)
	var rowsTop float32
	var tb *ui.TableElement[tableRowEntry, any]

	makeNative := func() {
		tb = ui.Table(entriesList, rowEntryKey, cols, func(entry tableRowEntry, col int) {
			tl.buildCell(entry, col, original, hoverY, &tb, &rowsTop)
		}).
			Sort(st.sortSig).
			Columns(st.Columns).
			RowHeight(st.RowHeight).
			Label(o.Label).
			Style(
				mygostyle.Grow(1),
				mygostyle.MinWidth(0),
				mygostyle.FontSize(theme.ScaleFor(c, 14)),
				ui.LiveOpacity(func() float32 {
					if skel {
						return 1
					}
					return busy.Dimmed(shown.Get())
				}),
			)

		if !skel {
			switch mode {
			case TableSelectionSingle:
				tb.Select(st.selKey)
			case TableSelectionMultiple:
				tb.Select(st.selKey).SelectMany(st.Selection.Rows)
				if cellSelection {
					tb.CellSelect(st.Cells)
					if o.Variant == TablePrimary && st.CellsStyle != (ui.CellsStyle{}) {
						tb.CellsStyle(st.CellsStyle)
					}
				}
			}
			if o.RowMenu != nil {
				tb.CellMenu(func(m *ui.Menu, entry tableRowEntry, _ int) {
					r := TableRow{
						Index:    entry.under,
						Key:      entry.key,
						Selected: st.keySelected(entry.key),
						Disabled: entry.disabled,
					}
					o.RowMenu(m, r)
				})
			}
			if o.OnRowActivate != nil {
				tb.OnActivate(func(entry tableRowEntry) {
					if entry.disabled {
						return
					}
					r := TableRow{
						Index:    entry.under,
						Key:      entry.key,
						Selected: st.keySelected(entry.key),
						Disabled: false,
					}
					o.OnRowActivate(r)
				})
			}
		}

		if o.Variant == TableSecondary {
			tb.Rows.SelectionColor(mygostyle.Transparent).SelectionTextColor(mygostyle.Transparent)
			tb.HeaderCell(func(cell ui.Element, col int) {
				tl.decorateHeaderCell(cell, col, cols, original, original.SurfacePressed.Over(tl.colors.Background), boardRect, nil)
			})
		}

		tb.Element.Busy(isLoading).Disabled(isDisabled)
		tb.Rows.IgnoreInput(func() bool { return skel || isLoading() })

		if o.Variant == TableSecondary {
			tb.Rows.Draw(func(_ *ui.Painter, r ui.Rect) {
				rowsTop = r.Y
			})
			tb.Rows.OnPointerMove(func(_, y float32) {
				hoverY.Set(rowsTop + y)
			})
			tb.Rows.OnHover(func(in bool) {
				if !in {
					hoverY.Set(-1)
				}
			})
			ui.Effect(func() {
				_ = hoverY.Get()
				_ = tb.Rows.FocusWithin()
				_ = st.selKey.Get()
				if st.Selection.Rows != nil {
					_ = st.Selection.Rows.Len()
				}
				_ = st.Cells.Get()
				_ = st.cellsStyleSig.Get()
				tb.Rows.Repaint()
			})
		}

		if !skel {
			var pendingNav bool
			var pendingExtend bool
			tb.Rows.OnKey(func(k ui.KeyEvent) bool {
				if len(st.disabledSet) > 0 && slices.Contains(choiceKeys, k.Key) {
					pendingNav = true
					pendingExtend = k.Mods&ui.Shift != 0
				} else {
					pendingNav = false
					pendingExtend = false
				}
				return false
			})

			tb.OnChange(func() {
				nav, ext := pendingNav, pendingExtend
				pendingNav, pendingExtend = false, false

				if so := st.sortSig.Peek(); (TableSort{Column: so.Column, Descending: so.Descending} != st.Sort) {
					st.Sort = TableSort{Column: so.Column, Descending: so.Descending}
					st.lastSort = st.Sort
					syncOrder()
					pos := st.positionOfKey(st.selKey.Peek())
					st.Selection.Row = pos
					st.leadUnder = st.underlying(pos)
					st.rememberLead(&o, st.leadUnder)
					st.takeSnapshot()
					if o.OnSort != nil {
						o.OnSort(st.Sort)
					}
					return
				}

				if st.Selection.Mode != TableSelectionNone {
					changed := st.afterUserChange(&o, nav, ext)
					if changed && o.OnSelectionChange != nil {
						o.OnSelectionChange(st.Selection)
						st.syncPublic()
					}
				}
				tb.Rows.Repaint()
			})
		}
	}

	if o.Variant == TableSecondary {
		ui.Themed(secondaryRowTheme(original, cellSelection)).
			Style(mygostyle.Background(mygostyle.Transparent), mygostyle.Grow(1), mygostyle.MinWidth(0)).
			Children(makeNative)
	} else {
		makeNative()
	}

	st.tb = tb
	if tb != nil {
		st.rows = tb.Rows
	}
}

// choiceKeys are the toolkit's keys that move a table's choice.
var choiceKeys = []ui.Key{ui.KeyDown, ui.KeyUp, ui.KeyHome, ui.KeyEnd, ui.KeyPageDown, ui.KeyPageUp}

// tableChrome paints the card body under the native transparent header.
func tableChrome(o TableOptions, t theme.Palette, hasHeader bool) func(p *ui.Painter, r ui.Rect) {
	if o.Variant != TableSecondary {
		return nil
	}
	radius := theme.RadiusScale().XL
	return func(p *ui.Painter, r ui.Rect) {
		body := tableBody(r, hasHeader)
		p.Fill(body, t.Card, radius)
		p.Border(body, t.Border, theme.Hairline, radius)
	}
}

func tableBody(r ui.Rect, hasHeader bool) ui.Rect {
	var top float32
	if hasHeader {
		top = theme.Space(8) + theme.Hairline
	}
	return ui.Rect{X: r.X, Y: r.Y + top, W: r.W, H: max(0, r.H-top)}
}

// buildTableFooter adds the footer row inside the table's frame.
func buildTableFooter(o TableOptions, root ui.Element) {
	if o.Footer == nil {
		return
	}
	c := ui.Current()
	root.Children(func() {
		foot := ui.Row().Style(
			mygostyle.Width(mygostyle.Fill),
			mygostyle.NoShrink(true),
			mygostyle.Gap(theme.ScaleFor(c, theme.Space(2))),
			mygostyle.Align(mygostyle.Center),
			mygostyle.Padding(theme.ScaleFor(c, theme.Space(2.5)), theme.ScaleFor(c, theme.Space(4))),
		)
		foot.Children(func() { o.Footer() })
	})
}

// columnBuild is one visible column: its public description and its cell
// builder, or the actions column.
type columnBuild struct {
	column TableColumn
	cell   func(cell TableCell) ui.Element
}

type tableLayout struct {
	o       TableOptions
	st      *TableState
	colors  theme.Palette
	columns []columnBuild
	actions int // visible index of the actions column, -1 for none
	// skeleton builds placeholder cells in place of caller rows.
	skeleton bool

	unfocusedFill mygostyle.Color
	unfocusedInk  mygostyle.Color
	selectedTint  mygostyle.Color
	hoverColor    mygostyle.Color
	padX, padY    float32
	body          ui.Rect
}

func newTableLayout(o TableOptions, st *TableState, t theme.Palette) *tableLayout {
	c := ui.Current()
	tl := &tableLayout{o: o, st: st, colors: t, actions: -1}
	for _, co := range o.Columns {
		id := co.ID
		if id == "" {
			id = co.Header
		}
		if co.Hidden || st.Hidden[id] {
			continue
		}
		live := TableColumn{
			Index:      len(tl.columns),
			ID:         id,
			Header:     co.Header,
			Align:      co.Align,
			Width:      co.Width,
			MinWidth:   co.MinWidth,
			MaxWidth:   co.MaxWidth,
			Sortable:   co.Sortable,
			Resizable:  co.Resizable,
			Hideable:   co.Hideable,
			Sorted:     st.Sort.Column == id,
			Descending: st.Sort.Column == id && st.Sort.Descending,
		}
		tl.columns = append(tl.columns, columnBuild{column: live, cell: co.Cell})
	}
	if o.RowActions != nil {
		tl.actions = len(tl.columns)
	}
	tl.padX = c.Theme().Space(2.5)
	if st.RowHeight <= 0 {
		tl.padY = c.Theme().Space(1.5)
	}
	base := t.Background
	if o.Variant == TableSecondary {
		base = t.Card
		tl.hoverColor = c.Theme().SurfaceHover
		tl.unfocusedFill, tl.unfocusedInk = unfocusedCardColors(t.Background, t.Card, t.CardForeground)
	}
	tint := mygostyle.RGB(0, 0, 0)
	if c.Theme().Dark {
		tint = mygostyle.RGB(255, 255, 255)
	}
	tl.selectedTint = base.Mix(tint, 0.04)
	return tl
}

func unfocusedCardColors(bg, card, ink mygostyle.Color) (fill, text mygostyle.Color) {
	surface := card.Over(bg)
	baseInk := ink.Over(surface)
	target := min(style.MinTextContrast, style.ContrastRatio(baseInk, surface))
	renderedContrast := func(candFill, candInk mygostyle.Color) (face mygostyle.Color, ratio float64) {
		face = candFill.Over(surface)
		return face, style.ContrastRatio(candInk.Over(face), face)
	}
	fill = surface.Mix(baseInk, 0.08)
	if _, ratio := renderedContrast(fill, ink); ratio >= target {
		return fill, ink
	}
	away := mygostyle.RGB(0, 0, 0)
	if style.Luminance(baseInk) < style.Luminance(surface) {
		away = mygostyle.RGB(255, 255, 255)
	}
	if shifted := surface.Mix(away, 0.12); shifted != surface {
		if _, ratio := renderedContrast(shifted, ink); ratio >= target {
			return shifted, ink
		}
	}
	face, _ := renderedContrast(fill, ink)
	strong := mygostyle.RGB(0, 0, 0)
	if style.Luminance(face) <= 0.179 {
		strong = mygostyle.RGB(255, 255, 255)
	}
	return fill, style.LegibleInk(baseInk, strong, face)
}

func (tl *tableLayout) cellRect(box ui.Rect) ui.Rect {
	return ui.Rect{
		X: box.X - tl.padX,
		Y: box.Y - tl.padY,
		W: box.W + 2*tl.padX,
		H: box.H + 2*tl.padY,
	}
}

func (tl *tableLayout) cellPaint(row, col int, baseTint, tint, line mygostyle.Color, secondary bool) func(p *ui.Painter, box ui.Rect) {
	return func(p *ui.Painter, box ui.Rect) {
		r := tl.cellRect(box)
		draw := func() {
			if baseTint.A != 0 {
				p.Fill(r, baseTint, 0)
			}
			if tint.A != 0 {
				p.Fill(r, tint, 0)
			}
			if line.A != 0 {
				p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: theme.Hairline}, line, 0)
			}
		}
		if !secondary {
			draw()
			return
		}
		tl.clipBody(p, draw)
	}
}

func (tl *tableLayout) clipBody(p *ui.Painter, draw func()) {
	inset := float32(theme.Hairline)
	body := ui.Rect{
		X: tl.body.X + inset,
		Y: tl.body.Y + inset,
		W: max(0, tl.body.W-2*inset),
		H: max(0, tl.body.H-2*inset),
	}
	p.Clip(body, max(0, theme.RadiusScale().XL-inset), draw)
}

func cellColumn(tl *tableLayout, col int) TableColumn {
	if col < 0 || col >= len(tl.columns) {
		return TableColumn{Align: mygostyle.End}
	}
	return tl.columns[col].column
}

func (tl *tableLayout) nativeColumns() []ui.TableColumn {
	cols := make([]ui.TableColumn, 0, len(tl.columns)+1)
	for _, cb := range tl.columns {
		col := cb.column
		cols = append(cols, ui.TableColumn{
			Title:    col.Header,
			ID:       col.ID,
			Width:    col.Width,
			MinWidth: col.MinWidth,
			MaxWidth: col.MaxWidth,
			Align:    col.Align,
			Sortable: col.Sortable,
			Fixed:    !col.Resizable,
		})
	}
	if tl.actions >= 0 {
		w := tl.o.ActionsWidth
		if w <= 0 {
			w = 64
		}
		cols = append(cols, ui.TableColumn{
			Title:    tl.o.ActionsHeader,
			ID:       actionsColumnID,
			Width:    w,
			MinWidth: w,
			Align:    mygostyle.End,
			Fixed:    true,
		})
	}
	return cols
}

const actionsColumnID = "\x00data.table.actions"

func (tl *tableLayout) buildCell(
	entry tableRowEntry,
	col int,
	original *ui.Theme,
	hoverY *ui.Signal[float32],
	tbPtr **ui.TableElement[tableRowEntry, any],
	_ *float32,
) {
	if tl.skeleton {
		tl.buildSkeletonCell(entry.pos, col)
		return
	}
	c := ui.Current()
	row := entry.pos
	t := tl.colors
	st := tl.st
	cellSelection := st.CellSelect && st.Selection.Mode == TableSelectionMultiple
	secondary := tl.o.Variant == TableSecondary

	ink := func() mygostyle.Color {
		pal := theme.ColorsFor(c)
		base := pal.Foreground
		if secondary {
			base = pal.CardForeground
		}
		tb := *tbPtr
		if !cellSelection || tb == nil || !tb.CellSelected(entry.key, col) {
			return base
		}
		cs := st.cellsStyleSig.Get()
		if cs.CellText.IsSet() && cs.CellText != mygostyle.Transparent {
			return cs.CellText
		}
		if (cs.Cell.IsSet() && cs.Cell != mygostyle.Transparent) || tb.Rows.FocusWithin() {
			return pal.PrimaryForeground
		}
		if secondary {
			return tl.unfocusedInk
		}
		return base
	}

	attrs := []mygostyle.Attr{
		mygostyle.Width(mygostyle.Fill),
		mygostyle.Height(mygostyle.Fill),
		mygostyle.MinWidth(0),
		mygostyle.TextColor(ink),
		mygostyle.FontSize(theme.ScaleFor(c, theme.Space(3.5))),
		mygostyle.FixedLineHeight(theme.ScaleFor(c, theme.Space(5))),
		mygostyle.Padding(theme.ScaleFor(c, theme.Space(1)), 0, theme.ScaleFor(c, theme.Space(1)), 0),
		mygostyle.Justify(mygostyle.Center),
	}
	switch column := cellColumn(tl, col); column.Align {
	case mygostyle.Center:
		attrs = append(attrs, mygostyle.Align(mygostyle.Center))
	case mygostyle.End:
		attrs = append(attrs, mygostyle.Align(mygostyle.End))
	}

	cell := ui.Box().Style(attrs...)

	first := row == 0
	var line mygostyle.Color
	if !first {
		line = t.Border
	}

	if secondary {
		ui.Effect(func() {
			tb := *tbPtr
			_ = hoverY.Get()
			_ = st.selKey.Get()
			if st.Selection.Rows != nil {
				_ = st.Selection.Rows.Len()
			}
			_ = st.Cells.Get()
			_ = st.cellsStyleSig.Get()
			if tb != nil {
				_ = tb.Rows.FocusWithin()
			}
			cell.Repaint()
		})
	} else {
		ui.Effect(func() {
			_ = st.selKey.Get()
			if st.Selection.Rows != nil {
				_ = st.Selection.Rows.Len()
			}
			cell.Repaint()
		})
	}

	cell.Draw(func(p *ui.Painter, box ui.Rect) {
		r := tl.cellRect(box)
		var baseTint, tint mygostyle.Color
		rowSelected := st.keySelected(entry.key)
		tb := *tbPtr

		if secondary {
			cs := st.cellsStyleSig.Peek()
			cellSelected := cellSelection && tb != nil && tb.CellSelected(entry.key, col)
			focused := tb != nil && tb.Rows.FocusWithin()
			hasCell := cs.Cell.IsSet() && cs.Cell != mygostyle.Transparent
			hasRow := cs.Row.IsSet() && cs.Row != mygostyle.Transparent
			hasStripe := cs.Stripe.IsSet() && cs.Stripe != mygostyle.Transparent
			switch {
			case cellSelected:
				if hasRow {
					baseTint = cs.Row
				}
				if hasCell {
					tint = cs.Cell
				} else if focused {
					tint = original.Accent
				} else {
					tint = tl.unfocusedFill
				}
			case cellSelection && rowSelected && hasRow:
				tint = cs.Row
			case cellSelection && !rowSelected && hasStripe && row%2 == 1:
				tint = cs.Stripe
			case rowSelected && !cellSelection:
				tint = tl.selectedTint
			}
			if baseTint.A == 0 && tint.A == 0 {
				if hy := hoverY.Peek(); hy >= r.Y && hy < r.Y+r.H {
					tint = tl.hoverColor
				}
			}
		} else {
			if rowSelected && !cellSelection {
				tint = tl.selectedTint
			}
		}

		draw := func() {
			if baseTint.A != 0 {
				p.Fill(r, baseTint, 0)
			}
			if tint.A != 0 {
				p.Fill(r, tint, 0)
			}
			if line.A != 0 {
				p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: theme.Hairline}, line, 0)
			}
		}
		if secondary {
			tl.clipBody(p, draw)
		} else if tint.A != 0 || line.A != 0 {
			draw()
		}
	})

	tr := TableRow{
		Index:    entry.under,
		Key:      entry.key,
		Selected: st.keySelected(entry.key),
		Disabled: entry.disabled,
	}

	cell.Children(func() {
		buildBody := func() {
			var e ui.Element
			switch {
			case col == tl.actions:
				if tl.o.RowActions != nil {
					e = tl.o.RowActions(tr)
				}
			case col >= 0 && col < len(tl.columns):
				cb := tl.columns[col]
				build := cb.cell
				if build == nil {
					build = tl.o.Cell
				}
				if build != nil {
					e = build(TableCell{Row: tr, Column: cb.column})
				}
			}
			if entry.disabled {
				style.Disabled(e, true)
			}
		}
		if secondary {
			ui.Themed(original).
				Style(mygostyle.Background(mygostyle.Transparent), mygostyle.Align(cellColumn(tl, col).Align)).
				Children(buildBody)
		} else {
			buildBody()
		}
	})

	if secondary && cellSelection {
		colID := cellColumn(tl, col).ID
		cell.DrawOver(func(p *ui.Painter, box ui.Rect) {
			tb := *tbPtr
			if tb == nil || !tb.Rows.FocusWithin() || st.selKey.Peek() != entry.key ||
				st.Cells.Peek().Cursor != colID || cell.FocusWithin() {
				return
			}
			cs := st.cellsStyleSig.Peek()
			border := cs.Cell
			if tb.CellSelected(entry.key, col) {
				border = cs.CellText
				if !border.IsSet() || border == mygostyle.Transparent {
					border = original.AccentText
				}
			} else if !border.IsSet() || border == mygostyle.Transparent {
				border = original.Accent
			}
			tl.clipBody(p, func() {
				p.Border(tl.cellRect(box), border, theme.Hairline, 0)
			})
		})
	}
}
