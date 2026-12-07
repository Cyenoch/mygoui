package navigation

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/form"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/internal/touchhint"
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DocumentTab is one open document. Key is its stable identity, unique in
// the strip: the tab keeps its focus as the order changes. Dirty marks
// unsaved changes. Tooltip is shown on pointer rest, as the document's full
// path. Pinned shows the tab as its icon alone, with no close button; the
// caller keeps pinned tabs first, and dragging never takes a tab across the
// boundary.
type DocumentTab struct {
	Key     string
	Title   string
	Icon    *ui.SVG
	Dirty   bool
	Pinned  bool
	Tooltip string
}

// DocumentTabSizing is how tabs take the strip's width.
type DocumentTabSizing uint8

const (
	// DocumentTabsFixed gives each tab the width of its title, up to a limit.
	DocumentTabsFixed DocumentTabSizing = iota
	// DocumentTabsShrink narrows the tabs to share the strip, as a browser
	// does, and scrolls only once they reach their minimum.
	DocumentTabsShrink
)

// DocumentTabsOptions configures a document tab strip. Tabs (or TabsFunc) and
// Active (or ActiveFunc) are caller-owned and never modified: the strip reports
// what the user asked for and the caller applies it. OnMove reports that the tab
// at from goes to index to, counted after its removal. A nil OnClose, OnMove or
// OnAdd leaves that ability out. OnCloseMany receives the keys of the tabs the
// context menu's Close others and Close to the right ask for, which never
// include a pinned tab, in one call; without it each key goes to OnClose.
// Ctrl+Tab, Ctrl+Shift+Tab, Ctrl+PageDown and Ctrl+PageUp choose the next and
// previous tab and Cmd/Ctrl+W closes the active one while the focus is in the
// strip; WindowShortcuts has them work wherever the focus is in the window, for
// a window with one strip.
type DocumentTabsOptions struct {
	Tabs            []DocumentTab
	TabsFunc        func() []DocumentTab
	Active          string
	ActiveFunc      func() string
	Label           string
	Sizing          DocumentTabSizing
	WindowShortcuts bool
	OnSelect        func(key string)
	OnClose         func(key string)
	OnCloseMany     func(keys []string)
	OnMove          func(from, to int)
	OnAdd           func()
}

type docDragState struct {
	held      int
	heldKey   string
	startWinX float32
	dx        float32
	moved     bool
	lo, hi    int
	bounds    []ui.Rect
}

func docTabEnterExit() []mygostyle.Attr {
	return []mygostyle.Attr{
		mygostyle.Enter(mygostyle.Collapse(true), mygostyle.Opacity(0)),
		mygostyle.Exit(mygostyle.Collapse(true), mygostyle.Opacity(0)),
	}
}

func docTabLayoutTransition(position, width bool) *ui.Transition {
	m := theme.Motion()
	return &ui.Transition{
		Animation: ui.Animation{Duration: m.Reveal, Ease: m.Ease},
		Position:  position,
		Width:     width,
		Opacity:   true,
	}
}

func docTabStripTransition() mygostyle.Attr {
	m := theme.Motion()
	return ui.Animate(&ui.Transition{
		Animation: ui.Animation{Duration: m.Reveal, Ease: m.Ease},
		Position:  true,
		Width:     true,
	})
}

