//go:build js && wasm

package gallery

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"syscall/js"
	"time"
)

func fetchIconData(ctx context.Context, endpoint string, limit int) (r webResponse, err error) {
	defer browserError(&err)
	controller := js.Global().Get("AbortController").New()
	abort := func() { controller.Call("abort") }
	stop := context.AfterFunc(ctx, abort)
	defer stop()
	defer abort()
	opts := map[string]any{"mode": "cors", "credentials": "omit", "redirect": "error", "signal": controller.Get("signal")}
	if strings.HasPrefix(endpoint, indexSource) {
		opts["cache"] = "no-store"
	}
	resp, err := await(js.Global().Call("fetch", endpoint, opts))
	if err != nil {
		return r, err
	}
	r.status = resp.Get("status").Int()
	headers := resp.Get("headers")
	r.version = headers.Call("get", "x-jsd-version").String()
	r.retry = headers.Call("get", "Retry-After").String()
	if r.status != 200 {
		return r, nil
	}
	body := resp.Get("body")
	if !body.Truthy() {
		return r, errors.New("missing response stream")
	}
	reader := body.Call("getReader")
	for {
		chunk, e := await(reader.Call("read"))
		if e != nil {
			return r, e
		}
		if chunk.Get("done").Bool() {
			return r, nil
		}
		value := chunk.Get("value")
		offset := len(r.body)
		n := value.Length()
		if n > limit-offset {
			return r, errors.New("Iconify response exceeds limit")
		}
		r.body = append(r.body, make([]byte, n)...)
		js.CopyBytesToGo(r.body[offset:], value)
	}
}

// Value.Get/Set bypass the WASM exception bridge. Use Reflect for IDB
// properties whose getters or setters can throw, including request.result.
func idbGet(target js.Value, name string) js.Value {
	return js.Global().Get("Reflect").Call("get", target, name)
}

func idbTry(fn func()) (err error) {
	defer browserError(&err)
	fn()
	return nil
}

func idbError(target js.Value) error {
	return fmt.Errorf("IndexedDB: %s", js.Global().Get("String").Invoke(idbGet(target, "error")).String())
}

type idbPhase uint8

const (
	idbPending idbPhase = iota
	idbBlocked
	idbFinished
)

type idbListeners struct {
	phase  idbPhase
	remove []func()
	done   chan error
}

func (l *idbListeners) close() {
	removals := l.remove
	l.remove = nil
	for _, remove := range removals {
		remove()
	}
}

func (l *idbListeners) finish(err error) {
	previous := l.phase
	l.phase = idbFinished
	l.close()
	switch previous {
	case idbPending:
		l.done <- err
	case idbBlocked:
		if err != nil {
			js.Global().Get("console").Call("warn", err.Error())
		}
	}
}

func (l *idbListeners) on(target js.Value, event string, callback func()) {
	fn := js.FuncOf(func(js.Value, []js.Value) any {
		if l.phase != idbFinished {
			if err := idbTry(callback); err != nil {
				l.finish(err)
			}
		}
		return nil
	})
	set := func(value any) { js.Global().Get("Reflect").Call("set", target, event, value) }
	l.remove = append(l.remove, func() {
		defer fn.Release()
		if err := idbTry(func() { set(js.Null()) }); err != nil {
			js.Global().Get("console").Call("warn", err.Error())
		}
	})
	set(fn)
}

func (l *idbListeners) run(tx js.Value, callback func()) {
	if err := idbTry(callback); err != nil {
		abortErr := idbTry(func() { tx.Call("abort") })
		l.finish(errors.Join(err, abortErr))
	}
}

func openIDB() (db js.Value, err error) {
	defer browserError(&err)
	factory := idbGet(js.Global(), "indexedDB")
	if !factory.Truthy() {
		return db, errors.New("IndexedDB unavailable")
	}
	req := factory.Call("open", "mygoui.iconify", 1)
	// A blocked open cannot be cancelled. Leave its terminal handlers in place
	// to close a late connection, without holding a waiting goroutine.
	blocked := errors.New("IndexedDB blocked")
	listeners := idbListeners{done: make(chan error, 1)}
	defer func() {
		if err != blocked {
			listeners.close()
		}
	}()
	listeners.on(req, "onupgradeneeded", func() {
		listeners.run(idbGet(req, "transaction"), func() {
			idbGet(req, "result").Call("createObjectStore", "entries").Call("createIndex", "lastAccess", "lastAccess")
		})
	})
	listeners.on(req, "onblocked", func() {
		if listeners.phase != idbPending {
			return
		}
		js.Global().Get("Reflect").Call("set", req, "onblocked", js.Null())
		listeners.phase = idbBlocked
		listeners.done <- blocked
	})
	listeners.on(req, "onerror", func() { listeners.finish(idbError(req)) })
	listeners.on(req, "onsuccess", func() {
		if listeners.phase == idbBlocked {
			idbGet(req, "result").Call("close")
		}
		listeners.finish(nil)
	})
	if err = <-listeners.done; err != nil {
		return db, err
	}
	return idbGet(req, "result"), nil
}

