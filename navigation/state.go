package navigation

import (
	"slices"

	"github.com/egoist/mygo/ui"
)

// rove gives header i of headers its arrows: back and forth move the focus to
// the previous and next enabled header, round the ends, Home and End to the
// first and the last. Each header stays a Tab stop and what lies between them
// keeps its own Tab order, as APG's accordion has it.
func rove(el ui.Element, headers []ui.Element, i int, enabled func(int) bool, back, forth ui.Key) {
	n := len(headers)
	find := func(from, step int) {
		for d := 1; d <= n; d++ {
			if j := ((from+step*d)%n + n) % n; enabled(j) && headers[j].Valid() {
				headers[j].Focus()
				return
			}
		}
	}
	el.OnShortcut(0, forth, func() { find(i, 1) })
	el.OnShortcut(0, back, func() { find(i, -1) })
	el.OnShortcut(0, ui.KeyHome, func() { find(-1, 1) })
	el.OnShortcut(0, ui.KeyEnd, func() { find(n, -1) })
}

func updateExpandedKey(keys []string, key string, open, multiple bool) []string {
	has := slices.Contains(keys, key)
	if !open {
		if !has {
			return keys
		}
		out := slices.Clone(keys)
		return slices.DeleteFunc(out, func(k string) bool { return k == key })
	}
	if has && (multiple || len(keys) == 1) {
		return keys
	}
	if !multiple {
		return []string{key}
	}
	return append(slices.Clone(keys), key)
}
