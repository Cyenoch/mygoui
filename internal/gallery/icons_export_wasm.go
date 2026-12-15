//go:build js && wasm

package gallery

import (
	"errors"
	"strings"
	"syscall/js"

	"github.com/egoist/mygo/ui"
)

func (v *iconStudio) zipButton(iconBatch) {}

func downloadSVG(name, source string) {
	if err := triggerDownload(name, source); err != nil {
		ui.Current().AddToast(ui.Toast{Title: "Download unavailable", Description: err.Error(), Type: "error"})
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
		return errors.New("Downloads unsupported")
	}
	mime := "image/svg+xml"
	if strings.HasSuffix(name, ".json") {
		mime = "application/json"
	}
	blob := w.Get("Blob").New([]any{source}, map[string]any{"type": mime})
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
