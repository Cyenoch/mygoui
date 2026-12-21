package gallery

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/Cyenoch/mygoicons/lucide"
	kit "github.com/Cyenoch/mygoui/uiarc"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func collectionOverview(g *galleryState, store iconStore, builtin *iconIndex, semantic *ui.Signal[*semanticIndex]) {
	w := ui.Current()
	directory, retry := iconLoader(g.stack.queries, overview)
	v := &iconStudio{iconIndex: builtin, iconStore: store, state: g, window: w, panel: ui.NewSignal(browseIcons)}
	v.setupShapes()
	v.startShapes()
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
			v.tool("Draw to Match", lucide.PencilLine(), v.sketching, v.togglePanel(drawIcons))
			kit.SearchInput(g.iconQuery, kit.InputOptions{Label: "Search all collections", Placeholder: "Search all icons", Style: []s.Attr{s.Height(44), s.Grow(1), s.Basis(280), s.MinWidth(0)}}).MaxLength(maxQueryRunes)
		})
		open := func(p, id string) {
			if p == "lucide" {
				p = ""
				id = builtin.canonical(id)
			}
			g.applyRoute(route{section: "Icons", scope: p, id: id})
		}
		text := v.allText(semantic)
		ui.Show(v.sketching, func() { v.allDraw(text, open) }, func() {
			ui.Show(func() bool { return strings.TrimSpace(g.iconQuery.Get()) != "" }, func() {
				keys := ui.NewMemoFunc(func() []string { return text.Get().keys }, slices.Equal)
				ui.Show(func() bool { return len(keys.Get()) > 0 }, func() { v.searchGrid(keys, open, nil) }, func() {
					ui.Text(func() string {
						if text.Get().phase == fetching {
							return "Searching…"
						}
						return "No icons found"
					})
				})
			}, func() {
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
	data := ui.NewSignal((*previewResult)(nil))
	load := func() {
		fetchPreviews(ctx, w, prefix, ids, data.Set)
	}
	ui.DynamicOn(data.Get, func(result *previewResult) {
		if result == nil {
			return
		}
		renderSamples := func() {
			for _, id := range ids {
				if d, ok := result.drawings[id]; ok {
					render(id, d)
				}
			}
		}
		if result.err != nil {
			opts := kit.ButtonOptions{Size: kit.Small, Variant: kit.Secondary}
			if len(result.drawings) > 0 {
				ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(renderSamples)
				opts.Override.Content.Render = func() ui.Element { return ui.Icon(lucide.RotateCw()).Style(s.Size(16)) }
				opts.Override.Style = []s.Attr{s.Size(32), s.Padding(0)}
			}
			kit.Button("Retry preview", opts).OnClick(func() {
				data.Set(nil)
				load()
			})
		} else if len(result.drawings) == 0 {
			ui.Text("No preview available").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		} else {
			renderSamples()
		}
	})
	load()
}

type previewResult struct {
	drawings map[string]drawing
	err      error
}

func fetchPreviews(ctx context.Context, w *ui.Context, prefix string, ids []string, publish func(*previewResult)) {
	go func() {
		select {
		case previewSlots <- struct{}{}:
		case <-ctx.Done():
			return
		}
		defer func() { <-previewSlots }()
		result := &previewResult{drawings: map[string]drawing{}}
		if b, _, e := cached(prefix); e == nil && b != nil {
			if pack, e := decodePack(prefix, b); e == nil {
				for _, id := range ids {
					if d, e := pack.draw(id); e == nil {
						result.drawings[id] = d
					}
				}
			}
		}
		if len(result.drawings) < len(ids) && ctx.Err() == nil {
			missing := slices.DeleteFunc(slices.Clone(ids), func(id string) bool { _, ok := result.drawings[id]; return ok })
			batch, err := remote.partial(ctx, prefix, missing)
			result.err = err
			for id, d := range batch {
				result.drawings[id] = d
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

type previewGate struct {
	paused  bool
	suspend func()
	resume  func()
}

func (g *previewGate) pause() {
	if g == nil {
		return
	}
	g.paused = true
	if g.suspend != nil {
		g.suspend()
	}
}

func (g *previewGate) unpause() {
	if g == nil {
		return
	}
	g.paused = false
	if g.resume != nil {
		g.resume()
	}
}

func (v *iconStudio) searchGrid(keys *ui.Memo[[]string], open func(string, string), gate *previewGate) {
	w := ui.Current()
	ctx, stop := context.WithCancel(context.Background())
	ui.OnCleanup(stop)
	pending := map[string][]string{}
	selected := ui.NewSignal("")
	signals := map[string]*ui.Signal[*iconPreview]{}
	type previewBatch struct {
		targets map[string]*ui.Signal[*iconPreview]
		stop    context.CancelFunc
	}
	var batches []*previewBatch
	var cancel func()
	// Keep the detail preview alive if a newer result batch displaces it.
	ui.Effect(func() {
		next, detail := keys.Get(), selected.Get()
		if len(next) == 0 && detail == "" {
			clear(pending)
			if cancel != nil {
				cancel()
				cancel = nil
			}
		}
		for key := range signals {
			if key != detail && !slices.Contains(next, key) {
				delete(signals, key)
			}
		}
		batches = slices.DeleteFunc(batches, func(batch *previewBatch) bool {
			for key, target := range batch.targets {
				if signals[key] == target {
					return false
				}
			}
			batch.stop()
			return true
		})
	})
	flush := func() {
		cancel = nil
		if gate != nil && gate.paused {
			return
		}
		for p, ids := range pending {
			ids = slices.DeleteFunc(ids, func(id string) bool {
				sig := signals[p+":"+id]
				return sig == nil || sig.Peek() != nil
			})
			if len(ids) == 0 {
				continue
			}
			job, cancelBatch := context.WithCancel(ctx)
			targets := make(map[string]*ui.Signal[*iconPreview], len(ids))
			for _, id := range ids {
				key := p + ":" + id
				targets[key] = signals[key]
			}
			batch := &previewBatch{targets, cancelBatch}
			batches = append(batches, batch)
			fetchPreviews(job, w, p, ids, func(result *previewResult) {
				cancelBatch()
				batches = slices.DeleteFunc(batches, func(b *previewBatch) bool { return b == batch })
				for _, id := range ids {
					key := p + ":" + id
					if signal := signals[key]; signal == targets[key] {
						d, ok := result.drawings[id]
						value := &iconPreview{drawing: d}
						if !ok {
							value.err = result.err
						}
						signal.Set(value)
					}
				}
			})
		}
		clear(pending)
	}
	scheduleFlush := func(reset bool) {
		if gate != nil && gate.paused {
			return
		}
		if cancel != nil {
			if !reset {
				return
			}
			cancel()
		}
		cancel = w.After(45*time.Millisecond, flush)
	}
	if gate != nil {
		gate.suspend = func() {
			if cancel != nil {
				cancel()
				cancel = nil
			}
			for _, batch := range batches {
				batch.stop()
			}
			batches = nil
			for key, sig := range signals {
				if sig.Peek() == nil {
					if p, id, ok := strings.Cut(key, ":"); ok && p != "lucide" && !slices.Contains(pending[p], id) {
						pending[p] = append(pending[p], id)
					}
				}
			}
		}
		gate.resume = func() {
			if len(pending) > 0 {
				scheduleFlush(false)
			}
		}
	}
	ui.OnCleanup(func() {
		if gate != nil {
			gate.suspend = nil
			gate.resume = nil
		}
		if cancel != nil {
			cancel()
			cancel = nil
		}
	})
	activate := selected.Set
	ui.DynamicOn(selected.Get, func(key string) {
		if key == "" {
			return
		}
		p, id, _ := strings.Cut(key, ":")
		show := ui.NewSignal(true)
		ui.Watch(show.Get, func(on, _ bool) {
			if !on {
				selected.Set("")
			}
		})
		signal := signals[key]
		kit.Dialog(show, kit.ModalOptions{Label: "Icon details", Title: id, Description: p, Style: []s.Attr{s.Width(350)}}, func() {
			ui.Row().Style(s.Width(s.Fill), s.Height(140), s.Justify(s.Center), s.Align(s.Center)).Children(func() {
				if signal != nil {
					ui.DynamicOn(signal.Get, func(d *iconPreview) {
						switch {
						case d == nil:
							ui.Text("Loading preview…")
						case d.err != nil:
							v.button("Retry preview", func() {
								signal.Set(nil)
								pending[p] = append(pending[p], id)
								scheduleFlush(false)
							})
						case d.svg == nil:
							ui.Text("No preview available")
						default:
							sampleGraphic(d.drawing, 96)
						}
					})
				} else if ic := v.item(id); p == "lucide" && ic.SVG != nil {
					sampleGraphic(drawing{svg: ic.SVG(), mono: true}, 96)
				}
			})
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(8), s.Wrap(true)).Children(func() {
				v.libraryActions(key, key, 36)
				v.button("Copy ID", func() { v.copy("ID", key, "") })
				if signal != nil {
					ui.Show(func() bool { return signal.Get() != nil && signal.Get().raw != "" }, func() { v.button("Copy SVG", func() { v.copy("SVG", signal.Peek().raw, "") }) })
				} else if p == "lucide" {
					v.button("Copy SVG", func() { v.copy("SVG", v.item(id).Source, id) })
				}
			})
			kit.Button("Open collection", kit.ButtonOptions{}).Style(s.Width(s.Fill)).OnClick(func() { open(p, id) })
		})
	})
	grid := ui.GridView(keys, func(key string) string { return key }, func(key string, row ui.ListRow) {
		row.Element().Style(s.Direction(s.Vertical), s.Gap(10), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer), s.Radius(10), s.Hover(s.Background(s.Palette.SurfaceHover))).OnClick(func() { activate(key) })
		p, id, _ := strings.Cut(key, ":")
		if p == "lucide" {
			var d drawing
			if ic := v.item(id); ic.SVG != nil {
				d = drawing{svg: ic.SVG(), mono: true}
			}
			sampleGraphic(d, 32)
		} else {
			signal := signals[key]
			if signal == nil {
				signal = ui.NewSignal((*iconPreview)(nil))
				signals[key] = signal
				if !slices.Contains(pending[p], id) {
					pending[p] = append(pending[p], id)
				}
				scheduleFlush(true)
			}
			ui.DynamicOn(signal.Get, func(d *iconPreview) {
				if d != nil && d.err != nil {
					ui.Text("Preview failed").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.Height(32))
				} else if d != nil {
					sampleGraphic(d.drawing, 32)
				}
			})
		}
		ui.Text(key).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.Width(s.Fill), s.TextAlign(s.Center))
		if p == "lucide" {
			id = v.canonical(id)
			if id == "" {
				return
			}
			key = "lucide:" + id
		}
		ui.Row().Style(s.Direction(s.Horizontal), s.Gap(10)).Children(func() { v.libraryActions(key, key, 28) })
	}).CellSize(145, 118).ItemLabel(func(k string) string { return k }).OnActivate(activate).Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Gap(6))
	iconScrollFade(grid.Element, false)
}
