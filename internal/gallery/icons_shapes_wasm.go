//go:build js && wasm

package gallery

import (
	_ "embed"
	"encoding/binary"
	"syscall/js"
	"time"

	"github.com/Cyenoch/mygoui/internal/gallery/iconmatch"
)

//go:embed icons_worker.js
var shapeSource string

func newShapeWorker() (worker, src js.Value, err error) {
	defer browserError(&err)
	g := js.Global()
	for _, name := range []string{"Worker", "OffscreenCanvas", "Path2D", "Blob"} {
		if g.Get(name).Type() != js.TypeFunction {
			return worker, src, nil
		}
	}
	blob := g.Get("Blob").New([]any{shapeSource}, map[string]any{"type": "application/javascript"})
	src = g.Get("URL").Call("createObjectURL", blob)
	worker = g.Get("Worker").New(src)
	return worker, src, nil
}

func workerIndices(value js.Value) []int {
	data := make([]byte, value.Length())
	js.CopyBytesToGo(data, value)
	ids := make([]int, len(data)/4)
	for i := range ids {
		ids[i] = int(binary.LittleEndian.Uint32(data[4*i:]))
	}
	return ids
}

func (j *shapeJob) start() bool {
	worker, src, err := newShapeWorker()
	// Worker construction can return before the browser fetches the script.
	revokeSrc := func() {
		if src.Truthy() {
			js.Global().Get("URL").Call("revokeObjectURL", src)
			src = js.Undefined()
		}
	}
	var message, failure js.Func
	var sent, fallback []int
	var reply js.Value
	closeWorker := func() {
		if !worker.Truthy() {
			return
		}
		worker.Set("onmessage", nil)
		worker.Set("onerror", nil)
		worker.Set("onmessageerror", nil)
		worker.Call("terminate")
		worker = js.Undefined()
		message.Release()
		failure.Release()
		revokeSrc()
	}
	j.cancel = closeWorker
	degrade := func() {
		closeWorker()
		fallback = append(fallback, sent...)
		sent = nil
		reply = js.Undefined()
	}
	if err != nil {
		revokeSrc()
	} else if worker.Truthy() {
		message = js.FuncOf(func(_ js.Value, args []js.Value) any {
			revokeSrc()
			reply = args[0].Get("data")
			return nil
		})
		failure = js.FuncOf(func(_ js.Value, args []js.Value) any {
			if len(args) > 0 {
				args[0].Call("preventDefault")
			}
			degrade()
			return nil
		})
		worker.Set("onmessage", message)
		worker.Set("onerror", failure)
		worker.Set("onmessageerror", failure)
	}
	j.step = func(deadline time.Time) {
		before := j.index.ReadyCount()
		if reply.Truthy() {
			ids := workerIndices(reply.Get("indices"))
			fallback = append(fallback, workerIndices(reply.Get("fallbackIndices"))...)
			raw := make([]byte, len(ids)*65)
			js.CopyBytesToGo(raw, reply.Get("descriptors"))
			descriptors := make([]iconmatch.Descriptor, len(ids))
			for k := range ids {
				descriptors[k] = iconmatch.Descriptor(raw[k*65:])
			}
			j.index.Append(ids, descriptors)
			sent = nil
			reply = js.Undefined()
		}
		for time.Now().Before(deadline) && (len(fallback) > 0 || !worker.Truthy() && len(j.pending) > 0) {
			queue := &fallback
			if len(fallback) == 0 {
				queue = &j.pending
			}
			i := (*queue)[0]
			*queue = (*queue)[1:]
			j.index.Append([]int{i}, []iconmatch.Descriptor{j.describe(i)})
		}
		if worker.Truthy() && len(sent) == 0 && len(j.pending) > 0 {
			batch := make([]any, 0, 256)
			for len(j.pending) > 0 && len(batch) < 256 && time.Now().Before(deadline) {
				i := j.pending[0]
				j.pending = j.pending[1:]
				d, e := j.pack.sanitized(j.ids[i])
				if e != nil {
					j.index.Append([]int{i}, []iconmatch.Descriptor{{}})
					continue
				}
				sent = append(sent, i)
				batch = append(batch, i, d.raw)
			}
			if len(sent) > 0 {
				if err := idbTry(func() { worker.Call("postMessage", batch) }); err != nil {
					degrade()
				}
			}
		}
		if j.index.ReadyCount() != before {
			j.progress(worker.Truthy())
		}
	}
	return worker.Truthy()
}
