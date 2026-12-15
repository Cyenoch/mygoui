package gallery

import (
	"crypto/sha256"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/Cyenoch/mygoui/internal/gallery/iconmatch"
	"github.com/egoist/mygo/ui"
)

const maxShapes = 4000
const sanitizerVersion = "svg-v1"

type shapePhase uint8

const (
	shapeCold shapePhase = iota
	shapeReading
	shapeRasterizing
	shapeExpanding
	shapeReady
	shapeTooLarge
	shapeFailed
)

type shapeState struct {
	phase           shapePhase
	generation      uint64
	ids             []string
	index           *iconmatch.Index
	offset, skipped int
	message         string
}

func (st shapeState) next(next shapeState) shapeState {
	if next.generation > st.generation {
		switch next.phase {
		case shapeCold, shapeReading, shapeTooLarge:
			return next
		}
	}
	if next.generation != st.generation {
		return st
	}
	switch st.phase {
	case shapeReading:
		if next.phase == shapeRasterizing || next.phase == shapeFailed || next.phase == shapeExpanding && next.index != nil {
			return next
		}
	case shapeRasterizing:
		if next.phase == shapeRasterizing && next.offset > st.offset || next.phase == shapeExpanding && next.index != nil || next.phase == shapeFailed {
			return next
		}
	case shapeExpanding:
		if next.phase == shapeReady || next.phase == shapeExpanding && next.offset > st.offset {
			return next
		}
	}
	return st
}

func (v *iconStudio) setupShapes() {
	v.shapes = ui.NewSignalFunc(shapeState{}, nil)
	var data []byte
	var digest string
	var last time.Time
	var current shapeState
	publish := func(st shapeState) {
		current = v.shapes.Peek().next(st)
		v.shapes.Set(current)
	}
	expand := func(st shapeState, index *iconmatch.Index, err error) {
		if err != nil {
			st.phase, st.message = shapeFailed, err.Error()
		} else {
			st.phase, st.index, st.offset = shapeExpanding, index, 0
		}
		publish(st)
	}
	loop := ui.OnFrame(func(ui.Frame) bool {
		st := &current
		start := time.Now()
		switch st.phase {
		case shapeRasterizing:
			for n := 0; n < 32 && st.offset < len(st.ids); n++ {
				var descriptor iconmatch.Descriptor
				if d, err := v.pack.draw(st.ids[st.offset]); err == nil {
					pixels := iconmatch.Alpha(d.svg.Image(iconmatch.Side, iconmatch.Side, nil))
					descriptor = pixels.Describe()
				}
				if descriptor == (iconmatch.Descriptor{}) {
					st.skipped++
				}
				data = append(data, descriptor[:]...)
				st.offset++
				if time.Since(start) >= 2500*time.Microsecond {
					break
				}
			}
			if st.offset == len(st.ids) {
				if st.skipped == len(st.ids) {
					st.phase, st.message = shapeFailed, "No drawable icons in this selection"
					publish(*st)
					return false
				}
				idx, err := iconmatch.Open(data, len(st.ids), digest)
				expand(*st, idx, err)
				if err != nil {
					return false
				}
				go v.saveShapes("shapes."+digest, data, st.generation)
				return true
			}
		case shapeExpanding:
			for {
				if st.index.Step(12) {
					st.skipped = st.index.Skipped()
					st.phase = shapeReady
					st.offset = len(st.ids)
					publish(*st)
					return false
				}
				st.offset += 12
				if time.Since(start) >= 2*time.Millisecond {
					break
				}
			}
		default:
			return false
		}
		if v.pack != nil && time.Since(last) >= 80*time.Millisecond {
			last = time.Now()
			st.message = fmt.Sprintf("Indexing shapes %s / %s…", formatIntComma(st.offset), formatIntComma(len(st.ids)))
			publish(*st)
		}
		return true
	})
	loop.Stop()
	stop := func() { loop.Stop(); data = nil; publish(shapeState{generation: v.shapes.Peek().generation + 1}) }
	ui.OnCleanup(stop)
	v.startShapes = func() {
		stop()
		st := shapeState{phase: shapeReading, generation: v.shapes.Peek().generation + 1, ids: v.ids}
		if v.pack != nil {
			st.ids = v.results.Peek().ids
		}
		if len(st.ids) > maxShapes {
			st.phase = shapeTooLarge
			st.message = "Collection has " + formatIntComma(len(st.ids)) + " icons — filter by category, variant, or keyword to ≤ 4,000 to enable Draw to Match"
			publish(st)
			return
		}
		publish(st)
		if v.pack == nil {
			v.loadShapes(func(idx *iconmatch.Index, err error) {
				if st.generation == v.shapes.Peek().generation {
					expand(st, idx, err)
					if err == nil {
						loop.Start()
					}
				}
			})
			return
		}
		if len(st.ids) == 0 {
			st.phase = shapeFailed
			st.message = "No matching icons"
			publish(st)
			return
		}
		digest = fmt.Sprintf("%x", sha256.Sum256([]byte(sanitizerVersion+"\n"+v.prefix+"\n"+v.digest+"\n"+strings.Join(st.ids, "\n"))))
		go func(hash string) {
			cachedData, _, err := cached("shapes." + hash)
			v.window.Post(func() {
				if st.generation != v.shapes.Peek().generation {
					return
				}
				if err == nil && cachedData != nil {
					if idx, e := iconmatch.Open(cachedData, len(st.ids), hash); e == nil {
						expand(st, idx, nil)
						loop.Start()
						return
					}
				}
				data = slices.Grow(iconmatch.Header(len(st.ids), hash), len(st.ids)*len(iconmatch.Descriptor{}))
				st.phase = shapeRasterizing
				publish(st)
				loop.Start()
			})
		}(digest)
	}
	if v.pack == nil {
		ui.Watch(func() bool { return v.sketching() || v.state.iconID.Get() != "" }, func(needed, _ bool) {
			if needed && v.shapes.Peek().phase == shapeCold {
				v.startShapes()
			}
		})
		return
	}
	ui.Watch(v.panel.Get, func(panel, prev iconPanel) {
		if panel == drawIcons {
			v.startShapes()
		} else if prev == drawIcons {
			stop()
		}
	})
	ui.WatchFunc(func() []string { return v.results.Get().ids }, func(_, prev []string) {
		if prev != nil && v.shapes.Peek().phase != shapeCold {
			v.startShapes()
		}
	}, slices.Equal)
	ui.Watch(v.state.iconID.Get, func(id, _ string) {
		if id == "" && v.panel.Peek() != drawIcons && v.shapes.Peek().phase != shapeCold {
			stop()
		}
	})
}

func (v *iconStudio) saveShapes(key string, data []byte, generation uint64) {
	cacheMu.Lock()
	err := cacheWrite(key, cacheBytes(data, time.Now()))
	cacheMu.Unlock()
	if err != nil {
		v.window.Post(func() {
			if v.shapes.Peek().generation == generation {
				v.window.AddToast(ui.Toast{Title: "Shape cache unavailable", Description: err.Error(), Type: "error"})
			}
		})
	}
}
