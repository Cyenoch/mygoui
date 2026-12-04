package data

import (
	"slices"

	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/internal/busy"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/theme"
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
	Rows ui.Selection[any]
}

// Clear chooses no row.
func (s *TableSelection) Clear() {
	s.Row = -1
	s.Rows.Clear()
}

// HasKey reports whether the row of key k is chosen in multiple mode.
func (s *TableSelection) HasKey(k any) bool { return s.Rows.Has(k) }

// TableState is a table's caller-owned state: its native scroll and selection
// state, its sort, the columns the caller hid, and a revision for changes to
// the rows that a frame cannot see.
//
// Revision must change when row data, a comparator's behavior or RowDisabled
// changes in place. Rows appearing or disappearing are noticed without it.
type TableState struct {
	// List is the native table state: its position, the widths and order the
	// user gave the columns (List.Columns), and native additions such as cell
	// selection and row dragging. Table sets List.Sort, List.Selected,
	// List.Selection, List.Key and List.CellsStyle on every build.
	List ui.ListState
	// CellsStyle colors native cell selection (List.CellSelect). TablePrimary
	// forwards it to ui.Table; TableSecondary paints it inside the rounded
	// card and leaves List.CellsStyle zeroed so native rows do not double-paint
	// or spill past card corners.
	CellsStyle ui.CellsStyle
	// Selection says whether and how rows are chosen.
	Selection TableSelection
	// Sort is the column the rows are sorted by. Header clicks update it;
	// set it to sort or clear the sort from the app.
	Sort TableSort
	// Hidden holds the IDs of columns the caller hid, including columns that
	// are not Hideable. Persist and restore it with the app's settings.
	Hidden map[string]bool
	// Revision tells the table that row data or a comparator changed in
	// place. Increment it when a cell, a key, a comparator result or a
	// disabled flag changes without the row count changing.
	Revision uint64

	order      []int
	orderRows  int
	orderRev   uint64
	orderSort  TableSort
	ordered    bool
	nativeSort ui.SortOrder
	lastSort   TableSort

	disabledSet   map[int]struct{}
	disabledKeys  map[any]struct{}
	disabledRows  int
	disabledRev   uint64
	disabledHas   bool
	disabledKeyed bool
	disabledDone  bool

	leadUnder   int
	leadKey     any
	leadHas     bool
	snapshot    []any
	snapshotSet map[any]struct{}
	snapshotLen int
	snapshotOK  bool
}

// HideColumn hides the column of id, if it is shown.
func (s *TableState) HideColumn(id string) {
	if s.Hidden == nil {
		s.Hidden = map[string]bool{}
	}
	s.Hidden[id] = true
}