// DocumentTabs builds a strip of document tabs. A click, Enter or Space
// selects a tab; the arrows, Home and End move the focus along the strip,
// which is one focus stop. A tab closes from its close button, a middle
// click, Cmd/Ctrl+W or Delete, and moves by dragging it or with Alt+Left and
// Alt+Right; letting go of a dragged tab selects it, as a click does. A
// secondary click opens a menu to close the tab, the others or those after
// it. When the caller removes a focused tab, the tab that takes its place
// takes the focus.
//
// The strip scrolls when the tabs overflow: its edges fade where more tabs
// lie beyond, the wheel scrolls it sideways, a menu lists every tab, and a
// newly active tab is brought into view.
func DocumentTabs(o DocumentTabsOptions) ui.Element {
	c := ui.Current()
	gap := theme.ScaleFor(c, theme.Space(0.5))
	tabsMemo := ui.NewMemoFunc(func() []DocumentTab {
		if o.TabsFunc != nil {
			return o.TabsFunc()
		}
		return o.Tabs
	}, slices.Equal[[]DocumentTab])
	activeMemo := ui.NewMemo(func() string {
		if o.ActiveFunc != nil {
			return o.ActiveFunc()
		}
		return o.Active
	})

	root := ui.Row().Style(
		mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.NoShrink(true),
		mygostyle.Align(mygostyle.Center), mygostyle.Gap(gap), mygostyle.Padding(gap),
		mygostyle.Radius(func() float32 { return theme.RadiusScale().LG }),
		mygostyle.Background(func() mygostyle.Color { return theme.ColorsFor(c).MutedBackground }),
	)

	rootSize := root.Size()
	scroll := ui.NewScrollState()
	drag := ui.NewSignalFunc(docDragState{held: -1}, nil)
	listOpen := ui.NewSignal(false)
	tabEls := map[string]ui.Element{}

	var (
		refocusIdx = -1
		refocusKey string
		afterDrop  bool
		middleDown bool
		middleKey  string
		addSize    ui.Reader[ui.Size]
		viewSize   ui.Reader[ui.Size]
	)
	stillMove := ui.NewSignal(false)

	forward := func() int {
		if c.Direction() == ui.RightToLeft {
			return -1
		}
		return 1
	}

	groupOf := func(tabs []DocumentTab, i int) (lo, hi int) {
		split := 0
		for split < len(tabs) && tabs[split].Pinned {
			split++
		}
		if i < split {
			return 0, split - 1
		}
		return split, len(tabs) - 1
	}

	sharedMemo := ui.NewMemoFunc(func() (res struct {
		width   float32
		crowded bool
	}) {
		if o.Sizing != DocumentTabsShrink {
			return res
		}
		tabs := tabsMemo.Get()
		split := 0
		for split < len(tabs) && tabs[split].Pinned {
			split++
		}
		var addW float32
		if addSize != nil {
			addW = addSize.Get().Width
		}
		res.width, res.crowded = docTabSharedWidth(rootSize.Get().Width, addW, split, len(tabs)-split, gap, o.OnAdd != nil)
		return res
	}, func(a, b struct {
		width   float32
		crowded bool
	}) bool {
		return a == b
	})

	overflowing := ui.NewMemo(func() bool {
		if o.Sizing == DocumentTabsShrink {
			return sharedMemo.Get().crowded
		}
		return scroll.MaxX() > 0.5
	})

	revealTab := func(key string) {
		el, ok := tabEls[key]
		if !ok {
			return
		}
		var laidOut bool
		if viewSize != nil {
			laidOut = viewSize.Peek().Width > 0
		}
		still := theme.ReduceMotion() || !laidOut
		el.ScrollIntoView(docTabScrollTo(still, laidOut))
	}

	closeTabs := func(keys []string, origin string, focusWasWithin bool) {
		tabs := tabsMemo.Peek()
		if origin != "" {
			if idx := slices.IndexFunc(tabs, func(tab DocumentTab) bool { return tab.Key == origin }); idx >= 0 && slices.Contains(keys, origin) {
				refocusIdx, refocusKey = idx, origin
			}
		} else if focusWasWithin {
			for idx, tab := range tabs {
				if el, ok := tabEls[tab.Key]; ok && el.FocusWithin() && slices.Contains(keys, tab.Key) {
					refocusIdx, refocusKey = idx, tab.Key
					break
				}
			}
		}
		docTabCloseKeys(o, keys)
	}

	var viewport ui.Element
	root.Children(func() {
		viewport = ui.ScrollView().
			Style(
				mygostyle.Direction(mygostyle.Horizontal), mygostyle.Overflow(mygostyle.ScrollX),
				mygostyle.MinWidth(0), mygostyle.Grow(1), mygostyle.Shrink(1), mygostyle.Basis(0),
				docTabStripTransition(),
			).
			Key("strip").Scrollbars(false).TrackScroll(scroll)
		viewSize = viewport.Size()
		viewport.OnScroll(func(ev ui.ScrollEvent) bool { return docTabWheel(scroll, ev) })
		docTabEdges(viewport, scroll, viewSize)

		viewport.Children(func() {
			list := ui.Row().Style(mygostyle.NoShrink(true), mygostyle.Gap(gap)).Role(ui.RoleTabList).FocusGroup(ui.Horizontal)
			if o.Label != "" {
				list.Label(o.Label)
			}
			list.Children(func() {
				ui.ForStore(tabsMemo, func(tab DocumentTab) string { return tab.Key }, func(tabStore *ui.Store[DocumentTab]) {
					initTab := tabStore.Peek()
					key := initTab.Key
					closable := o.OnClose != nil && !initTab.Pinned
					height := theme.ScaleFor(c, theme.HeightButtonSM)

					tabHovered := ui.NewSignal(false)
					closeHovered := ui.NewSignal(false)
					isActive := ui.NewMemo(func() bool { return activeMemo.Get() == key })

					m := theme.Motion()
					faceAnim := ui.NewAnimated(boolFloat(isActive.Peek()), ui.Animation{Duration: m.State, Ease: m.Ease, NonMotion: true})
					ui.Watch(isActive.Get, func(on, _ bool) {
						faceAnim.Set(boolFloat(on))
					})

					type shiftTarget struct {
						x    float32
						snap bool
					}
					shiftAnim := ui.NewAnimated(float32(0), ui.Animation{Duration: m.Shift, Ease: m.Ease})
					ui.WatchFunc(func() shiftTarget {
						d := drag.Get()
						if d.held < 0 {
							return shiftTarget{0, true}
						}
						if d.heldKey == key {
							return shiftTarget{d.dx, true}
						}
						tabs := tabsMemo.Peek()
						idx := slices.IndexFunc(tabs, func(t DocumentTab) bool { return t.Key == key })
						if idx < 0 || d.held >= len(d.bounds) || idx >= len(d.bounds) {
							return shiftTarget{0, false}
						}
						over := docTabOver(d.bounds, d.held, d.dx, d.lo, d.hi)
						return shiftTarget{docTabShiftOf(d.bounds, d.held, over, idx, gap) * float32(forward()), false}
					}, func(v, _ shiftTarget) {
						if v.snap {
							shiftAnim.Jump(v.x)
						} else {
							shiftAnim.Set(v.x)
						}
					}, nil)

					baseAttrs := []mygostyle.Attr{
						mygostyle.Direction(mygostyle.Horizontal),
						mygostyle.Align(mygostyle.Center),
						mygostyle.Gap(theme.ScaleFor(c, theme.Space(1.5))),
						mygostyle.NoShrink(true),
						mygostyle.Height(height),
						mygostyle.MaxWidth(theme.ScaleFor(c, 200)),
						mygostyle.PaddingStart(theme.ScaleFor(c, theme.Space(2.5))),
						mygostyle.PaddingEnd(theme.ScaleFor(c, theme.Space(2.5))),
						mygostyle.Radius(func() float32 { return theme.RadiusScale().MD }),
						mygostyle.X(shiftAnim.Get),
						mygostyle.ZIndex(func() int {
							if drag.Get().heldKey == key {
								return 1
							}
							return 0
						}),
						mygostyle.TextColor(selectionInk(
							isActive.Get,
							func() bool { return tabHovered.Get() || drag.Get().heldKey == key },
							func() mygostyle.Color {
								tc := theme.ColorsFor(c)
								return legibleInk(tc.MutedForeground, tc.Foreground, tc.MutedBackground.Over(tc.Background))
							},
							func() mygostyle.Color { return theme.ColorsFor(c).Foreground },
							func() mygostyle.Color { return theme.ColorsFor(c).Foreground },
						)),
						mygostyle.Background(func() mygostyle.Color {
							raised := faceAnim.Get()
							if drag.Get().heldKey == key {
								raised = 1
							}
							if raised <= 0 {
								return mygostyle.Transparent
							}
							return segmentBackground(c, theme.ColorsFor(c)).Alpha(raised)
						}),
						mygostyle.Shadow(func() []mygostyle.BoxShadow {
							raised := faceAnim.Get()
							if drag.Get().heldKey == key {
								raised = 1
							}
							if raised <= 0 {
								return nil
							}
							return fadedShadows(theme.SurfaceShadows(c.Theme().Dark), raised)
						}),
						mygostyle.Dynamic(func() mygostyle.Attr {
							var a []mygostyle.Attr
							t := tabStore.Get()
							switch {
							case t.Pinned:
								a = append(a, mygostyle.Width(height), mygostyle.Padding(0), mygostyle.Justify(mygostyle.Center))
							case sharedMemo.Get().width > 0:
								a = append(a, mygostyle.Width(sharedMemo.Get().width))
							}
							if !t.Pinned && (closable || t.Dirty) {
								a = append(a, mygostyle.PaddingEnd(theme.ScaleFor(c, theme.Space(1))))
							}
							if stillMove.Get() {
								a = append(a, ui.Animate(docTabLayoutTransition(false, true)))
							} else {
								a = append(a, ui.Animate(docTabLayoutTransition(true, true)))
							}
							return mygostyle.Of(a...)
						}),
					}
					baseAttrs = append(baseAttrs, docTabEnterExit()...)

					el := ui.ButtonBase().Key(key).Role(ui.RoleTab).AccessSelected(isActive.Get).
						Label(tabStore.Select(func(t *DocumentTab) string { return t.Title })).
						Description(tabStore.Select(func(t *DocumentTab) string {
							if t.Dirty {
								return locale.M().Modified
							}
							return ""
						})).
						Tooltip(tabStore.Select(func(t *DocumentTab) string {
							switch {
							case t.Tooltip != "":
								return t.Tooltip
							case t.Pinned:
								return t.Title
							}
							return ""
						})).
						FocusRing(true).
						Style(baseAttrs...).
						OnHover(tabHovered.Set)

					tabEls[key] = el
					ui.OnCleanup(func() {
						if tabEls[key] == el {
							delete(tabEls, key)
						}
					})

					var closeBtnClicked bool
					el.Children(func() {
						ui.Dynamic(func() {
							t := tabStore.Get()
							switch {
							case t.Icon != nil:
								glyph := theme.ScaleFor(c, theme.IconSM)
								ui.Icon(t.Icon).Style(mygostyle.Width(glyph), mygostyle.Height(glyph), mygostyle.NoShrink(true))
							case t.Pinned:
								style.Text(ui.Text(docTabInitial(t.Title)), theme.SM()).Style(mygostyle.FontWeight(theme.WeightMedium))
							}
						})
						if initTab.Pinned {
							ui.Show(tabStore.Select(func(t *DocumentTab) bool { return t.Dirty }), func() {
								dot := theme.ScaleFor(c, theme.Space(1.5))
								ui.Box().Style(
									mygostyle.Position(mygostyle.Absolute),
									mygostyle.Top(theme.ScaleFor(c, theme.Space(1))),
									mygostyle.Right(theme.ScaleFor(c, theme.Space(1))),
									mygostyle.Width(dot), mygostyle.Height(dot),
									mygostyle.Radius(dot/2),
									mygostyle.Background(func() mygostyle.Color {
										tc := theme.ColorsFor(c)
										if isActive.Get() || tabHovered.Get() || drag.Get().heldKey == key {
											return tc.Foreground
										}
										return legibleInk(tc.MutedForeground, tc.Foreground, tc.MutedBackground.Over(tc.Background))
									}),
								)
							})
							return
						}
						style.Text(ui.Text(tabStore.Select(func(t *DocumentTab) string { return t.Title })), theme.SM()).
							Style(mygostyle.FontWeight(theme.WeightMedium), mygostyle.SingleLine(true), mygostyle.MinWidth(0), mygostyle.Shrink(1))
						if closable || initTab.Dirty {
							docTabClose(
								tabStore, closable,
								func() bool { return isActive.Get() || tabHovered.Get() },
								closeHovered,
								func() mygostyle.Color {
									tc := theme.ColorsFor(c)
									if isActive.Get() || tabHovered.Get() || drag.Get().heldKey == key {
										return tc.Foreground
									}
									return legibleInk(tc.MutedForeground, tc.Foreground, tc.MutedBackground.Over(tc.Background))
								},
								func() {
									closeBtnClicked = true
									if o.OnClose != nil {
										closeTabs([]string{key}, "", el.FocusWithin())
									}
								},
							)
						}
					})

					if o.OnClose != nil && !initTab.Pinned {
						el.OnShortcut(0, ui.KeyDelete, func() {
							closeTabs([]string{key}, "", el.FocusWithin())
						})
					}
					el.OnClick(func() {
						if closeBtnClicked {
							closeBtnClicked = false
							return
						}
						if o.OnSelect != nil && !isActive.Peek() {
							o.OnSelect(key)
						}
					})
					el.OnPointer(func(ev ui.PointerEvent) {
						if closable && ev.Button == 2 {
							switch ev.Kind {
							case ui.PointerPress:
								middleKey, middleDown = key, true
							case ui.PointerRelease:
								was := middleDown && middleKey == key
								middleDown, middleKey = false, ""
								if was && el.Bounds().Contains(ev.Window) && o.OnClose != nil {
									closeTabs([]string{key}, "", el.FocusWithin())
								}
							}
							return
						}
						if o.OnMove == nil || ev.Button != 0 || closeHovered.Peek() {
							return
						}
						switch ev.Kind {
						case ui.PointerPress:
							tabs := tabsMemo.Peek()
							heldIdx := slices.IndexFunc(tabs, func(t DocumentTab) bool { return t.Key == key })
							if heldIdx < 0 {
								return
							}
							bounds := make([]ui.Rect, len(tabs))
							for i, tb := range tabs {
								if tel, ok := tabEls[tb.Key]; ok {
									bounds[i] = tel.LayoutBounds()
								}
							}
							lo, hi := groupOf(tabs, heldIdx)
							drag.Set(docDragState{
								held: heldIdx, heldKey: key, startWinX: ev.Window.X,
								lo: lo, hi: hi, bounds: bounds,
							})
							touchhint.Held(true)
						case ui.PointerMove:
							d := drag.Peek()
							if d.held < 0 || d.heldKey != key {
								return
							}
							d.dx = docTabClamp(d.bounds, d.held, ev.Window.X-d.startWinX, d.lo, d.hi)
							if d.dx != 0 {
								d.moved = true
							}
							drag.Set(d)
						case ui.PointerRelease:
							d := drag.Peek()
							if d.held < 0 || d.heldKey != key {
								return
							}
							touchhint.Held(false)
							from := d.held
							over := docTabOver(d.bounds, d.held, d.dx, d.lo, d.hi)
							drag.Set(docDragState{held: -1})
							if from != over && o.OnMove != nil {
								afterDrop = true
								o.OnMove(from, over)
							}
							if d.moved && o.OnSelect != nil && !isActive.Peek() {
								o.OnSelect(key)
							}
						}
					})
					if o.OnMove != nil {
						stepMove := func(delta int) {
							tabs := tabsMemo.Peek()
							idx := slices.IndexFunc(tabs, func(t DocumentTab) bool { return t.Key == key })
							if idx < 0 {
								return
							}
							lo, hi := groupOf(tabs, idx)
							if j := idx + delta; j >= lo && j <= hi {
								o.OnMove(idx, j)
							}
						}
						el.OnShortcut(ui.Alt, ui.KeyLeft, func() { stepMove(-forward()) })
						el.OnShortcut(ui.Alt, ui.KeyRight, func() { stepMove(forward()) })
					}
					if o.OnClose != nil {
						el.PopoverMenu(func(m *ui.Menu) {
							tabs := tabsMemo.Peek()
							idx := slices.IndexFunc(tabs, func(t DocumentTab) bool { return t.Key == key })
							if idx < 0 {
								return
							}
							menuOpts := docTabMenu(o, tabs, idx, func(keys []string) {
								closeTabs(keys, key, true)
							})
							contextMenuBuilder(menuOpts, true)(m)
						})
					}
				})
			})
		})

		ui.Show(overflowing.Get, func() {
			docTabAllTabs(listOpen, tabsMemo, activeMemo, o, func(key string) {
				revealTab(key)
				if o.OnSelect != nil {
					o.OnSelect(key)
				}
			})
		})
		if o.OnAdd != nil {
			add := mygoui.Button(mygoui.ButtonOptions{
				Label: locale.M().Add, Icon: lucide.Plus(), IconOnly: true,
				Variant: mygoui.ButtonGhost, Size: theme.ButtonSmall, OnClick: o.OnAdd,
			}).Key("add").Style(docTabStripTransition())
			addSize = add.Size()
		}
	})

	ui.WatchFunc(tabsMemo.Get, func(tabs, _ []DocumentTab) {
		if afterDrop {
			afterDrop = false
			stillMove.Set(true)
		} else if stillMove.Peek() {
			stillMove.Set(false)
		}
		if refocusIdx >= 0 && len(tabs) > 0 && (refocusIdx >= len(tabs) || tabs[refocusIdx].Key != refocusKey) {
			nextIdx := min(refocusIdx, len(tabs)-1)
			refocusIdx, refocusKey = -1, ""
			if el, ok := tabEls[tabs[nextIdx].Key]; ok {
				el.Focus()
			}
		} else {
			refocusIdx, refocusKey = -1, ""
		}
		if active := activeMemo.Peek(); active != "" {
			revealTab(active)
		}
	}, slices.Equal[[]DocumentTab])

	ui.Watch(activeMemo.Get, func(active, _ string) {
		if active != "" {
			revealTab(active)
		}
	})

	ui.Watch(overflowing.Get, func(isOver, _ bool) {
		if isOver {
			if active := activeMemo.Peek(); active != "" {
				revealTab(active)
			}
		}
	})

	docTabShortcuts(root, o, tabsMemo, activeMemo, func(i int) {
		tabs := tabsMemo.Peek()
		if i < 0 || i >= len(tabs) || o.OnSelect == nil || len(tabs) <= 1 {
			return
		}
		k := tabs[i].Key
		if root.FocusWithin() {
			if el, ok := tabEls[k]; ok {
				el.Focus()
			}
		}
		o.OnSelect(k)
	}, func(key string) {
		closeTabs([]string{key}, "", root.FocusWithin())
	})

	return root
}

