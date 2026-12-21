package uiarc

import (
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui/headless"
	"github.com/egoist/mygo/i18n"
	style "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CalendarElement wraps the rebuilt Calendar and preserves Browse/OnChoose/Style chaining.
type CalendarElement struct {
	ui.Element
	browse *ui.Signal[bool]
	choose *func(time.Time)
}

// Browse lets keys and month navigation move the cursor without committing the date until Enter, Space, or click.
func (c *CalendarElement) Browse() *CalendarElement {
	c.browse.Set(true)
	return c
}

// OnChoose runs fn when a day is explicitly chosen by click, Enter, or Space.
func (c *CalendarElement) OnChoose(fn func(time.Time)) *CalendarElement {
	*c.choose = fn
	return c
}

// Style applies additional style attributes to the calendar root.
func (c *CalendarElement) Style(attrs ...style.Attr) *CalendarElement {
	c.Element.Style(attrs...)
	return c
}

// RangeCalendarElement wraps the rebuilt RangeCalendar and preserves Months/OnChoose/Style chaining.
type RangeCalendarElement struct {
	ui.Element
	months *ui.Signal[int]
	choose *func(ui.DateRange)
}

// Months sets how many months are displayed side by side (1..3).
func (rc *RangeCalendarElement) Months(n int) *RangeCalendarElement {
	rc.months.Set(min(max(n, 1), maxCalendarMonths))
	return rc
}

// OnChoose runs fn when a range is completed by click, Enter, or Space.
func (rc *RangeCalendarElement) OnChoose(fn func(ui.DateRange)) *RangeCalendarElement {
	*rc.choose = fn
	return rc
}

// Style applies additional style attributes to the range calendar root.
func (rc *RangeCalendarElement) Style(attrs ...style.Attr) *RangeCalendarElement {
	rc.Element.Style(attrs...)
	return rc
}

const (
	maxCalendarMonths        = 3
	noCalendarDay      int64 = -1 << 62
	calendarCellW            = float32(38)
	calendarCellH            = float32(38)
	calendarDiscSize         = float32(36)
	calendarTodayDot         = float32(3.5)
	calendarGridW            = 7 * calendarCellW
	calendarMonthGap         = float32(20)
	calendarCardPad          = float32(16)
	calendarCardChrome       = 2*calendarCardPad + 2
)

var (
	calendarCardFace = style.Of(
		style.NoShrink(true), style.AlignSelf(style.Start),
		style.MaxWidth(style.Percent(100)),
		style.Padding(calendarCardPad), style.Gap(10), style.Radius(Radii.Panel), style.BorderWidth(1),
	)
	calendarBareFace = style.Of(
		style.NoShrink(true), style.AlignSelf(style.Start),
		style.MaxWidth(style.Percent(100)),
		style.Gap(10),
	)
	calendarHeadFace = style.Of(
		style.Direction(style.Horizontal), style.Align(style.Center), style.Justify(style.SpaceBetween),
		style.Width(style.Fill), style.MinWidth(0), style.MinHeight(34),
		style.Wrap(true), style.Gap(8),
	)
	calendarNavBtnFace = style.Of(
		buttonStyle, style.Size(30), style.MinHeight(30), style.Padding(0),
		style.Radius(Radii.Pill), style.BorderWidth(1), buttonPress,
	)
	calendarTodayBtnFace = style.Of(
		buttonStyle, style.Height(30), style.MinHeight(30), style.Padding(0, 10),
		style.Radius(Radii.Pill), style.BorderWidth(1), style.FontSize(TypeScale.XS), buttonPress,
	)
	calendarWeekRowFace = style.Of(
		style.Direction(style.Horizontal), style.Align(style.Center),
		style.Width(style.Fill), style.MinWidth(0), style.Gap(0),
	)
	calendarWeekdayFace = style.Of(
		style.Direction(style.Horizontal), style.Align(style.Center), style.Justify(style.Center),
		style.Grow(1), style.Basis(calendarCellW), style.Shrink(1),
		style.MinWidth(0), style.MaxWidth(calendarCellW), style.Height(24),
		style.FontSize(TypeScale.XS), style.FontWeight(TypeScale.LabelWeight),
	)
	colorPickerPanelFace = style.Of(
		style.NoShrink(true), style.AlignSelf(style.Start),
		style.Width(284), style.Padding(14), style.Gap(12),
		style.Radius(Radii.Panel), style.BorderWidth(1),
	)
	colorWellTriggerFace = style.Of(
		choiceRow, style.AlignSelf(style.Start),
		style.Height(ControlHeights.Medium), style.MinHeight(ControlHeights.Medium),
		style.Padding(6, 16, 6, 6), style.Gap(10),
		style.Radius(Radii.Pill), style.BorderWidth(1),
		style.Cursor(style.CursorPointer), pickerTriggerMotion,
	)
)

func calDayNumber(t time.Time) int64 {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC).Unix() / 86400
}

func calDayOf(n int64) time.Time {
	return time.Unix(n*86400, 0).UTC()
}

func calWithDay(orig, day time.Time) time.Time {
	return time.Date(day.Year(), day.Month(), day.Day(), orig.Hour(), orig.Minute(), orig.Second(), orig.Nanosecond(), orig.Location())
}

func calMonthOf(t time.Time) int64 {
	y, m, _ := t.Date()
	return int64(y)*12 + int64(m-1)
}

func calFirstOf(m int64) time.Time {
	y, mo := m/12, m%12
	if mo < 0 {
		y, mo = y-1, mo+12
	}
	return time.Date(int(y), time.Month(mo+1), 1, 0, 0, 0, 0, time.UTC)
}

func calMonthsAway(cur time.Time, delta int) time.Time {
	last := time.Date(cur.Year(), cur.Month()+time.Month(delta)+1, 0, 0, 0, 0, 0, time.UTC)
	return time.Date(last.Year(), last.Month(), min(cur.Day(), last.Day()),
		cur.Hour(), cur.Minute(), cur.Second(), cur.Nanosecond(), cur.Location())
}

func calLocale(window *ui.Context) (i18n.Region, string) {
	region := window.Region().Get()
	loc := region.Locale
	if loc == "" {
		loc = "en"
	}
	return region, loc
}

func calRangeDays(r ui.DateRange) (lo, hi int64, ok bool) {
	switch {
	case r.IsZero():
		return 0, 0, false
	case r.Start.IsZero():
		n := calDayNumber(r.End)
		return n, n, true
	case r.End.IsZero():
		n := calDayNumber(r.Start)
		return n, n, true
	default:
		lo, hi = calDayNumber(r.Start), calDayNumber(r.End)
		return min(lo, hi), max(lo, hi), true
	}
}

func calRangeEnd(old time.Time, n int64) time.Time {
	d := calDayOf(n)
	if old.IsZero() {
		return time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, time.Local)
	}
	return calWithDay(old, d)
}

func calNavButton(label string, tokens func() Tokens, onClick func(), content func()) {
	headless.Button(label).
		BaseStyle(calendarNavBtnFace).
		Style(style.Dynamic(func() style.Attr { return buttonFaceFor(Ghost, tokens()) })).
		OnClick(onClick).
		Children(content)
}

