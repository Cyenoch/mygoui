package form

import (
	"slices"

	"github.com/Cyenoch/mygoui/internal/formstyle"
	"github.com/Cyenoch/mygoui/internal/motion"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ImageSelectItem is one tile. Content, when set, builds the tile's picture
// in place of Image; Label names the tile and shows under it.
type ImageSelectItem struct {
	Value    string
	Label    string
	Image    ui.ImageSource
	Content  func()
	Disabled bool
}

// ImageSelectOptions configures a row of picture tiles. Value selects one
// tile like a radio group; Values, when set instead, selects any number like
// check boxes. With neither the tiles are disabled. Width and Height size a
// tile's picture and default to 144 by 90 DIP.
type ImageSelectOptions struct {
	AriaLabel string
	Items     []ImageSelectItem
	Value     *ui.Signal[string]
	Values    *ui.Signal[[]string]
	Width     float32
	Height    float32
	Disabled  bool
	OnChange  func()
}

// ImageSelect chooses among picture tiles. A single choice is one Tab stop
// whose arrows move the choice; multiple tiles each toggle with Space. The
// chosen tiles show a primary outline and a check badge.
func ImageSelect(o ImageSelectOptions) ui.Element {
	disabled := o.Disabled || (o.Value == nil && o.Values == nil)
	if o.Width <= 0 {
		o.Width = 144
	}
	if o.Height <= 0 {
		o.Height = 90
	}
	var group ui.Element
	if o.Values != nil {
		group = ui.Row().Role(ui.RoleGroup)
		group.Children(func() {
			for _, it := range o.Items {
				it := it
				on := ui.NewSignal(slices.Contains(o.Values.Peek(), it.Value))
				ui.WatchFunc(o.Values.Get, func(vals, _ []string) {
					want := slices.Contains(vals, it.Value)
					if on.Peek() != want {
						on.Set(want)
					}
				}, slices.Equal)
				tile := ui.CheckboxBase(on).Key(it.Value)
				tile.OnChange(func() {
					o.Values.Set(imageSelectToggle(o.Values.Peek(), it.Value))
					if o.OnChange != nil {
						o.OnChange()
					}
				})
				imageSelectTile(tile, it, on.Get, o)
			}
		})
	} else {
		selected := o.Value
		if selected == nil {
			selected = ui.NewSignal("")
		}
		group = ui.RadioGroup(func() {
			for _, it := range o.Items {
				it := it
				tile := ui.RadioBase(selected, it.Value).Key(it.Value)
				if o.OnChange != nil {
					tile.OnChange(o.OnChange)
				}
				imageSelectTile(tile, it, func() bool { return selected.Get() == it.Value }, o)
			}
		})
	}
	group.Style(s.Direction(s.Horizontal), s.Wrap(true), s.MinWidth(0), s.Gap(theme.Space(3))).Label(o.AriaLabel)
	return style.Disabled(group, disabled)
}

// imageSelectToggle returns values with value added or removed, leaving the
// caller's previous slice untouched.
func imageSelectToggle(values []string, value string) []string {
	if !slices.Contains(values, value) {
		return append(slices.Clone(values), value)
	}
	return slices.DeleteFunc(slices.Clone(values), func(v string) bool { return v == value })
}

// imageSelectTile styles a radio or check box base as a picture with its
// label underneath.
func imageSelectTile(tile ui.Element, it ImageSelectItem, on func() bool, o ImageSelectOptions) {
	c := ui.Current()
	radius := theme.RadiusScale().LG
	tile = style.Disabled(tile.Style(
		s.Direction(s.Vertical),
		s.Align(s.Center),
		s.Gap(theme.Space(2)),
		s.Shrink(0),
		s.Cursor(s.CursorPointer),
	).FocusRing(false).Label(it.Label), it.Disabled)

	tile.Children(func() {
		w, h := theme.Scale(o.Width), theme.Scale(o.Height)
		frame := ui.Box().Style(
			s.Width(w),
			s.Height(h),
			s.NoShrink(true),
			s.Radius(radius),
			s.Overflow(s.Clip),
			s.Background(func() s.Color { return theme.ColorsFor(c).MutedBackground }),
		)
		frame.Children(func() {
			switch {
			case it.Content != nil:
				it.Content()
			case it.Image != nil:
				ui.Image(func() ui.ImageSource { return it.Image }).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
			}
		})
		badge := theme.Scale(16)
		// The ring fades and the check draws in as the tile is chosen; both
		// leave by fading.
		hovered := trackHover(tile)
		chosen := motion.Progress(on)
		ui.Effect(func() {
			_ = chosen.Get()
			_ = hovered.Get()
			_ = tile.FocusVisible()
			_ = c.Direction()
			_ = theme.ColorsFor(c)
			frame.Repaint()
		})
		frame.DrawOver(func(p *ui.Painter, r ui.Rect) {
			t := theme.ColorsFor(c)
			rtl := c.Direction() == ui.RightToLeft
			switch {
			case hovered.Peek():
				p.Border(r, t.Ring, theme.Hairline, radius)
			default:
				p.Border(r, t.Border, theme.Hairline, radius)
			}
			ch := chosen.Peek()
			if ch > 0 {
				p.Border(r, t.Primary.Alpha(ch), 2, radius)
			}
			if tile.FocusVisible() {
				formstyle.FieldRing(p, r, radius, t.Ring.Alpha(0.24))
			}
			if ch == 0 {
				return
			}
			gap := theme.ScaleFor(c, theme.Space(1.5))
			dot := ui.Rect{X: r.X + r.W - badge - gap, Y: r.Y + gap, W: badge, H: badge}
			if rtl {
				dot.X = r.X + gap
			}
			drawn := float32(1)
			if on() {
				drawn = ch
			}
			p.Fill(dot, t.Primary.Alpha(ch), badge/2)
			mark := badge * 0.6
			p.StrokePath(choiceCheckPath(ui.Rect{
				X: dot.X + (badge-mark)/2, Y: dot.Y + (badge-mark)/2, W: mark, H: mark,
			}).Trim(0, drawn), theme.ScaleFor(c, 1.6), t.PrimaryForeground.Alpha(ch))
		})
		if it.Label != "" {
			style.Text(ui.Text(it.Label), theme.SM()).Style(
				s.TextColor(func() s.Color {
					t := theme.ColorsFor(c)
					if on() || hovered.Get() {
						return t.Foreground
					}
					return t.MutedForeground
				}),
				s.SingleLine(true),
			)
		}
	})
}
