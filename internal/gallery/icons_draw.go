package gallery

import (
	"fmt"
	"slices"
	"time"

	"github.com/Cyenoch/mygoicons/lucide"
	kit "github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/internal/gallery/iconmatch"
	"github.com/Cyenoch/mygoui/internal/iconcatalog"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (v *iconStudio) shapeProgress() {
	ui.Show(func() bool { phase := v.shapes.Get().phase; return phase != shapeReady && phase != shapeCold }, func() {
		active := func() bool { phase := v.shapes.Get().phase; return phase == shapeIndexing || phase == shapeExpanding }
		ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Width(s.Fill), s.Gap(8)).Children(func() {
			ui.Column().BaseStyle(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
				ui.Text(func() string {
					st := v.shapes.Get()
					if st.phase == shapeFailed {
						return st.message
					}
					if v.pack == nil && st.phase != shapePaused || st.phase == shapeReading || len(v.ids) == 0 {
						return "Preparing shapes…"
					}
					title := "Indexing"
					if st.phase == shapePaused {
						title = "Paused"
					}
					return fmt.Sprintf("%s %s / %s · %d%%", title, formatIntComma(st.done), formatIntComma(len(v.ids)), 100*st.done/len(v.ids))
				}).Style(s.FontSize(12), s.FontFeatures("tnum"), s.TextColor(s.Palette.TextMuted), s.Width(s.Fill), s.NoWrap(false))
				ui.Show(func() bool { return active() || v.shapes.Get().phase == shapePaused }, func() {
					kit.Progress(func() float64 { return float64(v.shapes.Get().done) / float64(len(v.ids)) }, "Shape index", s.Height(4), s.Width(s.Fill))
				})
			})
			ui.Show(func() bool { return v.shapes.Get().phase == shapeFailed }, func() { v.button("Retry", v.startShapes) })
			ui.Show(func() bool { return v.shapes.Get().phase == shapePaused }, func() { v.button("Resume", v.startShapes) })
			ui.Show(active, func() { v.button("Stop", v.pauseShapes) })
		})
	})
}

func (v *iconStudio) similar(ic iconcatalog.Item) {
	ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Width(s.Fill), s.Wrap(true), s.Gap(4)).Children(func() {
		ui.Text("Visually similar").Style(s.FontSize(13), s.FontWeight(600), s.Grow(1))
		v.button("Edit in Draw", func() {
			var svg *ui.SVG
			if v.pack == nil {
				svg = ic.SVG()
			} else {
				svg = v.previewFor(ic.ID).svg
			}
			if svg != nil {
				v.board.Import(iconmatch.Alpha(svg.Image(iconmatch.Side, iconmatch.Side, nil)))
				v.edits.Set(v.edits.Peek() + 1)
				v.setPanel(drawIcons)
				if v.window.Size().Peek().Width < 1100 {
					v.state.iconID.Set("")
				}
			}
		})
	})
	v.shapeProgress()
	var rank iconmatch.Ranking
	var allowed iconBits
	hits := ui.NewMemoFunc(func() []string {
		st := v.shapes.Get()
		if st.index == nil {
			rank = iconmatch.Ranking{}
			return nil
		}
		idx, ok := v.byID[ic.ID]
		if !ok {
			return nil
		}
		mask := v.results.Get().allowed
		if !slices.Equal(mask, allowed) {
			rank = iconmatch.Ranking{}
			allowed = mask
		}
		var ids []string
		for _, i := range rank.Similar(st.index, idx, mask.has) {
			ids = append(ids, v.ids[i])
		}
		return ids
	}, slices.Equal)
	ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Width(s.Fill), s.Justify(s.SpaceBetween)).Children(func() {
		ui.For(hits, func(id string) string { return id }, func(id string) {
			item := v.item(id)
			ui.ButtonBase().Role(ui.RoleButton).Label("Similar "+item.ID).Style(s.Grow(1), s.MinWidth(0), s.Height(38), s.Align(s.Center), s.Justify(s.Center), s.Radius(8), s.Hover(s.Background(s.Palette.SurfaceHover))).OnClick(func() { v.state.iconID.Set(item.ID) }).Children(func() {
				var plate iconPlate
				if v.pack != nil {
					plate = v.previewFor(item.ID).plate
				}
				renderIconWithPlate(plate, func() bool { return v.tokens().Dark }, 3, 6, func() {
					v.graphic(item).Style(s.Size(20))
				})
			})
		})
	})
}

