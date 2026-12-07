package overlay

import (
	"math"

	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/internal/anchored"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FloatingPanelOptions configures a floating panel. Position is the panel's
// top-left corner in window DIPs and caller-owned; nil keeps it in the
// panel, which then opens 16 DIPs from the window's top right corner. Width
// defaults to 320 DIPs.
type FloatingPanelOptions struct {
	Title     string
	Body      func()
	Position  *ui.Signal[ui.Point]
	Width     float32
	HideClose bool
	OnDismiss func()
	// ReturnFocus takes focus when the panel closes with focus inside it.
	ReturnFocus *ui.Element
	Ref         *ui.Element
}

// FloatingPanel floats a non-modal panel over the window while open is true.
// Its title bar drags it, and Alt with an arrow moves it while focus is
// inside, within the window. It takes no focus, has no backdrop and leaves the
// content around it usable; its close button, or Escape while focus is inside
// it, closes it.
func FloatingPanel(open *ui.Signal[bool], o FloatingPanelOptions) ui.Element {
	if open == nil {
		return ui.Element{}
	}
	c := ui.Current()
	size := c.Size()
	baseW := o.Width
	if baseW <= 0 {
		baseW = 320
	}
	pos := o.Position
	if pos == nil {
		sz := size.Peek()
		w := min(baseW, sz.Width)
		pos = ui.NewSignal(ui.Point{X: max(0, sz.Width-w-theme.Space(4)), Y: theme.Space(4)})
	}
	dismiss := func() {
		open.Set(false)
		if o.OnDismiss != nil {
			o.OnDismiss()
		}
	}

	var panel ui.Element
	ui.Watch(open.Get, func(on, was bool) {
		if was && !on && panel.Valid() && panel.FocusWithin() {
			giveFocusBack(o.ReturnFocus)
		}
	})

	ui.Show(open.Get, func() {
		ui.Overlay(func() {
			el := ui.Column().Style(
				s.Position(s.Absolute),
				s.MinHeight(0),
				s.Overflow(s.Clip),
				s.Dynamic(func() s.Attr {
					sz := size.Get()
					pw := min(baseW, sz.Width)
					ph := panel.Size().Get().Height
					p := pos.Get()
					cx := max(0, min(p.X, sz.Width-pw))
					cy := max(0, min(p.Y, max(0, sz.Height-ph)))
					return s.Of(s.Width(pw), s.MaxHeight(sz.Height), s.Left(cx), s.Top(cy))
				}),
				surfaceMotionAttr(theme.Motion().Popup, theme.Motion().Ease),
			).Role(ui.RoleDialog).Label(o.Title)
			panel = el
			if o.Ref != nil {
				el.Ref(o.Ref)
			}
			anchored.Surface(el, overlayRadius())

			closeAndReturn := func() {
				hadFocus := el.FocusWithin()
				dismiss()
				if hadFocus {
					giveFocusBack(o.ReturnFocus)
				}
			}
			el.OnShortcut(0, ui.KeyEscape, closeAndReturn)
			moveBy := func(dx, dy float32) {
				sz := size.Peek()
				pw := min(baseW, sz.Width)
				ph := el.LayoutBounds().H
				cur := pos.Peek()
				nx := max(0, min(cur.X+dx, sz.Width-pw))
				ny := max(0, min(cur.Y+dy, max(0, sz.Height-ph)))
				pos.Set(ui.Point{X: nx, Y: ny})
			}
			el.OnShortcut(ui.Alt, ui.KeyLeft, func() { moveBy(-floatingStep, 0) })
			el.OnShortcut(ui.Alt, ui.KeyRight, func() { moveBy(floatingStep, 0) })
			el.OnShortcut(ui.Alt, ui.KeyUp, func() { moveBy(0, -floatingStep) })
			el.OnShortcut(ui.Alt, ui.KeyDown, func() { moveBy(0, floatingStep) })

			el.Children(func() {
				bar := floatingHeader(o.Title, !o.HideClose, closeAndReturn).Style(s.Cursor(s.CursorMove))
				var dragStartWin, dragStartPos ui.Point
				var dragging bool
				bar.OnPointer(func(ev ui.PointerEvent) {
					switch ev.Kind {
					case ui.PointerPress:
						if ev.Button == 0 {
							dragging = true
							dragStartWin = ev.Window
							dragStartPos = pos.Peek()
						}
					case ui.PointerMove:
						if dragging {
							sz := size.Peek()
							pw := min(baseW, sz.Width)
							ph := el.LayoutBounds().H
							nx := max(0, min(dragStartPos.X+ev.Window.X-dragStartWin.X, sz.Width-pw))
							ny := max(0, min(dragStartPos.Y+ev.Window.Y-dragStartWin.Y, max(0, sz.Height-ph)))
							pos.Set(ui.Point{X: nx, Y: ny})
						}
					case ui.PointerRelease, ui.PointerCancel:
						dragging = false
					}
				})
				if o.Body != nil {
					ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Padding(theme.Space(4))).Children(o.Body)
				}
			})
		})
	})
	return panel
}

