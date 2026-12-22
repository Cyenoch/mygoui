package gallery

import examples "github.com/Cyenoch/mygoui/internal/gallery/headlessexamples"

func workspacePages() []*docPage {
	resize := keyRow{"Left / Right", "Move the focused divider by 10 DIPs."}
	activate := keyRow{"Enter / Space", "Activate the focused button or checkbox."}
	dismiss := keyRow{"Escape", "Dismiss the compact navigation drawer."}
	navigate := keyRow{"Up / Down · Home / End", "Select the previous, next, first or last available row."}
	return []*docPage{
		headlessPage("Workspace", "Workspace", examples.Workspace,
			"Read messages, swipe to archive and undo changes across the mailbox.",
			[]apiRow{
				{"Navigation", "NavigationOptions", "{}", "Configure the sidebar, title bar and compact drawer."},
				{"Sidebar, Content, Inspector", "func()", "nil", "Build the navigation, main view and optional details pane."},
				{"InspectorPane", "PaneOptions", "{}", "Set the trailing width, limits, collapse signal and reset width."},
				{"StatusBar", "func()", "nil", "Build a footer below all panes."},
			}, "Named dividers expose their current size and range. Collapsed panes leave the accessibility tree.", resize, navigate, activate, dismiss),
		headlessPage("SplitPane", "Split Pane", examples.SplitPane,
			"Drag the divider to change a percentage or double-click it to restore the initial share.",
			[]apiRow{
				{"size", "*ui.Signal[float32]", "—", "Read and write the measured pane size in DIPs or percent."},
				{"options.Vertical, options.Percent", "bool", "false", "Stack vertically or measure a share from 0 to 100."},
				{"options.Second", "bool", "false", "Measure and collapse the second pane."},
				{"options.Limits", "ui.SplitLimits", "{}", "Constrain both panes in DIPs."},
				{"options.Reset", "float32", "0", "Set the double-click target. Use HasReset for zero."},
				{"options.Collapsed", "func() bool", "nil", "Hide the measured pane and divider without losing state."},
				{"first, second", "func()", "—", "Build the two retained panes."},
			}, "The native splitter reports its value and limits.", keyRow{"Left / Right · Up / Down", "Move the focused divider along the split axis."}),
		headlessPage("ResizableGroup", "Resizable Group", examples.ResizableGroup,
			"Drag either divider to resize three columns. The final pane takes the remaining space.",
			[]apiRow{
				{"vertical", "bool", "—", "Use rows instead of columns."},
				{"panels", "[]ResizablePanel", "—", "Give each panel a Size signal, Content builder, Min, Max and Reset in DIPs."},
				{"lastMin", "float32", "—", "Reserve this much space for the flexible pane, at least 40 DIPs."},
				{"last", "func()", "—", "Build the flexible pane."},
			}, "Every divider is a separate focusable native splitter.", keyRow{"Tab", "Move between dividers and controls."}, keyRow{"Arrow keys", "Resize along the group axis."}),
		headlessPage("Sidebar", "Sidebar", examples.Sidebar,
			"Choose a team or fold the project list. Type a prefix to jump to a visible team.",
			[]apiRow{
				{"selected", "*ui.Signal[string]", "nil", "Store the selected item ID."},
				{"label", "string", "—", "Name the navigation tree."},
				{"Item(id, label, disabled)", "ui.Element", "—", "Register a row with a stable ID, name and optional disabled predicate."},
				{"SidebarSection(title, open)", "ui.Element", "—", "Bind an optional disclosure to a boolean signal."},
			}, "The tree exposes checked items and expanded section headings.", navigate, keyRow{"Letters / digits", "Find a row by prefix. Repeat a letter to cycle."}, keyRow{"Enter / Space", "Toggle a focused section."}),
		headlessPage("Inspector", "Inspector", examples.Inspector,
			"Pan and zoom the canvas, pick a fill and drag the radius control. Hide and reopen Properties to resume editing.",
			[]apiRow{
				{"pane.Width", "*ui.Signal[float32]", "nil", "Control the trailing width in DIPs."},
				{"pane.Collapsed", "*ui.Signal[bool]", "nil", "Hide the inspector while retaining its contents."},
				{"pane.Reset", "float32", "220", "Initial width without a signal and double-click target."},
				{"pane.Limits", "ui.SplitLimits", "{}", "Apply first limits to content and second limits to the inspector."},
				{"content, inspector", "func()", "—", "Build the main view and trailing panel."},
			}, "Hiding the panel moves focus out of its controls.", resize, activate),
		headlessPage("NavigationSplitView", "Navigation Split View", examples.NavigationSplitView,
			"Edit a workspace name, switch appearance and record a shortcut. Settings sections move into a drawer on narrow screens.",
			[]apiRow{
				{"options.Pane", "PaneOptions", "{}", "Control sidebar sizing, collapse and divider appearance."},
				{"options.CompactWidth", "float32", "760", "Switch to a drawer below this width. Negative keeps the split."},
				{"options.CompactDrawer", "*ui.Signal[bool]", "nil", "Control the compact drawer directly."},
				{"options.TitleBar", "func(func() float32)", "nil", "Receive the visible leading width for title bar clearance."},
				{"sidebar, detail", "func()", "—", "Build navigation and retained detail content."},
			}, "The compact drawer uses modal focus handling.", resize, activate, dismiss),
		headlessPage("TitleBar", "Title Bar", examples.TitleBar,
			"Compose interactive controls inside a draggable window header. This embedded preview ignores host gestures.",
			[]apiRow{
				{"options.Label", "string", "Title or Title bar", "Name the header for assistive technology."},
				{"options.Span", "TitleBarSpan", "SpanWindow", "Reserve native controls on both edges, the start or the end."},
				{"options.MinHeight", "float32", "52", "Set the minimum height before zoom and system insets."},
				{"options.LeadingInset", "func() float32", "nil", "Account for an adjacent sidebar."},
				{"options.Embedded", "bool", "false", "Ignore window controls, dragging and double-click gestures."},
				{"options.OnDoubleClick", "func()", "nil", "Override the native double-click action."},
			}, "The header defaults to a banner. Give each child control an accessible name.", keyRow{"Tab", "Focus the next interactive child."}, keyRow{"Space", "Toggle the pinned state."}),
	}
}
