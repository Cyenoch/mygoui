package gallery

import (
	"crypto/sha256"
	_ "embed"
	"fmt"
	"math/bits"
	"slices"
	"strings"

	"github.com/Cyenoch/mygoui/internal/iconcatalog"
)

type iconBits [(iconcatalog.Count + 63) / 64]uint64

func (b *iconBits) add(i int) { b[i/64] |= 1 << (i % 64) }

func (b *iconBits) has(i int) bool { return b[i/64]&(1<<(i%64)) != 0 }

type iconIndex struct {
	items                         []iconcatalog.Item
	version, license              string
	ids, legacy, categories, tags []string
	names                         []iconName
	order                         []int
	postings                      map[string][]int
	concepts                      map[string][]int
	digest                        string
	byID                          map[string]int
	masks                         map[string]*iconBits
}

//go:embed concepts.txt
var iconConcepts string

type iconName struct{ id, joined, goName string }

func indexIcons(items []iconcatalog.Item, version, license string) *iconIndex {
	c := &iconIndex{items: items, version: version, license: license, byID: make(map[string]int, len(items)), masks: map[string]*iconBits{}}
	c.postings = make(map[string][]int)
	c.concepts = make(map[string][]int)
	for i, ic := range items {
		c.ids = append(c.ids, ic.ID)
		c.byID[ic.ID] = i
		for _, alias := range ic.Aliases {
			c.byID[alias] = i
		}
		if ic.Legacy {
			c.legacy = append(c.legacy, ic.ID)
		}
		for _, cat := range ic.Categories {
			if c.masks[cat] == nil {
				c.categories = append(c.categories, cat)
				c.masks[cat] = new(iconBits)
			}
			c.masks[cat].add(i)
		}
		for _, tag := range ic.Tags {
			tag = strings.ToLower(tag)
			if c.postings[tag] == nil {
				c.tags = append(c.tags, tag)
			}
			c.postings[tag] = append(c.postings[tag], i)
		}
		c.names = append(c.names, iconName{ic.ID, strings.ReplaceAll(ic.ID, "-", ""), strings.ToLower(ic.Name)})
		c.order = append(c.order, i)
	}
	c.digest = fmt.Sprintf("%x", sha256.Sum256([]byte(strings.Join(c.ids, "\n")+"\n")))
	for line := range strings.SplitSeq(iconConcepts, "\n") {
		words, targets, _ := strings.Cut(line, ":")
		var indices []int
		for id := range strings.FieldsSeq(targets) {
			if i, ok := c.byID[id]; ok {
				indices = append(indices, i)
			}
		}
		for word := range strings.FieldsSeq(words) {
			c.concepts[word] = indices
		}
	}
	slices.Sort(c.tags)
	slices.SortStableFunc(c.order, func(i, j int) int { return len(c.ids[i]) - len(c.ids[j]) })
	slices.Sort(c.categories)
	return c
}

func (c *iconIndex) canonical(id string) string {
	if i, ok := c.byID[id]; ok {
		return c.ids[i]
	}
	return ""
}

func (c *iconIndex) item(id string) iconcatalog.Item { return c.items[c.byID[id]] }

type iconResults struct {
	ids     []string
	counts  map[string]int
	allowed iconBits
}

func (c *iconIndex) filter(query, categories string, scope []string) iconResults {
	var base, selected iconBits
	for cat := range strings.SplitSeq(categories, ",") {
		if mask := c.masks[cat]; mask != nil {
			for i, w := range mask {
				selected[i] |= w
			}
		}
	}
	out := iconResults{counts: make(map[string]int, len(c.categories))}
	terms := c.parse(query)
	var scores [iconcatalog.Count]int
	ranked := false
	for i := 0; i < len(terms); {
		var group [iconcatalog.Count]int
		for {
			t := terms[i]
			ranked = ranked || !t.exclude
			c.scoreTerm(t, &group)
			i++
			if i == len(terms) || !terms[i].or {
				break
			}
		}
		for j, n := range group {
			if n == 0 || scores[j] < 0 {
				scores[j] = -1
			} else {
				scores[j] += n
			}
		}
	}
	order := c.order
	if scope != nil || !ranked {
		if scope == nil {
			scope = c.ids
		}
		order = make([]int, len(scope))
		for i, id := range scope {
			order[i] = c.byID[id]
		}
	}
	var bins [maxTerms*exactScore + 1]int
	for _, i := range order {
		if scores[i] < 0 {
			continue
		}
		base.add(i)
		if categories == "" || selected.has(i) {
			out.allowed.add(i)
			bins[scores[i]]++
		}
	}
	n := 0
	for i := len(terms) * exactScore; i >= 0; i-- {
		bins[i], n = n, n+bins[i]
	}
	out.ids = make([]string, n)
	for _, i := range order {
		if out.allowed.has(i) {
			out.ids[bins[scores[i]]] = c.ids[i]
			bins[scores[i]]++
		}
	}
	for cat, mask := range c.masks {
		n := 0
		for j, w := range mask {
			n += bits.OnesCount64(w & base[j])
		}
		out.counts[cat] = n
	}
	return out
}
