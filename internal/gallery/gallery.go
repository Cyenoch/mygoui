package gallery

import (
	"fmt"
	"math"
	"runtime"
	"slices"
	"sort"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/fonts"
	"github.com/Cyenoch/mygoui/form"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/layout"
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TitleBarHeight is the gallery's native title-bar height in DIPs.
const TitleBarHeight = 52

// RepositoryURL is the gallery's source and release home.
const RepositoryURL = "https://github.com/Cyenoch/mygoui"

// View builds the workbench. Theme application happens here so appearance
// switches affect every specimen immediately.
func View(s *State) {
	zoom(s)
	applyAppearance(s)
	overlaysStateOf(s).toasts.View()
	ui.Shortcut(ui.Cmd, ui.KeyK, func() {
		if layout.Compact(shellMode(s)) {
			s.NavOpen.Set(true)
			s.navFocusSet = true
		} else {
			s.SidebarClosed.Set(false)
		}
		if s.SearchFocus.Valid() {
			s.SearchFocus.Focus()
		} else {
			s.wantSearchFocus = true
		}
	})
	ui.Watch(s.NavOpen.Get, func(open, _ bool) {
		if !open {
			s.navFocusSet = false
		}
	})
	ui.DynamicOn(func() bool { return isLanding(s) }, func(landing bool) {
		mode := layout.CompactAuto
		if landing {
			mode = layout.CompactAlways
		}
		layout.Scaffold(layout.ScaffoldOptions{
			Compact: mode,
			StartBar: layout.TitleBarOptions{
				Label: "Sidebar title bar", MinHeight: TitleBarHeight,
				Center: func() {
					ui.Row().Style(mygostyle.MinWidth(0), mygostyle.PaddingStart(theme.Scale(theme.Space4))).Children(func() { brand() })
				},
			},
			Start: &layout.PaneOptions{
				Label: "Gallery sidebar", Width: docsSidebarWidth, Fixed: true,
				Collapsed: s.SidebarClosed, Open: s.NavOpen,
				Body: func() { sidebar(s) },
			},
			TitleBar: pageHeader(s, mode, landing),
			Content:  func() { content(s) },
		})
	})
}

// shellMode is how the shell shows its sidebar. The landing page has none,
// so it navigates through the sheet at every width, as compact windows do.
func shellMode(s *State) layout.CompactMode {
	if isLanding(s) {
		return layout.CompactAlways
	}
	return layout.CompactAuto
}

// brand is the gallery mark; it truncates rather than reach the window
// controls.
func brand() {
	ui.Row().Style(mygostyle.Grow(1), mygostyle.Basis(0), mygostyle.MinWidth(0), mygostyle.Gap(theme.Space8), mygostyle.Align(mygostyle.Center)).Children(func() {
		mygoui.Typography("MyGo UI", mygoui.TypographyOptions{Type: theme.TypeH6, Truncate: true}).
			Style(mygostyle.Shrink(1), mygostyle.MinWidth(0))
		mygoui.Typography("MyGo", mygoui.TypographyOptions{Type: theme.TypeBodyXS, Muted: true, Truncate: true}).
			Style(mygostyle.Shrink(2), mygostyle.MinWidth(0))
	})
}

// sidebar is the navigation pane under its title band: search over the
// scrolling page list. The compact sheet shows the same pane.
func sidebar(s *State) {
	c := ui.Current()
	pad := theme.Scale(theme.Space12)
	ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Padding(0, pad, theme.Space8, pad)).Children(func() { search(s) })
	mygoui.ScrollArea(s.Sidebar, mygoui.ScrollAreaOptions{
		Axis:  mygoui.ScrollVertical,
		Label: "Gallery navigation",
		Fade: &mygoui.ScrollFadeOptions{
			Mode: mygoui.SurfaceFade, Edges: mygoui.FadeTop | mygoui.FadeBottom,
			SurfaceFunc: func() mygostyle.Color { return theme.ColorsFor(c).Sidebar },
		},
	}, func() {
		ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Padding(theme.Space4, pad, theme.Space16, pad)).Children(func() {
			pageList(s, func(page Page) { selectPage(s, page) })
		})
	}).Style(mygostyle.Grow(1), mygostyle.Basis(0), mygostyle.MinHeight(0))
}

func buttonFor(on bool) mygoui.ButtonVariant {
	if on {
		return mygoui.ButtonSecondary
	}
	return mygoui.ButtonGhost
}

