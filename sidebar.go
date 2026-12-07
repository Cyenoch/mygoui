package mygoui

import (
	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SidebarItemOptions describes one navigation action. ID must be nonempty
// and unique within the sidebar; Label is its accessible name. OnClick runs
// after the selection is updated.
type SidebarItemOptions struct {
	ID       string
	Label    string
	Icon     *ui.SVG
	Disabled bool
	OnClick  func()
}

// SidebarGroupOptions groups navigation actions under an optional label.
// Key preserves the group's identity when groups are reordered and must be
// unique among groups when set. Without a key, its position is its identity.
type SidebarGroupOptions struct {
	Key   string
	Label string
	Items []SidebarItemOptions
}

// SidebarOptions configures a sidebar. Selected and Collapsed are required
// caller-owned signals, and an empty Selected means no selection.
// Width and CollapsedWidth scale with the text size; nonpositive values use
// the 256 and 48 DIP defaults. Header and Footer build their own
// content in both states and can read Collapsed to adapt their layout. A
// collapsed item without an icon retains its text so it remains usable.
//
// OnSelect runs for every enabled activation, including the current item,
// before the item's OnClick. The sidebar is a navigation landmark named by
// Label, the selected item its current page; Label and ToggleLabel default
// to the locale's Sidebar and ToggleSidebar.
type SidebarOptions struct {
	Selected         *ui.Signal[string]
	Collapsed        *ui.Signal[bool]
	Groups           []SidebarGroupOptions
	GroupsFunc       func() []SidebarGroupOptions
	Header           func()
	Footer           func()
	Width            float32
	CollapsedWidth   float32
	Label            string
	ToggleLabel      string
	OnSelect         func(id string)
	OnCollapseChange func(collapsed bool)
}

type sidebarGroupKey struct {
	name  string
	index int
}

// Sidebar builds a scrollable navigation sidebar with a native collapse
// toggle and individually focusable navigation actions. The caller owns the
// selected ID, collapse state and the work performed by an activation.
func Sidebar(o SidebarOptions) ui.Element {
	if o.Selected == nil {
		panic("mygoui.Sidebar: nil selected state")
	}
	if o.Collapsed == nil {
		panic("mygoui.Sidebar: nil collapsed state")
	}
	width, collapsedWidth := o.Width, o.CollapsedWidth
	if width <= 0 {
		width = 256
	}
	if collapsedWidth <= 0 {
		collapsedWidth = 48
	}
	label := o.Label
	if label == "" {
		label = locale.M().Sidebar
	}
	c := ui.Current()
	full, narrow := theme.ScaleFor(c, width), theme.ScaleFor(c, collapsedWidth)
	progress := ui.AnimateTo(func() float32 {
		if o.Collapsed.Get() {
			return 1
		}
		return 0
	}, ui.Animation{Duration: theme.Motion().Reveal, Ease: theme.Motion().Ease})

	root := ui.Column().Style(
		s.Height(s.Fill),
		s.NoShrink(true),
		s.MinWidth(0),
		s.Width(func() s.Length { return s.Px(full + (narrow-full)*progress.Get()) }),
		s.Overflow(func() s.OverflowMode {
			p := progress.Get()
			if p > 0 && p < 1 {
				return s.Clip
			}
			return s.Visible
		}),
		s.Background(func() s.Color { return theme.ColorsFor(c).Sidebar }),
		s.TextColor(func() s.Color { return theme.ColorsFor(c).SidebarForeground }),
		s.BorderColor(func() s.Color { return theme.ColorsFor(c).SidebarBorder }),
		s.BorderWidth(s.Pad(0, theme.Hairline, 0, 0).Logical()),
	).Role(ui.RoleNavigation).Label(label)

	scroll := ui.NewScrollState()
	root.Children(func() {
		ui.Column().Key("sidebar-header").Style(s.Padding(theme.Space(2)), s.Gap(theme.Space(2)), s.NoShrink(true), s.MinWidth(0)).Children(func() {
			sidebarToggle(o)
			if o.Header != nil {
				o.Header()
			}
		})
		content := ui.ScrollView().Key("sidebar-content").Style(s.Direction(s.Vertical), s.Width(s.Fill), s.Grow(1), s.Basis(0), s.MinWidth(0), s.MinHeight(0), s.Gap(theme.Space(2))).TrackScroll(scroll)
		getGroups := o.GroupsFunc
		if getGroups == nil {
			getGroups = func() []SidebarGroupOptions { return o.Groups }
		}
		type groupSnap struct {
			groups []SidebarGroupOptions
			keys   []sidebarGroupKey
			byKey  map[sidebarGroupKey]int
		}
		groupKeyFor := func(i int, g SidebarGroupOptions) sidebarGroupKey {
			if g.Key != "" {
				return sidebarGroupKey{name: g.Key}
			}
			return sidebarGroupKey{index: i}
		}
		snapshotGroups := func() groupSnap {
			list := getGroups()
			keys := make([]sidebarGroupKey, len(list))
			byKey := make(map[sidebarGroupKey]int, len(list))
			for i, g := range list {
				k := groupKeyFor(i, g)
				keys[i] = k
				byKey[k] = i
			}
			return groupSnap{groups: list, keys: keys, byKey: byKey}
		}
		content.Children(func() {
			ui.For(func() []sidebarGroupKey {
				return snapshotGroups().keys
			}, func(k sidebarGroupKey) sidebarGroupKey { return k }, func(k sidebarGroupKey) {
				initial := ui.Untrack(snapshotGroups)
				group := initial.groups[initial.byKey[k]]
				section := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true), s.Padding(theme.Space(2)), s.Gap(theme.Space(1)))
				if group.Label != "" {
					section.Role(ui.RoleGroup).Label(group.Label)
				}
				type itemKey struct {
					id    string
					index int
				}
				itemKeyFor := func(i int, it SidebarItemOptions) itemKey {
					if it.ID != "" {
						return itemKey{id: it.ID, index: -1}
					}
					return itemKey{index: i}
				}
				type itemSnap struct {
					items []SidebarItemOptions
					keys  []itemKey
					byKey map[itemKey]int
				}
				snapshotItems := func() itemSnap {
					gs := snapshotGroups()
					idx, ok := gs.byKey[k]
					if !ok {
						return itemSnap{}
					}
					items := gs.groups[idx].Items
					keys := make([]itemKey, len(items))
					byKey := make(map[itemKey]int, len(items))
					for i, it := range items {
						ik := itemKeyFor(i, it)
						keys[i] = ik
						byKey[ik] = i
					}
					return itemSnap{items: items, keys: keys, byKey: byKey}
				}
				section.Children(func() {
					if group.Label != "" {
						ui.Show(func() bool { return !o.Collapsed.Get() }, func() {
							ui.Row().Style(s.Height(theme.Scale(32)), s.Padding(0, theme.Space(2), 0, theme.Space(2)), s.Align(s.Center)).Children(func() {
								style.Text(ui.Text(group.Label), theme.XS()).
									Style(s.FontWeight(s.Weight(theme.WeightMedium)), s.SingleLine(true))
							})
						})
					}
					ui.For(func() []itemKey {
						return snapshotItems().keys
					}, func(ik itemKey) itemKey { return ik }, func(ik itemKey) {
						is := ui.Untrack(snapshotItems)
						sidebarItem(o, is.items[is.byKey[ik]])
					})
				})
			})
		})
		ScrollFade(content, scroll, ScrollFadeOptions{
			Mode: SurfaceFade, Edges: FadeTop | FadeBottom, Surface: theme.ColorsFor(c).Sidebar,
		})
		if o.Footer != nil {
			ui.Column().Key("sidebar-footer").Style(s.Padding(theme.Space(2)), s.Gap(theme.Space(2)), s.MinWidth(0), s.NoShrink(true)).Children(o.Footer)
		}
	})
	return root
}

