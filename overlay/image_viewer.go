package overlay

import (
	"math"
	"strconv"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/internal/anchored"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/internal/touchhint"
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ImageViewerItem is one decoded image and its accessible label.
type ImageViewerItem struct {
	Source ui.ImageSource
	Label  string
}

// ImageViewerOptions configures an image preview. Index is the caller-owned
// image shown; nil keeps it in the viewer, starting at the first. The
// library loads nothing: every Source is already decoded.
type ImageViewerOptions struct {
	Images    []ImageViewerItem
	Index     *ui.Signal[int]
	OnDismiss func()
	Ref       *ui.Element
}

const (
	viewerMaxZoom  = 8
	viewerZoomStep = 1.5
	// viewerWheelZoom is the zoom's exponent per DIP the wheel scrolls.
	viewerWheelZoom = 0.002
)

type viewerCamera struct {
	zoom, x, y float32
	smooth     bool
}

func viewerClampPan(fitW, fitH, viewW, viewH, zoom, x, y float32) (float32, float32) {
	axis := func(at, size, view float32) float32 {
		slack := (size*zoom - view) / 2
		if slack <= 0 {
			return 0
		}
		return min(max(at, -slack), slack)
	}
	return axis(x, fitW, viewW), axis(y, fitH, viewH)
}

func viewerFit(src ui.ImageSource, w, h float32) (float32, float32) {
	iw, ih := ui.ImageSize(src)
	if iw <= 0 || ih <= 0 {
		return 0, 0
	}
	k := max(0, min((w-2*theme.Space(6))/iw, (h-2*theme.Space(16))/ih, 1))
	return iw * k, ih * k
}

// ImageViewer previews caller-provided images over a dimmed window while
// open is true. The image fits the window; the toolbar, the + - and 0 keys
// and the wheel zoom it, and dragging pans it while zoomed. The arrows and
// the side buttons step through several images, mirrored right to left. Escape,
// the close button or a press outside the image dismisses it. It is modal: the
// native dialog base keeps and restores focus.
func ImageViewer(open *ui.Signal[bool], o ImageViewerOptions) ui.Element {
	if open == nil || len(o.Images) == 0 {
		return ui.Element{}
	}
	c := ui.Current()
	size := c.Size()
	n := len(o.Images)
	index := o.Index
	if index == nil {
		index = ui.NewSignal(0)
	}
	clampIdx := func(i int) int { return max(0, min(i, n-1)) }

	shown, closeFn := dialogRelay(open, o.OnDismiss)
	var out ui.Element
	ui.DialogBase(shown, func(back, panel ui.Element) {
		out = panel
		if o.Ref != nil {
			panel.Ref(o.Ref)
		}
		paintBackdrop(back, ModalBackdropBlur)
		panel.Style(
			s.Dynamic(func() s.Attr {
				sz := size.Get()
				return s.Of(s.Width(sz.Width), s.Height(sz.Height))
			}),
			surfaceMotionAttr(theme.Motion().Dialog, theme.Motion().EaseTravel),
		)

		cam := ui.NewSignal(viewerCamera{zoom: 1})
		ui.Watch(index.Get, func(_, _ int) {
			cam.Set(viewerCamera{zoom: 1})
		})
		step := func(by int) {
			cur := clampIdx(index.Peek())
			if to := cur + by; to >= 0 && to < n {
				index.Set(to)
			}
		}
		setZoom := func(zoom, ax, ay float32, smooth bool) {
			cur := cam.Peek()
			sz := size.Peek()
			fitW, fitH := viewerFit(o.Images[clampIdx(index.Peek())].Source, sz.Width, sz.Height)
			z := min(max(zoom, 1), viewerMaxZoom)
			k := z / cur.zoom
			nx, ny := ax-k*(ax-cur.x), ay-k*(ay-cur.y)
			nx, ny = viewerClampPan(fitW, fitH, sz.Width, sz.Height, z, nx, ny)
			cam.Set(viewerCamera{zoom: z, x: nx, y: ny, smooth: smooth})
		}

		// The arrows step the way the images run: right to left, Left goes forward.
		panel.OverlayShortcut(0, ui.KeyEscape, closeFn)
		panel.OverlayShortcut(0, ui.KeyLeft, func() {
			if c.Direction() == ui.RightToLeft {
				step(1)
				return
			}
			step(-1)
		})
		panel.OverlayShortcut(0, ui.KeyRight, func() {
			if c.Direction() == ui.RightToLeft {
				step(-1)
				return
			}
			step(1)
		})
		panel.OverlayShortcut(0, ui.KeyEqual, func() { setZoom(cam.Peek().zoom*viewerZoomStep, 0, 0, true) })
		panel.OverlayShortcut(ui.Shift, ui.KeyEqual, func() { setZoom(cam.Peek().zoom*viewerZoomStep, 0, 0, true) })
		panel.OverlayShortcut(0, ui.KeyMinus, func() { setZoom(cam.Peek().zoom/viewerZoomStep, 0, 0, true) })
		panel.OverlayShortcut(0, ui.Key0, func() { cam.Set(viewerCamera{zoom: 1, smooth: true}) })
		panel.Label(func() string { return o.Images[clampIdx(index.Get())].Label })

		targetGeo := ui.NewMemo(func() ui.Rect {
			sz := size.Get()
			cur := cam.Get()
			item := o.Images[clampIdx(index.Get())]
			fitW, fitH := viewerFit(item.Source, sz.Width, sz.Height)
			cx, cy := viewerClampPan(fitW, fitH, sz.Width, sz.Height, cur.zoom, cur.x, cur.y)
			imgW, imgH := fitW*cur.zoom, fitH*cur.zoom
			return ui.Rect{X: sz.Width/2 + cx - imgW/2, Y: sz.Height/2 + cy - imgH/2, W: imgW, H: imgH}
		})

		m := theme.Motion()
		glideAnim := ui.Animation{Duration: m.Reveal, Ease: m.EaseTravel}
		r0 := targetGeo.Peek()
		animLeft := ui.NewAnimated(r0.X, glideAnim)
		animTop := ui.NewAnimated(r0.Y, glideAnim)
		animW := ui.NewAnimated(r0.W, glideAnim)
		animH := ui.NewAnimated(r0.H, glideAnim)
		ui.Watch(targetGeo.Get, func(r, _ ui.Rect) {
			if cam.Peek().smooth {
				animLeft.Set(r.X)
				animTop.Set(r.Y)
				animW.Set(r.W)
				animH.Set(r.H)
				return
			}
			animLeft.Jump(r.X)
			animTop.Jump(r.Y)
			animW.Jump(r.W)
			animH.Jump(r.H)
		})

		stage := ui.Box().Style(
			s.Position(s.Absolute),
			s.Left(0), s.Top(0), s.Right(0), s.Bottom(0),
			s.Dynamic(func() s.Attr {
				if cam.Get().zoom > 1 {
					return s.Cursor(s.CursorGrab)
				}
				return s.Attr{}
			}),
		)
		stage.OnScroll(func(ev ui.ScrollEvent) bool {
			sz := size.Peek()
			cur := cam.Peek()
			setZoom(cur.zoom*float32(math.Exp(float64(-ev.DY*viewerWheelZoom))), ev.X-sz.Width/2, ev.Y-sz.Height/2, false)
			return true
		})
		stage.OnPinch(func(ev ui.Pinch) {
			sz := size.Peek()
			cur := cam.Peek()
			setZoom(cur.zoom*ev.Scale, ev.X-sz.Width/2, ev.Y-sz.Height/2, false)
		})

		var dragDown, dragCam ui.Point
		var held, panned bool
		stage.OnPointer(func(ev ui.PointerEvent) {
			switch ev.Kind {
			case ui.PointerPress:
				if ev.Button == 0 {
					held = true
					panned = false
					dragDown = ev.Window
					cur := cam.Peek()
					dragCam = ui.Point{X: cur.x, Y: cur.y}
					touchhint.Held(true)
				}
			case ui.PointerMove:
				if held {
					dx := ev.Window.X - dragDown.X
					dy := ev.Window.Y - dragDown.Y
					if max(dx, -dx) > 3 || max(dy, -dy) > 3 {
						panned = true
					}
					if panned {
						cur := cam.Peek()
						sz := size.Peek()
						fitW, fitH := viewerFit(o.Images[clampIdx(index.Peek())].Source, sz.Width, sz.Height)
						nx, ny := viewerClampPan(fitW, fitH, sz.Width, sz.Height, cur.zoom, dragCam.X+dx, dragCam.Y+dy)
						cam.Set(viewerCamera{zoom: cur.zoom, x: nx, y: ny, smooth: false})
					}
				}
			case ui.PointerRelease:
				if held {
					held = false
					touchhint.Held(false)
					if !panned {
						r := targetGeo.Peek()
						if ev.X < r.X || ev.X >= r.X+r.W || ev.Y < r.Y || ev.Y >= r.Y+r.H {
							closeFn()
						}
					}
				}
			case ui.PointerCancel:
				held = false
				touchhint.Held(false)
			}
		})

		stage.Children(func() {
			ui.Image(func() ui.ImageSource { return o.Images[clampIdx(index.Get())].Source }).
				Fit(ui.Contain).
				ContentTransition(ui.ContentTransition{Animation: ui.Animation{Duration: m.State, Ease: m.Ease}}).
				Style(
					s.Position(s.Absolute),
					s.Left(animLeft.Get),
					s.Top(animTop.Get),
					s.Width(animW.Get),
					s.Height(animH.Get),
				).
				Label(func() string { return o.Images[clampIdx(index.Get())].Label }).
				IgnoreInput(true)
		})

		viewerControls(c, cam, index, n, step, func(zoom float32) { setZoom(zoom, 0, 0, true) }, func() { cam.Set(viewerCamera{zoom: 1, smooth: true}) }, closeFn)
	})
	return out
}

func viewerControls(c *ui.Context, cam *ui.Signal[viewerCamera], index *ui.Signal[int], n int, step func(int), stepZoom func(float32), restore, closeFn func()) {
	msg := locale.M()
	button := func(icon *ui.SVG, iconFunc func() *ui.SVG, label string, disabled func() bool, fn func()) {
		mygoui.Button(mygoui.ButtonOptions{
			Label: label, Icon: icon, IconFunc: iconFunc, IconOnly: true, Variant: mygoui.ButtonGhost,
			Size: theme.ButtonSmall, DisabledFunc: disabled, OnClick: fn,
		})
	}
	pill := func() ui.Element {
		row := ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Gap(theme.Space(0.5)), s.Padding(theme.Space(1)))
		return anchored.Surface(row, theme.RadiusScale().XL)
	}
	edge := float32(theme.Space(4))

	pill().Style(s.Position(s.Absolute), s.Top(edge), s.InsetEnd(edge)).Children(func() {
		button(lucide.X(), nil, msg.Close, nil, closeFn)
	})
	if n > 1 {
		side := func() ui.Element {
			return ui.Column().Style(s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Justify(s.Center)).PassThrough(true)
		}
		dirIcon := func(forward bool) func() *ui.SVG {
			return func() *ui.SVG {
				if forward != (c.Direction() == ui.RightToLeft) {
					return lucide.ChevronRight()
				}
				return lucide.ChevronLeft()
			}
		}
		side().Style(s.InsetStart(edge)).Children(func() {
			pill().Children(func() {
				button(nil, dirIcon(false), msg.Previous, func() bool { return index.Get() <= 0 }, func() { step(-1) })
			})
		})
		side().Style(s.InsetEnd(edge)).Children(func() {
			pill().Children(func() {
				button(nil, dirIcon(true), msg.Next, func() bool { return index.Get() >= n-1 }, func() { step(1) })
			})
		})
	}
	bar := ui.Row().Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(edge), s.Justify(s.Center)).PassThrough(true)
	bar.Children(func() {
		pill().Role(ui.RoleToolbar).Children(func() {
			button(lucide.ZoomOut(), nil, msg.ZoomOut, nil, func() { stepZoom(cam.Peek().zoom / viewerZoomStep) })
			style.Text(ui.Text(func() string {
				return strconv.Itoa(int(math.Round(float64(cam.Get().zoom)*100))) + "%"
			}), theme.XS()).Style(
				s.FontFeatures("tnum"),
				s.TextAlign(s.Center),
				s.Width(theme.ScaleFor(c, theme.Space(12))),
				s.TextColor(func() s.Color { return theme.ColorsFor(c).MutedForeground }),
			)
			button(lucide.ZoomIn(), nil, msg.ZoomIn, nil, func() { stepZoom(cam.Peek().zoom * viewerZoomStep) })
			button(lucide.RotateCcw(), nil, msg.ResetZoom, nil, restore)
		})
	})
}
