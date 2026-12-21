package gallery

import (
	"slices"
	"time"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui/internal/iconcatalog"
	kit "github.com/Cyenoch/mygoui/uiarc"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func iconScrollFade(el ui.Element, raised bool) {
	if raised {
		tokens := kit.CurrentTokens()
		kit.FadeScrollEdges(el, func() s.Color { return tokens().SurfaceRaised })
		return
	}
	kit.FadeScrollEdges(el, func() s.Color { return s.Palette.Background })
}

func (v *iconStudio) browser() {
	type mode struct {
		view string
		many bool
	}
	ids := ui.NewMemoFunc(func() []string { return v.results.Get().ids }, slices.Equal)
	identity := func(id string) string { return id }
	label := func(id string) string { return v.item(id).Name }
	focus := v.sel.BindFocus("__unfocused__")

	ui.DynamicOn(func() mode { return mode{v.view.Get(), v.selecting()} }, func(m mode) {
		mounted := map[string]ui.Element{}
		var scroll func(int, s.Alignment, ...ui.Animation)
		open := func(id string) {
			if !m.many {
				v.state.iconID.Set(id)
			}
		}
		cell := func(id string, row ui.ListRow) {
			el := row.Element()
			mounted[id] = el
			ui.OnCleanup(func() { delete(mounted, id) })
			if !m.many {
				el.OnClick(func() { open(id) })
			} else {
				// SelectMany replaces on plain press. On phones a tap toggles without a modifier.
				var tapped []string
				el.OnPointer(func(ev ui.PointerEvent) {
					if ev.Kind == ui.PointerPress && ev.Mods == 0 && v.window.Size().Get().Width < 600 {
						tapped = toggleID(v.sel.Set().PeekKeys(), id)
					} else if ev.Kind == ui.PointerPress || ev.Kind == ui.PointerCancel {
						tapped = nil
					}
				})
				el.OnClick(func() {
					if tapped != nil {
						v.sel.Replace(tapped...)
						tapped = nil
					}
				})
			}
			v.cell(v.item(id), row, m.view)
		}
		if m.view == "List" {
			list := ui.List(ids, identity, cell).RowHeight(64).Select(focus).RowLabel(label).OnActivate(open)
			if m.many {
				list.SelectMany(v.sel.Set())
			}
			v.grid, scroll = list.Element, list.ScrollTo
		} else {
			grid := ui.GridView(ids, identity, cell).CellSize(104, 96).Select(focus).ItemLabel(label).OnActivate(open).Style(s.Gap(6))
			if m.view == "Compact" {
				grid.CellSize(64, 64)
			}
			if m.many {
				grid.SelectMany(v.sel.Set())
			}
			v.grid, scroll = grid.Element, grid.ScrollTo
		}
		grid := v.grid
		iconScrollFade(grid, false)
		grid.Label(v.title()+" icon grid").Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).OnKey(func(k ui.KeyEvent) bool {
			if k.Key == ui.KeyC && (k.Mods == ui.Cmd || k.Mods == ui.Ctrl) {
				if id, ok := v.sel.Focused(); ok && id != "" {
					v.copyGo(v.item(id))
					return true
				}
			}
			return false
		})
		v.firstVisible = func() string {
			var anchor string
			bounds := grid.Bounds()
			first := len(v.ids)
			for id, el := range mounted {
				r := el.Bounds()
				if r.Y+r.H > bounds.Y {
					if i := slices.Index(ids.Peek(), id); i >= 0 && i < first {
						first, anchor = i, id
					}
				}
			}
			return anchor
		}
		anchor := v.anchor
		v.anchor = ""
		if anchor == "" {
			anchor = v.state.iconID.Peek()
		}
		if anchor != "" {
			ui.Watch(grid.Size().Get, func(size, prev ui.Size) {
				if size.Width > 0 && prev.Width == 0 {
					if i := slices.Index(ids.Peek(), anchor); i >= 0 {
						scroll(i, s.Start)
					}
				}
			})
		}
	})
}

