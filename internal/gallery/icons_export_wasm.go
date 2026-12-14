//go:build js && wasm

package gallery

import (
	"errors"
	"syscall/js"

	"github.com/egoist/mygo/ui"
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
	if a.Get("download").IsUndefined() || u.Get("createObjectURL").Type() != js.TypeFunction || w.Get("Blob").Type() != js.TypeFunction || w.Get("setTimeout").Type() != js.TypeFunction {
		return errors.New("SVG downloads unsupported")
	}
	blob := w.Get("Blob").New([]any{source}, map[string]any{"type": "image/svg+xml"})
	url := u.Call("createObjectURL", blob)
	// A browser may start reading the Blob after click returns.
	var release js.Func
	release = js.FuncOf(func(js.Value, []js.Value) any {
		defer release.Release()
		u.Call("revokeObjectURL", url)
		return nil
	})
	scheduled := false
	defer func() {
		if !scheduled {
			release.Release()
			u.Call("revokeObjectURL", url)
		}
	}()
	a.Set("href", url)
	a.Set("download", name)
	a.Call("click")
	w.Call("setTimeout", release, 1000)
	scheduled = true
	return nil
}
