package mygoui

import (
	"github.com/Cyenoch/mygoicons/lucide"
	style "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type ToastOptions struct {
	Style      []style.Attr
	RowStyle   []style.Attr
	Body       func(ui.Toast) Slot
	Action     Override
	Close      Override
	CloseLabel string
}

var (
	toastViewport = style.Of(style.Position(style.Absolute), style.InsetEnd(16), style.Bottom(16),
		style.Width(380), style.MaxWidth(style.Percent(90)), style.Gap(8))
	toastRow = style.Of(noticeFace, style.Padding(12), style.Gap(8),
		style.Shadow(style.BoxShadow{Y: 6, Blur: 18, Color: style.LightDark(light.Raised.Color, dark.Raised.Color)}))
	toastError  = style.Of(toastRow, style.BorderColor(style.Palette.Danger))
	toastAction = style.Of(buttonStyle, buttonSizes[Small], buttonFaces[Secondary])
	toastClose  = style.Of(buttonStyle, buttonFaces[Ghost], style.Size(28), style.Radius(8), style.TextColor(style.Palette.TextMuted))
)

func ToastStack(options ToastOptions) {
	if options.CloseLabel == "" {
		options.CloseLabel = "Dismiss"
	}
	if options.Close.Content.Render == nil {
		options.Close.Content.Render = func() ui.Element { return ui.Icon(lucide.X()).BaseStyle(style.Size(15)) }
	}
	ui.ToastViewportBase(func(viewport ui.Element) {
		viewport.BaseStyle(toastViewport).Style(options.Style...)
	}, func(parts ui.ToastParts) {
		face := toastRow
		if parts.Type == "error" {
			face = toastError
		}
		parts.Root.BaseStyle(face).Style(options.RowStyle...)
		var body Slot
		if options.Body != nil {
			body = options.Body(parts.Toast)
		}
		body.build(func() ui.Element { return noticeBody(parts.Title, parts.Description, noticeText) })
		if parts.Action != "" {
			labeled(parts.ActionButton().BaseStyle(toastAction), parts.Action, options.Action, nil)
		}
		labeled(parts.CloseButton().BaseStyle(toastClose), options.CloseLabel, options.Close, nil)
	})
}

type CopyOptions struct {
	Button           ButtonOptions
	Success, Failure string
	OnError          func(error)
}

func CopyButton(label string, text func() string, options CopyOptions) ui.Element {
	window := ui.Current()
	button := Button(label, options.Button)
	if options.Success == "" {
		options.Success = "Copied"
	}
	if options.Failure == "" {
		options.Failure = "Copy failed"
	}
	var toastID string
	var generation uint64
	return button.OnClick(func() {
		generation++
		attempt := generation
		window.WriteClipboardThen(text(), func(err error) {
			if !button.Valid() || attempt != generation {
				return
			}
			message := ui.Toast{ID: toastID, Title: options.Success}
			if err != nil {
				message.Title, message.Type = options.Failure, "error"
			}
			toastID = window.AddToast(message)
			if err != nil && options.OnError != nil {
				options.OnError(err)
			}
		})
	})
}
