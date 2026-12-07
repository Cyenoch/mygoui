package gallery

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/navigation"
	"github.com/Cyenoch/mygoui/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// workspaceNavState is the caller-owned state behind the document tabs,
// navigation stack, carousel and status bar demos.
type workspaceNavState struct {
	ready bool

	docs      *ui.Signal[[]navigation.DocumentTab]
	activeDoc *ui.Signal[string]
	created   int

	manyDocs      []navigation.DocumentTab
	activeManyDoc *ui.Signal[string]

	stack *ui.Signal[[]string]

	slide, cards, pip, many *ui.Signal[int]

	message     *ui.Signal[string]
	saves       int
	branch      *ui.Signal[int]
	unreadCount *ui.Signal[int]
	syncing     *ui.Signal[bool]
	tone        *ui.Signal[navigation.StatusBarTone]
}

func workspaceNavStateOf(s *State) *workspaceNavState {
	st := StateOf[workspaceNavState](s, "workspace-nav")
	if !st.ready {
		st.ready = true
		st.docs = ui.NewSignalFunc([]navigation.DocumentTab{
			{Key: "main", Title: "main.go", Icon: lucide.FileCode(), Pinned: true, Tooltip: "internal/app/main.go"},
			{Key: "readme", Title: "README.md", Icon: lucide.FileText(), Dirty: true},
			{Key: "mod", Title: "go.mod", Icon: lucide.File()},
		}, slices.Equal)
		st.activeDoc = ui.NewSignal("main")
		for i := range 40 {
			key := strconv.Itoa(i)
			st.manyDocs = append(st.manyDocs, navigation.DocumentTab{Key: key, Title: "chapter-" + key + ".md"})
		}
		st.activeManyDoc = ui.NewSignal("0")
		st.stack = ui.NewSignalFunc([]string{"Settings"}, slices.Equal)
		st.slide = ui.NewSignal(0)
		st.cards = ui.NewSignal(0)
		st.pip = ui.NewSignal(0)
		st.many = ui.NewSignal(0)
		st.message = ui.NewSignal("Ready")
		st.branch = ui.NewSignal(0)
		st.unreadCount = ui.NewSignal(3)
		st.syncing = ui.NewSignal(false)
		st.tone = ui.NewSignal(navigation.StatusBarNeutral)
	}
	return st
}

func workspaceNavDemo(body func(st *workspaceNavState)) func(*State) {
	return func(s *State) { body(workspaceNavStateOf(s)) }
}