// docTabSharedWidth returns the width each unpinned tab takes to share the
// strip, and whether the tabs are crowded: at their minimum, with more than
// the strip holds.
func docTabSharedWidth(rootW, addW float32, pinned, tabs int, gap float32, add bool) (width float32, crowded bool) {
	if rootW <= 0 || tabs == 0 {
		return 0, false
	}
	room := rootW - 2*gap - float32(pinned)*(scale(theme.HeightButtonSM)+gap)
	if add {
		room -= addW + gap
	}
	fit := (room - float32(tabs-1)*gap) / float32(tabs)
	least := scale(96)
	return min(max(fit, least), scale(200)), fit < least-0.5
}

// docTabShortcuts binds the keys that choose and close tabs.
func docTabShortcuts(root ui.Element, o DocumentTabsOptions, tabsMemo *ui.Memo[[]DocumentTab], activeMemo *ui.Memo[string], pick func(int), closeKey func(string)) {
	bind := func(mods ui.Modifiers, key ui.Key, fn func()) {
		if o.WindowShortcuts {
			ui.Shortcut(mods, key, fn)
		} else {
			root.OnShortcut(mods, key, fn)
		}
	}
	if o.OnSelect != nil {
		step := func(by int) func() {
			return func() {
				tabs := tabsMemo.Peek()
				n := len(tabs)
				if n <= 1 {
					return
				}
				activeKey := activeMemo.Peek()
				active := slices.IndexFunc(tabs, func(t DocumentTab) bool { return t.Key == activeKey })
				switch {
				case active >= 0:
					pick(((active+by)%n + n) % n)
				case by > 0:
					pick(0)
				default:
					pick(n - 1)
				}
			}
		}
		bind(ui.Ctrl, ui.KeyTab, step(1))
		bind(ui.Ctrl|ui.Shift, ui.KeyTab, step(-1))
		bind(ui.Ctrl, ui.KeyPageDown, step(1))
		bind(ui.Ctrl, ui.KeyPageUp, step(-1))
	}
	if o.OnClose != nil {
		bind(ui.Cmd, ui.KeyW, func() {
			tabs := tabsMemo.Peek()
			activeKey := activeMemo.Peek()
			idx := slices.IndexFunc(tabs, func(t DocumentTab) bool { return t.Key == activeKey })
			if idx >= 0 && !tabs[idx].Pinned {
				closeKey(tabs[idx].Key)
			}
		})
	}
}

