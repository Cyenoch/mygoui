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
	resp, err := await(js.Global().Call("fetch", endpoint, map[string]any{"mode": "cors", "credentials": "omit", "redirect": "error", "signal": controller.Get("signal")}))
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

type idbListeners []func()

func (l *idbListeners) close() {
	for _, remove := range *l {
		remove()
	}
}
func (l *idbListeners) on(target js.Value, event string, callback func()) {
	fn := js.FuncOf(func(js.Value, []js.Value) any { callback(); return nil })
	*l = append(*l, func() { target.Set(event, js.Null()); fn.Release() })
	target.Set(event, fn)
}
func openIDB() (db js.Value, err error) {
	defer browserError(&err)
	factory := js.Global().Get("Reflect").Call("get", js.Global(), "indexedDB")
	if !factory.Truthy() {
		return db, errors.New("IndexedDB unavailable")
	}
	req := factory.Call("open", "mygoui.iconify", 1)
	var listeners idbListeners
	blocked := errors.New("IndexedDB blocked")
	done := make(chan error, 1)
	listeners.on(req, "onupgradeneeded", func() {
		var failure error
		defer func() {
			if failure != nil {
				req.Get("transaction").Call("abort")
			}
		}()
		defer browserError(&failure)
		req.Get("result").Call("createObjectStore", "entries").Call("createIndex", "lastAccess", "lastAccess")
	})
	listeners.on(req, "onblocked", func() { done <- blocked; req.Set("onblocked", js.Null()) })
	listeners.on(req, "onerror", func() { listeners.close(); done <- errors.New(req.Get("error").String()) })
	listeners.on(req, "onsuccess", func() { listeners.close(); done <- nil })
	if err = <-done; err != nil {
		if err == blocked {
			go func() {
				if <-done == nil {
					req.Get("result").Call("close")
				}
			}()
		}
		return db, err
	}
	return req.Get("result"), nil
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
	var listeners idbListeners
	defer listeners.close()
	listeners.on(db, "onversionchange", func() { db.Call("close") })
	tx := db.Call("transaction", "entries", "readwrite")
	store := tx.Call("objectStore", "entries")
	done := make(chan error, 1)
	listeners.on(tx, "oncomplete", func() { done <- nil })
	listeners.on(tx, "onabort", func() {
		done <- fmt.Errorf("IndexedDB: %s", js.Global().Get("String").Invoke(tx.Get("error")).String())
	})
	onSuccess := func(req js.Value, cb func(js.Value)) {
		listeners.on(req, "onsuccess", func() {
			var e error
			defer func() {
				if e != nil {
					tx.Call("abort")
				}
			}()
			defer browserError(&e)
			cb(req.Get("result"))
		})
	}
	switch op {
	case readEntry:
		onSuccess(store.Call("get", key), func(row js.Value) {
			if !row.Truthy() || row.Type() != js.TypeObject {
				return
			}
			value := row.Get("bytes")
			if !value.InstanceOf(js.Global().Get("Uint8Array")) || value.Length() > maxPack+cacheHeader {
				return
			}
			result = make([]byte, value.Length())
			js.CopyBytesToGo(result, value)
			row.Set("lastAccess", time.Now().UnixMilli())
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
			if cursor.Get("primaryKey").String() != key {
				value := cursor.Get("value").Get("bytes")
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
	err = <-done
	return result, keys, err
}

// The caller serializes IDB transactions and the bounded fallback under cacheMu.
var memoryEntries map[string][]byte
var accessOrder []string

func webCache(op cacheOp, key string, b []byte) ([]byte, []string, error) {
	var warning error
	if memoryEntries == nil {
		data, keys, err := idbTransaction(op, key, b)
		if err != nil && op == writeEntry && strings.Contains(err.Error(), "QuotaExceeded") {
			if _, _, e := idbTransaction(trimEntries, key, b); e == nil {
				data, keys, err = idbTransaction(op, key, b)
			}
		}
		if err == nil {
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
