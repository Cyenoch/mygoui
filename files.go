package mygoui

import (
	"github.com/egoist/mygo"
	style "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type FileDropOptions struct {
	Override Override
	Dialog   mygo.OpenDialogOptions
	// Pick runs off the UI thread and defaults to mygo.Dialog.Open.
	Pick func(mygo.OpenDialogOptions) ([]string, error)
}

var dropFace = style.Of(buttonStyle, buttonFaces[Secondary], style.MinHeight(96), style.Padding(16),
	style.Radius(12), style.BorderStyle(style.Dashed), style.Focused(style.BorderColor(style.Palette.Focus)))

// FileDropzone delivers dropped paths and picker results on the UI thread.
// Cancellation is silent. Dialog filters and selection limits do not apply to drops.
func FileDropzone(label string, receive func([]string, error), options FileDropOptions) ui.Element {
	window := ui.Current()
	if options.Pick == nil {
		options.Pick = mygo.Dialog.Open
	}
	over := ui.NewSignal(false)
	picking := ui.NewSignal(false)
	root := ui.ButtonBase().BaseStyle(dropFace).Style(style.When(over,
		style.BorderStyle(style.Solid), style.BorderColor(style.Palette.Focus)))
	zone := labeled(root, label, options.Override, nil).Busy(picking)
	zone.OnFileDragOver(over.Set).OnFileDrop(func(paths []string) { receive(paths, nil) })
	return zone.OnClick(func() {
		if picking.Peek() {
			return
		}
		picking.Set(true)
		go func() {
			paths, err := options.Pick(options.Dialog)
			window.Post(func() {
				if !zone.Valid() {
					return
				}
				picking.Set(false)
				if err != nil || len(paths) != 0 {
					receive(paths, err)
				}
			})
		}()
	})
}