// floatingHeader builds the title row floating surfaces share: the title and
// an optional close button over a hairline.
func floatingHeader(title string, closable bool, close func()) ui.Element {
	c := ui.Current()
	bar := ui.Row().Style(
		s.Width(s.Fill),
		s.NoShrink(true),
		s.Align(s.Center),
		s.Gap(theme.Space(2)),
		s.MinHeight(theme.ScaleFor(c, theme.Space(10))),
		s.Padding(theme.Space(2), theme.Space(2), theme.Space(2), theme.Space(4)),
		s.BorderColor(func() s.Color { return theme.ColorsFor(c).Border }),
		s.BorderWidth(0, 0, theme.Hairline, 0),
	)
	bar.Children(func() {
		style.Text(ui.Text(title), theme.SM()).Style(
			s.FontWeight(theme.WeightSemibold),
			s.SingleLine(true),
			s.Grow(1),
			s.Basis(0),
			s.MinWidth(0),
		)
		if closable {
			mygoui.CloseButton(mygoui.CloseButtonOptions{Label: locale.M().Close, OnClick: close})
		}
	})
	return bar
}

// FloatingSheetOptions configures a floating sheet. Height is caller-owned
// and follows the handle between MinHeight (160 DIPs by default) and
// MaxHeight (80% of the container by default); nil keeps it in the sheet,
// starting at MinHeight. HideHandle fixes the height.
type FloatingSheetOptions struct {
	Title       string
	Body        func()
	Height      *ui.Signal[float32]
	MinHeight   float32
	MaxHeight   float32
	HideHandle  bool
	HideClose   bool
	OnDismiss   func()
	ReturnFocus *ui.Element
	Ref         *ui.Element
}

// floatingStep is how far an arrow key moves a panel or resizes a sheet.
const floatingStep = 24

