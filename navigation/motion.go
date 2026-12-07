package navigation

import (
	"github.com/Cyenoch/mygoui/internal/motion"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// slideMotion is an indicator moving to another item. Navigation motion uses
// MyGo's animation channels so interrupted changes continue from their
// current position.
func slideMotion() ui.Animation {
	m := theme.Motion()
	return ui.Animation{Duration: m.Reveal, Ease: m.EaseTravel}
}

// selectionInk returns the ink color of an item that may be selected or hovered.
// Selection changes fade over theme.Motion().State; hovering an unselected
// item shows its hover ink at once.
func selectionInk(selected, hovered func() bool, rest, on, hover func() s.Color) func() s.Color {
	fade := motion.Color(func() s.Color {
		if selected() {
			return on()
		}
		return rest()
	})
	return func() s.Color {
		if hovered != nil && hovered() && !selected() {
			return hover()
		}
		return fade.Get()
	}
}

// panelTransition returns the height-and-opacity collapse transition used by
// Accordion and Disclosure panels.
func panelTransition() s.Attr {
	m := theme.Motion()
	return s.Of(
		s.Enter(s.Collapse(true), s.Opacity(0)),
		s.Exit(s.Collapse(true), s.Opacity(0)),
		ui.Animate(&ui.Transition{
			Animation: ui.Animation{Duration: m.Reveal, Ease: m.Ease},
			Opacity:   true,
		}),
	)
}

// slidingPill tracks the active item's box inside a tab list or segmented
// control and animates the selection pill between items.
type slidingPill struct {
	container   ui.Element
	items       *[]ui.Element
	selected    func() int
	x, y, w, h  *ui.Animated
	settled     bool
	initialized bool
	lastSel     int
	lastBox     ui.Rect
}

func newSlidingPill(container ui.Element, items *[]ui.Element, selected func() int) *slidingPill {
	c := ui.Current()
	mot := slideMotion()
	p := &slidingPill{
		container: container,
		items:     items,
		selected:  selected,
		x:         ui.NewAnimated(0, mot),
		y:         ui.NewAnimated(0, mot),
		w:         ui.NewAnimated(0, mot),
		h:         ui.NewAnimated(0, mot),
		lastSel:   -1,
	}
	ui.Watch(selected, func(to, from int) {
		toBox, okTo := p.itemBox(to)
		if !p.initialized {
			if fromBox, okFrom := p.itemBox(from); okFrom {
				p.jump(fromBox)
				p.initialized = true
			}
		}
		if okTo {
			if !p.initialized {
				p.jump(toBox)
				p.initialized = true
			} else {
				p.animate(toBox)
			}
			p.lastSel = to
			p.lastBox = toBox
		}
	})
	ui.Effect(func() {
		_ = p.x.Get()
		_ = p.y.Get()
		_ = p.w.Get()
		_ = p.h.Get()
		p.settled = p.x.Settled() && p.y.Settled() && p.w.Settled() && p.h.Settled()
		_ = selected()
		_ = theme.ColorsFor(c)
		p.container.Repaint()
	})
	return p
}

func (p *slidingPill) itemBox(idx int) (ui.Rect, bool) {
	items := *p.items
	if idx < 0 || idx >= len(items) || !items[idx].Valid() {
		return ui.Rect{}, false
	}
	b := items[idx].LayoutBounds()
	cb := p.container.LayoutBounds()
	if b.W <= 0 || b.H <= 0 || cb.W <= 0 || cb.H <= 0 {
		return ui.Rect{}, false
	}
	return ui.Rect{X: b.X - cb.X, Y: b.Y - cb.Y, W: b.W, H: b.H}, true
}

func (p *slidingPill) jump(r ui.Rect) {
	p.x.Jump(r.X)
	p.y.Jump(r.Y)
	p.w.Jump(r.W)
	p.h.Jump(r.H)
}

func (p *slidingPill) animate(r ui.Rect) {
	m := slideMotion()
	p.x.Animate(r.X, m)
	p.y.Animate(r.Y, m)
	p.w.Animate(r.W, m)
	p.h.Animate(r.H, m)
}

// rect returns the pill's current window-coordinate box inside containerRect.
func (p *slidingPill) rect(containerRect ui.Rect) (ui.Rect, bool) {
	sel := p.selected()
	box, ok := p.itemBox(sel)
	if !ok {
		return ui.Rect{}, false
	}
	if !p.initialized || (p.settled && sel == p.lastSel && layoutChanged(p.lastBox, box)) {
		return ui.Rect{X: containerRect.X + box.X, Y: containerRect.Y + box.Y, W: box.W, H: box.H}, true
	}
	return ui.Rect{
		X: containerRect.X + p.x.Peek(),
		Y: containerRect.Y + p.y.Peek(),
		W: p.w.Peek(),
		H: p.h.Peek(),
	}, true
}
