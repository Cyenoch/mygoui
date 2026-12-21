package uiarc

import (
	"math"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui/headless"
	style "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type SplitOptions struct {
	Vertical, Percent bool
	Style             []style.Attr
	Limits            ui.SplitLimits
	Gap               float32
	Reset             float32
	HasReset          bool
	Second            bool
	Collapsed         func() bool
	GripAlways        bool
}

type SidebarOptions struct {
	Header     func()
	Footer     func()
	Borderless bool
	FadeEdges  bool
	Style      []style.Attr
}

type SidebarSectionOptions struct {
	Open      *ui.Signal[bool]
	Action    *ui.SidebarAction
	Count     string
	CountFunc func() string
	Style     []style.Attr
}

type SidebarItemOptions struct {
	Icon     *ui.SVG
	Style    []style.Attr
	Trailing func()
	Badge    string
	Disabled func() bool
}

var (
	splitFace = style.Of(
		style.Grow(1), style.Align(style.Stretch), style.MinWidth(0), style.MinHeight(0),
	)
	sidebarFace = style.Of(
		style.Width(224), style.NoShrink(true), style.MinHeight(0),
	)
	sidebarBodyFace = style.Of(
		style.Width(style.Fill), style.Grow(1), style.MinHeight(0),
		style.Padding(10), style.Gap(2),
	)
	sidebarSectionHeadFace = style.Of(
		choiceRow, style.Width(style.Fill), style.Gap(6),
		style.Padding(5, 8), style.Radius(8), style.NoShrink(true),
		style.Cursor(style.CursorPointer), inputMotion,
	)
	sidebarSectionActionFace = style.Of(
		shellIconButtonFace, style.Size(22), style.MinHeight(22), style.Radius(6),
		style.Margin(0, 2, 0, 0),
	)
	sidebarSectionPanelFace = style.Of(
		style.Gap(2), style.Padding(0, 0, 0, 17), style.NoShrink(true),
		ui.Animate(&ui.Transition{Animation: defaults.Spring.Smooth}),
		style.Enter(style.Collapse(true)), style.Exit(style.Collapse(true)),
	)
	sidebarItemFace = style.Of(
		choiceRow, style.Gap(8), style.Padding(7, 10), style.Radius(8),
		style.NoWrap(true), style.NoShrink(true),
		style.FontSize(TypeScale.SM), style.Cursor(style.CursorPointer),
		inputMotion,
	)
	barFace = style.Of(
		style.Direction(style.Horizontal), style.Align(style.Center), style.MinWidth(0),
		style.BorderColor(style.Palette.Border),
	)
	toolbarFace = style.Of(
		barFace, style.MinHeight(48), style.Padding(8, 12), style.Gap(8), style.BorderWidth(0, 0, 1, 0),
	)
	statusFace = style.Of(
		barFace, style.NoShrink(true), style.Wrap(true), style.Padding(6, 12), style.Gap(10),
		style.BorderWidth(1, 0, 0, 0), style.FontSize(TypeScale.XS),
		style.FontFeatures("tnum"),
	)
)

const (
	splitGripThick  float32 = 4
	splitGripLength float32 = 32
	splitHitSlop    float64 = 7
	splitMinPane    float32 = 40
)

type splitGripState struct {
	hovered *ui.Signal[bool]
	active  *ui.Signal[bool]
	anim    *ui.Animated
}

func newSplitGrip(window *ui.Context, tokens func() Tokens, target ui.Element) *splitGripState {
	hovered := ui.NewSignal(false)
	active := ui.NewSignal(false)
	anim := ui.NewAnimated(0, ui.Animation{Duration: defaults.Duration.Fast, Ease: defaults.Ease.Standard})
	ui.Watch(func() bool {
		return hovered.Get() || active.Get()
	}, func(shown, _ bool) {
		targetVal := float32(0)
		if shown {
			targetVal = 1
		}
		if window.Preferences().ReduceMotion || window.Instant() {
			anim.Jump(targetVal)
		} else {
			anim.Set(targetVal)
		}
	})
	ui.Effect(func() {
		anim.Get()
		hovered.Get()
		active.Get()
		tokens()
		target.Repaint()
	})
	return &splitGripState{hovered: hovered, active: active, anim: anim}
}