func calHeaderBar(title func() string, onPrev, onToday, onNext func(), tokens func() Tokens) {
	window := ui.Current()
	ui.Row().BaseStyle(calendarHeadFace).Children(func() {
		ui.Text(title).BaseStyle(
			style.FontSize(TypeScale.Base), style.FontWeight(TypeScale.HeadingWeight),
			style.FontFeatures("tnum"), style.MinWidth(0), style.NoWrap(true),
		).Style(style.TextColor(func() style.Color { return tokens().Foreground }))
		ui.Row().BaseStyle(choiceRow, style.Gap(2)).Children(func() {
			calNavButton("Previous month", tokens, onPrev, func() {
				ui.Icon(func() *ui.SVG {
					if window.Direction() == ui.RightToLeft {
						return lucide.ChevronRight()
					}
					return lucide.ChevronLeft()
				}).BaseStyle(style.Size(15)).AccessHidden(true)
			})
			if onToday != nil {
				headless.Button("Today").
					BaseStyle(calendarTodayBtnFace).
					Style(style.Dynamic(func() style.Attr { return buttonFaceFor(Ghost, tokens()) })).
					OnClick(onToday).
					Children(func() { ui.Text("Today").BaseStyle(style.NoWrap(true)) })
			}
			calNavButton("Next month", tokens, onNext, func() {
				ui.Icon(func() *ui.SVG {
					if window.Direction() == ui.RightToLeft {
						return lucide.ChevronLeft()
					}
					return lucide.ChevronRight()
				}).BaseStyle(style.Size(15)).AccessHidden(true)
			})
		})
	})
}

func bindCalendarKeys(grid ui.Element, cursor *ui.Signal[time.Time], move, choose func(time.Time), escape func() bool) {
	window := ui.Current()
	grid.OnKey(func(k ui.KeyEvent) bool {
		if k.Mods == ui.Shift && (k.Key == ui.KeyPageUp || k.Key == ui.KeyPageDown) {
			if k.Key == ui.KeyPageUp {
				move(calMonthsAway(cursor.Peek(), -12))
			} else {
				move(calMonthsAway(cursor.Peek(), 12))
			}
			return true
		}
		if k.Mods != 0 {
			return false
		}
		cur := cursor.Peek()
		rtl := window.Direction() == ui.RightToLeft
		key := k.Key
		if rtl {
			switch key {
			case ui.KeyLeft:
				key = ui.KeyRight
			case ui.KeyRight:
				key = ui.KeyLeft
			}
		}
		switch key {
		case ui.KeyLeft:
			move(cur.AddDate(0, 0, -1))
		case ui.KeyRight:
			move(cur.AddDate(0, 0, 1))
		case ui.KeyUp:
			move(cur.AddDate(0, 0, -7))
		case ui.KeyDown:
			move(cur.AddDate(0, 0, 7))
		case ui.KeyPageUp:
			move(calMonthsAway(cur, -1))
		case ui.KeyPageDown:
			move(calMonthsAway(cur, 1))
		case ui.KeyHome:
			move(time.Date(cur.Year(), cur.Month(), 1, cur.Hour(), cur.Minute(), cur.Second(), cur.Nanosecond(), cur.Location()))
		case ui.KeyEnd:
			move(time.Date(cur.Year(), cur.Month()+1, 0, cur.Hour(), cur.Minute(), cur.Second(), cur.Nanosecond(), cur.Location()))
		case ui.KeyEnter, ui.KeySpace:
			choose(cur)
		case ui.KeyEscape:
			return escape != nil && escape()
		default:
			return false
		}
		return true
	})
}

type calCellState struct {
	day         int64
	inMonth     bool
	isToday     bool
	isEndpoint  bool
	inRange     bool
	rangeLeft   bool
	rangeRight  bool
	atCursor    bool
	hideOutside bool
}

