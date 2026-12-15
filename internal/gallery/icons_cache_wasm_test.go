//go:build js && wasm

package gallery

import (
	"bytes"
	"syscall/js"
	"testing"
)

func TestBrowserIconCache(t *testing.T) {
	if !js.Global().Get("indexedDB").Truthy() {
		t.Skip("requires browser IndexedDB")
	}
	key := "cache-test"
	b := []byte{0, 1, 2, 128, 255}
	if _, _, err := idbTransaction(writeEntry, key, b); err != nil {
		t.Fatal(err)
	}
	got, _, err := idbTransaction(readEntry, key, nil)
	if err != nil || !bytes.Equal(got, b) {
		t.Fatal(got, err)
	}
}
func TestUnavailableIconCache(t *testing.T) {
	if js.Global().Get("indexedDB").Truthy() {
		t.Skip("requires unavailable IndexedDB")
	}
	defer func() { memoryEntries = nil; accessOrder = nil }()
	if err := cacheWrite("example", []byte("data")); err == nil {
		t.Fatal("missing degradation warning")
	}
	got, err := cacheRead("example")
	if err != nil || string(got) != "data" {
		t.Fatal(got, err)
	}
}