func init() {
	RegisterComponent(ComponentPage{
		ID: "documenttabs", Title: "DocumentTabs", Group: "Patterns", Order: 170,
		Description: "A strip of open documents that close, reorder and scroll.",
		Examples: []ComponentExample{
			{Title: "Documents", Description: "Drag a tab, or press Alt+Left and Alt+Right, to move it. Right-click for more.",
				Demo: workspaceNavDemo(documentTabsBody)},
			{Title: "Overflow", Description: "The strip fades at its edges, scrolls with the wheel and lists every tab.",
				Demo: workspaceNavDemo(documentTabsOverflowBody)},
			{Title: "Shrink to fit", Demo: workspaceNavDemo(documentTabsShrinkBody)},
		},
		Code: `var tabs []navigation.DocumentTab
var active string
var closeTab func(key string)
var moveTab func(from, to int)
var newTab func()

navigation.DocumentTabs(navigation.DocumentTabsOptions{
    Label:    "Open documents",
    Tabs:     tabs,
    Active:   active,
    OnSelect: func(key string) { active = key },
    OnClose:  closeTab,
    OnMove:   moveTab,
    OnAdd:    newTab,
    // Close others and Close to the right arrive together.
    OnCloseMany: func(keys []string) { /* drop them */ },
    Sizing:      navigation.DocumentTabsShrink,
})`,
		Params: []ComponentParam{
			{"Tabs", "[]navigation.DocumentTab", "nil", "Open documents: Key, Title, Icon, Dirty, Pinned (icon only, kept first, no close) and Tooltip. Never modified."},
			{"Active", "string", "\"\"", "Key of the selected tab; it is kept in view."},
			{"Label", "string", "\"\"", "Accessible name of the tab list."},
			{"OnSelect", "func(key string)", "nil", "A tab was chosen by click, Enter or Space."},
			{"OnClose", "func(key string)", "nil", "Adds close buttons, middle click, Cmd/Ctrl+W and Delete."},
			{"OnMove", "func(from, to int)", "nil", "Enables dragging and Alt+Left / Alt+Right; to counts after removal."},
			{"OnAdd", "func()", "nil", "Adds the trailing add button."},
			{"OnCloseMany", "func(keys []string)", "nil", "Close others and Close to the right; pinned tabs are left out. Without it, OnClose is called for each."},
			{"Sizing", "navigation.DocumentTabSizing", "DocumentTabsFixed", "DocumentTabsShrink shares the strip among the tabs before it scrolls."},
			{"WindowShortcuts", "bool", "false", "Ctrl+Tab, Ctrl+Shift+Tab and Cmd/Ctrl+W work anywhere in the window."},
		},
		Tokens: []string{"MutedBackground", "MutedForeground", "Background", "Foreground", "Input", "Accent", "Ring"},
	})

	RegisterComponent(ComponentPage{
		ID: "navigationstack", Title: "NavigationStack", Group: "Patterns", Order: 180,
		Description: "A drill-down container that slides between a stack of pages.",
		Examples: []ComponentExample{
			{Title: "Drill-down", Description: "Alt+Left, the mouse back button or the back button returns.",
				Demo: workspaceNavDemo(navigationStackBody)},
		},
		Code: `var pages []navigation.NavigationPage

navigation.NavigationStack(navigation.NavigationStackOptions{
    Label: "Settings",
    Pages: pages,
    OnPop: func() { pages = pages[:len(pages)-1] },
    Actions: func() { /* trailing header controls */ },
})`,
		Params: []ComponentParam{
			{"Pages", "[]navigation.NavigationPage", "nil", "The stack: Key, Title and Build. The last page is shown."},
			{"Label", "string", "\"\"", "Accessible name of the stack."},
			{"KeepMounted", "bool", "false", "Builds covered pages hidden, keeping their scroll and editing state."},
			{"OnPop", "func()", "nil", "Adds the back button, whose tooltip names the page behind, the mouse's back button and Alt+Left; the caller drops the last page."},
			{"Actions", "func()", "nil", "Builds controls at the trailing end of the header."},
		},
		Tokens: []string{"Foreground", "Accent", "Ring"},
	})

	RegisterComponent(ComponentPage{
		ID: "carousel", Title: "Carousel", Group: "Navigation", Order: 190,
		Description: "Slides stepped with buttons, arrow keys and a pips pager.",
		Examples: []ComponentExample{
			{Title: "Looping", Demo: workspaceNavDemo(carouselLoopBody)},
			{Title: "Several per view", Demo: workspaceNavDemo(carouselPerViewBody)},
			{Title: "Many slides", Description: "Past seven pages the pips are a window, so the position is said as well. Home and End jump.",
				Demo: workspaceNavDemo(carouselManyBody)},
			{Title: "PipsPager", Description: "The pager on its own, windowed over many pages.",
				Demo: workspaceNavDemo(pipsPagerBody)},
		},
		Code: `index := ui.NewSignal(0)
var slide func(index int)

navigation.Carousel(navigation.CarouselOptions{
    Label: "Highlights",
    Index: index,
    Count: 5,
    Loop:  true,
    Slide: slide,
})

navigation.PipsPager(navigation.PipsPagerOptions{Index: index, Count: 5})`,
		Params: []ComponentParam{
			{"Index", "*int", "nil", "First slide in view, 0-based; nil keeps it internally."},
			{"Count", "int", "0", "Number of slides."},
			{"Slide", "func(index int)", "nil", "Builds one slide; only the slides in view are built."},
			{"PerView", "int", "1", "Slides shown side by side."},
			{"Loop", "bool", "false", "Continues from the last slide to the first."},
			{"Label", "string", "\"\"", "Accessible name of the slides."},
			{"OnChange", "func(index int)", "nil", "Runs after the user steps."},
			{"MaxVisible", "int", "7", "PipsPagerOptions: pips built around the current page."},
		},
		Tokens: []string{"Foreground", "MutedForeground", "Input", "Accent", "Ring"},
	})

	RegisterComponent(ComponentPage{
		ID: "statusbar", Title: "StatusBar", Group: "Patterns", Order: 200,
		Description: "A window's bottom strip: a transient message and permanent items.",
		Examples: []ComponentExample{
			{Title: "Editor status", Demo: workspaceNavDemo(statusBarBody)},
		},
		Code: `var message string

navigation.StatusBar(navigation.StatusBarOptions{
    Label:   "Status",
    Message: message,
    Tone:    navigation.StatusBarWarning,
    Items: []navigation.StatusBarItemOptions{
        {Text: "Ln 12, Col 4", Priority: 1},
        {Separator: true},
        {Icon: lucide.GitBranch(), Text: "main", Tooltip: "Switch branch", Priority: 3,
            OnClick: func() { message = "Switched branch" }},
        {Label: "Syncing", Progress: &navigation.StatusBarProgress{Indeterminate: true}},
    },
})`,
		Params: []ComponentParam{
			{"Message", "string", "\"\"", "Transient text at the leading edge; changes are announced. It keeps a minimum width."},
			{"Label", "string", "\"\"", "Accessible name of the bar."},
			{"Tone", "navigation.StatusBarTone", "StatusBarNeutral", "StatusBarWarning or StatusBarError colours the whole bar."},
			{"Items", "[]navigation.StatusBarItemOptions", "nil", "The trailing items."},
			{"Text", "string", "\"\"", "StatusBarItemOptions: item text."},
			{"Icon", "*ui.SVG", "nil", "StatusBarItemOptions: leading icon."},
			{"Label", "string", "\"\"", "StatusBarItemOptions: names an icon alone, and the button."},
			{"Tooltip", "string", "\"\"", "StatusBarItemOptions: shown on pointer rest or focus."},
			{"Progress", "*navigation.StatusBarProgress", "nil", "StatusBarItemOptions: a track, Value 0 to 1 or Indeterminate."},
			{"Priority", "int", "0", "StatusBarItemOptions: in a narrow bar the lowest leave first."},
			{"Separator", "bool", "false", "StatusBarItemOptions: a short rule; it stays only between shown items."},
			{"OnClick", "func()", "nil", "StatusBarItemOptions: makes the item a button."},
		},
		Tokens: []string{"MutedBackground", "MutedForeground", "Foreground", "Border", "Separator", "Accent", "Ring"},
	})
}