var primarySwatches = []mygostyle.Color{
	mygostyle.RGB(24, 24, 27),
	mygostyle.Oklch(0.6204, 0.195, 253.83),
	mygostyle.Oklch(0.62, 0.22, 300),
	mygostyle.Oklch(0.65, 0.19, 25),
	mygostyle.Oklch(0.62, 0.16, 150),
	mygostyle.Oklch(0.72, 0.16, 80),
}

func applyAppearance(s *State) {
	type appearanceKey struct {
		primary    int
		systemFont bool
		systemOnly bool
		radius     float32
	}
	ui.Watch(func() appearanceKey {
		return appearanceKey{
			primary:    s.Primary.Get(),
			systemFont: s.SystemFont.Get(),
			systemOnly: s.SystemFontOnly,
			radius:     s.Radius.Get(),
		}
	}, func(k, _ appearanceKey) {
		accent := mygostyle.Color{}
		if k.primary > 0 && k.primary < len(primarySwatches) {
			accent = primarySwatches[k.primary]
		}
		family := fonts.Family
		if k.systemFont || k.systemOnly {
			family = ""
		}
		theme.Configure(theme.Preferences{
			FontFamily: family, HeadingFontFamily: family,
			Accent: accent, Radius: k.radius,
		})
	})
	ui.Watch(s.Dark.Get, func(dark, _ bool) {
		theme.ApplyMode(dark)
	})
}

// pageGroup is one nav block: a Header and the pages it names.
type pageGroup struct {
	name  string
	pages []Page
}

// has reports whether the group lists the page id.
func (g pageGroup) has(id string) bool {
	return id != "" && slices.ContainsFunc(g.pages, func(p Page) bool { return p.ID == id })
}

// navGroupHeight computes the height of a group's column: its heading, rows and gaps.
func navGroupHeight(g pageGroup, rowH, headingH float32) float32 {
	if len(g.pages) == 0 {
		return 0
	}
	h := float32(len(g.pages))*rowH + float32(len(g.pages)-1)*theme.Space2
	if g.name != "Overview" {
		h += headingH + theme.Space2
	}
	return h
}

type navBand struct{ from, to float32 }

func (b navBand) overlaps(from, to float32) bool { return to >= b.from && from <= b.to }

// groupRank orders the functional groups in the navigation. Pages inside a
// group keep the order they registered with.
var groupRank = map[string]int{
	"Overview": 0, "Foundations": 1, "Actions": 2, "Display": 3,
	"Forms": 4, "Collections": 5, "Navigation": 6, "Overlays": 7,
	"Dates": 8, "Color": 9, "Data": 10,
	// Composed components follow the primitives they are built from:
	// viewers of a document, then ready-made application patterns.
	"Viewers": 11, "Patterns": 12,
	"Charts": 13, "Chart Utilities": 14,
}

// navRankOf returns a group's navigation position; unknown groups sort last.
func navRankOf(group string) int {
	if rank, ok := groupRank[group]; ok {
		return rank
	}
	return 99
}

// pageGroups folds pages into one block per group, never repeating a heading
// when a search splits a group. The list is in navigation order, so a new
// block starts wherever the group changes.
func pageGroups(list []Page) []pageGroup {
	var groups []pageGroup
	for _, page := range list {
		if n := len(groups); n == 0 || groups[n-1].name != page.Group {
			groups = append(groups, pageGroup{name: page.Group})
		}
		groups[len(groups)-1].pages = append(groups[len(groups)-1].pages, page)
	}
	return groups
}

