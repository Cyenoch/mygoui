package gallery

import examples "github.com/Cyenoch/mygoui/internal/gallery/headlessexamples"

func gridPages() []*docPage {
	return []*docPage{
		headlessPage("DataGrid", "Data Grid", examples.DataGrid,
			"Compose a native table with 2D cell selection, inline editing, sorting, column layout persistence, and TSV copy/paste.",
			[]apiRow{
				{"items", "ui.ListValue[Item]", "—", "Supplies the visible row slice reactively."},
				{"key", "func(Item) Key", "—", "Returns a stable key for each row."},
				{"columns", "[]ui.TableColumn", "—", "Declares widths, alignment, sorting, fixed, frozen, and row header columns."},
				{"cell", "func(Item, int)", "—", "Builds each cell; use ui.EditableText for inline editing."},
				{"opts", "...DataGridOptions[Item, Key]", "optional", "Configures selection, cells, layout, sorting, Tab navigation, copy/cut/paste, and menus."},
			},
			"Label the grid, keep RowHeader columns for whole-row selection, and expose sortable columns with keyboard focus.",
			keyRow{"Arrow keys", "Move the active cell and collapse the range."},
			keyRow{"Shift + Arrow", "Extend the selected cell block."},
			keyRow{"Tab / Shift+Tab", "Move across columns and wrap rows when TabMovesCells is enabled."},
			keyRow{"Cmd/Ctrl + Home / End", "Jump to the first or last data cell."},
			keyRow{"F2 / Type", "Edit the cursor cell in place; Escape cancels and Enter commits."},
			keyRow{"Cmd/Ctrl + C / X / V", "Copy, cut, or paste selected cells as TSV."},
			keyRow{"Delete / Backspace", "Clear editable selected cells via OnPaste."},
		),
	}
}