func renderMonthGrid(
	window *ui.Context,
	monthVal func() int64,
	today int64,
	showSubheading func() bool,
	tokens func() Tokens,
	cellState func(col int, day int64, curMonth int64) calCellState,
	onClick func(day int64),
	onHover func(day int64, in bool),
	gridAttrs ...style.Attr,
) {
	monthStart := ui.NewMemo(func() int64 {
		region, _ := calLocale(window)
		first := calFirstOf(monthVal())
		return calDayNumber(first) - int64((int(first.Weekday())-int(region.FirstWeekday)+7)%7)
	})
	ui.Column().BaseStyle(style.MinWidth(0), style.Gap(4)).Style(gridAttrs...).Children(func() {
		if showSubheading != nil {
			ui.Show(showSubheading, func() {
				ui.Text(func() string {
					_, loc := calLocale(window)
					return i18n.FormatDate(loc, calFirstOf(monthVal()), i18n.DateOptions{Skeleton: "yMMMM"})
				}).BaseStyle(style.FontSize(TypeScale.SM), style.FontWeight(TypeScale.LabelWeight), style.Padding(0, 0, 2, 0), style.AlignSelf(style.Center)).
					Style(style.TextColor(func() style.Color { return tokens().TextSecondary }))
			})
		}
		ui.Row().BaseStyle(calendarWeekRowFace).Children(func() {
			for i := range 7 {
				idx := i
				ui.Text(func() string {
					region, loc := calLocale(window)
					return i18n.Weekdays(loc, i18n.Short, true)[(int(region.FirstWeekday)+idx)%7]
				}).BaseStyle(calendarWeekdayFace).
					Style(style.TextColor(func() style.Color { return tokens().TextMuted })).
					Role(ui.RoleColumnHeader)
			}
		})
		ui.Column().BaseStyle(style.MinWidth(0), style.Gap(4)).Children(func() {
			for w := range 6 {
				ui.Row().BaseStyle(calendarWeekRowFace).Role(ui.RoleRow).Children(func() {
					for d := range 7 {
						col := d
						offset := int64(w*7 + d)
						dayFn := func() int64 { return monthStart.Get() + offset }
						stateFn := ui.NewMemo(func() calCellState { return cellState(col, dayFn(), monthVal()) }).Get
						slot := ui.Box().BaseStyle(
							style.Grow(1), style.Basis(calendarCellW), style.Shrink(1),
							style.MinWidth(0), style.MaxWidth(calendarCellW),
							style.Height(style.Auto), style.AspectRatio(1),
							style.Align(style.Center), style.Justify(style.Center), style.Padding(1),
						)
						slot.Children(func() {
							// Range band behind the circular disc, inset at endpoints so it stays flush inside the disc rim.
							ui.Show(func() bool { s := stateFn(); return s.inRange && (!s.hideOutside || s.inMonth) }, func() {
								ui.Box().BaseStyle(style.Position(style.Absolute), style.Top(1), style.Bottom(1)).
									Style(style.Dynamic(func() style.Attr {
										s := stateFn()
										t := tokens()
										var rL, rR float32
										var inL, inR float32
										endInset := (calendarCellW-calendarDiscSize)/2 + 1
										if s.rangeLeft {
											rL = Radii.Pill
											if s.isEndpoint {
												inL = endInset
											}
										}
										if s.rangeRight {
											rR = Radii.Pill
											if s.isEndpoint {
												inR = endInset
											}
										}
										if window.Direction() == ui.RightToLeft {
											rL, rR = rR, rL
											inL, inR = inR, inL
										}
										return style.Of(style.Background(t.AccentSubtle), style.Left(inL), style.Right(inR), style.Radius(rL, rR, rR, rL))
									})).PassThrough(true).AccessHidden(true)
							})

							btn := headless.Button(func() string {
								_, loc := calLocale(window)
								return i18n.FormatDate(loc, calDayOf(dayFn()), i18n.DateOptions{Skeleton: "yMMMMd"})
							}).Role(ui.RoleButton).
								BaseStyle(
									style.Direction(style.Horizontal), style.Align(style.Center), style.Justify(style.Center),
									style.Width(style.Fill), style.MaxWidth(calendarDiscSize),
									style.Height(style.Auto), style.AspectRatio(1),
									style.Radius(Radii.Pill), style.BorderWidth(1),
									style.FontSize(TypeScale.SM), style.FontFeatures("tnum"),
									style.Cursor(style.CursorPointer), style.Pressed(style.Scale(.93)),
									choiceMotion,
								).
								Hidden(func() bool { s := stateFn(); return s.hideOutside && !s.inMonth }).
								Checked(func() bool { return stateFn().isEndpoint }).
								Style(style.Dynamic(func() style.Attr {
									s := stateFn()
									t := tokens()
									if s.isEndpoint {
										return style.Of(
											style.Background(t.Control.On), style.BorderColor(t.Control.On),
											style.TextColor(t.Control.Glyph), style.FontWeight(TypeScale.LabelWeight),
											style.Hover(style.Background(t.Control.On.Mix(t.Control.Glyph, .10))),
										)
									}
									ink := t.Foreground
									if !s.inMonth {
										ink = t.TextMuted
									}
									bg := style.Transparent
									border := style.Transparent
									if s.atCursor {
										bg = t.SurfaceMuted
										border = t.BorderStrong
									}
									weight := TypeScale.BodyWeight
									if s.isToday {
										weight = TypeScale.LabelWeight
									}
									return style.Of(
										style.Background(bg), style.BorderColor(border),
										style.TextColor(ink), style.FontWeight(weight),
										style.Hover(style.Background(t.SurfaceMuted), style.TextColor(t.Foreground)),
									)
								})).
								OnClick(func() { onClick(dayFn()) }).
								OnHover(func(in bool) {
									if onHover != nil {
										onHover(dayFn(), in)
									}
								})
							btn.Draw(func(p *ui.Painter, r ui.Rect) {
								s := ui.Untrack(stateFn)
								if !s.isToday || (s.hideOutside && !s.inMonth) {
									return
								}
								t := TokensOf(p.Theme())
								c := t.Control.On
								if s.isEndpoint {
									c = t.Control.Glyph
								}
								p.Fill(ui.Rect{
									X: r.X + (r.W-calendarTodayDot)/2,
									Y: r.Y + r.H - calendarTodayDot - 2,
									W: calendarTodayDot,
									H: calendarTodayDot,
								}, c, calendarTodayDot/2)
							})
							ui.Effect(func() {
								stateFn()
								tokens()
								btn.Repaint()
							})
							btn.Children(func() {
								ui.Text(func() string { return strconv.Itoa(calDayOf(dayFn()).Day()) }).BaseStyle(style.NoWrap(true))
							})
						})
					}
				})
			}
		})
	})
}

func buildCalendarCore(date *ui.Signal[time.Time], label string, framed, showHeaderToday bool, attrs ...style.Attr) *CalendarElement {
	tokens := CurrentTokens()
	window := ui.Current()
	initial := date.Peek()
	if initial.IsZero() {
		initial = window.Now()
	}
	cursor := ui.NewSignal(initial)
	shownMonth := ui.NewSignal(calMonthOf(initial))
	cal := &CalendarElement{}
	cal.browse = ui.NewSignal(false).OwnedWrite()
	browse := cal.browse
	var onChoose func(time.Time)

	ui.Watch(date.Get, func(next, _ time.Time) {
		if next.IsZero() {
			return
		}
		cursor.Set(next)
		shownMonth.Set(calMonthOf(next))
	})

	setDate := func(next time.Time) {
		if date.Peek().IsZero() {
			date.Set(next)
			return
		}
		date.Set(calWithDay(date.Peek(), next))
	}

	move := func(next time.Time) {
		cursor.Set(next)
		shownMonth.Set(calMonthOf(next))
		if !browse.Peek() {
			setDate(next)
		}
	}

	choose := func(d time.Time) {
		next := d
		if !date.Peek().IsZero() {
			next = calWithDay(date.Peek(), d)
		}
		date.Set(next)
		cursor.Set(next)
		shownMonth.Set(calMonthOf(next))
		if onChoose != nil {
			onChoose(next)
		}
	}

	today := calDayNumber(window.Now())
	chosenDay := ui.NewMemo(func() int64 {
		d := date.Get()
		if d.IsZero() {
			return noCalendarDay
		}
		return calDayNumber(d)
	})
	cursorDay := ui.NewMemo(func() int64 { return calDayNumber(cursor.Get()) })

	title := func() string {
		_, loc := calLocale(window)
		return i18n.FormatDate(loc, calFirstOf(shownMonth.Get()), i18n.DateOptions{Skeleton: "yMMMM"})
	}

	preferredW := calendarGridW
	if framed {
		preferredW += calendarCardChrome
	}
	grid := ui.Column().Focusable().Role(ui.RoleTable)
	if framed {
		grid.BaseStyle(calendarCardFace, style.Width(preferredW)).Style(style.Dynamic(func() style.Attr {
			t := tokens()
			return style.Of(style.Background(t.Surface), style.BorderColor(t.Border), style.TextColor(t.Foreground), t.Shadows.RestingAttr())
		}))
	} else {
		grid.BaseStyle(calendarBareFace, style.Width(preferredW))
	}
	if label != "" {
		grid.Label(label)
	} else {
		grid.Label(title)
	}
	grid.Style(attrs...)

	bindCalendarKeys(grid, cursor, move, choose, nil)

	grid.Children(func() {
		var onHeaderToday func()
		if showHeaderToday {
			onHeaderToday = func() {
				now := window.Now()
				if browse.Peek() {
					move(now)
				} else {
					choose(now)
				}
			}
		}
		calHeaderBar(
			title,
			func() { move(calMonthsAway(cursor.Peek(), -1)) },
			onHeaderToday,
			func() { move(calMonthsAway(cursor.Peek(), 1)) },
			tokens,
		)
		renderMonthGrid(
			window, shownMonth.Get, today, nil, tokens,
			func(col int, day, curMonth int64) calCellState {
				return calCellState{
					day:        day,
					inMonth:    calMonthOf(calDayOf(day)) == curMonth,
					isToday:    day == today,
					isEndpoint: day == chosenDay.Get(),
					atCursor:   browse.Get() && day == cursorDay.Get(),
				}
			},
			func(day int64) { choose(calDayOf(day)) },
			nil,
			style.Width(style.Fill),
		)
	})

	cal.Element = grid
	cal.choose = &onChoose
	return cal
}