func (v *iconStudio) drawPanel() {
	compact := func() bool { return v.window.Size().Get().Width < 850 }
	hits := ui.NewSignalFunc([]int(nil), slices.Equal)
	var rank iconmatch.Ranking
	refresh := func() {
		st := v.shapes.Peek()
		if st.index == nil {
			rank = iconmatch.Ranking{}
			hits.Set(nil)
			return
		}
		results := v.results.Peek()
		matches := rank.Match(st.index, &v.board.Pixels, results.allowed.has)
		if len(matches) > 1 && v.state.iconQuery.Peek() != "" {
			visual := make([]string, len(matches))
			for j, i := range matches {
				visual[j] = v.ids[i]
			}
			for j, id := range jointMatches(results.ids[:min(256, len(results.ids))], visual) {
				matches[j] = v.byID[id]
			}
		}
		hits.Set(matches)
	}
	clearHits := func() {
		rank = iconmatch.Ranking{}
		hits.Set(nil)
	}
	v.sketchPad(compact, sketchCallbacks{onLocal: refresh, onClear: clearHits}, v.shapeProgress, func(canvas ui.Element) {
		type matchInput struct {
			done    int
			allowed iconBits
			edit    int
			text    []string
		}
		ui.WatchFunc(func() matchInput {
			results := v.results.Get()
			var text []string
			if v.state.iconQuery.Get() != "" {
				text = results.ids[:min(256, len(results.ids))]
			}
			return matchInput{v.shapes.Get().done, results.allowed, v.edits.Get(), text}
		}, func(a, b matchInput) {
			if !slices.Equal(a.allowed, b.allowed) {
				rank = iconmatch.Ranking{}
			}
			if a.edit != b.edit {
				canvas.Repaint()
			}
			refresh()
		}, func(a, b matchInput) bool {
			return a.done == b.done && a.edit == b.edit && slices.Equal(a.allowed, b.allowed) && slices.Equal(a.text, b.text)
		})
		ui.Column().Style(s.MinWidth(0), s.Grow(1), s.Gap(6), s.Justify(s.Center), s.When(compact, s.Width(s.Fill), s.Grow(0), s.MinHeight(174))).Children(func() {
			ui.Show(func() bool { st := v.shapes.Get(); return st.phase == shapeIndexing && len(hits.Get()) > 0 }, func() {
				ui.Text(func() string {
					return "Live · " + formatIntComma(v.shapes.Get().done) + "/" + formatIntComma(len(v.ids))
				}).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.FontFeatures("tnum"))
			})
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
}

const (
	localMatchThrottle  = 135 * time.Millisecond
	remoteMatchDebounce = 300 * time.Millisecond
)

type sketchPhase uint8

const (
	sketchIdle sketchPhase = iota
	sketchDrawing
	sketchDebouncing
	sketchDisposed
)

type sketchCallbacks struct {
	onLocal  func()
	onAbort  func()
	onRemote func()
	onClear  func()
}

type sketchHooks struct {
	now   func() time.Time
	after func(time.Duration, func()) func()
	empty func() bool
	sketchCallbacks
}

// sketchScheduler coordinates leading+trailing local match throttling during
// continuous strokes with debounced remote/neural search after stroke completion.
type sketchScheduler struct {
	hooks       sketchHooks
	phase       sketchPhase
	localGen    uint64
	remoteGen   uint64
	lastLocal   time.Time
	localDirty  bool
	localTimer  func()
	remoteTimer func()
}

func newSketchScheduler(hooks sketchHooks) *sketchScheduler {
	return &sketchScheduler{hooks: hooks}
}

func (s *sketchScheduler) stopLocal() {
	if s.localTimer != nil {
		s.localTimer()
		s.localTimer = nil
	}
}

func (s *sketchScheduler) stopRemote() {
	if s.remoteTimer != nil {
		s.remoteTimer()
		s.remoteTimer = nil
	}
}

func (s *sketchScheduler) runLocal(now time.Time) {
	s.stopLocal()
	s.localDirty = false
	s.lastLocal = now
	if s.hooks.onLocal != nil {
		s.hooks.onLocal()
	}
}

func (s *sketchScheduler) clearAll() {
	s.localGen++
	s.remoteGen++
	s.stopLocal()
	s.stopRemote()
	s.localDirty = false
	s.lastLocal = time.Time{}
	if s.phase != sketchDrawing {
		s.phase = sketchIdle
	}
	if s.hooks.onClear != nil {
		s.hooks.onClear()
	}
}

func (s *sketchScheduler) scheduleRemote() {
	s.stopRemote()
	if s.hooks.onRemote == nil {
		s.phase = sketchIdle
		return
	}
	s.phase = sketchDebouncing
	s.remoteGen++
	g := s.remoteGen
	s.remoteTimer = s.hooks.after(remoteMatchDebounce, func() {
		if s.phase != sketchDebouncing || s.remoteGen != g {
			return
		}
		s.remoteTimer = nil
		s.phase = sketchIdle
		if s.hooks.empty != nil && s.hooks.empty() {
			return
		}
		s.hooks.onRemote()
	})
}

func (s *sketchScheduler) throttleLocal(now time.Time) {
	if s.hooks.empty != nil && s.hooks.empty() {
		s.clearAll()
		return
	}
	elapsed := now.Sub(s.lastLocal)
	if s.lastLocal.IsZero() || elapsed >= localMatchThrottle {
		s.runLocal(now)
		return
	}
	s.localDirty = true
	if s.localTimer != nil {
		return
	}
	delay := localMatchThrottle - elapsed
	s.localGen++
	g := s.localGen
	s.localTimer = s.hooks.after(delay, func() {
		if s.phase != sketchDrawing || s.localGen != g {
			return
		}
		s.localTimer = nil
		if !s.localDirty {
			return
		}
		if s.hooks.empty != nil && s.hooks.empty() {
			s.clearAll()
			return
		}
		s.runLocal(s.hooks.now())
	})
}

// Press starts a stroke, immediately cancelling any pending or in-flight remote work.
func (s *sketchScheduler) Press() {
	if s.phase == sketchDisposed {
		return
	}
	s.stopRemote()
	s.remoteGen++
	s.phase = sketchDrawing
	if s.hooks.onAbort != nil {
		s.hooks.onAbort()
	}
	s.throttleLocal(s.hooks.now())
}

// Move throttles local matching during continuous pointer movement and never triggers remote work.
func (s *sketchScheduler) Move() {
	if s.phase != sketchDrawing {
		return
	}
	s.throttleLocal(s.hooks.now())
}

// Release flushes any trailing local stroke input immediately and debounces remote search.
func (s *sketchScheduler) Release(hadTailChange bool) {
	if s.phase != sketchDrawing {
		return
	}
	s.stopLocal()
	s.localGen++
	if s.hooks.empty != nil && s.hooks.empty() {
		s.phase = sketchIdle
		s.clearAll()
		return
	}
	if s.localDirty || hadTailChange {
		s.runLocal(s.hooks.now())
	}
	s.scheduleRemote()
}

// Cancel rolls back an interrupted stroke, clearing if empty or debouncing remaining ink.
func (s *sketchScheduler) Cancel() {
	if s.phase != sketchDrawing {
		return
	}
	s.stopLocal()
	s.localGen++
	s.localDirty = false
	if s.hooks.empty != nil && s.hooks.empty() {
		s.phase = sketchIdle
		s.clearAll()
		return
	}
	s.runLocal(s.hooks.now())
	s.scheduleRemote()
}

// Undo applies an undo action, immediately clearing when empty or debouncing remote work.
func (s *sketchScheduler) Undo(apply func()) {
	if s.phase == sketchDisposed {
		return
	}
	s.stopLocal()
	s.stopRemote()
	s.localGen++
	s.remoteGen++
	s.localDirty = false
	if s.hooks.onAbort != nil {
		s.hooks.onAbort()
	}
	if apply != nil {
		apply()
	}
	if s.hooks.empty != nil && s.hooks.empty() {
		s.phase = sketchIdle
		s.clearAll()
		return
	}
	s.runLocal(s.hooks.now())
	s.scheduleRemote()
}

// Clear cancels all pending timers and in-flight work and resets results immediately.
func (s *sketchScheduler) Clear(apply func()) {
	if s.phase == sketchDisposed {
		return
	}
	s.phase = sketchIdle
	if apply != nil {
		apply()
	}
	s.clearAll()
}

// Dispose stops all timers and invalidates future events on unmount.
func (s *sketchScheduler) Dispose() {
	if s.phase == sketchDisposed {
		return
	}
	s.phase = sketchDisposed
	s.localGen++
	s.remoteGen++
	s.stopLocal()
	s.stopRemote()
	s.localDirty = false
	if s.hooks.onAbort != nil {
		s.hooks.onAbort()
	}
}

func (v *iconStudio) sketchPad(compact func() bool, callbacks sketchCallbacks, progress func(), beside func(ui.Element)) *sketchScheduler {
	sched := newSketchScheduler(sketchHooks{
		now:             v.window.Now,
		after:           v.window.After,
		empty:           func() bool { return v.board.Pixels == (iconmatch.Raster{}) },
		sketchCallbacks: callbacks,
	})
	ui.OnCleanup(func() { sched.Dispose(); v.board.Cancel() })
	var canvas ui.Element
	radius := ui.NewSignal(4)
	erase := ui.NewSignal(false)
	size := func() float32 {
		if compact() {
			return min(216, v.window.Size().Get().Height*.26)
		}
		if beside == nil {
			return 320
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
			v.tool("Undo stroke", lucide.Undo2(), nil, func() {
				sched.Undo(v.board.Undo)
				canvas.Repaint()
			})
			v.tool("Clear drawing", lucide.Trash2(), nil, func() {
				sched.Clear(v.board.Clear)
				canvas.Repaint()
			})
			v.tool("Close drawing", lucide.X(), nil, func() { v.setPanel(browseIcons) })
		})
		progress()
		ui.Row().Style(s.Direction(s.Horizontal), s.Width(s.Fill), s.Gap(14), s.Align(s.Center), s.When(compact, s.Direction(s.Vertical), s.Gap(8))).Children(func() {
			canvas = ui.Box().Label("Drawing canvas").Style(s.Size(size), s.NoShrink(true), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(10), s.Overflow(s.Clip))
			canvas.Draw(func(p *ui.Painter, r ui.Rect) {
				if beside == nil {
					paintCheckerboardCells(p, r, 12, s.Palette.Surface, s.Palette.SurfaceHover)
				}
				paintSketch(p, r, &v.board.Pixels)
			})
			var pressPoint iconmatch.Point
			var strokeMoved bool
			canvas.OnPointer(func(e ui.PointerEvent) {
				bounds := canvas.Bounds()
				const side = iconmatch.Side
				point := iconmatch.Point{X: min(side-1, max(0, int(e.X*side/bounds.W))), Y: min(side-1, max(0, int(e.Y*side/bounds.H)))}
				switch e.Kind {
				case ui.PointerPress:
					pressPoint = point
					strokeMoved = false
					v.board.Begin(point, radius.Peek(), erase.Peek())
					sched.Press()
				case ui.PointerMove:
					if !v.board.Move(point) {
						return
					}
					strokeMoved = true
					sched.Move()
				case ui.PointerRelease:
					v.board.End(point)
					sched.Release(strokeMoved || point != pressPoint)
					strokeMoved = false
				case ui.PointerCancel:
					v.board.Cancel()
					strokeMoved = false
					sched.Cancel()
				default:
					return
				}
				canvas.Repaint()
			})
			if beside != nil {
				beside(canvas)
			}
		})
	})
	return sched
}

func (v *iconStudio) matchCell(ic iconcatalog.Item, compact func() bool) {
	el := ui.ButtonBase().Role(ui.RoleButton).Label("Match "+ic.ID).Style(s.Direction(s.Vertical), s.Width(s.Fill), s.Height(76), s.Align(s.Center), s.Justify(s.Center), s.Gap(7), s.Radius(8), s.Hover(s.Background(s.Palette.SurfaceHover)), s.When(compact, s.Height(54)), s.When(func() bool { return v.state.iconID.Get() == ic.ID }, s.Background(s.Palette.SurfacePressed))).OnClick(func() { v.state.iconID.Set(ic.ID) })
	el.Children(func() {
		v.graphic(ic).Style(s.Size(26), s.TextColor(s.Palette.Text))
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
