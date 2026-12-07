package gallery

func init() {
	RegisterComponent(ComponentPage{
		ID: "table", Title: "Table", Group: "Data", Order: 10,
		Description: "Virtualized rows with a fixed sortable header, resizable columns and row selection.",
		Examples: []ComponentExample{
			{Title: "Pagination", Description: "Eight deployments, four per page, with the summary and page controls in the footer.",
				Demo: func(s *State) {
					st := StateOf[tableState](s, "table")
					st.ensure()
					tablePaginatedExample(st)
				}},
			{Title: "Selection", Description: "Multiple row selection with an action on every row.",
				Demo: func(s *State) {
					st := StateOf[tableState](s, "table")
					st.ensure()
					tableSelectionExample(st)
				}},
			{Title: "Sorting", Description: "Click a sortable header to reorder the rows.",
				Demo: func(s *State) {
					st := StateOf[tableState](s, "table")
					st.ensure()
					tableSortingExample(st)
				}},
			{Title: "Card variant",
				Demo: func(s *State) {
					st := StateOf[tableState](s, "table")
					st.ensure()
					tableSecondaryExample(st)
				}},
			{Title: "Column visibility", Description: "Hidden columns keep their width and sort order.",
				Demo: func(s *State) {
					st := StateOf[tableState](s, "table")
					st.ensure()
					tableVisibilityExample(st)
				}},
			{Title: "Empty state", Description: "The empty builder replaces the row area when there are no rows.",
				Demo: func(s *State) {
					st := StateOf[tableState](s, "table")
					st.ensure()
					tableEmptyExample(st)
				}},
			{Title: "Loading", Description: "Placeholder rows under the header; with rows, a dimmed refresh.",
				Demo: tableLoadingDemo},
			{Title: "Disabled row", Description: "One row cannot be focused or selected.",
				Demo: func(s *State) {
					st := StateOf[tableState](s, "table")
					st.ensure()
					tableDisabledExample(st)
				}},
		},
		Code: `data.Table(data.TableOptions{
    Label: "Deployments", Variant: data.TablePrimary, Columns: columns,
    Rows: len(pageRows), State: &state,
    RowKey: func(row int) any { return pageRows[row].ID },
    Footer: func() ui.Element {
        return navigation.Pagination(navigation.PaginationOptions{
            Page: page, Pages: pages, Size: navigation.PaginationSmall,
            Summary: func() { ui.Text(summary) },
        })
    },
}).Style(style.Grow(1))`,
		Params: []ComponentParam{
			{"Label", "string", "required", "Names the table for assistive technology."},
			{"Loading", "bool", "false", "Placeholder rows without data; a dimmed refresh line with rows."},
			{"LoadingRows", "int", "5", "Number of placeholder rows."},
			{"Variant", "data.TableVariant", "TablePrimary", "Framed card or a flush table under a header card."},
			{"Columns", "[]data.TableColumnOptions", "required", "Columns left to right; sortable and resizable."},
			{"Rows", "int", "0", "Caller row count; rows build only as they scroll in."},
			{"State", "*data.TableState", "nil", "Caller-owned selection, sort, widths and hidden set."},
			{"RowKey", "func(int) any", "nil", "Stable row identity for selection."},
			{"RowDisabled", "func(int) bool", "nil", "Marks rows that cannot be chosen or activated."},
			{"Compare", "func(a, b data.TableRow) int", "nil", "Orders rows for the active sort."},
			{"RowActions", "func(*ui.Context, data.TableRow) ui.Element", "nil", "Trailing fixed actions cell."},
			{"Empty", "func(*ui.Context) ui.Element", "nil", "Replaces the row area when there are no rows."},
			{"Footer", "func(*ui.Context) ui.Element", "nil", "Row inside the frame for a summary and pagination."},
		},
		Tokens: []string{"Surface", "SurfaceForeground", "SurfaceSecondary", "SurfaceSecondaryForeground", "SeparatorTertiary", "Border"},
	})
}