// docTabCloseKeys hands the keys a menu or a key asked to close to the
// caller: one at a time, or together where it takes them together.
func docTabCloseKeys(o DocumentTabsOptions, keys []string) {
	if o.OnCloseMany != nil && len(keys) > 1 {
		o.OnCloseMany(keys)
		return
	}
	for _, key := range keys {
		o.OnClose(key)
	}
}

// docTabWheel scrolls the strip sideways by the wheel's vertical turn, as a
// browser's tab strip does. Sideways scrolling is the scroll container's own.
func docTabWheel(s *ui.ScrollState, ev ui.ScrollEvent) bool {
	maxX := s.MaxX()
	if ev.Mods != 0 || maxX <= 0 ||
		math.Abs(float64(ev.DY)) <= math.Abs(float64(ev.DX)) {
		return false
	}
	to := min(max(s.X()+ev.DY, 0), maxX)
	if ev.Precise {
		s.ScrollTo(to, 0)
	} else {
		m := theme.Motion()
		s.ScrollTo(to, 0, ui.Animation{Duration: m.State, Ease: m.Ease})
	}
	return true
}

// docTabEdges fades the strip's edges where tabs lie beyond them, by how far
// they lie.
func docTabEdges(viewport ui.Element, s *ui.ScrollState, viewSize ui.Reader[ui.Size]) {
	c := ui.Current()
	masked := false
	ui.Effect(func() {
		w := viewSize.Get().Width
		maxX := s.MaxX()
		x := s.X()
		reach := theme.ScaleFor(c, theme.Effects().FadeEdge)
		if maxX <= 0.5 || w <= 2*reach {
			if masked {
				masked = false
				viewport.Mask()
			}
			return
		}
		before := min(x/reach, 1)
		after := min((maxX-x)/reach, 1)
		if c.Direction() == ui.RightToLeft {
			before, after = after, before
		}
		if before <= 0 && after <= 0 {
			if masked {
				masked = false
				viewport.Mask()
			}
			return
		}
		masked = true
		ink, edge := mygostyle.RGB(0, 0, 0), reach/w
		viewport.Mask(ui.Mask{Image: ui.LinearGradient{Angle: 90, Stops: []ui.GradientStop{
			{Color: ink.Alpha(1 - before), At: 0}, {Color: ink, At: edge},
			{Color: ink, At: 1 - edge}, {Color: ink.Alpha(1 - after), At: 1},
		}}})
	})
}

