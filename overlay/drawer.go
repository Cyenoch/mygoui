package overlay

import (
	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DrawerSide is the window edge a drawer slides from.
type DrawerSide uint8

const (
	// DrawerBottom is the default drawer placement.
	DrawerBottom DrawerSide = iota
	DrawerTop
	DrawerLeft
	DrawerRight
)

// DrawerOptions configures an edge drawer.
type DrawerOptions struct {
	Side                 DrawerSide
	Backdrop             ModalBackdrop
	Title                string
	Description          string
	Header, Body, Footer func()
	BodyLabel            string
	// Width overrides the default 448 DIP side width. A side drawer keeps
	// 48 DIPs of the window visible. Height overrides the content-sized
	// extent of a top or bottom drawer.
	Width, Height float32
	// Inset floats the panel 16 DIPs from its edges at widths of 640 or more.
	Inset bool
	// Handle shows a visual bar at the center of the inward-facing edge.
	Handle bool
	// ShowClose adds a close button, which is hidden by default.
	ShowClose bool
	// HideClose overrides ShowClose.
	HideClose bool
	// PreventDismiss blocks swipe, backdrop and Escape dismissal. A close
	// button supplied with ShowClose remains an explicit dismissal action.
	PreventDismiss bool
	OnDismiss      func()
	Ref            *ui.Element
}

func drawerEdge(c *ui.Context, side DrawerSide) (edge DrawerSide, motionSide mygoui.Side) {
	edge = side
	if c.Direction() == ui.RightToLeft {
		switch side {
		case DrawerLeft:
			edge = DrawerRight
		case DrawerRight:
			edge = DrawerLeft
		}
	}
	motionSide = mygoui.SideBottom
	switch side {
	case DrawerLeft:
		motionSide = mygoui.SideLeft
	case DrawerRight:
		motionSide = mygoui.SideRight
	case DrawerTop:
		motionSide = mygoui.SideTop
	}
	return edge, motionSide
}

// Drawer shows a modal panel attached to an edge, rounding the corners facing
// the window. Inset opts into a floating panel on wider windows. Drag the
// middle of its inward-facing edge outward to dismiss; the body keeps its
// native scrolling. Focus and dismissal use the native dialog base.
func Drawer(open *ui.Signal[bool], o DrawerOptions) ui.Element {
	if open == nil {
		return ui.Element{}
	}
	c := ui.Current()
	size := c.Size()
	side := o.Side
	edgeOf := func() DrawerSide {
		e, _ := drawerEdge(c, side)
		return e
	}
	_, motionSide := drawerEdge(c, side)
	insetOf := func(w float32) float32 {
		if o.Inset && w >= 640 {
			return theme.Space(4)
		}
		return 0
	}

	var out ui.Element
	openModalLayer(open, o.PreventDismiss, o.PreventDismiss, o.OnDismiss, func(back, panel ui.Element, closeFn func()) {
		out = panel
		if o.Ref != nil {
			panel.Ref(o.Ref)
		}
		panelSize := panel.Size()
		distanceOf := func() float32 {
			sz := size.Get()
			w, h := sz.Width, sz.Height
			inset := insetOf(w)
			capW := max(float32(0), min(max(0, w-2*inset), w-theme.Space(12)))
			capH := max(float32(0), min(max(0, h-2*inset), h-theme.Space(12)))
			if side == DrawerLeft || side == DrawerRight {
				bw := o.Width
				if bw <= 0 {
					bw = 448
				}
				return min(bw, capW) + inset
			}
			if ph := panelSize.Get().Height; ph > 0 {
				return ph + inset
			}
			if o.Height > 0 {
				return min(o.Height, capH) + inset
			}
			return capH + inset
		}

		paintBackdrop(back, o.Backdrop)
		layoutDrawer(back, side, func() float32 { return insetOf(size.Get().Width) })

		radius := theme.RadiusScale().XXL
		cornersAt := func() [4]float32 {
			if insetOf(size.Get().Width) > 0 {
				return [4]float32{radius, radius, radius, radius}
			}
			switch side {
			case DrawerLeft, DrawerRight:
				if edgeOf() == DrawerLeft {
					return [4]float32{0, radius, radius, 0}
				}
				return [4]float32{radius, 0, 0, radius}
			case DrawerTop:
				return [4]float32{0, 0, radius, radius}
			default:
				return [4]float32{radius, radius, 0, 0}
			}
		}

		dragShown, dragBounds := drawerDrag(c, panel, edgeOf, distanceOf, o, func() { closeFn() })
		back.Style(s.Opacity(func() float32 {
			d := distanceOf()
			if d <= 0 {
				return 1
			}
			p := dragShown.Get()
			moved := p.Y
			if side == DrawerLeft || side == DrawerRight {
				moved = p.X
			}
			return 1 - min(max(moved, -moved)/d, 1)
		}))

		m := theme.Motion()
		panel.Style(
			s.Direction(s.Vertical),
			s.MinHeight(0),
			s.BorderWidth(theme.Hairline),
			s.Dynamic(func() s.Attr {
				t := theme.ColorsFor(c)
				sz := size.Get()
				w, h := sz.Width, sz.Height
				inset := insetOf(w)
				availW := max(float32(0), w-2*inset)
				availH := max(float32(0), h-2*inset)
				capW := max(float32(0), min(availW, w-theme.Space(12)))
				capH := max(float32(0), min(availH, h-theme.Space(12)))
				k := cornersAt()
				attrs := []s.Attr{
					s.Background(t.Popover),
					s.TextColor(t.PopoverForeground),
					s.BorderColor(t.Border),
					s.Radius(k[0], k[1], k[2], k[3]),
				}
				switch side {
				case DrawerLeft, DrawerRight:
					bw := o.Width
					if bw <= 0 {
						bw = 448
					}
					attrs = append(attrs, s.Width(min(bw, capW)), s.MaxWidth(capW), s.Height(availH))
				default:
					attrs = append(attrs, s.Width(s.Fill), s.MaxHeight(capH))
					if o.Height > 0 {
						attrs = append(attrs, s.Height(min(o.Height, capH)))
					}
				}
				return s.Of(attrs...)
			}),
			edgeMotionAttr(c, motionSide, ui.Untrack(distanceOf), m.Drawer, m.EaseDrawer),
			ui.LivePose(func() s.Transform {
				p := dragShown.Get()
				return s.Transform{X: p.X, Y: p.Y}
			}),
		)
		_ = dragBounds
		panelElevation(panel)
		panel.Label(o.Title)
		if o.Description != "" {
			panel.Description(o.Description)
		}
		if o.Handle && side == DrawerBottom {
			drawerHandle(theme.Space(2)).Style(s.Margin(theme.Space(6), 0, 0, 0))
		}
		contentHeight := func() float32 {
			sz := size.Get()
			w, h := sz.Width, sz.Height
			inset := insetOf(w)
			availH := max(float32(0), h-2*inset)
			capH := max(float32(0), min(availH, h-theme.Space(12)))
			ch := capH
			if side == DrawerLeft || side == DrawerRight {
				ch = availH
			} else if o.Height > 0 {
				ch = min(o.Height, capH)
			}
			if o.Handle && (side == DrawerBottom || side == DrawerTop) {
				ch -= theme.Space(6) + theme.Space(1) + theme.Space(2)
			}
			return ch
		}
		fillPanel(panel, chrome{
			title:            o.Title,
			description:      o.Description,
			header:           o.Header,
			body:             o.Body,
			footer:           o.Footer,
			bodyLabel:        o.BodyLabel,
			hideClose:        !o.ShowClose || o.HideClose,
			onClose:          closeFn,
			titleStyle:       theme.H4(),
			descriptionStyle: theme.SM(),
			padding:          theme.Space(6),
			headerGap:        theme.Space(2),
			maxHeight:        contentHeight,
			fillHeight:       side == DrawerLeft || side == DrawerRight || o.Height > 0,
			corners:          func() [4]float32 { return innerCorners(cornersAt()) },
		})
		if o.Handle && side == DrawerTop {
			// Keep the handle near the edge, below the content.
			handle := drawerHandle(0)
			if o.Height > 0 {
				panel.Style(s.Padding(0, 0, theme.Space(3), 0))
				handle.Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(theme.Space(2)))
			} else {
				panel.Style(s.Padding(0, 0, theme.Space(2), 0))
			}
		}
	})
	return out
}

