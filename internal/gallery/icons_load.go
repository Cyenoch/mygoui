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

	"github.com/Cyenoch/mygostack/query"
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

func iconStatus[T any](result *query.Result[T]) (loadPhase, error) {
	if result.FetchStatus() == query.FetchPaused {
		if result.HasData() {
			return stale, query.ErrOffline
		}
		return failed, query.ErrOffline
	}
	switch result.Phase() {
	case query.PhaseLoading, query.PhasePlaceholder:
		return fetching, nil
	case query.PhaseRefreshing:
		return refreshing, nil
	case query.PhaseReady:
		return ready, nil
	case query.PhaseStaleError:
		return stale, result.Err()
	case query.PhaseError:
		return failed, result.Err()
	default:
		panic("unknown icon query phase")
	}
}

type snapshot struct {
	directory map[string]collectionInfo
	index     *iconIndex
	cacheErr  error
}
type loadState struct {
	phase loadPhase
	data  *snapshot
	err   error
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

var (
	catalogQuery = query.Define(query.Spec[string, *snapshot]{
		Name: "icons.catalog", StaleTime: cacheTTL(overview), Retry: query.NoRetry(), Fetch: fetchCollection,
	})
	collectionQuery = query.Define(query.Spec[string, *snapshot]{
		Name: "icons.collection", StaleTime: cacheTTL(""), Retry: query.NoRetry(), Fetch: fetchCollection,
	})
)

func fetchCollection(ctx context.Context, key string) (*snapshot, error) {
	fetched := time.Now()
	b, err := remote.fetch(ctx, key)
	if err != nil {
		return nil, err
	}
	data, err := decodeSnapshot(key, b)
	if err != nil {
		return nil, err
	}
	cacheMu.Lock()
	defer cacheMu.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	data.cacheErr = cacheWrite(key, cacheBytes(b, fetched))
	return data, ctx.Err()
}

// A missing catalog can still list cached packs, even when the client pauses offline.
func offlineDirectory() *snapshot {
	cacheMu.Lock()
	prefixes, err := cachedPrefixes()
	cacheMu.Unlock()
	if err != nil || len(prefixes) == 0 {
		return nil
	}
	directory := map[string]collectionInfo{}
	for _, prefix := range prefixes {
		directory[prefix] = collectionInfo{Name: prefix, Category: "Cached"}
	}
	return &snapshot{directory: directory}
}

func iconLoader(client *query.Client, key string) (*ui.Memo[loadState], func()) {
	def := collectionQuery
	if key == overview {
		def = catalogQuery
	}
	w := ui.Current()
	_, warm := client.GetData(def, key)
	hydrated := ui.NewSignal(warm)
	var fallback *snapshot
	if !warm {
		ctx, cancel := context.WithCancel(context.Background())
		ui.OnCleanup(cancel)
		go func() {
			b, stamp, err := cached(key)
			var data, offline *snapshot
			if err == nil && b != nil {
				data, _ = decodeSnapshot(key, b)
			}
			if key == overview && data == nil {
				offline = offlineDirectory()
			}
			w.Post(func() {
				if ctx.Err() != nil {
					return
				}
				if data != nil {
					client.SeedIfAbsent(def, key, data, stamp)
				}
				fallback = offline
				hydrated.Set(true)
			})
		}()
	}
	result := query.UseConditional(client, def, func() (string, bool) { return key, hydrated.Get() })
	ui.Watch(result.Data, func(data, _ *snapshot) {
		if data != nil && data.cacheErr != nil {
			w.AddToast(ui.Toast{ID: "icon-cache", Title: "Icon cache unavailable", Description: data.cacheErr.Error(), Type: "error"})
		}
	})
	state := ui.NewMemo(func() loadState {
		if !hydrated.Get() {
			return loadState{phase: reading}
		}
		phase, err := iconStatus(result)
		st := loadState{phase: phase, data: result.Data(), err: err}
		if st.phase == failed {
			st.data = fallback
		}
		return st
	})
	return state, result.Refetch
}