// docTabScrollTo centers a tab in the strip, gliding unless it is the first
// layout or motion is reduced.
func docTabScrollTo(still, laidOut bool) ui.ScrollIntoViewOptions {
	o := ui.ScrollIntoViewOptions{Align: mygostyle.Center}
	if !still && laidOut {
		m := theme.Motion()
		o.Animation = &ui.Animation{Duration: m.Reveal, Ease: m.Ease}
	}
	return o
}

// docTabAllTabs builds the button of the menu that lists every tab and
// chooses one, and scrolls it into view.
func docTabAllTabs(open *ui.Signal[bool], tabsMemo *ui.Memo[[]DocumentTab], activeMemo *ui.Memo[string], o DocumentTabsOptions, onPick func(string)) {
	button := mygoui.Button(mygoui.ButtonOptions{
		Label: locale.M().AllTabs, Icon: lucide.ChevronDown(), IconOnly: true,
		Variant: mygoui.ButtonGhost, Size: theme.ButtonSmall,
		OnClick: func() { open.Set(!open.Get()) },
	}).Key("all-tabs").Role(ui.RoleMenuButton).Expanded(open)
	selectedSig := ui.NewSignalFunc([]string{activeMemo.Peek()}, slices.Equal[[]string])
	ui.Watch(activeMemo.Get, func(a, _ string) {
		selectedSig.Set([]string{a})
	})
	menuPopoverFunc(button, open, func() MenuOptions {
		tabs := tabsMemo.Peek()
		items := make([]MenuItemOptions, len(tabs))
		for i, tab := range tabs {
			items[i] = MenuItemOptions{Key: tab.Key, Label: tab.Title, Icon: tab.Icon}
		}
		return MenuOptions{
			Label: locale.M().AllTabs, Selection: MenuSelectSingle, Selected: selectedSig,
			Sections: []MenuSectionOptions{{Items: items}},
			OnSelect: onPick,
		}
	}, mygoui.Placement{Align: mygoui.AlignEnd}, true, nil, nil, nil)
}