// Calendar renders a uiarc circular-cell single-date calendar with left month title and aligned [< Today >] controls.
func Calendar(date *ui.Signal[time.Time], label string, attrs ...style.Attr) *CalendarElement {
	return buildCalendarCore(date, label, true, true, attrs...)
}

func buildRangeCalendarCore(period *ui.Signal[ui.DateRange], label string, initialMonths int, framed bool, onDismiss func(), attrs ...style.Attr) *RangeCalendarElement {
	tokens := CurrentTokens()
	window := ui.Current()
	rc := &RangeCalendarElement{}
	rc.months = ui.NewSignal(min(max(initialMonths, 1), maxCalendarMonths)).OwnedWrite()
	monthsSig := rc.months

	at := period.Peek().Start
	if at.IsZero() {
		at = period.Peek().End
	}
	if at.IsZero() {
		at = window.Now()
	}
	cursor := ui.NewSignal(at)
	firstMonth := ui.NewSignal(calMonthOf(at))
	anchor := ui.NewSignal(noCalendarDay)
	var onChoose func(ui.DateRange)
	var own ui.DateRange
	owned := false

	ui.Watch(period.Get, func(next, _ ui.DateRange) {
		if owned && next == own {
			owned = false
			return
		}
		owned = false
		anchor.Set(noCalendarDay)
		if lo, _, ok := calRangeDays(next); ok {
			d := calDayOf(lo)
			cursor.Set(d)
			firstMonth.Set(calMonthOf(d))
		}
	})

	cursorDay := ui.NewMemo(func() int64 { return calDayNumber(cursor.Get()) })
	span := ui.NewMemo(func() [2]int64 {
		if a := anchor.Get(); a != noCalendarDay {
			n := cursorDay.Get()
			return [2]int64{min(a, n), max(a, n)}
		}
		if lo, hi, ok := calRangeDays(period.Get()); ok {
			return [2]int64{lo, hi}
		}
		return [2]int64{noCalendarDay, noCalendarDay}
	})

	moveCursor := func(next time.Time) {
		cursor.Set(next)
		m := calMonthOf(next)
		n := int64(monthsSig.Peek())
		f := firstMonth.Peek()
		if m < f {
			firstMonth.Set(m - n + 1)
		} else if m >= f+n {
			firstMonth.Set(m)
		}
	}

	pageBy := func(delta int) {
		n := monthsSig.Peek()
		firstMonth.Set(firstMonth.Peek() + int64(delta*n))
		cursor.Set(calMonthsAway(cursor.Peek(), delta*n))
	}

	pick := func(n int64) {
		a := anchor.Peek()
		if a == noCalendarDay {
			anchor.Set(n)
			return
		}
		old := period.Peek()
		next := ui.DateRange{Start: calRangeEnd(old.Start, min(a, n)), End: calRangeEnd(old.End, max(a, n))}
		own, owned = next, true
		anchor.Set(noCalendarDay)
		period.Set(next)
		if onChoose != nil {
			onChoose(next)
		}
	}

	escape := func() bool {
		if anchor.Peek() == noCalendarDay {
			if onDismiss != nil {
				onDismiss()
				return true
			}
			return false
		}
		anchor.Set(noCalendarDay)
		return true
	}

	title := func() string {
		_, loc := calLocale(window)
		n := monthsSig.Get()
		f := firstMonth.Get()
		if n == 1 {
			return i18n.FormatDate(loc, calFirstOf(f), i18n.DateOptions{Skeleton: "yMMMM"})
		}
		return i18n.FormatDateRange(loc, calFirstOf(f), calFirstOf(f+int64(n-1)), i18n.DateOptions{Skeleton: "yMMMM"})
	}

	today := calDayNumber(window.Now())
	preferredW := func() float32 {
		n := float32(monthsSig.Get())
		w := n*calendarGridW + (n-1)*calendarMonthGap
		if framed {
			w += calendarCardChrome
		}
		return w
	}
	grid := ui.Column().Focusable().Role(ui.RoleGroup)
	if framed {
		grid.BaseStyle(calendarCardFace).Style(style.Dynamic(func() style.Attr {
			t := tokens()
			return style.Of(style.Background(t.Surface), style.BorderColor(t.Border), style.TextColor(t.Foreground), t.Shadows.RestingAttr())
		}))
	} else {
		grid.BaseStyle(calendarBareFace)
	}
	grid.Style(style.Width(preferredW))
	if label != "" {
		grid.Label(label)
	} else {
		grid.Label(title)
	}
	grid.Style(attrs...)

	bindCalendarKeys(grid, cursor, moveCursor, func(d time.Time) { pick(calDayNumber(d)) }, escape)

	grid.Children(func() {
		calHeaderBar(
			title,
			func() { pageBy(-1) },
			func() { moveCursor(window.Now()) },
			func() { pageBy(1) },
			tokens,
		)
		ui.Row().BaseStyle(style.Direction(style.Horizontal), style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Gap(calendarMonthGap)).Children(func() {
			for m := range maxCalendarMonths {
				idx := m
				ui.Show(func() bool { return monthsSig.Get() > idx }, func() {
					monthFn := func() int64 { return firstMonth.Get() + int64(idx) }
					renderMonthGrid(
						window, monthFn, today, func() bool { return monthsSig.Get() > 1 }, tokens,
						func(col int, day, curMonth int64) calCellState {
							s := span.Get()
							inRange := s[0] != noCalendarDay && day >= s[0] && day <= s[1]
							d := calDayOf(day)
							inMonth := calMonthOf(d) == curMonth
							rangeLeft := inRange && (day == s[0] || col == 0 || d.Day() == 1)
							rangeRight := inRange && (day == s[1] || col == 6 || calDayOf(day+1).Day() == 1)
							return calCellState{
								day:         day,
								inMonth:     inMonth,
								isToday:     day == today,
								isEndpoint:  s[0] != noCalendarDay && (day == s[0] || day == s[1]),
								inRange:     inRange && s[0] != s[1],
								rangeLeft:   rangeLeft,
								rangeRight:  rangeRight,
								atCursor:    day == cursorDay.Get(),
								hideOutside: true,
							}
						},
						func(day int64) {
							cursor.Set(calDayOf(day))
							pick(day)
						},
						func(day int64, in bool) {
							if in && anchor.Peek() != noCalendarDay {
								cursor.Set(calDayOf(day))
							}
						},
						style.Grow(1), style.Basis(calendarGridW), style.Shrink(1), style.MinWidth(0), style.MaxWidth(calendarGridW),
					)
				})
			}
		})
	})

	rc.Element = grid
	rc.choose = &onChoose
	return rc
}