// workspaceNavFrame is the bordered window stand-in the demos sit in.
func workspaceNavFrame(body func()) ui.Element {
	c := ui.Current()
	return ui.Column().Style(
		style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(theme.Scale(560)),
		style.Radius(func() float32 { return theme.RadiusScale().XL }),
		style.BorderWidth(theme.Hairline),
		style.BorderColor(func() style.Color { return theme.ColorsFor(c).Border }),
		style.Overflow(style.Clip),
		style.Background(func() style.Color { return theme.ColorsFor(c).Background }),
	).Children(body)
}

func documentTabsBody(st *workspaceNavState) {
	workspaceNavFrame(func() {
		ui.Column().Style(style.Width(style.Fill), style.Padding(theme.Space8)).Children(func() {
			navigation.DocumentTabs(navigation.DocumentTabsOptions{
				Label: "Open documents", TabsFunc: st.docs.Get, ActiveFunc: st.activeDoc.Get,
				OnSelect: st.activeDoc.Set,
				OnClose: func(key string) {
					docs := slices.Clone(st.docs.Peek())
					i := slices.IndexFunc(docs, func(d navigation.DocumentTab) bool { return d.Key == key })
					if i < 0 {
						return
					}
					docs = slices.Delete(docs, i, i+1)
					st.docs.Set(docs)
					if key == st.activeDoc.Peek() && len(docs) > 0 {
						st.activeDoc.Set(docs[min(i, len(docs)-1)].Key)
					}
				},
				OnCloseMany: func(keys []string) {
					docs := slices.DeleteFunc(slices.Clone(st.docs.Peek()), func(d navigation.DocumentTab) bool { return slices.Contains(keys, d.Key) })
					st.docs.Set(docs)
					if !slices.ContainsFunc(docs, func(d navigation.DocumentTab) bool { return d.Key == st.activeDoc.Peek() }) && len(docs) > 0 {
						st.activeDoc.Set(docs[0].Key)
					}
				},
				OnMove: func(from, to int) {
					docs := slices.Clone(st.docs.Peek())
					doc := docs[from]
					st.docs.Set(slices.Insert(slices.Delete(docs, from, from+1), to, doc))
				},
				OnAdd: func() {
					st.created++
					key := "untitled-" + strconv.Itoa(st.created)
					st.docs.Set(append(slices.Clone(st.docs.Peek()), navigation.DocumentTab{Key: key, Title: "Untitled " + strconv.Itoa(st.created)}))
					st.activeDoc.Set(key)
				},
			})
		})
		ui.Box().Style(style.Width(style.Fill), style.Height(theme.Scale(96)), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
			ui.Dynamic(func() {
				docs := st.docs.Get()
				active := st.activeDoc.Get()
				title := "No document open"
				if i := slices.IndexFunc(docs, func(d navigation.DocumentTab) bool { return d.Key == active }); i >= 0 {
					title = docs[i].Title
				}
				mygoui.Typography(title, mygoui.TypographyOptions{Type: theme.TypeBodySM, Muted: true})
			})
		})
	})
}

