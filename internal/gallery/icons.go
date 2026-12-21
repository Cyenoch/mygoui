package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygostack/selection"
	"github.com/Cyenoch/mygoui/internal/gallery/iconmatch"
	"github.com/Cyenoch/mygoui/internal/iconcatalog"
	kit "github.com/Cyenoch/mygoui/uiarc"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type iconPanel uint8

const (
	browseIcons iconPanel = iota
	drawIcons
	adjustIcons
	selectIcons
)

type iconStudio struct {
	*iconIndex
	iconStore
	state              *galleryState
	window             *ui.Context
	tokens             func() kit.Tokens
	results            *ui.Memo[iconResults]
	scope              *ui.Signal[string]
	panel              *ui.Signal[iconPanel]
	sel                *selection.Model[string]
	size, zoom         *ui.Signal[float64]
	stroke, background *ui.Signal[string]
	color              *ui.Signal[s.Color]
	angle, x, y        *ui.Signal[int]
	dynamic            map[string]iconPreview
	deferCell          func(string, func())
	cache              map[string]*ui.SVG
	grid               ui.Element
	firstVisible       func() string
	anchor             string
	board              *iconmatch.Board
	edits              *ui.Signal[int]
	shapes             *ui.Signal[shapeState]
	startShapes        func()
	pauseShapes        func()
}

// A collection keeps its panel and drawing across index revisions.
type iconGridSession struct {
	panel *ui.Signal[iconPanel]
	board iconmatch.Board
}

func newIconGridSession() *iconGridSession {
	return &iconGridSession{panel: ui.NewSignal(browseIcons)}
}

func renderIconGrid(g *galleryState, c *iconIndex, store iconStore, semantic *ui.Signal[*semanticIndex]) {
	newIconGridSession().render(g, c, store, semantic)
}

