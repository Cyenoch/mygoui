package uiarc

import (
	"math"
	"slices"
	"time"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui/headless"
	style "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ToastPosition selects the window corner or edge where ToastStack anchors.
type ToastPosition uint8

const (
	ToastBottomRight ToastPosition = iota
	ToastBottomLeft
	ToastBottomCenter
	ToastTopRight
	ToastTopCenter
	ToastTopLeft
)

func (p ToastPosition) isTop() bool {
	return p == ToastTopRight || p == ToastTopCenter || p == ToastTopLeft
}

type ToastOptions struct {
	Style        []style.Attr
	RowStyle     []style.Attr
	Body         func(ui.Toast) Slot
	Action       Override
	Close        Override
	CloseLabel   string
	Position     ToastPosition
	VisibleCount int
}

const (
	toastDeckPeek      float32 = 12
	toastDeckGap       float32 = 10
	toastDeckStep      float32 = 0.04
	toastTuckedHeight  float32 = 46
	toastDefaultWidth  float32 = 380
	toastSwipeFadeDist float32 = 280
)

var (
	toastBaseViewport = style.Of(style.Position(style.Absolute), style.Width(toastDefaultWidth), style.MaxWidth(style.Percent(90)), style.Gap(0))
	toastCardShell    = style.Of(
		style.Direction(style.Horizontal), style.Align(style.Start),
		style.Padding(12, 12, 12, 14), style.Gap(10),
		style.Radius(Radii.Control), style.BorderWidth(1),
		style.Overflow(style.Clip),
	)
	toastActionFace = style.Of(
		buttonStyle,
		style.Height(28), style.MinHeight(28), style.Margin(-4, 0), style.Padding(0, 12), style.Radius(Radii.Pill),
		style.BorderWidth(1), style.FontSize(TypeScale.XS),
		buttonPress,
	)
	toastCloseFace = style.Of(
		buttonStyle,
		style.Size(28), style.MinHeight(28), style.Margin(-4, 0), style.Padding(0), style.Radius(Radii.Pill),
		style.BorderWidth(1), style.BorderColor(style.Transparent),
		buttonPress,
	)
	toastContentMotion = ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: defaults.Duration.Fast, Ease: defaults.Ease.Standard}, Opacity: true})
	toastSlotMotion    = ui.Animate(&ui.Transition{Animation: defaults.Spring.Smooth, Height: true, Position: true})
	toastCardMotion    = ui.Animate(&ui.Transition{Animation: defaults.Spring.Smooth, Colors: true, Pose: true, Shadow: true, Height: true})
)

func toastViewportPlacement(pos ToastPosition) style.Attr {
	switch pos {
	case ToastBottomLeft:
		return style.Of(style.InsetStart(16), style.Bottom(16))
	case ToastBottomCenter:
		return style.Of(style.Left(0), style.Right(0), style.Margin(0, style.AutoMargin), style.Bottom(16))
	case ToastTopRight:
		return style.Of(style.InsetEnd(16), style.Top(16))
	case ToastTopCenter:
		return style.Of(style.Left(0), style.Right(0), style.Margin(0, style.AutoMargin), style.Top(16))
	case ToastTopLeft:
		return style.Of(style.InsetStart(16), style.Top(16))
	default:
		return style.Of(style.InsetEnd(16), style.Bottom(16))
	}
}

func toastSemanticSVG(toastType string) func() *ui.SVG {
	switch toastType {
	case "info", "accent":
		return lucide.Info
	case "success":
		return lucide.CircleCheck
	case "warning":
		return lucide.TriangleAlert
	case "error", "danger":
		return lucide.CircleAlert
	default:
		return lucide.Bell
	}
}

func toastSemanticColor(toastType string, t Tokens) style.Color {
	switch toastType {
	case "info", "accent":
		return t.Info
	case "success":
		return t.Success
	case "warning":
		return t.Warning
	case "error", "danger":
		return t.Danger
	default:
		return t.TextMuted
	}
}

type toastDeckEntry struct {
	id        string
	seq       uint64
	hovered   bool
	dragging  bool
	departed  bool
	lastDepth int
	lastTotal int
	focusEl   ui.Element
	hasFocus  func() bool
}

