package gallery

import (
	"math"
	"strings"
	"time"

	"github.com/Cyenoch/mygostack/db"
	kit "github.com/Cyenoch/mygoui/uiarc"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/command"
)

// Options configures initial Gallery view state (primarily for visual inspection and tests).
type Options struct {
	Dark             *bool
	Accent           *kit.Accent
	Section          string
	Page             string
	Tab              int
	PhonePreview     bool
	OpenAppearance   bool
	OpenPalette      bool
	SidebarCollapsed bool
}

type pageInstance struct {
	section string
	page    *docPage
	reset   int
}

var zoomSteps = []float32{0.5, 0.67, 0.75, 0.8, 0.9, 1.0, 1.1, 1.25, 1.5, 1.75, 2.0, 2.5, 3.0}

type galleryState struct {
	window           *ui.Context
	stack            *stackServices
	catalog          *galleryCatalog
	appearance       *kit.Appearance
	appearancePref   *ui.Signal[galleryAppearancePrefs]
	appearanceStatus ui.Reader[db.Status]
	activeSection    *ui.Signal[string]
	activeHeadless   *ui.Signal[string]
	activePage       *ui.Signal[string]
	activeBlock      *ui.Signal[string]
	activeScreen     *ui.Signal[string]
	viewTab          *ui.Signal[int]
	previewWidth     *ui.Signal[int]
	resetNonce       *ui.Signal[int]
	fullscreenOpen   *ui.Signal[bool]
	headlessQuery    *ui.Signal[string]
	sidebarQuery     *ui.Signal[string]
	blockQuery       *ui.Signal[string]
	screenQuery      *ui.Signal[string]
	sidebarWidth     *ui.Signal[float32]
	sidebarCollapsed *ui.Signal[bool]
	compactDrawer    *ui.Signal[bool]
	sectionOpen      map[*categorySpec]*ui.Signal[bool]
	sidebarSectionEl map[*categorySpec]ui.Element
	savedSectionOpen map[*categorySpec]bool
	palette          *command.State
	appearanceOpen   *ui.Signal[bool]
	scrollState      *ui.ScrollState
	scrollHost       ui.Element
	activeAnchor     *ui.Signal[string]
	sectionEls       map[string]ui.Element
	zoom             *ui.Signal[float32]
	iconCatalog      *ui.Signal[*iconIndex]
	iconStore        *ui.Signal[iconStore]
	iconScope        *ui.Signal[string]
	iconQuery        *ui.Signal[string]
	iconGroup        *ui.Signal[string]
	iconID           *ui.Signal[string]
	history          *browserHistory
}

func (g *galleryState) home() {
	g.viewTab.Set(0)
	g.navigateTo("Headless", headlessHome)
}

func (g *galleryState) currentDoc() *docPage {
	switch g.activeSection.Get() {
	case "Headless":
		return g.catalog.HeadlessByID[g.activeHeadless.Get()]
	case "Components":
		return g.catalog.ByID[g.activePage.Get()]
	case "Blocks":
		return g.catalog.findBlock(g.activeBlock.Get())
	case "Screens":
		return g.catalog.findScreen(g.activeScreen.Get())
	}
	return nil
}

func (g *galleryState) navigateTo(section, id string) {
	switch section {
	case "Icons":
		g.activeSection.Set("Icons")
		return
	case "Blocks":
		g.blockQuery.Set("")
		if g.catalog.BlocksByID[id] == nil {
			id = ""
		}
		g.activeBlock.Set(id)
	case "Screens":
		g.screenQuery.Set("")
		if g.catalog.ScreensByID[id] == nil {
			id = ""
		}
		g.activeScreen.Set(id)
	case "Components", "UIArc":
		section = "Components"
		g.sidebarQuery.Set("")
		g.activePage.Set(g.catalog.find(id).ID)
	default:
		if section != "Headless" || g.catalog.HeadlessByID[id] == nil {
			id = headlessHome
		}
		section = "Headless"
		g.headlessQuery.Set("")
		g.activeHeadless.Set(id)
	}
	g.activeSection.Set(section)
	// Re-selecting the current page also reveals it in a folded directory.
	if page := ui.Untrack(g.currentDoc); page != nil {
		for _, cat := range g.categories(section) {
			if cat.Title == page.Category {
				g.sectionOpen[cat].Set(true)
				g.savedSectionOpen[cat] = true
				break
			}
		}
	}
	g.activeAnchor.Set("preview")
	g.scrollState.ScrollTo(0, 0)
}

