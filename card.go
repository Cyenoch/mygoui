package mygoui

import (
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SurfaceVariant selects a native container surface.
type SurfaceVariant uint8

const (
	SurfaceDefault SurfaceVariant = iota
	SurfaceSecondary
	SurfaceTertiary
	SurfaceTransparent
)

// SurfaceOptions customizes a native Surface. Padding and Radius default to
// zero so callers can compose their own layout.
type SurfaceOptions struct {
	Variant   SurfaceVariant
	Padding   float32
	Radius    float32
	FillWidth bool
	Label     string
}

// Surface paints a theme surface and exposes the matching foreground.
func Surface(o SurfaceOptions, body func()) ui.Element {
	c := ui.Current()
	surfaceColors := func() (bg, fg s.Color) {
		t := theme.ColorsFor(c)
		switch o.Variant {
		case SurfaceSecondary:
			return t.SurfaceSecondary, t.SurfaceSecondaryForeground
		case SurfaceTertiary:
			return t.SurfaceTertiary, t.SurfaceTertiaryForeground
		case SurfaceTransparent:
			return s.Transparent, t.Foreground
		default:
			return t.Surface, t.SurfaceForeground
		}
	}
	attrs := []s.Attr{
		s.MinWidth(0),
		s.Background(func() s.Color { bg, _ := surfaceColors(); return bg }),
		s.TextColor(func() s.Color { _, fg := surfaceColors(); return fg }),
	}
	if o.FillWidth {
		attrs = append(attrs, s.Width(s.Fill))
	}
	if o.Padding > 0 {
		attrs = append(attrs, s.Padding(o.Padding))
	}
	if o.Radius > 0 {
		attrs = append(attrs, s.Radius(o.Radius), s.Overflow(s.Clip))
	}
	e := ui.Column().Style(attrs...)
	if o.Label != "" {
		e.Label(o.Label)
	}
	return e.Children(body)
}

// CardVariant selects a card surface, including native theme extensions.
type CardVariant uint8

const (
	CardDefault CardVariant = iota
	CardSecondary
	CardTertiary
	CardTransparent
)

// CardOptions customizes a Card. OnClick makes the whole card a real
// native action without changing its visual variants.
type CardOptions struct {
	Variant CardVariant
	Label   string
	OnClick func()
}

// Card is a bordered rounded surface. Each section owns its padding.
func Card(o CardOptions, body func()) ui.Element {
	c := ui.Current()
	radius := theme.RadiusScale().XXL
	cardColors := func() (bg, fg s.Color) {
		t := theme.ColorsFor(c)
		switch o.Variant {
		case CardSecondary:
			return t.SurfaceSecondary, t.SurfaceSecondaryForeground
		case CardTertiary:
			return t.SurfaceTertiary, t.SurfaceTertiaryForeground
		case CardTransparent:
			return s.Transparent, t.Foreground
		default:
			return t.Surface, t.SurfaceForeground
		}
	}
	attrs := []s.Attr{
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Radius(radius),
		s.Overflow(s.Clip),
		s.BorderWidth(theme.Hairline),
		s.BorderColor(func() s.Color { return theme.ColorsFor(c).Border }),
		s.Background(func() s.Color { bg, _ := cardColors(); return bg }),
		s.TextColor(func() s.Color { _, fg := cardColors(); return fg }),
	}
	if o.Variant != CardTransparent {
		attrs = append(attrs, s.Shadow(func() []s.BoxShadow {
			return style.BoxShadows(theme.SurfaceShadows(c.Theme().Dark))
		}))
	}
	if o.OnClick != nil {
		attrs = append(attrs, s.Cursor(s.CursorPointer))
	}
	e := ui.Column().Style(attrs...)
	if o.OnClick != nil {
		e.Role(ui.RoleButton).Focusable().FocusRing(true).OnClick(o.OnClick)
	}
	if o.Label != "" {
		e.Label(o.Label)
	}
	return e.Children(body)
}

// CardHeader groups a title and description.
func CardHeader(body func()) ui.Element {
	return ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.Space(1.5)), s.Padding(theme.Space(6))).Children(body)
}

// CardTitle renders coss ui's 18 DIP semibold heading, a level-3 heading;
// set another with Level on the returned element.
func CardTitle(text string) ui.Element {
	c := ui.Current()
	ts := theme.LG()
	ts.LineHeight, ts.Weight, ts.Heading = 20, theme.WeightSemibold, true
	return style.Text(ui.Text(text), ts).Style(s.TextColor(func() s.Color { return theme.ColorsFor(c).Foreground })).
		Role(ui.RoleHeading).Level(3)
}

// CardDescription renders coss ui's 14/20 muted card description.
func CardDescription(text string) ui.Element {
	c := ui.Current()
	ts := theme.SM()
	ts.LineHeight = 20
	return style.Text(ui.Text(text), ts).Style(s.TextColor(func() s.Color { return theme.ColorsFor(c).Muted }))
}

// CardContent grows to fill the card, with horizontal padding and a 4 DIP gap.
// Standalone content can set vertical padding on the returned element.
func CardContent(body func()) ui.Element {
	return ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Grow(1), s.Gap(theme.Space(1)), s.Padding(0, theme.Space(6))).Children(body)
}

// CardFooter aligns actions in a wrapping row.
func CardFooter(body func()) ui.Element {
	return ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Wrap(true), s.Gap(theme.Space(2)), s.Padding(theme.Space(6))).Children(body)
}

// CardFrameOptions configures a framed group of cards and supporting content.
type CardFrameOptions struct {
	Label string
}

// CardFrame builds a muted, bordered container for cards and frame sections.
func CardFrame(o CardFrameOptions, body func()) ui.Element {
	c := ui.Current()
	e := ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Radius(theme.RadiusScale().XXL),
		s.Overflow(s.Clip),
		s.BorderWidth(theme.Hairline),
		s.BorderColor(func() s.Color { return theme.ColorsFor(c).Border }),
		s.Background(func() s.Color {
			t := theme.ColorsFor(c)
			return t.MutedBackground.Alpha(0.72).Over(t.Card)
		}),
		s.TextColor(func() s.Color { return theme.ColorsFor(c).CardForeground }),
		s.Shadow(func() []s.BoxShadow {
			return style.BoxShadows(theme.SurfaceShadows(c.Theme().Dark))
		}),
	).Label(o.Label)
	return e.Children(body)
}

// CardFrameHeader groups frame metadata above its cards.
func CardFrameHeader(body func()) ui.Element {
	return ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(theme.Space(4), theme.Space(6))).Children(body)
}

// CardFrameTitle renders a compact semibold frame title, as FrameTitle.
func CardFrameTitle(title string) ui.Element {
	return FrameTitle(title)
}

// CardFrameDescription renders secondary frame text.
func CardFrameDescription(text string) ui.Element {
	return FrameDescription(text)
}

// CardFrameFooter hosts frame-level content below its cards.
func CardFrameFooter(body func()) ui.Element {
	return ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Wrap(true), s.Gap(theme.Space(2)), s.Padding(theme.Space(4), theme.Space(6))).Children(body)
}
