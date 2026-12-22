package gallery

import examples "github.com/Cyenoch/mygoui/internal/gallery/headlessexamples"

func nativeNavigationPages() []*docPage {
	return []*docPage{
		headlessPage("NavigationStack", "Navigation Stack", examples.NavigationStack,
			"Open the draft, edit it, then drag the title past halfway to go back. Forward restores the retained page.",
			[]apiRow{
				{"router", "*ui.Router", "—", "Owns history, navigation guards and page retention. Set SystemStack before mounting on phones."},
				{"label", "string", "—", "Names the navigation bar."},
				{"page", "func(*ui.Route)", "—", "Builds each page and sets its title."},
			}, "The native history buttons provide keyboard alternatives to dragging.",
			keyRow{"Cmd+[ / Alt+Left", "Go back in left-to-right layouts."},
			keyRow{"Cmd+] / Alt+Right", "Go forward in left-to-right layouts."}),
		headlessPage("DocumentTabs", "Document Tabs", examples.DocumentTabs,
			"Edit notes, drag to reorder, and reopen a closed tab with its draft intact.",
			[]apiRow{
				{"tabs", "*ui.Signal[[]headless.DocumentTab]", "—", "Use stable keys and place pinned documents first. Keep buffers by key."},
				{"selected", "*ui.Signal[int]", "—", "Zero-based selection, or -1 after closing the last document."},
				{"options", "headless.DocumentTabsOptions", "—", "Label names the list. NoClose and NoReorder disable actions. OnClose takes over confirmation and recovery."},
			}, "Tabs announce pinned and unsaved state. Confirming a dirty close requires an explicit choice.",
			keyRow{"Left / Right / Home / End", "Select a tab."},
			keyRow{"Cmd/Ctrl+Shift+P", "Open note commands to toggle the split preview or start a search."},
			keyRow{"Cmd/Ctrl+F", "Find and replace text in the active editor."},
			keyRow{"Delete / Backspace", "Request closure of the focused tab."},
			keyRow{"Cmd/Ctrl+Shift+T", "Reopen the last closed document while the tab list has focus."},
			keyRow{"Escape", "Cancel the close prompt."}),
		headlessPage("Breadcrumb", "Breadcrumb", examples.Breadcrumb,
			"Choose an ancestor to shorten the current path.",
			[]apiRow{
				{"path", "ui.ListValue[string]", "—", "Ordered labels from root to current page."},
				{"label", "string", "—", "Names the navigation landmark."},
				{"choose", "func(int)", "nil", "Receives the ancestor index. Omit for a read-only path."},
				{"separator", "func()", "nil", "Draws a decorative separator."},
				{"style", "func(ui.Element, bool)", "nil", "Styles each item using its current-page flag."},
				{"overflow", "headless.BreadcrumbOverflow", "optional", "Set a slot limit of at least three and render the omitted ancestors."},
			}, "The current page is marked as text. Only actionable ancestors are links.",
			keyRow{"Tab / Shift+Tab", "Move between ancestors."},
			keyRow{"Enter / Space", "Choose the focused ancestor."}),
	}
}
