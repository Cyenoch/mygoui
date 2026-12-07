package mygoui

import (
	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StatisticTrend is the direction of a metric's change.
type StatisticTrend uint8

const (
	// TrendFlat marks a change with no direction.
	TrendFlat StatisticTrend = iota
	TrendUp
	TrendDown
)

// StatisticOptions configures a metric. Value, Prefix, Suffix and Delta are
// shown as given: the caller formats numbers, units and signs. Delta shows
// under the value with the icon of Trend; DeltaStatus replaces the color the
// trend implies (success up, danger down), as for a cost that rose.
type StatisticOptions struct {
	Label           string
	Value           string
	Prefix, Suffix  string
	Delta           string
	Trend           StatisticTrend
	DeltaStatus     StatusColor
	DeltaStatusFunc func() StatusColor
	// Content builds caller content under the value and its change, as a
	// sparkline or a progress bar.
	Content func()
	// Loading keeps the label and shows a skeleton block in the value's
	// place, of the value's height; the delta waits for data.
	Loading bool
}

// Statistic shows a large value under its label, with an optional change.
// A value wider than its room is cut with an ellipsis and shown whole in a
// tooltip. Assistive technology reads it as a group named by the label.
func Statistic(o StatisticOptions) ui.Element {
	c := ui.Current()
	root := ui.Column().Style(s.MinWidth(0), s.Gap(theme.Space(1)), s.Align(s.Start)).
		Role(ui.RoleGroup).Label(o.Label).Busy(o.Loading)
	return root.Children(func() {
		if o.Label != "" {
			style.Text(ui.Text(o.Label), theme.SM()).Style(s.TextColor(func() s.Color { return theme.ColorsFor(c).MutedForeground }))
		}
		align := s.Baseline
		if o.Loading {
			align = s.Center
		}
		ui.Row().Style(s.MinWidth(0), s.Gap(theme.Space(1)), s.Align(align)).Children(func() {
			statisticAffix(o.Prefix)
			if o.Loading {
				SkeletonGroup(SkeletonGroupOptions{}, func() { loadingBar(theme.H2(), 96) }).Style(s.Width(theme.Scale(96)))
				// A hidden digit gives the row the height the platform's
				// font gives the value, which a token cannot know.
				style.Text(ui.Text("0"), theme.H2()).Style(s.Width(0), s.SingleLine(true), ui.LiveOpacity(float32(0))).AccessHidden(true)
			} else {
				NumberFlip(NumberFlipOptions{Value: o.Value, Style: theme.H2()}).
					Style(s.Shrink(1), s.MinWidth(0)).Tooltip(o.Value)
			}
			statisticAffix(o.Suffix)
		})
		if o.Delta != "" && !o.Loading {
			statisticDelta(o)
		}
		if o.Content != nil {
			o.Content()
		}
	})
}

func statisticAffix(text string) {
	if text != "" {
		c := ui.Current()
		style.Text(ui.Text(text), theme.LG()).Style(
			s.TextColor(func() s.Color { return theme.ColorsFor(c).MutedForeground }),
			s.Shrink(0),
		)
	}
}

func statisticDelta(o StatisticOptions) {
	c := ui.Current()
	icon, name := lucide.Minus(), ""
	switch o.Trend {
	case TrendUp:
		icon, name = lucide.TrendingUp(), locale.M().Increase
	case TrendDown:
		icon, name = lucide.TrendingDown(), locale.M().Decrease
	}
	ink := func() s.Color {
		t := theme.ColorsFor(c)
		status := o.DeltaStatus
		if o.DeltaStatusFunc != nil {
			status = o.DeltaStatusFunc()
		}
		if status != ColorDefault {
			return statusColors(&t, status).Foreground
		}
		switch o.Trend {
		case TrendUp:
			return statusColors(&t, ColorSuccess).Foreground
		case TrendDown:
			return statusColors(&t, ColorDanger).Foreground
		}
		return t.MutedForeground
	}
	m := theme.Motion()
	row := ui.Row().Style(
		s.Gap(theme.Space(1)),
		s.Align(s.Center),
		s.TextColor(ink),
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: m.State, Ease: m.Ease}, Colors: true}),
	)
	row.Children(func() {
		glyph := theme.Scale(theme.IconSM)
		// The direction is named, so it does not rest on color alone.
		mark := stateIcon(icon).Style(s.Width(glyph), s.Height(glyph), s.NoShrink(true))
		if name == "" {
			mark.Role(ui.RoleNone)
		} else {
			mark.Label(name)
		}
		style.Text(ui.Text(o.Delta), theme.XS()).Style(s.FontWeight(s.Weight(theme.WeightMedium)), s.FontFeatures("tnum"))
	})
}
