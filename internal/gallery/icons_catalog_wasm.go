//go:build js && wasm

package gallery

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"syscall/js"

	kit "github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/internal/gallery/iconmatch"
	"github.com/Cyenoch/mygoui/internal/iconcatalog"
	"github.com/egoist/mygo/ui"
)

func renderIconsView(state *galleryState) {
	kit.Resource(nil, loadIcons, kit.ResourceView[*iconIndex]{
		Loading: func() { kit.EmptyState("Loading icons…", kit.NoticeOptions{}) },
		Failed: func(err error, retry func()) {
			kit.EmptyState("Couldn’t load icons", kit.NoticeOptions{
				Description: err.Error(),
				Override:    kit.Override{Trailing: func() { kit.Button("Retry", kit.ButtonOptions{}).OnClick(retry) }},
			})
		},
		Content: func(result *ui.Async[*iconIndex]) {
			ui.DynamicOn(result.Get, func(items *iconIndex) {
				// A cold deep link can only be resolved after the lazy catalog arrives.
				resolved := func() bool { id := state.iconID.Get(); return items.canonical(id) == id }
				if !ui.Untrack(resolved) {
					ui.Current().Post(func() {
						if state.activeSection.Peek() != "Icons" {
							return
						}
						if state.history != nil {
							state.applyRoute(state.history.current(state.catalog))
						} else {
							state.applyRoute(state.catalog.parseHash(state.route().hash()))
						}
					})
				}
				ui.Show(resolved, func() { renderIconGrid(state, items) })

			})
		},
	})
}

// A quick route change can remount the grid before the first fetch settles.
// Share the immutable asset across mounts. Resource owns each view's lifetime.
var iconsMu sync.Mutex
var webIcons atomic.Pointer[iconIndex]

func availableIcons() *iconIndex { return webIcons.Load() }

func loadIcons(ctx context.Context, _ struct{}) (*iconIndex, error) {
	iconsMu.Lock()
	defer iconsMu.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if existing := availableIcons(); existing != nil {
		return existing, nil
	}
	data, err := fetchAsset("iconsCatalog", "integrity", "json")
	if err != nil {
		return nil, err
	}
	items, err := decodeIcons(data)
	if err != nil {
		return nil, err
	}
	webIcons.Store(items)
	return items, nil
}

func fetchAsset(name, integrity, method string) (js.Value, error) {
	assets := js.Global().Get("__MYGOUI_ASSETS__")
	if assets.Type() != js.TypeObject || !nonempty(assets.Get(name)) || !nonempty(assets.Get(integrity)) {
		return js.Undefined(), errors.New("Serve dist/web after running go run ./cmd/webdist.")
	}
	response, err := await(js.Global().Call("fetch", assets.Get(name), map[string]any{
		"mode": "same-origin", "integrity": assets.Get(integrity),
	}))
	if err != nil {
		return js.Undefined(), fmt.Errorf("%s: %w", name, err)
	}
	if !response.Get("ok").Bool() {
		return js.Undefined(), fmt.Errorf("%s: HTTP %d", name, response.Get("status").Int())
	}
	data, err := await(response.Call(method))
	if err != nil {
		return js.Undefined(), fmt.Errorf("%s %s: %w", name, method, err)
	}
	return data, nil
}

var shapesMu sync.Mutex
var webShapes []byte

func (c *iconIndex) fetchShapes() (*iconmatch.Index, error) {
	shapesMu.Lock()
	defer shapesMu.Unlock()
	data := webShapes
	if data == nil {
		buffer, err := fetchAsset("iconsShapes", "shapesIntegrity", "arrayBuffer")
		if err != nil {
			return nil, err
		}
		bytes := js.Global().Get("Uint8Array").New(buffer)
		data = make([]byte, bytes.Length())
		js.CopyBytesToGo(data, bytes)
	}
	index, err := iconmatch.Open(data, len(c.ids), c.digest)
	if err == nil {
		webShapes = data
	}
	return index, err
}