// RangeCalendar renders a uiarc multi-month range calendar with circular endpoints and pill range bands.
func RangeCalendar(period *ui.Signal[ui.DateRange], label string, attrs ...style.Attr) *RangeCalendarElement {
	return buildRangeCalendarCore(period, label, 1, true, nil, attrs...)
}

func datePopupFooter(tokens func() Tokens, leftSlot func(), canClear func() bool, onClear, onToday func()) {
	ui.Row().BaseStyle(
		choiceRow, style.Justify(style.SpaceBetween), style.Gap(8),
		style.BorderWidth(1, 0, 0, 0), style.Padding(10, 2, 0, 2), style.MarginTop(4),
	).Style(style.BorderColor(func() style.Color { return tokens().BorderSubtle })).Children(func() {
		if leftSlot != nil {
			leftSlot()
		} else {
			ui.Spacer()
		}
		ui.Row().BaseStyle(choiceRow, style.Gap(4)).Children(func() {
			if onClear != nil {
				Button("Clear", ButtonOptions{Variant: Ghost, Size: Small}).
					Style(style.MinHeight(28), style.Padding(0, 10), style.FontSize(TypeScale.XS)).
					Disabled(func() bool { return !canClear() }).
					OnClick(onClear)
			}
			if onToday != nil {
				Button("Today", ButtonOptions{Variant: Ghost, Size: Small}).
					Style(style.MinHeight(28), style.Padding(0, 10), style.FontSize(TypeScale.XS)).
					OnClick(onToday)
			}
		})
	})
}

func buildDateTrigger(label string, summary *ui.Memo[string], isEmpty func() bool, open *ui.Signal[bool], tokens func() Tokens, attrs ...style.Attr) ui.Element {
	fieldInvalid := peekFieldInvalid()
	trigger := headless.Button(label).Role(ui.RolePopUpButton).
		BaseStyle(selectTriggerFace, style.Gap(9)).
		Style(style.Dynamic(func() style.Attr {
			return selectTriggerColors(tokens(), open.Get(), fieldInvalid != nil && fieldInvalid())
		})).
		Value(summary)
	trigger.Style(attrs...)
	trigger.Children(func() {
		ui.Icon(lucide.Calendar()).BaseStyle(style.Size(15), style.NoShrink(true)).
			Style(style.TextColor(func() style.Color {
				t := tokens()
				if open.Get() {
					return t.Foreground
				}
				return t.TextMuted
			})).AccessHidden(true)
		ui.Text(summary).BaseStyle(style.SingleLine(true), style.Grow(1), style.MinWidth(0), style.FontFeatures("tnum")).
			Style(style.TextColor(func() style.Color {
				t := tokens()
				if isEmpty != nil && isEmpty() {
					return t.TextMuted
				}
				return t.Foreground
			}))
		rotatingChevron(open.Get, tokens)
	})
	trigger.OnClick(func() { open.Set(!open.Peek()) })
	trigger.OnKey(func(k ui.KeyEvent) bool {
		if k.Mods == 0 && (k.Key == ui.KeyDown || k.Key == ui.KeyEnter || k.Key == ui.KeySpace) {
			open.Set(true)
			return true
		}
		return false
	})
	return trigger
}

// DatePicker renders a popover date trigger opening a SurfaceRaised spring calendar popover with footer.
func DatePicker(date *ui.Signal[time.Time], label string, attrs ...style.Attr) ui.Element {
	tokens := CurrentTokens()
	window := ui.Current()
	open := ui.NewSignal(false)
	summary := ui.NewMemo(func() string {
		d := date.Get()
		if d.IsZero() {
			return "Pick a date"
		}
		_, loc := calLocale(window)
		return i18n.FormatDate(loc, d, i18n.DateOptions{Skeleton: "yMd"})
	})
	trigger := buildDateTrigger(label, summary, func() bool { return date.Get().IsZero() }, open, tokens, attrs...)

	headless.Popover(open, headless.PopoverOptions{Placement: ui.Placement{Offset: 6}}).Attach(trigger, func(panel ui.Element) {
		panel.BaseStyle(popoverPanelFace, style.Padding(16), style.Gap(8)).
			Style(style.Dynamic(func() style.Attr { return pickerPanelColors(tokens()) }))
		cal := buildCalendarCore(date, "", false, false).Browse().OnChoose(func(time.Time) {
			open.Set(false)
			trigger.Focus()
		})
		cal.Focus()
		datePopupFooter(tokens, nil,
			func() bool { return !date.Get().IsZero() },
			func() {
				date.Set(time.Time{})
				open.Set(false)
				trigger.Focus()
			},
			func() {
				now := window.Now()
				if !date.Peek().IsZero() {
					now = calWithDay(date.Peek(), now)
				}
				date.Set(now)
				open.Set(false)
				trigger.Focus()
			},
		)
	})
	return trigger
}

// DateRangePicker renders a date-range trigger opening a SurfaceRaised two-month range calendar with quick presets.
func DateRangePicker(period *ui.Signal[ui.DateRange], label string, attrs ...style.Attr) ui.Element {
	tokens := CurrentTokens()
	window := ui.Current()
	open := ui.NewSignal(false)
	summary := ui.NewMemo(func() string {
		lo, hi, ok := calRangeDays(period.Get())
		if !ok {
			return "Choose dates"
		}
		_, loc := calLocale(window)
		return i18n.FormatDateRange(loc, calDayOf(lo), calDayOf(hi), i18n.DateOptions{Skeleton: "yMd"})
	})
	trigger := buildDateTrigger(label, summary, func() bool { return period.Get().IsZero() }, open, tokens, attrs...)

	headless.Popover(open, headless.PopoverOptions{Placement: ui.Placement{Offset: 6}}).Attach(trigger, func(panel ui.Element) {
		panel.BaseStyle(popoverPanelFace, style.Padding(16), style.Gap(10)).
			Style(style.Dynamic(func() style.Attr { return pickerPanelColors(tokens()) }))
		ui.Row().BaseStyle(style.Direction(style.Horizontal), style.Gap(14), style.Align(style.Start)).Children(func() {
			// Quick range presets rail.
			ui.Column().BaseStyle(style.Gap(2), style.Padding(0, 12, 0, 0), style.BorderWidth(0, 1, 0, 0), style.NoShrink(true)).
				Style(style.BorderColor(func() style.Color { return tokens().BorderSubtle })).
				Children(func() {
					now := window.Now()
					y, m, d := now.Date()
					todayMid := time.Date(y, m, d, 0, 0, 0, 0, time.Local)
					presets := []struct {
						name string
						rng  ui.DateRange
					}{
						{"Last 7 days", ui.DateRange{Start: todayMid.AddDate(0, 0, -6), End: todayMid}},
						{"Last 30 days", ui.DateRange{Start: todayMid.AddDate(0, 0, -29), End: todayMid}},
						{"This month", ui.DateRange{Start: time.Date(y, m, 1, 0, 0, 0, 0, time.Local), End: todayMid}},
					}
					for _, p := range presets {
						preset := p
						headless.Button(preset.name).
							BaseStyle(
								choiceRow, style.Height(32), style.Padding(0, 10), style.Radius(10),
								style.FontSize(TypeScale.XS), style.FontWeight(TypeScale.BodyWeight),
								style.Cursor(style.CursorPointer), inputMotion,
							).
							Style(style.Dynamic(func() style.Attr { return buttonFaceFor(Ghost, tokens()) })).
							OnClick(func() {
								period.Set(preset.rng)
								open.Set(false)
								trigger.Focus()
							}).
							Children(func() { ui.Text(preset.name).BaseStyle(style.NoWrap(true)) })
					}
				})

			rc := buildRangeCalendarCore(period, "", 2, false, func() {
				open.Set(false)
				trigger.Focus()
			}).OnChoose(func(ui.DateRange) {
				open.Set(false)
				trigger.Focus()
			})
			rc.Focus()
		})
		datePopupFooter(tokens,
			func() {
				ui.Text(func() string {
					lo, hi, ok := calRangeDays(period.Get())
					if !ok {
						return "Select start and end"
					}
					days := hi - lo + 1
					if days == 1 {
						return "1 day"
					}
					return fmt.Sprintf("%d days", days)
				}).BaseStyle(style.FontSize(TypeScale.XS), style.FontFeatures("tnum")).
					Style(style.TextColor(func() style.Color { return tokens().TextMuted }))
			},
			func() bool { return !period.Get().IsZero() },
			func() {
				period.Set(ui.DateRange{})
				open.Set(false)
				trigger.Focus()
			},
			nil,
		)
	})
	return trigger
}