// pageList virtualizes navigation rows around the scrolled viewport while
// preserving the scroll range and keeping any focused row mounted.
func pageList(s *State, choose func(Page)) {
	c := ui.Current()
	ui.DynamicOn(func() string { return s.Search.Get() }, func(query string) {
		groups := s.sidebarGroups.of(query, func() []pageGroup {
			return pageGroups(filterPagesInOrder(s.filterPages()))
		})
		// A sheet opens on the current page's row, not on the search field: on
		// a phone that would raise the keyboard. Focus is placed once per opening.
		landing := docsCompactFor(c) && !s.navFocusSet
		s.navFocusSet = true
		rowH := ui.NewSignal(theme.ScaleFor(c, theme.HeightButtonSM))
		headingH := ui.NewSignal(theme.ScaleFor(c, theme.Space24))
		focusedGroup := ui.NewSignal("")
		focusedPage := ui.NewSignal("")
		var rowMeasured, headingMeasured bool
		band := func() navBand {
			if s.Sidebar == nil {
				return navBand{from: -math.MaxFloat32, to: math.MaxFloat32}
			}
			rh := rowH.Get()
			y := min(s.Sidebar.Y(), s.Sidebar.MaxY())
			winH := c.Size().Get().Height
			overscan := max(winH/2, 6*rh)
			return navBand{from: y - overscan, to: y + winH + overscan}
		}
		ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(theme.Space16)).Children(func() {
			if len(groups) == 0 {
				ui.Row().Style(mygostyle.Padding(theme.Space8)).Children(func() {
					mygoui.Typography("No components found", mygoui.TypographyOptions{
						Type: theme.TypeBodySM, Muted: true,
					})
				})
				return
			}
			for i := range groups {
				gi := i
				group := groups[gi]
				groupTop := func() float32 {
					rh, hh := rowH.Get(), headingH.Get()
					top := float32(0)
					for j := range gi {
						top += navGroupHeight(groups[j], rh, hh) + theme.Space16
					}
					return top
				}
				groupHeight := func() float32 {
					return navGroupHeight(group, rowH.Get(), headingH.Get())
				}
				groupVisible := ui.NewMemo(func() bool {
					top := groupTop()
					return band().overlaps(top, top+groupHeight()) ||
						focusedGroup.Get() == group.name ||
						(landing && group.has(s.Selected.Peek()))
				})
				ui.Show(groupVisible, func() {
					ui.Column().Key(group.name).Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(theme.Space2)).Children(func() {
						rowIdx := 0
						if group.name != "Overview" {
							hVisible := ui.NewMemo(func() bool {
								top := groupTop()
								return band().overlaps(top, top+headingH.Get()) || focusedGroup.Get() == group.name
							})
							ui.Show(hVisible, func() {
								el := groupHeading(group.name)
								if !headingMeasured {
									headingMeasured = true
									ui.Watch(el.Size().Get, func(sz, _ ui.Size) {
										if sz.Height > 0 {
											headingH.Set(sz.Height)
										}
									})
								}
							}, func() {
								ui.Box().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(headingH.Get))
							})
						}
						for _, page := range group.pages {
							p := page
							idx := rowIdx
							rowIdx++
							rowOffset := func() float32 {
								off := groupTop()
								if group.name != "Overview" {
									off += headingH.Get() + theme.Space2
								}
								return off + float32(idx)*(rowH.Get()+theme.Space2)
							}
							current := landing && p.ID == s.Selected.Peek()
							rowVisible := ui.NewMemo(func() bool {
								top := rowOffset()
								return band().overlaps(top, top+rowH.Get()) ||
									focusedPage.Get() == p.ID ||
									current
							})
							ui.Show(rowVisible, func() {
								row := navRow(s, p, func() { choose(p) })
								if !rowMeasured {
									rowMeasured = true
									ui.Watch(row.Size().Get, func(sz, _ ui.Size) {
										if sz.Height > 0 {
											rowH.Set(sz.Height)
										}
									})
								}
								row.OnFocus(func(on bool) {
									if on {
										focusedPage.Set(p.ID)
										focusedGroup.Set(group.name)
									} else if focusedPage.Peek() == p.ID {
										focusedPage.Set("")
										focusedGroup.Set("")
									}
								})
								if current {
									row.AutoFocus()
								}
							}, func() {
								ui.Box().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(rowH.Get))
							})
						}
					})
				}, func() {
					ui.Box().Key(group.name).Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(groupHeight))
				})
			}
		})
	})
}

// filterPagesInOrder keeps the navigation order of a filtered page list.
func filterPagesInOrder(list []Page) []Page {
	sort.SliceStable(list, func(i, j int) bool { return list[i].navRank < list[j].navRank })
	return list
}

// groupIcons names each navigation group's subject. A group without an
// entry shows no icon.
var groupIcons = map[string]func() *ui.SVG{
	"Foundations": lucide.Shapes, "Actions": lucide.MousePointerClick,
	"Display": lucide.Image, "Forms": lucide.TextCursorInput,
	"Collections": lucide.ListTree, "Navigation": lucide.Compass,
	"Overlays": lucide.Layers, "Dates": lucide.Calendar,
	"Color": lucide.Palette, "Data": lucide.Table,
	"Viewers": lucide.FileText, "Patterns": lucide.LayoutTemplate,
	"Charts": lucide.ChartLine, "Chart Utilities": lucide.Ruler,
}

