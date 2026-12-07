// Package style centralizes typography and state styling shared by components.
// It is internal so the public surface stays component-oriented.
package style

import (
	"github.com/Cyenoch/mygoui/theme"
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Text applies a theme type role to an element. Sizes, line boxes and letter
// spacing all follow the host text scale.
func Text(e ui.Element, s theme.TextStyle) ui.Element {
	c := ui.Current()
	attrs := []mygostyle.Attr{
		mygostyle.Font(func() string {
			if s.Mono {
				return theme.MonoFontFamily()
			}
			if s.Heading {
				return theme.HeadingFontFamily()
			}
			return theme.FontFamily()
		}),
		mygostyle.FontSize(func() float32 { return s.Size * theme.TextScaleFor(c) }),
		mygostyle.FixedLineHeight(func() float32 { return s.LineHeight * theme.TextScaleFor(c) }),
		mygostyle.FontWeight(mygostyle.Weight(s.Weight)),
	}
	if s.Tracking != 0 {
		attrs = append(attrs, mygostyle.LetterSpacing(func() float32 {
			return s.Tracking * s.Size * theme.TextScaleFor(c)
		}))
	}
	return e.Style(attrs...)
}

// BoxShadows converts theme shadows to native MyGo box shadows.
func BoxShadows(shadows []theme.Shadow) []mygostyle.BoxShadow {
	if len(shadows) == 0 {
		return nil
	}
	layers := make([]mygostyle.BoxShadow, len(shadows))
	for i, sh := range shadows {
		layers[i] = mygostyle.BoxShadow{
			X: sh.X, Y: sh.Y, Blur: sh.Blur, Spread: sh.Spread, Color: sh.Color, Inset: sh.Inset,
		}
	}
	return layers
}

// Shadow applies zero or more native drop-shadow layers.
func Shadow(e ui.Element, shadows []theme.Shadow) ui.Element {
	layers := BoxShadows(shadows)
	if len(layers) == 0 {
		return e
	}
	return e.Style(mygostyle.Shadow(layers))
}

// Disabled applies MyGo's disabled behavior: 50% opacity and no activation.
func Disabled(e ui.Element, disabled bool) ui.Element {
	if !disabled {
		return e
	}
	return e.Disabled(true)
}

// Background paints a rounded fill before children using native hover and
// pressed state styles. Zero alpha skips painting that state.
func Background(e ui.Element, radius float32, normal, hover, pressed mygostyle.Color) ui.Element {
	return e.Style(BackgroundAttr(radius, normal, hover, pressed))
}

// BackgroundAttr builds style attributes for a rounded background with optional
// hover and pressed fills.
func BackgroundAttr(radius float32, normal, hover, pressed mygostyle.Color) mygostyle.Attr {
	attrs := []mygostyle.Attr{
		mygostyle.Radius(radius),
		mygostyle.Overflow(mygostyle.Clip),
		mygostyle.Background(normal),
	}
	if hover.A != 0 {
		attrs = append(attrs, mygostyle.Hover(mygostyle.Background(hover)))
	}
	if pressed.A != 0 {
		attrs = append(attrs, mygostyle.Pressed(mygostyle.Background(pressed)))
	}
	return mygostyle.Of(attrs...)
}

// DynamicBackgroundAttr binds reactive normal, hover and pressed fills without
// reading dynamic values inside state wrappers.
func DynamicBackgroundAttr(colors func() (normal, hover, pressed mygostyle.Color)) mygostyle.Attr {
	return mygostyle.Dynamic(func() mygostyle.Attr {
		normal, hover, pressed := colors()
		attrs := []mygostyle.Attr{mygostyle.Background(normal)}
		if hover.A != 0 {
			attrs = append(attrs, mygostyle.Hover(mygostyle.Background(hover)))
		}
		if pressed.A != 0 {
			attrs = append(attrs, mygostyle.Pressed(mygostyle.Background(pressed)))
		}
		return mygostyle.Of(attrs...)
	})
}

// CornerFocusRing disables the outer ring and paints an inset focus ring along
// the per-corner box so joined controls do not clip at shared edges.
func CornerFocusRing(e ui.Element, corners [4]float32) ui.Element {
	return e.FocusRing(true).FocusRingOffset(-4)
}

// CornerFill uses the native per-corner background rather than a square
// child fill that depends on ancestor clipping.
func CornerFill(e ui.Element, gap float32, corners [4]float32,
	normal, hover, pressed mygostyle.Color, content, overlay func()) ui.Element {
	e = Background(e, 0, normal, hover, pressed).
		Style(mygostyle.Radius(corners[0], corners[1], corners[2], corners[3]))
	e = CornerFocusRing(e, corners)
	e.Children(func() {
		layer := ui.Row().Style(mygostyle.Gap(gap), mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center), mygostyle.NoShrink(true))
		if content != nil {
			layer.Children(content)
		}
		if overlay != nil {
			overlay()
		}
	})
	return e
}
