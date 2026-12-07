package mygoui

import (
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FrameOptions configures the inset between a frame and its independent panels.
type FrameOptions struct {
	Padding, Gap float32
	Label        string
}

// Frame builds coss's muted outer frame. Panels remain independently composable.
func Frame(o FrameOptions, body func()) ui.Element {
	c := ui.Current()
	padding, gap := o.Padding, o.Gap
	if padding == 0 {
		padding = theme.Space(1)
	}
	if gap == 0 {
		gap = theme.Space(1)
	}
	return ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Padding(padding),
		s.Gap(gap),
		s.Radius(func() float32 {
			_ = theme.Version()
			return theme.RadiusScale().XXL
		}),
		s.Background(func() s.Color { return theme.ColorsFor(c).MutedBackground.Alpha(0.72) }),
	).Label(o.Label).Children(body)
}

// FramePanel builds a bordered panel; callers can override native layout on return.
func FramePanel(body func()) ui.Element {
	c := ui.Current()
	e := ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Padding(theme.Space(5)),
		s.Radius(func() float32 {
			_ = theme.Version()
			return theme.RadiusScale().XL
		}),
		s.BorderWidth(theme.Hairline),
		s.BorderColor(func() s.Color { return theme.ColorsFor(c).Border }),
		s.Background(func() s.Color { return theme.ColorsFor(c).Background }),
		s.TextColor(func() s.Color { return theme.ColorsFor(c).Foreground }),
		s.Shadow(func() []s.BoxShadow {
			return style.BoxShadows(theme.SurfaceShadows(c.Theme().Dark))
		}),
	)
	return e.Children(body)
}

// FrameHeader groups a frame's title and description.
func FrameHeader(body func()) ui.Element {
	return ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(theme.Space(4), theme.Space(5))).Children(body)
}

// FrameTitle renders a compact semibold frame title, a level-3 heading; set
// another with Level on the returned element.
func FrameTitle(title string) ui.Element {
	c := ui.Current()
	ts := theme.SM()
	ts.Weight = theme.WeightSemibold
	return style.Text(ui.Text(title), ts).Style(s.TextColor(func() s.Color { return theme.ColorsFor(c).Foreground })).
		Role(ui.RoleHeading).Level(3)
}

// FrameDescription renders the frame's secondary text.
func FrameDescription(text string) ui.Element {
	c := ui.Current()
	return style.Text(ui.Text(text), theme.SM()).Style(s.TextColor(func() s.Color { return theme.ColorsFor(c).MutedForeground }))
}

// FrameFooter hosts frame-level actions outside its panels.
func FrameFooter(body func()) ui.Element {
	return ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Wrap(true), s.Gap(theme.Space(2)), s.Padding(theme.Space(4), theme.Space(5))).Children(body)
}

// GroupOptions configures joined controls. Each item receives its own corners
// before construction, so its paint and keyboard focus use the same geometry.
type GroupOptions struct {
	Orientation Orientation
	FullWidth   bool
	Label       string
	ItemsFunc   func() []GroupItem
}

// GroupItem builds one control with the supplied outer-only corner radii.
// A mixed group can combine buttons, editors and application-defined controls.
type GroupItem struct {
	Key   string
	Build func(corners [4]float32) ui.Element
}

// Group composes native controls without an ambient provider or child inspection.
func Group(o GroupOptions, items ...GroupItem) ui.Element {
	c := ui.Current()
	vertical := o.Orientation == Vertical
	attrs := []s.Attr{s.Gap(0), s.MinWidth(0)}
	if vertical {
		attrs = append(attrs, s.Direction(s.Vertical))
	}
	if o.FullWidth {
		attrs = append(attrs, s.Width(s.Fill))
	} else {
		attrs = append(attrs, s.AlignSelf(s.Start))
	}
	getItems := o.ItemsFunc
	if getItems == nil {
		getItems = func() []GroupItem { return items }
	}
	type groupKey struct {
		key string
		idx int
		rtl bool
	}
	keyFor := func(i int, item GroupItem, rtl bool) groupKey {
		if item.Key != "" {
			return groupKey{key: item.Key, idx: -1, rtl: rtl}
		}
		return groupKey{idx: i, rtl: rtl}
	}
	type snapResult struct {
		cur        []GroupItem
		keys       []groupKey
		indexByKey map[groupKey]int
		rtl        bool
	}
	snapshot := func() snapResult {
		cur := getItems()
		rtl := c.Direction() == ui.RightToLeft
		keys := make([]groupKey, len(cur))
		indexByKey := make(map[groupKey]int, len(cur))
		for i, item := range cur {
			if item.Build == nil {
				panic("mygoui.Group: item has no Build callback")
			}
			k := keyFor(i, item, rtl)
			keys[i] = k
			indexByKey[k] = i
		}
		return snapResult{cur: cur, keys: keys, indexByKey: indexByKey, rtl: rtl}
	}
	e := ui.Row().Style(attrs...).Role(ui.RoleGroup).Label(o.Label)
	return e.Children(func() {
		ui.For(func() []groupKey {
			return snapshot().keys
		}, func(k groupKey) groupKey { return k }, func(k groupKey) {
			snap := ui.Untrack(snapshot)
			i := snap.indexByKey[k]
			item := snap.cur[i]
			corners := joinCorners(vertical, i, len(snap.cur), theme.RadiusScale().LG, snap.rtl)
			wAttrs := []s.Attr{s.MinWidth(0), s.NoShrink(true)}
			if vertical {
				wAttrs = append(wAttrs, s.AlignSelf(s.Stretch))
			}
			if o.FullWidth {
				if vertical {
					wAttrs = append(wAttrs, s.Width(s.Fill))
				} else {
					wAttrs = append(wAttrs, s.Grow(1), s.Basis(0))
				}
			}
			wrapper := ui.Box().Style(wAttrs...)
			wrapper.Children(func() {
				control := item.Build(corners)
				var cAttrs []s.Attr
				if vertical || o.FullWidth {
					cAttrs = append(cAttrs, s.Width(s.Fill))
				}
				cAttrs = append(cAttrs, s.Dynamic(func() s.Attr {
					latest := snapshot()
					idx, ok := latest.indexByKey[k]
					if !ok || len(latest.cur) <= 1 {
						return s.Of()
					}
					borders := joinBorders(vertical, idx, len(latest.cur), c.Direction() == ui.RightToLeft)
					return s.Of(s.BorderWidth(borders[0], borders[1], borders[2], borders[3]))
				}))
				control.Style(cAttrs...)
			})
		})
	})
}
