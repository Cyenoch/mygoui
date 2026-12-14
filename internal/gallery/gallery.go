package gallery

import (
	"fmt"
	"math"
	"strings"

	kit "github.com/Cyenoch/mygoui"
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
	id    string
	reset int
}

var zoomSteps = []float32{0.5, 0.67, 0.75, 0.8, 0.9, 1.0, 1.1, 1.25, 1.5, 1.75, 2.0, 2.5, 3.0}

type galleryState struct {
	window           *ui.Context
	catalog          *galleryCatalog
	appearance       *kit.Appearance
	activeSection    *ui.Signal[string]
	activePage       *ui.Signal[string]
	viewTab          *ui.Signal[int]
	previewWidth     *ui.Signal[int]
	resetNonce       *ui.Signal[int]
	fullscreenOpen   *ui.Signal[bool]
	sidebarQuery     *ui.Signal[string]
	sidebarWidth     *ui.Signal[float32]
	sidebarCollapsed *ui.Signal[bool]
	compactDrawer    *ui.Signal[bool]
	sectionOpen      map[string]*ui.Signal[bool]
	sidebarSectionEl map[string]ui.Element
	savedSectionOpen map[string]bool
	palette          *command.State
	appearanceOpen   *ui.Signal[bool]
	scrollState      *ui.ScrollState
	scrollHost       ui.Element
	activeAnchor     *ui.Signal[string]
	sectionEls       map[string]ui.Element
	targetBlock      *ui.Signal[string]
	blockEls         map[string]ui.Element
	zoom             *ui.Signal[float32]
	iconQuery        *ui.Signal[string]
	iconGroup        *ui.Signal[string]
}

func (g *galleryState) selectPage(id string) {
	p := g.catalog.find(id)
	if p == nil {
		return
	}
	g.activePage.Set(p.ID)
	g.openCategory(p.Category)
	g.activeAnchor.Set("preview")
	g.scrollState.ScrollTo(0, 0)
}

func (g *galleryState) openCategory(title string) {
	for _, cat := range g.catalog.Categories {
		if cat.Title == title {
			if sig := g.sectionOpen[cat.ID]; sig != nil {
				sig.Set(true)
			}
		}
	}
}