func documentTabsOverflowBody(st *workspaceNavState) {
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(theme.Scale(420)), style.Gap(theme.Space12)).Children(func() {
		navigation.DocumentTabs(navigation.DocumentTabsOptions{
			Label: "Chapters", Tabs: st.manyDocs, ActiveFunc: st.activeManyDoc.Get,
			OnSelect: st.activeManyDoc.Set,
		})
		mygoui.Button(mygoui.ButtonOptions{
			Label: "Open last chapter", Variant: mygoui.ButtonOutline, Size: theme.ButtonSmall,
			OnClick: func() { st.activeManyDoc.Set(st.manyDocs[len(st.manyDocs)-1].Key) },
		})
	})
}

func documentTabsShrinkBody(st *workspaceNavState) {
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(theme.Scale(560))).Children(func() {
		navigation.DocumentTabs(navigation.DocumentTabsOptions{
			Label: "Open pages", Tabs: st.manyDocs[:6], ActiveFunc: st.activeManyDoc.Get, Sizing: navigation.DocumentTabsShrink,
			OnSelect: st.activeManyDoc.Set,
		})
	})
}

// workspaceNavSettings maps each settings page to the pages under it.
var workspaceNavSettings = map[string][]string{
	"Settings": {"Network", "Display", "Sound"},
	"Network":  {"Wi-Fi", "Ethernet", "VPN"},
	"Display":  {"Brightness", "Night light"},
}

func navigationStackBody(st *workspaceNavState) {
	workspaceNavFrame(func() {
		navigation.NavigationStack(navigation.NavigationStackOptions{
			Label: "Settings",
			PagesFunc: func() []navigation.NavigationPage {
				stack := st.stack.Get()
				pages := make([]navigation.NavigationPage, len(stack))
				for i, title := range stack {
					pages[i] = navigation.NavigationPage{Key: title, Title: title, Build: func() {
						navigationStackPageBody(st, title)
					}}
				}
				return pages
			},
			OnPop: func() {
				st.stack.Update(func(s []string) []string { return slices.Clone(s[:len(s)-1]) })
			},
			Actions: func() {
				mygoui.Button(mygoui.ButtonOptions{
					Label: "Reset", Icon: lucide.RotateCcw(), IconOnly: true,
					Variant: mygoui.ButtonGhost, Size: theme.ButtonSmall,
					OnClick: func() {
						st.stack.Update(func(s []string) []string { return slices.Clone(s[:1]) })
					},
				})
			},
		}).Style(style.Height(theme.Scale(220)), style.PaddingX(theme.Space12))
	})
}

func navigationStackPageBody(st *workspaceNavState, title string) {
	children := workspaceNavSettings[title]
	if len(children) == 0 {
		ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
			mygoui.Typography(title+" has no further settings.", mygoui.TypographyOptions{
				Type: theme.TypeBodySM, Muted: true,
			})
		})
		return
	}
	ui.Column().Style(style.Width(style.Fill), style.Gap(theme.Space2)).Children(func() {
		for _, child := range children {
			mygoui.Button(mygoui.ButtonOptions{
				Label: child, EndIcon: lucide.ChevronRight(), Variant: mygoui.ButtonGhost,
				FullWidth: true, Align: mygoui.ButtonAlignStart,
				OnClick: func() {
					st.stack.Update(func(s []string) []string { return append(slices.Clone(s), child) })
				},
			}).Key(child)
		}
	})
}

func carouselSlideBody(i int) {
	c := ui.Current()
	ui.Box().Style(
		style.Width(style.Fill), style.Height(theme.Scale(120)),
		style.Align(style.Center), style.Justify(style.Center),
		style.Radius(func() float32 { return theme.RadiusScale().LG }),
		style.Background(func() style.Color { return theme.ColorsFor(c).MutedBackground }),
	).Children(func() {
		mygoui.Typography(fmt.Sprintf("Slide %d", i+1), mygoui.TypographyOptions{Type: theme.TypeBodySM})
	})
}

