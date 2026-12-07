package navigation

import (
	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BreadcrumbOptions configures one breadcrumb. Current marks the page the
// breadcrumbs lead to; Breadcrumbs treats its last item as current without
// needing the flag.
type BreadcrumbOptions struct {
	Label    string
	Current  bool
	Disabled bool
	OnClick  func()
}

// BreadcrumbsOptions configures a path. MaxVisible keeps the first item, the
// last MaxVisible-2 items and an overflow button for the rest; zero shows all.
// OnSelect receives the index of the item chosen, including from overflow.
type BreadcrumbsOptions struct {
	Items      []BreadcrumbOptions
	Label      string
	MaxVisible int
	MoreLabel  string
	OnSelect   func(index int)
}

// Breadcrumb builds one breadcrumb link, or the current page as plain text
// with the current-page color, exposed as the current page. Separators belong to Breadcrumbs.
func Breadcrumb(o BreadcrumbOptions) ui.Element {
	c := ui.Current()
	ts := theme.SM()
	if o.Current {
		e := style.Text(ui.Text(o.Label), ts).Style(
			s.TextColor(func() s.Color { return theme.ColorsFor(c).Foreground }),
			s.SingleLine(true),
		)
		e.Role(ui.RoleText).Current(ui.CurrentPage)
		return e
	}
	e := ui.ButtonBase().Style(
		s.Padding(0), s.Gap(0), s.NoShrink(true),
		s.TextColor(func() s.Color { return theme.ColorsFor(c).MutedForeground }),
	).FocusRing(true).Role(ui.RoleLink).Label(o.Label)
	if !o.Disabled {
		e.Style(s.Dynamic(func() s.Attr {
			return s.Hover(s.TextColor(theme.ColorsFor(c).Foreground))
		}))
	}
	if o.OnClick != nil && !o.Disabled {
		e.OnClick(o.OnClick)
	}
	e.Children(func() {
		style.Text(ui.Text(o.Label), ts).Style(s.SingleLine(true))
	})
	return style.Disabled(e, o.Disabled)
}

// Breadcrumbs builds a path of links separated by chevrons. The last item is
// the current page and is not interactive; earlier items call OnSelect or
// their own OnClick. Assistive technology sees a named group of links.
func Breadcrumbs(o BreadcrumbsOptions) ui.Element {
	c := ui.Current()
	label := o.Label
	if label == "" {
		label = locale.M().Breadcrumbs
	}
	root := ui.Row().Style(
		s.Align(s.Center), s.MinWidth(0),
		s.Gap(scale(theme.Space(2.5))),
	).Role(ui.RoleGroup).Label(label)
	if len(o.Items) == 0 {
		return root
	}
	root.Children(func() {
		more := o.MoreLabel
		if more == "" {
			more = locale.M().MorePages
		}
		head, tail := 0, len(o.Items)
		if o.MaxVisible >= 3 && len(o.Items) > o.MaxVisible {
			tail = o.MaxVisible - 2
			head = 1
		}
		var slots []func()
		add := func(i int) {
			it := o.Items[i]
			it.Current = it.Current || i == len(o.Items)-1
			slots = append(slots, func() {
				Breadcrumb(BreadcrumbOptions{
					Label:    it.Label,
					Current:  it.Current,
					Disabled: it.Disabled,
					OnClick: func() {
						if it.OnClick != nil {
							it.OnClick()
						}
						if o.OnSelect != nil {
							o.OnSelect(i)
						}
					},
				})
			})
		}
		for i := range head {
			add(i)
		}
		if tail < len(o.Items)-head {
			slots = append(slots, func() {
				radius := theme.RadiusScale().MD
				sz := scale(theme.Space(6))
				btn := ui.ButtonBase().Style(
					s.Width(sz), s.Height(sz),
					s.Align(s.Center), s.Justify(s.Center),
					s.Radius(radius),
					s.TextColor(func() s.Color { return theme.ColorsFor(c).Muted }),
					style.DynamicBackgroundAttr(func() (s.Color, s.Color, s.Color) {
						hv := theme.ColorsFor(c).DefaultHover
						return s.Transparent, hv, hv
					}),
				).FocusRing(true).Label(more)
				btn.Children(func() {
					ui.Icon(lucide.Ellipsis()).Style(
						s.Width(scale(theme.IconMD)), s.Height(scale(theme.IconMD)), s.NoShrink(true),
					)
				})
				btn.Menu(func(m *ui.Menu) {
					for i := head; i < len(o.Items)-tail; i++ {
						idx := i
						it := o.Items[idx]
						m.Item(it.Label).OnClick(func() {
							if it.OnClick != nil {
								it.OnClick()
							}
							if o.OnSelect != nil {
								o.OnSelect(idx)
							}
						}).Disabled(it.Disabled)
					}
				})
			})
		}
		for i := len(o.Items) - tail; i < len(o.Items); i++ {
			if i < head {
				continue
			}
			add(i)
		}
		for j := range slots {
			item := ui.Row().Style(s.Align(s.Center), s.Gap(scale(theme.Space(1.5))), s.NoShrink(true))
			last := j == len(slots)-1
			item.Children(func() {
				slots[j]()
				if last {
					return
				}
				ui.Icon(lucide.ChevronRight()).Style(
					s.Width(scale(theme.IconMD)), s.Height(scale(theme.IconMD)),
					s.NoShrink(true),
					s.TextColor(func() s.Color { return theme.ColorsFor(c).MutedForeground.Alpha(0.8) }),
					s.Dynamic(func() s.Attr {
						if c.Direction() == ui.RightToLeft {
							return s.Rotate(180)
						}
						return s.Attr{}
					}),
				)
			})
		}
	})
	return root
}