func (session *iconGridSession) render(g *galleryState, c *iconIndex, store iconStore, semantic *ui.Signal[*semanticIndex]) {
	w := ui.Current()
	width := "2"
	if c.pack != nil {
		width = ""
	}
	v := &iconStudio{
		iconIndex: c, iconStore: store, state: g, window: w, tokens: kit.CurrentTokens(),
		scope: ui.NewSignal("All"),
		panel: session.panel, board: &session.board,
		sel: selection.New[string](selection.Options{
			Mode:        selection.Multiple,
			Prune:       selection.PruneMissing,
			FocusRepair: selection.RepairClear,
		}),
		size: ui.NewSignal(26.0), zoom: ui.NewSignal(112.0),
		stroke: ui.NewSignal(width), color: ui.NewSignal(s.Color{}),
		angle: ui.NewSignal(0), x: ui.NewSignal(1), y: ui.NewSignal(1),
		background: ui.NewSignal("Checkerboard"), cache: make(map[string]*ui.SVG),
		edits: ui.NewSignal(0),
	}
	if c.pack != nil {
		v.dynamic = map[string]iconPreview{}
		v.deferCell = v.cellQueue()
	}
	dense := ui.NewMemoFunc(func() []string { return semantic.Get().keys(strings.TrimSpace(g.iconQuery.Get()), c.prefix) }, slices.Equal)
	v.results = ui.NewMemoFunc(func() iconResults {
		var scope []string
		switch v.scope.Get() {
		case "Recent":
			scope = localIDs(v.recent.Get(), c.prefix)
		case "Favorites":
			scope = localIDs(v.favorites.Get(), c.prefix)
		case "Legacy":
			scope = c.legacy
		}
		return c.hybrid(g.iconQuery.Get(), g.iconGroup.Get(), scope, dense.Get())
	}, nil)
	v.setupShapes()
	phone := func() bool { return w.Size().Get().Width < 600 }
	wide := func() bool { return w.Size().Get().Width >= 1100 }
	ui.WatchFunc(func() []string { return v.results.Get().ids }, func(ids, _ []string) {
		v.sel.Reset(ids)
	}, slices.Equal)
	filters, bag := ui.NewSignal(false), ui.NewSignal(false)
	ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
		ui.Show(func() bool { return !phone() }, func() { v.sidebar(nil) })
		ui.Column().BaseStyle(s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Padding(12), s.Gap(10)).Children(func() {
			ui.DynamicOn(phone, func(small bool) {
				if small {
					collectionButton(g)
				}
				v.toolbar(small, filters, bag)
			})
			ui.Show(v.adjusting, func() {
				if v.pack == nil {
					v.appearance("")
					return
				}
				ui.DynamicOn(func() string {
					if id := g.iconID.Get(); id != "" {
						return id
					}
					if ids := v.results.Get().ids; len(ids) > 0 {
						return ids[0]
					}
					return ""
				}, v.appearance)
			})
			ui.Show(v.sketching, v.drawPanel)
			ui.Show(v.selecting, func() {
				kit.Button(func() string { return fmt.Sprintf("Add %d to Bag", v.sel.Count()) }, kit.ButtonOptions{}).Style(s.Height(44)).OnClick(func() {
					var selected []string
					for _, id := range v.sel.SelectedInOrder() {
						selected = append(selected, v.prefix+":"+id)
					}
					v.bag.Set(appendIDs(v.bag.Get(), selected...))
					v.setPanel(browseIcons)
				})
			})
			ui.Show(func() bool { return len(v.results.Get().ids) == 0 }, func() {
				kit.EmptyState("No matching icons", kit.NoticeOptions{Override: kit.Override{Trailing: func() {
					kit.Button("Clear filters", kit.ButtonOptions{}).OnClick(func() { g.iconGroup.Set(""); g.iconQuery.Set(""); v.scope.Set("All") })
				}}})
			}, v.browser)
		})
		ui.Show(func() bool { return wide() && g.iconID.Get() != "" }, func() {
			ui.DynamicOn(g.iconID.Get, func(id string) { v.inspector(id, true) })
		})
	})
	ui.Watch(g.iconID.Get, func(id, prev string) {
		if id != "" && v.state.iconScope.Peek() == c.routeScope() {
			filters.Set(false)
			v.sel.Focus(id)
			v.remember(id)
		} else if prev != "" && v.grid.Valid() {
			v.grid.Focus()
		}
	})
	ui.Show(phone, func() {
		kit.Drawer(filters, kit.ModalOptions{Label: "Icon filters", Side: kit.DrawerLeft, Style: []s.Attr{s.Width(272), s.Padding(0), s.Overflow(s.Clip)}}, func() { v.sidebar(filters) })
	})
	ui.Show(func() bool { return !wide() }, func() {
		ui.DynamicOn(phone, func(small bool) {
			ui.DynamicOn(g.iconID.Get, func(id string) {
				if id == "" {
					return
				}
				open := ui.NewSignal(true)
				ui.Watch(open.Get, func(on, _ bool) {
					if !on && g.iconID.Peek() == id {
						g.iconID.Set("")
					}
				})
				opts := kit.ModalOptions{Label: "Icon details", Style: []s.Attr{s.Padding(0), s.Overflow(s.Clip), s.Width(348)}}
				content := func() { v.inspector(id, false) }
				if small {
					opts.Style = []s.Attr{s.Padding(0), s.Width(s.Fill), s.Height(func() float32 { return w.Size().Get().Height * .9 }), s.Overflow(s.Clip)}
					kit.Sheet(open, opts, content)
				} else {
					kit.Drawer(open, opts, content)
				}
			})
		})
	})
	v.bagDrawer(bag)
	ui.Shortcut(0, ui.KeyEscape, func() {
		switch {
		case bag.Peek():
			bag.Set(false)
		case filters.Peek():
			filters.Set(false)
		case v.adjusting():
			v.setPanel(browseIcons)
		case g.iconID.Peek() != "":
			g.iconID.Set("")
		default:
			v.setPanel(browseIcons)
		}
	})
}

func (v *iconStudio) keepPosition() {
	v.anchor, _ = v.sel.Focused()
	if v.anchor == "" && v.grid.Valid() {
		v.anchor = v.firstVisible()
	}
}

func (v *iconStudio) adjusting() bool { return v.panel.Get() == adjustIcons }
func (v *iconStudio) selecting() bool { return v.panel.Get() == selectIcons }
func (v *iconStudio) sketching() bool { return v.panel.Get() == drawIcons }

func (v *iconStudio) setPanel(next iconPanel) {
	if next == selectIcons || v.selecting() {
		v.keepPosition()
		v.sel.Clear()
	}
	if next == selectIcons {
		v.state.iconID.Set("")
	}
	v.panel.Set(next)
}

func (v *iconStudio) togglePanel(panel iconPanel) func() {
	return func() {
		if v.panel.Peek() == panel {
			v.setPanel(browseIcons)
		} else {
			v.setPanel(panel)
		}
	}
}

func (v *iconStudio) copy(label, src, id string) {
	if id != "" {
		v.remember(id)
	}
	v.window.WriteClipboardThen(src, func(err error) {
		if err != nil {
			v.window.AddToast(ui.Toast{Title: "Couldn’t copy " + label, Description: err.Error(), Type: "error"})
			return
		}
		v.window.AddToast(ui.Toast{Title: "Copied " + label, Type: "success"})
	})
}

