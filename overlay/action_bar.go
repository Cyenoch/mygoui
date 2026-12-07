package overlay

import (
	"strconv"

	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/internal/anchored"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/navigation"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ActionBarOptions configures a floating action bar.
type ActionBarOptions struct {
	// Label is the bar's text, as "selected" after a Count, and its
	// accessible name.
	Label string
	// Count, when positive, rolls in front of Label. Set CountFunc when the
	// count changes while the bar is mounted.
	Count     int
	CountFunc func() int
	// Actions are the bar's controls. Those that do not fit the width of the
	// container collapse from the end into a "more" menu; the count and the
	// close button never give way.
	Actions []navigation.OverflowItem
	// OnClose adds a close button that calls it, as does Escape while focus
	// is in the bar; the caller clears what keeps the bar open.
	OnClose func()
	// ReturnFocus takes focus when the bar closes with focus inside it, as
	// after an action run from the keyboard; the bar is part of its container,
	// so nothing else gives that focus back.
	ReturnFocus *ui.Element
	Ref         *ui.Element
}

// actionBarRise is how far the bar travels as it appears and leaves.
const actionBarRise = 8

// ActionBar floats a toolbar at the bottom center of the container it is
// built in while open() is true, which it covers without taking its input:
// build it last in a container that holds the content it floats over. It
// takes no focus and has no backdrop; the arrow keys move between its
// controls, which are one Tab stop. It rises in and out over 200 ms; under
// reduced motion it appears and leaves at once.
func ActionBar(open func() bool, o ActionBarOptions) ui.Element {
	if open == nil {
		open = func() bool { return false }
	}
	c := ui.Current()
	countOf := func() int {
		if o.CountFunc != nil {
			return o.CountFunc()
		}
		return o.Count
	}
	nameOf := func() string {
		n := countOf()
		if n > 0 {
			return strconv.Itoa(n) + " " + o.Label
		}
		return o.Label
	}

	frame := ui.Column().Style(
		s.Position(s.Absolute),
		s.Left(0), s.Top(0), s.Right(0), s.Bottom(0),
		s.Justify(s.End),
		s.Align(s.Center),
		s.Padding(theme.Space(4)),
	).PassThrough(true)

	lastCount := countOf()
	ui.Watch(countOf, func(n, prev int) {
		if open() && n != lastCount && n > 0 {
			c.Announce(nameOf())
		}
		lastCount = n
	})

	var bar ui.Element
	ui.Watch(open, func(on, was bool) {
		if was && !on && bar.Valid() && bar.FocusWithin() {
			giveFocusBack(o.ReturnFocus)
		}
		if on && !was && countOf() > 0 {
			c.Announce(nameOf())
		}
	})

	frame.Children(func() {
		ui.Show(open, func() {
			m := theme.Motion()
			fadeMove := s.Of(s.Opacity(0), s.Y(actionBarRise))
			motionAttr := ui.Animate(&stillOverlayTransition)
			if !theme.ReduceMotionFor(c) {
				motionAttr = s.Of(
					ui.Animate(&ui.Transition{
						Opacity:   true,
						Pose:      true,
						Animation: ui.Animation{Duration: m.Reveal, Ease: m.Ease},
					}),
					s.Enter(fadeMove),
					s.Exit(fadeMove),
				)
			}
			row := ui.Row().Style(
				s.MinWidth(0),
				s.NoShrink(true),
				s.MaxWidth(s.Fill),
				s.Align(s.Center),
				s.Gap(theme.Space(2)),
				s.Padding(theme.Space(2), 0, theme.Space(2), 0),
				s.PaddingStart(theme.Space(4)),
				s.PaddingEnd(theme.Space(2)),
				motionAttr,
			).Role(ui.RoleToolbar).FocusGroup(ui.Horizontal).Label(nameOf)
			bar = row
			if o.Ref != nil {
				row.Ref(o.Ref)
			}
			anchored.Surface(row, theme.RadiusScale().XL)
			if o.OnClose != nil {
				row.OnShortcut(0, ui.KeyEscape, o.OnClose)
			}
			row.Children(func() {
				ts := theme.SM()
				ts.Weight = theme.WeightMedium
				ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Gap(theme.Space(1))).Children(func() {
					ui.Show(func() bool { return countOf() > 0 }, func() {
						mygoui.NumberFlip(mygoui.NumberFlipOptions{
							ValueFunc: func() string { return strconv.Itoa(countOf()) },
							Style:     ts,
						})
					})
					if o.Label != "" {
						style.Text(ui.Text(o.Label), ts).Style(s.SingleLine(true), s.NoShrink(true))
					}
				})
				if len(o.Actions) > 0 {
					ui.Box().Style(
						s.Width(theme.Hairline),
						s.Height(theme.ScaleFor(c, theme.Space(5))),
						s.NoShrink(true),
						s.Background(func() s.Color { return theme.ColorsFor(c).Separator }),
					).Role(ui.RoleNone)
					navigation.OverflowList(navigation.OverflowListOptions{Items: o.Actions}).Style(s.Width(s.Auto), s.NoShrink(false), s.Shrink(1), s.MinWidth(0))
				}
				if o.OnClose != nil {
					mygoui.CloseButton(mygoui.CloseButtonOptions{Label: locale.M().Close, OnClick: o.OnClose})
				}
			})
		})
	})
	return bar
}
