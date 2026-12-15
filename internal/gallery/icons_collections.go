package gallery

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/Cyenoch/mygoicons/lucide"
	kit "github.com/Cyenoch/mygoui"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func collectionOverview(g *galleryState, store iconStore, builtin *iconIndex) {
	w := ui.Current()
	directory, start := iconLoader()
	retry := func() { start(overview, "", 0) }
	ui.OnCleanup(w.After(0, retry))
	ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill), s.Padding(16), s.Gap(14)).Children(func() {
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Width(s.Fill), s.Gap(12), s.Wrap(true)).Children(func() {
			ui.Text("All Collections").Style(s.FontSize(23), s.FontWeight(650))
			ui.Text(func() string {
				if data := directory.Get().data; data != nil {
					count := len(data.directory)
					if _, ok := data.directory["lucide"]; !ok {
						count++
					}
					return formatIntComma(count)
				}
				return ""
			}).Style(s.FontSize(14), s.TextColor(s.Palette.TextMuted))
			kit.SearchInput(g.iconQuery, kit.InputOptions{Label: "Search all collections", Placeholder: "Search all icons", Style: []s.Attr{s.Height(44), s.Grow(1), s.Basis(280), s.MinWidth(0)}}).MaxLength(maxQueryRunes)
		})
		open := func(p, id string) {
			if p == "lucide" {
				p = ""
				id = builtin.canonical(id)
			}
			g.applyRoute(route{section: "Icons", scope: p, id: id})
		}
		ui.DynamicOn(func() string { return strings.TrimSpace(g.iconQuery.Get()) }, func(q string) {
			if q != "" {
				search, submit := iconLoader()
				limit := 64
				run := func() { submit(fmt.Sprintf("%s/%d", q, limit), q, limit) }
				ui.OnCleanup(w.After(250*time.Millisecond, run))
				ui.DynamicOn(search.Get, func(st loadState) {
					switch st.phase {
					case failed:
						loadError(st.err, run)
					case ready:
						if len(st.data.hits) == 0 {
							kit.EmptyState("No icons found", kit.NoticeOptions{Description: "Try English or search Lucide for Chinese terms.", Override: kit.Override{Trailing: func() {
								kit.Button("Search Lucide", kit.ButtonOptions{}).OnClick(func() { g.applyRoute(route{section: "Icons", query: q}) })
							}}})
							return
						}
						searchGrid(st.data.hits, builtin, store, open)
						if limit == 64 && len(st.data.hits) >= 64 {
							kit.Button("Load more", kit.ButtonOptions{Variant: kit.Secondary}).OnClick(func() { limit = 128; run() })
						}
					default:
						ui.Text("Searching…")
					}
				})
				return
			}
			ui.DynamicOn(directory.Get, func(st loadState) {
				if st.phase == failed || st.phase == stale {
					loadError(st.err, retry)
				}
				entries := map[string]collectionInfo{}
				if st.data != nil {
					for k, v := range st.data.directory {
						entries[k] = v
					}
				}
				local := entries["lucide"]
				local.Name = "Lucide"
				local.Author.Name = "Lucide contributors"
				local.License.SPDX = "ISC / MIT"
				local.Total = len(builtin.ids)
				local.Samples = []string{"house", "search", "camera", "star", "heart", "layers"}
				entries["lucide"] = local
				collectionGrid(entries, store, builtin, open)
			})
		})
	})
}
func collectionGrid(entries map[string]collectionInfo, store iconStore, builtin *iconIndex, open func(string, string)) {
	category, license, palette := ui.NewSignal("Category"), ui.NewSignal("License"), ui.NewSignal("Palette")
	var categories, licenses []string
	for _, info := range entries {
		categories = appendIDs(categories, info.Category)
		licenses = appendIDs(licenses, info.license())
	}
	slices.Sort(categories)
	slices.Sort(licenses)
	ui.Row().Style(s.Direction(s.Horizontal), s.Width(s.Fill), s.Gap(8), s.Wrap(true)).Children(func() {
		for _, filter := range []struct {
			value   *ui.Signal[string]
			options []string
		}{{category, categories}, {license, licenses}, {palette, []string{"Monochrome", "Color"}}} {
			label := filter.value.Peek()
			kit.Select(filter.value, append([]string{label}, filter.options...), kit.SelectOptions{Label: label, Trigger: kit.Override{Style: []s.Attr{s.MinWidth(0), s.Width(func() float32 {
				if ui.Current().Size().Get().Width < 600 {
					return (ui.Current().Size().Get().Width - 48) / 3
				}
				return 184
			}), s.Height(40)}}})
		}
	})
	filtered := ui.NewMemoFunc(func() []string {
		cat, lic, pal := category.Get(), license.Get(), palette.Get()
		favorites := store.collections.Get()
		var prefixes []string
		for p, i := range entries {
			if cat != "Category" && i.Category != cat || lic != "License" && i.license() != lic || pal != "Palette" && (pal == "Color") != i.Palette {
				continue
			}
			prefixes = append(prefixes, p)
		}
		rank := func(p string) int {
			if p == "lucide" {
				return 0
			}
			if slices.Contains(favorites, p) {
				return 1
			}
			return 2
		}
		slices.SortFunc(prefixes, func(a, b string) int {
			if d := rank(a) - rank(b); d != 0 {
				return d
			}
			if d := entries[b].Total - entries[a].Total; d != 0 {
				return d
			}
			return strings.Compare(a, b)
		})
		return prefixes
	}, slices.Equal)
	ui.Show(func() bool { return len(filtered.Get()) == 0 }, func() { ui.Text("No collections match these filters") })
	grid := ui.GridView(filtered, func(p string) string { return p }, func(p string, row ui.ListRow) {
		i := entries[p]
		el := row.Element()
		el.Style(s.Direction(s.Vertical), s.Padding(14), s.Gap(8), s.Radius(12), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Surface), s.Overflow(s.Clip), s.Cursor(s.CursorPointer), s.Hover(s.Background(s.Palette.SurfaceHover))).OnClick(func() { open(p, "") })
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Width(s.Fill)).Children(func() {
			ui.Text(i.Name).Style(s.FontSize(16), s.FontWeight(600), s.SingleLine(true), s.Grow(1), s.MinWidth(0))
			ui.ButtonBase().Role(ui.RoleButton).Label("Favorite "+p).Style(s.Align(s.Center), s.Justify(s.Center), s.Size(34), s.Radius(8), s.TextColor(s.Palette.TextMuted), s.When(func() bool { return slices.Contains(store.collections.Get(), p) }, s.TextColor(s.Palette.Text), s.Background(s.Palette.SurfacePressed))).OnClick(func() { store.collections.Set(toggleID(store.collections.Get(), p)) }).Children(func() { ui.Icon(lucide.Star()).Style(s.Size(17)) })
		})
		ui.Text(strings.Trim(i.Author.Name+"  ·  "+i.license(), " ·")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.Width(s.Fill))
		ui.Row().Style(s.Direction(s.Horizontal), s.Width(s.Fill), s.Height(38), s.Align(s.Center), s.Gap(14)).Children(func() {
			samples := i.Samples[:min(6, len(i.Samples))]
			previewBatch(builtin, p, samples, func(id string, d drawing) { sampleGraphic(d, 24) })
		})
		note := formatIntComma(i.Total) + " icons"
		if p == "lucide" {
			note += "   ·   Built in"
		} else if i.Total == 0 && i.Category == "Cached" {
			note = "Cached"
		} else if i.Category != "" {
			note += "   ·   " + i.Category
		}
		ui.Text(note).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.Width(s.Fill))
	}).CellSize(270, 158).ItemLabel(func(p string) string { return entries[p].Name }).OnActivate(func(p string) { open(p, "") }).Style(s.Gap(12), s.Width(s.Fill), s.Grow(1), s.MinHeight(0))
	iconScrollFade(grid.Element, false)
}
func paintCheckerboardCells(p *ui.Painter, r ui.Rect, cell float32, cellA, cellB s.Color) {
	p.Fill(r, cellA, 0)
	for y, row := r.Y, 0; y < r.Y+r.H; y, row = y+cell, row+1 {
		for x, col := r.X, 0; x < r.X+r.W; x, col = x+cell, col+1 {
			if (row+col)%2 == 1 {
				p.Fill(ui.Rect{X: x, Y: y, W: min(cell, r.X+r.W-x), H: min(cell, r.Y+r.H-y)}, cellB, 0)
			}
		}
	}
}

