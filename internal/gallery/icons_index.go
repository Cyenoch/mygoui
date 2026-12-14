package gallery

import (
	"math/bits"
	"slices"
	"strings"

	"github.com/Cyenoch/mygoui/internal/iconcatalog"
)

type iconBits [(iconcatalog.Count + 63) / 64]uint64

func (b *iconBits) add(i int) { b[i/64] |= 1 << (i % 64) }

func (b *iconBits) has(i int) bool { return b[i/64]&(1<<(i%64)) != 0 }

type iconIndex struct {
	items                          []iconcatalog.Item
	version, license               string
	ids, legacy, categories, terms []string
	byID                           map[string]int
	masks                          map[string]*iconBits
}

func indexIcons(items []iconcatalog.Item, version, license string) *iconIndex {
	c := &iconIndex{items: items, version: version, license: license, byID: make(map[string]int, len(items)), masks: map[string]*iconBits{}}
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
		c.terms = append(c.terms, strings.ToLower(ic.ID+" "+ic.Name+" "+strings.Join(ic.Aliases, " ")+" "+strings.Join(ic.Tags, " ")+" "+strings.Join(ic.Categories, " ")))
	}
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
	ids    []string
	counts map[string]int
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
	words := strings.Fields(strings.ToLower(query))
	out := iconResults{counts: make(map[string]int, len(c.categories))}
	if scope == nil {
		scope = c.ids
	}
	exact := c.canonical(strings.ToLower(strings.TrimSpace(query)))
next:
	for _, id := range scope {
		i := c.byID[id]
		for _, word := range words {
			if !strings.Contains(c.terms[i], word) {
				continue next
			}
		}
		base.add(i)
		if categories == "" || selected.has(i) {
			out.ids = append(out.ids, id)
		}
	}
	if pos := slices.Index(out.ids, exact); pos > 0 {
		copy(out.ids[1:], out.ids[:pos])
		out.ids[0] = exact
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