// drawerDrag keeps the swipe separate from the scrollable body and controls.
func drawerDrag(c *ui.Context, panel ui.Element, edgeOf func() DrawerSide, travelFunc func() float32, o DrawerOptions, closeFn func()) (*ui.Signal[ui.Point], *ui.Rect) {
	off := ui.NewSignal(ui.Point{})
	dragShown := ui.NewSignal(ui.Point{})
	grab := ui.Box().Style(s.Position(s.Absolute)).Role(ui.RoleNone).KeepFocus()
	grabLength := theme.Space(12) + theme.Space(6)
	grabWidth := theme.Space(8)
	axis := s.Vertical
	if e := ui.Untrack(edgeOf); e == DrawerLeft || e == DrawerRight {
		axis = s.Horizontal
	}
	panelSize := panel.Size()

	bounds := &ui.Rect{}
	updateBounds := func() float32 {
		travel := max(travelFunc(), 0)
		switch edgeOf() {
		case DrawerLeft:
			*bounds = ui.Rect{X: -travel, W: travel}
		case DrawerRight:
			*bounds = ui.Rect{W: travel}
		case DrawerTop:
			*bounds = ui.Rect{Y: -travel, H: travel}
		default:
			*bounds = ui.Rect{H: travel}
		}
		return travel
	}
	updateBounds()
	ui.Effect(func() { updateBounds() })

	var dismissed bool
	dismissing := false
	grab.Draggable(off, ui.DraggableOptions{
		Axis: axis, Bounds: bounds, Rigid: true,
		Animation: sheetEnterAnimation(),
		Shown:     dragShown,
		Snap: func(p ui.Point) ui.Point {
			_ = updateBounds()
			ps := panelSize.Peek()
			extent := ps.Height
			moved := p.Y
			if axis == s.Horizontal {
				extent = ps.Width
				moved = p.X
			}
			if !o.PreventDismiss && max(moved, -moved) > sheetDismissAt(extent) {
				dismissing = true
				return p
			}
			dismissing = false
			return ui.Point{}
		},
		OnDragEnd: func(ui.Point) {
			if dismissing && !dismissed {
				dismissing = false
				dismissed = true
				closeFn()
			}
		},
	})
	grab.Style(
		s.Dynamic(func() s.Attr {
			switch edgeOf() {
			case DrawerLeft:
				return s.Of(s.Right(0), s.Top(s.Percent(50)), s.Width(grabWidth), s.Height(grabLength), s.Y(-grabLength/2))
			case DrawerRight:
				return s.Of(s.Left(0), s.Top(s.Percent(50)), s.Width(grabWidth), s.Height(grabLength), s.Y(-grabLength/2))
			case DrawerTop:
				return s.Of(s.Bottom(0), s.Left(s.Percent(50)), s.Width(grabLength), s.Height(grabWidth), s.X(-grabLength/2))
			default:
				return s.Of(s.Top(0), s.Left(s.Percent(50)), s.Width(grabLength), s.Height(grabWidth), s.X(-grabLength/2))
			}
		}),
		ui.LivePose(func() s.Transform {
			p := dragShown.Get()
			return s.Transform{X: -p.X, Y: -p.Y}
		}),
	)
	if o.Handle && axis == s.Horizontal {
		grab.Style(s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Box().Style(
				s.Width(theme.Space(1)),
				s.Height(theme.Space(12)),
				s.Radius(theme.RadiusScale().XS),
				s.Background(func() s.Color { return theme.ColorsFor(c).Input }),
			)
		})
	}
	return dragShown, bounds
}

