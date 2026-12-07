package navigation

import (
	"slices"
	"strings"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NavigationPage is one level of a NavigationStack. Key is its stable
// identity, Title names it in the header and Build builds its content.
type NavigationPage struct {
	Key   string
	Title string
	Build func()
}

// NavigationStackOptions configures a drill-down container. Pages is the
// caller-owned stack and is never modified: its last page is the one shown,
// the caller appends to go deeper and OnPop asks it to drop the last page.
// PagesFunc supplies reactive stack updates when set.
// Without OnPop the stack offers no way back. Actions builds controls at the
// trailing end of the header, beside the page's title.
//
// KeepMounted keeps the covered pages mounted hidden, preserving their
// native scroll and editing state.
type NavigationStackOptions struct {
	Pages       []NavigationPage
	PagesFunc   func() []NavigationPage
	Label       string
	KeepMounted bool
	OnPop       func()
	Actions     func()
}

type navStackState struct {
	top     string
	depth   int
	dir     float32
	leaving *ui.Signal[string]
}

// navStackMotion is one page sliding over another.
func navStackMotion() ui.Animation {
	m := theme.Motion()
	return ui.Animation{Duration: m.Page, Ease: m.Ease}
}

func sameNavPageKeys(a, b []NavigationPage) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Key != b[i].Key || a[i].Title != b[i].Title {
			return false
		}
	}
	return true
}

// NavigationStack shows the last of Pages under a header with its title and
// a back button. A deeper page slides in over the one it covers and slides
// away again on the way back; under reduced motion pages change at once.
// The mouse's back button, Alt+Left (Alt+Right laid out right to
// left) and the back button call OnPop; Escape does not, as a page is not a
// modal and its editors keep it. When the page changes
// while the focus is inside the stack, the focus moves to the page shown.
//
// The page takes the height left under the header, so give the stack a
// height or let it grow where pages should scroll.
func NavigationStack(o NavigationStackOptions) ui.Element {
	c := ui.Current()
	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(0)).Role(ui.RoleGroup)
	if o.Label != "" {
		root.Label(o.Label)
	}
	pagesOf := func() []NavigationPage {
		if o.PagesFunc != nil {
			return o.PagesFunc()
		}
		return o.Pages
	}
	pagesMemo := ui.NewMemoFunc(pagesOf, sameNavPageKeys)
	initial := pagesOf()
	st := &navStackState{
		dir:     1,
		leaving: ui.NewSignal(""),
	}
	if len(initial) > 0 {
		st.top = initial[len(initial)-1].Key
		st.depth = len(initial)
	}
	if len(initial) == 0 && o.PagesFunc == nil {
		return root
	}

	var focusNext string
	ui.WatchFunc(pagesMemo.Get, func(next, prev []NavigationPage) {
		if len(next) == 0 {
			st.top, st.depth = "", 0
			st.leaving.Set("")
			return
		}
		top := next[len(next)-1]
		if top.Key != st.top {
			st.dir = -1
			st.leaving.Set("")
			if len(next) > st.depth {
				st.dir = 1
				st.leaving.Set(st.top)
			}
			if root.FocusWithin() {
				focusNext = top.Key
			} else {
				c.Announce(top.Title)
			}
		}
		st.top, st.depth = top.Key, len(next)
	}, sameNavPageKeys)

	awayOf := func() float32 {
		if c.Direction() == ui.RightToLeft {
			return 100
		}
		return -100
	}
	popIfAllowed := func() {
		if o.OnPop != nil && len(pagesMemo.Peek()) > 1 {
			o.OnPop()
		}
	}
	if o.OnPop != nil {
		ui.Shortcut(ui.Alt, ui.KeyLeft, func() {
			if c.Direction() != ui.RightToLeft {
				popIfAllowed()
			}
		})
		ui.Shortcut(ui.Alt, ui.KeyRight, func() {
			if c.Direction() == ui.RightToLeft {
				popIfAllowed()
			}
		})
		ui.Shortcut(0, ui.KeyBack, popIfAllowed)
	}

	root.Children(func() {
		navStackHeader(c, pagesMemo, popIfAllowed, o.Actions)
		stage := ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Overflow(s.Clip))
		byKey := make(map[string]NavigationPage)
		visibleKeys := ui.NewMemoFunc(func() []string {
			pages := pagesMemo.Get()
			if len(pages) == 0 {
				return nil
			}
			leaving := st.leaving.Get()
			topKey := pages[len(pages)-1].Key
			out := make([]string, 0, len(pages))
			byKey = make(map[string]NavigationPage, len(pages))
			for _, p := range pages {
				byKey[p.Key] = p
				if p.Key == topKey || o.KeepMounted || p.Key == leaving {
					out = append(out, p.Key)
				}
			}
			return out
		}, slices.Equal[[]string])

		stage.Children(func() {
			ui.For(visibleKeys, func(k string) string { return k }, func(k string) {
				page := byKey[k]
				isTop := func() bool {
					pages := pagesMemo.Get()
					return len(pages) > 0 && pages[len(pages)-1].Key == k
				}
				el := navStackPage(c, st, &page, isTop, awayOf)
				if focusNext == k && isTop() {
					focusNext = ""
					el.AutoFocus()
				}
			})
		})
	})
	return root
}

