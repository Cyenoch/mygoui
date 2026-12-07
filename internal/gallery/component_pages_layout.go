package gallery

import (
	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/layout"
	"github.com/Cyenoch/mygoui/navigation"
	"github.com/Cyenoch/mygoui/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// layoutState is the caller-owned state behind the layout demos: each
// view's pane sizes and flags.
type layoutState struct {
	ready bool
	view  *ui.Signal[int]

	files, details                   *ui.Signal[float32]
	filesCollapsed, detailsCollapsed *ui.Signal[bool]

	fixedCollapsed *ui.Signal[bool]
	sheetOpen      *ui.Signal[bool]

	shellSidebar, shellInspector                   *ui.Signal[float32]
	shellSidebarCollapsed, shellInspectorCollapsed *ui.Signal[bool]
	shellSidebarOpen, shellInspectorOpen           *ui.Signal[bool]
}

func layoutDemo(body func(st *layoutState)) func(*State) {
	return func(s *State) {
		st := StateOf[layoutState](s, "layout")
		if !st.ready {
			st.ready = true
			st.view = ui.NewSignal(0)
			st.files = ui.NewSignal[float32](0)
			st.details = ui.NewSignal[float32](0)
			st.filesCollapsed = ui.NewSignal(false)
			st.detailsCollapsed = ui.NewSignal(false)
			st.fixedCollapsed = ui.NewSignal(false)
			st.sheetOpen = ui.NewSignal(false)
			st.shellSidebar = ui.NewSignal[float32](0)
			st.shellInspector = ui.NewSignal[float32](0)
			st.shellSidebarCollapsed = ui.NewSignal(false)
			st.shellInspectorCollapsed = ui.NewSignal(false)
			st.shellSidebarOpen = ui.NewSignal(false)
			st.shellInspectorOpen = ui.NewSignal(false)
		}
		body(st)
	}
}

// layoutFrame is the window a layout demo stands in.
func layoutFrame(height float32, body func()) {
	c := ui.Current()
	attrs := []style.Attr{
		style.Width(style.Fill),
		style.MinWidth(0),
		style.Overflow(style.Clip),
		style.Radius(func() float32 { return theme.RadiusScale().LG }),
		style.BorderWidth(theme.Hairline),
		style.BorderColor(func() style.Color { return theme.ColorsFor(c).Border }),
		style.Background(func() style.Color { return theme.ColorsFor(c).Background }),
	}
	if height > 0 {
		attrs = append(attrs, style.Height(theme.Scale(height)))
	}
	ui.Column().Style(attrs...).Children(body)
}

func layoutPane(title string, lines ...string) {
	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.Padding(theme.Space12), style.Gap(theme.Space8)).Children(func() {
		mygoui.Typography(title, mygoui.TypographyOptions{Type: theme.TypeH6})
		for _, line := range lines {
			mygoui.Paragraph(line, true).Key(line)
		}
	})
}

func layoutIconButton(label string, icon *ui.SVG) {
	mygoui.Button(mygoui.ButtonOptions{
		Label: label, Icon: icon, IconOnly: true,
		Variant: mygoui.ButtonGhost, Size: theme.ButtonSmall,
	})
}

func titleBarWindowBody(_ *layoutState) {
	layoutFrame(0, func() {
		layout.TitleBar(layout.TitleBarOptions{
			Title: "Quarterly report", Borderless: true,
			Leading: func() { layoutIconButton("Back", lucide.ChevronLeft()) },
			Trailing: func() {
				layoutIconButton("Share", lucide.Share())
				layoutIconButton("More", lucide.Ellipsis())
			},
		})
	})
}

func titleBarCenterBody(st *layoutState) {
	layoutFrame(0, func() {
		layout.TitleBar(layout.TitleBarOptions{
			Label: "Document views", Borderless: true,
			Leading: func() { layoutIconButton("Back", lucide.ChevronLeft()) },
			Center: func() {
				ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() {
					navigation.SegmentedControl(navigation.SegmentedControlOptions{
						Label: "View", Selected: st.view,
						Items: []navigation.TabOptions{{Label: "Outline"}, {Label: "Pages"}, {Label: "Notes"}},
					})
				})
			},
			Trailing: func() { layoutIconButton("Share", lucide.Share()) },
		})
	})
}

func splitViewResizableBody(st *layoutState) {
	layoutFrame(320, func() {
		layout.TitleBar(layout.TitleBarOptions{
			Title: "Project", Span: layout.SpanEnd,
			Leading: func() {
				layout.PaneToggle(layout.PaneToggleOptions{
					Collapsed: st.filesCollapsed, Compact: layout.CompactNever,
				})
			},
			Trailing: func() {
				layout.PaneToggle(layout.PaneToggleOptions{
					Collapsed: st.detailsCollapsed, Compact: layout.CompactNever, End: true,
				})
			},
		})
		layout.SplitView(layout.SplitViewOptions{
			Compact: layout.CompactNever, ContentMin: 160,
			Start: &layout.PaneOptions{
				Label: "Files", Size: st.files, Width: 180, Min: 120, Collapsed: st.filesCollapsed,
				Body: func() { layoutPane("Files", "main.go", "go.mod", "README.md") },
			},
			Content: func() { layoutPane("main.go", "Drag a divider, or focus it and press the arrow keys.") },
			End: &layout.PaneOptions{
				Label: "Details", Size: st.details, Width: 180, Min: 120, Collapsed: st.detailsCollapsed,
				Body: func() { layoutPane("Details", "Go source", "1.2 KB") },
			},
		})
	})
}

