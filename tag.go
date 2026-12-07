package mygoui

import (
	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TagSelection selects the tag group's selection behavior.
type TagSelection uint8

const (
	TagSelectNone TagSelection = iota
	TagSelectSingle
	TagSelectMultiple
)

// TagSize selects the tag's density.
type TagSize uint8

const (
	TagMedium TagSize = iota
	TagSmall
	TagLarge
)

// TagVariant selects the unselected tag surface.
type TagVariant uint8

const (
	TagDefault TagVariant = iota
	TagSurface
)

// TagOptions configures one tag.
type TagOptions struct {
	Key       string
	Label     string
	Icon      *ui.SVG
	Removable bool
	Disabled  bool
	OnRemove  func()
	OnClick   func()
}

// TagGroupState is caller-owned tag selection.
type TagGroupState struct {
	Selected map[string]bool
	rev      *ui.Signal[uint64]
}

func (s *TagGroupState) ensureSignal() {
	if s != nil && s.rev == nil {
		s.rev = ui.NewSignal(uint64(0))
	}
}

func (s *TagGroupState) bump() {
	if s == nil {
		return
	}
	s.ensureSignal()
	s.rev.Update(func(n uint64) uint64 { return n + 1 })
}

// IsSelected reports whether key is chosen.
func (s *TagGroupState) IsSelected(key string) bool {
	return s != nil && s.Selected != nil && s.Selected[key]
}

// SetSelected updates key in s and notifies reactive observers.
func (s *TagGroupState) SetSelected(key string, selected bool) {
	if s == nil {
		return
	}
	if selected {
		if s.Selected == nil {
			s.Selected = map[string]bool{}
		}
		if s.Selected[key] {
			return
		}
		s.Selected[key] = true
	} else {
		if s.Selected == nil || !s.Selected[key] {
			return
		}
		delete(s.Selected, key)
	}
	s.bump()
}

func (s *TagGroupState) toggle(key string) {
	if s == nil {
		return
	}
	if s.Selected == nil {
		s.Selected = map[string]bool{}
	}
	if s.Selected[key] {
		delete(s.Selected, key)
	} else {
		s.Selected[key] = true
	}
	s.bump()
}

func (s *TagGroupState) clearExcept(key string) {
	if s == nil {
		return
	}
	s.Selected = map[string]bool{key: true}
	s.bump()
}

// TagGroupOptions configures a focusable tag collection.
type TagGroupOptions struct {
	Label, Description, Error string
	Selection                 TagSelection
	Size                      TagSize
	Variant                   TagVariant
	State                     *TagGroupState
	TagsFunc                  func() []TagOptions
	OnChange                  func(keys []string)
}

// TagGroup lays out removable, optionally selectable tags. Tags stay smaller
// than buttons and expose native focus and removal actions.
func TagGroup(o TagGroupOptions, tags []TagOptions) ui.Element {
	c := ui.Current()
	if o.State != nil {
		o.State.ensureSignal()
	}
	getTags := o.TagsFunc
	if getTags == nil {
		getTags = func() []TagOptions { return tags }
	}
	type tagEntryKey struct {
		key string
		idx int
	}
	keyFor := func(i int, t TagOptions) tagEntryKey {
		if t.Key != "" {
			return tagEntryKey{key: t.Key, idx: -1}
		}
		return tagEntryKey{idx: i}
	}
	type tagSnap struct {
		list  []TagOptions
		keys  []tagEntryKey
		byKey map[tagEntryKey]int
	}
	snapshot := func() tagSnap {
		list := getTags()
		keys := make([]tagEntryKey, len(list))
		byKey := make(map[tagEntryKey]int, len(list))
		for i, t := range list {
			k := keyFor(i, t)
			keys[i] = k
			byKey[k] = i
		}
		return tagSnap{list: list, keys: keys, byKey: byKey}
	}
	e := ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(theme.Space(1))).Label(o.Label).
		Description(o.Description)
	e.Children(func() {
		if o.Label != "" {
			style.Text(ui.Text(o.Label), theme.Label()).Style(mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).Foreground }))
		}
		ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Wrap(true), mygostyle.Gap(theme.Space(1.5))).Role(ui.RoleList).Label(o.Label).FocusGroup(ui.Horizontal).Children(func() {
			ui.For(func() []tagEntryKey {
				return snapshot().keys
			}, func(k tagEntryKey) tagEntryKey { return k }, func(k tagEntryKey) {
				snap := ui.Untrack(snapshot)
				tag := snap.list[snap.byKey[k]]
				r := tagResolved{
					Size: o.Size, Variant: o.Variant,
					selected: func() bool {
						if o.State == nil {
							return false
						}
						_ = o.State.rev.Get()
						return o.State.IsSelected(tag.Key)
					},
				}
				if o.Selection != TagSelectNone && o.State != nil {
					onClick := tag.OnClick
					tag.OnClick = func() {
						if o.Selection == TagSelectSingle {
							o.State.clearExcept(tag.Key)
						} else {
							o.State.toggle(tag.Key)
						}
						if o.OnChange != nil {
							o.OnChange(tagKeys(getTags(), o.State))
						}
						if onClick != nil {
							onClick()
						}
					}
				}
				tagView(tag, r)
			})
		})
		if o.Error != "" {
			style.Text(ui.Text(o.Error), theme.HelpText()).
				Style(mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).Danger })).Role(ui.RoleStatus)
		}
	})
	return e
}