func (g *splitGripState) progress(p *ui.Painter) float32 {
	if p.ReduceMotion() {
		if g.hovered.Peek() || g.active.Peek() {
			return 1
		}
		return 0
	}
	return g.anim.Peek()
}

func paintSplitDivider(p *ui.Painter, r ui.Rect, t Tokens, vertical bool, center, prog, alphaScale float32, active, drawLine, gripAlways bool) {
	if alphaScale <= 0.005 {
		return
	}
	if drawLine || prog > 0.01 {
		lineColor := t.Border
		if prog > 0.01 {
			lineColor = t.Border.MixOklab(t.BorderStrong, prog)
		}
		if alphaScale < 1 {
			lineColor = lineColor.Alpha(alphaScale)
		}
		if vertical {
			p.Fill(ui.Rect{X: r.X, Y: r.Y + center - 0.5, W: r.W, H: 1}, lineColor, 0)
		} else {
			p.Fill(ui.Rect{X: r.X + center - 0.5, Y: r.Y, W: 1, H: r.H}, lineColor, 0)
		}
	}

	alpha := prog
	scale := float32(0.6 + 0.4*prog)
	if gripAlways {
		alpha = max(alpha, 0.72)
		if prog == 0 {
			scale = 1
		}
	}
	alpha *= alphaScale
	if alpha <= 0.01 {
		return
	}
	gripColor := t.BorderStrong.Alpha(alpha)
	if active {
		gripColor = t.Foreground.Alpha(alpha)
	}
	gripLen := min(splitGripLength*scale, max(r.H-8, 0))
	if vertical {
		gripLen = min(splitGripLength*scale, max(r.W-8, 0))
	}
	if gripLen <= 0 {
		return
	}
	if vertical {
		gx := r.X + (r.W-gripLen)/2
		gy := r.Y + center - splitGripThick/2
		p.Fill(ui.Rect{X: gx, Y: gy, W: gripLen, H: splitGripThick}, gripColor, splitGripThick/2)
	} else {
		gx := r.X + center - splitGripThick/2
		gy := r.Y + (r.H-gripLen)/2
		p.Fill(ui.Rect{X: gx, Y: gy, W: splitGripThick, H: gripLen}, gripColor, splitGripThick/2)
	}
}

func clampSplitPaneWidth(v, total float32, lim ui.SplitLimits, second bool) float32 {
	if second {
		lim = ui.SplitLimits{
			FirstMin:  lim.SecondMin,
			FirstMax:  lim.SecondMax,
			SecondMin: lim.FirstMin,
			SecondMax: lim.FirstMax,
		}
	}
	firstMin, secondMin := max(lim.FirstMin, splitMinPane), max(lim.SecondMin, splitMinPane)
	if lim.FirstMax > 0 {
		v = min(v, max(lim.FirstMax, firstMin))
	}
	if total > 0 {
		if lim.SecondMax > 0 {
			at := total - max(lim.SecondMax, secondMin)
			if lim.FirstMax > 0 {
				at = min(at, max(lim.FirstMax, firstMin))
			}
			v = max(v, at)
		}
		v = min(v, total-secondMin)
	}
	return max(v, firstMin)
}

func splitDividerCenter(split, firstProbe, secondProbe ui.Element, vertical bool, collapsed func() bool) (center float32, ok bool) {
	if collapsed != nil && ui.Untrack(collapsed) {
		return 0, false
	}
	if !split.Valid() || !firstProbe.Valid() || !secondProbe.Valid() {
		return 0, false
	}
	rb := split.Bounds()
	fb := firstProbe.Bounds()
	sb := secondProbe.Bounds()
	if fb.W <= 0 || fb.H <= 0 || sb.W <= 0 || sb.H <= 0 {
		return 0, false
	}
	if vertical {
		if sb.Y >= fb.Y+fb.H-0.5 {
			return (fb.Y+fb.H+sb.Y)/2 - rb.Y, true
		}
		if fb.Y >= sb.Y+sb.H-0.5 {
			return (sb.Y+sb.H+fb.Y)/2 - rb.Y, true
		}
		return 0, false
	}
	if sb.X >= fb.X+fb.W-0.5 {
		return (fb.X+fb.W+sb.X)/2 - rb.X, true
	}
	if fb.X >= sb.X+sb.W-0.5 {
		return (sb.X+sb.W+fb.X)/2 - rb.X, true
	}
	return 0, false
}