type toastDeck struct {
	window      *ui.Context
	viewportEl  ui.Element
	visibleCap  int
	nextSeq     uint64
	seqByID     map[string]uint64
	entries     []*toastDeckEntry
	orderSig    *ui.Signal[[]*toastDeckEntry]
	hullHovered *ui.Signal[bool]
	hoverCount  *ui.Signal[int]
	dragCount   *ui.Signal[int]
	hoverHeld   *ui.Signal[bool]
	cancelHold  func()
	expanded    *ui.Memo[bool]
}

const toastHoverGrace = 80 * time.Millisecond

func newToastDeck(window *ui.Context, visibleCap int) *toastDeck {
	if visibleCap <= 0 {
		visibleCap = 3
	}
	d := &toastDeck{
		window:      window,
		visibleCap:  visibleCap,
		seqByID:     make(map[string]uint64, 16),
		orderSig:    ui.NewSignalFunc[[]*toastDeckEntry](nil, nil).OwnedWrite(),
		hullHovered: ui.NewSignal(false).OwnedWrite(),
		hoverCount:  ui.NewSignal(0).OwnedWrite(),
		dragCount:   ui.NewSignal(0).OwnedWrite(),
		hoverHeld:   ui.NewSignal(false).OwnedWrite(),
	}
	d.expanded = ui.NewMemo(func() bool {
		return d.hullHovered.Get() ||
			d.hoverCount.Get() > 0 ||
			d.dragCount.Get() > 0 ||
			d.hoverHeld.Get() ||
			(d.viewportEl.Valid() && d.viewportEl.FocusWithin())
	})
	ui.OnCleanup(d.clearHold)
	return d
}

func (d *toastDeck) clearHold() {
	if d.cancelHold != nil {
		d.cancelHold()
		d.cancelHold = nil
	}
}

func (d *toastDeck) updateHoverHold(left bool) {
	if d.hullHovered.Peek() || d.hoverCount.Peek() > 0 || d.dragCount.Peek() > 0 {
		d.clearHold()
		d.hoverHeld.Set(false)
		return
	}
	if !left {
		return
	}
	d.clearHold()
	d.hoverHeld.Set(true)
	d.cancelHold = d.window.After(toastHoverGrace, func() {
		d.cancelHold = nil
		d.hoverHeld.Set(false)
	})
}

func (d *toastDeck) setHullHovered(on bool) {
	if d.hullHovered.Peek() == on {
		return
	}
	d.hullHovered.Set(on)
	d.updateHoverHold(!on)
}

func (d *toastDeck) setHovered(entry *toastDeckEntry, on bool) {
	if entry == nil || entry.hovered == on {
		return
	}
	entry.hovered = on
	delta := -1
	if on {
		delta = 1
	}
	d.hoverCount.Set(max(0, d.hoverCount.Peek()+delta))
	d.updateHoverHold(!on)
}

func (d *toastDeck) setDragging(entry *toastDeckEntry, on bool) {
	if entry == nil || entry.dragging == on {
		return
	}
	entry.dragging = on
	delta := -1
	if on {
		delta = 1
	}
	d.dragCount.Set(max(0, d.dragCount.Peek()+delta))
	d.updateHoverHold(!on)
}

func (d *toastDeck) syncOrder() {
	active := make([]*toastDeckEntry, 0, len(d.entries))
	for _, entry := range d.entries {
		if !entry.departed {
			active = append(active, entry)
		}
	}
	slices.SortFunc(active, func(a, b *toastDeckEntry) int {
		if a.seq < b.seq {
			return -1
		}
		if a.seq > b.seq {
			return 1
		}
		return 0
	})
	d.orderSig.Set(active)
}

func (d *toastDeck) register(id string, focusEl ui.Element, hasFocus func() bool) *toastDeckEntry {
	seq, known := d.seqByID[id]
	if !known {
		d.nextSeq++
		seq = d.nextSeq
		if len(d.seqByID) >= 128 {
			clear(d.seqByID)
			for _, item := range d.entries {
				d.seqByID[item.id] = item.seq
			}
		}
		d.seqByID[id] = seq
	}
	// Replace an existing in-place update without shifting its deck position.
	for _, item := range d.entries {
		if item.id == id && !item.departed {
			d.markDeparted(item, false)
		}
	}
	entry := &toastDeckEntry{id: id, seq: seq, focusEl: focusEl, hasFocus: hasFocus}
	d.entries = append(d.entries, entry)
	d.syncOrder()
	return entry
}