// docTabInitial is what a pinned tab without an icon shows.
func docTabInitial(title string) string {
	for _, r := range title {
		return strings.ToUpper(string(r))
	}
	return ""
}

// docTabMenu is the secondary-click menu of one tab.
func docTabMenu(o DocumentTabsOptions, tabs []DocumentTab, idx int, onCloseKeys func([]string)) MenuOptions {
	tab := tabs[idx]
	ask := func(from, to int, skipThis bool) func() {
		return func() {
			var keys []string
			for i := from; i < to; i++ {
				if other := &tabs[i]; !other.Pinned && (!skipThis || i != idx) {
					keys = append(keys, other.Key)
				}
			}
			if len(keys) > 0 {
				onCloseKeys(keys)
			}
		}
	}
	m := locale.M()
	return MenuOptions{Sections: []MenuSectionOptions{{Items: []MenuItemOptions{
		{Key: "close", Label: m.Close, Accelerator: form.Hotkey{Mods: ui.Cmd, Key: ui.KeyW},
			OnSelect: func() { onCloseKeys([]string{tab.Key}) }},
		{Key: "others", Label: m.CloseOthers, Disabled: !docTabHasOthers(tabs, idx),
			OnSelect: ask(0, len(tabs), true)},
		{Key: "right", Label: m.CloseToRight, Disabled: !docTabHasOthers(tabs[idx+1:], -1),
			OnSelect: ask(idx+1, len(tabs), false)},
	}}}}
}