// BottomSheetOptions configures a draggable native bottom sheet.
type BottomSheetOptions struct {
	Backdrop             ModalBackdrop
	Title                string
	Description          string
	Header, Body, Footer func()
	BodyLabel            string
	// Height fixes the panel height; zero sizes it to its content. Both
	// are capped by 85% of the window or its 16 DIP gutters, whichever is
	// the tighter.
	Height float32
	// HideHandle removes the drag handle and the swipe it owns; the
	// backdrop, Escape and the close button still dismiss the sheet.
	HideHandle     bool
	HideClose      bool
	PreventDismiss bool
	OnDismiss      func()
	Ref            *ui.Element
}

// BottomSheet shows a floating bottom panel: an overlay surface, 16 DIPs from
// the left, right and bottom window edges, with all four corners rounded, a
// centered separator handle and 24 DIP padding. It slides up from below the
// window and its handle drags it down to dismiss. It is modal, so the native
// dialog base keeps and restores the focus.
func BottomSheet(open *ui.Signal[bool], o BottomSheetOptions) ui.Element {
	if open == nil {
		return ui.Element{}
	}
	c := ui.Current()
	size := c.Size()
	margin := float32(theme.Space(4))
	var out ui.Element
	openModalLayer(open, o.PreventDismiss, o.PreventDismiss, o.OnDismiss, func(back, panel ui.Element, closeFn func()) {
		out = panel
		if o.Ref != nil {
			panel.Ref(o.Ref)
		}
		travelOf := func() float32 { return max(size.Get().Height, 0) }
		capHOf := func() float32 {
			h := size.Get().Height
			return min(h*0.85, max(float32(0), h-2*margin))
		}
		radius := overlayRadius()

		paintBackdrop(back, o.Backdrop)
		layoutEdge(back, DrawerBottom)

		off := ui.NewSignal(ui.Point{})
		dragShown := ui.NewSignal(ui.Point{})
		dropClose := func() {
			travel := travelOf()
			if theme.ReduceMotionFor(c) || o.HideHandle || travel <= 0 {
				closeFn()
				return
			}
			off.Set(ui.Point{Y: travel})
		}
		var swipedOut bool
		if !o.HideHandle {
			sheetDrag(panel, off, dragShown, travelOf, o.PreventDismiss, &swipedOut, func() { closeFn() })
		}

		back.Style(s.Opacity(func() float32 {
			t := travelOf()
			drop := dragShown.Get().Y
			if t > 0 && drop > 0 {
				return 1 - min(drop/t, 1)
			}
			return 1
		}))

		m := theme.Motion()
		panel.Style(
			s.Direction(s.Vertical),
			s.Width(s.Fill),
			s.MinHeight(0),
			s.Radius(radius),
			s.BorderWidth(theme.Hairline),
			s.Dynamic(func() s.Attr {
				t := theme.ColorsFor(c)
				w := size.Get().Width
				availW := max(float32(0), w-2*margin)
				capH := capHOf()
				attrs := []s.Attr{
					s.MaxWidth(availW),
					s.MaxHeight(capH),
					s.Background(t.Popover),
					s.TextColor(t.PopoverForeground),
					s.BorderColor(t.Border),
				}
				if o.Height > 0 {
					attrs = append(attrs, s.Height(min(o.Height, capH)))
				}
				return s.Of(attrs...)
			}),
			edgeMotionAttr(c, mygoui.SideBottom, ui.Untrack(travelOf), m.Drawer, m.EaseDrawer),
			ui.LivePose(func() s.Transform {
				return s.Transform{Y: dragShown.Get().Y}
			}),
		)
		panelElevation(panel)
		panel.Label(o.Title)
		if o.Description != "" {
			panel.Description(o.Description)
		}
		if !o.HideHandle {
			drawerHandle(theme.Space(2)).Style(s.Margin(theme.Space(6), 0, 0, 0))
		}
		contentHeight := func() float32 {
			ch := capHOf()
			if o.Height > 0 {
				ch = min(o.Height, ch)
			}
			if !o.HideHandle {
				ch -= theme.Space(6) + theme.Space(1) + theme.Space(2)
			}
			return ch
		}
		fillPanel(panel, chrome{
			title:            o.Title,
			description:      o.Description,
			header:           o.Header,
			body:             o.Body,
			footer:           o.Footer,
			bodyLabel:        o.BodyLabel,
			hideClose:        o.HideClose,
			onClose:          dropClose,
			titleStyle:       theme.H4(),
			descriptionStyle: theme.SM(),
			padding:          theme.Space(6),
			headerGap:        theme.Space(2),
			maxHeight:        contentHeight,
			fillHeight:       o.Height > 0,
			corners:          func() [4]float32 { return innerCorners([4]float32{radius, radius, radius, radius}) },
		})
	})
	return out
}