// TimePicker styles MyGo's localized time segments with neutral Foreground focus instead of purple.
func TimePicker(clock *ui.Signal[time.Time], label string, attrs ...style.Attr) ui.Element {
	tokens := CurrentTokens()
	fieldInvalid := peekFieldInvalid()
	timeTheme := ui.NewMemo(func() *ui.Theme {
		t := tokens()
		th := t.Theme()
		th.Accent = t.Foreground
		th.AccentText = t.Background
		th.Border = t.BorderStrong
		return th
	})
	var inner ui.Element
	wrapper := ui.Themed(timeTheme.Get).BaseStyle(style.Background(style.Transparent), style.Padding(0), style.AlignSelf(style.Start)).Children(func() {
		inner = ui.TimeInput(clock).BaseStyle(
			choiceRow, style.AlignSelf(style.Start),
			style.MinHeight(ControlHeights.Medium), style.Padding(0, 12),
			style.Radius(Radii.Control), style.BorderWidth(1),
			style.FontSize(TypeScale.SM), style.FontFeatures("tnum"),
			inputMotion,
		).Style(style.Dynamic(func() style.Attr {
			t := tokens()
			invalid := fieldInvalid != nil && fieldInvalid()
			return inputBorderedStyle(t, t.BorderStrong, true, invalid)
		}))
		namedControl(inner, label, attrs)
	})
	return wrapper
}

// Color picker helpers (HSVA, HEX formatting, swatches).
type colorHSVA struct{ h, s, v, a float64 }

func toColorHSVA(c style.Color) colorHSVA {
	r, g, b := float64(c.R)/255, float64(c.G)/255, float64(c.B)/255
	hi, lo := math.Max(r, math.Max(g, b)), math.Min(r, math.Min(g, b))
	d := hi - lo
	var h float64
	switch {
	case d == 0:
	case hi == r:
		h = 60 * math.Mod((g-b)/d, 6)
	case hi == g:
		h = 60 * ((b-r)/d + 2)
	default:
		h = 60 * ((r-g)/d + 4)
	}
	if h < 0 {
		h += 360
	}
	sat := 0.0
	if hi > 0 {
		sat = d / hi
	}
	return colorHSVA{h, sat, hi, float64(c.A) / 255}
}

func (x colorHSVA) clamp() colorHSVA {
	x.s = max(0, min(1, x.s))
	x.v = max(0, min(1, x.v))
	x.a = max(0, min(1, x.a))
	return x
}

func (x colorHSVA) color() style.Color {
	c := x.v * x.s
	h := math.Mod(x.h, 360) / 60
	y := c * (1 - math.Abs(math.Mod(h, 2)-1))
	var r, g, b float64
	switch {
	case h < 1:
		r, g = c, y
	case h < 2:
		r, g = y, c
	case h < 3:
		g, b = c, y
	case h < 4:
		g, b = y, c
	case h < 5:
		r, b = y, c
	default:
		r, b = c, y
	}
	m := x.v - c
	byte8 := func(v float64) uint8 { return uint8(math.Round(max(0, min(1, v)) * 255)) }
	return style.RGBA(byte8(r+m), byte8(g+m), byte8(b+m), float32(x.a))
}

func formatColorHex(c style.Color) string {
	if c.A == 255 {
		return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
	}
	return fmt.Sprintf("#%02x%02x%02x%02x", c.R, c.G, c.B, c.A)
}

func paintCheckerboard(p *ui.Painter, r ui.Rect, cell float32, dark bool) {
	a, b := style.RGB(255, 255, 255), style.RGB(216, 216, 220)
	if dark {
		a, b = style.Oklch(.30, 0, 0), style.Oklch(.42, 0, 0)
	}
	p.Fill(r, a, 0)
	for y, row := r.Y, 0; y < r.Y+r.H; y, row = y+cell, row+1 {
		for x, col := r.X, 0; x < r.X+r.W; x, col = x+cell, col+1 {
			if (row+col)%2 == 0 {
				p.Fill(ui.Rect{X: x, Y: y, W: min(cell, r.X+r.W-x), H: min(cell, r.Y+r.H-y)}, b, 0)
			}
		}
	}
}

func paintCircularThumb(p *ui.Painter, cx, cy, diam float32, fill style.Color) {
	k := ui.Rect{X: cx - diam/2, Y: cy - diam/2, W: diam, H: diam}
	p.Shadow(k, diam/2, 0, 2, 6, 0, style.RGB(0, 0, 0).Alpha(.28))
	p.Fill(k, fill, diam/2)
	p.Border(k, style.RGB(255, 255, 255), 2.5, diam/2)
	p.Border(ui.Rect{X: k.X - 0.5, Y: k.Y - 0.5, W: k.W + 1, H: k.H + 1}, style.RGB(0, 0, 0).Alpha(.14), 1, (diam+1)/2)
}

var colorSwatches = [...]struct {
	name  string
	color string
}{
	{"Red", "#ef4444"}, {"Orange", "#f97316"}, {"Amber", "#eab308"}, {"Green", "#22c55e"},
	{"Teal", "#14b8a6"}, {"Blue", "#3b82f6"}, {"Indigo", "#6366f1"}, {"Violet", "#7747ff"},
	{"Rose", "#ec4899"}, {"Brown", "#92400e"}, {"Slate", "#71717a"}, {"Black", "#18181b"},
}