func (g *galleryState) openCategoryAndSelectFirst(title string) {
	g.sidebarQuery.Set("")
	g.activeSection.Set("Components")
	for _, cat := range g.catalog.Categories {
		if cat.Title != title {
			continue
		}
		if sig := g.sectionOpen[cat.ID]; sig != nil {
			sig.Set(true)
		}
		if sec, ok := g.sidebarSectionEl[cat.ID]; ok && sec.Valid() {
			sec.ScrollIntoView(ui.ScrollIntoViewOptions{Align: s.Start, NearestContainer: true})
		}
		if len(cat.Pages) > 0 {
			firstID := cat.Pages[0].ID
			if g.activePage.Peek() == firstID {
				g.activeAnchor.Set("preview")
				g.scrollState.ScrollTo(0, 0)
			} else {
				g.selectPage(firstID)
			}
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

// View renders the default Gallery application starting in Neutral theme on Tree table.
func View() {
	ViewWith(Options{})
}

// ViewWith renders the Gallery application with custom initial state options.
func ViewWith(opts Options) {
	window := ui.Current()
	catalog := buildCatalog()

	initialDark := false
	if theme := ui.Untrack(window.Theme); theme != nil && theme.Dark {
		initialDark = true
	}
	if opts.Dark != nil {
		initialDark = *opts.Dark
	}
	initialAccent := kit.Neutral
	if opts.Accent != nil {
		initialAccent = *opts.Accent
	}

	section := opts.Section
	if section == "" {
		section = "Components"
	}
	pageID := opts.Page
	if pageID == "" {
		pageID = "TreeTable"
	}
	pageID = catalog.find(pageID).ID

	sectionOpen := make(map[string]*ui.Signal[bool], len(catalog.Categories))
	savedSectionOpen := make(map[string]bool, len(catalog.Categories))
	for _, cat := range catalog.Categories {
		open := cat.Open
		for _, p := range cat.Pages {
			if p.ID == pageID {
				open = true
			}
		}
		sectionOpen[cat.ID] = ui.NewSignal(open)
		savedSectionOpen[cat.ID] = open
	}

	palette := command.NewState()
	palette.Placeholder = "Search components, blocks, or actions"
	if opts.OpenPalette {
		palette.Open = ui.NewSignal(true)
	}

	initPreviewWidth := 0
	if opts.PhonePreview {
		initPreviewWidth = 1
	}

	state := &galleryState{
		window:           window,
		catalog:          catalog,
		appearance:       kit.NewAppearance(initialDark, initialAccent),
		activeSection:    ui.NewSignal(section),
		activePage:       ui.NewSignal(pageID),
		viewTab:          ui.NewSignal(opts.Tab),
		previewWidth:     ui.NewSignal(initPreviewWidth),
		resetNonce:       ui.NewSignal(0),
		fullscreenOpen:   ui.NewSignal(false),
		sidebarQuery:     ui.NewSignal(""),
		sidebarWidth:     ui.NewSignal[float32](248),
		sidebarCollapsed: ui.NewSignal(opts.SidebarCollapsed),
		compactDrawer:    ui.NewSignal(false),
		sectionOpen:      sectionOpen,
		sidebarSectionEl: make(map[string]ui.Element, len(catalog.Categories)),
		savedSectionOpen: savedSectionOpen,
		palette:          palette,
		appearanceOpen:   ui.NewSignal(opts.OpenAppearance),
		scrollState:      ui.NewScrollState(),
		activeAnchor:     ui.NewSignal("preview"),
		sectionEls:       make(map[string]ui.Element, 6),
		targetBlock:      ui.NewSignal(""),
		blockEls:         make(map[string]ui.Element, len(catalog.Blocks)),
		zoom:             ui.NewSignal(ui.Untrack(window.Zoom)),
		iconQuery:        ui.NewSignal(""),
		iconGroup:        ui.NewSignal("All"),
	}

	winSize := window.Size()
	isCompact := func() bool { return winSize.Get().Width < 780 }
	showInspector := func() bool {
		return winSize.Get().Width >= 1180 && state.activeSection.Get() == "Components"
	}
	sidebarHidden := func() bool {
		return isCompact() || state.sidebarCollapsed.Get()
	}

	// Auto-expand collapsed categories when searching,
	// and restore user-configured section fold state when clearing the filter.
	wasFiltering := false
	ui.Watch(state.sidebarQuery.Get, func(q, _ string) {
		filtering := strings.TrimSpace(q) != ""
		if filtering {
			if !wasFiltering {
				for _, cat := range catalog.Categories {
					state.savedSectionOpen[cat.ID] = state.sectionOpen[cat.ID].Peek()
				}
				wasFiltering = true
			}
			for _, cat := range catalog.Categories {
				if len(visiblePagesInCategory(cat, q)) > 0 {
					state.sectionOpen[cat.ID].Set(true)
				}
			}
		} else if wasFiltering {
			wasFiltering = false
			for _, cat := range catalog.Categories {
				if saved, ok := state.savedSectionOpen[cat.ID]; ok {
					state.sectionOpen[cat.ID].Set(saved)
				}
			}
		}
	})
	ui.Watch(isCompact, func(compact, _ bool) {
		if !compact && state.compactDrawer.Peek() {
			state.compactDrawer.Set(false)
		}
	})
	ui.Watch(state.activePage.Get, func(id, prev string) {
		if id == prev {
			return
		}
		if p := state.catalog.find(id); p != nil {
			state.openCategory(p.Category)
		}
		state.activeAnchor.Set("preview")
		state.scrollState.ScrollTo(0, 0)
		if isCompact() && state.compactDrawer.Peek() {
			state.compactDrawer.Set(false)
		}
	})

	// Global keyboard shortcuts: Cmd+K command palette + Cmd+/-/0 zoom
	ui.Shortcut(ui.Cmd, ui.KeyK, func() {
		state.palette.Open.Set(true)
	})
	ui.Shortcut(ui.Cmd, ui.KeyEqual, func() {
		state.stepZoom(1)
	})
	ui.Shortcut(ui.Cmd, ui.KeyMinus, func() {
		state.stepZoom(-1)
	})
	ui.Shortcut(ui.Cmd, ui.Key0, func() {
		state.setZoom(1)
	})

	activePageMemo := ui.NewMemoFunc(func() []pageInstance {
		return []pageInstance{{
			id:    state.activePage.Get(),
			reset: state.resetNonce.Get(),
		}}
	}, nil)

	sectionMotion := s.Of(
		ui.Animate(&ui.Transition{Animation: kit.MotionTokens().Spring.Smooth, Opacity: true, Pose: true}),
		s.Enter(s.Opacity(0), s.Y(6)),
		s.Exit(s.Opacity(0)),
	)

	kit.KitProvider(state.appearance, func() {
		renderTopBar(state)

		// 1. Components 3-column workspace
		ui.Column().
			BaseStyle(
				s.Width(s.Fill), s.Grow(1), s.MinWidth(0), s.MinHeight(0),
				ui.Animate(&ui.Transition{Animation: kit.MotionTokens().Spring.Smooth, Opacity: true, Pose: true}),
			).
			Style(s.Dynamic(func() s.Attr {
				if state.activeSection.Get() == "Components" {
					return s.Of(s.Opacity(1), s.Y(0))
				}
				return s.Of(s.Opacity(0), s.Y(4))
			})).
			Hidden(func() bool { return state.activeSection.Get() != "Components" }).
			Children(func() {
				centerAndInspector := func() {
					ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Grow(1), s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0)).Children(func() {
						scroll := kit.ScrollArea(kit.ScrollAreaOptions{
							Label:     "Documentation stage",
							FadeEdges: true,
							State:     state.scrollState,
							Style:     []s.Attr{s.Grow(1), s.MinWidth(0), s.Height(s.Fill)},
						}, func() {
							ui.Column().BaseStyle(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center)).Children(func() {
								ui.For(activePageMemo, func(item pageInstance) string {
									return fmt.Sprintf("%s#%d", item.id, item.reset)
								}, func(item pageInstance) {
									renderDocStage(state, state.catalog.find(item.id), item.reset)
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
					renderSidebar(state, false)
				}, centerAndInspector)
			})

		// 2. Blocks showcase workspace
		ui.Show(func() bool { return state.activeSection.Get() == "Blocks" }, func() {
			ui.Column().BaseStyle(s.Width(s.Fill), s.Grow(1), s.MinWidth(0), s.MinHeight(0), sectionMotion).Children(func() {
				renderBlocksView(state)
			})
		})

		// 3. Icons browser workspace
		ui.Show(func() bool { return state.activeSection.Get() == "Icons" }, func() {
			ui.Column().BaseStyle(s.Width(s.Fill), s.Grow(1), s.MinWidth(0), s.MinHeight(0), sectionMotion).Children(func() {
				renderIconsView(state)
			})
		})

		// Compact mobile/narrow sidebar drawer (< 780px)
		ui.Show(isCompact, func() {
			kit.Drawer(state.compactDrawer, kit.ModalOptions{
				Side:  kit.DrawerLeft,
				Label: "Components navigation",
				Style: []s.Attr{s.Padding(0), s.Width(280)},
			}, func() {
				renderSidebar(state, true)
			})
		})

		renderFullscreenPreviewDialog(state)
		renderCommandPalette(state)
		kit.ToastStack(kit.ToastOptions{})
	})
}
