//go:build js && wasm

package gallery

import (
	"syscall/js"

	"github.com/egoist/mygo/ui"
)

func tabHistory() *browserHistory {
	w := js.Global()
	if !w.Get("top").Equal(w.Get("self")) {
		return nil
	}
	return &browserHistory{
		back: func() { w.Get("history").Call("back") },
		read: func() string { return w.Get("location").Get("hash").String() },
		write: func(hash string, replace bool) {
			method := "pushState"
			if replace {
				method = "replaceState"
			}
			w.Get("history").Call(method, nil, "", hash)
		},
		listen: func(onChange func()) {
			window := ui.Current()
			fn := js.FuncOf(func(js.Value, []js.Value) any { window.Post(onChange); return nil })
			w.Call("addEventListener", "popstate", fn)
			w.Call("addEventListener", "hashchange", fn)
			ui.OnCleanup(func() {
				w.Call("removeEventListener", "popstate", fn)
				w.Call("removeEventListener", "hashchange", fn)
				fn.Release()
			})
		},
	}
}