func splitViewFixedBody(st *layoutState) {
	layoutFrame(260, func() {
		layout.TitleBar(layout.TitleBarOptions{
			Title: "Settings", Span: layout.SpanEnd,
			Leading: func() {
				layout.PaneToggle(layout.PaneToggleOptions{
					Collapsed: st.fixedCollapsed, Compact: layout.CompactNever,
				})
			},
		})
		layout.SplitView(layout.SplitViewOptions{
			Compact: layout.CompactNever, ContentMin: 160,
			Start: &layout.PaneOptions{
				Label: "Sections", Width: 180, Fixed: true, Collapsed: st.fixedCollapsed,
				Body: func() { layoutPane("Sections", "General", "Appearance", "Shortcuts") },
			},
			Content: func() { layoutPane("General", "The pane keeps its width behind a hairline.") },
		})
	})
}

func splitViewCompactBody(st *layoutState) {
	layoutFrame(220, func() {
		layout.TitleBar(layout.TitleBarOptions{
			Title: "Inbox", Span: layout.SpanEnd,
			Leading: func() {
				layout.PaneToggle(layout.PaneToggleOptions{
					Open: st.sheetOpen, Compact: layout.CompactAlways, Label: "Show mailboxes",
				})
			},
		})
		layout.SplitView(layout.SplitViewOptions{
			Compact: layout.CompactAlways,
			Start: &layout.PaneOptions{
				Label: "Mailboxes", Width: 240, Open: st.sheetOpen,
				Body: func() { layoutPane("Mailboxes", "Inbox", "Drafts", "Sent") },
			},
			Content: func() { layoutPane("Inbox", "The pane opens over the window from its edge.") },
		})
	})
}

func scaffoldBody(st *layoutState) {
	layoutFrame(400, func() {
		layout.Scaffold(layout.ScaffoldOptions{
			Compact: layout.CompactNever, ContentMin: 160,
			StartBar: layout.TitleBarOptions{Title: "Mail"},
			Start: &layout.PaneOptions{
				Label: "Mailboxes", Size: st.shellSidebar, Width: 170, Min: 120,
				Collapsed: st.shellSidebarCollapsed, Open: st.shellSidebarOpen,
				Body: func() { layoutPane("Mailboxes", "Inbox", "Drafts", "Sent") },
			},
			TitleBar: layout.TitleBarOptions{
				Title: "Inbox",
				Leading: func() {
					layout.PaneToggle(layout.PaneToggleOptions{
						Collapsed: st.shellSidebarCollapsed, Open: st.shellSidebarOpen,
						Compact: layout.CompactNever,
					})
				},
				Trailing: func() {
					layout.PaneToggle(layout.PaneToggleOptions{
						Collapsed: st.shellInspectorCollapsed, Open: st.shellInspectorOpen,
						Compact: layout.CompactNever, End: true,
					})
				},
			},
			Content: func() { layoutPane("Release notes", "The sidebar shares the title band with the bar.") },
			End: &layout.PaneOptions{
				Label: "Details", Size: st.shellInspector, Width: 170, Min: 120,
				Collapsed: st.shellInspectorCollapsed, Open: st.shellInspectorOpen,
				Body: func() { layoutPane("Details", "3 messages") },
			},
			StatusBar: func() {
				navigation.StatusBar(navigation.StatusBarOptions{Message: "Up to date"})
			},
		})
	})
}