// SplitPane builds a resizable split container aligned with uiarc/resizable-panels:
// smooth hover/active 4×32px centered pill grip, neutral divider hairline, Limits,
// Reset, Second sizing, and beta.13 Collapsed panel hiding.
func SplitPane(size *ui.Signal[float32], options SplitOptions, first, second func()) *ui.SplitElement {
	window := ui.Current()
	tokens := CurrentTokens()

	horizontal, vertical := ui.Split, ui.SplitVertical
	if options.Percent {
		horizontal, vertical = ui.SplitPercent, ui.SplitVerticalPercent
	}
	makeSplit, direction := horizontal, style.Horizontal
	if options.Vertical {
		makeSplit, direction = vertical, style.Vertical
	}

	var firstProbe, secondProbe ui.Element
	wrapPane := func(fn func(), probe *ui.Element) func() {
		return func() {
			if fn != nil {
				fn()
			}
			ui.Box().BaseStyle(style.Position(style.Absolute), style.Insets(0)).
				PassThrough(true).AccessHidden(true).Ref(probe)
		}
	}

	split := makeSplit(size, wrapPane(first, &firstProbe), wrapPane(second, &secondProbe))
	split.BaseStyle(splitFace, style.Direction(direction)).Style(options.Style...)
	if options.Limits != (ui.SplitLimits{}) {
		split.Limits(options.Limits)
	}
	if options.Gap > 0 {
		split.Gap(options.Gap)
	}
	if options.HasReset || options.Reset > 0 {
		split.Reset(options.Reset)
	}
	if options.Second {
		split.Second()
	}
	if options.Collapsed != nil {
		split.Collapsed(options.Collapsed)
	}

	grip := newSplitGrip(window, tokens, split.Element)

	isNearDivider := func(coord float32) bool {
		center, ok := splitDividerCenter(split.Element, firstProbe, secondProbe, options.Vertical, options.Collapsed)
		if !ok {
			return false
		}
		return math.Abs(float64(coord-center)) <= splitHitSlop
	}

	split.OnPointerMove(func(x, y float32) {
		coord := x
		if options.Vertical {
			coord = y
		}
		grip.hovered.Set(isNearDivider(coord))
	})
	split.OnHover(func(in bool) {
		if !in {
			grip.hovered.Set(false)
		}
	})
	split.ObserveInput(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerDown:
			coord := ev.X
			if options.Vertical {
				coord = ev.Y
			}
			if isNearDivider(coord) {
				grip.active.Set(true)
			}
		case ui.InputPointerUp:
			grip.active.Set(false)
		}
	})

	split.DrawOver(func(p *ui.Painter, r ui.Rect) {
		center, ok := splitDividerCenter(split.Element, firstProbe, secondProbe, options.Vertical, options.Collapsed)
		if !ok {
			return
		}
		paintSplitDivider(p, r, TokensOf(p.Theme()), options.Vertical, center, grip.progress(p), 1, grip.active.Peek(), options.Gap <= 0, options.GripAlways)
	})

	return split
}

type sidebarItemEntry struct {
	id       string
	label    string
	el       ui.Element
	seq      uint64
	disabled func() bool
}

type sidebarState struct {
	root     ui.Element
	selected *ui.Signal[string]
	sel      *ui.Selector[string]
	focused  *ui.Signal[bool]
	mu       sync.Mutex
	nextSeq  uint64
	items    []*sidebarItemEntry
	typed    string
	typedAt  time.Time
}

var sidebarScopes struct {
	mu       sync.RWMutex
	stack    []*sidebarState
	byWindow map[*ui.Context][]*sidebarState
}

func pushSidebarScope(state *sidebarState) func() {
	sidebarScopes.mu.Lock()
	sidebarScopes.stack = append(sidebarScopes.stack, state)
	sidebarScopes.mu.Unlock()
	return func() {
		sidebarScopes.mu.Lock()
		if n := len(sidebarScopes.stack); n > 0 {
			sidebarScopes.stack[n-1] = nil
			sidebarScopes.stack = sidebarScopes.stack[:n-1]
		}
		sidebarScopes.mu.Unlock()
	}
}

