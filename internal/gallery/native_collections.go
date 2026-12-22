package gallery

import examples "github.com/Cyenoch/mygoui/internal/gallery/headlessexamples"

func collectionsPages() []*docPage {
	return []*docPage{
		headlessPage("VirtualList", "Virtual List", examples.VirtualList,
			"Drag across capture names to select a range in a list of 10,000 files.",
			[]apiRow{
				{"items", "ui.ListValue[T]", "—", "Supply a slice, function, signal, memo or async source."},
				{"key", "func(T) K", "—", "Return a stable, unique key."},
				{"row", "func(T, ui.ListRow)", "—", "Render each mounted row."},
				{"options", "headless.CollectionOptions[T, K]", "—", "Set Label and ItemLabel. Multiple binds a selection model and enables drag selection. Reserve Unfocused when zero is a key."},
			}, "Label names the viewport. ItemLabel names each row and supports typeahead.",
			keyRow{"Up / Down", "Select the previous or next file."}, keyRow{"Shift + Up / Down", "Extend the range."}, keyRow{"Cmd / Ctrl + A", "Select every file."}),
		headlessPage("VirtualGrid", "Virtual Grid", examples.VirtualGrid,
			"Switch between grid and list views, rename a file or drag it into a folder.",
			[]apiRow{
				{"items", "ui.ListValue[T]", "—", "Supply the current folder contents."},
				{"key", "func(T) K", "—", "Use a stable identity that survives renaming and moving. This example uses entry pointers."},
				{"cell", "func(T, ui.ListRow)", "—", "Render each visible item."},
				{"options", "headless.CollectionOptions[T, K]", "—", "Provide Label, ItemLabel and an optional Multiple model."},
				{"CellSize", "(minWidth, height float32)", "120, 120", "Fit as many columns as the viewport allows."},
			}, "ItemLabel gives each file an accessible name. Select binds its key and OnActivate handles Enter and double-click.",
			keyRow{"Arrow keys", "Move between files and folders."}, keyRow{"Enter", "Activate the selected item."}, keyRow{"Space", "Preview a file."}, keyRow{"F2", "Rename the selection."}),
		headlessPage("TreeView", "Tree View", examples.TreeView,
			"Expand the project folders to browse source and test files.",
			[]apiRow{
				{"roots", "ui.ListValue[T]", "—", "Supply the top-level nodes."},
				{"key", "func(T) K", "—", "Return a key unique across the tree."},
				{"children", "func(T) []T", "—", "Return child nodes or nil for a leaf."},
				{"row", "func(T, ui.TreeRow)", "—", "Render content after the prefix."},
				{"options", "headless.TreeOptions[T, K]", "—", "Set Label, ItemLabel, Expanded and a Prefix for indentation and disclosure."},
			}, "Use TreeRow.Arrow for disclosure and ItemLabel for the node name. The native tree reports nesting and expansion.",
			keyRow{"Up / Down", "Move through visible nodes."}, keyRow{"Right", "Expand or move to the first child."}, keyRow{"Left", "Collapse or move to the parent."}),
		headlessPage("BoxSelect", "Box Select", examples.BoxSelect,
			"Drag a rectangle across pages. Hold Cmd or Ctrl to add to the selection.",
			[]apiRow{
				{"model", "*selection.Model[K]", "—", "Share the grid’s Multiple model."},
				{"Item", "(key K, cell ui.Element)", "—", "Register each mounted cell inside the renderer."},
				{"Attach", "(view ui.Element, paint func(*ui.Painter, ui.Rect))", "—", "Bind the viewport and optionally paint the clipped selection rectangle."},
			}, "The grid exposes the same selected items to keyboard users and assistive technology.",
			keyRow{"Shift + Arrow keys", "Extend the native range."}, keyRow{"Cmd / Ctrl + A", "Select all pages."}, keyRow{"Escape", "Cancel the active rectangle."}),
		headlessPage("ReorderableList", "Reorderable List", examples.ReorderableList,
			"Drag a chapter into place or move the selected chapter with the keyboard.",
			[]apiRow{
				{"items", "ui.ListValue[T]", "—", "Use a writable slice signal for automatic moves."},
				{"key", "func(T) K", "—", "Keep each item’s identity stable across moves."},
				{"row", "func(T, ui.ListRow)", "—", "Render the draggable row."},
				{"options", "headless.ReorderableOptions[T, K]", "—", "Set Label, RowLabel and Selected. For other sources supply OnReorder(rows []int, to int), using the insertion index before removal."},
			}, "Use RowLabel to announce each chapter. Keyboard moves retain focus on the list.",
			keyRow{"Up / Down", "Select a chapter."}, keyRow{"Alt + Up / Down", "Move the selected chapter one position."}),
	}
}