func (g *galleryState) categories(section string) []*categorySpec {
	switch section {
	case "Headless":
		return g.catalog.HeadlessCategories
	case "Blocks":
		return g.catalog.BlockCategories
	case "Screens":
		return g.catalog.ScreenCategories
	default:
		return g.catalog.Categories
	}
}

func (g *galleryState) openCategoryAndSelectFirst(section, title string) {
	cats := g.categories(section)
	for _, cat := range cats {
		if cat.Title != title {
			continue
		}
		g.sectionOpen[cat].Set(true)
		if len(cat.Pages) > 0 {
			g.navigateTo(section, cat.Pages[0].ID)
		}
		if sec := g.sidebarSectionEl[cat]; sec.Valid() {
			sec.ScrollIntoView(ui.ScrollIntoViewOptions{Align: s.Start, NearestContainer: true})
		}
		return
	}
}

func (g *galleryState) setZoom(z float32) {
	clamped := max(float32(0.5), min(float32(3.0), z))
	g.window.SetZoom(clamped)
	g.zoom.Set(g.window.Zoom())
}

func (g *galleryState) stepZoom(delta int) {
	cur := g.window.Zoom()
	bestIdx := 5
	bestDist := float64(999)
	for i, step := range zoomSteps {
		if d := math.Abs(float64(step - cur)); d < bestDist {
			bestDist = d
			bestIdx = i
		}
	}
	nextIdx := max(0, min(len(zoomSteps)-1, bestIdx+delta))
	g.setZoom(zoomSteps[nextIdx])
}

func (g *galleryState) zoomPct() int {
	return int(math.Round(float64(g.zoom.Get() * 100)))
}

// View renders the default Gallery application starting in Neutral theme on Headless Button.
func View() {
	viewWithOptions(Options{}, tabHistory(), stackServicesOptions{})
}

// ViewWith renders the Gallery application with custom initial state options.
func ViewWith(opts Options) { viewWithOptions(opts, nil, stackServicesOptions{memoryPrefs: true}) }

func viewWith(opts Options, history *browserHistory) {
	viewWithOptions(opts, history, stackServicesOptions{memoryPrefs: true})
}

const appearancePrefsKey = "appearance"

type galleryAppearancePrefs struct {
	Theme  string `json:"theme"`
	Accent string `json:"accent"`
}

func (p galleryAppearancePrefs) equal(other galleryAppearancePrefs) bool {
	return p == other
}

func themePrefName(dark bool) string {
	if dark {
		return "dark"
	}
	return "light"
}

func parseThemePref(v string) (dark, ok bool) {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "dark":
		return true, true
	case "light":
		return false, true
	default:
		return false, false
	}
}

func parseAccentPref(v string) (kit.Accent, bool) {
	trimmed := strings.TrimSpace(v)
	for accent := kit.Neutral; accent <= kit.Rose; accent++ {
		if strings.EqualFold(trimmed, accent.String()) {
			return accent, true
		}
	}
	return kit.Neutral, false
}