// docTabHasOthers reports whether an unpinned tab other than the one at skip
// is among tabs.
func docTabHasOthers(tabs []DocumentTab, skip int) bool {
	for i := range tabs {
		if i != skip && !tabs[i].Pinned {
			return true
		}
	}
	return false
}

// docTabClose builds the slot at a tab's end: the close button while the
// tab is active or hovered, and the dot of unsaved changes until the pointer
// is on it.
func docTabClose(tabStore *ui.Store[DocumentTab], closable bool, offered func() bool, hovered *ui.Signal[bool], ink func() mygostyle.Color, onClose func()) {
	c := ui.Current()
	side := theme.ScaleFor(c, theme.Space(5))
	slot := ui.Box().Style(
		mygostyle.Width(side), mygostyle.Height(side),
		mygostyle.Align(mygostyle.Center),
		mygostyle.Justify(mygostyle.Center),
		mygostyle.NoShrink(true),
	).OnHover(hovered.Set)

	if closable {
		slot.Role(ui.RoleButton).
			Label(tabStore.Select(func(t *DocumentTab) string { return fmt.Sprintf(locale.M().CloseNamed, t.Title) })).
			IgnoreInput(func() bool { return !offered() }).
			OnClick(onClose).
			Style(
				mygostyle.Radius(theme.RadiusScale().SM),
				mygostyle.Overflow(mygostyle.Clip),
				style.DynamicBackgroundAttr(func() (mygostyle.Color, mygostyle.Color, mygostyle.Color) {
					ac := theme.ColorsFor(c).Accent
					return mygostyle.Transparent, ac, ac
				}),
			)
	} else {
		slot.Role(ui.RoleNone)
	}

	dirtyFlag := tabStore.Select(func(t *DocumentTab) bool { return t.Dirty })
	m := theme.Motion()
	dirtyAnim := ui.NewAnimated(boolFloat(dirtyFlag.Peek()), ui.Animation{Duration: m.State, Ease: m.Ease, NonMotion: true})
	ui.Watch(dirtyFlag.Get, func(on, _ bool) {
		dirtyAnim.Set(boolFloat(on))
	})

	cross := ui.NewMemo(func() bool {
		return closable && offered() && (!dirtyFlag.Get() || hovered.Get())
	})

	slot.Children(func() {
		ui.Dynamic(func() {
			switch {
			case cross.Get():
				glyph := theme.ScaleFor(c, theme.IconSM)
				ui.Icon(lucide.X()).Style(mygostyle.Width(glyph), mygostyle.Height(glyph), mygostyle.NoShrink(true))
			default:
				ui.Show(func() bool { return dirtyAnim.Get() > 0 }, func() {
					dot := theme.ScaleFor(c, theme.Space(2))
					ui.Box().Style(
						mygostyle.Width(dot), mygostyle.Height(dot),
						mygostyle.Radius(dot/2),
						mygostyle.Background(func() mygostyle.Color { return ink().Alpha(dirtyAnim.Get()) }),
					)
				})
			}
		})
	})
}