// groupHeading is the small muted section label above a nav group, led by
// the group's icon.
func groupHeading(text string) ui.Element {
	c := ui.Current()
	ts := theme.XS()
	ts.Weight = theme.WeightMedium
	e := ui.Row().Style(
		mygostyle.Width(mygostyle.Fill),
		mygostyle.Align(mygostyle.Center),
		mygostyle.Gap(theme.Scale(theme.Space6)),
		mygostyle.Padding(theme.Space4, theme.Space8, theme.Space4, theme.Space8),
		mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).Muted }),
	).Role(ui.RoleHeading).Label(text)
	e.Children(func() {
		if icon := groupIcons[text]; icon != nil {
			size := theme.Scale(theme.IconXS)
			ui.Icon(icon()).Style(mygostyle.Width(size), mygostyle.Height(size), mygostyle.NoShrink(true))
		}
		style.Text(ui.Text(text), ts).Style(mygostyle.Grow(1), mygostyle.MinWidth(0), mygostyle.SingleLine(true))
	})
	return e
}

// navRow is one nav link: a 32 DIP rounded row that fills with the sidebar
// accent while its page is the selected one.
func navRow(s *State, page Page, onClick func()) ui.Element {
	c := ui.Current()
	selected := func() bool { return s.Selected.Get() == page.ID }
	ts := theme.SM()
	e := ui.ButtonBase().Key(page.ID).Style(
		mygostyle.Width(mygostyle.Fill),
		mygostyle.MinHeight(theme.Scale(theme.HeightButtonSM)),
		mygostyle.Padding(0, theme.Scale(theme.Space8), 0, theme.Scale(theme.Space8)),
		mygostyle.Radius(func() float32 { _ = theme.Version(); return theme.RadiusScale().LG }),
		mygostyle.Justify(mygostyle.Start),
		mygostyle.Align(mygostyle.Center),
		mygostyle.NoShrink(true),
		mygostyle.TextColor(func() mygostyle.Color {
			t := theme.ColorsFor(c)
			if selected() {
				return t.SidebarAccentForeground
			}
			return t.SidebarForeground
		}),
		style.DynamicBackgroundAttr(func() (normal, hover, pressed mygostyle.Color) {
			t := theme.ColorsFor(c)
			if selected() {
				return t.SidebarAccent, t.SidebarAccent, t.SidebarAccent
			}
			return mygostyle.Transparent, t.SidebarAccent, t.SidebarAccent
		}),
	).FocusRing(false).
		Role(ui.RoleButton).Checked(selected).
		Description(func() string {
			if selected() {
				return locale.M().Selected
			}
			return ""
		}).
		Label(page.Title)
	e.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if e.FocusVisible() {
			p.Border(r, theme.ColorsFor(c).SidebarRing, 2, theme.RadiusScale().LG)
		}
	})
	e.Children(func() {
		style.Text(ui.Text(page.Title), ts).Style(
			mygostyle.FontWeight(func() mygostyle.Weight {
				if selected() {
					return mygostyle.Weight(theme.WeightMedium)
				}
				return mygostyle.Weight(ts.Weight)
			}),
			mygostyle.SingleLine(true),
		)
	})
	e.OnClick(onClick)
	return e
}