func bindAppearancePrefs(window *ui.Context, store *db.Store, opts Options) (*kit.Appearance, *ui.Signal[galleryAppearancePrefs], ui.Reader[db.Status]) {
	systemDark := false
	if theme := ui.Untrack(window.Theme); theme != nil && theme.Dark {
		systemDark = true
	}
	fallback := galleryAppearancePrefs{
		Theme:  themePrefName(systemDark),
		Accent: kit.Neutral.String(),
	}
	pref := db.Equal(galleryAppearancePrefs.equal).Persist(
		store,
		appearancePrefsKey,
		fallback,
		db.Debounce(200*time.Millisecond),
	)
	status := db.UseStatus(store, appearancePrefsKey)

	loaded := pref.Peek()
	initialDark := systemDark
	if d, ok := parseThemePref(loaded.Theme); ok {
		initialDark = d
	}
	if opts.Dark != nil {
		initialDark = *opts.Dark
	}
	initialAccent := kit.Neutral
	if a, ok := parseAccentPref(loaded.Accent); ok {
		initialAccent = a
	}
	if opts.Accent != nil {
		initialAccent = *opts.Accent
	}
	appearance := kit.NewAppearance(initialDark, initialAccent)

	var pendingDark *bool
	var pendingAccent *kit.Accent
	var hydrating bool

	applyPending := func() {
		if pendingDark == nil && pendingAccent == nil {
			return
		}
		cur := pref.Peek()
		changed := false
		if pendingDark != nil {
			want := themePrefName(*pendingDark)
			if curDark, ok := parseThemePref(cur.Theme); !ok || curDark != *pendingDark {
				cur.Theme = want
				changed = true
			}
			pendingDark = nil
		}
		if pendingAccent != nil {
			want := pendingAccent.String()
			if curAccent, ok := parseAccentPref(cur.Accent); !ok || curAccent != *pendingAccent {
				cur.Accent = want
				changed = true
			}
			pendingAccent = nil
		}
		if changed {
			pref.Set(cur)
		}
	}

	firstPref := true
	ui.Watch(pref.Get, func(p, _ galleryAppearancePrefs) {
		if firstPref {
			firstPref = false
			return
		}
		hydrating = true
		defer func() { hydrating = false }()
		if opts.Dark == nil && pendingDark == nil {
			if d, ok := parseThemePref(p.Theme); ok && appearance.Dark.Peek() != d {
				appearance.Dark.Set(d)
			}
		}
		if opts.Accent == nil && pendingAccent == nil {
			if a, ok := parseAccentPref(p.Accent); ok && appearance.Accent.Peek() != a {
				appearance.Accent.Set(a)
			}
		}
	})

	firstStatus := true
	ui.Watch(status.Get, func(st, _ db.Status) {
		if firstStatus {
			firstStatus = false
			if st.State == db.Loading {
				return
			}
		}
		if st.State != db.Loading {
			applyPending()
		}
	})

	firstDark := true
	ui.Watch(appearance.Dark.Get, func(dark, _ bool) {
		if firstDark {
			firstDark = false
			return
		}
		if hydrating {
			return
		}
		if status.Peek().State == db.Loading {
			v := dark
			pendingDark = &v
			return
		}
		cur := pref.Peek()
		if curDark, ok := parseThemePref(cur.Theme); ok && curDark == dark {
			return
		}
		cur.Theme = themePrefName(dark)
		pref.Set(cur)
	})

	firstAccent := true
	ui.Watch(appearance.Accent.Get, func(accent, _ kit.Accent) {
		if firstAccent {
			firstAccent = false
			return
		}
		if hydrating {
			return
		}
		if status.Peek().State == db.Loading {
			v := accent
			pendingAccent = &v
			return
		}
		cur := pref.Peek()
		if curAccent, ok := parseAccentPref(cur.Accent); ok && curAccent == accent {
			return
		}
		cur.Accent = accent.String()
		pref.Set(cur)
	})

	ui.OnCleanup(applyPending)

	return appearance, pref, status
}

