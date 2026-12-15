package gallery

import (
	"slices"
	"time"

	"github.com/Cyenoch/mygoicons/lucide"
	kit "github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/internal/gallery/iconmatch"
	"github.com/Cyenoch/mygoui/internal/iconcatalog"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type shapePhase uint8

const (
	shapeCold shapePhase = iota
	shapeBuilding
	shapeReady
	shapeFailed
)

type shapeState struct {
	phase   shapePhase
	index   *iconmatch.Index
	message string
}

func (v *iconStudio) setupShapes() {
	v.shapes = ui.NewSignal(shapeState{})
	revision := 0
	loop := ui.OnFrame(func(ui.Frame) bool {
		st := v.shapes.Peek()
		if st.phase != shapeBuilding || st.index == nil {
			return false
		}
		start := time.Now()
		for {
			if st.index.Step(12) {
				v.shapes.Set(shapeState{phase: shapeReady, index: st.index})
				return false
			}
			if time.Since(start) >= 1500*time.Microsecond {
				return true
			}
		}
	})
	loop.Stop()
	ui.OnCleanup(func() { revision++; loop.Stop() })
	v.startShapes = func() {
		switch v.shapes.Peek().phase {
		case shapeReady, shapeBuilding:
			return
		case shapeCold, shapeFailed:
			revision++
			request := revision
			v.shapes.Set(shapeState{phase: shapeBuilding})
			v.loadShapes(func(index *iconmatch.Index, err error) {
				if revision != request {
					return
				}
				if err != nil {
					v.shapes.Set(shapeState{phase: shapeFailed, message: err.Error()})
					return
				}
				v.shapes.Set(shapeState{phase: shapeBuilding, index: index})
				loop.Start()
			})
		}
	}
	ui.Watch(func() bool { return v.sketching() || v.state.iconID.Get() != "" }, func(needed, _ bool) {
		if needed {
			v.startShapes()
		}
	})
}

func (v *iconStudio) withShapes(render func(*iconmatch.Index)) {
	ui.Show(func() bool { return v.shapes.Get().phase == shapeReady }, func() {
		render(v.shapes.Peek().index)
	}, func() {
		ui.Show(func() bool { return v.shapes.Get().phase == shapeFailed }, func() {
			ui.Text(v.shapes.Peek().message).Style(s.FontSize(12), s.NoWrap(false), s.Width(s.Fill))
			v.button("Retry", v.startShapes)
		}, func() {
			ui.Text("Preparing shapes…").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
		})
	})
}

func (v *iconStudio) similar(ic iconcatalog.Item) {
	ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Width(s.Fill)).Children(func() {
		ui.Text("Visually similar").Style(s.FontSize(13), s.FontWeight(600), s.Grow(1))
		v.button("Edit in Draw", func() {
			if svg := ic.SVG(); svg != nil {
				v.board.Import(iconmatch.Alpha(svg.Image(iconmatch.Side, iconmatch.Side, nil)))
				v.edits.Set(v.edits.Peek() + 1)
				v.setPanel(drawIcons)
				if v.window.Size().Peek().Width < 1100 {
					v.state.iconID.Set("")
				}
			}
		})
	})
	v.withShapes(func(idx *iconmatch.Index) {
		ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Width(s.Fill), s.Justify(s.SpaceBetween)).Children(func() {
			n, ok := v.byID[ic.ID]
			if !ok {
				return
			}
			for _, i := range idx.Similar(n) {
				item := v.items[i]
				v.tool("Similar "+item.ID, item.SVG(), nil, func() { v.state.iconID.Set(item.ID) })
			}
		})
	})
}