func carouselLoopBody(st *workspaceNavState) {
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(theme.Scale(420))).Children(func() {
		navigation.Carousel(navigation.CarouselOptions{
			Label: "Highlights", Index: st.slide, Count: 5, Loop: true,
			Slide: func(i int) { carouselSlideBody(i) },
		})
	})
}

func carouselManyBody(st *workspaceNavState) {
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(theme.Scale(420))).Children(func() {
		navigation.Carousel(navigation.CarouselOptions{
			Label: "Archive", Index: st.many, Count: 24,
			Slide: func(i int) { carouselSlideBody(i) },
		})
	})
}

func carouselPerViewBody(st *workspaceNavState) {
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(theme.Scale(560))).Children(func() {
		navigation.Carousel(navigation.CarouselOptions{
			Label: "Gallery", Index: st.cards, Count: 8, PerView: 3,
			Slide: func(i int) { carouselSlideBody(i) },
		})
	})
}

func pipsPagerBody(st *workspaceNavState) {
	ui.Column().Style(style.Align(style.Center), style.Gap(theme.Space12)).Children(func() {
		ui.DynamicOn(st.pip.Get, func(pip int) {
			mygoui.Typography(fmt.Sprintf("Page %d of 24", pip+1), mygoui.TypographyOptions{
				Type: theme.TypeBodySM, Muted: true,
			})
		})
		navigation.PipsPager(navigation.PipsPagerOptions{Label: "Onboarding", Index: st.pip, Count: 24})
	})
}

func statusBarBody(st *workspaceNavState) {
	branches := []string{"main", "release", "feature/tabs"}
	workspaceNavFrame(func() {
		ui.Row().Style(style.Width(style.Fill), style.Height(theme.Scale(96)), style.Align(style.Center), style.Justify(style.Center), style.Gap(theme.Space8)).Children(func() {
			mygoui.Button(mygoui.ButtonOptions{
				Label: "Save", Variant: mygoui.ButtonOutline, Size: theme.ButtonSmall,
				OnClick: func() {
					st.saves++
					st.message.Set(fmt.Sprintf("Saved %d files", st.saves))
				},
			})
			mygoui.Button(mygoui.ButtonOptions{
				Label: "Clear message", Variant: mygoui.ButtonGhost, Size: theme.ButtonSmall,
				OnClick: func() { st.message.Set("") },
			})
			mygoui.Button(mygoui.ButtonOptions{
				Label: "Sync", Variant: mygoui.ButtonGhost, Size: theme.ButtonSmall,
				OnClick: func() { st.syncing.Update(func(v bool) bool { return !v }) },
			})
			mygoui.Button(mygoui.ButtonOptions{
				Label: "Tone", Variant: mygoui.ButtonGhost, Size: theme.ButtonSmall,
				OnClick: func() {
					st.tone.Update(func(t navigation.StatusBarTone) navigation.StatusBarTone { return (t + 1) % 3 })
				},
			})
		})
		itemsFunc := func() []navigation.StatusBarItemOptions {
			branch := st.branch.Get()
			unread := st.unreadCount.Get()
			syncing := st.syncing.Get()
			items := []navigation.StatusBarItemOptions{
				{Text: "Ln 12, Col 4", Priority: 1},
				{Text: "UTF-8", Priority: 1},
				{Separator: true},
				{
					Icon: lucide.GitBranch(), Text: branches[branch], Tooltip: "Switch branch", Priority: 3,
					OnClick: func() {
						next := (st.branch.Peek() + 1) % len(branches)
						st.branch.Set(next)
						st.message.Set("Switched to " + branches[next])
					},
				},
				{
					Icon: lucide.Bell(), Text: strconv.Itoa(unread), Label: "Notifications", Priority: 2,
					Tooltip: "Mark notifications read",
					OnClick: func() {
						st.unreadCount.Set(0)
						st.message.Set("Notifications cleared")
					},
				},
			}
			if syncing {
				items = append(items, navigation.StatusBarItemOptions{
					Label: "Syncing", Progress: &navigation.StatusBarProgress{Indeterminate: true}, Priority: 4,
				})
			}
			return items
		}
		ui.DynamicOn(st.tone.Get, func(tone navigation.StatusBarTone) {
			navigation.StatusBar(navigation.StatusBarOptions{
				Label: "Status", MessageFunc: st.message.Get, Tone: tone, ItemsFunc: itemsFunc,
			})
		})
	})
}