func (d *toastDeck) markDeparted(entry *toastDeckEntry, closedByUser bool) {
	if closedByUser {
		delete(d.seqByID, entry.id)
	}
	if entry.departed {
		return
	}
	active := d.orderSig.Peek()
	total := len(active)
	for idx, item := range active {
		if item == entry {
			entry.lastDepth = total - 1 - idx
			entry.lastTotal = total
			break
		}
	}
	hadFocus := entry.hasFocus != nil && entry.hasFocus()
	entry.departed = true
	d.setHovered(entry, false)
	d.setDragging(entry, false)
	d.syncOrder()
	if hadFocus {
		d.focusNewest()
	}
}

func (d *toastDeck) remove(entry *toastDeckEntry) {
	idx := slices.Index(d.entries, entry)
	if idx < 0 {
		return
	}
	hadFocus := entry.hasFocus != nil && entry.hasFocus()
	d.setHovered(entry, false)
	d.setDragging(entry, false)
	d.entries = slices.Delete(d.entries, idx, idx+1)
	d.syncOrder()
	if hadFocus {
		d.focusNewest()
	}
}

func (d *toastDeck) focusNewest() {
	active := d.orderSig.Peek()
	if len(active) == 0 {
		return
	}
	newest := active[len(active)-1]
	if newest.focusEl.Valid() {
		newest.focusEl.Focus()
	}
}

func (d *toastDeck) positionOf(entry *toastDeckEntry) (depth, total int) {
	active := d.orderSig.Get()
	total = len(active)
	if !entry.departed {
		for idx, item := range active {
			if item == entry {
				depth = total - 1 - idx
				entry.lastDepth = depth
				entry.lastTotal = total
				return depth, total
			}
		}
	}
	return entry.lastDepth, max(entry.lastTotal, max(total, 1))
}