type cacheOp uint8

const (
	readEntry cacheOp = iota
	writeEntry
	listEntries
	trimEntries
)

func idbTransaction(op cacheOp, key string, b []byte) (result []byte, keys []string, err error) {
	defer browserError(&err)
	db, err := openIDB()
	if err != nil {
		return nil, nil, err
	}
	defer db.Call("close")
	listeners := idbListeners{done: make(chan error, 1)}
	defer listeners.close()
	listeners.on(db, "onversionchange", func() { db.Call("close") })
	tx := db.Call("transaction", "entries", "readwrite")
	store := tx.Call("objectStore", "entries")
	listeners.on(tx, "oncomplete", func() { listeners.finish(nil) })
	listeners.on(tx, "onabort", func() { listeners.finish(idbError(tx)) })
	onSuccess := func(req js.Value, cb func(js.Value)) {
		listeners.on(req, "onsuccess", func() {
			listeners.run(tx, func() { cb(idbGet(req, "result")) })
		})
	}
	switch op {
	case readEntry:
		onSuccess(store.Call("get", key), func(row js.Value) {
			if !row.Truthy() || row.Type() != js.TypeObject {
				return
			}
			value := idbGet(row, "bytes")
			if !value.InstanceOf(js.Global().Get("Uint8Array")) || value.Length() > maxPack+cacheHeader {
				return
			}
			result = make([]byte, value.Length())
			js.CopyBytesToGo(result, value)
			js.Global().Get("Reflect").Call("set", row, "lastAccess", time.Now().UnixMilli())
			store.Call("put", row, key)
		})
	case listEntries:
		onSuccess(store.Call("getAllKeys"), func(rows js.Value) {
			for i := 0; i < rows.Length(); i++ {
				if p := rows.Index(i).String(); validPrefix(p) {
					keys = append(keys, p)
				}
			}
		})
	case trimEntries, writeEntry:
		used := len(b)
		if op == writeEntry {
			value := js.Global().Get("Uint8Array").New(len(b))
			js.CopyBytesToJS(value, b)
			store.Call("put", map[string]any{"bytes": value, "lastAccess": time.Now().UnixMilli()}, key)
		}
		onSuccess(store.Call("index", "lastAccess").Call("openCursor", js.Null(), "prev"), func(cursor js.Value) {
			if !cursor.Truthy() {
				return
			}
			if idbGet(cursor, "primaryKey").String() != key {
				value := idbGet(idbGet(cursor, "value"), "bytes")
				if value.InstanceOf(js.Global().Get("Uint8Array")) {
					used += value.Length()
				}
				if used > cacheBudget || op == trimEntries {
					cursor.Call("delete")
				}
			}
			cursor.Call("continue")
		})
	}
	err = <-listeners.done
	return result, keys, err
}

// The caller serializes IDB transactions and the bounded fallback under cacheMu.
var memoryEntries map[string][]byte
var accessOrder []string

func quotaExceeded(err error) bool {
	e, ok := errors.AsType[js.Error](err)
	return ok && e.Get("name").String() == "QuotaExceededError" || strings.Contains(err.Error(), "QuotaExceeded")
}
func webCache(op cacheOp, key string, b []byte) ([]byte, []string, error) {
	var warning error
	if memoryEntries == nil {
		data, keys, err := idbTransaction(op, key, b)
		if err != nil && op == writeEntry && quotaExceeded(err) {
			if _, _, e := idbTransaction(trimEntries, key, b); e == nil {
				data, keys, err = idbTransaction(op, key, b)
			}
		}
		// Only the lastAccess update can exhaust quota after a successful get.
		if err == nil || op == readEntry && data != nil && quotaExceeded(err) {
			return data, keys, nil
		}
		warning = err
		js.Global().Get("console").Call("warn", err.Error())
		memoryEntries = map[string][]byte{}
	}
	if op == listEntries {
		var keys []string
		for p := range memoryEntries {
			if validPrefix(p) {
				keys = append(keys, p)
			}
		}
		return nil, keys, warning
	}
	if op == writeEntry {
		memoryEntries[key] = b
	}
	if memoryEntries[key] != nil {
		accessOrder = append(slices.DeleteFunc(accessOrder, func(k string) bool { return k == key }), key)
	}
	used := 0
	for i := len(accessOrder) - 1; i >= 0; i-- {
		used += len(memoryEntries[accessOrder[i]])
		if used > cacheBudget {
			for _, k := range accessOrder[:i+1] {
				delete(memoryEntries, k)
			}
			accessOrder = accessOrder[i+1:]
			break
		}
	}
	return memoryEntries[key], nil, warning
}
func cacheRead(key string) ([]byte, error) {
	data, _, err := webCache(readEntry, key, nil)
	return data, err
}
func cacheWrite(key string, b []byte) error { _, _, err := webCache(writeEntry, key, b); return err }
func cachedPrefixes() ([]string, error) {
	_, keys, err := webCache(listEntries, "", nil)
	return keys, err
}
