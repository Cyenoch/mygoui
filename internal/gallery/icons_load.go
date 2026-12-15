package gallery

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"
)

type loadPhase uint8

const (
	cold loadPhase = iota
	reading
	fetching
	refreshing
	ready
	stale
	failed
)

type snapshot struct {
	directory map[string]collectionInfo
	index     *iconIndex
	hits      []IconKey
}
type loadState struct {
	phase loadPhase
	key   string
	g     uint64
	data  *snapshot
	err   error
}
type loadEvent loadState

func (s loadState) next(e loadEvent) loadState {
	if e.phase == reading && e.g > s.g {
		return loadState{key: e.key, g: e.g, phase: reading}
	}
	if e.g != s.g || e.key != s.key {
		return s
	}
	switch s.phase {
	case reading:
		if e.phase == fetching || e.phase == refreshing && e.data != nil || e.phase == ready && e.data != nil {
			return loadState(e)
		}
	case fetching, refreshing:
		if e.phase == ready && e.data != nil {
			return loadState(e)
		}
		if e.phase == failed && e.err != nil {
			if s.phase == refreshing {
				e.phase = stale
				e.data = s.data
			}
			return loadState(e)
		}
	}
	return s
}
func cacheTTL(key string) time.Duration {
	if key == overview {
		return 24 * time.Hour
	}
	return 7 * 24 * time.Hour
}
func decodeSnapshot(key string, b []byte) (*snapshot, error) {
	if key != overview {
		p, err := decodePack(key, b)
		if err != nil {
			return nil, err
		}
		if len(p.NotFound) != 0 {
			return nil, errors.New("incomplete collection")
		}
		index := p.index()
		index.digest = fmt.Sprintf("%x", sha256.Sum256(b))
		return &snapshot{index: index}, nil
	}
	var entries map[string]collectionInfo
	if len(b) > maxDirectory || json.Unmarshal(b, &entries) != nil || len(entries) == 0 || len(entries) > 2048 {
		return nil, errors.New("invalid Iconify directory")
	}
	for prefix, info := range entries {
		if !validPrefix(prefix) || info.Name == "" || !info.valid() {
			return nil, errors.New("invalid collection metadata")
		}
		for _, id := range info.Samples {
			if !validID(id) {
				return nil, errors.New("invalid collection sample")
			}
		}
		if info.Hidden {
			delete(entries, prefix)
		}
	}
	return &snapshot{directory: entries}, nil
}

const cacheBudget = 64 << 20
const cacheHeader = 40

var cacheMu sync.Mutex

func cacheBytes(data []byte, now time.Time) []byte {
	b := make([]byte, cacheHeader+len(data))
	binary.BigEndian.PutUint64(b[32:], uint64(now.UnixNano()))
	copy(b[cacheHeader:], data)
	sum := sha256.Sum256(b[32:])
	copy(b, sum[:])
	return b
}
func cached(key string) ([]byte, time.Time, error) {
	cacheMu.Lock()
	defer cacheMu.Unlock()
	b, err := cacheRead(key)
	if err != nil || b == nil {
		return nil, time.Time{}, err
	}
	if len(b) < cacheHeader || sha256.Sum256(b[32:]) != [32]byte(b[:32]) {
		return nil, time.Time{}, errors.New("corrupt Iconify cache")
	}
	return b[cacheHeader:], time.Unix(0, int64(binary.BigEndian.Uint64(b[32:]))), nil
}

// Persistence is optional after verification. Cancellation still invalidates the result.
func cacheDownload(ctx context.Context, key string, data []byte) error {
	cacheMu.Lock()
	defer cacheMu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := cacheWrite(key, cacheBytes(data, time.Now())); err != nil {
		fmt.Printf("icon cache write: %v\n", err)
	}
	return ctx.Err()
}
func loadCollection(ctx context.Context, key string, emit func(loadEvent)) {
	b, stamp, err := cached(key)
	if err == nil && b != nil {
		var data *snapshot
		data, err = decodeSnapshot(key, b)
		if err == nil {
			if time.Since(stamp) < cacheTTL(key) {
				emit(loadEvent{phase: ready, data: data})
				return
			}
			emit(loadEvent{phase: refreshing, data: data})
		}
	}
	if err != nil || b == nil {
		emit(loadEvent{phase: fetching})
	}
	if ctx.Err() != nil {
		return
	}
	fetched := time.Now()
	b, err = remote.fetch(ctx, key)
	var data *snapshot
	if err == nil {
		data, err = decodeSnapshot(key, b)
	}
	if err != nil {
		if key == overview && ctx.Err() == nil {
			cacheMu.Lock()
			prefixes, listErr := cachedPrefixes()
			cacheMu.Unlock()
			if listErr == nil && len(prefixes) > 0 {
				directory := map[string]collectionInfo{}
				for _, prefix := range prefixes {
					directory[prefix] = collectionInfo{Name: prefix, Category: "Cached"}
				}
				emit(loadEvent{phase: failed, err: err, data: &snapshot{directory: directory}})
				return
			}
		}
		emit(loadEvent{phase: failed, err: err})
		return
	}
	cacheMu.Lock()
	if ctx.Err() == nil {
		err = cacheWrite(key, cacheBytes(b, fetched))
	}
	cacheMu.Unlock()
	emit(loadEvent{phase: ready, data: data, err: err})
}
func iconLoader() (*ui.Signal[loadState], func(string, string, int)) {
	w := ui.Current()
	state := ui.NewSignal(loadState{})
	var generation uint64
	var cancel context.CancelFunc
	stop := func() {
		generation++
		if cancel != nil {
			cancel()
		}
	}
	ui.OnCleanup(stop)
	return state, func(key, q string, limit int) {
		current := state.Peek()
		if current.key == key && (current.phase == reading || current.phase == fetching || current.phase == refreshing) {
			return
		}
		stop()
		g := generation
		ctx, c := context.WithCancel(context.Background())
		cancel = c
		state.Set(current.next(loadEvent{phase: reading, key: key, g: g}))
		emit := func(e loadEvent) {
			e.g = g
			e.key = key
			if ctx.Err() != nil {
				return
			}
			w.Post(func() {
				if generation != g {
					return
				}
				state.Set(state.Peek().next(e))
				if e.phase == ready && e.err != nil {
					w.AddToast(ui.Toast{ID: "icon-cache", Title: "Icon cache unavailable", Description: e.err.Error(), Type: "error"})
				}
			})
		}
		go func() {
			if q == "" {
				loadCollection(ctx, key, emit)
				return
			}
			emit(loadEvent{phase: fetching})
			hits, err := remote.search(ctx, q, limit)
			if err != nil {
				emit(loadEvent{phase: failed, err: fmt.Errorf("search: %w", err)})
				return
			}
			emit(loadEvent{phase: ready, data: &snapshot{hits: hits}})
		}()
	}
}