func ToastStack(options ToastOptions) {
	window := ui.Current()
	tokens := CurrentTokens()
	if options.CloseLabel == "" {
		options.CloseLabel = "Dismiss"
	}
	if options.Close.Content.Render == nil {
		options.Close.Content.Render = func() ui.Element {
			return ui.Icon(lucide.X()).BaseStyle(style.Size(14), style.NoShrink(true)).AccessHidden(true)
		}
	}
	deck := newToastDeck(window, options.VisibleCount)
	isTop := options.Position.isTop()

	ui.Shortcut(0, ui.KeyF6, func() {
		if deck.viewportEl.Valid() && !deck.viewportEl.FocusWithin() {
			deck.focusNewest()
		}
	})

	headless.ToastViewport(func(viewport ui.Element) {
		deck.viewportEl = viewport
		viewport.BaseStyle(toastBaseViewport, toastViewportPlacement(options.Position)).Style(options.Style...)
		// Transparent hover hull behind cards so moving across expanded gaps keeps the deck open.
		viewport.Children(func() {
			ui.Box().BaseStyle(style.Position(style.Absolute), style.Insets(0), style.ZIndex(0)).
				OnHover(deck.setHullHovered)
		})
	}, func(parts headless.ToastParts) {
		expanded := deck.expanded
		reduceMotion := func() bool {
			prefs := window.Preferences()
			return prefs.ReduceMotion
		}

		var entry *toastDeckEntry
		depart := func(closedByUser bool) {
			if entry != nil {
				deck.markDeparted(entry, closedByUser)
			}
		}

		// Intercept Escape before ToastViewportBase's handler so depth updates on the same frame.
		parts.Root.OnKey(func(k ui.KeyEvent) bool {
			if k.Key == ui.KeyEscape && k.Mods == 0 {
				depart(true)
			}
			return false
		})

		dragOffset := ui.NewSignal(ui.Point{})
		dragShown := ui.NewSignal(ui.Point{})
		dragging := ui.NewSignal(false)
		swipeDismissed := false

		enterOffsetY := float32(16)
		if isTop {
			enterOffsetY = -16
		}

		var cardEl, focusTarget ui.Element
		entry = deck.register(parts.Toast.ID, ui.Element{}, func() bool {
			return parts.Root.Valid() && parts.Root.FocusWithin()
		})
		ui.Watch(dragging.Get, func(on, _ bool) { deck.setDragging(entry, on) })
		parts.Root.OnHover(func(in bool) { deck.setHovered(entry, in) })
		ui.OnCleanup(func() {
			deck.remove(entry)
		})

		parts.Root.BaseStyle(style.Width(style.Fill)).
			Hidden(func() bool {
				depth, _ := deck.positionOf(entry)
				return depth >= deck.visibleCap
			}).
			Style(sDynamicToastSlot(entry, deck, expanded, isTop, reduceMotion, enterOffsetY))

		parts.Root.Children(func() {
			cardEl = ui.Row().BaseStyle(toastCardShell, toastCardMotion).
				Style(sDynamicToastCard(entry, deck, expanded, isTop, tokens)).
				Style(options.RowStyle...).
				Style(ui.LiveOpacity(func() float32 {
					dist := float32(math.Abs(float64(dragShown.Get().X)))
					if dist <= 0 {
						return 1
					}
					return max(0.25, 1-min(dist/toastSwipeFadeDist, 1)*0.75)
				}))

			cardEl.Draggable(dragOffset, ui.DraggableOptions{
				Axis:      style.Horizontal,
				Animation: defaults.Spring.Snappy,
				Dragging:  dragging,
				Shown:     dragShown,
				Snap: func(projected ui.Point) ui.Point {
					w := cardEl.Bounds().W
					if w <= 0 {
						w = toastDefaultWidth
					}
					if math.Abs(float64(projected.X)) >= float64(max(float32(56), w*0.28)) {
						swipeDismissed = true
						return ui.Point{X: float32(math.Copysign(float64(w+40), float64(projected.X)))}
					}
					swipeDismissed = false
					return ui.Point{}
				},
				OnSettle: func(ui.Point) {
					if swipeDismissed {
						depart(true)
						parts.Dismiss()
					}
				},
			})

			cardEl.Children(func() {
				content := ui.Row().BaseStyle(
					style.Direction(style.Horizontal), style.Align(style.Start),
					style.Grow(1), style.MinWidth(0), style.Gap(10), toastContentMotion,
				).Style(style.Dynamic(func() style.Attr {
					depth, _ := deck.positionOf(entry)
					if depth > 0 && !expanded.Get() {
						return style.Opacity(0)
					}
					return style.Opacity(1)
				}))

				content.Children(func() {
					ui.Box().BaseStyle(style.Size(20), style.Align(style.Center), style.Justify(style.Center), style.NoShrink(true)).Children(func() {
						if parts.Type == "loading" {
							Spinner("", style.Size(16), style.TextColor(func() style.Color { return tokens().Foreground }))
						} else {
							svg := toastSemanticSVG(parts.Type)
							ui.Icon(svg()).BaseStyle(style.Size(17), style.NoShrink(true)).
								Style(style.TextColor(func() style.Color { return toastSemanticColor(parts.Type, tokens()) })).
								AccessHidden(true)
						}
					})

					var body Slot
					if options.Body != nil {
						body = options.Body(parts.Toast)
					}
					body.build(func() ui.Element {
						return ui.Column().BaseStyle(style.Grow(1), style.MinWidth(0), style.Gap(2)).Children(func() {
							if parts.Title != "" {
								ui.Text(parts.Title).BaseStyle(
									style.FontSize(TypeScale.SM), style.FontWeight(TypeScale.LabelWeight),
								).Style(style.TextColor(func() style.Color { return tokens().Foreground }))
							}
							if parts.Description != "" {
								ui.Text(parts.Description).BaseStyle(
									style.FontSize(TypeScale.SM), style.FontWeight(TypeScale.BodyWeight),
								).Style(style.TextColor(func() style.Color { return tokens().TextSecondary }))
							}
						})
					})

					if parts.Action != "" {
						actionBtn := parts.ActionButton().BaseStyle(toastActionFace).
							Style(sDynamicToastAction(tokens)).
							OnClick(func() {
								depart(true)
								parts.Dismiss()
								if parts.OnAction != nil {
									parts.OnAction()
								}
							})
						actionBtn.Draggable(nil, ui.DraggableOptions{Axis: style.Horizontal, Bounds: &ui.Rect{}, Rigid: true})
						labeled(actionBtn, parts.Action, options.Action, nil)
						focusTarget = actionBtn
					}

					closeBtn := parts.CloseButton().BaseStyle(toastCloseFace).
						Style(sDynamicToastClose(tokens)).
						OnClick(func() {
							depart(true)
							parts.Dismiss()
						})
					closeBtn.Draggable(nil, ui.DraggableOptions{Axis: style.Horizontal, Bounds: &ui.Rect{}, Rigid: true})
					labeled(closeBtn, options.CloseLabel, options.Close, nil)
					if !focusTarget.Valid() {
						focusTarget = closeBtn
					}
					entry.focusEl = focusTarget
				})
			})
		})
	})
}

