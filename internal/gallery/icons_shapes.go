package gallery

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"time"

	"github.com/Cyenoch/mygoui/internal/gallery/iconmatch"
	"github.com/egoist/mygo/ui"
)

const sanitizerVersion = "svg-v1"

type shapePhase uint8

const (
	shapeCold shapePhase = iota
	shapeReading
	shapeIndexing
	shapeExpanding
	shapeReady
	shapePaused
	shapeFailed
)

type shapeState struct {
	phase       shapePhase
	generation  uint64
	index       *iconmatch.Index
	done        int
	usingWorker bool
	message     string
}

func (st shapeState) next(n shapeState) shapeState {
	if n.generation > st.generation {
		switch n.phase {
		case shapeCold, shapeReading:
			return n
		case shapePaused:
			if st.phase == shapeIndexing || st.phase == shapeExpanding {
				return n
			}
		}
	}
	if n.generation != st.generation {
		return st
	}
	switch st.phase {
	case shapeReading, shapePaused:
		if (n.phase == shapeIndexing || n.phase == shapeExpanding) && n.index != nil || n.phase == shapeFailed {
			return n
		}
	case shapeIndexing, shapeExpanding:
		if n.phase == shapeReady || n.phase == shapeFailed || n.phase == st.phase && n.done >= st.done {
			return n
		}
	}
	return st
}

func (c *iconIndex) describe(i int) iconmatch.Descriptor {
	d, err := c.pack.draw(c.ids[i])
	if err != nil {
		return iconmatch.Descriptor{}
	}
	pixels := iconmatch.Alpha(d.svg.Image(iconmatch.Side, iconmatch.Side, nil))
	return pixels.Describe()
}

// Only the UI thread commits batches. A cancelled producer may still have a Post queued.
type shapeJob struct {
	*iconStudio
	index      *iconmatch.Index
	generation uint64
	pending    []int
	cancel     func()
	step       func(time.Time)
	progress   func(bool)
}

func (j *shapeJob) prioritize() {
	if i, ok := j.byID[j.state.iconID.Peek()]; ok && !j.index.Ready(i) {
		if j.shapes.Peek().phase == shapeExpanding {
			j.index.Expand(i)
			return
		}
		for k, n := range j.pending {
			if n == i {
				j.pending[0], j.pending[k] = i, j.pending[0]
				break
			}
		}
	}
}