func swatchRimColor(t Tokens) style.Color {
	return t.Foreground.Alpha(.15)
}

func renderColorChip(color *ui.Signal[style.Color], size float32, tokens func() Tokens) ui.Element {
	chip := ui.Box().BaseStyle(style.Size(size), style.Radius(Radii.Pill), style.Overflow(style.Clip), style.NoShrink(true)).
		Draw(func(p *ui.Painter, r ui.Rect) {
			t := TokensOf(p.Theme())
			p.Clip(r, r.H/2, func() {
				paintCheckerboard(p, r, 5, t.Dark)
				p.Fill(r, color.Peek(), 0)
			})
			p.Border(r, swatchRimColor(t), 1, r.H/2)
		})
	ui.Effect(func() {
		color.Get()
		tokens()
		chip.Repaint()
	})
	return chip
}

func renderChannelSlider(name string, maxVal float64, get func() float64, set func(float64), track func(*ui.Painter, ui.Rect, Tokens), tokens func() Tokens) {
	const thumbDiam float32 = 20
	var width float32
	el := ui.Box().Focusable().Role(ui.RoleSlider).Label(name).Step(maxVal/100).
		BaseStyle(style.Height(20), style.MinWidth(80), style.NoShrink(true), style.Cursor(style.CursorPointer))
	el.Range(0, maxVal, get)
	el.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind == ui.PointerCancel || ev.Button != 0 {
			return
		}
		usable := max(width-thumbDiam, 1)
		set(maxVal * float64(max(0, min((ev.X-thumbDiam/2)/usable, 1))))
	})
	el.OnKey(func(k ui.KeyEvent) bool {
		if k.Mods != 0 {
			return false
		}
		v := get()
		switch k.Key {
		case ui.KeyRight, ui.KeyUp:
			v = min(maxVal, v+maxVal/100)
		case ui.KeyLeft, ui.KeyDown:
			v = max(0, v-maxVal/100)
		default:
			return false
		}
		set(v)
		return true
	})
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		width = r.W
		t := TokensOf(p.Theme())
		bar := ui.Rect{X: r.X, Y: r.Y + (r.H-14)/2, W: r.W, H: 14}
		p.Clip(bar, bar.H/2, func() { track(p, bar, t) })
		p.Border(bar, swatchRimColor(t), 1, bar.H/2)
		v := ui.Untrack(get)
		cx := r.X + thumbDiam/2 + (r.W-thumbDiam)*float32(v/maxVal)
		paintCircularThumb(p, cx, r.Y+r.H/2, thumbDiam, style.RGB(255, 255, 255))
	})
	ui.Effect(func() {
		get()
		tokens()
		el.Repaint()
	})
}

func buildColorPickerPanel(color *ui.Signal[style.Color], label string, framed bool, tokens func() Tokens, attrs ...style.Attr) ui.Element {
	hsv := ui.NewSignal(toColorHSVA(color.Peek()))
	setColor := color.Peek()
	var typedColor style.Color
	var hasTyped bool

	ui.Watch(color.Get, func(next, _ style.Color) {
		if next != setColor {
			setColor = next
			hsv.Set(toColorHSVA(next))
		}
	})

	choose := func(x colorHSVA) {
		x = x.clamp()
		hsv.Set(x)
		setColor = x.color()
		color.Set(setColor)
	}

	panel := ui.Column().Role(ui.RoleGroup)
	if framed {
		panel.BaseStyle(colorPickerPanelFace).Style(style.Dynamic(func() style.Attr {
			t := tokens()
			return style.Of(style.Background(t.Surface), style.BorderColor(t.Border), style.TextColor(t.Foreground), t.Shadows.RestingAttr())
		}))
	} else {
		panel.BaseStyle(style.NoShrink(true), style.Width(264), style.Gap(12))
	}
	if label != "" {
		panel.Label(label)
	}
	panel.Style(attrs...)

	panel.Children(func() {
		// 2D Saturation / Brightness area.
		var sqW, sqH float32
		sq := ui.Box().Focusable().Role(ui.RoleSlider).Label("Saturation").Step(1).
			BaseStyle(style.Height(156), style.Radius(16), style.NoShrink(true), style.Cursor(style.CursorCrosshair))
		sq.Range(0, 100, func() float64 { return math.Round(hsv.Get().s * 100) })
		sq.OnPointer(func(ev ui.PointerEvent) {
			if ev.Kind == ui.PointerCancel || ev.Button != 0 || sqW <= 0 || sqH <= 0 {
				return
			}
			x := hsv.Peek()
			choose(colorHSVA{x.h, float64(ev.X / sqW), 1 - float64(ev.Y/sqH), x.a})
		})
		sq.OnKey(func(k ui.KeyEvent) bool {
			if k.Mods != 0 {
				return false
			}
			x := hsv.Peek()
			switch k.Key {
			case ui.KeyRight:
				x.s += 0.01
			case ui.KeyLeft:
				x.s -= 0.01
			case ui.KeyUp:
				x.v += 0.01
			case ui.KeyDown:
				x.v -= 0.01
			default:
				return false
			}
			choose(x)
			return true
		})
		sq.Draw(func(p *ui.Painter, r ui.Rect) {
			sqW, sqH = r.W, r.H
			t := TokensOf(p.Theme())
			x := hsv.Peek()
			pureHue := colorHSVA{x.h, 1, 1, 1}.color()
			p.FillGradient(r, ui.LinearGradient{From: style.RGB(255, 255, 255), To: pureHue, Angle: 90}, 16)
			p.FillGradient(r, ui.LinearGradient{From: style.RGBA(0, 0, 0, 0), To: style.RGB(0, 0, 0), Angle: 180}, 16)
			p.Border(r, swatchRimColor(t), 1, 16)
			cx, cy := r.X+r.W*float32(x.s), r.Y+r.H*float32(1-x.v)
			opaque := colorHSVA{x.h, x.s, x.v, 1}.color()
			paintCircularThumb(p, cx, cy, 18, opaque)
		})
		ui.Effect(func() {
			hsv.Get()
			sq.Repaint()
		})

		// Circular-thumb Hue & Opacity pill sliders.
		hueStops := [...]style.Color{
			style.RGB(255, 0, 0), style.RGB(255, 255, 0), style.RGB(0, 255, 0),
			style.RGB(0, 255, 255), style.RGB(0, 0, 255), style.RGB(255, 0, 255), style.RGB(255, 0, 0),
		}
		renderChannelSlider("Hue", 360, func() float64 { return hsv.Get().h }, func(h float64) {
			x := hsv.Peek()
			x.h = h
			choose(x)
		}, func(p *ui.Painter, r ui.Rect, _ Tokens) {
			w := r.W / 6
			for i := range 6 {
				p.FillGradient(ui.Rect{X: r.X + w*float32(i), Y: r.Y, W: w + .5, H: r.H},
					ui.LinearGradient{From: hueStops[i], To: hueStops[i+1], Angle: 90}, 0)
			}
		}, tokens)

		renderChannelSlider("Opacity", 1, func() float64 { return hsv.Get().a }, func(a float64) {
			x := hsv.Peek()
			x.a = a
			choose(x)
		}, func(p *ui.Painter, r ui.Rect, t Tokens) {
			x := hsv.Peek()
			opaque := colorHSVA{x.h, x.s, x.v, 1}.color()
			paintCheckerboard(p, r, 5, t.Dark)
			p.FillGradient(r, ui.LinearGradient{From: opaque.Alpha(0), To: opaque, Angle: 90}, 0)
		}, tokens)

		// Unified neutral HEX input row (no purple focus ring).
		hexText := ui.NewSignal(formatColorHex(color.Peek()))
		var editor *ui.TextInputElement
		hexShell := ui.Row().Group().BaseStyle(
			choiceRow, style.Height(38), style.Padding(0, 10, 0, 6), style.Gap(8),
			style.Radius(14), style.BorderWidth(1), inputMotion,
		).Style(style.Dynamic(func() style.Attr {
			t := tokens()
			return style.Of(
				style.Background(t.SurfaceMuted), style.BorderColor(t.Border),
				style.Hover(style.BorderColor(t.BorderStrong)),
				style.FocusWithin(style.BorderColor(t.Foreground)),
			)
		}))
		hexShell.Children(func() {
			renderColorChip(color, 24, tokens)
			ui.Text("HEX").BaseStyle(style.FontSize(11), style.FontWeight(TypeScale.LabelWeight), style.NoShrink(true)).
				Style(style.TextColor(func() style.Color { return tokens().TextMuted }))
			editor = headless.Input(hexText)
			editor.Label("Hex").
				BaseStyle(shellEditorFace, style.FontSize(TypeScale.XS), style.FontFeatures("tnum")).
				Style(style.Dynamic(func() style.Attr {
					t := tokens()
					return style.Of(style.TextColor(t.Foreground), style.PlaceholderColor(t.TextMuted))
				}))
		})
		hexShell.OnClick(func() {
			if editor != nil {
				editor.Focus()
			}
		})
		ui.Watch(hexText.Get, func(raw, _ string) {
			if v, err := style.ParseHex(raw); err == nil && v != color.Peek() {
				typedColor = v
				hasTyped = true
				choose(toColorHSVA(v))
			}
		})
		ui.Watch(color.Get, func(v, _ style.Color) {
			if !hasTyped || v != typedColor {
				hasTyped = false
				hexText.Set(formatColorHex(v))
			}
		})
		editor.OnFocus(func(on bool) {
			if !on {
				hasTyped = false
				typedColor = style.Color{}
				hexText.Set(formatColorHex(color.Peek()))
			}
		})

		// Circular swatches (2 rows of 6).
		chosen := ui.NewSelector[style.Color](color)
		for row := range 2 {
			ui.Row().BaseStyle(style.Direction(style.Horizontal), style.Justify(style.SpaceBetween), style.Gap(6)).Children(func() {
				for i := row * 6; i < row*6+6; i++ {
					sw := colorSwatches[i]
					v := style.Hex(sw.color)
					headless.Button(sw.name).Role(ui.RoleButton).Tooltip(sw.name).
						BaseStyle(
							choiceRow, style.Justify(style.Center),
							style.Size(28), style.Radius(Radii.Pill), style.BorderWidth(2),
							style.Cursor(style.CursorPointer), style.Pressed(style.Scale(.92)),
							choiceMotion,
						).
						Checked(func() bool { return chosen.Is(v) }).
						Style(style.Dynamic(func() style.Attr {
							t := tokens()
							if chosen.Is(v) {
								return style.Of(style.BorderColor(t.Foreground), style.Background(t.Surface))
							}
							return style.Of(style.BorderColor(style.Transparent), style.Background(style.Transparent),
								style.Hover(style.BorderColor(t.BorderStrong)))
						})).
						OnClick(func() { choose(toColorHSVA(v)) }).
						Children(func() {
							ui.Box().BaseStyle(style.Size(20), style.Radius(Radii.Pill), style.Background(v), style.BorderWidth(1)).
								Style(style.BorderColor(func() style.Color { return swatchRimColor(tokens()) })).
								PassThrough(true).AccessHidden(true)
						})
				}
			})
		}
	})
	return panel
}