func renderIconWithPlate(plate iconPlate, isDark func() bool, pad, radius float32, content func()) {
	if plate == plateNone {
		content()
		return
	}
	box := ui.Box().
		BaseStyle(
			s.Padding(pad), s.Radius(radius),
			s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
		)
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 {
			return
		}
		dark := isDark()
		var cellA, cellB, border s.Color
		switch {
		case plate == plateDark && !dark:
			cellA = s.Hex("#3C3C44")
			cellB = s.Hex("#1C1C21")
			border = s.RGB(0, 0, 0).Alpha(0.22)
		case plate == plateLight && dark:
			cellA = s.Hex("#FFFFFF")
			cellB = s.Hex("#D4D4D8")
			border = s.RGB(255, 255, 255).Alpha(0.28)
		default:
			return
		}
		rad := min(radius, min(r.W, r.H)/2)
		p.Clip(r, rad, func() {
			paintCheckerboardCells(p, r, 5, cellA, cellB)
		})
		p.Border(r, border, 1, rad)
	})
	ui.Effect(func() {
		isDark()
		box.Repaint()
	})
	box.Children(content)
}

func sampleGraphic(d drawing, size float32) {
	if d.svg == nil {
		ui.Icon(lucide.CircleQuestionMark()).Style(s.Size(size), s.TextColor(s.Palette.TextMuted))
		return
	}
	tokens := kit.CurrentTokens()
	pad := max(float32(3), min(float32(6), size*0.18))
	renderIconWithPlate(d.plate, func() bool { return tokens().Dark }, pad, 7, func() {
		if d.mono {
			ui.Icon(d.svg).Style(s.Size(size))
		} else {
			ui.Image(d.svg).Style(s.Size(size))
		}
	})
}

