//go:build !js || !wasm

package gallery

import (
	"context"
	"runtime"
	"sync"

	"github.com/Cyenoch/mygoui/internal/gallery/iconmatch"
)

func (j *shapeJob) start() bool {
	ctx, cancel := context.WithCancel(context.Background())
	j.cancel = cancel
	workers := min(4, runtime.GOMAXPROCS(0))
	// One outstanding batch bounds both queued posts and work after cancellation.
	var dispatch func()
	dispatch = func() {
		n := min(len(j.pending), 192)
		indices := j.pending[:n]
		j.pending = j.pending[n:]
		descriptors := make([]iconmatch.Descriptor, n)
		go func() {
			var wg sync.WaitGroup
			for w := range min(n, workers) {
				wg.Go(func() {
					for k := w; k < n && ctx.Err() == nil; k += workers {
						descriptors[k] = j.describe(indices[k])
					}
				})
			}
			wg.Wait()
			if ctx.Err() != nil {
				return
			}
			j.window.Post(func() {
				if j.shapes.Peek().generation != j.generation || ctx.Err() != nil {
					return
				}
				j.index.Append(indices, descriptors)
				j.progress(true)
				if len(j.pending) > 0 {
					dispatch()
				}
			})
		}()
	}
	dispatch()
	return true
}