func (v *iconStudio) loadShapes(done func(*iconmatch.Index, error)) {
	go func() {
		idx, err := v.fetchShapes()
		v.window.Post(func() { done(idx, err) })
	}()
}

func await(promise js.Value) (js.Value, error) {
	type result struct {
		value js.Value
		err   error
	}
	done := make(chan result, 1)
	ok := js.FuncOf(func(_ js.Value, args []js.Value) any { done <- result{value: args[0]}; return nil })
	fail := js.FuncOf(func(_ js.Value, args []js.Value) any {
		done <- result{err: errors.New(js.Global().Get("String").Invoke(args[0]).String())}
		return nil
	})
	defer ok.Release()
	defer fail.Release()
	promise.Call("then", ok, fail)
	r := <-done
	return r.value, r.err
}

func nonempty(v js.Value) bool {
	return v.Type() == js.TypeString && strings.TrimSpace(v.String()) != ""
}

func decodeIcons(data js.Value) (*iconIndex, error) {
	if data.Type() != js.TypeObject || !data.Get("version").Equal(js.ValueOf(iconcatalog.Version)) {
		return nil, errors.New("Unsupported icon catalog version.")
	}
	array := js.Global().Get("Array")
	rows := data.Get("icons")
	if !array.Call("isArray", rows).Bool() || rows.Length() != iconcatalog.Count {
		return nil, errors.New("Incomplete icon catalog.")
	}
	stringsOf := func(v js.Value) []string {
		if !array.Call("isArray", v).Bool() {
			return nil
		}
		out := make([]string, v.Length())
		for i := range out {
			s := v.Index(i)
			if !nonempty(s) {
				return nil
			}
			out[i] = s.String()
		}
		return out
	}
	categories := stringsOf(data.Get("categories"))
	if !nonempty(data.Get("lucide")) || !nonempty(data.Get("license")) {
		return nil, errors.New("Missing Lucide version or license.")
	}
	items := make([]iconcatalog.Item, iconcatalog.Count)
	seen := make(map[string]bool, len(items))
	for i := range items {
		row := rows.Index(i)
		invalid := func() error { return fmt.Errorf("Invalid icon catalog entry %d.", i+1) }
		if !array.Call("isArray", row).Bool() || row.Length() != 7 ||
			!nonempty(row.Index(0)) || !nonempty(row.Index(1)) || !nonempty(row.Index(2)) ||
			!array.Call("isArray", row.Index(3)).Bool() || row.Index(5).Type() != js.TypeBoolean {
			return nil, invalid()
		}
		id, src := row.Index(1).String(), row.Index(2).String()
		tags, aliases := stringsOf(row.Index(4)), stringsOf(row.Index(6))
		if seen[id] || tags == nil || aliases == nil || len(categories) == 0 {
			return nil, invalid()
		}
		seen[id] = true
		indices := row.Index(3)
		cats := make([]string, indices.Length())
		for j := range cats {
			index := indices.Index(j)
			if index.Type() != js.TypeNumber || index.Float() != float64(index.Int()) || index.Int() < 0 || index.Int() >= len(categories) {
				return nil, invalid()
			}
			cats[j] = categories[index.Int()]
		}
		items[i] = iconcatalog.Item{
			Name: row.Index(0).String(), ID: id, Source: src,
			Categories: cats, Tags: tags, Legacy: row.Index(5).Bool(), Aliases: aliases,
			SVG: sync.OnceValue(func() *ui.SVG {
				svg, err := ui.ParseSVG([]byte(src))
				if err != nil {
					window := ui.Current()
					window.Post(func() {
						window.AddToast(ui.Toast{Title: "Invalid icon: " + id, Description: err.Error(), Type: "error"})
					})
					return nil
				}
				return svg
			}),
		}
	}
	return indexIcons(items, data.Get("lucide").String(), data.Get("license").String()), nil
}