func (v *iconStudio) copyGo(ic iconcatalog.Item) {
	if v.pack != nil {
		p := v.previewFor(ic.ID)
		if p.err != nil {
			v.copy("ID", ic.ID, ic.ID)
			return
		}
		v.copy("MyGo", v.source(ic, "MyGo"), ic.ID)
		return
	}
	v.copy(expression(ic), expression(ic), ic.ID)
}

func (v *iconStudio) tool(label string, icon *ui.SVG, active func() bool, click func()) ui.Element {
	btn := ui.ButtonBase().Role(ui.RoleButton).Label(label).BaseStyle(s.Size(36), s.NoShrink(true), s.Radius(9), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer), s.TextColor(s.Palette.Text), s.Hover(s.Background(s.Palette.SurfaceHover))).Style(s.When(func() bool { return v.window.Size().Get().Width < 600 }, s.Size(44))).OnClick(click)
	if active != nil {
		btn.Style(s.When(active, s.Background(s.Palette.Text), s.TextColor(s.Palette.Background), s.Hover(s.Background(s.Palette.Text))))
	}
	btn.Children(func() { ui.Icon(icon).BaseStyle(s.Size(18)).AccessHidden(true) })
	kit.Tooltip(btn, label, kit.Override{})
	return btn
}

func (v *iconStudio) toolbar(small bool, filters, bag *ui.Signal[bool]) {
	ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Width(s.Fill), s.Gap(8), s.Wrap(small), s.NoShrink(true)).Children(func() {
		attrs := []s.Attr{s.Height(44), s.Grow(1), s.Basis(0), s.MinWidth(72)}
		bagButton := func() {
			kit.Button(func() string { return fmt.Sprintf("Bag %d", len(v.bag.Get())) }, kit.ButtonOptions{Variant: kit.Secondary}).Style(s.Padding(0, 8), s.Height(44)).Label("Icon Bag").OnClick(func() { bag.Set(true) })
		}
		search := kit.SearchInput(v.state.iconQuery, kit.InputOptions{Label: "Search " + v.title() + " icons", Placeholder: "Search " + v.title() + "   /", Style: attrs}).MaxLength(maxQueryRunes)
		help := ui.NewSignal(false)
		hint := v.tool("Search syntax", lucide.CircleQuestionMark(), help.Get, func() { help.Set(!help.Peek()) })
		kit.Popover(hint, help, kit.PopoverOptions{Placement: ui.Placement{Side: ui.SideBottom, Align: s.End}}, func() {
			for _, line := range []string{"arrow up    AND", "arrow | chevron    OR", "'home    Contains", "^arrow    Starts with", "up$    Ends with", "^mail$    Exact", "!off    Exclude", "^" + v.prefix + ":    Collection", `\    Escape a space or symbol`} {
				ui.Text(line).Style(s.FontSize(13), s.Padding(3, 6))
			}
		})
		v.tool("Draw to Match", lucide.PencilLine(), v.sketching, v.togglePanel(drawIcons))
		ui.Shortcut(0, ui.KeySlash, func() {
			if !v.window.FocusTakesText() {
				search.Focus()
			}
		})
		if small {
			bagButton()
		}
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(1), s.Grow(0), s.When(func() bool { return small }, s.Width(s.Fill), s.Justify(s.SpaceBetween))).Children(func() {
			if small {
				v.tool("Filters", lucide.ListFilter(), func() bool { return v.state.iconGroup.Get() != "" || v.scope.Get() != "All" }, func() { filters.Set(true) })
			}
			for _, view := range []struct {
				name string
				icon *ui.SVG
			}{{"Grid", lucide.LayoutGrid()}, {"Compact", lucide.Grid3x3()}, {"List", lucide.List()}} {
				mode := view.name
				v.tool(mode, view.icon, func() bool { return v.view.Get() == mode }, func() { v.keepPosition(); v.view.Set(mode) })
			}
			v.tool("Icon appearance", lucide.SlidersHorizontal(), v.adjusting, v.togglePanel(adjustIcons))
			v.tool("Select multiple", lucide.SquareCheck(), v.selecting, v.togglePanel(selectIcons))
			ui.Show(func() bool { return v.window.Size().Get().Width >= 740 }, func() {
				ui.Text(func() string { return formatIntComma(len(v.results.Get().ids)) }).BaseStyle(s.FontSize(12), s.Padding(0, 8), s.TextColor(s.Palette.TextMuted))
			})
			if !small {
				bagButton()
			}
		})
	})
}