// search filters the navigation. Its shortcut hint gives way to typing, so
// the field never changes size.
func search(s *State) {
	c := ui.Current()
	ui.Box().Style(mygostyle.Width(mygostyle.Fill)).Children(func() {
		editor := form.Input(s.Search, form.InputOptions{
			Placeholder: "Search components", AriaLabel: "Search components", FullWidth: true,
			OnChange: func() { s.Sidebar.ScrollTo(0, 0) },
			OnSubmit: func() {
				pages := filterPagesInOrder(s.filterPages())
				if len(pages) > 0 {
					selectPage(s, pages[0])
				}
			},
		}).Key("gallery-search").OnKey(func(k ui.KeyEvent) bool {
			if k.Key != ui.KeyEscape {
				return false
			}
			if s.Search.Peek() != "" {
				s.Search.Set("")
				s.Sidebar.ScrollTo(0, 0)
				return true
			}
			if docsCompactFor(c) && s.NavOpen.Peek() {
				s.NavOpen.Set(false)
				return true
			}
			return false
		}).Ref(&s.SearchFocus)
		if s.wantSearchFocus {
			s.wantSearchFocus = false
			c.Post(func() {
				if editor.Valid() {
					editor.Focus()
				}
			})
		}
		ui.Show(func() bool { return s.Search.Get() == "" && !editor.Focused() }, func() {
			ui.Row().Style(
				mygostyle.Position(mygostyle.Absolute),
				mygostyle.Top(0),
				mygostyle.Bottom(0),
				mygostyle.Right(theme.Scale(theme.Space8)),
				mygostyle.Align(mygostyle.Center),
				mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).MutedForeground }),
			).PassThrough(true).Children(func() {
				mygoui.Kbd(mygoui.KbdOptions{Keys: shortcutKeys()}).Style(mygostyle.AlignSelf(mygostyle.Center))
			})
		})
	})
}

// shortcutKeys spells the search shortcut for the host platform.
func shortcutKeys() []string {
	if runtime.GOOS == "darwin" {
		return []string{"⌘", "K"}
	}
	return []string{"Ctrl", "K"}
}

func selectPage(s *State, page Page) {
	s.Selected.Set(page.ID)
	s.Content.ScrollTo(0, 0)
	s.NavOpen.Set(false)
}

func swatches(s *State) {
	c := ui.Current()
	ui.Row().Style(mygostyle.Gap(theme.Space4), mygostyle.Align(mygostyle.Center)).Children(func() {
		for i := range primarySwatches {
			mygoui.Button(mygoui.ButtonOptions{
				Label: fmt.Sprintf("Primary %d", i+1), IconOnly: true, Size: theme.ButtonSmall,
				VariantFunc: func() mygoui.ButtonVariant { return buttonFor(s.Primary.Get() == i) },
				OnClick:     func() { s.Primary.Set(i) },
				Content: func() {
					sz := theme.Scale(theme.Space12)
					ui.Box().Style(
						mygostyle.Width(sz),
						mygostyle.Height(sz),
						mygostyle.Radius(sz),
						mygostyle.Background(func() mygostyle.Color {
							if i == 0 {
								return theme.ColorsFor(c).Foreground
							}
							return primarySwatches[i]
						}),
					)
				},
			}).Key(i).Role(ui.RoleToggleButton).Checked(func() bool { return s.Primary.Get() == i })
		}
	})
}

func content(s *State) {
	c := ui.Current()
	area := ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Grow(1), mygostyle.Basis(0), mygostyle.MinWidth(0), mygostyle.MinHeight(0))
	// Pages size themselves to the area; while the sidebar folds they follow
	// the room it has left, a frame late.
	areaSize := area.Size()
	ui.Watch(areaSize.Get, func(sz, _ ui.Size) { s.areaLaid.Set(sz.Width) })
	area.Children(func() {
		mygoui.ScrollArea(s.Content, mygoui.ScrollAreaOptions{
			Axis: mygoui.ScrollVertical, Label: "Component content",
			Fade: &mygoui.ScrollFadeOptions{
				Mode: mygoui.SurfaceFade, Edges: mygoui.FadeBottom,
				SurfaceFunc: func() mygostyle.Color { return theme.ColorsFor(c).Background },
			},
		}, func() { docsPageColumn(s) }).Key("workbench-content").Style(mygostyle.Grow(1), mygostyle.Basis(0), mygostyle.MinWidth(0), mygostyle.Height(mygostyle.Fill))
		ui.DynamicOn(func() string {
			if page, ok := indexedPageFor(c, s); ok {
				return page.ID
			}
			return ""
		}, func(id string) {
			if page, ok := componentPage(id); ok {
				docsIndex(s, page)
			}
		})
	})
}