func sDynamicToastSlot(entry *toastDeckEntry, deck *toastDeck, expanded *ui.Memo[bool], isTop bool, reduceMotion func() bool, enterY float32) style.Attr {
	return style.Dynamic(func() style.Attr {
		depth, total := deck.positionOf(entry)
		order := total - 1 - depth
		if isTop {
			order = depth
		}
		z := 10 - depth*3
		base := style.Of(style.Order(order), style.ZIndex(z))
		if reduceMotion() {
			base = style.Of(base, ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: defaults.Duration.Instant}, ExitDuration: -1}),
				style.Enter(style.Opacity(0)), style.Exit(style.Opacity(0)))
		} else {
			base = style.Of(base, toastSlotMotion,
				style.Enter(style.Opacity(0), style.Y(enterY), style.Scale(.96)),
				style.Exit(style.Opacity(0), style.Y(enterY), style.Scale(.96)),
			)
		}
		isExpanded := expanded.Get()
		if depth >= deck.visibleCap {
			return style.Of(base, style.Height(0), style.Margin(0), style.Opacity(0))
		}
		if depth > 0 && !isExpanded {
			return style.Of(base, style.Height(toastDeckPeek), style.Margin(0))
		}
		if depth > 0 && isExpanded {
			if isTop {
				return style.Of(base, style.MarginTop(toastDeckGap))
			}
			return style.Of(base, style.MarginBottom(toastDeckGap))
		}
		return base
	})
}

func sDynamicToastCard(entry *toastDeckEntry, deck *toastDeck, expanded *ui.Memo[bool], isTop bool, tokens func() Tokens) style.Attr {
	return style.Dynamic(func() style.Attr {
		t := tokens()
		depth, _ := deck.positionOf(entry)
		isExpanded := expanded.Get()
		if depth == 0 || isExpanded {
			return style.Of(
				style.Width(style.Fill),
				style.Scale(1),
				style.Background(t.SurfaceRaised),
				style.BorderColor(t.Border),
				style.TextColor(t.Foreground),
				t.Shadows.FloatingAttr(),
			)
		}
		scale := max(0.88, 1-float32(depth)*toastDeckStep)
		anchorEdge := style.Top(0)
		originY := float32(0)
		if isTop {
			anchorEdge = style.Bottom(0)
			originY = 1
		}
		return style.Of(
			style.Position(style.Absolute), style.Left(0), style.Right(0), anchorEdge,
			style.Height(toastTuckedHeight),
			style.Scale(scale), style.Origin(0.5, originY),
			style.Background(t.SurfaceMuted),
			style.BorderColor(t.Border),
			style.TextColor(t.Foreground),
			t.Shadows.RaisedAttr(),
		)
	})
}

func sDynamicToastAction(tokens func() Tokens) style.Attr {
	return style.Dynamic(func() style.Attr {
		t := tokens()
		return style.Of(
			style.Background(t.Surface), style.BorderColor(t.Border), style.TextColor(t.Foreground),
			style.Hover(style.Background(t.SurfaceMuted), style.BorderColor(t.BorderStrong)),
			style.Pressed(style.Background(t.SurfaceMuted), style.BorderColor(t.BorderStrong)),
		)
	})
}