func registerWindowSidebar(w *ui.Context, state *sidebarState) func() {
	sidebarScopes.mu.Lock()
	if sidebarScopes.byWindow == nil {
		sidebarScopes.byWindow = map[*ui.Context][]*sidebarState{}
	}
	sidebarScopes.byWindow[w] = append(sidebarScopes.byWindow[w], state)
	sidebarScopes.mu.Unlock()
	return func() {
		sidebarScopes.mu.Lock()
		list := sidebarScopes.byWindow[w]
		if idx := slices.Index(list, state); idx >= 0 {
			list = slices.Delete(list, idx, idx+1)
		}
		if len(list) == 0 {
			delete(sidebarScopes.byWindow, w)
		} else {
			sidebarScopes.byWindow[w] = list
		}
		sidebarScopes.mu.Unlock()
	}
}

func peekSidebarScope() *sidebarState {
	sidebarScopes.mu.RLock()
	defer sidebarScopes.mu.RUnlock()
	if len(sidebarScopes.stack) > 0 {
		return sidebarScopes.stack[len(sidebarScopes.stack)-1]
	}
	return nil
}

func resolveSidebarScope(w *ui.Context) *sidebarState {
	sidebarScopes.mu.RLock()
	defer sidebarScopes.mu.RUnlock()
	if len(sidebarScopes.stack) > 0 {
		return sidebarScopes.stack[len(sidebarScopes.stack)-1]
	}
	if w != nil {
		if list := sidebarScopes.byWindow[w]; len(list) == 1 {
			return list[0]
		}
	}
	return nil
}

func (s *sidebarState) registerItem(entry *sidebarItemEntry) func() {
	s.mu.Lock()
	s.nextSeq++
	entry.seq = s.nextSeq
	s.items = append(s.items, entry)
	s.mu.Unlock()
	return func() {
		s.mu.Lock()
		if idx := slices.Index(s.items, entry); idx >= 0 {
			s.items = slices.Delete(s.items, idx, idx+1)
		}
		s.mu.Unlock()
	}
}

func (s *sidebarState) enabledItems() []*sidebarItemEntry {
	s.mu.Lock()
	snapshot := slices.Clone(s.items)
	s.mu.Unlock()
	out := make([]*sidebarItemEntry, 0, len(snapshot))
	for _, item := range snapshot {
		if item.disabled != nil && item.disabled() {
			continue
		}
		if !item.el.Valid() {
			continue
		}
		b := item.el.Bounds()
		if b.W <= 0 || b.H <= 0 {
			continue
		}
		out = append(out, item)
	}
	slices.SortStableFunc(out, func(a, b *sidebarItemEntry) int {
		_, ay := a.el.LocalToWindow(0, 0)
		_, by := b.el.LocalToWindow(0, 0)
		if ay < by-0.5 {
			return -1
		}
		if ay > by+0.5 {
			return 1
		}
		if a.seq < b.seq {
			return -1
		}
		if a.seq > b.seq {
			return 1
		}
		return 0
	})
	return out
}

func keyRune(k ui.Key) rune {
	switch {
	case k >= ui.KeyA && k <= ui.KeyZ:
		return 'a' + rune(k-ui.KeyA)
	case k >= ui.Key0 && k <= ui.Key9:
		return '0' + rune(k-ui.Key0)
	default:
		return 0
	}
}

func (s *sidebarState) handleKey(k ui.KeyEvent) bool {
	if k.Mods&^ui.Shift != 0 {
		return false
	}
	items := s.enabledItems()
	if len(items) == 0 {
		return false
	}
	cur := s.selected.Peek()
	at := -1
	for i, item := range items {
		if item.id == cur {
			at = i
			break
		}
	}
	to := -1
	switch k.Key {
	case ui.KeyDown:
		to = min(at+1, len(items)-1)
	case ui.KeyUp:
		to = max(at-1, 0)
	case ui.KeyHome:
		to = 0
	case ui.KeyEnd:
		to = len(items) - 1
	default:
		ch := keyRune(k.Key)
		if ch == 0 {
			return false
		}
		now := time.Now()
		if now.Sub(s.typedAt) > time.Second {
			s.typed = ""
		}
		s.typed += string(ch)
		s.typedAt = now
		typed, start := s.typed, at
		if strings.Count(typed, typed[:1]) == len(typed) {
			typed = typed[:1]
		} else {
			start = at - 1
		}
		for d := 1; d <= len(items); d++ {
			j := (start + d + len(items)) % len(items)
			if strings.HasPrefix(strings.ToLower(items[j].label), typed) {
				to = j
				break
			}
		}
	}
	if to >= 0 && to < len(items) {
		s.selected.Set(items[to].id)
		return true
	}
	return false
}

