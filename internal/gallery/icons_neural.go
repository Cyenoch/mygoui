package gallery

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/Cyenoch/mygostack/query"
	"github.com/Cyenoch/mygoui/internal/gallery/iconmatch"
	"github.com/Cyenoch/mygoui/internal/gallery/iconsearch"
	kit "github.com/Cyenoch/mygoui/uiarc"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const probes = 12

type visualProgress struct {
	phase         loadPhase
	done, scanned int
	keys          []string
	err           error
}

func (v *visualIndex) probe(ctx context.Context, client *query.Client, raster iconmatch.Raster, emit func(visualProgress)) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	ink := iconsearch.Downsample((*[96 * 96]byte)(&raster))
	q := v.model.Embed(&ink)
	ids := iconsearch.Top(q, v.centers, probes)
	type result struct {
		hits  []iconsearch.Match
		count int
		err   error
	}
	results := make(chan result, len(ids))
	launch := func(id int) {
		shard := v.Shards[id]
		go func() {
			b, err := ensureShard(ctx, client, "v2/"+shard.File, shard.SHA256)
			var hits []iconsearch.Match
			if err == nil && ctx.Err() == nil {
				if len(b) != shard.Bytes {
					err = errors.New("invalid shard size")
				} else {
					hits, err = iconsearch.Scan(q, b, shard.Count)
				}
			}
			results <- result{hits, shard.Count, err}
		}()
	}
	const parallel = 6
	for _, id := range ids[:parallel] {
		launch(id)
	}
	var best []iconsearch.Match
	st := visualProgress{phase: fetching}
	for i := range ids {
		select {
		case <-ctx.Done():
			return
		case r := <-results:
			if errors.Is(r.err, changedIndex) {
				emit(visualProgress{phase: stale, err: r.err})
				return
			}
			if r.err != nil {
				st.err = r.err
			} else {
				best = append(best, r.hits...)
				slices.SortFunc(best, func(a, b iconsearch.Match) int {
					if a.Score != b.Score {
						return b.Score - a.Score
					}
					return strings.Compare(a.Key, b.Key)
				})
				best = best[:min(len(best), 256)]
				st.keys = make([]string, 0, len(best))
				for _, m := range best {
					if _, ok := parseKey(m.Key); ok {
						st.keys = append(st.keys, m.Key)
					}
				}
				st.scanned += r.count
			}
			st.done++
			if i+parallel < len(ids) {
				launch(ids[i+parallel])
			}
			if st.done == len(ids) {
				st.phase = ready
				if st.err != nil {
					st.phase = stale
				}
			}
			emit(st)
		}
	}
}

type localShapes struct {
	prefix string
	ids    []string
	index  *iconmatch.Index
}

func cachedShapes(ctx context.Context, emit func(localShapes)) {
	cacheMu.Lock()
	prefixes, err := cachedPrefixes()
	cacheMu.Unlock()
	if err != nil {
		return
	}
	for _, prefix := range prefixes {
		if ctx.Err() != nil {
			return
		}
		b, _, err := cached("ids." + prefix)
		if err != nil || len(b) < 66 || b[64] != '\n' {
			continue
		}
		digest := string(b[:64])
		ids := strings.Split(string(b[65:]), "\n")
		if len(ids) > 50000 || slices.ContainsFunc(ids, func(id string) bool { return !validID(id) }) {
			continue
		}
		data, _, err := cached("shapes." + digest)
		if err != nil || data == nil {
			continue
		}
		idx, err := iconmatch.Open(data, len(ids), digest)
		if err != nil {
			continue
		}
		for !idx.Step(256) {
			if ctx.Err() != nil {
				return
			}
			time.Sleep(time.Millisecond)
		}
		emit(localShapes{prefix, ids, idx})
	}
}

