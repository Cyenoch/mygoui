//go:build js && wasm

package gallery

import (
	"errors"
	"github.com/egoist/mygo/ui"
	"syscall/js"
)

func (v *iconStudio) zipButton() {}

func downloadSVG(name, source string) {
	if err := triggerDownload(name, source); err != nil {
		ui.Current().AddToast(ui.Toast{Title: "Download unavailable. Copy the SVG source.", Description: err.Error(), Type: "error"})
		return
	}
	ui.Current().AddToast(ui.Toast{Title: "Download requested for " + name})
}

func triggerDownload(name, source string) (err error) {
	defer browserError(&err)
	w := js.Global()
	a := w.Get("document").Call("createElement", "a")
	u := w.Get("URL")
	if a.Get("download").IsUndefined() || u.Get("createObjectURL").Type() != js.TypeFunction || w.Get("Blob").Type() != js.TypeFunction {
		return errors.New("SVG downloads unsupported")
	}
	blob := w.Get("Blob").New([]any{source}, map[string]any{"type": "image/svg+xml"})
	url := u.Call("createObjectURL", blob)
	defer u.Call("revokeObjectURL", url)
	a.Set("href", url)
	a.Set("download", name)
	a.Call("click")
	return nil
}