func tagKeys(tags []TagOptions, s *TagGroupState) []string {
	keys := make([]string, 0, len(tags))
	for i := range tags {
		if s.IsSelected(tags[i].Key) {
			keys = append(keys, tags[i].Key)
		}
	}
	return keys
}

// tagResolved carries the group settings a tag inherits.
type tagResolved struct {
	selected func() bool
	Size     TagSize
	Variant  TagVariant
}

// Tag renders one tag. Most callers use TagGroup; Tag is available for
// a standalone label.
func Tag(o TagOptions) ui.Element {
	return tagView(o, tagResolved{Variant: TagDefault, Size: TagMedium})
}

// tagView is the actual builder used by TagGroup and standalone Tag. Selection
// and hover faces fade over 150 ms, and a tag that leaves the build
// fades and shrinks as an inert exit copy. A key keeps that exit attached to
// the tag the caller removed.
func tagView(o TagOptions, r tagResolved) ui.Element {
	c := ui.Current()
	paddingX, paddingY := float32(theme.Space(2)), float32(theme.Space(1))
	radius := theme.RadiusScale().XL
	ts := theme.XS()
	switch r.Size {
	case TagSmall:
		paddingY = theme.Space(0.5)
	case TagLarge:
		paddingX, paddingY = theme.Space(2.5), theme.Space(1.5)
		radius = theme.RadiusScale().XXL
		ts = theme.SM()
	}
	ts.Weight = theme.WeightMedium
	isSelected := func() bool {
		return r.selected != nil && r.selected()
	}
	colors := func() (bg, hover, fg mygostyle.Color) {
		t := theme.ColorsFor(c)
		bg, hover, fg = t.Default, t.DefaultHover, t.DefaultForeground
		if r.Variant == TagSurface {
			bg, hover, fg = t.Surface, t.SurfaceHover, t.SurfaceForeground
		}
		if isSelected() {
			bg, hover, fg = t.AccentSoft, t.AccentSoftHover, t.AccentSoftForeground
		}
		return bg, hover, fg
	}
	m := theme.Motion()
	attrs := []mygostyle.Attr{
		mygostyle.NoShrink(true),
		mygostyle.Align(mygostyle.Center),
		mygostyle.Justify(mygostyle.Center),
		mygostyle.AlignSelf(mygostyle.Start),
		mygostyle.Gap(theme.Space(1)),
		mygostyle.Padding(paddingY, paddingX, paddingY, paddingX),
		mygostyle.Radius(radius),
		mygostyle.TextColor(func() mygostyle.Color { _, _, fg := colors(); return fg }),
		mygostyle.Exit(mygostyle.Opacity(0), mygostyle.Scale(0.96)),
		ui.Animate(&ui.Transition{
			Animation: ui.Animation{Duration: m.State, Ease: m.Ease},
			Colors:    true,
			Opacity:   true,
			Pose:      true,
		}),
	}
	if o.Disabled {
		attrs = append(attrs, mygostyle.Background(func() mygostyle.Color { bg, _, _ := colors(); return bg }))
	} else {
		attrs = append(attrs, style.DynamicBackgroundAttr(func() (mygostyle.Color, mygostyle.Color, mygostyle.Color) {
			bg, hover, _ := colors()
			return bg, hover, hover
		}))
	}
	if o.OnClick != nil && !o.Disabled {
		attrs = append(attrs, mygostyle.Cursor(mygostyle.CursorPointer))
	}

	e := ui.Row().Label(o.Label).Role(ui.RoleListItem).AccessSelected(isSelected)
	if o.Key != "" {
		e.Key(o.Key)
	}
	e = style.Disabled(e, o.Disabled).Style(attrs...)
	if o.OnClick != nil || o.Removable {
		e.Focusable().FocusRing(true)
	}
	if o.OnClick != nil && !o.Disabled {
		e.OnClick(o.OnClick)
	}
	if o.Removable && !o.Disabled {
		e.OnShortcut(0, ui.KeyDelete, func() {
			if o.OnRemove != nil {
				o.OnRemove()
			}
		})
		e.OnShortcut(0, ui.KeyBackspace, func() {
			if o.OnRemove != nil {
				o.OnRemove()
			}
		})
	}
	iconSize := theme.Scale(theme.IconXS)
	removeSize := theme.Scale(theme.Space(3))
	e.Children(func() {
		if o.Icon != nil {
			ui.Icon(o.Icon).Style(mygostyle.Width(iconSize), mygostyle.Height(iconSize), mygostyle.NoShrink(true))
		}
		style.Text(ui.Text(o.Label), ts).Style(mygostyle.SingleLine(true))
		if o.Removable && !o.Disabled {
			remove := ui.ButtonBase().Style(
				mygostyle.Width(removeSize),
				mygostyle.Height(removeSize),
				mygostyle.Align(mygostyle.Center),
				mygostyle.Justify(mygostyle.Center),
				mygostyle.Padding(0),
				mygostyle.Radius(theme.RadiusScale().SM),
				mygostyle.TextColor(func() mygostyle.Color { _, _, fg := colors(); return fg }),
			).FocusRing(true).Label(locale.M().Remove)
			remove.OnClick(func() {
				if o.OnRemove != nil {
					o.OnRemove()
				}
			})
			remove.Children(func() {
				ui.Icon(lucide.X()).Style(mygostyle.Width(removeSize), mygostyle.Height(removeSize))
			})
		}
	})
	return e
}