func (v *iconStudio) drawing(ic iconcatalog.Item) *ui.SVG {
	width := v.stroke.Get()
	if width == "2" || !hasStroke(ic) {
		return ic.SVG()
	}
	key := ic.ID + ":" + width
	if svg := v.cache[key]; svg != nil {
		return svg
	}
	svg, err := ui.ParseSVG([]byte(withStroke(ic, width)))
	if err != nil {
		v.window.Post(func() {
			v.window.AddToast(ui.Toast{Title: "Couldn’t adjust " + ic.ID, Description: err.Error(), Type: "error"})
		})
		return nil
	}
	if len(v.cache) >= 512 {
		clear(v.cache)
	}
	v.cache[key] = svg
	return svg
}

func (v *iconStudio) ink() s.Color {
	if color := v.color.Get(); color != (s.Color{}) {
		return color
	}
	return v.tokens().Foreground
}

func (v *iconStudio) cell(ic iconcatalog.Item, row ui.ListRow, view string) {
	el := row.Element()
	hover := ui.NewSignal(false)
	el.OnHover(hover.Set).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(10), s.Gap(9), s.Padding(4), s.Overflow(s.Clip), s.Cursor(s.CursorPointer), s.Hover(s.Background(s.Palette.SurfaceHover)), s.When(row.Selected, s.Background(s.Palette.SurfacePressed), s.TextColor(s.Palette.Text)))
	if view == "List" {
		el.Style(s.Direction(s.Horizontal), s.Padding(0, 8), s.Gap(12))
	} else {
		el.Style(s.Direction(s.Vertical))
	}
	draw := func() {
		var plate iconPlate
		if v.pack != nil {
			plate = v.previewFor(ic.ID).plate
		}
		renderIconWithPlate(plate, func() bool { return v.tokens().Dark }, 4, 8, func() {
			v.graphic(ic).Style(s.Size(func() float32 { return float32(v.size.Get()) }), s.TextColor(v.ink), s.NoShrink(true)).AccessHidden(true)
		})
	}
	if v.pack == nil {
		draw()
	} else {
		v.deferCell(ic.ID, draw)
	}
	actions := func() {
		size := float32(28)
		if view == "Compact" {
			size = 20
		}
		v.tool("Copy "+ic.ID, lucide.Copy(), nil, func() { v.copyGo(ic) }).Style(s.Size(size))
		v.libraryActions(v.prefix+":"+ic.ID, ic.ID, size)
	}
	if view == "List" {
		ui.Column().BaseStyle(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
			ui.Text(ic.ID).BaseStyle(s.SingleLine(true), s.FontSize(14), s.TextColor(s.Palette.Text))
			ui.Text(v.copyLabel(ic)).BaseStyle(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		})
		if ic.Legacy {
			ui.Text("Legacy").Style(s.FontSize(11))
		}
		actions()
		return
	}
	if view == "Grid" {
		ui.Text(ic.ID).BaseStyle(s.SingleLine(true), s.TextAlign(s.Center), s.FontSize(12), s.Width(s.Fill), s.TextColor(s.Palette.TextMuted))
	}
	if ic.Legacy {
		ui.Text("Legacy").Style(s.Position(s.Absolute), s.Top(1), s.Left(4), s.FontSize(10), s.TextColor(s.Palette.TextMuted))
	}
	ui.Show(func() bool {
		return v.window.Size().Get().Width >= 600 && !v.selecting() && (hover.Get() || row.Selected() && v.grid.Focused())
	}, func() {
		ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Position(s.Absolute), s.Top(0), s.Right(0), s.Radius(8), s.Background(s.Palette.Surface)).Children(actions)
	})
}

// Queue only mounted rows. A frame ends after the current SVG finishes parsing.
func (v *iconStudio) cellQueue() func(string, func()) {
	pending := map[string]*ui.Signal[bool]{}
	loop := ui.OnFrame(func(ui.Frame) bool {
		start := time.Now()
		for id, mounted := range pending {
			delete(pending, id)
			v.previewFor(id)
			mounted.Set(true)
			if time.Since(start) >= 1500*time.Microsecond {
				break
			}
		}
		return len(pending) > 0
	})
	loop.Stop()
	return func(id string, draw func()) {
		if _, ok := v.dynamic[id]; ok {
			draw()
			return
		}
		mounted := ui.NewSignal(false)
		pending[id] = mounted
		ui.OnCleanup(func() {
			if pending[id] == mounted {
				delete(pending, id)
			}
		})
		ui.Show(mounted.Get, draw, func() { ui.Box().Style(s.Size(func() float32 { return float32(v.size.Get()) })) })
		loop.Start()
	}
}