func sheetEnterAnimation() ui.Animation {
	m := theme.Motion()
	return ui.Animation{Duration: m.Drawer, Ease: m.EaseDrawer}
}

func sheetGrabHeight() float32 { return theme.Space(5) + theme.Space(1) + theme.Space(2) }

const (
	sheetDismissDrag = 96
	sheetDismissPart = 0.3
)

func sheetDrag(panel ui.Element, off, dragShown *ui.Signal[ui.Point], travelFunc func() float32, prevent bool, swipedOut *bool, closeFn func()) {
	grab := ui.Box().Style(
		s.Position(s.Absolute),
		s.Top(0),
		s.InsetStart(0),
		s.Height(sheetGrabHeight()),
		s.InsetEnd(theme.Space(4)+closeButtonSize()+theme.Space(2)),
		ui.LivePose(func() s.Transform { return s.Transform{Y: -dragShown.Get().Y} }),
	).Role(ui.RoleNone).KeepFocus()

	bounds := &ui.Rect{H: max(travelFunc(), 0)}
	ui.Effect(func() { bounds.H = max(travelFunc(), 0) })

	dismissing := false
	grab.Draggable(off, ui.DraggableOptions{
		Axis:      s.Vertical,
		Bounds:    bounds,
		Rigid:     true,
		Animation: sheetEnterAnimation(),
		Shown:     dragShown,
		Snap: func(p ui.Point) ui.Point {
			travel := max(travelFunc(), 0)
			if !prevent && p.Y > sheetDismissAt(panel.Bounds().H) {
				dismissing = true
				return ui.Point{Y: travel}
			}
			dismissing = false
			return ui.Point{}
		},
		OnSettle: func(at ui.Point) {
			if !*swipedOut && (dismissing || off.Peek().Y > 0) && at.Y > 0 {
				*swipedOut = true
				closeFn()
			}
		},
	})
	ui.Watch(dragShown.Get, func(p, _ ui.Point) {
		travel := travelFunc()
		if travel > 0 && p.Y >= travel-1 && off.Peek().Y >= travel-1 && !*swipedOut {
			*swipedOut = true
			closeFn()
		}
	})
}

