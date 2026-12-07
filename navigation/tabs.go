package navigation

import (
	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TabsVariant chooses a segmented or underlined tab list.
type TabsVariant uint8

const (
	// TabsPrimary uses the selected pill on a default surface.
	TabsPrimary TabsVariant = iota
	// TabsSecondary uses a foreground underline under a flat list.
	TabsSecondary
)

// TabsAlign places a tab's label within its box.
type TabsAlign uint8

const (
	TabsAlignCenter TabsAlign = iota
	TabsAlignStart
	TabsAlignEnd
)

// TabOptions configures one tab: its label, its panel body and whether it can
// be chosen.
type TabOptions struct {
	Label    string
	Content  func()
	Disabled bool
}

// TabsOptions configures a tab set. Selected is caller-owned; nil keeps the
// choice internally. An invalid or disabled selection falls back to the
// nearest preceding enabled tab, or the first enabled tab, without OnChange.
// If there are no enabled items, Selected becomes -1 until one is available.
// NoListContainer drops the pill/scroll container and renders a bare tab
// list. MaxListHeight bounds a vertical list so it scrolls.
type TabsOptions struct {
	Selected        *ui.Signal[int]
	Items           []TabOptions
	ItemsFunc       func() []TabOptions
	Variant         TabsVariant
	Orientation     mygoui.Orientation
	Align           TabsAlign
	NoListContainer bool
	// KeepMounted builds inactive panels with Hidden, preserving their native
	// editor/scroll state without taking layout space or keyboard focus.
	KeepMounted   bool
	MaxListHeight float32
	Label         string
	OnChange      func(index int)
}

type tabsPanelKey int

// resolveTabIndex returns idx if it selects an enabled item, else the nearest
// preceding enabled item, else the first enabled item, or -1 if none exist.
func resolveTabIndex(items []TabOptions, idx int) int {
	best := -1
	for i, it := range items {
		if it.Disabled {
			continue
		}
		if i == idx {
			return i
		}
		if best < 0 || i < idx {
			best = i
		}
	}
	return best
}

// Tabs builds a tab list and the panel of the selected tab. Click chooses a
// tab, as do Left/Right (or Up/Down) and Home/End while a tab has the focus,
// which follows the choice.
//
// The selection indicator is painted under the tabs by the list itself and
// slides between the committed tab boxes over 300 ms; a choice on the way retargets
// the slide from where it is, and reduced motion places it at once. A
// horizontal list scrolls when it overflows; a vertical one scrolls up to
// MaxListHeight.
func Tabs(o TabsOptions) ui.Element {
	c := ui.Current()
	vertical := o.Orientation == mygoui.Vertical
	rootAttrs := []s.Attr{s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true), s.Gap(scale(theme.Space(2)))}
	if vertical {
		rootAttrs = append(rootAttrs, s.Direction(s.Horizontal), s.Align(s.Start))
	} else {
		rootAttrs = append(rootAttrs, s.Direction(s.Vertical))
	}
	root := ui.Box().Style(rootAttrs...)
	if o.Label != "" {
		root.Label(o.Label)
	}
	itemsOf := func() []TabOptions {
		if o.ItemsFunc != nil {
			return o.ItemsFunc()
		}
		return o.Items
	}
	itemsMemo := ui.NewMemoFunc(itemsOf, nil)
	initialItems := itemsOf()
	selected := o.Selected
	if selected == nil {
		selected = ui.NewSignal(resolveTabIndex(initialItems, 0))
	}
	active := ui.NewSignal(resolveTabIndex(initialItems, selected.Peek()))
	if len(initialItems) == 0 && o.ItemsFunc == nil {
		return root
	}
	reconcile := func() {
		items := itemsMemo.Peek()
		want := resolveTabIndex(items, selected.Peek())
		if active.Peek() != want {
			active.Set(want)
		}
	}
	ui.WatchFunc(itemsMemo.Get, func(_, _ []TabOptions) {
		reconcile()
	}, nil)
	ui.Watch(selected.Get, func(idx, _ int) {
		want := resolveTabIndex(itemsMemo.Peek(), idx)
		if active.Peek() != want {
			active.Set(want)
		}
	})
	ui.Watch(active.Get, func(idx, _ int) {
		if selected.Peek() != idx {
			selected.Set(idx)
		}
	})

	radius := theme.RadiusScale().MD
	containerRadius := theme.RadiusScale().LG
	root.Children(func() {
		var containerAttrs []s.Attr
		if vertical {
			containerAttrs = []s.Attr{s.NoShrink(true), s.MinWidth(0)}
		} else {
			containerAttrs = []s.Attr{s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true)}
		}
		if o.NoListContainer {
			containerAttrs = append(containerAttrs, s.Background(s.Transparent), s.Radius(0))
		} else if o.Variant == TabsSecondary {
			containerAttrs = append(containerAttrs,
				s.Background(s.Transparent), s.Radius(0),
				s.BorderColor(func() s.Color { return theme.ColorsFor(c).Border }),
			)
			if vertical {
				containerAttrs = append(containerAttrs, s.BorderWidth(0, 0, 0, hairline))
			} else {
				containerAttrs = append(containerAttrs, s.BorderWidth(0, 0, hairline, 0))
			}
		} else {
			containerAttrs = append(containerAttrs,
				s.Background(func() s.Color { return theme.ColorsFor(c).MutedBackground }),
				s.Radius(containerRadius),
				s.Overflow(s.Clip),
				s.Padding(scale(2)),
			)
		}
		container := ui.Column().Style(containerAttrs...)

		var tabEls []ui.Element
		buildList := func(minWidth func() s.Length) {
			makeList := func(items []TabOptions) {
				parts := ui.TabsBase(active)
				listAttrs := []s.Attr{s.MinWidth(0)}
				if vertical {
					listAttrs = append(listAttrs, s.Direction(s.Vertical), s.Gap(scale(theme.Space(1))), s.Align(s.Stretch))
				} else {
					listAttrs = append(listAttrs, s.Direction(s.Horizontal), s.Width(s.Fill), s.Gap(scale(theme.Space(0.5))))
					if minWidth != nil {
						listAttrs = append(listAttrs, s.MinWidth(minWidth))
					}
				}
				list := parts.List.Style(listAttrs...)
				if vertical {
					list.Orientation(ui.Vertical)
				} else {
					list.Orientation(ui.Horizontal)
				}
				if o.OnChange != nil {
					list.OnChange(func() {
						if idx := active.Peek(); idx >= 0 {
							o.OnChange(idx)
						}
					})
				}
				pill := newSlidingPill(list, &tabEls, active.Get)
				tabEls = make([]ui.Element, len(items))
				list.Children(func() {
					for i := range items {
						tab := parts.Tab()
						tabEls[i] = buildTab(c, tab, i, items[i], active, o.Variant, o.Orientation, o.Align)
					}
				})
				list.Draw(func(p *ui.Painter, r ui.Rect) {
					rect, ok := pill.rect(r)
					if !ok {
						return
					}
					t := theme.ColorsFor(c)
					if o.Variant == TabsSecondary {
						const thickness = 2 // h-0.5 / w-0.5
						if vertical {
							p.Fill(ui.Rect{X: rect.X, Y: rect.Y, W: thickness, H: rect.H}, t.Foreground, 0)
						} else {
							p.Fill(ui.Rect{X: rect.X, Y: rect.Y + rect.H - thickness, W: rect.W, H: thickness}, t.Foreground, 0)
						}
						return
					}
					p.Fill(rect, segmentBackground(c, t), radius)
					for _, sh := range theme.SurfaceShadows(c.Theme().Dark) {
						p.Shadow(rect, radius, sh.X, sh.Y, sh.Blur, sh.Spread, sh.Color)
					}
				})
			}
			if o.ItemsFunc != nil {
				ui.Dynamic(func() { makeList(itemsMemo.Get()) })
			} else {
				makeList(initialItems)
			}
		}

		if !o.NoListContainer && vertical && o.MaxListHeight > 0 {
			container.Children(func() {
				ui.ScrollView().Style(s.MaxHeight(scale(o.MaxListHeight)), s.MinWidth(0), s.NoShrink(true)).
					Children(func() { buildList(nil) })
			})
		} else if !vertical {
			container.Children(func() {
				viewport := ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true))
				viewport.Children(func() {
					buildList(func() s.Length { return s.Percent(100) })
				})
			})
		} else {
			container.Children(func() { buildList(nil) })
		}

		panelMargin := s.Margin(scale(theme.Space(4)), 0, 0, 0)
		if vertical {
			panelMargin = s.MarginStart(scale(theme.Space(4)))
		}
		if o.KeepMounted {
			for i, item := range initialItems {
				if item.Content == nil {
					continue
				}
				idx := i
				panel := ui.Column().Key(tabsPanelKey(idx)).Style(
					s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true),
					s.Padding(scale(theme.Space(2))), panelMargin,
				).Role(ui.RoleTabPanel).Hidden(func() bool { return active.Get() != idx })
				if item.Label != "" {
					panel.Label(item.Label)
				}
				if idx < len(tabEls) && tabEls[idx].Valid() {
					tabEls[idx].Controls(panel)
				}
				panel.Children(item.Content)
			}
		} else {
			ui.Dynamic(func() {
				curIdx := active.Get()
				items := itemsMemo.Get()
				if curIdx < 0 || curIdx >= len(items) {
					return
				}
				item := items[curIdx]
				if item.Content == nil {
					return
				}
				panel := ui.Column().Key(tabsPanelKey(curIdx)).Style(
					s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true),
					s.Padding(scale(theme.Space(2))), panelMargin,
				).Role(ui.RoleTabPanel)
				if item.Label != "" {
					panel.Label(item.Label)
				}
				if curIdx < len(tabEls) && tabEls[curIdx].Valid() {
					tabEls[curIdx].Controls(panel)
				}
				panel.Children(item.Content)
			})
		}
	})
	return root
}