// FloatingSheet presents a non-modal sheet rising from the bottom edge of
// the container it is built in, which it covers without taking its input:
// build it last in a container that holds the content it floats over. It has
// no backdrop and takes no focus. Its handle resizes it by dragging, or
// while focused with the Up and Down arrows, Home to MinHeight and End to
// MaxHeight; its close button, or Escape while focus is inside it, closes it.
func FloatingSheet(open *ui.Signal[bool], o FloatingSheetOptions) ui.Element {
	if open == nil {
		return ui.Element{}
	}
	c := ui.Current()
	lo := o.MinHeight
	if lo <= 0 {
		lo = 160
	}
	height := o.Height
	if height == nil {
		height = ui.NewSignal(lo)
	}
	frame := ui.Column().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0), s.Justify(s.End)).PassThrough(true)
	frameSize := frame.Size()

	bounds := func() (float32, float32) {
		hi := float32(math.Inf(1))
		if o.MaxHeight > 0 {
			hi = o.MaxHeight
		}
		if ch := frameSize.Get().Height; ch > 0 {
			if o.MaxHeight <= 0 {
				hi = ch * 0.8
			}
			hi = min(hi, ch)
		}
		return min(lo, hi), hi
	}
	clampedHeight := func() float32 {
		minH, hi := bounds()
		return max(min(height.Get(), hi), minH)
	}

	var rise ui.Element
	dismiss := func() {
		hadFocus := rise.Valid() && rise.FocusWithin()
		open.Set(false)
		if o.OnDismiss != nil {
			o.OnDismiss()
		}
		if hadFocus {
			giveFocusBack(o.ReturnFocus)
		}
	}
	ui.Watch(open.Get, func(on, was bool) {
		if was && !on && rise.Valid() && rise.FocusWithin() {
			giveFocusBack(o.ReturnFocus)
		}
	})

	radius := overlayRadius()
	m := theme.Motion()
	frame.Children(func() {
		ui.Show(open.Get, func() {
			motionAttr := ui.Animate(&stillOverlayTransition)
			if !theme.ReduceMotionFor(c) {
				y := max(height.Peek(), lo)
				motionAttr = s.Of(
					ui.Animate(&ui.Transition{
						Size:      true,
						Pose:      true,
						Animation: ui.Animation{Duration: m.Drawer, Ease: m.EaseDrawer},
					}),
					s.Enter(s.Y(y)),
					s.Exit(s.Y(y)),
				)
			}
			el := ui.Column().Style(
				s.Width(s.Fill),
				s.NoShrink(true),
				s.Overflow(s.Clip),
				s.BorderWidth(theme.Hairline, theme.Hairline, 0, theme.Hairline),
				s.Radius(radius, radius, 0, 0),
				s.Dynamic(func() s.Attr {
					t := theme.ColorsFor(c)
					h := clampedHeight()
					return s.Of(
						s.Height(h),
						s.Background(t.Popover),
						s.TextColor(t.PopoverForeground),
						s.BorderColor(t.Border),
					)
				}),
				motionAttr,
			).Role(ui.RoleDialog).Label(o.Title)
			rise = el
			if o.Ref != nil {
				el.Ref(o.Ref)
			}
			panelElevation(el)
			el.OnShortcut(0, ui.KeyEscape, dismiss)
			el.Children(func() {
				sheet := ui.Column().Style(
					s.Width(s.Fill),
					s.NoShrink(true),
					s.Height(clampedHeight),
				)
				sheet.Children(func() {
					if !o.HideHandle {
						floatingSheetHandle(height, bounds, clampedHeight)
					}
					floatingHeader(o.Title, !o.HideClose, dismiss)
					if o.Body != nil {
						ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Padding(theme.Space(4))).Children(o.Body)
					}
				})
			})
		})
	})
	return frame
}

func floatingSheetHandle(height *ui.Signal[float32], bounds func() (float32, float32), clampedHeight func() float32) {
	grab := ui.Box().Style(
		s.Width(s.Fill),
		s.NoShrink(true),
		s.Padding(theme.Space(2), 0, 0, 0),
		s.Cursor(s.CursorResizeNS),
	).Focusable().FocusRing(true).Role(ui.RoleSplitter).Label(locale.M().Resize)

	setH := func(v float32) {
		minH, hi := bounds()
		height.Set(max(min(v, hi), minH))
	}
	var dragStartY, dragStartH float32
	var dragging bool
	grab.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 0 {
				dragging = true
				dragStartY = ev.Window.Y
				dragStartH = height.Peek()
			}
		case ui.PointerMove:
			if dragging {
				setH(dragStartH - (ev.Window.Y - dragStartY))
			}
		case ui.PointerRelease, ui.PointerCancel:
			dragging = false
		}
	})
	grab.OnShortcut(0, ui.KeyUp, func() { setH(height.Peek() + floatingStep) })
	grab.OnShortcut(0, ui.KeyDown, func() { setH(height.Peek() - floatingStep) })
	grab.OnShortcut(0, ui.KeyHome, func() {
		minH, _ := bounds()
		height.Set(minH)
	})
	grab.OnShortcut(0, ui.KeyEnd, func() {
		_, hi := bounds()
		if !math.IsInf(float64(hi), 1) {
			height.Set(hi)
		}
	})
	// Keep accessible value range updated once container height is known.
	ui.Effect(func() {
		minH, hi := bounds()
		if !math.IsInf(float64(hi), 1) {
			grab.Range(float64(minH), float64(hi), float64(clampedHeight())).Step(floatingStep)
		}
	})
	grab.Children(func() { drawerHandle(0) })
}