// Sidebar builds a clean neutral sidebar (Background surface + 1px Border divider) with zero
// purple icons or solid Accent bars. Use SidebarWith for header/footer slots.
func Sidebar(selected *ui.Signal[string], label string, content func(), attrs ...style.Attr) ui.Element {
	return SidebarWith(selected, label, SidebarOptions{Style: attrs}, content)
}

// SidebarWith builds a configurable sidebar with optional top filter header, bottom status
// footer, edge-fade scrolling, and full keyboard tree navigation.
func SidebarWith(selected *ui.Signal[string], label string, options SidebarOptions, content func()) ui.Element {
	window := ui.Current()
	tokens := CurrentTokens()
	vibrant := window.Vibrancy()
	rtlState := newRTLTracker(window)

	if selected == nil {
		selected = ui.NewSignal("")
	}
	state := &sidebarState{
		selected: selected,
		sel:      ui.NewSelector[string](selected),
		focused:  ui.NewSignal(false),
	}
	ui.OnCleanup(registerWindowSidebar(window, state))

	root := ui.Column().BaseStyle(sidebarFace).Role(ui.RoleTree).Focusable()
	if label != "" {
		root.Label(label)
	}
	state.root = root
	root.OnFocus(func(on bool) { state.focused.Set(on) })
	root.OnKey(state.handleKey)

	background := func() style.Color {
		if vibrant.Get() {
			return style.Transparent
		}
		return tokens().Background
	}
	root.Style(style.Dynamic(func() style.Attr {
		t := tokens()
		var border style.Attr
		if options.Borderless {
			border = style.BorderWidth(0)
		} else if rtlState.isRTL(window) {
			border = style.Of(style.BorderWidth(0, 0, 0, 1), style.BorderColor(t.Border))
		} else {
			border = style.Of(style.BorderWidth(0, 1, 0, 0), style.BorderColor(t.Border))
		}
		return style.Of(style.Background(background()), style.TextColor(t.Foreground), border)
	})).Style(options.Style...)

	return root.Children(func() {
		defer pushSidebarScope(state)()
		if options.Header != nil {
			ui.Column().BaseStyle(style.Width(style.Fill), style.NoShrink(true)).Children(options.Header)
		}
		scrollArea(ScrollAreaOptions{
			FadeEdges: options.FadeEdges,
			Style:     []style.Attr{sidebarBodyFace},
		}, background, content)
		if options.Footer != nil {
			ui.Column().BaseStyle(style.Width(style.Fill), style.NoShrink(true)).
				Style(style.Dynamic(func() style.Attr {
					t := tokens()
					return style.Of(style.BorderWidth(1, 0, 0, 0), style.BorderColor(t.BorderSubtle))
				})).
				Children(options.Footer)
		}
	})
}

// SidebarSection renders a collapsible sidebar group header with 12px Medium muted title,
// optional action button, and optional item count badge.
func SidebarSection(title string, open *ui.Signal[bool], action *ui.SidebarAction, content func(), attrs ...style.Attr) ui.Element {
	return SidebarSectionWith(title, SidebarSectionOptions{
		Open:   open,
		Action: action,
		Style:  attrs,
	}, content)
}