func boolFloat(b bool) float32 {
	if b {
		return 1
	}
	return 0
}

// docTabClamp keeps the held tab between the first and the last tab of its
// group, lo and hi.
func docTabClamp(bounds []ui.Rect, held int, dx float32, lo, hi int) float32 {
	a, first, last := bounds[held], bounds[lo], bounds[hi]
	left := min(first.X, last.X) - a.X
	right := max(first.X+first.W, last.X+last.W) - a.X - a.W
	return min(max(dx, left), right)
}

// docTabOver returns the place whose tab center is nearest the held tab's.
func docTabOver(bounds []ui.Rect, held int, dx float32, lo, hi int) int {
	center := bounds[held].X + bounds[held].W/2 + dx
	best, far := held, float32(-1)
	for i := lo; i <= hi; i++ {
		b := bounds[i]
		d := b.X + b.W/2 - center
		if d < 0 {
			d = -d
		}
		if far < 0 || d < far {
			best, far = i, d
		}
	}
	return best
}

// docTabShiftOf is how far tab i moves toward the start for the held tab
// going to over: negative makes room after it.
func docTabShiftOf(bounds []ui.Rect, held, over, i int, gap float32) float32 {
	if held < 0 {
		return 0
	}
	room := bounds[held].W + gap
	switch {
	case held < i && i <= over:
		return -room
	case over <= i && i < held:
		return room
	}
	return 0
}