func sidebarToggle(o SidebarOptions) {
	c := ui.Current()
	label := o.ToggleLabel
	if label == "" {
		label = locale.M().ToggleSidebar
	}
	size := theme.ScaleFor(c, 32)
	iconSize := theme.ScaleFor(c, theme.IconMD)
	e := ui.ButtonBase().Key("sidebar-toggle").Style(
		s.Width(size), s.Height(size),
		s.AlignSelf(s.Start),
		s.TextColor(func() s.Color { return theme.ColorsFor(c).SidebarForeground }),
		s.Cursor(s.CursorPointer),
	).Role(ui.RoleToggleButton).Checked(func() bool { return !o.Collapsed.Get() }).Label(label).Tooltip(label)

	e = sidebarFace(e, func() bool { return false })
	e.Children(func() {
		ui.Icon(lucide.PanelLeft()).Style(s.Width(iconSize), s.Height(iconSize))
	})
	e.OnClick(func() {
		next := !o.Collapsed.Peek()
		o.Collapsed.Set(next)
		if o.OnCollapseChange != nil {
			o.OnCollapseChange(next)
		}
	})
}

func sidebarItem(o SidebarOptions, item SidebarItemOptions) {
	c := ui.Current()
	selected := ui.NewMemo(func() bool { return o.Selected.Get() == item.ID })
	textInk := ui.AnimateColorTo(func() s.Color {
		return selectedInk(theme.ColorsFor(c), selected.Get())
	}, ui.Animation{Duration: theme.Motion().State, Ease: theme.Motion().Ease})
	attrs := []s.Attr{
		s.Width(s.Fill),
		s.MinWidth(0),
		s.MinHeight(theme.ScaleFor(c, 32)),
		s.Padding(theme.Space(2)),
		s.Gap(theme.Space(2)),
		s.Align(s.Center),
		s.Justify(s.Start),
		s.TextColor(textInk.Get),
	}
	if !item.Disabled {
		attrs = append(attrs,
			s.Cursor(s.CursorPointer),
			s.Dynamic(func() s.Attr {
				ink := theme.ColorsFor(c).SidebarAccentForeground
				return s.Of(s.Hover(s.TextColor(ink)), s.Pressed(s.TextColor(ink)))
			}),
		)
	}
	e := ui.ButtonBase().Key(item.ID).Style(attrs...).Label(item.Label).
		Role(ui.RoleButton).Disabled(item.Disabled)
	ui.Effect(func() {
		if selected.Get() {
			e.Current(ui.CurrentPage)
		} else {
			e.Current(ui.CurrentNone)
		}
	})
	e = sidebarFace(e, selected.Get)
	ui.Effect(func() {
		if o.Collapsed.Get() {
			e.Tooltip(item.Label)
		} else {
			e.Tooltip("")
		}
	})
	e.Children(func() {
		if item.Icon != nil {
			size := theme.Scale(theme.IconMD)
			ui.Icon(item.Icon).Style(s.Width(size), s.Height(size), s.NoShrink(true))
		}
		if item.Icon == nil {
			style.Text(ui.Text(item.Label), theme.SM()).Style(s.MinWidth(0), s.Grow(1), s.SingleLine(true))
		} else {
			ui.Show(func() bool { return !o.Collapsed.Get() }, func() {
				style.Text(ui.Text(item.Label), theme.SM()).Style(s.MinWidth(0), s.Grow(1), s.SingleLine(true))
			})
		}
	})
	if !item.Disabled {
		e.OnClick(func() {
			o.Selected.Set(item.ID)
			if o.OnSelect != nil {
				o.OnSelect(item.ID)
			}
			if item.OnClick != nil {
				item.OnClick()
			}
		})
	}
}

func selectedInk(t theme.Palette, selected bool) s.Color {
	if selected {
		return t.SidebarAccentForeground
	}
	return t.SidebarForeground
}

func sidebarFace(e ui.Element, selected func() bool) ui.Element {
	c := ui.Current()
	radius := theme.RadiusScale().MD
	m := theme.Motion()
	anim := ui.Animation{Duration: m.State, Ease: m.Ease}
	normalBg := ui.AnimateColorTo(func() s.Color {
		t := theme.ColorsFor(c)
		if selected() {
			return t.SidebarAccent
		}
		return s.Transparent
	}, anim)
	e = e.Style(
		s.Radius(radius),
		s.Overflow(s.Clip),
		style.DynamicBackgroundAttr(func() (normal, hover, pressed s.Color) {
			accent := theme.ColorsFor(c).SidebarAccent
			return normalBg.Get(), accent, accent
		}),
	).FocusRing(false)
	ui.Effect(func() {
		_ = e.FocusVisible()
		_ = theme.ColorsFor(c)
		e.Repaint()
	})
	e.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if e.FocusVisible() {
			p.Border(r, theme.ColorsFor(c).SidebarRing, 2, radius)
		}
	})
	return e
}
