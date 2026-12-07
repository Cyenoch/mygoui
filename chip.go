package mygoui

import (
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StatusColor selects a semantic color for native status components.
type StatusColor uint8

const (
	ColorDefault StatusColor = iota
	ColorAccent
	ColorSuccess
	ColorWarning
	ColorDanger
	// ColorInfo uses the theme's informational color.
	ColorInfo
)

// ChipVariant selects a native chip surface treatment.
type ChipVariant uint8

const (
	ChipSecondary ChipVariant = iota
	ChipPrimary
	ChipSoft
	ChipTertiary
)

// ChipSize selects the chip's density.
type ChipSize uint8

const (
	ChipMedium ChipSize = iota
	ChipSmall
	ChipLarge
)

// ChipOptions configures a compact native chip.
type ChipOptions struct {
	Label     string
	Color     StatusColor
	ColorFunc func() StatusColor
	Variant   ChipVariant
	Size      ChipSize
	Icon      *ui.SVG
}

// Chip renders a compact status label. Its icon follows the label size.
func Chip(o ChipOptions) ui.Element {
	c := ui.Current()
	colorOf := func() StatusColor {
		if o.ColorFunc != nil {
			return o.ColorFunc()
		}
		return o.Color
	}
	paddingX, paddingY := float32(theme.Space(2)), float32(theme.Space(0.5))
	ts := theme.XS()
	ts.LineHeight, ts.Weight = 20, theme.WeightMedium
	switch o.Size {
	case ChipSmall:
		paddingX, paddingY = theme.Space(1), 0
	case ChipLarge:
		paddingX, paddingY = theme.Space(3), theme.Space(1)
		ts = theme.SM()
		ts.Weight = theme.WeightMedium
	}
	iconSize := theme.ScaleFor(c, ts.Size)
	m := theme.Motion()
	e := ui.Row().Style(
		s.NoShrink(true),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Gap(theme.Space(0.5)),
		s.AlignSelf(s.Start),
		s.Padding(paddingY, paddingX, paddingY, paddingX),
		s.Radius(theme.RadiusScale().SM),
		s.Background(func() s.Color { bg, _ := chipColors(c, colorOf(), o.Variant); return bg }),
		s.TextColor(func() s.Color { _, fg := chipColors(c, colorOf(), o.Variant); return fg }),
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: m.State, Ease: m.Ease}, Colors: true}),
	).Label(o.Label)
	e.Children(func() {
		if o.Icon != nil {
			ui.Icon(o.Icon).Style(s.Width(iconSize), s.Height(iconSize), s.NoShrink(true))
		}
		style.Text(ui.Text(o.Label), ts).Style(s.Padding(0, theme.Space(0.5)), s.SingleLine(true))
	})
	return e
}

// chipColors resolves the native chip color matrix. A default chip keeps the
// default foreground for its secondary and tertiary variants.
func chipColors(c *ui.Context, color StatusColor, variant ChipVariant) (bg, fg s.Color) {
	t := theme.ColorsFor(c)
	p := statusColors(&t, color)
	switch variant {
	case ChipPrimary:
		return p.Solid, p.SolidForeground
	case ChipSoft:
		return p.Soft, p.SoftForeground
	case ChipTertiary:
		if color == ColorDefault {
			return s.Transparent, t.DefaultForeground
		}
		return s.Transparent, p.Foreground
	}
	if color == ColorDefault {
		return t.Default, t.DefaultForeground
	}
	return t.Default, p.Foreground
}

// BadgeVariant selects a coss ui badge surface treatment.
type BadgeVariant uint8

const (
	BadgePrimary BadgeVariant = iota
	BadgeSecondary
	BadgeOutline
	BadgeDestructive
	BadgeError
	BadgeInfo
	BadgeSuccess
	BadgeWarning
)

// BadgeSize is coss ui's badge scale.
type BadgeSize uint8

const (
	BadgeMedium BadgeSize = iota
	BadgeSmall
	BadgeLarge
)

// BadgePlacement is the corner used by BadgeAnchor.
type BadgePlacement uint8

const (
	BadgeTopRight BadgePlacement = iota
	BadgeTopLeft
	BadgeBottomRight
	BadgeBottomLeft
)

// BadgeOptions configures a badge.
type BadgeOptions struct {
	Label       string
	Variant     BadgeVariant
	VariantFunc func() BadgeVariant
	Size        BadgeSize
	Icon        *ui.SVG
}