// navStackHeader builds the header: a back button when there is a parent to
// return to, which names it in its tooltip, the title, and the actions.
func navStackHeader(c *ui.Context, pagesMemo *ui.Memo[[]NavigationPage], pop, actions func()) {
	canPop := func() bool { return pop != nil && len(pagesMemo.Get()) > 1 }
	row := ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true), s.Align(s.Center), s.Gap(scale(theme.Space(1))), s.MinHeight(scale(theme.Space(10))))
	row.Children(func() {
		ui.Show(canPop, func() {
			ui.Dynamic(func() {
				icon := lucide.ChevronLeft()
				if c.Direction() == ui.RightToLeft {
					icon = lucide.ChevronRight()
				}
				pages := pagesMemo.Get()
				parent := ""
				if len(pages) > 1 {
					parent = pages[len(pages)-2].Title
				}
				mygoui.Button(mygoui.ButtonOptions{
					Label: locale.M().Back, Icon: icon, IconOnly: true,
					Variant: mygoui.ButtonGhost, Size: theme.ButtonSmall, OnClick: pop,
					Tooltip: strings.TrimSuffix(locale.M().Back+": "+parent, ": "),
				}).Style(s.AlignSelf(s.Center))
			})
		})
		titleText := func() string {
			pages := pagesMemo.Get()
			if len(pages) == 0 {
				return ""
			}
			return pages[len(pages)-1].Title
		}
		style.Text(ui.Text(titleText), theme.SM()).Style(
			s.FontWeight(theme.WeightSemibold),
			s.SingleLine(true),
			s.Grow(1),
			s.Basis(0),
			s.MinWidth(0),
		).Role(ui.RoleHeading)
		if actions != nil {
			ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Gap(scale(theme.Space(1)))).Children(actions)
		}
	})
}

// navStackPage builds one page at its place: the shown one in the flow, a
// covered one out of it at the inline start, hidden once it settled there.
func navStackPage(c *ui.Context, st *navStackState, page *NavigationPage, shown func() bool, awayOf func() float32) ui.Element {
	mot := navStackMotion()
	initShown := shown()
	away := awayOf()
	startX := float32(0)
	switch {
	case !initShown:
		startX = away
	case st.dir > 0 && st.leaving.Peek() != "" && c != nil:
		// Newly pushed page enters from the inline end.
		startX = -away * st.dir
	}
	slide := ui.NewAnimated(startX, mot)
	ui.Watch(shown, func(on, _ bool) {
		if on {
			if slide.Peek() != 0 {
				slide.Animate(0, mot)
			}
		} else {
			slide.Animate(awayOf(), mot)
		}
	})
	ui.Watch(slide.Settled, func(settled, _ bool) {
		if settled && !shown() && st.leaving.Peek() == page.Key {
			st.leaving.Set("")
		}
	})

	el := ui.Column().Key(page.Key).Style(
		s.Width(s.Fill), s.MinWidth(0), s.MinHeight(0),
		s.Dynamic(func() s.Attr {
			var attrs []s.Attr
			if x := slide.Get(); x != 0 {
				attrs = append(attrs, s.TranslatePercent(x, 0))
			}
			if shown() {
				attrs = append(attrs, s.Grow(1))
			} else {
				attrs = append(attrs,
					s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0),
				)
			}
			return s.Of(attrs...)
		}),
	).Role(ui.RoleGroup).Label(page.Title).
		IgnoreInput(func() bool { return !shown() }).
		AccessHidden(func() bool { return !shown() }).
		Hidden(func() bool { return !shown() && slide.Settled() })
	el.Children(page.Build)
	return el
}