// pageHeader is the title bar over the page: navigation toggle, location
// and window-level actions. The landing page shows the brand and the ways
// into the catalog in place of the sidebar it does not have.
func pageHeader(s *State, mode layout.CompactMode, landing bool) layout.TitleBarOptions {
	c := ui.Current()
	o := layout.TitleBarOptions{
		Label: "Gallery title bar", MinHeight: TitleBarHeight,
		Leading: func() {
			if landing {
				ui.DynamicOn(func() bool { return docsCompactFor(c) }, func(compact bool) {
					if compact {
						layout.PaneToggle(layout.PaneToggleOptions{
							Collapsed: s.SidebarClosed, Open: s.NavOpen, Compact: mode, Label: "Toggle navigation",
						})
						return
					}
					landingLinks(s)
				})
				return
			}
			layout.PaneToggle(layout.PaneToggleOptions{
				Collapsed: s.SidebarClosed, Open: s.NavOpen, Compact: mode, Label: "Toggle navigation",
			})
		},
		Center: func() {
			if landing {
				ui.Show(func() bool { return docsCompactFor(c) }, func() { breadcrumb(s) })
				return
			}
			breadcrumb(s)
		},
		Trailing: func() {
			if landing {
				ui.Show(func() bool { return !docsCompactFor(c) }, func() {
					mygoui.Button(mygoui.ButtonOptions{
						Label: "Search components", Icon: lucide.Search(), IconOnly: true,
						Variant: mygoui.ButtonGhost, Size: theme.ButtonSmall,
						OnClick: func() {
							s.NavOpen.Set(true)
							s.navFocusSet = true
							if s.SearchFocus.Valid() {
								s.SearchFocus.Focus()
							} else {
								s.wantSearchFocus = true
							}
						},
					})
				})
			}
			mygoui.Button(mygoui.ButtonOptions{
				Label: "GitHub", Icon: lucide.Github(), IconOnly: true,
				Variant: mygoui.ButtonGhost, Size: theme.ButtonSmall,
				OnClick: func() { c.OpenURL(RepositoryURL) },
			})
			appearanceButton(s)
		},
	}
	return o
}

// landingLinks is the landing page's leading title bar: the brand and the
// ways into the catalog.
func landingLinks(s *State) {
	ui.Row().Style(mygostyle.NoShrink(true), mygostyle.Align(mygostyle.Center), mygostyle.Gap(theme.Space4)).Children(func() {
		ui.Row().Style(mygostyle.NoShrink(true), mygostyle.Padding(0, theme.Space12, 0, theme.Space4)).Children(func() { brand() })
		for _, link := range [...]struct{ label, page string }{
			{"Components", "button"}, {"Theming", "theming"},
		} {
			mygoui.Button(mygoui.ButtonOptions{
				Label: link.label, Variant: mygoui.ButtonGhost, Size: theme.ButtonSmall,
				OnClick: func() {
					if page, ok := pageFor(link.page); ok {
						selectPage(s, page)
					}
				},
			}).Key(link.page).Style(mygostyle.NoShrink(true))
		}
	})
}

// breadcrumb names where the page sits; compact widths keep the title only.
func breadcrumb(s *State) {
	c := ui.Current()
	ui.Dynamic(func() {
		page, ok := currentPage(s)
		compact := docsCompactFor(c)
		ui.Row().Style(mygostyle.Grow(1), mygostyle.Basis(0), mygostyle.MinWidth(0), mygostyle.Gap(theme.Space4), mygostyle.Align(mygostyle.Center)).Children(func() {
			if !ok || page.ID == "overview" {
				return
			}
			ts := theme.SM()
			if !compact && page.Group != "" {
				style.Text(ui.Text(page.Group), ts).Style(
					mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).MutedForeground }),
					mygostyle.SingleLine(true),
					mygostyle.NoShrink(true),
				)
				icon := theme.Scale(theme.IconSM)
				ui.Icon(lucide.ChevronRight()).Style(
					mygostyle.Width(icon),
					mygostyle.Height(icon),
					mygostyle.NoShrink(true),
					mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).MutedForeground }),
				)
			}
			ts.Weight = theme.WeightMedium
			style.Text(ui.Text(page.Title), ts).Style(mygostyle.SingleLine(true), mygostyle.MinWidth(0))
		})
	})
}

// currentPage returns the selected page, or the first registered page when
// the selection names none. It reads the catalog under its lock and by ID, so
// a build does not scan or alias the shared slice.
func currentPage(s *State) (Page, bool) {
	if page, ok := pageFor(s.Selected.Get()); ok {
		return page, true
	}
	pagesMu.RLock()
	defer pagesMu.RUnlock()
	if len(pages) == 0 {
		return Page{}, false
	}
	return pages[0], true
}
