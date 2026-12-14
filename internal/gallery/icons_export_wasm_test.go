//go:build js && wasm

package gallery

import (
	"syscall/js"
	"testing"
	"time"
)

func TestIconDownloadURLLifetime(t *testing.T) {
	w := js.Global()
	urls := w.Get("URL")
	replace := func(obj js.Value, key string, fn func(js.Value, []js.Value) any) {
		prev := obj.Get(key)
		cb := js.FuncOf(fn)
		obj.Set(key, cb)
		t.Cleanup(func() { obj.Set(key, prev); cb.Release() })
	}
	doc := w.Get("document")
	t.Cleanup(func() { w.Set("document", doc) })
	w.Set("document", map[string]any{})
	anchor := js.ValueOf(map[string]any{"download": ""})
	replace(w.Get("document"), "createElement", func(js.Value, []js.Value) any { return anchor })
	var clicked string
	revoked := make(chan string, 1)
	replace(anchor, "click", func(js.Value, []js.Value) any { clicked = anchor.Get("href").String(); return nil })
	replace(urls, "createObjectURL", func(js.Value, []js.Value) any { return "blob:icons" })
	replace(urls, "revokeObjectURL", func(_ js.Value, args []js.Value) any { revoked <- args[0].String(); return nil })
	if err := triggerDownload("icons.svg", "<svg/>"); err != nil {
		t.Fatal(err)
	}
	if clicked != "blob:icons" || len(revoked) != 0 {
		t.Fatalf("click %q, premature revoke count %d", clicked, len(revoked))
	}
	select {
	case url := <-revoked:
		if url != clicked {
			t.Fatalf("revoked %s, want %s", url, clicked)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("unreleased URL")
	}
}