func (v *iconStudio) drawPanel() {
	compact := func() bool { return v.window.Size().Get().Width < 850 }
	hits := ui.NewSignalFunc([]int(nil), slices.Equal)
	var last time.Time
	refresh := func() {
		st := v.shapes.Peek()
		if st.phase != shapeReady {
			return
		}
		results := v.results.Peek()
		hits.Set(st.index.Match(&v.board.Pixels, results.allowed.has))
		last = v.window.Now()
	}
	loop := ui.OnFrame(func(f ui.Frame) bool {
		if f.Now.Sub(last) < 50*time.Millisecond {
			return true
		}
		refresh()
		return false
	})
	loop.Stop()
	ui.OnCleanup(func() { loop.Stop(); v.board.Cancel() })
	var canvas ui.Element
	finish := func() { loop.Stop(); canvas.Repaint(); refresh() }
	radius := ui.NewSignal(4)
	erase := ui.NewSignal(false)
	size := func() float32 {
		if compact() {
			return min(216, v.window.Size().Get().Height*.26)
		}
		return 244
	}
	ui.Column().BaseStyle(s.Width(s.Fill), s.NoShrink(true), s.Gap(8), s.Padding(0, 0, 12, 0), s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border)).Children(func() {
		ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Width(s.Fill), s.Gap(2)).Children(func() {
			ui.Text("Draw to Match").Style(s.FontSize(15), s.FontWeight(600), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			width := v.tool("Brush width", lucide.Brush(), nil, func() { radius.Set(radius.Peek()%6 + 2) })
			width.Children(func() {
				ui.Row().BaseStyle(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(2), s.Justify(s.Center), s.Align(s.Center)).Children(func() {
					ui.Box().Style(s.Height(3), s.Radius(2), s.Width(func() float32 { return float32(radius.Get() * 4) }), s.Background(s.Palette.Text))
				})
			})
			v.tool("Eraser", lucide.Eraser(), erase.Get, func() { erase.Set(!erase.Peek()) })
			v.tool("Undo stroke", lucide.Undo2(), nil, func() { v.board.Undo(); finish() })
			v.tool("Clear drawing", lucide.Trash2(), nil, func() { v.board.Clear(); finish() })
			v.tool("Close drawing", lucide.X(), nil, func() { v.setPanel(browseIcons) })
		})
		ui.Row().Style(s.Direction(s.Horizontal), s.Width(s.Fill), s.Gap(14), s.Align(s.Center), s.When(compact, s.Direction(s.Vertical), s.Gap(8))).Children(func() {
			canvas = ui.Box().Label("Drawing canvas").Style(s.Size(size), s.NoShrink(true), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(10), s.Overflow(s.Clip))
			canvas.Draw(func(p *ui.Painter, r ui.Rect) { paintSketch(p, r, &v.board.Pixels) })
			canvas.OnPointer(func(e ui.PointerEvent) {
				bounds := canvas.Bounds()
				const side = iconmatch.Side
				point := iconmatch.Point{X: min(side-1, max(0, int(e.X*side/bounds.W))), Y: min(side-1, max(0, int(e.Y*side/bounds.H)))}
				switch e.Kind {
				case ui.PointerPress:
					v.board.Begin(point, radius.Peek(), erase.Peek())
				case ui.PointerMove:
					if !v.board.Move(point) {
						return
					}
				case ui.PointerRelease:
					v.board.End(point)
					finish()
					return
				case ui.PointerCancel:
					v.board.Cancel()
					finish()
					return
				default:
					return
				}
				canvas.Repaint()
				loop.Start()
			})
			type matchInput struct {
				phase   shapePhase
				allowed iconBits
				edit    int
			}
			ui.WatchFunc(func() matchInput {
				return matchInput{v.shapes.Get().phase, v.results.Get().allowed, v.edits.Get()}
			}, func(_, _ matchInput) { finish() }, nil)
			ui.Column().Style(s.MinWidth(0), s.Grow(1), s.Gap(6), s.Justify(s.Center), s.When(compact, s.Width(s.Fill), s.Grow(0), s.MinHeight(174))).Children(func() {
				v.withShapes(func(_ *iconmatch.Index) {
					ui.Show(func() bool { return len(hits.Get()) > 0 }, func() {
						for row := range 3 {
							ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Width(s.Fill), s.Gap(4)).Children(func() {
								for col := range 4 {
									pos := row*4 + col
									ui.Box().BaseStyle(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(func() {
										ui.DynamicOn(func() int {
											ids := hits.Get()
											if pos < len(ids) {
												return ids[pos]
											}
											return -1
										}, func(i int) {
											if i >= 0 {
												v.matchCell(v.items[i], compact)
											}
										})
									})
								}
							})
						}
					}, func() {
						ui.Show(func() bool { return len(v.results.Get().ids) > 0 }, func() {
							ui.Text("Sketch an icon").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted), s.TextAlign(s.Center), s.Width(s.Fill))
						})
					})
				})
			})
		})
	})
}

func (v *iconStudio) matchCell(ic iconcatalog.Item, compact func() bool) {
	el := ui.ButtonBase().Role(ui.RoleButton).Label("Match "+ic.ID).Style(s.Direction(s.Vertical), s.Width(s.Fill), s.Height(76), s.Align(s.Center), s.Justify(s.Center), s.Gap(7), s.Radius(8), s.Hover(s.Background(s.Palette.SurfaceHover)), s.When(compact, s.Height(54)), s.When(func() bool { return v.state.iconID.Get() == ic.ID }, s.Background(s.Palette.SurfacePressed))).OnClick(func() { v.state.iconID.Set(ic.ID) })
	el.Children(func() {
		ui.Icon(ic.SVG()).Style(s.Size(26), s.TextColor(s.Palette.Text))
		ui.Show(func() bool { return !compact() }, func() {
			ui.Text(ic.ID).Style(s.SingleLine(true), s.FontSize(12), s.Width(s.Fill), s.TextAlign(s.Center), s.TextColor(s.Palette.TextMuted))
		})
	})
	kit.Tooltip(el, ic.ID, kit.Override{})
}

// Painter.Line is axis-aligned. Batch equal ink runs so erasing imported
// drawings and freehand input share exactly the same raster as matching.
func paintSketch(p *ui.Painter, r ui.Rect, pixels *iconmatch.Raster) {
	const side = iconmatch.Side
	unit := r.W / side
	for y := 8; y < side; y += 8 {
		for x := 8; x < side; x += 8 {
			p.Fill(ui.Rect{X: r.X + float32(x)*unit, Y: r.Y + float32(y)*unit, W: 1.5, H: 1.5}, s.Palette.Border, 1)
		}
	}
	for y := range side {
		row := pixels[y*side : (y+1)*side]
		for x := 0; x < side; {
			if row[x] < 128 {
				x++
				continue
			}
			start := x
			for x < side && row[x] >= 128 {
				x++
			}
			cy := r.Y + (float32(y)+.5)*unit
			// Slight overlap avoids a device-pixel seam at fractional scales.
			p.Line(r.X+float32(start)*unit, cy, r.X+float32(x)*unit, cy, unit+.25, s.Palette.Text)
		}
	}
}