var previewSlots = make(chan struct{}, 3)

func previewBatch(builtin *iconIndex, prefix string, ids []string, render func(string, drawing)) {
	if len(ids) == 0 {
		return
	}
	if prefix == "lucide" {
		for _, id := range ids {
			if ic := builtin.item(id); ic.SVG != nil {
				render(id, drawing{svg: ic.SVG(), mono: true})
			}
		}
		return
	}
	w := ui.Current()
	ctx, cancel := context.WithCancel(context.Background())
	ui.OnCleanup(cancel)
	drawings := ui.NewSignalFunc(map[string]drawing(nil), nil)
	ui.DynamicOn(func() bool { return drawings.Get() != nil }, func(done bool) {
		if done {
			for _, id := range ids {
				render(id, drawings.Peek()[id])
			}
		}
	})
	fetchPreviews(ctx, w, prefix, ids, drawings.Set)
}
func fetchPreviews(ctx context.Context, w *ui.Context, prefix string, ids []string, publish func(map[string]drawing)) {
	go func() {
		select {
		case previewSlots <- struct{}{}:
		case <-ctx.Done():
			return
		}
		defer func() { <-previewSlots }()
		result := map[string]drawing{}
		if b, _, e := cached(prefix); e == nil && b != nil {
			if pack, e := decodePack(prefix, b); e == nil {
				for _, id := range ids {
					if d, e := pack.draw(id); e == nil {
						result[id] = d
					}
				}
			}
		}
		if len(result) < len(ids) && ctx.Err() == nil {
			missing := slices.DeleteFunc(slices.Clone(ids), func(id string) bool { _, ok := result[id]; return ok })
			if batch, e := remote.partial(ctx, prefix, missing); e == nil {
				for id, d := range batch {
					result[id] = d
				}
			}
		}
		if ctx.Err() == nil {
			w.Post(func() {
				if ctx.Err() == nil {
					publish(result)
				}
			})
		}
	}()
}
func searchGrid(hits []IconKey, builtin *iconIndex, store iconStore, open func(string, string)) {
	w := ui.Current()
	ctx, stop := context.WithCancel(context.Background())
	ui.OnCleanup(stop)
	keys := make([]string, len(hits))
	for i, k := range hits {
		keys[i] = k.String()
	}
	pending := map[string][]string{}
	signals := map[string]*ui.Signal[*drawing]{}
	var cancel func()
	flush := func() {
		for p, ids := range pending {
			fetchPreviews(ctx, w, p, ids, func(result map[string]drawing) {
				for _, id := range ids {
					d := result[id]
					signals[p+":"+id].Set(&d)
				}
			})
		}
		clear(pending)
	}
	ui.OnCleanup(func() {
		if cancel != nil {
			cancel()
		}
	})
	activate := func(key string) { p, id, _ := strings.Cut(key, ":"); open(p, id) }
	grid := ui.GridView(keys, func(key string) string { return key }, func(key string, row ui.ListRow) {
		row.Element().Style(s.Direction(s.Vertical), s.Gap(10), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer), s.Radius(10), s.Hover(s.Background(s.Palette.SurfaceHover))).OnClick(func() { activate(key) })
		p, id, _ := strings.Cut(key, ":")
		if p == "lucide" {
			var d drawing
			if ic := builtin.item(id); ic.SVG != nil {
				d = drawing{svg: ic.SVG(), mono: true}
			}
			sampleGraphic(d, 32)
		} else {
			signal := signals[key]
			if signal == nil {
				signal = ui.NewSignal((*drawing)(nil))
				signals[key] = signal
				pending[p] = append(pending[p], id)
				if cancel != nil {
					cancel()
				}
				cancel = w.After(time.Millisecond, flush)
			}
			ui.DynamicOn(signal.Get, func(d *drawing) {
				if d != nil {
					sampleGraphic(*d, 32)
				}
			})
		}
		ui.Text(key).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.Width(s.Fill), s.TextAlign(s.Center))
		if p == "lucide" {
			id = builtin.canonical(id)
			if id == "" {
				return
			}
			key = "lucide:" + id
		}
		ui.Row().Style(s.Direction(s.Horizontal), s.Gap(10)).Children(func() { store.libraryActions(key, key, 28) })
	}).CellSize(145, 118).ItemLabel(func(k string) string { return k }).OnActivate(activate).Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Gap(6))
	iconScrollFade(grid.Element, false)
}