func init() {
	RegisterComponent(ComponentPage{
		ID: "titlebar", Title: "TitleBar", Group: "Patterns", Order: 210,
		Description: "A draggable window title bar that keeps clear of the system window controls.",
		Examples: []ComponentExample{
			{Title: "Window bar", Description: "The bar leaves the room this window's controls take.",
				Demo: layoutDemo(titleBarWindowBody)},
			{Title: "Custom center", Demo: layoutDemo(titleBarCenterBody)},
		},
		Code: `// The window draws its own title bar:
// mygo.WindowOptions{TitleBarStyle: mygo.TitleBarHiddenInset, TitleBarHeight: 44}
layout.TitleBar(layout.TitleBarOptions{
    Title:     "Quarterly report",
    MinHeight: 44,
    Leading: func() {
        mygoui.Button(mygoui.ButtonOptions{
            Label: "Back", Icon: lucide.ChevronLeft(), IconOnly: true,
            Variant: mygoui.ButtonGhost, Size: theme.ButtonSmall,
        })
    },
    Trailing: func() { /* window-level actions */ },
})`,
		Params: []ComponentParam{
			{"Leading / Trailing", "func()", "nil", "Controls at the start and end; they keep their width and take their own presses."},
			{"Center", "func()", "nil", "Fills the room between them and aligns its own content."},
			{"Title", "string", "\"\"", "Shown when Center is nil; truncates."},
			{"Label", "string", "Title", "Accessible name of the bar."},
			{"Span", "layout.TitleBarSpan", "SpanWindow", "Which window edges the bar reaches: SpanWindow, SpanStart or SpanEnd."},
			{"MinHeight", "float32", "0", "The native band the window was created with, in window DIPs."},
			{"Borderless", "bool", "false", "Drops the hairline under the bar."},
		},
		Tokens: []string{"Background", "Foreground", "Border"},
	})

	RegisterComponent(ComponentPage{
		ID: "splitview", Title: "SplitView", Group: "Patterns", Order: 220,
		Description: "Side panes beside the content, with dividers, collapse and a compact sheet.",
		Examples: []ComponentExample{
			{Title: "Resizable panes", Description: "Enter or a double click on a divider collapses its pane.",
				Demo: layoutDemo(splitViewResizableBody)},
			{Title: "Fixed pane", Demo: layoutDemo(splitViewFixedBody)},
			{Title: "Compact", Demo: layoutDemo(splitViewCompactBody)},
		},
		Code: `width := ui.NewSignal[float32](0)
collapsed := ui.NewSignal(false)
open := ui.NewSignal(false)

layout.SplitView(layout.SplitViewOptions{
    Start: &layout.PaneOptions{
        Label: "Files", Size: width, Width: 240, Max: 400,
        Collapsed: collapsed, Open: open,
        Body: func() { /* the pane */ },
    },
    Content: func() { /* the content */ },
})

// In the title bar: flips collapsed, or open in a compact window.
layout.PaneToggle(layout.PaneToggleOptions{Collapsed: collapsed, Open: open})`,
		Params: []ComponentParam{
			{"Start / End", "*layout.PaneOptions", "nil", "Side panes in layout direction."},
			{"Content", "func()", "nil", "What the panes sit beside."},
			{"ContentMin", "float32", "240", "Width the content keeps while a divider moves."},
			{"Compact", "layout.CompactMode", "CompactAuto", "CompactAuto is compact below layout.CompactWidth; CompactNever and CompactAlways force a mode."},
			{"Pane: Label / Body", "string / func()", "\"\" / nil", "Accessible name of the pane and its divider, and its content."},
			{"Pane: Size", "*float32", "nil", "Caller-owned width; zero shows Width, nil is kept by the view."},
			{"Pane: Width / Min / Max", "float32", "256 / 160 / none", "Default width and the divider's bounds."},
			{"Pane: Fixed", "bool", "false", "Keeps Width behind a hairline, without a divider."},
			{"Pane: Collapsed / Open", "*bool", "nil", "Hides the docked pane; shows it as a sheet while compact."},
		},
		Tokens: []string{"Background", "Border", "Ring", "Popover"},
	})

	RegisterComponent(ComponentPage{
		ID: "scaffold", Title: "Scaffold", Group: "Patterns", Order: 230,
		Description: "A window shell: title bar, full-height sidebar, inspector and status strip.",
		Examples: []ComponentExample{
			{Title: "Window shell", Demo: layoutDemo(scaffoldBody)},
		},
		Code: `sidebar := ui.NewSignal[float32](0)
collapsed := ui.NewSignal(false)
open := ui.NewSignal(false)

layout.Scaffold(layout.ScaffoldOptions{
    StartBar: layout.TitleBarOptions{Title: "Mail"},
    Start: &layout.PaneOptions{
        Label: "Mailboxes", Size: sidebar,
        Collapsed: collapsed, Open: open,
        Body: func() { /* navigation */ },
    },
    TitleBar: layout.TitleBarOptions{
        Title: "Inbox", MinHeight: 44,
        Leading: func() {
            layout.PaneToggle(layout.PaneToggleOptions{Collapsed: collapsed, Open: open})
        },
    },
    Content: func() { /* the page */ },
    StatusBar: func() {
        navigation.StatusBar(navigation.StatusBarOptions{Message: "Ready"})
    },
})`,
		Params: []ComponentParam{
			{"TitleBar", "layout.TitleBarOptions", "", "The bar over the content."},
			{"Start / StartBar", "*layout.PaneOptions / layout.TitleBarOptions", "nil", "Full-height start pane and its share of the title band."},
			{"End", "*layout.PaneOptions", "nil", "Pane beside the content, under the title bar."},
			{"Content", "func()", "nil", "The window's content."},
			{"StatusBar", "func()", "nil", "Strip across the bottom."},
			{"ContentMin / Compact", "float32 / layout.CompactMode", "240 / CompactAuto", "As in SplitView."},
		},
		Tokens: []string{"Background", "Foreground", "Sidebar", "SidebarForeground", "Border"},
	})
}