func (v *iconStudio) setupShapes() {
	v.shapes = ui.NewSignalFunc(shapeState{}, nil)
	var job *shapeJob
	var cacheKey string
	publish := func(st shapeState) { v.shapes.Set(v.shapes.Peek().next(st)) }
	loop := ui.OnFrame(func(ui.Frame) bool {
		if job == nil || job.step == nil {
			return false
		}
		job.step(time.Now().Add(2200 * time.Microsecond))
		return job != nil && job.step != nil
	})
	loop.Stop()
	stop := func() {
		loop.Stop()
		if job != nil && job.cancel != nil {
			job.cancel()
		}
		job = nil
	}
	ui.OnCleanup(func() { stop(); publish(shapeState{generation: v.shapes.Peek().generation + 1}) })
	v.pauseShapes = func() {
		st := v.shapes.Peek()
		if st.phase != shapeIndexing && st.phase != shapeExpanding {
			return
		}
		stop()
		st.phase = shapePaused
		st.usingWorker = false
		st.generation++
		st.done = st.index.ReadyCount()
		publish(st)
	}
	begin := func(idx *iconmatch.Index) {
		st := v.shapes.Peek()
		st.index = idx
		j := &shapeJob{iconStudio: v, index: idx, generation: st.generation}
		job = j
		var last time.Time
		j.progress = func(worker bool) {
			if job != j {
				return
			}
			done := idx.ReadyCount()
			if done == len(v.ids) {
				stop()
				st.phase = shapeReady
				if idx.Skipped() == done {
					st.phase, st.message = shapeFailed, "No drawable icons in this collection"
				} else if cacheKey != "" {
					go v.saveShapes(cacheKey, idx.Bytes(), st.generation)
				}
			} else if st.done > 0 && time.Since(last) < 180*time.Millisecond && st.usingWorker == worker {
				return
			}
			st.done, st.usingWorker = done, worker && st.phase == shapeIndexing
			last = time.Now()
			publish(st)
		}
		if cacheKey == "" {
			st.phase = shapeExpanding
			if i, ok := v.byID[v.state.iconID.Peek()]; ok {
				idx.Expand(i)
			}
			j.step = func(deadline time.Time) {
				for !idx.Step(12) && time.Now().Before(deadline) {
				}
				j.progress(false)
			}
		} else {
			st.phase = shapeIndexing
			j.pending = make([]int, 0, len(v.ids)-idx.ReadyCount())
			for i := range v.ids {
				if !idx.Ready(i) {
					j.pending = append(j.pending, i)
				}
			}
			j.prioritize()
			st.usingWorker = j.start()
		}
		publish(st)
		if j.step != nil {
			loop.Start()
		}
	}
	v.startShapes = func() {
		st := v.shapes.Peek()
		switch st.phase {
		case shapePaused:
			begin(st.index)
			return
		case shapeCold, shapeFailed:
		default:
			return
		}
		st = shapeState{phase: shapeReading, generation: st.generation + 1}
		publish(st)
		loaded := func(idx *iconmatch.Index, err error) {
			if st.generation != v.shapes.Peek().generation {
				return
			}
			if err != nil {
				st.phase, st.message = shapeFailed, err.Error()
				publish(st)
				return
			}
			begin(idx)
		}
		if v.pack == nil {
			v.loadShapes(loaded)
			return
		}
		if len(v.ids) == 0 {
			loaded(nil, fmt.Errorf("Empty collection"))
			return
		}
		digest := v.shapeDigest()
		go func() {
			data, _, err := cached("shapes." + digest)
			v.window.Post(func() {
				if st.generation != v.shapes.Peek().generation {
					return
				}
				if err == nil && data != nil {
					if idx, e := iconmatch.Open(data, len(v.ids), digest); e == nil {
						go v.saveShapeIDs(digest, st.generation)
						cacheKey = ""
						begin(idx)
						return
					}
				}
				cacheKey = "shapes." + digest
				begin(iconmatch.NewDynamic(len(v.ids), digest))
			})
		}()
	}
	ui.Watch(func() bool { return v.sketching() || v.state.iconID.Get() != "" }, func(needed, _ bool) {
		if needed && v.shapes.Peek().phase == shapeCold {
			v.startShapes()
		}
	})
	ui.Watch(v.state.iconID.Get, func(id, _ string) {
		if job != nil && id != "" {
			job.prioritize()
		}
	})
}

func (c *iconIndex) shapeDigest() string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(sanitizerVersion+"\n"+c.prefix+"\n"+c.digest+"\n"+strings.Join(c.ids, "\n"))))
}

func (v *iconStudio) saveShapes(key string, data []byte, generation uint64) {
	cacheMu.Lock()
	err := cacheWrite(key, cacheBytes(data, time.Now()))
	cacheMu.Unlock()
	if err == nil {
		v.saveShapeIDs(strings.TrimPrefix(key, "shapes."), generation)
		return
	}
	v.shapeCacheError(err, generation)
}

// The overview needs only canonical names and descriptors, even for large SVG packs.
func (v *iconStudio) saveShapeIDs(digest string, generation uint64) {
	key := "ids." + v.prefix
	if b, _, err := cached(key); err == nil && len(b) > 64 && string(b[:64]) == digest {
		return
	}
	b := []byte(digest + "\n" + strings.Join(v.ids, "\n"))
	cacheMu.Lock()
	err := cacheWrite(key, cacheBytes(b, time.Now()))
	cacheMu.Unlock()
	v.shapeCacheError(err, generation)
}

func (v *iconStudio) shapeCacheError(err error, generation uint64) {
	if err != nil {
		v.window.Post(func() {
			if v.shapes.Peek().generation == generation {
				v.window.AddToast(ui.Toast{Title: "Shape cache unavailable", Description: err.Error(), Type: "error"})
			}
		})
	}
}
