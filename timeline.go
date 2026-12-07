package mygoui

import (
	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TimelineItem is one event. Status colors its marker, which assistive
// technology reads by the status's name; Icon replaces the
// dot with a glyph on a tinted disc. Time is shown as given, after the
// title. Content builds caller content under the description, as a diff
// summary or an attachment. OnClick makes the text a button, as for opening
// the event's details.
type TimelineItem struct {
	Title, Description string
	Time               string
	Status             StatusColor
	StatusFunc         func() StatusColor
	Icon               *ui.SVG
	Content            func()
	OnClick            func()
}

// TimelineOptions configures a vertical list of events, in the order given.
// Pending marks the last item as still in progress: its marker is a spinner
// and the line leading to it is dashed. Recent, when positive and less than
// the number of items, shows only that many of the newest behind a control
// that reveals the earlier ones; Expanded is the caller-owned signal it
// toggles, kept with the element when nil, and EarlierLabel names the
// control, the locale's ShowMore when empty (the caller formats a count).
type TimelineOptions struct {
	Items        []TimelineItem
	Label        string
	Pending      bool
	PendingFunc  func() bool
	Recent       int
	Expanded     *ui.Signal[bool]
	EarlierLabel string
}

// Timeline shows events down a line of markers. It builds every item that
// is shown: show a bounded history, and page or virtualize a log of
// unbounded length.
func Timeline(o TimelineOptions) ui.Element {
	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Stretch)).Role(ui.RoleList).Label(o.Label)
	isPending := func() bool {
		if o.PendingFunc != nil {
			return o.PendingFunc()
		}
		return o.Pending
	}
	hidden := 0
	if o.Recent > 0 && o.Recent < len(o.Items) {
		hidden = len(o.Items) - o.Recent
	}
	item := func(i int) {
		last := i == len(o.Items)-1
		timelineItem(o.Items[i], timelinePlace{
			last:    last,
			pending: func() bool { return last && isPending() },
			// The line into a pending item belongs to the item before it.
			dashed: func() bool { return i == len(o.Items)-2 && isPending() },
		}, i)
	}
	m := theme.Motion()
	return root.Children(func() {
		if hidden == 0 {
			for i := range o.Items {
				item(i)
			}
			return
		}
		open := o.Expanded
		if open == nil {
			open = ui.NewSignal(false)
		}
		parts := ui.CollapsibleBase(open)
		timelineEarlier(parts, open, o)
		parts.Panel(func(panel ui.Element) {
			panel.Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Enter(s.Opacity(0)),
				s.Exit(s.Opacity(0)),
				ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: m.Reveal, Ease: m.Ease}, Opacity: true}),
			)
			for i := range hidden {
				item(i)
			}
		})
		for i := hidden; i < len(o.Items); i++ {
			item(i)
		}
	})
}

// timelineEarlier is the control that stands in the line for the items not
// shown: a chevron where a marker goes, and its label.
func timelineEarlier(parts *ui.CollapsibleParts, open *ui.Signal[bool], o TimelineOptions) {
	c := ui.Current()
	label := o.EarlierLabel
	if label == "" {
		label = locale.M().ShowMore
	}
	side := theme.ScaleFor(c, theme.Space(5))
	m := theme.Motion()
	trigger := parts.Trigger.Style(
		s.MinWidth(0),
		s.MinHeight(side),
		s.Align(s.Center),
		s.Justify(s.Start),
		s.Gap(theme.Space(3)),
		s.Cursor(s.CursorPointer),
		s.Radius(theme.RadiusScale().MD),
		s.Overflow(s.Clip),
		style.DynamicBackgroundAttr(func() (normal, hover, pressed s.Color) {
			h := theme.ColorsFor(c).SurfaceHover
			return s.Transparent, h, h
		}),
	).Label(label)
	trigger.Children(func() {
		glyph := theme.ScaleFor(c, theme.IconSM)
		ui.Box().Style(s.Width(side), s.Height(side), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Icon(lucide.ChevronDown()).Style(
				s.Width(glyph), s.Height(glyph),
				s.TextColor(func() s.Color { return theme.ColorsFor(c).MutedForeground }),
				s.Rotate(func() float32 {
					if open.Get() {
						return 180
					}
					return 0
				}),
				ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: m.Reveal, Ease: m.Ease}, Pose: true}),
			).Role(ui.RoleNone)
		})
		style.Text(ui.Text(label), theme.SM()).Style(
			s.TextColor(func() s.Color { return theme.ColorsFor(c).MutedForeground }),
			s.MinWidth(0),
		)
	})
}

type timelineMarkerKind uint8

const (
	timelinePending timelineMarkerKind = iota
	timelineGlyph
	timelineDot
)

type timelinePlace struct {
	last    bool
	pending func() bool
	dashed  func() bool
}