func viewWithOptions(opts Options, history *browserHistory, stackOpts stackServicesOptions) *galleryState {
	window := ui.Current()
	stack := newStackServices(stackOpts)
	stack.attachWindow(window)
	catalog := buildCatalog()
	r := route{section: opts.Section, id: opts.Page}
	if history != nil {
		r = history.current(catalog)
	} else if r.section == "Icons" {
		r = catalog.parseHash(r.hash())
	}
	if r.section == "" {
		r.section, _ = catalog.findAny(r.id)
	}

	iconID := ""
	headlessID, pageID := headlessHome, "TreeTable"
	blockID, screenID := "", ""
	switch r.section {
	case "Icons":
		iconID = r.id
	case "Blocks":
		if catalog.BlocksByID[r.id] != nil {
			blockID = r.id
		}
	case "Screens":
		if catalog.ScreensByID[r.id] != nil {
			screenID = r.id
		}
	case "Components", "UIArc":
		r.section = "Components"
		pageID = catalog.find(r.id).ID
	case "Headless":
		if catalog.HeadlessByID[r.id] != nil {
			headlessID = r.id
		}
	default:
		r.section = "Headless"
	}
	appearance, appearancePref, appearanceStatus := bindAppearancePrefs(window, stack.prefs, opts)

	totalCats := len(catalog.HeadlessCategories) + len(catalog.Categories) + len(catalog.BlockCategories) + len(catalog.ScreenCategories)
	palette := command.NewState()
	palette.Placeholder = "Search docs and actions"
	if opts.OpenPalette {
		palette.Open = ui.NewSignal(true)
	}

	initPreviewWidth := 0
	if opts.PhonePreview {
		initPreviewWidth = 1
	}

	state := &galleryState{
		window:           window,
		stack:            stack,
		catalog:          catalog,
		appearance:       appearance,
		appearancePref:   appearancePref,
		appearanceStatus: appearanceStatus,
		activeSection:    ui.NewSignal(r.section),
		activeHeadless:   ui.NewSignal(headlessID),
		activePage:       ui.NewSignal(pageID),
		activeBlock:      ui.NewSignal(blockID),
		activeScreen:     ui.NewSignal(screenID),
		viewTab:          ui.NewSignal(opts.Tab),
		previewWidth:     ui.NewSignal(initPreviewWidth),
		resetNonce:       ui.NewSignal(0),
		fullscreenOpen:   ui.NewSignal(false),
		headlessQuery:    ui.NewSignal(""),
		sidebarQuery:     ui.NewSignal(""),
		blockQuery:       ui.NewSignal(""),
		screenQuery:      ui.NewSignal(""),
		sidebarWidth:     ui.NewSignal[float32](248),
		sidebarCollapsed: ui.NewSignal(opts.SidebarCollapsed),
		compactDrawer:    ui.NewSignal(false),
		sectionOpen:      make(map[*categorySpec]*ui.Signal[bool], totalCats),
		sidebarSectionEl: make(map[*categorySpec]ui.Element, totalCats),
		savedSectionOpen: make(map[*categorySpec]bool, totalCats),
		palette:          palette,
		appearanceOpen:   ui.NewSignal(opts.OpenAppearance),
		scrollState:      ui.NewScrollState(),
		activeAnchor:     ui.NewSignal("preview"),
		sectionEls:       make(map[string]ui.Element, 6),
		zoom:             ui.NewSignal(ui.Untrack(window.Zoom)),
		iconScope:        ui.NewSignal(r.scope),
		iconQuery:        ui.NewSignal(r.query),
		iconGroup:        ui.NewSignal(r.cats),
		iconID:           ui.NewSignal(iconID),
		history:          history,
	}

	state.initIconStore()
	if history != nil {
		history.bind(state)
	}
	ui.Watch(state.route, func(r, prev route) {
		if prev.section != "" && !(prev.section == "Icons" && r.section == "Icons") {
			state.fullscreenOpen.Set(false)
			state.palette.Open.Set(false)
			state.compactDrawer.Set(false)
			state.appearanceOpen.Set(false)
			state.scrollState.ScrollTo(0, 0)
			state.activeAnchor.Set("preview")
		}
	})
	winSize := window.Size()
	isCompact := func() bool { return winSize.Get().Width < 780 }
	isDocWorkspace := func() bool { return state.activeSection.Get() != "Icons" }
	showInspector := func() bool {
		if winSize.Get().Width < 1180 {
			return false
		}
		return state.currentDoc() != nil
	}
	sidebarHidden := func() bool {
		return isCompact() || state.sidebarCollapsed.Get()
	}

	// Auto-expand collapsed categories when searching,
	// and restore user-configured section fold state when clearing the filter.
	watchCategoryFilter := func(cats []*categorySpec, query *ui.Signal[string], selected *docPage) {
		for _, cat := range cats {
			state.sectionOpen[cat] = ui.NewSignal(cat.Open || selected != nil && cat.Title == selected.Category)
		}
		wasFiltering := false
		ui.Watch(query.Get, func(q, _ string) {
			filtering := strings.TrimSpace(q) != ""
			if filtering {
				if !wasFiltering {
					for _, cat := range cats {
						state.savedSectionOpen[cat] = state.sectionOpen[cat].Peek()
					}
					wasFiltering = true
				}
				for _, cat := range cats {
					if len(visiblePagesInCategory(cat, q)) > 0 {
						state.sectionOpen[cat].Set(true)
					}
				}
			} else if wasFiltering {
				wasFiltering = false
				for _, cat := range cats {
					if saved, ok := state.savedSectionOpen[cat]; ok {
						state.sectionOpen[cat].Set(saved)
					}
				}
			}
		})
	}
	watchCategoryFilter(catalog.HeadlessCategories, state.headlessQuery, catalog.HeadlessByID[headlessID])
	watchCategoryFilter(catalog.Categories, state.sidebarQuery, catalog.ByID[pageID])
	watchCategoryFilter(catalog.BlockCategories, state.blockQuery, catalog.BlocksByID[blockID])
	watchCategoryFilter(catalog.ScreenCategories, state.screenQuery, catalog.ScreensByID[screenID])
	ui.Watch(phone, func(small, _ bool) {
		if small {
			state.previewWidth.Set(0)
		}
	})
	ui.Watch(isCompact, func(compact, _ bool) {
		if !compact && state.compactDrawer.Peek() {
			state.compactDrawer.Set(false)
		}
	})
	mountGalleryActions(state, ui.NewMemo(isDocWorkspace))

	sectionMotion := s.Of(
		ui.Animate(&ui.Transition{
			Animation:    kit.MotionTokens().Spring.Responsive,
			Opacity:      true,
			Pose:         true,
			ExitDuration: kit.MotionTokens().Duration.Instant,
			ExitEase:     kit.MotionTokens().Ease.Exit,
		}),
		s.Enter(s.Opacity(0), s.Y(6)),
		s.Exit(s.Opacity(0)),
	)

	kit.KitProvider(state.appearance, func() {
		renderTopBar(state)

		// 1. Unified 3-column documentation workspace
		ui.Column().
			BaseStyle(
				s.Width(s.Fill), s.Grow(1), s.MinWidth(0), s.MinHeight(0),
				ui.Animate(&ui.Transition{Animation: kit.MotionTokens().Spring.Responsive, Opacity: true, Pose: true}),
			).
			Style(s.Dynamic(func() s.Attr {
				if isDocWorkspace() {
					return s.Of(s.Opacity(1), s.Y(0))
				}
				return s.Of(s.Opacity(0), s.Y(4))
			})).
			Hidden(func() bool { return !isDocWorkspace() }).
			Children(func() {
				centerAndInspector := func() {
					ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Grow(1), s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0)).Children(func() {
						scroll := kit.ScrollArea(kit.ScrollAreaOptions{
							Label:     "Documentation stage",
							FadeEdges: true,
							FadeColor: s.Palette.Background,
							State:     state.scrollState,
							Style:     []s.Attr{s.Grow(1), s.MinWidth(0), s.Height(s.Fill)},
						}, func() {
							ui.Column().BaseStyle(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center)).Children(func() {
								stage := ui.NewMemoFunc(func() []pageInstance {
									section := state.activeSection.Get()
									if section == "Icons" {
										return nil
									}
									return []pageInstance{{section: section, page: state.currentDoc(), reset: state.resetNonce.Get()}}
								}, nil)
								ui.For(stage, func(item pageInstance) pageInstance { return item }, func(item pageInstance) {
									clear(state.sectionEls)
									switch {
									case item.page != nil:
										renderDocStage(state, item.section, item.page, item.reset)
									case item.section == "Blocks":
										renderBlocksOverview(state)
									case item.section == "Screens":
										renderScreensOverview(state)
									}
								})
							})
						})
						state.scrollHost = scroll

						ui.Show(showInspector, func() {
							renderInspector(state)
						})
					})
				}

				kit.SplitPane(state.sidebarWidth, kit.SplitOptions{
					Limits:    ui.SplitLimits{FirstMin: 210, FirstMax: 320, SecondMin: 400},
					Collapsed: sidebarHidden,
					Style:     []s.Attr{s.Grow(1), s.MinHeight(0)},
				}, func() {
					ui.Show(func() bool { return !isCompact() }, func() { renderSidebar(state, false) })
				}, centerAndInspector)
			})

		// 2. Icons browser workspace
		ui.Show(func() bool { return state.activeSection.Get() == "Icons" }, func() {
			ui.Column().BaseStyle(s.Width(s.Fill), s.Grow(1), s.MinWidth(0), s.MinHeight(0), sectionMotion).Children(func() {
				renderIconsView(state)
			})
		})

		// Compact mobile/narrow sidebar drawer (< 780px)
		ui.Show(isCompact, func() {
			kit.Drawer(state.compactDrawer, kit.ModalOptions{
				Side:  kit.DrawerLeft,
				Label: "Directory navigation",
				Style: []s.Attr{s.Padding(0), s.Width(280), s.Overflow(s.Clip)},
			}, func() {
				ui.Show(stackedTabs, func() { renderMobileTabs(state) })
				renderSidebar(state, true)
			})
		})

		renderFullscreenPreviewDialog(state)
		kit.ActionPalette(state.palette, stack.actions, kit.ActionPaletteOptions{Toggle: paletteAction})
		kit.ToastStack(kit.ToastOptions{})
	})
	return state
}