func badgeColors(c *ui.Context, v BadgeVariant) (bg, fg, border s.Color) {
	t := theme.ColorsFor(c)
	bg, fg, border = t.Primary, t.PrimaryForeground, s.Transparent
	switch v {
	case BadgeSecondary:
		return t.Secondary, t.SecondaryForeground, s.Transparent
	case BadgeOutline:
		return t.Background, t.Foreground, t.Input
	case BadgeError:
		return t.DangerSoft, t.DestructiveForeground, s.Transparent
	case BadgeInfo:
		return t.InfoSoft, t.InfoForeground, s.Transparent
	case BadgeSuccess:
		return t.SuccessSoft, t.SuccessForeground, s.Transparent
	case BadgeWarning:
		return t.WarningSoft, t.WarningForeground, s.Transparent
	case BadgeDestructive:
		return t.Destructive, s.RGB(255, 255, 255), s.Transparent
	}
	return bg, fg, border
}

// Badge renders a compact COSS status label with a size-dependent minimum.
func Badge(o BadgeOptions) ui.Element {
	c := ui.Current()
	minSize, radius := float32(theme.HeightBadgeMD), theme.RadiusScale().SM
	ts := theme.XS()
	ts.Weight = theme.WeightMedium
	switch o.Size {
	case BadgeSmall:
		minSize, radius = theme.HeightBadgeSM, 4
		ts = theme.TextStyle{Size: 10, LineHeight: 14, Weight: theme.WeightMedium}
	case BadgeLarge:
		minSize, radius = theme.HeightBadgeLG, theme.RadiusScale().SM
		ts = theme.SM()
		ts.Weight = theme.WeightMedium
	}
	padding := float32(3)
	if o.Size == BadgeLarge {
		padding = 5
	}
	m := theme.Motion()
	variantOf := func() BadgeVariant {
		if o.VariantFunc != nil {
			return o.VariantFunc()
		}
		return o.Variant
	}
	e := ui.Row().Style(
		s.NoShrink(true),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.AlignSelf(s.Start),
		s.MinHeight(theme.ScaleFor(c, minSize)),
		s.MinWidth(theme.ScaleFor(c, minSize)),
		s.Radius(radius),
		s.Gap(theme.Space(1)),
		s.Padding(0, padding, 0, padding),
		s.BorderWidth(theme.Hairline),
		s.BorderColor(func() s.Color { _, _, b := badgeColors(c, variantOf()); return b }),
		s.Background(func() s.Color { bg, _, _ := badgeColors(c, variantOf()); return bg }),
		s.TextColor(func() s.Color { _, fg, _ := badgeColors(c, variantOf()); return fg }),
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: m.State, Ease: m.Ease}, Colors: true}),
	).Label(o.Label)
	e.Children(func() {
		if o.Icon != nil {
			ui.Icon(o.Icon).Style(s.Width(theme.Scale(12)), s.Height(theme.Scale(12)), s.NoShrink(true), s.Opacity(0.8)).PassThrough(true)
		}
		style.Text(ui.Text(o.Label), ts).Style(s.SingleLine(true)).PassThrough(true)
	})
	return e
}

// BadgeAnchorOptions places a badge over caller content.
type BadgeAnchorOptions struct {
	Placement BadgePlacement
	Badge     BadgeOptions
}

// BadgeAnchor places a badge at one corner without changing the content's
// layout. The badge can extend beyond the box and follows ancestor clipping.
func BadgeAnchor(o BadgeAnchorOptions, body func()) ui.Element {
	content := ui.Box().Style(s.NoShrink(true), s.AlignSelf(s.Start))
	content.Children(func() {
		if body != nil {
			body()
		}
		size := float32(theme.HeightBadgeMD)
		switch o.Badge.Size {
		case BadgeSmall:
			size = theme.HeightBadgeSM
		case BadgeLarge:
			size = theme.HeightBadgeLG
		}
		over := theme.Scale(size) / 4
		var pos []s.Attr
		switch o.Placement {
		case BadgeTopLeft:
			pos = []s.Attr{s.Position(s.Absolute), s.Top(-over), s.Left(-over)}
		case BadgeBottomRight:
			pos = []s.Attr{s.Position(s.Absolute), s.Bottom(-over), s.Right(-over)}
		case BadgeBottomLeft:
			pos = []s.Attr{s.Position(s.Absolute), s.Bottom(-over), s.Left(-over)}
		default:
			pos = []s.Attr{s.Position(s.Absolute), s.Top(-over), s.Right(-over)}
		}
		Badge(o.Badge).Style(pos...).PassThrough(true)
	})
	return content
}