func sDynamicToastClose(tokens func() Tokens) style.Attr {
	return style.Dynamic(func() style.Attr {
		t := tokens()
		return style.Of(
			style.Background(style.Transparent), style.TextColor(t.TextMuted),
			style.Hover(style.Background(t.SurfaceMuted), style.TextColor(t.Foreground)),
			style.Pressed(style.Background(t.SurfaceMuted), style.TextColor(t.Foreground)),
		)
	})
}

type copyState uint8

const (
	copyIdle copyState = iota
	copySuccess
	copyError
)

type CopyOptions struct {
	// Button styles the copy trigger. Zero Variant defaults to Secondary;
	// zero Size defaults to Small (override height via Button.Override.Style if needed).
	Button           ButtonOptions
	Success, Failure string
	OnSuccess        func()
	OnError          func(error)
	NotifyToast      bool
	ResetAfter       time.Duration
}

func CopyButton(label string, text func() string, options CopyOptions) ui.Element {
	window := ui.Current()
	tokens := CurrentTokens()
	if options.Success == "" {
		options.Success = "Copied"
	}
	if options.Failure == "" {
		options.Failure = "Copy failed"
	}
	resetAfter := options.ResetAfter
	if resetAfter <= 0 {
		resetAfter = 2 * time.Second
	}

	btnOpts := options.Button
	if btnOpts.Size == Medium {
		btnOpts.Size = Small
	}
	if btnOpts.Variant == Primary {
		btnOpts.Variant = Secondary
	}

	state := ui.NewSignal(copyIdle)
	displayLabel := ui.NewMemo(func() string {
		switch state.Get() {
		case copySuccess:
			return options.Success
		case copyError:
			return options.Failure
		default:
			return label
		}
	})

	if btnOpts.Override.Leading == nil {
		btnOpts.Override.Leading = func() {
			ui.Icon(func() *ui.SVG {
				switch state.Get() {
				case copySuccess:
					return lucide.Check()
				case copyError:
					return lucide.CircleAlert()
				default:
					return lucide.Copy()
				}
			}).BaseStyle(style.Size(16), style.NoShrink(true)).
				Style(style.TextColor(func() style.Color {
					t := tokens()
					switch state.Get() {
					case copySuccess:
						return t.Success
					case copyError:
						return t.Danger
					default:
						return style.Color{}
					}
				})).
				ContentTransition(ui.ContentTransition{Animation: defaults.Spring.Snappy})
		}
	}
	if label != "" && btnOpts.Override.Content.Render == nil {
		btnOpts.Override.Content.Render = func() ui.Element {
			return ui.Text(displayLabel).BaseStyle(style.NoWrap(true), style.MaxLines(1)).
				ContentTransition(ui.ContentTransition{Animation: defaults.Spring.Snappy})
		}
	} else if label == "" && btnOpts.Override.Content.Render == nil {
		btnOpts.Override.Style = append([]style.Attr{style.Size(ControlHeights.Small), style.Padding(0)}, btnOpts.Override.Style...)
	}

	button := Button(label, btnOpts)
	var toastID string
	var generation uint64
	var cancelTimer func()
	cancel := func() {
		if cancelTimer != nil {
			cancelTimer()
			cancelTimer = nil
		}
	}
	ui.OnCleanup(cancel)

	return button.OnClick(func() {
		generation++
		attempt := generation
		window.WriteClipboardThen(text(), func(err error) {
			if !button.Valid() || attempt != generation {
				return
			}
			cancel()
			if err != nil {
				state.Set(copyError)
				if options.OnError != nil {
					options.OnError(err)
				}
			} else {
				state.Set(copySuccess)
				if options.OnSuccess != nil {
					options.OnSuccess()
				}
			}
			if options.NotifyToast {
				message := ui.Toast{ID: toastID, Title: options.Success}
				if err != nil {
					message.Title, message.Type = options.Failure, "error"
				}
				toastID = window.AddToast(message)
			}
			cancelTimer = window.After(resetAfter, func() {
				cancelTimer = nil
				if button.Valid() && attempt == generation {
					state.Set(copyIdle)
				}
			})
		})
	})
}
