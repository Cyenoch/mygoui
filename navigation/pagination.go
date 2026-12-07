package navigation

import (
	"slices"
	"strconv"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui/internal/motion"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PaginationSize chooses the height of the page controls.
type PaginationSize uint8

const (
	PaginationMedium PaginationSize = iota
	PaginationSmall
	PaginationLarge
)

// PaginationOptions configures page navigation. Page is 1-based and
// caller-owned; nil keeps it internally. PagesFunc supplies reactive page count
// when set. Siblings sets the pages shown around the current one (default 0)
// and Boundaries the pages at each end (default 1). PreviousLabel and NextLabel
// override the locale's names. Summary builds the line beside the controls, as
// "1-10 of 120 results".
type PaginationOptions struct {
	Page          *ui.Signal[int]
	Pages         int
	PagesFunc     func() int
	Size          PaginationSize
	Siblings      int
	Boundaries    int
	Label         string
	PreviousLabel string
	NextLabel     string
	// Summary builds a muted line before the controls. With it, the row
	// splits between the summary and the controls on a wide pagination and
	// stacks them below 640 DIP, as upstream's sm breakpoint does.
	Summary  func()
	OnChange func(page int)
}

// Pagination builds previous and next controls around numbered pages with
// ellipses for gaps. Previous is disabled on the first page and Next on the
// last; one that disables holding the focus hands it to the current page.
// The current page is exposed as current and clicking it does nothing.
func Pagination(o PaginationOptions) ui.Element {
	c := ui.Current()
	pagesOf := func() int {
		p := o.Pages
		if o.PagesFunc != nil {
			p = o.PagesFunc()
		}
		return max(p, 1)
	}
	page := o.Page
	if page == nil {
		page = ui.NewSignal(1)
	}
	currentPage := ui.NewMemo(func() int {
		return max(1, min(page.Get(), pagesOf()))
	})
	ui.Watch(page.Get, func(p, _ int) {
		clamped := max(1, min(p, pagesOf()))
		if clamped != p {
			page.Set(clamped)
		}
	})

	size, font, navPad, radius := float32(32), theme.SM(), float32(10), theme.RadiusScale().MD
	switch o.Size {
	case PaginationSmall:
		size, font, navPad = 28, theme.XS(), 8
	case PaginationLarge:
		size, font, navPad = 36, theme.Base(), 12
	}
	size = scale(size)

	root := ui.Box().Style(
		s.Width(s.Fill),
		s.Gap(scale(theme.Space(4))),
		s.MinWidth(0),
	).Role(ui.RoleGroup)
	if o.Label != "" {
		root.Label(o.Label)
	}
	rootSize := root.Size()
	stacked := func() bool { return o.Summary != nil && rootSize.Get().Width > 0 && rootSize.Get().Width < 640 }
	root.Style(s.Dynamic(func() s.Attr {
		attrs := []s.Attr{}
		if o.Summary == nil {
			attrs = append(attrs, s.Justify(s.Center))
		}
		if stacked() {
			attrs = append(attrs, s.Direction(s.Vertical), s.Align(s.Start))
		} else {
			attrs = append(attrs, s.Direction(s.Horizontal), s.Align(s.Center))
		}
		return s.Of(attrs...)
	}))

	var currentEl ui.Element
	pendingFocus := 0
	pageEls := make(map[int]ui.Element)
	type pageSlotItem struct {
		key  int
		page int
	}
	slotsMemo := ui.NewMemoFunc(func() []pageSlotItem {
		slots := pageSlots(currentPage.Get(), pagesOf(), o.Siblings, o.Boundaries)
		out := make([]pageSlotItem, len(slots))
		ellipsisID := 0
		for i, n := range slots {
			if n == 0 {
				ellipsisID--
				out[i] = pageSlotItem{key: ellipsisID, page: 0}
			} else {
				out[i] = pageSlotItem{key: n, page: n}
			}
		}
		return out
	}, slices.Equal[[]pageSlotItem])
	ui.Watch(currentPage.Get, func(_, _ int) {
		if pendingFocus != 0 {
			if target, ok := pageEls[pendingFocus]; ok && target.Valid() {
				pendingFocus = 0
				target.Focus()
			}
		}
	})
	previous := o.PreviousLabel
	if previous == "" {
		previous = locale.M().Previous
	}
	nextLabel := o.NextLabel
	if nextLabel == "" {
		nextLabel = locale.M().Next
	}
	winSize := c.Size()
	narrow := func() bool { return winSize.Get().Width > 0 && winSize.Get().Width < 640 }

	choosePage := func(target int) {
		target = max(1, min(target, pagesOf()))
		if page.Peek() == target {
			return
		}
		page.Set(target)
		if o.OnChange != nil {
			o.OnChange(target)
		}
	}

	nav := func(label string, icon *ui.SVG, stepDelta int, trailing bool) {
		enabled := func() bool {
			p := currentPage.Get()
			if stepDelta < 0 {
				return p > 1
			}
			return p < pagesOf()
		}
		btn := ui.ButtonBase().Style(
			s.Height(size), s.MinWidth(size),
			s.Align(s.Center), s.Justify(s.Center),
			s.Gap(scale(theme.Space(1.5))), s.NoShrink(true), s.Radius(radius),
			s.TextColor(func() s.Color { return theme.ColorsFor(c).DefaultForeground }),
			s.Dynamic(func() s.Attr {
				pad := navPad
				if narrow() {
					pad = 0
				}
				return s.Padding(0, scale(pad), 0, scale(pad))
			}),
		).FocusRing(true).Label(label).Disabled(func() bool { return !enabled() })
		btn.Style(
			s.Radius(radius),
			s.Overflow(s.Clip),
			style.DynamicBackgroundAttr(func() (s.Color, s.Color, s.Color) {
				ac := theme.ColorsFor(c).Accent
				return s.Transparent, ac, ac
			}),
		)
		btn.OnClick(func() {
			if !enabled() {
				return
			}
			next := currentPage.Peek() + stepDelta
			willDisable := (stepDelta < 0 && next <= 1) || (stepDelta > 0 && next >= pagesOf())
			wasFocused := btn.Focused()
			choosePage(next)
			if willDisable && wasFocused {
				if target, ok := pageEls[next]; ok && target.Valid() {
					target.Focus()
				} else {
					pendingFocus = next
					if currentEl.Valid() {
						currentEl.Focus()
					}
				}
			}
		})
		btn.Children(func() {
			if icon != nil && !trailing {
				ui.Icon(icon).Style(s.Width(scale(theme.IconMD)), s.Height(scale(theme.IconMD)), s.NoShrink(true))
			}
			ui.Show(func() bool { return !narrow() }, func() {
				style.Text(ui.Text(label), font).Style(s.FontWeight(theme.WeightMedium))
			})
			if icon != nil && trailing {
				ui.Icon(icon).Style(s.Width(scale(theme.IconMD)), s.Height(scale(theme.IconMD)), s.NoShrink(true))
			}
		})
	}

	root.Children(func() {
		if o.Summary != nil {
			summary := ui.Row().Style(s.Align(s.Center), s.Gap(scale(theme.Space(2))), s.NoShrink(true))
			summary = style.Text(summary, font).Style(s.TextColor(func() s.Color { return theme.ColorsFor(c).Muted }))
			summary.Children(o.Summary)
		}
		content := ui.Row().Style(
			s.Align(s.Center), s.Gap(scale(theme.Space(1))), s.NoShrink(true),
			s.Dynamic(func() s.Attr {
				if o.Summary != nil && !stacked() {
					return s.MarginStart(s.AutoMargin)
				}
				return s.MarginStart(0)
			}),
		)
		content.Children(func() {
			nav(previous, lucide.ChevronLeft(), -1, false)
			ui.For(slotsMemo, func(it pageSlotItem) int { return it.key }, func(it pageSlotItem) {
				if it.page == 0 {
					ellipsis := ui.Box().Style(
						s.Width(scale(28)), s.Height(size),
						s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
						s.TextColor(func() s.Color { return theme.ColorsFor(c).Foreground }),
					).Role(ui.RoleText).Label(locale.M().MorePages)
					ellipsis.Children(func() {
						ui.Icon(lucide.MoreHorizontal()).Style(s.Width(scale(16)), s.Height(scale(16)))
					})
					return
				}
				number := it.page
				active := func() bool { return currentPage.Get() == number }
				btn := ui.ButtonBase().Key(number).Style(
					s.Width(size), s.Height(size),
					s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
					s.Radius(radius),
					s.TextColor(func() s.Color { return theme.ColorsFor(c).DefaultForeground }),
				).FocusRing(true).Label(strconv.Itoa(number))
				pageEls[number] = btn
				ui.OnCleanup(func() {
					if pageEls[number] == btn {
						delete(pageEls, number)
					}
				})
				ui.Effect(func() {
					if active() {
						btn.Current(ui.CurrentPage)
						currentEl = btn
					} else {
						btn.Current(ui.CurrentNone)
					}
				})
				if pendingFocus == number {
					pendingFocus = 0
					btn.AutoFocus()
				}
				shown := motion.Progress(active)
				pressed := ui.NewSignal(false)
				btn.OnPointer(func(ev ui.PointerEvent) {
					switch ev.Kind {
					case ui.PointerPress:
						if ev.Button == 0 {
							pressed.Set(true)
						}
					case ui.PointerRelease, ui.PointerCancel:
						pressed.Set(false)
					}
				})
				face := motion.Color(func() s.Color {
					t := theme.ColorsFor(c)
					if active() {
						if c.Theme().Dark {
							return t.Input.Alpha(0.32)
						}
						return t.Popover
					}
					return s.Transparent
				})
				hover := func() s.Color {
					t := theme.ColorsFor(c)
					if active() {
						if c.Theme().Dark {
							return t.Input.Alpha(0.64)
						}
						return t.Accent.Alpha(0.5)
					}
					return t.Accent
				}
				btn.Style(
					s.BorderWidth(hairline),
					s.BorderColor(func() s.Color {
						if sh := shown.Get(); sh > 0 {
							return theme.ColorsFor(c).Input.Alpha(sh)
						}
						return s.Transparent
					}),
					s.Shadow(func() []s.BoxShadow {
						if pressed.Get() {
							return nil
						}
						return fadedShadows(theme.FieldShadows(c.Theme().Dark), shown.Get())
					}),
					s.Radius(radius),
					s.Overflow(s.Clip),
					style.DynamicBackgroundAttr(func() (s.Color, s.Color, s.Color) {
						hv := hover()
						return face.Get(), hv, hv
					}),
				)
				btn.OnClick(func() { choosePage(number) })
				btn.Children(func() {
					style.Text(ui.Text(strconv.Itoa(number)), font).Style(s.FontWeight(theme.WeightMedium))
				})
			})
			nav(nextLabel, lucide.ChevronRight(), 1, true)
		})
	})
	return root
}

// pageSlots returns the pages to show in order, with 0 for an ellipsis. The
// three ranges ascend, so they are merged by skipping what an earlier range
// already held: no map and no sort per build.
func pageSlots(page, pages, siblings, boundaries int) []int {
	if pages <= 0 {
		return nil
	}
	if siblings < 0 {
		siblings = 0
	}
	if boundaries <= 0 {
		boundaries = 1
	}
	if page < 1 {
		page = 1
	}
	if page > pages {
		page = pages
	}
	out := make([]int, 0, 2*boundaries+2*siblings+3)
	add := func(n int) {
		if n < 1 || n > pages {
			return
		}
		if len(out) > 0 {
			last := out[len(out)-1]
			if n <= last {
				return
			}
			if n-last > 1 {
				out = append(out, 0)
			}
		}
		out = append(out, n)
	}
	for n := 1; n <= boundaries; n++ {
		add(n)
	}
	for n := page - siblings; n <= page+siblings; n++ {
		add(n)
	}
	for n := pages - boundaries + 1; n <= pages; n++ {
		add(n)
	}
	return out
}