func sheetDismissAt(h float32) float32 {
	if h <= 0 {
		return sheetDismissDrag
	}
	return min(float32(sheetDismissDrag), h*sheetDismissPart)
}

// layoutDrawer places a drawer against the requested edge.
func layoutDrawer(back ui.Element, side DrawerSide, inset func() float32) {
	pad := s.Dynamic(func() s.Attr { return s.Padding(inset()) })
	switch side {
	case DrawerLeft:
		back.Style(s.Direction(s.Horizontal), s.Justify(s.Start), s.Align(s.Stretch), pad)
	case DrawerRight:
		back.Style(s.Direction(s.Horizontal), s.Justify(s.End), s.Align(s.Stretch), pad)
	case DrawerTop:
		back.Style(s.Direction(s.Vertical), s.Justify(s.Start), s.Align(s.Stretch), pad)
	default:
		back.Style(s.Direction(s.Vertical), s.Justify(s.End), s.Align(s.Stretch), pad)
	}
}

func layoutEdge(back ui.Element, side DrawerSide) {
	layoutDrawer(back, side, func() float32 { return theme.Space(4) })
}

// drawerHandle paints a 48 by 4 DIP bar in the caller's gutter.
func drawerHandle(gapBelow float32) ui.Element {
	c := ui.Current()
	gutter := ui.Box().Style(
		s.Width(s.Fill),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Padding(0, 0, gapBelow, 0),
		s.NoShrink(true),
	).PassThrough(true)
	gutter.Children(func() {
		ui.Box().Style(
			s.Width(theme.Space(12)),
			s.Height(theme.Space(1)),
			s.Radius(theme.RadiusScale().XS),
			s.Background(func() s.Color { return theme.ColorsFor(c).Input }),
			s.NoShrink(true),
		).PassThrough(true)
	})
	return gutter
}