func (v *iconStudio) sidebar(drawer *ui.Signal[bool]) {
	g := v.state
	multi := ui.NewSignal(false)
	closeDrawer := func() {
		if drawer != nil && !multi.Get() {
			drawer.Set(false)
		}
	}
	row := func(name string, glyph *ui.SVG, count func() int, active func() bool, click func()) {
		ui.ButtonBase().Role(ui.RoleButton).Label("Filter "+name).BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Width(s.Fill), s.Height(35), s.Padding(0, 10), s.Gap(9), s.Radius(8), s.TextColor(s.Palette.Text), s.Hover(s.Background(s.Palette.SurfaceHover))).Style(s.When(func() bool { return drawer != nil }, s.Height(44)), s.When(active, s.Background(s.Palette.SurfacePressed), s.FontWeight(600))).OnClick(click).Children(func() {
			if glyph != nil {
				ui.Icon(glyph).Style(s.Size(16))
			}
			ui.Text(name).BaseStyle(s.FontSize(13), s.Grow(1), s.SingleLine(true))
			ui.Text(func() string { return formatIntComma(count()) }).BaseStyle(s.FontSize(12), s.FontFeatures("tnum"), s.TextColor(s.Palette.TextMuted))
		})
	}
	ui.Column().Style(s.Width(208), s.NoShrink(true), s.BorderWidth(0, 1, 0, 0), s.BorderColor(s.Palette.Border), s.Padding(12), s.Gap(3), s.When(func() bool { return drawer != nil }, s.Width(s.Fill), s.Grow(1), s.MinHeight(0))).Children(func() {
		if drawer == nil {
			collectionButton(g)
		}
		ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Padding(6, 9), s.Gap(8)).Children(func() {
			ui.Text(v.title()).BaseStyle(s.FontSize(19), s.SingleLine(true), s.MinWidth(0), s.Shrink(1), s.FontWeight(650))
			if v.version != "" && v.pack == nil {
				ui.Text("v"+v.version).BaseStyle(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			}
		})
		ui.Text(v.credit()).BaseStyle(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.Padding(0, 9, 14, 9))
		for _, scope := range []struct {
			name  string
			icon  *ui.SVG
			count func() int
		}{{"All", lucide.Layers(), func() int { return len(v.ids) }}, {"Favorites", lucide.Star(), func() int { return len(localIDs(v.favorites.Get(), v.prefix)) }}, {"Recent", lucide.History(), func() int { return len(localIDs(v.recent.Get(), v.prefix)) }}, {"Legacy", lucide.Archive(), func() int { return len(v.legacy) }}} {
			if scope.name == "Legacy" && v.pack != nil {
				continue
			}
			row(scope.name, scope.icon, scope.count, func() bool { return v.scope.Get() == scope.name }, func() {
				v.scope.Set(scope.name)
				if scope.name == "All" {
					g.iconGroup.Set("")
				}
				closeDrawer()
			})
		}
		if len(v.categories) == 0 {
			return
		}
		kit.Separator(s.Margin(8, 0))
		ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Padding(0, 6)).Children(func() {
			ui.Text("Categories").BaseStyle(s.FontWeight(600), s.FontSize(13), s.Grow(1))
			v.tool("Multiple categories", lucide.SquareCheck(), multi.Get, func() { multi.Set(!multi.Get()) })
		})
		scroll := ui.ScrollView().BaseStyle(s.Grow(1), s.MinHeight(0), s.Width(s.Fill), s.Overflow(s.Scroll))
		iconScrollFade(scroll, drawer != nil)
		scroll.Children(func() {
			for _, cat := range v.categories {
				row(v.category(cat), nil, func() int { return v.results.Get().counts[cat] }, func() bool { return slices.Contains(strings.Split(g.iconGroup.Get(), ","), cat) }, func() {
					v.selectCategory(cat, multi.Get() || v.window.Modifiers()&ui.Shift != 0)
					closeDrawer()
				})
			}
		})
	})
}

func (v *iconStudio) selectCategory(cat string, multiple bool) {
	group := v.state.iconGroup
	if multiple && group.Get() != "" {
		cats := toggleID(strings.Split(group.Get(), ","), cat)
		slices.Sort(cats)
		group.Set(strings.Join(cats, ","))
	} else if group.Get() == cat {
		group.Set("")
	} else {
		group.Set(cat)
	}
}