func timelineItem(it TimelineItem, at timelinePlace, key int) {
	c := ui.Current()
	side := theme.ScaleFor(c, theme.Space(5))
	item := ui.Row().Key(key).Style(s.MinWidth(0), s.Gap(theme.Space(3)), s.Align(s.Stretch)).
		Role(ui.RoleListItem).Label(it.Title).Busy(at.pending)
	if it.Description != "" {
		item.Description(it.Description)
	}
	item.Children(func() {
		ui.Column().Style(s.NoShrink(true), s.Width(side), s.Align(s.Center), s.Gap(theme.Space(1))).Children(func() {
			ui.Box().Style(s.Width(side), s.Height(side), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.DynamicOn(at.pending, func(pending bool) {
					timelineMarker(c, it, pending, side)
				})
			})
			if !at.last {
				ui.Box().Style(
					s.Width(0),
					s.Grow(1),
					s.MinHeight(theme.Space(4)),
					s.BorderColor(func() s.Color { return theme.ColorsFor(c).Border }),
					s.BorderWidth(s.Pad(0, 0, 0, theme.Hairline).Logical()),
					s.Dynamic(func() s.Attr {
						if at.dashed() {
							return s.BorderStyle(s.Dashed)
						}
						return s.Of()
					}),
				)
			}
		})
		outerAttrs := []s.Attr{s.Grow(1), s.Basis(0), s.MinWidth(0)}
		if !at.last {
			outerAttrs = append(outerAttrs, s.Padding(0, 0, theme.Space(5), 0))
		}
		outer := ui.Column().Style(outerAttrs...)
		outer.Children(func() {
			if it.OnClick == nil {
				ui.Column().Style(s.MinWidth(0), s.Gap(theme.Space(0.5))).Children(func() { timelineText(c, it) })
				return
			}
			// The face reaches past the text, so the text keeps its place.
			pad, padX := theme.ScaleFor(c, theme.Space(1)), theme.ScaleFor(c, theme.Space(2))
			button := ui.ButtonBase().Style(
				s.Direction(s.Vertical),
				s.Align(s.Stretch),
				s.Justify(s.Start),
				s.MinWidth(0),
				s.Gap(theme.Space(0.5)),
				s.Padding(pad, padX),
				s.Margin(-pad, -padX),
				s.Cursor(s.CursorPointer),
				s.Radius(theme.RadiusScale().MD),
				s.Overflow(s.Clip),
				style.DynamicBackgroundAttr(func() (normal, hover, pressed s.Color) {
					h := theme.ColorsFor(c).SurfaceHover
					return s.Transparent, h, h
				}),
			).OnClick(it.OnClick)
			button.Children(func() { timelineText(c, it) })
		})
	})
}

func timelineMarker(c *ui.Context, it TimelineItem, pending bool, side float32) {
	statusOf := func() StatusColor {
		if it.StatusFunc != nil {
			return it.StatusFunc()
		}
		return it.Status
	}
	m := theme.Motion()
	markerTransition := s.Of(
		s.Enter(s.Opacity(0)),
		s.Exit(s.Opacity(0)),
		ui.Animate(&ui.Transition{
			Animation: ui.Animation{Duration: m.State, Ease: m.Ease},
			Opacity:   true,
			Colors:    true,
		}),
	)
	// Each kind of marker has its own key, so that pending giving way to
	// done crossfades.
	switch {
	case pending:
		ui.Box().Key(timelinePending).Style(s.Width(side), s.Height(side), s.Align(s.Center), s.Justify(s.Center), fadeTransition()).Children(func() {
			Spinner(SpinnerOptions{Size: SpinnerSmall, Color: ui.Untrack(statusOf)})
		})
	case it.Icon != nil:
		glyph := theme.ScaleFor(c, theme.IconXS)
		statusMark(ui.Box().Key(timelineGlyph), ui.Untrack(statusOf)).Style(
			s.Width(side), s.Height(side),
			s.Radius(side/2),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Background(func() s.Color {
				t := theme.ColorsFor(c)
				return statusColors(&t, statusOf()).Soft.Over(t.Background)
			}),
			s.TextColor(func() s.Color {
				t := theme.ColorsFor(c)
				return statusColors(&t, statusOf()).Foreground
			}),
			markerTransition,
		).Children(func() {
			ui.Icon(it.Icon).Style(s.Width(glyph), s.Height(glyph)).Role(ui.RoleNone)
		})
	default:
		dot := theme.ScaleFor(c, theme.Space(2))
		statusMark(ui.Box().Key(timelineDot), ui.Untrack(statusOf)).Style(
			s.Width(dot), s.Height(dot),
			s.Radius(dot/2),
			s.Background(func() s.Color {
				t := theme.ColorsFor(c)
				if st := statusOf(); st != ColorDefault {
					return statusForeground(t, st)
				}
				return t.MutedForeground
			}),
			markerTransition,
		)
	}
}

func timelineText(c *ui.Context, it TimelineItem) {
	if it.Title != "" || it.Time != "" {
		// The time follows the title, wrapping under it where it does not fit.
		ui.Row().Style(s.MinWidth(0), s.Wrap(true), s.GapX(theme.Space(2)), s.Align(s.Baseline)).Children(func() {
			if it.Title != "" {
				style.Text(ui.Text(it.Title), theme.SM()).Style(
					s.FontWeight(s.Weight(theme.WeightMedium)),
					s.TextColor(func() s.Color { return theme.ColorsFor(c).Foreground }),
					s.MinWidth(0),
				)
			}
			if it.Time != "" {
				style.Text(ui.Text(it.Time), theme.XS()).Style(
					s.TextColor(func() s.Color { return theme.ColorsFor(c).MutedForeground }),
					s.Shrink(0),
					s.FontFeatures("tnum"),
				)
			}
		})
	}
	if it.Description != "" {
		style.Text(ui.Text(it.Description), theme.SM()).Style(
			s.TextColor(func() s.Color { return theme.ColorsFor(c).MutedForeground }),
		).Selectable()
	}
	if it.Content != nil {
		it.Content()
	}
}