// SidebarSectionWith renders a collapsible sidebar group header aligned with uiarc.dev
// (left rotating chevron, 12px Medium TextMuted label, right tabular-nums Count, and optional Action).
func SidebarSectionWith(title string, options SidebarSectionOptions, content func()) ui.Element {
	tokens := CurrentTokens()
	sb := peekSidebarScope()
	open := options.Open
	countText := func() string {
		if options.CountFunc != nil {
			return options.CountFunc()
		}
		return options.Count
	}

	section := ui.Column().BaseStyle(style.Gap(2), style.NoShrink(true), style.Padding(8, 0, 0, 0)).
		Style(options.Style...)

	return section.Children(func() {
		var head ui.Element
		buildHeadContent := func() {
			if open != nil {
				rotatingIcon(lucide.ChevronRight, 13, open.Get, 90, tokens)
			}
			ui.Text(title).BaseStyle(
				style.FontSize(TypeScale.XS), style.FontWeight(TypeScale.LabelWeight),
				style.Grow(1), style.SingleLine(true), style.MinWidth(0),
			).Style(style.TextColor(func() style.Color { return tokens().TextMuted }))
			if options.Count != "" || options.CountFunc != nil {
				ui.Text(countText).BaseStyle(
					style.FontSize(TypeScale.XS), style.FontWeight(TypeScale.BodyWeight),
					style.FontFeatures("tnum"), style.NoShrink(true),
				).Style(style.TextColor(func() style.Color { return tokens().TextMuted }))
			}
		}

		headColors := style.Dynamic(func() style.Attr {
			t := tokens()
			if open == nil {
				return style.Of(style.Background(style.Transparent), style.Cursor(style.CursorDefault))
			}
			return style.Of(
				style.Background(style.Transparent),
				style.Hover(style.Background(t.SurfaceMuted)),
			)
		})

		if options.Action != nil {
			action := options.Action
			ui.Row().BaseStyle(choiceRow, style.Width(style.Fill), style.NoShrink(true)).Children(func() {
				head = ui.Row().BaseStyle(sidebarSectionHeadFace, style.Grow(1)).Style(headColors).
					Role(ui.RoleTreeItem).Label(title).Children(buildHeadContent)
				btn := headless.Button(action.Label).BaseStyle(sidebarSectionActionFace).
					Style(style.Dynamic(func() style.Attr { return shellIconColors(tokens()) })).
					Tooltip(action.Label).
					OnClick(func() {
						if action.OnClick != nil {
							action.OnClick()
						}
					})
				if action.Icon != nil {
					btn.Children(func() {
						ui.Icon(action.Icon).BaseStyle(style.Size(14), style.NoShrink(true)).AccessHidden(true)
					})
				}
			})
		} else {
			head = ui.Row().BaseStyle(sidebarSectionHeadFace).Style(headColors).
				Role(ui.RoleTreeItem).Label(title).Children(buildHeadContent)
		}

		if open == nil {
			if content != nil {
				content()
			}
			return
		}

		head.Focusable().Expanded(open)
		head.OnClick(func() { open.Set(!open.Peek()) })
		head.OnKey(func(k ui.KeyEvent) bool {
			if k.Mods == 0 && (k.Key == ui.KeyEnter || k.Key == ui.KeySpace) {
				open.Set(!open.Peek())
				return true
			}
			return false
		})
		ui.Show(open, func() {
			ui.Column().BaseStyle(sidebarSectionPanelFace).Children(func() {
				if sb != nil {
					defer pushSidebarScope(sb)()
				}
				if content != nil {
					content()
				}
			})
		})
	})
}

// SidebarItem renders a neutral sidebar navigation item: TextSecondary icon and label at rest,
// SurfaceMuted hover, and clean SurfaceMuted + Foreground Medium capsule when selected.
func SidebarItem(id, label string, options SidebarItemOptions) ui.Element {
	tokens := CurrentTokens()
	sb := resolveSidebarScope(ui.Current())

	chosen := func() bool {
		return sb != nil && sb.sel.Is(id)
	}
	isDisabled := func() bool {
		return options.Disabled != nil && options.Disabled()
	}

	el := ui.Row().BaseStyle(sidebarItemFace, style.Of(options.Style...)).
		Role(ui.RoleTreeItem).Checked(chosen)

	if sb != nil {
		entry := &sidebarItemEntry{id: id, label: label, el: el, disabled: options.Disabled}
		ui.OnCleanup(sb.registerItem(entry))
	}

	if options.Disabled != nil {
		el.Disabled(options.Disabled)
	}
	if sb != nil {
		el.OnClick(func() {
			if isDisabled() {
				return
			}
			sb.selected.Set(id)
			if sb.root.Valid() {
				sb.root.Focus()
			}
		})
	}

	el.Style(style.Dynamic(func() style.Attr {
		t := tokens()
		if chosen() {
			return style.Of(
				style.Background(t.SurfaceMuted),
				style.TextColor(t.Foreground),
				style.FontWeight(TypeScale.LabelWeight),
				style.Hover(style.Background(t.SurfaceMuted), style.TextColor(t.Foreground)),
			)
		}
		return style.Of(
			style.TextColor(t.TextSecondary),
			style.FontWeight(TypeScale.BodyWeight),
			style.Hover(style.Background(t.SurfaceHover), style.TextColor(t.Foreground)),
			style.Disabled(style.Opacity(.45), style.Cursor(style.CursorDefault)),
		)
	}))

	return el.Children(func() {
		if options.Icon != nil {
			ui.Icon(options.Icon).BaseStyle(style.Size(16), style.NoShrink(true)).
				Style(style.TextColor(func() style.Color {
					t := tokens()
					if chosen() {
						return t.Foreground
					}
					return t.TextSecondary
				})).
				AccessHidden(true)
		}
		ui.Text(label).BaseStyle(style.Grow(1), style.SingleLine(true), style.MinWidth(0))
		if options.Badge != "" {
			Badge(options.Badge, Override{})
		}
		if options.Trailing != nil {
			options.Trailing()
		}
	})
}

