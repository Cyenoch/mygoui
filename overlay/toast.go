package overlay

import (
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ToastVariant selects a toast's status color.
type ToastVariant uint8

const (
	ToastDefault ToastVariant = iota
	ToastAccent
	ToastSuccess
	ToastWarning
	ToastDanger
)

// ToastPlacement is the window edge the toast region hugs.
type ToastPlacement uint8

const (
	ToastBottom ToastPlacement = iota
	ToastTop
)

// ToastOptions configures one toast. Zero Timeout uses MyGo's four
// seconds; a negative Timeout keeps the toast until it is closed or updated.
type ToastOptions struct {
	// ID names the toast. Showing an ID that is already visible updates it
	// in place and restarts its lifetime; an empty ID is generated.
	ID          string
	Title       string
	Description string
	// Action is shown only when OnAction is provided.
	Action  string
	Variant ToastVariant
	// Placement moves the whole region; the last shown toast's placement
	// wins.
	Placement ToastPlacement
	Timeout   time.Duration
	OnAction  func()
	OnClose   func()
}

// ToastItem is the caller-visible state of one retained toast.
type ToastItem struct {
	ID          string
	Title       string
	Description string
	Action      string
	Variant     ToastVariant
}

const (
	defaultToastTimeout = 4 * time.Second
	maxVisibleToasts    = 3
)

type toastRecord struct {
	id      string
	data    *ui.Signal[ui.Toast]
	timeout time.Duration
	left    time.Duration
	since   time.Time
	cancel  func()
}

// ToastState is the caller-owned toast manager for one window. Its zero
// value is ready to use. It retains card identities and payloads across
// updates, caps visible cards at three, and pauses expiry while hovered or
// focused.
type ToastState struct {
	c           *ui.Context
	placement   ToastPlacement
	placeSig    *ui.Signal[ToastPlacement]
	ids         []string
	items       map[string]ToastItem
	records     map[string]*toastRecord
	shownSig    *ui.Signal[[]ui.Toast]
	shownIDs    *ui.Signal[[]string]
	seq         int
	hovered     *ui.Signal[bool]
	focusedID   *ui.Signal[string]
	hoverHeight float32
	closeEls    map[string]ui.Element
}

func (s *ToastState) ensure() {
	if s.items == nil {
		s.items = make(map[string]ToastItem, 4)
	}
	if s.records == nil {
		s.records = make(map[string]*toastRecord, 4)
	}
	if s.placeSig == nil {
		s.placeSig = ui.NewSignal(s.placement)
	}
	if s.shownSig == nil {
		s.shownSig = ui.NewSignalFunc[[]ui.Toast](nil, nil)
	}
	if s.shownIDs == nil {
		s.shownIDs = ui.NewSignalFunc[[]string](nil, slices.Equal)
	}
	if s.hovered == nil {
		s.hovered = ui.NewSignal(false)
	}
	if s.focusedID == nil {
		s.focusedID = ui.NewSignal("")
	}
	if s.closeEls == nil {
		s.closeEls = make(map[string]ui.Element, 4)
	}
}

func (s *ToastState) syncShown() {
	start := max(len(s.ids)-maxVisibleToasts, 0)
	visible := make([]ui.Toast, 0, len(s.ids)-start)
	visIDs := make([]string, 0, len(s.ids)-start)
	for _, id := range s.ids[start:] {
		if rec, ok := s.records[id]; ok {
			visible = append(visible, rec.data.Peek())
			visIDs = append(visIDs, id)
		}
	}
	s.shownSig.Set(visible)
	s.shownIDs.Set(visIDs)
}

func (s *ToastState) syncTimers() {
	if s.c == nil {
		return
	}
	now := s.c.Now()
	paused := s.hovered.Peek() || s.focusedID.Peek() != ""
	for _, id := range s.ids {
		rec := s.records[id]
		if rec == nil || rec.left < 0 {
			continue
		}
		switch {
		case paused && rec.cancel != nil:
			rec.cancel()
			rec.cancel = nil
			rec.left = max(rec.left-now.Sub(rec.since), 0)
		case !paused && rec.cancel == nil:
			rec.since = now
			toastID := rec.id
			rec.cancel = s.c.After(rec.left, func() {
				if cur := s.records[toastID]; cur != nil {
					cur.cancel = nil
				}
				s.Dismiss(toastID)
			})
		}
	}
}

// Toast shows or updates a toast. Call it from an event handler, not
// in the view body; install the region once with ToastState.View. It returns
// the toast's ID for Dismiss.
func Toast(s *ToastState, o ToastOptions) string {
	c := ui.Current()
	if c == nil || s == nil {
		return ""
	}
	s.ensure()
	s.c = c
	s.placement = o.Placement
	s.placeSig.Set(o.Placement)
	if o.OnAction == nil {
		o.Action = ""
	}
	id := o.ID
	if id == "" {
		s.seq++
		id = fmt.Sprintf("overlay-toast-%d", s.seq)
	}
	item := ToastItem{
		ID: id, Title: o.Title, Description: o.Description,
		Action: o.Action, Variant: o.Variant,
	}
	timeout := o.Timeout
	if timeout == 0 {
		timeout = defaultToastTimeout
	}
	nt := ui.Toast{
		ID:          id,
		Title:       o.Title,
		Description: o.Description,
		Type:        toastType(o.Variant),
		Timeout:     o.Timeout,
		Action:      o.Action,
		OnAction:    o.OnAction,
		OnClose:     o.OnClose,
	}
	s.items[id] = item
	if rec, exists := s.records[id]; exists {
		if rec.cancel != nil {
			rec.cancel()
			rec.cancel = nil
		}
		rec.timeout = timeout
		rec.left = timeout
		rec.data.Set(nt)
	} else {
		s.ids = append(s.ids, id)
		s.records[id] = &toastRecord{
			id:      id,
			data:    ui.NewSignalFunc(nt, nil),
			timeout: timeout,
			left:    timeout,
		}
	}
	s.syncShown()
	s.syncTimers()
	say := o.Title
	if o.Description != "" {
		if say != "" {
			say += ". "
		}
		say += o.Description
	}
	if say != "" {
		c.Announce(say)
	}
	return id
}

// Dismiss closes one toast by ID, running its OnClose.
func (s *ToastState) Dismiss(id string) {
	if s == nil || id == "" {
		return
	}
	rec := s.records[id]
	if rec == nil {
		return
	}
	if rec.cancel != nil {
		rec.cancel()
		rec.cancel = nil
	}
	onClose := rec.data.Peek().OnClose
	wasFocused := s.focusedID.Peek() == id
	s.remove(id)
	if wasFocused {
		if len(s.ids) > 0 {
			newest := s.ids[len(s.ids)-1]
			if el := s.closeEls[newest]; el.Valid() {
				el.Focus()
			}
		}
		s.focusedID.Set("")
	}
	if onClose != nil {
		onClose()
	}
	s.syncTimers()
}

// Items returns the retained toasts, oldest first.
func (s *ToastState) Items() []ToastItem {
	if s == nil || len(s.ids) == 0 {
		return nil
	}
	out := make([]ToastItem, 0, len(s.ids))
	for _, id := range s.ids {
		if item, ok := s.items[id]; ok {
			out = append(out, item)
		}
	}
	return out
}

func (s *ToastState) remove(id string) {
	if s == nil {
		return
	}
	delete(s.items, id)
	delete(s.records, id)
	delete(s.closeEls, id)
	for i, v := range s.ids {
		if v == id {
			s.ids = append(s.ids[:i], s.ids[i+1:]...)
			break
		}
	}
	s.syncShown()
}

type toastDeckSlot struct {
	full, width, height, top float32
	metrics                  toastCardMetrics
	reveal                   bool
}

type toastDeckState struct {
	deckWidth float32
	hull      float32
	slots     map[string]toastDeckSlot
}

// View installs the toast region once per view, before modal views when a
// dialog should cover notifications. The newest three form a deck that expands
// on hover or keyboard focus; MyGo owns their lifetime. F6 moves focus to the
// newest toast, and a toast that closes with focus inside hands it to the
// newest toast left.
func (s *ToastState) View() ui.Element {
	if s == nil {
		return ui.Element{}
	}
	s.ensure()
	c := ui.Current()
	s.c = c
	winSize := c.Size()
	hovered := s.hovered

	deck := ui.NewMemo(func() *toastDeckState {
		sz := winSize.Get()
		width := min(float32(360), max(float32(0), sz.Width-theme.Space(8)))
		toasts := s.shownSig.Get()
		if width <= 0 || len(toasts) == 0 {
			s.hoverHeight = 0
			return &toastDeckState{deckWidth: width}
		}
		expanded := hovered.Get() || s.focusedID.Get() != ""
		lineSpan := mygostyle.Of(mygostyle.Font(theme.FontFamily()), mygostyle.FontSize(theme.ScaleFor(c, theme.SM().Size)))
		line := ui.ShapeText("M", lineSpan, 0).Height

		sizes := make([]toastCardMetrics, len(toasts))
		var expandedHeight, collapsedHeight float32
		for i, t := range toasts {
			own := expanded || i == len(toasts)-1
			sizes[i] = measureToast(c, t, width, line, own)
			if own {
				expandedHeight += sizes[i].height
			}
		}
		expandedHeight += float32(len(toasts)-1) * theme.Space(3)
		collapsedHeight = sizes[len(toasts)-1].height + float32(len(toasts)-1)*theme.Space(3)
		hull := collapsedHeight
		if expanded {
			s.hoverHeight = max(s.hoverHeight, expandedHeight)
			hull = s.hoverHeight
		} else {
			s.hoverHeight = 0
		}

		place := s.placeSig.Get()
		slots := make(map[string]toastDeckSlot, len(toasts))
		offset := expandedHeight
		for i, t := range toasts {
			offset -= sizes[i].height
			depth := len(toasts) - 1 - i
			distance := float32(depth) * theme.Space(3)
			cardH := sizes[len(toasts)-1].height
			scale := 1 - float32(depth)*0.04
			if expanded {
				distance, cardH, scale = offset, sizes[i].height, 1
			}
			cardW := width * scale
			scaledH := cardH * scale
			top := distance
			if place != ToastTop {
				top = hull - distance - scaledH
			}
			slots[t.ID] = toastDeckSlot{
				full: width, width: cardW, height: scaledH, top: top,
				metrics: sizes[i],
				reveal:  cardW >= width-0.5,
			}
			offset -= theme.Space(3)
		}
		return &toastDeckState{deckWidth: width, hull: hull, slots: slots}
	})

	hullAnim := ui.NewAnimated(0, toastSpring)
	ui.Watch(func() float32 { return deck.Get().hull }, func(h, _ float32) {
		if theme.ReduceMotionFor(c) {
			hullAnim.Jump(h)
			return
		}
		hullAnim.Set(h)
	})
	ui.Watch(func() bool { return hovered.Get() || s.focusedID.Get() != "" }, func(_, _ bool) {
		s.syncTimers()
	})

	var viewport ui.Element
	ui.Shortcut(0, ui.KeyF6, func() {
		if viewport.Valid() && viewport.FocusWithin() {
			return
		}
		toasts := s.shownIDs.Peek()
		if len(toasts) == 0 {
			return
		}
		newest := toasts[len(toasts)-1]
		if el := s.closeEls[newest]; el.Valid() {
			el.Focus()
		}
	})

	ui.Overlay(func() {
		viewport = ui.Column().OnHover(func(in bool) { hovered.Set(in) }).Style(
			mygostyle.Position(mygostyle.Absolute),
			mygostyle.Dynamic(func() mygostyle.Attr {
				sz := winSize.Get()
				w := deck.Get().deckWidth
				place := s.placeSig.Get()
				attrs := []mygostyle.Attr{
					mygostyle.Left((sz.Width - w) / 2),
					mygostyle.Width(w),
					mygostyle.Height(hullAnim.Get()),
				}
				if place == ToastTop {
					attrs = append(attrs, mygostyle.Top(theme.Space(4)))
				} else {
					attrs = append(attrs, mygostyle.Bottom(theme.Space(4)))
				}
				return mygostyle.Of(attrs...)
			}),
		)
		ui.Watch(func() bool { return len(s.shownIDs.Get()) == 0 }, func(empty, _ bool) {
			if viewport.Valid() {
				viewport.IgnoreInput(empty)
			}
			if empty {
				hovered.Set(false)
			}
		})
		viewport.Children(func() {
			ui.For(s.shownIDs.Get, func(id string) string { return id }, func(id string) {
				s.buildToastCard(c, id, deck)
			})
		})
	})
	return viewport
}

// toastSpring moves and resizes the deck.
var toastSpring = ui.Animation{Spring: ui.SpringOptions{Duration: 320 * time.Millisecond}}

// toastContentFade fades a card's content as the deck expands and collapses.
func toastContentFade() ui.Animation {
	return ui.Animation{Duration: 200 * time.Millisecond, Ease: theme.Motion().Ease}
}

type toastCardMetrics struct {
	height, bodyWidth, actionWidth, line float32
}

// measureToast measures one toast card at width.
func measureToast(c *ui.Context, t ui.Toast, width, line float32, withHeight bool) toastCardMetrics {
	st := mygostyle.Of(mygostyle.Font(theme.FontFamily()), mygostyle.FontSize(theme.ScaleFor(c, theme.SM().Size)))
	m := toastCardMetrics{line: line}
	m.bodyWidth = width - theme.Space(8) - theme.Space(6) - theme.Space(1.5)
	row := float32(theme.Space(6))
	if t.Action != "" {
		actionSt := mygostyle.Of(st, mygostyle.FontWeight(theme.WeightMedium))
		m.actionWidth = ui.ShapeText(t.Action, actionSt, 0).Width + theme.Space(8)
		m.bodyWidth -= m.actionWidth + theme.Space(1.5)
		row = max(row, theme.ScaleFor(c, 24))
	}
	m.bodyWidth = max(float32(1), m.bodyWidth)
	var body float32
	if withHeight {
		for i, text := range [2]string{t.Title, t.Description} {
			if text == "" {
				continue
			}
			lineSt := st
			if i == 0 {
				lineSt = mygostyle.Of(st, mygostyle.FontWeight(theme.WeightMedium))
			}
			body += ui.ShapeText(text, lineSt, m.bodyWidth).Height
		}
	}
	m.height = max(body, row) + theme.Space(6)
	return m
}

func toastType(v ToastVariant) string {
	switch v {
	case ToastAccent:
		return "accent"
	case ToastSuccess:
		return "success"
	case ToastWarning:
		return "warning"
	case ToastDanger:
		return "danger"
	}
	return "default"
}

func variantOf(kind string) ToastVariant {
	switch kind {
	case "accent":
		return ToastAccent
	case "success":
		return ToastSuccess
	case "warning":
		return ToastWarning
	case "danger":
		return ToastDanger
	}
	return ToastDefault
}

func (s *ToastState) buildToastCard(c *ui.Context, id string, deck *ui.Memo[*toastDeckState]) {
	rec := s.records[id]
	if rec == nil {
		return
	}
	data := rec.data
	labelOf := func() string {
		t := data.Get()
		if t.Title != "" {
			return t.Title
		}
		return t.Description
	}
	variantOfToast := func() ToastVariant {
		return variantOf(data.Get().Type)
	}
	root := ui.Column().Role(ui.RoleStatus).Label(labelOf)
	root.OnKey(func(k ui.KeyEvent) bool {
		if k.Key == ui.KeyEscape && k.Mods == 0 {
			s.Dismiss(id)
			return true
		}
		return false
	})
	panelElevation(root)

	var lastSlot toastDeckSlot
	slotFor := func() toastDeckSlot {
		d := deck.Get()
		if sl, ok := d.slots[id]; ok {
			lastSlot = sl
			return sl
		}
		if lastSlot.width > 0 {
			return lastSlot
		}
		w := d.deckWidth
		return toastDeckSlot{full: w, width: w, height: theme.Space(12)}
	}

	initSlot := slotFor()
	dir := func() float32 {
		h := slotFor().height + theme.Space(4)
		if s.placeSig.Peek() == ToastTop {
			return -h
		}
		return h
	}

	topAnim := ui.NewAnimated(initSlot.top, toastSpring)
	leftAnim := ui.NewAnimated((initSlot.full-initSlot.width)/2, toastSpring)
	wAnim := ui.NewAnimated(initSlot.width, toastSpring)
	hAnim := ui.NewAnimated(initSlot.height, toastSpring)

	dragOff := ui.NewSignal(ui.Point{})
	dragShown := ui.NewSignal(ui.Point{})
	var dragDismissed bool
	root.Draggable(dragOff, ui.DraggableOptions{
		Axis:      mygostyle.Horizontal,
		Animation: toastSpring,
		Shown:     dragShown,
		Snap: func(projected ui.Point) ui.Point {
			sl := slotFor()
			if float32(math.Abs(float64(projected.X))) >= max(float32(56), sl.width*0.28) {
				dragDismissed = true
				return ui.Point{X: float32(math.Copysign(float64(sl.width+32), float64(projected.X)))}
			}
			dragDismissed = false
			return ui.Point{}
		},
		OnSettle: func(_ ui.Point) {
			if dragDismissed {
				dragDismissed = false
				s.Dismiss(id)
			}
		},
	})

	ui.Watch(func() [4]float32 {
		sl := slotFor()
		return [4]float32{sl.top, (sl.full - sl.width) / 2, sl.width, sl.height}
	}, func(v, _ [4]float32) {
		if theme.ReduceMotionFor(c) {
			topAnim.Jump(v[0])
			leftAnim.Jump(v[1])
			wAnim.Jump(v[2])
			hAnim.Jump(v[3])
			return
		}
		topAnim.Set(v[0])
		leftAnim.Set(v[1])
		wAnim.Set(v[2])
		hAnim.Set(v[3])
	})

	motionAttr := ui.Animate(&stillOverlayTransition)
	if !theme.ReduceMotionFor(c) {
		motionAttr = mygostyle.Of(
			ui.Animate(&ui.Transition{
				Opacity:   true,
				Pose:      true,
				Animation: toastSpring,
			}),
			mygostyle.Enter(mygostyle.Of(mygostyle.Opacity(0), mygostyle.Y(dir()))),
			mygostyle.Exit(mygostyle.Of(mygostyle.Opacity(0), mygostyle.Y(dir()))),
		)
	}
	root.Style(
		mygostyle.Position(mygostyle.Absolute),
		mygostyle.Radius(theme.RadiusScale().LG),
		mygostyle.BorderWidth(theme.Hairline),
		mygostyle.Left(leftAnim.Get),
		mygostyle.Top(topAnim.Get),
		mygostyle.Width(wAnim.Get),
		mygostyle.Height(hAnim.Get),
		mygostyle.Dynamic(func() mygostyle.Attr {
			pal := theme.ColorsFor(c)
			return mygostyle.Of(
				mygostyle.Background(pal.Popover),
				mygostyle.TextColor(pal.PopoverForeground),
				mygostyle.BorderColor(pal.Border),
			)
		}),
		motionAttr,
	)

	cardHover := ui.NewSignal(false)
	root.OnHover(func(in bool) { cardHover.Set(in) })
	root.OnFocusLeave(func() {
		if s.focusedID.Peek() == id {
			s.focusedID.Set("")
		}
	})

	revealAnim := ui.NewAnimated(1, toastContentFade())
	ui.Watch(func() bool { return slotFor().reveal }, func(on, _ bool) {
		to := float32(0)
		if on {
			to = 1
		}
		if theme.ReduceMotionFor(c) {
			revealAnim.Jump(to)
			return
		}
		revealAnim.Set(to)
	})

	root.Children(func() {
		row := ui.Row().Style(
			mygostyle.Width(mygostyle.Fill),
			mygostyle.Height(mygostyle.Fill),
			mygostyle.Align(mygostyle.Start),
			mygostyle.Gap(theme.Space(1.5)),
			mygostyle.Padding(theme.Space(3), theme.Space(4)),
			mygostyle.Overflow(mygostyle.Clip),
			ui.LiveOpacity(revealAnim.Get),
		)
		row.Children(func() {
			ui.Box().Style(
				mygostyle.Width(theme.Space(6)),
				mygostyle.Height(theme.Space(6)),
				mygostyle.NoShrink(true),
				mygostyle.Align(mygostyle.Center),
				mygostyle.Justify(mygostyle.Center),
				mygostyle.Padding(theme.Space(1)),
				mygostyle.TextColor(func() mygostyle.Color {
					_, iconInk := toastInk(theme.ColorsFor(c), variantOfToast())
					return iconInk
				}),
			).Children(func() {
				iconSz := theme.ScaleFor(c, theme.IconMD)
				ui.For(func() []ToastVariant { return []ToastVariant{variantOfToast()} }, func(v ToastVariant) ToastVariant { return v }, func(v ToastVariant) {
					ui.Icon(toastGlyph(v)).Style(mygostyle.Width(iconSz), mygostyle.Height(iconSz), mygostyle.NoShrink(true))
				})
			})

			ui.Column().Style(
				mygostyle.Width(func() float32 { return slotFor().metrics.bodyWidth }),
				mygostyle.MinWidth(0),
				mygostyle.AlignSelf(mygostyle.Center),
				mygostyle.Gap(0),
			).Children(func() {
				ui.Show(func() bool { return data.Get().Title != "" }, func() {
					style.Text(ui.Text(func() string { return data.Get().Title }), theme.SM()).Style(
						mygostyle.FontWeight(theme.WeightMedium),
						mygostyle.FixedLineHeight(func() float32 { return slotFor().metrics.line }),
						mygostyle.TextColor(func() mygostyle.Color {
							titleInk, _ := toastInk(theme.ColorsFor(c), variantOfToast())
							return titleInk
						}),
						mygostyle.SingleLine(false),
					)
				})
				ui.Show(func() bool { return data.Get().Description != "" }, func() {
					style.Text(ui.Text(func() string { return data.Get().Description }), theme.SM()).Style(
						mygostyle.FixedLineHeight(func() float32 { return slotFor().metrics.line }),
						mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).Muted }),
						mygostyle.SingleLine(false),
					)
				})
			})

			ui.Show(func() bool { return data.Get().Action != "" }, func() {
				action := ui.ButtonBase()
				action.OnClick(func() {
					fn := data.Peek().OnAction
					s.Dismiss(id)
					if fn != nil {
						fn()
					}
				})
				action.Style(
					mygostyle.Width(func() float32 { return slotFor().metrics.actionWidth }),
					mygostyle.MinHeight(theme.ScaleFor(c, 24)),
					mygostyle.Padding(0, theme.Space(4)),
					mygostyle.Align(mygostyle.Center),
					mygostyle.Justify(mygostyle.Center),
					mygostyle.NoShrink(true),
					mygostyle.Radius(theme.RadiusScale().MD),
					style.DynamicBackgroundAttr(func() (mygostyle.Color, mygostyle.Color, mygostyle.Color) {
						bg, hover, _ := toastActionColors(theme.ColorsFor(c), variantOfToast())
						return bg, hover, hover
					}),
					mygostyle.TextColor(func() mygostyle.Color {
						_, _, fg := toastActionColors(theme.ColorsFor(c), variantOfToast())
						return fg
					}),
				).Label(func() string { return data.Get().Action }).FocusRing(true)
				action.OnFocus(func(in bool) {
					if in {
						s.focusedID.Set(id)
					}
				})
				action.Draggable(nil, ui.DraggableOptions{Axis: mygostyle.Horizontal, Bounds: &ui.Rect{}, Rigid: true})
				action.Children(func() {
					style.Text(ui.Text(func() string { return data.Get().Action }), theme.SM()).Style(
						mygostyle.FontWeight(theme.WeightMedium),
						mygostyle.SingleLine(true),
					)
				})
			})
		})

		btnSize := theme.ScaleFor(c, theme.Space(5))
		glyphSz := theme.ScaleFor(c, theme.IconXS)
		revealed := func() bool {
			return cardHover.Get() || s.focusedID.Get() == id
		}
		closeBtn := ui.ButtonBase().Label(locale.M().Close).FocusRing(true).OnClick(func() { s.Dismiss(id) })
		s.closeEls[id] = closeBtn
		closeBtn.Style(
			mygostyle.Position(mygostyle.Absolute),
			mygostyle.Top(-theme.Space(1)),
			mygostyle.Right(-theme.Space(1)),
			mygostyle.Width(btnSize),
			mygostyle.Height(btnSize),
			mygostyle.Padding(0),
			mygostyle.Align(mygostyle.Center),
			mygostyle.Justify(mygostyle.Center),
			mygostyle.Radius(theme.RadiusScale().XL),
			mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).Muted }),
			mygostyle.Dynamic(func() mygostyle.Attr {
				if revealed() {
					return mygostyle.Background(theme.ColorsFor(c).Default)
				}
				return mygostyle.Background(mygostyle.Transparent)
			}),
		)
		closeBtn.OnFocus(func(in bool) {
			if in {
				s.focusedID.Set(id)
			}
		})
		closeBtn.Draggable(nil, ui.DraggableOptions{Axis: mygostyle.Horizontal, Bounds: &ui.Rect{}, Rigid: true})
		closeBtn.Children(func() {
			ui.Show(revealed, func() {
				ui.Icon(lucide.X()).Style(mygostyle.Width(glyphSz), mygostyle.Height(glyphSz), mygostyle.NoShrink(true))
			})
		})
	})
}

func toastGlyph(v ToastVariant) *ui.SVG {
	switch v {
	case ToastSuccess:
		return mygoui.StatusIcon(mygoui.ColorSuccess)
	case ToastWarning:
		return mygoui.StatusIcon(mygoui.ColorWarning)
	case ToastDanger:
		return mygoui.StatusIcon(mygoui.ColorDanger)
	}
	return mygoui.StatusIcon(mygoui.ColorInfo)
}

func toastInk(p theme.Palette, v ToastVariant) (title, icon mygostyle.Color) {
	icon = p.PopoverForeground
	switch v {
	case ToastAccent:
		icon = p.Info
	case ToastSuccess:
		icon = p.Success
	case ToastWarning:
		icon = p.Warning
	case ToastDanger:
		icon = p.Destructive
	}
	return p.PopoverForeground, icon
}

func toastActionColors(p theme.Palette, _ ToastVariant) (bg, hover, fg mygostyle.Color) {
	return p.Primary, p.Primary.Alpha(theme.Effects().HoverOpacity), p.PrimaryForeground
}
