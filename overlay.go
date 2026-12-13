package mygoui

import (
	style "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type ModalOptions struct {
	Label         string
	Style         []style.Attr
	BackdropStyle []style.Attr
}

type PopoverOptions struct {
	Placement ui.Placement
	Style     []style.Attr
}

var (
	overlayFace = style.Of(surfaceFace, style.Padding(20), style.Gap(12), style.Overflow(style.Scroll),
		style.Shadow(style.BoxShadow{Y: 12, Blur: 32, Color: style.LightDark(light.Floating.Color, dark.Floating.Color)}))
	overlayMotion = ui.Animate(&ui.Transition{
		Animation: defaults.Spring.Smooth, Pose: true, Opacity: true,
		ExitDuration: defaults.Duration.Exit, ExitEase: defaults.Ease.Exit,
	})
	modalFace  = style.Of(overlayFace, overlayMotion, style.MaxWidth(style.Fill), style.MaxHeight(style.Fill))
	dialogFace = style.Of(modalFace, style.Width(440), style.Enter(style.Scale(.98), style.Opacity(0)), style.Exit(style.Opacity(0)))
	sheetFace  = style.Of(modalFace, style.Width(style.Fill), style.Radius(18, 18, 0, 0),
		style.Enter(style.Y(24), style.Opacity(0)), style.Exit(style.Y(16), style.Opacity(0)))
	drawerFace = style.Of(modalFace, style.Width(360), style.Height(style.Fill), style.Radius(0),
		style.Enter(style.Opacity(0)), style.Exit(style.Opacity(0)))
	scrim          = style.Background(style.RGB(0, 0, 0).Alpha(.32))
	dialogBackdrop = style.Of(scrim, style.Padding(16))
	sheetBackdrop  = style.Of(scrim, style.Justify(style.End))
	drawerBackdrop = style.Of(scrim, style.Align(style.End))
	popupFace      = style.Of(overlayFace, overlayMotion, style.Padding(14), style.Gap(8), style.Radius(12),
		style.Enter(style.Opacity(0), style.Scale(.98)), style.Exit(style.Opacity(0)))
	tipFace = style.Of(choiceRow, style.Padding(6, 10), style.Gap(6), style.Radius(8), style.MaxWidth(320),
		style.FontSize(12), style.Background(style.Palette.Inverse), style.TextColor(style.Palette.InverseText))
)

func modal(open *ui.Signal[bool], options ModalOptions, backdropFace, panelFace style.Attr, content func()) {
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		backdrop.Style(backdropFace).Style(options.BackdropStyle...)
		namedControl(panel.BaseStyle(panelFace), options.Label, options.Style)
		content()
	})
}

func Dialog(open *ui.Signal[bool], options ModalOptions, content func()) {
	modal(open, options, dialogBackdrop, dialogFace, content)
}

func Sheet(open *ui.Signal[bool], options ModalOptions, content func()) {
	modal(open, options, sheetBackdrop, sheetFace, content)
}

func Drawer(open *ui.Signal[bool], options ModalOptions, content func()) {
	modal(open, options, drawerBackdrop, drawerFace, content)
}

func AlertDialog[Title, Message ui.StringValue](open *ui.Signal[bool], title Title, message Message, buttons ...ui.AlertButton) {
	ui.AlertDialog(open, title, message, buttons...)
}

func popup(attrs []style.Attr, content func()) func(ui.Element) {
	return func(panel ui.Element) {
		panel.BaseStyle(popupFace).Style(attrs...)
		content()
	}
}

func Popover(anchor ui.Element, open *ui.Signal[bool], options PopoverOptions, content func()) {
	ui.PopoverBase(anchor, open, popup(options.Style, content), options.Placement)
}

func HoverCard(anchor ui.Element, options ui.PreviewCardOptions, content func(), attrs ...style.Attr) {
	ui.PreviewCardBase(anchor, popup(attrs, content), options)
}

func Tooltip[Text ui.StringValue](anchor ui.Element, text Text, override Override) {
	ui.TooltipBase(anchor, text, func(tip ui.Element) {
		labeled(tip.BaseStyle(tipFace), text, override, nil)
	})
}
