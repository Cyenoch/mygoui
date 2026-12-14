package mygoui

import (
	"time"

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

type copyState uint8

const (
	copyIdle copyState = iota
	copySuccess
	copyError
)

type CopyOptions struct {
	// Button styles the copy trigger. Zero Variant defaults to Secondary;
	// zero ButtonOptions defaults to Secondary, Small.
	Button           ButtonOptions
	Success, Failure string
	OnError          func(error)
	NotifyToast      bool
	ResetAfter       time.Duration
}

func CopyButton(label string, text func() string, options CopyOptions) ui.Element {
	window := ui.Current()
	tokens := CurrentTokens()
	if options.Success == "" {
		options.Success = "Copied"
	}
	if options.Failure == "" {
		options.Failure = "Copy failed"
	}
	resetAfter := options.ResetAfter
	if resetAfter <= 0 {
		resetAfter = 2 * time.Second
	}

	btnOpts := options.Button
	if btnOpts.Variant == Primary && btnOpts.Size == Medium &&
		len(btnOpts.Override.Style) == 0 && btnOpts.Override.Leading == nil &&
		btnOpts.Override.Trailing == nil && btnOpts.Override.Content.Render == nil &&
		len(btnOpts.Override.Content.Style) == 0 {
		btnOpts.Size = Small
	}
	if btnOpts.Variant == Primary {
		btnOpts.Variant = Secondary
	}

	state := ui.NewSignal(copyIdle)
	displayLabel := ui.NewMemo(func() string {
		switch state.Get() {
		case copySuccess:
			return options.Success
		case copyError:
			return options.Failure
		default:
			return label
		}
	})

	if btnOpts.Override.Leading == nil {
		btnOpts.Override.Leading = func() {
			ui.Icon(func() *ui.SVG {
				switch state.Get() {
				case copySuccess:
					return lucide.Check()
				case copyError:
					return lucide.CircleAlert()
				default:
					return lucide.Copy()
				}
			}).BaseStyle(style.Size(16), style.NoShrink(true)).
				Style(style.TextColor(func() style.Color {
					t := tokens()
					switch state.Get() {
					case copySuccess:
						return t.Success
					case copyError:
						return t.Danger
					default:
						return style.Color{}
					}
				})).
				ContentTransition(ui.ContentTransition{Animation: defaults.Spring.Snappy})
		}
	}
	if label != "" && btnOpts.Override.Content.Render == nil {
		btnOpts.Override.Content.Render = func() ui.Element {
			return ui.Text(displayLabel).BaseStyle(style.NoWrap(true), style.MaxLines(1)).
				ContentTransition(ui.ContentTransition{Animation: defaults.Spring.Snappy})
		}
	} else if label == "" && btnOpts.Override.Content.Render == nil {
		btnOpts.Override.Style = append([]style.Attr{style.Size(ControlHeights.Small), style.Padding(0)}, btnOpts.Override.Style...)
	}

	button := Button(label, btnOpts)
	var toastID string
	var generation uint64
	var cancelTimer func()
	cancel := func() {
		if cancelTimer != nil {
			cancelTimer()
			cancelTimer = nil
		}
	}
	ui.OnCleanup(cancel)

	return button.OnClick(func() {
		generation++
		attempt := generation
		window.WriteClipboardThen(text(), func(err error) {
			if !button.Valid() || attempt != generation {
				return
			}
			cancel()
			if err != nil {
				state.Set(copyError)
				if options.OnError != nil {
					options.OnError(err)
				}
			} else {
				state.Set(copySuccess)
			}
			if options.NotifyToast {
				message := ui.Toast{ID: toastID, Title: options.Success}
				if err != nil {
					message.Title, message.Type = options.Failure, "error"
				}
				toastID = window.AddToast(message)
			}
			cancelTimer = window.After(resetAfter, func() {
				if button.Valid() && attempt == generation {
					state.Set(copyIdle)
				}
			})
		})
	})
}
