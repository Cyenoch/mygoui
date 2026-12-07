package navigation

import (
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SegmentedControlOptions configures a single-choice segmented control.
// Content on an item is ignored; it is intended for Tabs instead.
type SegmentedControlOptions struct {
	Selected  *ui.Signal[int]
	Items     []TabOptions
	ItemsFunc func() []TabOptions
	Label     string
	OnChange  func(index int)
}

// SegmentedControl builds a radio group whose choice is caller-owned when
// Selected is supplied. Arrow keys move the native focus and selection. The
// selected surface moves and resizes over 200 ms, or snaps for reduced motion.
func SegmentedControl(o SegmentedControlOptions) ui.Element {
	c := ui.Current()
	root := ui.Box().Style(s.NoShrink(true), s.MinWidth(0))
	selected := o.Selected
	if selected == nil {
		selected = ui.NewSignal(0)
	}
	itemsOf := func() []TabOptions {
		if o.ItemsFunc != nil {
			return o.ItemsFunc()
		}
		return o.Items
	}
	root.Children(func() {
		makeGroup := func(items []TabOptions) {
			parts := ui.SegmentedBase(selected)
			track := parts.Group.Style(
				s.Align(s.Center),
				s.Wrap(true),
				s.MaxWidth(s.Percent(100)),
				s.Padding(scale(theme.Space(0.5))),
				s.Gap(scale(theme.Space(0.5))),
				s.Radius(theme.RadiusScale().LG),
				s.Background(func() s.Color { return theme.ColorsFor(c).MutedBackground }),
			).Label(o.Label)
			if o.OnChange != nil {
				track.OnChange(func() { o.OnChange(selected.Peek()) })
			}
			var segEls []ui.Element
			pill := newSlidingPill(track, &segEls, selected.Get)
			radius := theme.RadiusScale().MD
			segEls = make([]ui.Element, len(items))
			track.Children(func() {
				for i, item := range items {
					idx := i
					hovered := ui.NewSignal(false)
					seg := parts.Segment().Style(
						s.Direction(s.Horizontal),
						s.Align(s.Center),
						s.Justify(s.Center),
						s.Height(scale(30)),
						s.Padding(0, scale(theme.Space(2.5))),
						s.Radius(radius),
						s.Background(s.Transparent),
						s.Hover(s.Background(s.Transparent)),
						s.Pressed(s.Background(s.Transparent)),
					).FocusRing(true).Label(item.Label)
					if !item.Disabled {
						seg.OnHover(func(in bool) { hovered.Set(in) })
					}
					fg := selectionInk(
						func() bool { return selected.Get() == idx },
						func() bool { return !item.Disabled && hovered.Get() },
						func() s.Color { return theme.ColorsFor(c).MutedForeground.Alpha(0.72) },
						func() s.Color { return theme.ColorsFor(c).Foreground },
						func() s.Color { return theme.ColorsFor(c).MutedForeground },
					)
					seg.Children(func() {
						style.Text(ui.Text(item.Label), theme.SM()).Style(
							s.FontWeight(theme.WeightMedium),
							s.TextColor(fg),
							s.SingleLine(true),
						)
					})
					seg = style.Disabled(seg, item.Disabled)
					segEls[i] = seg
				}
			})
			track.Draw(func(p *ui.Painter, trackRect ui.Rect) {
				shown, ok := pill.rect(trackRect)
				if !ok {
					return
				}
				t := theme.ColorsFor(c)
				p.Fill(shown, segmentBackground(c, t), radius)
				for _, sh := range theme.SurfaceShadows(c.Theme().Dark) {
					p.Shadow(shown, radius, sh.X, sh.Y, sh.Blur, sh.Spread, sh.Color)
				}
			})
		}
		if o.ItemsFunc != nil {
			ui.Dynamic(func() {
				makeGroup(itemsOf())
			})
		} else {
			makeGroup(itemsOf())
		}
	})
	return root
}