// buildTab styles one row of a native tab list.
func buildTab(c *ui.Context, tab ui.Element, index int, o TabOptions, active *ui.Signal[int],
	variant TabsVariant, orientation mygoui.Orientation, align TabsAlign) ui.Element {
	vertical := orientation == mygoui.Vertical
	height := scale(30)
	radius := theme.RadiusScale().MD
	if variant == TabsSecondary {
		radius = 0
	}
	justify := s.Center
	switch align {
	case TabsAlignStart:
		justify = s.Start
	case TabsAlignEnd:
		justify = s.End
	}
	attrs := []s.Attr{
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Justify(justify),
		s.Gap(scale(theme.Space(1.5))),
		s.Height(height),
		s.Padding(0, scale(theme.Space(2.5))),
		s.NoShrink(true),
		s.Radius(radius),
		s.Cursor(s.CursorPointer),
	}
	if vertical {
		attrs = append(attrs, s.MinWidth(scale(theme.Space(20))))
	} else {
		attrs = append(attrs, s.Grow(1), s.MinWidth(0))
	}
	hovered := ui.NewSignal(false)
	if variant == TabsSecondary {
		if !o.Disabled {
			attrs = append(attrs, s.Dynamic(func() s.Attr {
				return s.Hover(s.Background(theme.ColorsFor(c).Accent))
			}))
		}
	} else {
		attrs = append(attrs,
			s.Background(s.Transparent),
			s.Hover(s.Background(s.Transparent)),
			s.Pressed(s.Background(s.Transparent)),
		)
	}
	el := tab.Style(attrs...).FocusRing(true).Label(o.Label)
	if !o.Disabled {
		el.OnHover(func(in bool) { hovered.Set(in) })
	}
	fg := selectionInk(
		func() bool { return active.Get() == index },
		func() bool { return !o.Disabled && hovered.Get() },
		func() s.Color { return theme.ColorsFor(c).MutedForeground.Alpha(0.72) },
		func() s.Color { return theme.ColorsFor(c).Foreground },
		func() s.Color { return theme.ColorsFor(c).MutedForeground },
	)
	el.Children(func() {
		style.Text(ui.Text(o.Label), theme.SM()).Style(
			s.FontWeight(theme.WeightMedium),
			s.TextColor(fg),
			s.SingleLine(true),
		)
	})
	return style.Disabled(el, o.Disabled)
}

func segmentBackground(c *ui.Context, t theme.Palette) s.Color {
	if c.Theme().Dark {
		return t.Input
	}
	return t.Background
}