func (v *iconStudio) allDraw(text *ui.Memo[textResults], open func(string, string)) {
	v.ensureBoard()
	client := v.state.stack.queries
	ctx, closePanel := context.WithCancel(context.Background())
	ui.OnCleanup(closePanel)
	var model *visualIndex
	var modelGen uint64
	var searchGen uint64
	var sets []localShapes
	local := ui.NewSignalFunc([]string(nil), slices.Equal)
	status := ui.NewSignalFunc(visualProgress{phase: reading}, nil)
	gate := &previewGate{}
	refresh := func() {
		var lists [][]string
		add := func(prefix string, ids []string, idx *iconmatch.Index) {
			if idx == nil {
				return
			}
			var keys []string
			for _, i := range idx.Match(&v.board.Pixels, nil) {
				keys = append(keys, prefix+":"+ids[i])
			}
			lists = append(lists, keys)
		}
		add("lucide", v.ids, v.shapes.Peek().index)
		for _, set := range sets {
			add(set.prefix, set.ids, set.index)
		}
		local.Set(fuse(lists...))
	}
	ui.Watch(func() int { return v.shapes.Get().done }, func(int, int) { refresh() })
	go cachedShapes(ctx, func(set localShapes) {
		v.window.Post(func() {
			if ctx.Err() == nil {
				sets = append(sets, set)
				refresh()
			}
		})
	})
	var cancel context.CancelFunc
	stopSearch := func() {
		searchGen++
		if cancel != nil {
			cancel()
			cancel = nil
		}
	}
	ui.OnCleanup(func() { stopSearch(); gate.pause() })
	interrupt := func() {
		stopSearch()
		gate.pause()
		if model != nil {
			prev := status.Peek()
			if prev.phase == fetching {
				status.Set(visualProgress{phase: ready, scanned: prev.scanned, done: prev.done, keys: prev.keys})
			}
		}
	}
	var sched *sketchScheduler
	var start func(bool)
	clearResults := func() {
		stopSearch()
		gate.pause()
		local.Set(nil)
		if model != nil {
			status.Set(visualProgress{phase: ready})
		} else {
			st := status.Peek()
			if len(st.keys) > 0 {
				st.keys = nil
				st.scanned = 0
				st.done = 0
				status.Set(st)
			}
		}
		if sched == nil || sched.phase == sketchIdle {
			gate.unpause()
		}
	}
	search := func(allowRefresh bool) {
		stopSearch()
		if v.board.Drawing() || v.board.Pixels == (iconmatch.Raster{}) {
			return
		}
		if model == nil {
			gate.unpause()
			return
		}
		gen := searchGen
		job, stop := context.WithCancel(ctx)
		cancel = stop
		prev := status.Peek()
		var keep []string
		if prev.phase != stale {
			keep = prev.keys
		}
		status.Set(visualProgress{phase: fetching, keys: keep})
		go model.probe(job, client, v.board.Pixels, func(st visualProgress) {
			v.window.Post(func() {
				if ctx.Err() != nil || job.Err() != nil || gen != searchGen {
					return
				}
				if allowRefresh && errors.Is(st.err, changedIndex) {
					start(true)
					return
				}
				status.Set(st)
				gate.unpause()
			})
		})
	}
	start = func(force bool) {
		stopSearch()
		if v.board.Pixels != (iconmatch.Raster{}) {
			gate.pause()
		}
		modelGen++
		mg := modelGen
		model = nil
		status.Set(visualProgress{phase: reading})
		go func() {
			data, err := loadVisual(ctx, client, force)
			v.window.Post(func() {
				if ctx.Err() != nil || mg != modelGen {
					return
				}
				idle := sched == nil || sched.phase == sketchIdle
				if err != nil {
					status.Set(visualProgress{phase: failed, err: err})
					if idle {
						gate.unpause()
					}
					return
				}
				model = data
				if idle && v.board.Pixels != (iconmatch.Raster{}) {
					search(!force)
					return
				}
				status.Set(visualProgress{phase: ready})
				if idle {
					gate.unpause()
				}
			})
		}()
	}
	start(false)
	keys := ui.NewMemoFunc(func() []string {
		sketch := status.Get().keys
		if len(sketch) == 0 || status.Get().phase == stale {
			sketch = local.Get()
		}
		if text.Get().phase != cold {
			sketch = jointMatches(sketch, text.Get().keys)
		}
		return sketch[:min(24, len(sketch))]
	}, slices.Equal)
	progress := func() {
		ui.Row().Style(s.Direction(s.Horizontal), s.Width(s.Fill), s.Height(40), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(5)).Children(func() {
				ui.Text(func() string {
					st := status.Get()
					switch st.phase {
					case reading:
						return "Preparing visual search…"
					case failed:
						return "Local matches · Index unavailable"
					case stale:
						return "Local matches · Incomplete index"
					case fetching, ready:
						if st.scanned > 0 || st.phase == fetching {
							return formatIntComma(st.scanned) + " searched · " + formatIntComma(st.done) + " / " + formatIntComma(probes) + " shards"
						}
						return formatIntComma(model.TotalIcons) + " icons · Sketch an icon"
					}
					return ""
				}).Style(s.SingleLine(true), s.Width(s.Fill), s.FontSize(12), s.FontFeatures("tnum"), s.TextColor(s.Palette.TextMuted))
				kit.Progress(func() float64 {
					st := status.Get()
					if st.phase == reading || st.phase == failed {
						return 0
					}
					if st.phase == ready {
						return 1
					}
					return float64(st.done) / probes
				}, "Visual search", s.Width(s.Fill), s.Height(3))
			})
			ui.Show(func() bool { st := status.Get(); return st.phase == failed || st.phase == stale }, func() { v.button("Retry", func() { start(true) }) })
		})
	}
	compact := func() bool { return v.window.Size().Get().Width < 850 }
	ui.Row().Style(s.Direction(s.Horizontal), s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Gap(14), s.When(compact, s.Direction(s.Vertical))).Children(func() {
		ui.Column().Style(s.Width(320), s.NoShrink(true), s.When(compact, s.Width(s.Fill))).Children(func() {
			sched = v.sketchPad(compact, sketchCallbacks{
				onLocal:  refresh,
				onAbort:  interrupt,
				onRemote: func() { search(true) },
				onClear:  clearResults,
			}, progress, nil)
		})
		ui.Column().Style(s.Grow(1), s.MinHeight(0), s.MinWidth(0), s.When(compact, s.Width(s.Fill))).Children(func() { v.searchGrid(keys, open, gate) })
	})
}