// Toolbar builds a horizontal toolbar with FocusGroup navigation and automatic More overflow
// menu while keeping Secondary button borders and backgrounds intact.
func Toolbar(label string, content func(), attrs ...style.Attr) ui.Element {
	tokens := CurrentTokens()
	vibrant := ui.Current().Vibrancy()
	el := ui.Toolbar(func() {
		if content != nil {
			content()
		}
	}).BaseStyle(toolbarFace).
		Style(style.Dynamic(func() style.Attr {
			t := tokens()
			bg := t.Background
			if vibrant.Get() {
				bg = style.Transparent
			}
			return style.Of(style.Background(bg), style.BorderColor(t.Border), style.TextColor(t.Foreground))
		}))
	return namedControl(el, label, attrs)
}

// StatusBar builds a bottom status strip consuming surface, border, and muted text tokens.
func StatusBar(label string, content func(), attrs ...style.Attr) ui.Element {
	tokens := CurrentTokens()
	vibrant := ui.Current().Vibrancy()
	el := ui.Row().BaseStyle(statusFace).Role(ui.RoleStatus).
		Style(style.Dynamic(func() style.Attr {
			t := tokens()
			bg := t.Background
			if vibrant.Get() {
				bg = style.Transparent
			}
			return style.Of(style.Background(bg), style.BorderColor(t.Border), style.TextColor(t.TextMuted))
		}))
	return namedControl(el, label, attrs).Children(content)
}

func ZStack(content func(), attrs ...style.Attr) ui.Element {
	return ui.ZStack().Style(attrs...).Children(content)
}

// BindShortcut follows a user-editable window shortcut. A zero key unbinds it.
func BindShortcut(key ui.Reader[ui.KeyShortcut], run func()) {
	ui.For(func() []ui.KeyShortcut {
		current := key.Get()
		if current.IsZero() {
			return nil
		}
		return []ui.KeyShortcut{current}
	}, func(current ui.KeyShortcut) ui.KeyShortcut { return current }, func(current ui.KeyShortcut) {
		ui.Shortcut(current.Mods, current.Key, run)
	})
}

// BackDrag attaches a back gesture to a dedicated handle. Distance is the
// full slide in DIPs, negative for a right-to-left drag.
func BackDrag(handle ui.Element, router *ui.Router, distance float32) ui.Element {
	if distance == 0 {
		panic("mygoui: BackDrag requires a nonzero distance")
	}
	var gesture *ui.BackGesture
	var start float32
	cancel := func() {
		gesture.Cancel()
		gesture = nil
	}
	ui.OnCleanup(cancel)
	ui.Watch(router.Location, func(string, string) { cancel() })
	return handle.OnPointer(func(event ui.PointerEvent) {
		if event.Button != 0 && event.Kind != ui.PointerCancel {
			return
		}
		progress := (event.Window.X - start) / distance
		switch event.Kind {
		case ui.PointerPress:
			cancel()
			gesture, start = router.BeginBack(), event.Window.X
		case ui.PointerMove:
			gesture.Update(progress)
		case ui.PointerRelease:
			if progress >= .5 {
				gesture.Finish()
				gesture = nil
			} else {
				cancel()
			}
		case ui.PointerCancel:
			cancel()
		}
	})
}
