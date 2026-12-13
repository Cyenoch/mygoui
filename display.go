package mygoui

import (
	style "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type CardOptions struct {
	Style   []style.Attr
	Heading Override
	Footer  func()
}

var (
	surfaceFace = style.Of(style.Background(style.Palette.Surface), style.BorderWidth(1),
		style.BorderColor(style.Palette.Border), style.Radius(16), style.NoShrink(true))
	cardFace = style.Of(surfaceFace, style.Padding(20), style.Gap(16),
		style.Shadow(style.BoxShadow{Y: light.Resting.Y, Blur: light.Resting.Blur,
			Color: style.LightDark(light.Resting.Color, dark.Resting.Color)}))
	cardHeading  = style.Of(choiceRow, style.Gap(10), style.FontWeight(style.Semibold), style.FontSize(16))
	compactLabel = style.Of(choiceRow, style.AlignSelf(style.Start), style.Gap(4),
		style.FontSize(12), style.FontWeight(style.Medium), style.Padding(3, 8), style.Radius(7))
	badgeFace = style.Of(compactLabel, style.Radius(100), style.Background(style.Palette.Accent),
		style.TextColor(style.Palette.AccentText))
	tagLabelFace = style.Of(compactLabel, style.Background(style.Palette.SurfaceHover))
	keyFace      = style.Of(compactLabel, style.Padding(2, 6), style.Radius(5), style.BorderWidth(1, 1, 2, 1),
		style.Background(style.Palette.Surface), style.BorderColor(style.Palette.BorderStrong))
)

func Surface(content func(), attrs ...style.Attr) ui.Element {
	return ui.Column().BaseStyle(surfaceFace).Style(attrs...).Children(content)
}

func Card(title string, options CardOptions, content func()) ui.Element {
	return ui.Column().BaseStyle(cardFace).Style(options.Style...).Children(func() {
		labeled(ui.Row().BaseStyle(cardHeading), title, options.Heading, nil)
		content()
		if options.Footer != nil {
			options.Footer()
		}
	})
}

func Badge[Label ui.StringValue](label Label, override Override) ui.Element {
	return labeled(ui.Row().BaseStyle(badgeFace), label, override, nil)
}

func Tag[Label ui.StringValue](label Label, override Override) ui.Element {
	return labeled(ui.Row().BaseStyle(tagLabelFace), label, override, nil)
}

func Kbd(shortcut ui.KeyShortcut, override Override) ui.Element {
	return labeled(ui.Row().BaseStyle(keyFace), shortcut.String(), override, nil)
}

func Avatar(name string, image *ui.Bitmap, attrs ...style.Attr) ui.Element {
	return ui.Avatar(name, image).Style(attrs...)
}

func Separator(attrs ...style.Attr) ui.Element {
	return ui.Divider().Style(attrs...)
}
