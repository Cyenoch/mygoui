//go:build js && wasm

package gallery

import (
	"bytes"
	"strings"
	"syscall/js"
	"testing"
)

func isolateAssetCache(t *testing.T) {
	if !js.Global().Get("indexedDB").Truthy() {
		t.Skip("requires browser IndexedDB")
	}
}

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

// Exercise the browser boundary with the same fault sequences in Node and Chrome.
func mockIDB(t *testing.T, setup string) js.Value {
	t.Helper()
	global := js.Global()
	object := global.Get("Object")
	previous := object.Call("getOwnPropertyDescriptor", global, "indexedDB")
	factory := global.Get("Function").New(setup).Invoke()
	object.Call("defineProperty", global, "indexedDB", map[string]any{"configurable": true, "value": factory})
	t.Cleanup(func() {
		if previous.IsUndefined() {
			global.Delete("indexedDB")
		} else {
			object.Call("defineProperty", global, "indexedDB", previous)
		}
	})
	return factory
}

func TestIDBOpenError(t *testing.T) {
	f := mockIDB(t, `const req={error:new DOMException('denied','SecurityError')};
 return {req,open(){queueMicrotask(()=>req.onerror());return req}}`)
	_, err := openIDB()
	if err == nil || !strings.Contains(err.Error(), "SecurityError: denied") {
		t.Fatal(err)
	}
	assertDetached(t, f.Get("req"))
}

func assertDetached(t *testing.T, target js.Value) {
	t.Helper()
	keys := js.Global().Get("Object").Call("keys", target)
	for i := 0; i < keys.Length(); i++ {
		name := keys.Index(i).String()
		if strings.HasPrefix(name, "on") && target.Get(name).Truthy() {
			t.Errorf("still attached: %s", name)
		}
	}
}

func TestIDBInterruptedRegistration(t *testing.T) {
	f := mockIDB(t, `const req={set onerror(v){throw new Error('install failed')}}; return {req,open(){return req}}`)
	if _, err := openIDB(); err == nil || !strings.Contains(err.Error(), "install failed") {
		t.Fatal(err)
	}
	assertDetached(t, f.Get("req"))
}

func TestIDBBlockedThenSuccess(t *testing.T) {
	f := mockIDB(t, `const req={result:{close(){req.closed=true; throw new Error('close failed')}}};
 return {req,open(){queueMicrotask(()=>req.onblocked());return req}}`)
	if _, err := openIDB(); err == nil || !strings.Contains(err.Error(), "blocked") {
		t.Fatal(err)
	}
	req := f.Get("req")
	if req.Get("onblocked").Truthy() {
		t.Fatal("blocked handler still attached")
	}
	req.Call("onsuccess")
	if !req.Get("closed").Truthy() {
		t.Fatal("late connection left open")
	}
	assertDetached(t, req)
}

func TestIDBUpgradeAbortFailure(t *testing.T) {
	f := mockIDB(t, `const req={result:{createObjectStore(){throw new Error('upgrade failed')}},transaction:{abort(){throw new Error('abort failed')}}};
 return {req,open(){queueMicrotask(()=>req.onupgradeneeded());return req}}`)
	if _, err := openIDB(); err == nil || !strings.Contains(err.Error(), "upgrade failed") {
		t.Fatal(err)
	}
	assertDetached(t, f.Get("req"))
}

func TestIDBReadAbortFailure(t *testing.T) {
	f := mockIDB(t, `const read={get result(){throw new Error('read failed')}};
 const tx={abort(){throw new Error('abort failed')},objectStore(){return {get(){return read}}}};
 const db={close(){},transaction(){queueMicrotask(()=>read.onsuccess());return tx}};
 const req={result:db}; return {req,tx,read,db,open(){queueMicrotask(()=>req.onsuccess());return req}}`)
	_, _, err := idbTransaction(readEntry, "test", nil)
	if err == nil || !strings.Contains(err.Error(), "read failed") || !strings.Contains(err.Error(), "abort failed") {
		t.Fatal(err)
	}
	for _, key := range []string{"req", "tx", "read", "db"} {
		assertDetached(t, f.Get(key))
	}
}

func TestIDBFullCacheHit(t *testing.T) {
	defer func() { memoryEntries = nil; accessOrder = nil }()
	f := mockIDB(t, `const read={result:{bytes:new Uint8Array([42])}};
 const tx={error:new DOMException('full','QuotaExceededError'),objectStore(){return {get(){return read},put(){queueMicrotask(()=>tx.onabort())}}}};
 const db={close(){},transaction(){queueMicrotask(()=>read.onsuccess());return tx}};
 const req={result:db}; return {req,tx,read,db,open(){queueMicrotask(()=>req.onsuccess());return req}}`)
	got, err := cacheRead("test")
	if err != nil || !bytes.Equal(got, []byte{42}) || memoryEntries != nil {
		t.Fatal(got, err)
	}
	for _, key := range []string{"req", "tx", "read", "db"} {
		assertDetached(t, f.Get(key))
	}
}
