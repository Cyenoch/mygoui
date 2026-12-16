package gallery

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/Cyenoch/mygostack/pace"
	"github.com/Cyenoch/mygostack/query"
	"github.com/egoist/mygo/ui"
)

// Reciprocal rank fusion. Each source contributes at most once per canonical key.
func fuse(lists ...[]string) []string {
	scores := make(map[string]float64)
	var keys []string
	for _, list := range lists {
		seen := make(map[string]bool, len(list))
		for i, key := range list {
			if seen[key] {
				continue
			}
			seen[key] = true
			if scores[key] == 0 {
				keys = append(keys, key)
			}
			scores[key] += 1 / float64(61+i)
		}
	}
	slices.SortStableFunc(keys, func(a, b string) int {
		if scores[a] > scores[b] {
			return -1
		}
		if scores[a] < scores[b] {
			return 1
		}
		return 0
	})
	return keys
}

func jointMatches(sketch, text []string) []string {
	allowed := make(map[string]bool, len(text))
	for _, key := range text {
		allowed[key] = true
	}
	return slices.DeleteFunc(fuse(text, sketch), func(key string) bool { return !allowed[key] })
}

func plainQuery(q string) bool { return q != "" && !strings.ContainsAny(q, "!|^$'\\:") }

// The resource belongs to the Icons workspace, not an individual keystroke.
func semanticResource(client *query.Client, input *ui.Signal[string]) *ui.Signal[*semanticIndex] {
	w := ui.Current()
	index := ui.NewSignal((*semanticIndex)(nil))
	ctx, cancel := context.WithCancel(context.Background())
	ui.OnCleanup(cancel)
	phase := cold
	var timer func()
	ui.OnCleanup(func() {
		if timer != nil {
			timer()
		}
	})
	ui.Watch(input.Get, func(q, _ string) {
		if timer != nil {
			timer()
		}
		if phase == fetching || phase == ready || !plainQuery(strings.TrimSpace(q)) {
			return
		}
		timer = w.After(200*time.Millisecond, func() {
			phase = fetching
			go func() {
				data, err := loadSemantic(ctx, client)
				w.Post(func() {
					if ctx.Err() != nil {
						return
					}
					if err != nil {
						phase = failed
						w.AddToast(ui.Toast{ID: "icon-semantic", Title: "Semantic search unavailable", Description: err.Error(), Type: "error"})
						return
					}
					phase = ready
					index.Set(data)
				})
			}()
		})
	})
	return index
}

func (idx *semanticIndex) keys(q, prefix string) []string {
	if idx == nil || !plainQuery(q) {
		return nil
	}
	var keys, aliases []string
	if builtin := availableIcons(); builtin != nil {
		for _, i := range builtin.concepts[strings.ToLower(q)] {
			aliases = append(aliases, builtin.ids[i])
		}
	}
	for _, hit := range idx.concepts.Search(idx.words, q, prefix, 12, aliases...) {
		keys = append(keys, hit.Icons...)
		if len(keys) >= 512 {
			break
		}
	}
	return keys
}

func (c *iconIndex) hybrid(q, cats string, scope, semantic []string) iconResults {
	var ids []string
	for _, key := range semantic {
		p, id, _ := strings.Cut(key, ":")
		if p == c.prefix {
			if id = c.canonical(id); id != "" {
				ids = append(ids, id)
			}
		}
	}
	if len(ids) == 0 {
		return c.filter(q, cats, scope)
	}
	candidates := fuse(c.filter(q, "", scope).ids, ids)
	if scope != nil {
		candidates = slices.DeleteFunc(candidates, func(id string) bool { return !slices.Contains(scope, id) })
	}
	return c.filter("", cats, candidates)
}

type textResults struct {
	phase loadPhase
	keys  []string
}

type iconSearchKey struct {
	Query string
	Limit int
}

var onlineSearch = query.Define(query.Spec[iconSearchKey, []IconKey]{
	Name: "icons.search", Retry: query.NoRetry(),
	Fetch: func(ctx context.Context, key iconSearchKey) ([]IconKey, error) {
		hits, err := remote.search(ctx, key.Query, key.Limit)
		if err != nil {
			return nil, fmt.Errorf("search: %w", err)
		}
		return hits, nil
	},
})

func (v *iconStudio) allText(semantic *ui.Signal[*semanticIndex]) *ui.Memo[textResults] {
	input := ui.NewMemo(func() string { return strings.TrimSpace(v.state.iconQuery.Get()) })
	settled := ui.NewSignal("")
	debounce := pace.UseDebouncer(settled.Set, pace.DebounceOptions{Wait: 250 * time.Millisecond})
	online := func(q string) bool { return q != "" && strings.IndexFunc(q, func(r rune) bool { return r > 127 }) < 0 }
	ui.Watch(input.Get, func(q, _ string) {
		settled.Set("")
		if online(q) {
			debounce.Trigger(q)
		} else {
			debounce.Cancel()
		}
	})
	search := query.UseConditional(v.state.stack.queries, onlineSearch, func() (iconSearchKey, bool) {
		q := settled.Get()
		return iconSearchKey{Query: q, Limit: 128}, q != "" && q == input.Get()
	})
	ui.Dynamic(func() {
		if _, err := iconStatus(search); err != nil {
			loadError(err, search.Refetch)
		}
	})
	return ui.NewMemoFunc(func() textResults {
		q := input.Get()
		if q == "" {
			return textResults{phase: cold}
		}
		local := v.filter(q, "", nil).ids
		for i, id := range local {
			local[i] = "lucide:" + id
		}
		dense := semantic.Get().keys(q, "")
		var api []string
		phase := ready
		if online(q) {
			phase, _ = iconStatus(search)
			for _, k := range search.Data() {
				api = append(api, k.String())
			}
		}
		for _, list := range [][]string{dense, api} {
			for i, key := range list {
				if id, ok := strings.CutPrefix(key, "lucide:"); ok && v.canonical(id) != "" {
					list[i] = "lucide:" + v.canonical(id)
				}
			}
		}
		if len(dense) > 0 && !online(q) {
			local = local[:min(1, len(local))]
		}
		keys := fuse(api, dense, local)
		return textResults{phase, keys[:min(512, len(keys))]}
	}, nil)
}