// ShowColumn shows the column of id again.
func (s *TableState) ShowColumn(id string) {
	delete(s.Hidden, id)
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
func (s *TableState) ColumnHidden(id string) bool { return s.Hidden[id] }

// TableColumnOptions declares a column. ID is its stable identity, for the
// sort and for the hidden set; Header is its title and the fallback ID. Width
// 0 shares the room the other columns leave, MinWidth and MaxWidth bound it,
// and Cell builds a body cell. A nil Cell falls back to TableOptions.Cell.
// Cells inherit the table's 14 DIP size and 20 DIP line box; a
// builder that applies its own type role keeps that role's metrics.
type TableColumnOptions struct {
	ID       string
	Header   string
	Align    ui.Align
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
	Cell   func(c *ui.Context, cell TableCell) ui.Element
}

// TableColumn is the resolved form of a column, passed to cell builders. Index
// is its position among the visible columns.
type TableColumn struct {
	Index      int
	ID         string
	Header     string
	Align      ui.Align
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
	// State is the caller-owned state. When nil the table keeps a private
	// state for one window: it still scrolls and its headers still sort, but
	// the app cannot read or set its selection or sort.
	State *TableState
	// Cell builds a cell for a column whose Cell is nil.
	Cell func(c *ui.Context, cell TableCell) ui.Element
	// RowKey returns a stable, comparable identity for caller row i. Without
	// it, the row's index is its key and the selection moves with positions
	// when rows are inserted above it.
	RowKey func(row int) any
	// RowDisabled reports whether caller row i is disabled. Disabled rows are
	// dimmed, their cell content is disabled, and a selection that lands on
	// one is corrected after the frame.
	RowDisabled func(row int) bool
	// Compare orders rows for State.Sort, returning a negative number when a
	// comes first. It is stable and is not called when there is no sort. Bump
	// State.Revision when its results change without the row count changing.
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
	RowActions func(c *ui.Context, row TableRow) ui.Element
	// RowMenu builds a row's context menu, as ui.ListState.CellMenu does.
	RowMenu func(m *ui.Menu, row TableRow)
	// ActionsHeader titles the actions column.
	ActionsHeader string
	// ActionsWidth is the width of the actions column in DIPs; 0 uses 64.
	ActionsWidth float32
	// Empty builds the empty state shown when Rows is 0 or every column is
	// hidden. Without it, the table shows the localized empty message.
	Empty func(c *ui.Context) ui.Element
	// Loading marks the rows as on their way. With no rows the table shows
	// LoadingRows placeholder rows under the real header; with rows it dims
	// them, ignores input and draws a progress line along the top edge.
	Loading bool
	// LoadingRows is the number of placeholder rows; 0 shows 5.
	LoadingRows int
	// Disabled dims the table, takes it out of the Tab order and stops
	// every key and click; the rows keep their state.
	Disabled bool
	// Footer builds the row under the body with vertical centering. Use it for a result
	// summary and pagination; FillWidth or Grow its element to span the row.
	Footer func(c *ui.Context) ui.Element
}

// Table creates a COSS-style table. Rows are virtualized and the header is fixed
// while the rows scroll, through ui.Table and ui.ListState. The caller sizes
// the table or grows it in its parent:
//
//	state := data.TableState{Selection: data.TableSelection{Mode: data.TableSelectionMultiple, Row: -1}}
//	data.Table(c, data.TableOptions{
//		Label:   "Files",
//		Columns: []data.TableColumnOptions{{ID: "name", Header: "Name", Sortable: true, Cell: ...}},
//		Rows:    len(files),
//		State:   &state,
//	}).Grow(1)
func Table(c *ui.Context, o TableOptions) ui.Element {
	root := ui.Column(c).FillWidth().MinWidth(0)
	st := o.State
	if st == nil {
		st = ui.Local[TableState](root, "table", func() TableState {
			return TableState{Selection: TableSelection{Row: -1}}
		})
	}

	t := theme.Colors(c)
	root.TextColor(t.Foreground)

	// The caller may have changed the sort; a header click before this frame
	// changed the native sort. Reconcile them before the rows are built.
	sortChanged := st.syncSort()
	st.syncDisabled(&o)
	if sortChanged && o.OnSort != nil {
		o.OnSort(st.Sort)
	}
	if o.Rows > 0 {
		st.syncOrder(&o)
	}

	tl := newTableLayout(c, o, st, t)
	chrome := tableChrome(o, t, len(tl.columns) > 0 || tl.actions >= 0)
	if o.Loading && o.Rows <= 0 && len(tl.columns) > 0 {
		o.Rows, tl.skeleton = loadingRows(o.LoadingRows), true
		tl.o = o
	}
	if o.Rows <= 0 || len(tl.columns) == 0 {
		root.Busy(o.Loading)
		root.Children(func() { buildEmpty(c, o, st, tl, chrome) })
		buildTableFooter(c, o, root)
		return root
	}

	if tl.skeleton {
		st.wireSkeleton()
	} else {
		st.wire(&o)
	}
	shown := busy.Show(root, o.Loading && !tl.skeleton)
	var table ui.Element
	keys := false
	buildTable := func() {
		original := c.Theme()
		cols := tl.nativeColumns()
		cellSelection := !tl.skeleton && st.List.CellSelect && st.Selection.Mode == TableSelectionMultiple
		var prevHeaderCell func(ui.Element, int)
		if o.Variant == TableSecondary {
			// Native row fills are square. Paint them per cell inside the card
			// instead, preserving the toolkit's input and selection state.
			rowTheme := *original
			rowTheme.SurfaceHover = ui.Color{}
			rowTheme.SurfacePressed = ui.Color{}
			rowTheme.Accent = ui.Color{}
			rowTheme.InactiveAccent = ui.Color{}
			// The card already owns its top edge; the native header divider
			// would draw a second square rule immediately above its corners.
			rowTheme.Border = ui.Color{}
			if cellSelection {
				rowTheme.AccentText = ui.Color{}
			}
			c.SetTheme(&rowTheme)
			prevHeaderCell = st.List.HeaderCell
			st.List.HeaderCell = tl.wrapHeaderCell(c, cols, original, prevHeaderCell, original.SurfacePressed.Over(t.Background))
		}
		table = ui.Table(c, &st.List, cols, o.Rows, func(row, col int) {
			// Native rows use a transparent theme, but caller widgets keep the
			// original theme, including when a virtualized row builds later.
			if o.Variant == TableSecondary {
				rowTheme := c.Theme()
				c.SetTheme(original)
				tl.buildCell(c, row, col)
				c.SetTheme(rowTheme)
			} else {
				tl.buildCell(c, row, col)
			}
		}).
			Grow(1).MinWidth(0).
			Label(o.Label).Busy(o.Loading).
			// The native header inherits its font size; cells set theirs too.
			FontSize(theme.Scale(c, 14))
		if o.Variant == TableSecondary {
			st.List.HeaderCell = prevHeaderCell
			c.SetTheme(original)
			tl.decorateHeader(c, table, cols)
			tl.focused = table.Focused()
			_, y, _ := table.PointerPosition()
			tl.hovered = table.Hovered()
			tl.hoverY = table.LayoutBounds().Y + y
		}
		switch {
		case o.Disabled:
			table.Disabled(true)
		case tl.skeleton:
			table.IgnoreInput(true)
		default:
			busy.Dim(table, o.Loading, shown)
			// A choice made while a key that moves it is down came from
			// the keys, which afterBuild carries past a disabled row.
			// Reading the keys draws a frame as they change, so only a
			// table with disabled rows reads them.
			keys = len(st.disabledSet) > 0 && slices.ContainsFunc(c.KeysDown(), func(k ui.Key) bool {
				return slices.Contains(choiceKeys, k)
			})
		}
	}
	root.Children(func() {
		if tl.skeleton {
			mygoui.SkeletonGroup(c, mygoui.SkeletonGroupOptions{}, buildTable).Grow(1)
		} else {
			buildTable()
		}
		busy.Line(c, shown, tableCorner(o))
	})

	if !tl.skeleton {
		changed := st.afterBuild(&o, table.Changed(), sortChanged, keys, keys && c.Modifiers()&ui.Shift != 0)
		if changed && o.OnSelectionChange != nil {
			o.OnSelectionChange(st.Selection)
		}
		if table.Submitted() && o.OnRowActivate != nil {
			if row, ok := st.activeRow(&o); ok {
				o.OnRowActivate(row)
			}
		}
	}
	buildTableFooter(c, o, root)
	return root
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
		p.Stroke(body, t.Border, radius, theme.Hairline)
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
func buildTableFooter(c *ui.Context, o TableOptions, root ui.Element) {
	if o.Footer == nil {
		return
	}
	root.Children(func() {
		foot := ui.Row(c).FillWidth().Shrink(0).
			Gap(theme.Scale(c, theme.Space(2))).AlignItems(ui.Center).
			Padding(theme.Scale(c, theme.Space(2.5)), theme.Scale(c, theme.Space(4)))
		foot.Children(func() { o.Footer(c) })
	})
}

// columnBuild is one visible column: its public description and its cell
// builder, or the actions column.
type columnBuild struct {
	column TableColumn
	cell   func(c *ui.Context, cell TableCell) ui.Element
}

type tableLayout struct {
	o       TableOptions
	st      *TableState
	colors  theme.Palette
	columns []columnBuild
	actions int // visible index of the actions column, -1 for none
	// skeleton builds placeholder cells in place of caller rows.
	skeleton bool

	// A row is resolved once for all of its cells in a pass: RowKey and the
	// selection lookup are per row, not per cell.
	rowPos int
	row    TableRow
	rowOK  bool

	// Row paint callbacks are built once per pass and shared by the cells.
	cellsStyle                                              ui.CellsStyle
	unfocusedInk                                            ui.Color
	padX, padY                                              float32
	paintFirst, paintRow, paintSelected, paintSelectedFirst func(p *ui.Painter, box ui.Rect)
	paintCellSelected, paintCellSelectedFirst               func(p *ui.Painter, box ui.Rect)
	paintCellUnfocused, paintCellUnfocusedFirst             func(p *ui.Painter, box ui.Rect)
	paintCellRow, paintCellRowFirst, paintStripe            func(p *ui.Painter, box ui.Rect)
	body                                                    ui.Rect
	hovered                                                 bool
	hoverY                                                  float32
	hoverColor                                              ui.Color
	focused                                                 bool
	headers                                                 []ui.Rect
}

func newTableLayout(c *ui.Context, o TableOptions, st *TableState, t theme.Palette) *tableLayout {
	tl := &tableLayout{o: o, st: st, colors: t, actions: -1, cellsStyle: st.CellsStyle}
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
	tl.headers = make([]ui.Rect, len(tl.nativeColumns()))
	// The toolkit pads body cells by 10 DIP horizontally, and 6 DIP vertically
	// unless RowHeight > 0 suppresses vertical padding. A cell's content box
	// is inset by those paddings, so painting through Draw expands back to the
	// actual cell edges without leaving seams or clipping thin rows.
	tl.padX = c.Theme().Space(2.5)
	if st.List.RowHeight <= 0 {
		tl.padY = c.Theme().Space(1.5)
	}
	line := t.Border
	base := t.Background
	if o.Variant == TableSecondary {
		base = t.Card
		tl.hoverColor = c.Theme().SurfaceHover
	}
	tint := ui.RGB(0, 0, 0)
	if c.Theme().Dark {
		tint = ui.RGB(255, 255, 255)
	}
	selected := base.Mix(tint, 0.04)
	tl.paintFirst = tl.cellPaint(ui.Color{}, ui.Color{}, ui.Color{})
	tl.paintRow = tl.cellPaint(ui.Color{}, ui.Color{}, line)
	tl.paintSelected = tl.cellPaint(ui.Color{}, selected, line)
	tl.paintSelectedFirst = tl.cellPaint(ui.Color{}, selected, ui.Color{})
	if o.Variant == TableSecondary {
		cs := tl.cellsStyle
		cellFill := c.Theme().Accent
		// Derive the muted unfocused selection from Card while preserving at
		// least MinTextContrast (4.5:1) with CardForeground.
		unfocusedFill, unfocusedInk := unfocusedCardColors(t.Background, t.Card, t.CardForeground)
		tl.unfocusedInk = unfocusedInk
		if cs.Cell != ui.Transparent {
			cellFill = cs.Cell
			unfocusedFill = cs.Cell
		}
		tl.paintCellSelected = tl.cellPaint(cs.Row, cellFill, line)
		tl.paintCellSelectedFirst = tl.cellPaint(cs.Row, cellFill, ui.Color{})
		tl.paintCellUnfocused = tl.cellPaint(cs.Row, unfocusedFill, line)
		tl.paintCellUnfocusedFirst = tl.cellPaint(cs.Row, unfocusedFill, ui.Color{})
		if cs.Row != ui.Transparent {
			tl.paintCellRow = tl.cellPaint(ui.Color{}, cs.Row, line)
			tl.paintCellRowFirst = tl.cellPaint(ui.Color{}, cs.Row, ui.Color{})
		}
		if cs.Stripe != ui.Transparent {
			tl.paintStripe = tl.cellPaint(ui.Color{}, cs.Stripe, line)
		}
	}
	return tl
}

func unfocusedCardColors(bg, card, ink ui.Color) (fill, text ui.Color) {
	surface := card.Over(bg)
	baseInk := ink.Over(surface)
	target := min(style.MinTextContrast, style.ContrastRatio(baseInk, surface))
	renderedContrast := func(candFill, candInk ui.Color) (face ui.Color, ratio float64) {
		face = candFill.Over(surface)
		return face, style.ContrastRatio(candInk.Over(face), face)
	}
	fill = surface.Mix(baseInk, 0.08)
	if _, ratio := renderedContrast(fill, ink); ratio >= target {
		return fill, ink
	}
	away := ui.RGB(0, 0, 0)
	if style.Luminance(baseInk) < style.Luminance(surface) {
		away = ui.RGB(255, 255, 255)
	}
	if shifted := surface.Mix(away, 0.12); shifted != surface {
		if _, ratio := renderedContrast(shifted, ink); ratio >= target {
			return shifted, ink
		}
	}
	face, _ := renderedContrast(fill, ink)
	strong := ui.RGB(0, 0, 0)
	if style.Luminance(face) <= 0.179 {
		strong = ui.RGB(255, 255, 255)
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

// cellPaint returns a cell's Draw: an optional base fill (such as row tint
// behind a translucent cell fill), an optional foreground tint, and an
// optional separator on the row's top edge, all reaching the native cell
// padding. The separator belongs to the lower row so that row's fill, painted
// later, cannot cover it.
func (tl *tableLayout) cellPaint(baseTint, tint, line ui.Color) func(p *ui.Painter, box ui.Rect) {
	if baseTint.A == 0 && tint.A == 0 && line.A == 0 && tl.o.Variant != TableSecondary {
		return nil
	}
	return func(p *ui.Painter, box ui.Rect) {
		row := tl.cellRect(box)
		fill := tint
		if baseTint.A == 0 && fill.A == 0 && tl.hovered && tl.hoverY >= row.Y && tl.hoverY < row.Y+row.H {
			fill = tl.hoverColor
		}
		draw := func() {
			if baseTint.A != 0 {
				p.Fill(row, baseTint, 0)
			}
			if fill.A != 0 {
				p.Fill(row, fill, 0)
			}
			if line.A != 0 {
				p.Fill(ui.Rect{X: row.X, Y: row.Y, W: row.W, H: theme.Hairline}, line, 0)
			}
		}
		if tl.o.Variant != TableSecondary {
			draw()
			return
		}
		tl.clipBody(p, draw)
	}
}

func (tl *tableLayout) clipBody(p *ui.Painter, draw func()) {
	inset := float32(theme.Hairline)
	body := ui.Rect{X: tl.body.X + inset, Y: tl.body.Y + inset,
		W: max(0, tl.body.W-2*inset), H: max(0, tl.body.H-2*inset)}
	// Keep this the innermost clip: MyGo 0.7.1's GPU shapes only that clip.
	p.Clip(body, max(0, theme.RadiusScale().XL-inset), draw)
}

// cellColumn returns the column description a cell of col shows, or an empty
// one for the actions column and an out-of-range column.
func cellColumn(tl *tableLayout, col int) TableColumn {
	if col < 0 || col >= len(tl.columns) {
		return TableColumn{Align: ui.End}
	}
	return tl.columns[col].column
}

// rowAt returns the metadata of displayed row pos, reused by every cell of
// that row in this pass.
func (tl *tableLayout) rowAt(pos int) TableRow {
	if tl.rowOK && tl.rowPos == pos {
		return tl.row
	}
	tl.rowPos, tl.row, tl.rowOK = pos, tl.st.rowAt(&tl.o, pos), true
	return tl.row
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
			Align:    ui.End,
			Fixed:    true,
		})
	}
	return cols
}

const actionsColumnID = "\x00data.table.actions"

// buildCell builds body cell (row, col). It runs inside ui.Table's row build,
// so constructors called by the caller's builder attach to the cell.
func (tl *tableLayout) buildCell(c *ui.Context, row, col int) {
	if tl.skeleton {
		tl.buildSkeletonCell(c, row, col)
		return
	}
	if row < 0 || row >= len(tl.st.order) {
		return
	}
	r := tl.rowAt(row)
	t := tl.colors
	ink := t.Foreground
	if tl.o.Variant == TableSecondary {
		ink = t.CardForeground
	}
	cellSelection := tl.st.List.CellSelect && tl.st.Selection.Mode == TableSelectionMultiple
	cellSelected := cellSelection && tl.st.List.CellSelected(row, col)
	cellEmphasized := cellSelected && (tl.cellsStyle.Cell != ui.Transparent || tl.st.List.Emphasized(c))
	if cellSelected {
		switch {
		case tl.cellsStyle.CellText != ui.Transparent:
			ink = tl.cellsStyle.CellText
		case cellEmphasized:
			ink = t.PrimaryForeground
		case tl.o.Variant == TableSecondary:
			ink = tl.unfocusedInk
		}
	}
	cell := ui.Box(c).FillWidth().FillHeight().MinWidth(0).TextColor(ink).
		// MyGo provides the 10 DIP horizontal padding; add 4 DIP vertically.
		FontSize(theme.Scale(c, theme.Space(3.5))).
		FixedLineHeight(theme.Scale(c, theme.Space(5))).
		PaddingY(theme.Scale(c, theme.Space(1))).
		// The content box fills the cell so the row paint can reach its
		// edges; the column's alignment therefore has to place the content
		// here rather than in the toolkit's cell, and the content stays
		// vertically centered as align-middle does.
		Justify(ui.Center)
	if tl.o.Variant == TableSecondary && col >= 0 && col < len(tl.headers) && tl.headers[col].W == 0 {
		bounds := cell.LayoutBounds()
		if bounds.W > 0 {
			tl.headers[col] = ui.Rect{X: bounds.X - tl.padX, W: bounds.W + 2*tl.padX}
		}
	}
	switch column := cellColumn(tl, col); column.Align {
	case ui.Center:
		cell.AlignItems(ui.Center)
	case ui.End:
		cell.AlignItems(ui.End)
	}
	first := row == 0
	switch {
	case cellSelected && tl.o.Variant == TableSecondary && first:
		if cellEmphasized {
			cell.Draw(tl.paintCellSelectedFirst)
		} else {
			cell.Draw(tl.paintCellUnfocusedFirst)
		}
	case cellSelected && tl.o.Variant == TableSecondary:
		if cellEmphasized {
			cell.Draw(tl.paintCellSelected)
		} else {
			cell.Draw(tl.paintCellUnfocused)
		}
	case cellSelection && tl.o.Variant == TableSecondary && r.Selected && tl.cellsStyle.Row != ui.Transparent:
		if first {
			cell.Draw(tl.paintCellRowFirst)
		} else {
			cell.Draw(tl.paintCellRow)
		}
	case cellSelection && tl.o.Variant == TableSecondary && !r.Selected && tl.cellsStyle.Stripe != ui.Transparent && row%2 == 1:
		cell.Draw(tl.paintStripe)
	case r.Selected && first && !cellSelection:
		cell.Draw(tl.paintSelectedFirst)
	case r.Selected && !cellSelection:
		cell.Draw(tl.paintSelected)
	case !first:
		cell.Draw(tl.paintRow)
	case tl.o.Variant == TableSecondary:
		cell.Draw(tl.paintFirst)
	}
	cell.Children(func() {
		var e ui.Element
		switch {
		case col == tl.actions:
			if tl.o.RowActions != nil {
				e = tl.o.RowActions(c, r)
			}
		case col >= 0 && col < len(tl.columns):
			cb := tl.columns[col]
			build := cb.cell
			if build == nil {
				build = tl.o.Cell
			}
			if build != nil {
				e = build(c, TableCell{Row: r, Column: cb.column})
			}
		}
		if r.Disabled {
			style.Disabled(e, true)
		}
	})
	if tl.o.Variant == TableSecondary && cellSelection && tl.st.Selection.Row == row &&
		tl.st.List.Cells.Cursor == cellColumn(tl, col).ID && !cell.FocusWithin() {
		border := tl.cellsStyle.Cell
		if cellSelected {
			border = tl.cellsStyle.CellText
			if border == ui.Transparent {
				border = c.Theme().AccentText
			}
		} else if border == ui.Transparent {
			border = c.Theme().Accent
		}
		cell.DrawOver(func(p *ui.Painter, box ui.Rect) {
			if !tl.focused {
				return
			}
			tl.clipBody(p, func() {
				p.Stroke(tl.cellRect(box), border, 0, theme.Hairline)
			})
		})
	}
}