// ColorPicker renders a uiarc SV area, circular-thumb Hue/Opacity sliders, neutral HEX field, and circular swatches.
func ColorPicker(color *ui.Signal[style.Color], label string, attrs ...style.Attr) ui.Element {
	return buildColorPickerPanel(color, label, true, CurrentTokens(), attrs...)
}

// ColorWell renders a uiarc pill color trigger with circular checkerboard swatch and HEX readout.
func ColorWell(color *ui.Signal[style.Color], label string, attrs ...style.Attr) ui.Element {
	tokens := CurrentTokens()
	open := ui.NewSignal(false)
	hexMemo := ui.NewMemo(func() string { return formatColorHex(color.Get()) })

	well := headless.Button(label).Role(ui.RoleColorWell).
		BaseStyle(colorWellTriggerFace).
		Style(style.Dynamic(func() style.Attr {
			t := tokens()
			base := style.Of(
				style.Background(t.Surface), style.BorderColor(t.Border), style.TextColor(t.Foreground),
				t.Shadows.RestingAttr(),
				style.Hover(style.BorderColor(t.BorderStrong), style.Background(t.SurfaceMuted)),
				style.Pressed(style.BorderColor(t.BorderStrong), style.Background(t.SurfaceMuted)),
			)
			if open.Get() {
				base = style.Of(base, style.BorderColor(t.BorderStrong), style.Background(t.SurfaceMuted))
			}
			return base
		})).
		Value(hexMemo)
	well.Style(attrs...)

	well.Children(func() {
		renderColorChip(color, 30, tokens)
		ui.Column().BaseStyle(style.Gap(1), style.MinWidth(0)).Children(func() {
			if label != "" {
				ui.Text(label).BaseStyle(style.FontSize(11), style.NoWrap(true)).
					Style(style.TextColor(func() style.Color { return tokens().TextSecondary }))
			}
			ui.Text(hexMemo).BaseStyle(style.FontSize(TypeScale.SM), style.FontWeight(TypeScale.LabelWeight), style.FontFeatures("tnum"), style.NoWrap(true)).
				Style(style.TextColor(func() style.Color { return tokens().Foreground }))
		})
	})

	well.OnClick(func() { open.Set(!open.Peek()) })
	well.OnKey(func(k ui.KeyEvent) bool {
		if k.Mods == 0 && (k.Key == ui.KeyEnter || k.Key == ui.KeySpace) {
			open.Set(!open.Peek())
			return true
		}
		return false
	})

	headless.Popover(open, headless.PopoverOptions{Placement: ui.Placement{Offset: 6}}).Attach(well, func(panel ui.Element) {
		panel.BaseStyle(popoverPanelFace, style.Padding(14)).
			Style(style.Dynamic(func() style.Attr { return pickerPanelColors(tokens()) }))
		buildColorPickerPanel(color, label, false, tokens)
	})
	return well
}
