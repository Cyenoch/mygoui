//go:build js && wasm

package gallery

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"syscall/js"

	kit "github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/internal/iconcatalog"
	"github.com/egoist/mygo/ui"
)

func renderIconsView(state *galleryState) {
	kit.Resource(nil, loadIcons, kit.ResourceView[*webCatalog]{
		Loading: func() { kit.EmptyState("Loading icons…", kit.NoticeOptions{}) },
		Failed: func(err error, retry func()) {
			kit.EmptyState("Couldn’t load icons", kit.NoticeOptions{
				Description: err.Error(),
				Override:    kit.Override{Trailing: func() { kit.Button("Retry", kit.ButtonOptions{}).OnClick(retry) }},
			})
		},
		Content: func(result *ui.Async[*webCatalog]) {
			ui.DynamicOn(result.Get, func(items *webCatalog) { renderIconGrid(state, items[:]) })
		},
	})
}

// A quick route change can remount the grid before the first fetch settles.
// Share the immutable asset across mounts. Resource owns each view's lifetime.
var iconsMu sync.Mutex
var webIcons *webCatalog

type webCatalog [iconcatalog.Count]iconcatalog.Item

func loadIcons(ctx context.Context, _ struct{}) (*webCatalog, error) {
	iconsMu.Lock()
	defer iconsMu.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if webIcons != nil {
		return webIcons, nil
	}
	assets := js.Global().Get("__MYGOUI_ASSETS__")
	if assets.Type() != js.TypeObject || !nonempty(assets.Get("iconsCatalog")) {
		return nil, errors.New("Serve dist/web after running go run ./cmd/webdist.")
	}
	response, err := await(js.Global().Call("fetch", assets.Get("iconsCatalog"), map[string]any{
		"mode":      "same-origin",
		"integrity": assets.Get("integrity"),
	}))
	if err != nil {
		return nil, err
	}
	if !response.Get("ok").Bool() {
		return nil, fmt.Errorf("Icon catalog: HTTP %d", response.Get("status").Int())
	}
	data, err := await(response.Call("json"))
	if err != nil {
		return nil, fmt.Errorf("Icon catalog JSON: %w", err)
	}
	items, err := decodeIcons(data)
	if err != nil {
		return nil, err
	}
	webIcons = items
	return webIcons, nil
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

func decodeIcons(data js.Value) (*webCatalog, error) {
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
	items := new(webCatalog)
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
			Name: row.Index(0).String(), ID: id,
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
	return items, nil
}
