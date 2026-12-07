package navigation

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

// menuTypeWindow is how long typed letters keep building one prefix: the
// toolkit's pause (MyGo ui/input.go, typePause), as a tree's and a list's.
const menuTypeWindow = time.Second

// menuAhead moves the focus to the enabled item whose label starts with
// what was typed: a letter pressed again steps through the items of that
// letter, and several letters in quick succession narrow to one prefix.
type menuAhead struct {
	labels []string // enabled items' labels, in order
	items  []ui.Element
	prefix string
	at     time.Time
}

func (a *menuAhead) reset() {
	a.labels = a.labels[:0]
	a.items = a.items[:0]
}

// addShort registers an enabled item in a short menu and binds its type-ahead.
func (a *menuAhead) addShort(c *ui.Context, label string, el ui.Element) {
	idx := len(a.labels)
	a.labels = append(a.labels, label)
	a.items = append(a.items, el)
	el.OnKey(func(ev ui.KeyEvent) bool {
		return a.handleKey(c.Now(), idx, ev, func(at int) {
			if at >= 0 && at < len(a.items) && a.items[at].Valid() {
				a.items[at].Focus()
			}
		})
	})
}

func (a *menuAhead) handleKey(now time.Time, current int, ev ui.KeyEvent, selectAt func(at int)) bool {
	if ev.Mods&^ui.Shift != 0 {
		return false
	}
	r := menuKeyRune(ev.Key)
	if r == 0 || len(a.labels) == 0 {
		return false
	}
	if at, ok := a.match(now, current, string(r)); ok {
		selectAt(at)
	}
	return true
}

func (a *menuAhead) match(now time.Time, current int, typed string) (int, bool) {
	if now.Sub(a.at) > menuTypeWindow {
		a.prefix = ""
	}
	a.at = now
	// A first letter, or the same letter again, steps along the items that
	// start with it; more letters narrow the prefix from the current item.
	from := current + 1
	if a.prefix == "" || a.prefix == strings.Repeat(typed, len([]rune(a.prefix))) {
		a.prefix = typed
	} else {
		a.prefix += typed
		from = max(current, 0)
	}
	for i := range a.labels {
		at := (from + i) % len(a.labels)
		if strings.HasPrefix(strings.ToLower(a.labels[at]), a.prefix) {
			return at, true
		}
	}
	return -1, false
}

func menuKeyRune(k ui.Key) rune {
	if k >= ui.KeyA && k <= ui.KeyZ {
		return 'a' + rune(k-ui.KeyA)
	}
	if k >= ui.Key0 && k <= ui.Key9 {
		return '0' + rune(k-ui.Key0)
	}
	return 0
}
