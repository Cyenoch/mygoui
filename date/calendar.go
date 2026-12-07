package date

import (
	"strconv"
	"time"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui/internal/motion"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CalendarViewState is the caller-owned view state shared by Calendar and
// RangeCalendar: the visible month, the day the keyboard moves, and whether
// the year picker covers the day grid.
//
// A zero Month follows the selected value, then the context's today. A zero
// Cursor follows the selected value, then today, then the first day of the
// month. YearOpen is used only when the year picker is enabled. The widgets
// update these fields; callers may pre-set them to open a calendar at a
// particular month or day.
type CalendarViewState struct {
	Month    time.Time
	Cursor   time.Time
	YearOpen bool

	ver *ui.Signal[uint64]
}

func (v *CalendarViewState) ensure() {
	if v != nil && v.ver == nil {
		v.ver = ui.NewSignal[uint64](0)
	}
}

func (v *CalendarViewState) watch() {
	if v != nil {
		v.ensure()
		_ = v.ver.Get()
	}
}

// Bump notifies reactive observers after a caller mutates fields directly.
func (v *CalendarViewState) Bump() {
	if v != nil {
		v.ensure()
		v.ver.Update(func(n uint64) uint64 { return n + 1 })
	}
}

// CalendarState is the caller-owned state of a Calendar.
type CalendarState struct {
	// Value is the chosen day. Its zero value selects nothing.
	Value time.Time
	CalendarViewState
}

// Selected returns the chosen day reactively.
func (s *CalendarState) Selected() time.Time {
	if s == nil {
		return time.Time{}
	}
	s.watch()
	return s.Value
}

// CalendarOptions configures a Calendar. Label names the day grid for
// assistive technology; the calendar has no visible label of its own, so
// wrap it in a form.Field for a visible field label.
type CalendarOptions struct {
	Label string
	Ref   *ui.Element

	// Today marks the caller's current day. Zero reads the context clock,
	// which headless tests control.
	Today time.Time
	// Min and Max bound selectable days, inclusive, by calendar date.
	Min, Max time.Time
	// DisabledDates rejects individual days. It runs for each visible day and
	// must not perform I/O.
	DisabledDates func(time.Time) bool
	// FirstWeekday is the first column of the week. The zero value is Sunday,
	// matching time.Weekday.
	FirstWeekday time.Weekday
	// Disabled makes the whole calendar inert at 50% opacity.
	Disabled bool
	// ShowYearPicker makes the month heading open a year selector. The default
	// heading is static.
	ShowYearPicker bool
	// HideYearPicker overrides ShowYearPicker and keeps the heading static.
	//
	// Deprecated: leave ShowYearPicker false instead.
	HideYearPicker bool

	// PrevLabel and NextLabel name the navigation buttons. Empty uses
	// locale.M().Previous and locale.M().Next.
	PrevLabel, NextLabel string
	// YearPickerLabel names the year grid and the heading's accessible
	// description. Empty uses "Choose year"; locale.M has no date-specific
	// string, so callers localize this option directly.
	YearPickerLabel string
	// MonthLabel, WeekdayLabel and DayLabel format the heading, weekday
	// headers and each cell's accessible name. Nil uses English formats
	// ("January 2006", "Mo", "Monday, January 2, 2006").
	MonthLabel   func(time.Time) string
	WeekdayLabel func(time.Weekday) string
	DayLabel     func(time.Time) string

	OnChange func(time.Time)

	// autofocus focuses the grid when it first appears, which is how the
	// pickers move the keyboard into a freshly opened popup.
	autofocus bool
}

// Calendar renders a COSS-style single-day calendar. The state carries selection
// and view position; a nil state uses a component-local copy.
func Calendar(o CalendarOptions, st *CalendarState) ui.Element {
	c := ui.Current()
	if c == nil {
		return ui.Element{}
	}
	state := st
	if state == nil {
		state = &CalendarState{}
	}
	state.ensure()
	spec := o.spec()
	cal := buildCalendar(spec, &state.CalendarViewState, func() time.Time { return state.Value }, cellSelection{
		selected: func(d time.Time) bool { return sameDay(d, state.Value) },
		activate: func(d time.Time) {
			state.Value = d
			state.Bump()
			spec.notify(d)
		},
	})
	if o.Ref != nil {
		cal.Ref(o.Ref)
	}
	return cal
}

func (o CalendarOptions) spec() calendarSpec {
	return calendarSpec{
		label:          o.Label,
		today:          o.Today,
		min:            o.Min,
		max:            o.Max,
		disabledDates:  o.DisabledDates,
		firstWeekday:   o.FirstWeekday,
		disabled:       o.Disabled,
		showYearPicker: o.ShowYearPicker && !o.HideYearPicker,
		prevLabel:      o.PrevLabel,
		nextLabel:      o.NextLabel,
		yearLabel:      o.YearPickerLabel,
		monthLabel:     o.MonthLabel,
		weekdayLabel:   o.WeekdayLabel,
		dayLabel:       o.DayLabel,
		onChange:       o.OnChange,
		autofocus:      o.autofocus,
	}
}

// calendarSpec is the internal, shared configuration of both calendars.
type calendarSpec struct {
	label          string
	today          time.Time
	min, max       time.Time
	disabledDates  func(time.Time) bool
	firstWeekday   time.Weekday
	disabled       bool
	showYearPicker bool
	autofocus      bool

	prevLabel, nextLabel, yearLabel string
	monthLabel                      func(time.Time) string
	weekdayLabel                    func(time.Weekday) string
	dayLabel                        func(time.Time) string

	onChange func(time.Time)
}

func (s calendarSpec) notify(d time.Time) {
	if s.onChange != nil {
		s.onChange(d)
	}
}

func (s calendarSpec) todayIn() time.Time {
	c := ui.Current()
	if !s.today.IsZero() {
		return dayStart(s.today)
	}
	return dayStart(c.Now())
}

func (s calendarSpec) prev() string {
	if s.prevLabel != "" {
		return s.prevLabel
	}
	return locale.M().Previous
}

func (s calendarSpec) next() string {
	if s.nextLabel != "" {
		return s.nextLabel
	}
	return locale.M().Next
}

func (s calendarSpec) years() string {
	if s.yearLabel != "" {
		return s.yearLabel
	}
	return locale.M().ChooseYear
}

func (s calendarSpec) monthText(t time.Time) string {
	if s.monthLabel != nil {
		return s.monthLabel(t)
	}
	return t.Format("January 2006")
}

func (s calendarSpec) weekdayText(w time.Weekday) string {
	if s.weekdayLabel != nil {
		return s.weekdayLabel(w)
	}
	name := w.String()
	if len(name) > 2 {
		name = name[:2]
	}
	return name
}

func (s calendarSpec) dayText(t time.Time) string {
	if s.dayLabel != nil {
		return s.dayLabel(t)
	}
	return t.Format("Monday, January 2, 2006")
}

// disabledDay reports whether d cannot be chosen.
func (s calendarSpec) disabledDay(d time.Time) bool {
	if s.disabled {
		return true
	}
	if !s.min.IsZero() && compareDay(d, s.min) < 0 {
		return true
	}
	if !s.max.IsZero() && compareDay(d, s.max) > 0 {
		return true
	}
	return s.disabledDates != nil && s.disabledDates(d)
}

// clampDay keeps d between Min and Max.
func (s calendarSpec) clampDay(d time.Time) time.Time {
	switch {
	case !s.min.IsZero() && compareDay(d, s.min) < 0:
		return time.Date(s.min.Year(), s.min.Month(), s.min.Day(), 0, 0, 0, 0, d.Location())
	case !s.max.IsZero() && compareDay(d, s.max) > 0:
		return time.Date(s.max.Year(), s.max.Month(), s.max.Day(), 0, 0, 0, 0, d.Location())
	}
	return d
}

// cellSelection decides how a day looks and what choosing it does. A nil
// selected means no single-value highlight (range calendars use inRange,
// start and end instead).
type cellSelection struct {
	selected func(time.Time) bool
	inRange  func(time.Time) bool
	start    func(time.Time) bool
	end      func(time.Time) bool
	activate func(time.Time)
	// hasPending reports whether a range calendar waits to complete its second
	// endpoint, and cancel drops it; nil for a single-day calendar.
	pending    func() time.Time
	hasPending func() bool
	cancel     func()
}

// buildCalendar builds the header and the day grid or year grid shared by
// Calendar and RangeCalendar.
func buildCalendar(spec calendarSpec, view *CalendarViewState, value func() time.Time, sel cellSelection) ui.Element {
	view.ensure()
	today := spec.todayIn()
	currentMonth := func() time.Time { return view.effectiveMonth(value(), today) }
	currentCursor := func() time.Time { return view.cursorIn(currentMonth(), value(), today) }

	width := theme.Scale(252)
	cellW := width / 7
	cellH := cellW
	weekdayH := theme.Scale(24)
	headerH := cellH
	gap := theme.Scale(4)
	// Leave room between the range tracks on adjacent weeks.
	rowInset := float32(0)
	if sel.inRange != nil {
		rowInset = theme.Scale(theme.Space(0.5))
	}
	dayGridHeight := func(m time.Time) float32 {
		lead := (int(m.Weekday()) - int(spec.firstWeekday) + 7) % 7
		weeks := (lead + daysIn(m) + 6) / 7
		return weekdayH + gap + float32(weeks)*(cellH+2*rowInset)
	}

	root := ui.Column().Style(mygostyle.Width(width), mygostyle.MinWidth(width), mygostyle.NoShrink(true), mygostyle.Gap(0))

	swap := ui.Animation{Duration: theme.Motion().State, Ease: theme.Motion().Ease}
	var focusHeading func()
	isYearOpen := func() bool {
		view.watch()
		return view.YearOpen && spec.showYearPicker
	}

	root.Children(func() {
		focusHeading = buildHeader(spec, view, currentMonth, currentCursor, headerH, swap)
		ui.Show(isYearOpen, func() {
			m := view.effectiveMonth(value(), today)
			cur := view.cursorIn(m, value(), today)
			grid := buildYearGrid(spec, view, m, cur, dayGridHeight(m), focusHeading)
			if !theme.ReduceMotion() {
				grid.Style(
					mygostyle.Enter(mygostyle.Of(mygostyle.Opacity(0))),
					ui.Animate(&ui.Transition{Animation: swap, Opacity: true, ExitDuration: -1}),
				)
			}
		}, func() {
			grid := buildDayGrid(spec, view, sel, currentMonth, currentCursor, value, today,
				cellW, cellH, weekdayH, gap, rowInset)
			if !theme.ReduceMotion() {
				grid.Style(
					mygostyle.Enter(mygostyle.Of(mygostyle.Opacity(0))),
					mygostyle.Exit(mygostyle.Of(mygostyle.Opacity(0))),
					ui.Animate(&ui.Transition{Animation: swap, Opacity: true}),
				)
			}
		})
	})

	if spec.disabled {
		root = style.Disabled(root, true)
	}
	return root
}

func buildHeader(spec calendarSpec, view *CalendarViewState, currentMonth, currentCursor func() time.Time,
	height float32, swap ui.Animation) func() {
	c := ui.Current()
	radii := theme.RadiusScale()
	isYearOpen := func() bool {
		view.watch()
		return view.YearOpen && spec.showYearPicker
	}
	navFade := motion.Progress(isYearOpen)
	chevronDeg := ui.AnimateTo(func() float32 { return openDegrees(isYearOpen()) }, swap)

	var heading ui.Element
	focusHeading := func() {
		if heading.Valid() {
			heading.Focus()
		}
	}

	ui.Row().Style(mygostyle.Align(mygostyle.Center), mygostyle.NoShrink(true)).Children(func() {
		previous := navButton(spec.prev(), radii.LG, height).
			Disabled(func() bool {
				view.watch()
				return (view.YearOpen && spec.showYearPicker) || !canShiftMonth(currentMonth(), spec.min, spec.max, -1)
			}).
			Style(mygostyle.Opacity(func() float32 { return 1 - navFade.Get() })).
			OnClick(func() {
				m := currentMonth()
				if !view.YearOpen && canShiftMonth(m, spec.min, spec.max, -1) {
					shiftMonth(spec, view, m, currentCursor(), -1)
				}
			})
		previous.Children(func() {
			iconSz := theme.Scale(16)
			ui.Icon(lucide.ChevronLeft()).Style(
				mygostyle.Width(iconSz),
				mygostyle.Height(iconSz),
				mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).Foreground }),
			)
		})

		headingLabel := func() string {
			view.watch()
			return spec.monthText(currentMonth()) + ", " + spec.years()
		}
		monthString := func() string {
			view.watch()
			return spec.monthText(currentMonth())
		}
		if !spec.showYearPicker {
			heading = ui.Row().Style(mygostyle.Grow(1), mygostyle.MinWidth(0), mygostyle.Height(height), mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center))
		} else {
			heading = ui.ButtonBase().Ref(&heading).Style(
				mygostyle.Grow(1),
				mygostyle.MinWidth(0),
				mygostyle.Height(height),
				mygostyle.Align(mygostyle.Center),
				mygostyle.Justify(mygostyle.Center),
				mygostyle.Radius(func() float32 { return theme.RadiusScale().LG }),
				mygostyle.Cursor(mygostyle.CursorPointer),
			).FocusRing(true).
				Label(headingLabel).
				OnClick(func() {
					view.YearOpen = !view.YearOpen
					view.Bump()
					if !view.YearOpen {
						focusHeading()
					}
				})
		}
		heading.Children(func() {
			ui.Row().Style(mygostyle.Align(mygostyle.Center), mygostyle.Gap(theme.Space(1))).Children(func() {
				style.Text(ui.Text(monthString), theme.SM()).
					Style(
						mygostyle.FontWeight(mygostyle.Weight(theme.WeightMedium)),
						mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).Foreground }),
						mygostyle.SingleLine(true),
					)
				if spec.showYearPicker {
					chevSz := theme.Scale(12)
					ui.Icon(lucide.ChevronDown()).Style(
						mygostyle.Width(chevSz),
						mygostyle.Height(chevSz),
						mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).Foreground }),
						mygostyle.Rotate(chevronDeg.Get),
					)
				}
			})
		})

		next := navButton(spec.next(), radii.LG, height).
			Disabled(func() bool {
				view.watch()
				return (view.YearOpen && spec.showYearPicker) || !canShiftMonth(currentMonth(), spec.min, spec.max, 1)
			}).
			Style(mygostyle.Opacity(func() float32 { return 1 - navFade.Get() })).
			OnClick(func() {
				m := currentMonth()
				if !view.YearOpen && canShiftMonth(m, spec.min, spec.max, 1) {
					shiftMonth(spec, view, m, currentCursor(), 1)
				}
			})
		next.Children(func() {
			iconSz := theme.Scale(16)
			ui.Icon(lucide.ChevronRight()).Style(
				mygostyle.Width(iconSz),
				mygostyle.Height(iconSz),
				mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).Foreground }),
			)
		})
	})
	return focusHeading
}

// openDegrees is the chevron's turn while the year grid is open.
func openDegrees(open bool) float32 {
	if open {
		return 180
	}
	return 0
}

func navButton(label string, radius, size float32) ui.Element {
	c := ui.Current()
	e := ui.ButtonBase().Style(
		mygostyle.Width(size),
		mygostyle.Height(size),
		mygostyle.Align(mygostyle.Center),
		mygostyle.Justify(mygostyle.Center),
		mygostyle.NoShrink(true),
		mygostyle.Radius(radius),
		mygostyle.Overflow(mygostyle.Clip),
		mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).Foreground }),
		style.DynamicBackgroundAttr(func() (normal, hover, pressed mygostyle.Color) {
			acc := theme.ColorsFor(c).Accent
			return mygostyle.Transparent, acc, acc
		}),
	).FocusRing(true).Label(label)
	return e
}

type gridPointer struct {
	x, y float32
	over bool
}

type dayVisual struct {
	ink          mygostyle.Color
	chosenTarget bool
	bandTarget   bool
	isStart      bool
	isEnd        bool
	isSelected   bool
	inRange      bool
	isCursor     bool
	previewed    bool
	hovered      bool
	tl, tr, br   float32
	bl           float32
}

func buildDayGrid(spec calendarSpec, view *CalendarViewState, sel cellSelection,
	currentMonth, currentCursor, value func() time.Time, today time.Time,
	cellW, cellH, weekdayH, gap, rowInset float32) ui.Element {
	c := ui.Current()
	rowH := cellH + 2*rowInset

	gridLabel := func() string {
		if spec.label != "" {
			return spec.label
		}
		view.watch()
		return spec.monthText(currentMonth())
	}

	grid := ui.Column().Key(dayGridKey{}).Style(mygostyle.NoShrink(true)).Focusable().FocusRing(false).
		Role(ui.RoleGrid).Label(gridLabel)
	if spec.autofocus {
		grid = grid.AutoFocus()
	}

	rtl := func() bool { return c.Direction() == ui.RightToLeft }
	pointerPos := ui.NewSignal(gridPointer{})
	grid.OnPointerMove(func(x, y float32) {
		pointerPos.Set(gridPointer{x: x, y: y, over: true})
	})
	grid.OnHover(func(in bool) {
		if !in {
			pointerPos.Update(func(p gridPointer) gridPointer { p.over = false; return p })
		}
	})

	monthKey := func() int {
		view.watch()
		m := currentMonth()
		return m.Year()*12 + int(m.Month())
	}

	grid.Children(func() {
		ui.DynamicOn(monthKey, func(_ int) {
			month := view.effectiveMonth(value(), today)
			lead := (int(month.Weekday()) - int(spec.firstWeekday) + 7) % 7
			start := month.AddDate(0, 0, -lead)
			weeks := (lead + daysIn(month) + 6) / 7
			preview := rangePreview(spec, sel, pointerPos, rtl(), start, weeks, cellW, weekdayH+gap, rowH)

			ui.Row().Style(mygostyle.NoShrink(true), mygostyle.Height(weekdayH)).Children(func() {
				for i := range 7 {
					day := time.Weekday((int(spec.firstWeekday) + i) % 7)
					// Each day cell names its own full date.
					cell := ui.Box().Style(mygostyle.Width(cellW), mygostyle.Height(weekdayH), mygostyle.Padding(0, 0, theme.Space(2), 0), mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center)).Role(ui.RoleNone)
					cell.Children(func() {
						style.Text(ui.Text(spec.weekdayText(day)).Role(ui.RoleNone), theme.XS()).
							Style(
								mygostyle.FontWeight(mygostyle.Weight(theme.WeightMedium)),
								mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).MutedForeground.Alpha(0.72) }),
								mygostyle.SingleLine(true),
							)
					})
				}
			})

			ui.Column().Style(mygostyle.NoShrink(true), mygostyle.Gap(0)).Children(func() {
				for week := range weeks {
					row := ui.Row().Role(ui.RoleRow)
					if week == 0 {
						row = row.Style(mygostyle.Margin(gap, 0, 0, 0))
					}
					row.Children(func() {
						for col := range 7 {
							day := start.AddDate(0, 0, week*7+col)
							dayCell(spec, view, sel, day, month, currentCursor, today,
								cellW, cellH, rowInset, rowH, col, grid, preview)
						}
					})
				}
			})
		})
	})

	grid.OnKey(func(e ui.KeyEvent) bool {
		if spec.disabled {
			return false
		}
		m := currentMonth()
		cur := currentCursor()
		back, forth := -1, 1
		if rtl() {
			back, forth = forth, back
		}
		weekday := (int(cur.Weekday()) - int(spec.firstWeekday) + 7) % 7
		switch e.Key {
		case ui.KeyLeft:
			moveCursor(spec, view, m, cur, back)
			return true
		case ui.KeyRight:
			moveCursor(spec, view, m, cur, forth)
			return true
		case ui.KeyUp:
			moveCursor(spec, view, m, cur, -7)
			return true
		case ui.KeyDown:
			moveCursor(spec, view, m, cur, 7)
			return true
		case ui.KeyHome:
			moveCursor(spec, view, m, cur, -weekday)
			return true
		case ui.KeyEnd:
			moveCursor(spec, view, m, cur, 6-weekday)
			return true
		case ui.KeyPageUp:
			months := -1
			if e.Mods&ui.Shift != 0 {
				months = -12
			}
			if canShiftMonth(m, spec.min, spec.max, months) {
				shiftMonth(spec, view, m, cur, months)
			}
			return true
		case ui.KeyPageDown:
			months := 1
			if e.Mods&ui.Shift != 0 {
				months = 12
			}
			if canShiftMonth(m, spec.min, spec.max, months) {
				shiftMonth(spec, view, m, cur, months)
			}
			return true
		case ui.KeyEnter, ui.KeySpace:
			activateDay(spec, view, m, sel, cur)
			return true
		case ui.KeyEscape:
			if sel.hasPending != nil && sel.hasPending() && sel.cancel != nil {
				sel.cancel()
				return true
			}
			return false
		}
		return false
	})
	return grid
}

func dayCell(spec calendarSpec, view *CalendarViewState, sel cellSelection,
	day, month time.Time, currentCursor func() time.Time, today time.Time,
	cellW, cellH, rowInset, rowH float32, col int,
	grid ui.Element, preview func(time.Time) bool) ui.Element {
	c := ui.Current()
	outside := !sameMonth(day, month)
	disabled := spec.disabledDay(day)
	rangeMode := sel.inRange != nil
	isToday := sameDay(day, today)
	radius := theme.RadiusScale().LG
	bandEdge := theme.RadiusScale().LG

	cellHovered := ui.NewSignal(false)
	var cell ui.Element

	vis := ui.NewMemo(func() dayVisual {
		view.watch()
		t := theme.ColorsFor(c)
		inRange := rangeMode && sel.inRange(day)
		isStart := rangeMode && sel.start != nil && sel.start(day) && !outside
		isEnd := rangeMode && sel.end != nil && sel.end(day) && !outside
		isSelected := sel.selected != nil && sel.selected(day)
		isCursor := sameDay(day, currentCursor())
		previewed := !inRange && !outside && !disabled && preview(day)
		hovered := cellHovered.Get()

		ink := t.Foreground
		switch {
		case disabled || outside && !isSelected:
			ink = t.Muted
		case isStart || isEnd:
			ink = t.PrimaryForeground
		case isSelected:
			ink = t.PrimaryForeground
		case rangeMode && inRange:
			ink = t.Foreground
		}

		var tl, tr, br, bl float32
		if rangeMode && inRange && !outside && !disabled {
			switch {
			case isStart:
				tl, bl = radius, radius
			case col == 0 || !bandContinues(spec, sel, day.AddDate(0, 0, -1), month):
				tl, bl = bandEdge, bandEdge
			}
			switch {
			case isEnd:
				tr, br = radius, radius
			case col == 6 || !bandContinues(spec, sel, day.AddDate(0, 0, 1), month):
				tr, br = bandEdge, bandEdge
			}
		}

		return dayVisual{
			ink:          ink,
			chosenTarget: (isStart || isEnd || isSelected) && !disabled,
			bandTarget:   inRange && !disabled,
			isStart:      isStart,
			isEnd:        isEnd,
			isSelected:   isSelected,
			inRange:      inRange,
			isCursor:     isCursor,
			previewed:    previewed,
			hovered:      hovered,
			tl:           tl, tr: tr, br: br, bl: bl,
		}
	})

	attrs := []mygostyle.Attr{
		mygostyle.Width(cellW),
		mygostyle.Height(rowH),
		mygostyle.Align(mygostyle.Center),
		mygostyle.Justify(mygostyle.Center),
		mygostyle.NoShrink(true),
		mygostyle.Radius(radius),
	}
	if !disabled && sel.activate != nil {
		attrs = append(attrs, mygostyle.Cursor(mygostyle.CursorPointer))
	}
	if !disabled && outside {
		attrs = append(attrs, mygostyle.Opacity(0.5))
	}

	cell = ui.Box().Key(dayKey{day.Year(), day.Month(), day.Day()}).
		Style(attrs...).
		Role(ui.RoleCell).Label(spec.dayText(day)).
		Checked(func() bool {
			v := vis.Get()
			return v.isSelected || v.inRange
		})
	cell.OnHover(func(in bool) {
		cellHovered.Set(in)
	})
	if !disabled && sel.activate != nil {
		cell = cell.OnClick(func() { activateDay(spec, view, month, sel, day) })
	}
	if disabled && !spec.disabled {
		cell = cell.Disabled(true).KeepFocus()
	}

	// Choosing a day fades its fill and ink in; hover stays at once.
	motionInk := motion.Color(func() mygostyle.Color { return vis.Get().ink })
	chosen := motion.Progress(func() bool { return vis.Get().chosenTarget })
	band := motion.Progress(func() bool { return vis.Get().bandTarget })

	ui.Effect(func() {
		v := vis.Get()
		_ = chosen.Get()
		_ = band.Get()
		_ = grid.FocusVisible()
		if v.isCursor {
			grid.ActiveDescendant(cell)
		}
		cell.Repaint()
	})

	cell.Children(func() {
		textAttrs := []mygostyle.Attr{
			mygostyle.TextColor(motionInk.Get),
			mygostyle.SingleLine(true),
			mygostyle.FontFeatures("tnum"),
		}
		if disabled {
			textAttrs = append(textAttrs, mygostyle.Strikethrough(true))
		}
		style.Text(ui.Text(dayNumbers[day.Day()]), theme.SM()).Style(textAttrs...)
	})

	dot, dotBottom := theme.Scale(3), theme.Scale(4)
	cell.Draw(func(p *ui.Painter, r ui.Rect) {
		t := theme.ColorsFor(c)
		v := vis.Peek()
		cVal := chosen.Peek()
		bVal := band.Peek()
		inner := ui.Rect{X: r.X, Y: r.Y + rowInset, W: r.W, H: cellH}
		if v.previewed {
			p.Fill(inner, t.Accent, radius)
		}
		if bVal > 0 {
			switch {
			case outside || !v.inRange:
				p.Fill(inner, t.Accent.Alpha(bVal), radius)
			default:
				p.FillRadii(inner, [4]float32{v.tl, v.tr, v.br, v.bl}, t.Accent.Alpha(bVal))
			}
		}
		if cVal > 0 {
			if v.isStart || v.isEnd {
				p.FillRadii(inner, [4]float32{v.tl, v.tr, v.br, v.bl}, t.Primary.Alpha(cVal))
			} else {
				p.Fill(inner, t.Primary.Alpha(cVal), radius)
			}
		} else if !disabled && !v.inRange && !v.previewed && v.hovered {
			p.Fill(inner, t.Accent, radius)
		}
		if isToday {
			ink := t.Primary
			if disabled {
				ink = t.Foreground.Alpha(0.6)
			} else if v.isStart || v.isEnd || v.isSelected {
				ink = t.Background
			}
			p.Fill(ui.Rect{X: r.X + (r.W-dot)/2, Y: inner.Y + inner.H - dotBottom - dot, W: dot, H: dot}, ink, dot/2)
		}
	})
	cell.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if vis.Peek().isCursor && grid.FocusVisible() {
			inner := ui.Rect{X: r.X, Y: r.Y + rowInset, W: r.W, H: cellH}
			p.FocusRing(inner, radius)
		}
	})
	return cell
}

// bandContinues reports whether the range band covers d: in range, in the
// visible month and selectable. Disabled and outside days break the band.
func bandContinues(spec calendarSpec, sel cellSelection, d, month time.Time) bool {
	return sel.inRange(d) && sameMonth(d, month) && !spec.disabledDay(d)
}

// activateDay applies selection, following the day into its month.
func activateDay(spec calendarSpec, view *CalendarViewState, month time.Time, sel cellSelection, day time.Time) {
	if spec.disabledDay(day) || sel.activate == nil {
		return
	}
	if view != nil {
		if !sameMonth(day, month) || view.Month.IsZero() {
			view.Month = monthStart(day)
		}
		view.Cursor = day
		view.Bump()
	}
	sel.activate(day)
}

// moveCursor moves the cursor by days, stopping at Min and Max, and follows
// it into its month.
func moveCursor(spec calendarSpec, view *CalendarViewState, month, cursor time.Time, days int) {
	next := spec.clampDay(cursor.AddDate(0, 0, days))
	if !sameMonth(next, month) {
		view.Month = monthStart(next)
	} else if view.Month.IsZero() {
		view.Month = month
	}
	view.Cursor = next
	view.Bump()
}

// shiftMonth moves the visible month by delta, clamping the cursor's day to
// the new month and to Min and Max.
func shiftMonth(spec calendarSpec, view *CalendarViewState, month, cursor time.Time, delta int) {
	next := month.AddDate(0, delta, 0)
	view.Month = monthStart(next)
	view.Cursor = spec.clampDay(clampToMonth(cursor, next))
	view.Bump()
}

func canShiftMonth(month, min, max time.Time, delta int) bool {
	next := month.AddDate(0, delta, 0)
	if !min.IsZero() && compareMonth(next, min) < 0 {
		return false
	}
	if !max.IsZero() && compareMonth(next, max) > 0 {
		return false
	}
	return true
}

// buildYearGrid paints the 3-column year picker over the day grid's area.
func buildYearGrid(spec calendarSpec, view *CalendarViewState, month, cursor time.Time,
	height float32, focusHeading func()) ui.Element {
	c := ui.Current()
	lo, hi := yearPage(month.Year(), spec.min, spec.max)
	clampYear := func(y int) int {
		if y < lo {
			return lo
		}
		if y > hi {
			return hi
		}
		return y
	}
	selectedYear := func() int {
		view.watch()
		if !view.Month.IsZero() {
			return clampYear(view.Month.Year())
		}
		return clampYear(month.Year())
	}
	cursorYear := func() int {
		view.watch()
		if !view.Cursor.IsZero() {
			return clampYear(view.Cursor.Year())
		}
		return clampYear(cursor.Year())
	}

	cellH := theme.Scale(32)
	radius := theme.RadiusScale().LG
	itemH := cellH + theme.Space(1)

	scroller := ui.NewScrollState()
	scroll := ui.ScrollView().Key(yearGridKey{}).Style(mygostyle.Height(height), mygostyle.NoShrink(true)).
		TrackScroll(scroller)
	initRow := float32((clampYear(month.Year())-lo)/3) * itemH
	scroller.ScrollTo(0, max(0, initRow-height/2+itemH))

	wantScroll := false
	// Escape returns to the view the grid opened on.
	opened := CalendarViewState{Month: month, Cursor: cursor}

	var grid ui.Element
	cells := make(map[int]ui.Element, hi-lo+1)
	scroll.Children(func() {
		grid = ui.Box().Style(
			mygostyle.Columns(mygostyle.Repeat(3, mygostyle.Fr(1))),
			mygostyle.Gap(theme.Space(1)),
			mygostyle.Padding(theme.Space(1)),
		).Focusable().FocusRing(false).Role(ui.RoleGroup).Label(spec.years())
		// Focusing scrolls to the grid's top; keep the selected year's row.
		grid.Focus(ui.FocusOptions{PreventScroll: true})

		grid.Children(func() {
			for y := lo; y <= hi; y++ {
				year := y
				label := strconv.Itoa(year)
				hovered := ui.NewSignal(false)
				isSelected := func() bool { return year == selectedYear() }
				isCursor := func() bool { return year == cursorYear() }

				cell := ui.Box().Key(yearKey(year)).Style(
					mygostyle.Height(cellH),
					mygostyle.Align(mygostyle.Center),
					mygostyle.Justify(mygostyle.Center),
					mygostyle.Radius(radius),
					mygostyle.Cursor(mygostyle.CursorPointer),
				).Role(ui.RoleButton).Label(label).
					Selected(isSelected)
				cell.OnHover(func(in bool) { hovered.Set(in) })
				cell = cell.OnClick(func() { chooseYear(view, month, cursor, year, focusHeading) })
				cell.Children(func() {
					style.Text(ui.Text(label), theme.SM()).Style(
						mygostyle.FontWeight(mygostyle.Weight(theme.WeightMedium)),
						mygostyle.TextColor(func() mygostyle.Color {
							t := theme.ColorsFor(c)
							if isSelected() {
								return t.PrimaryForeground
							}
							return t.Foreground
						}),
						mygostyle.SingleLine(true),
						mygostyle.FontFeatures("tnum"),
					)
				})
				ui.Effect(func() {
					_ = hovered.Get()
					_ = isSelected()
					_ = isCursor()
					_ = grid.FocusVisible()
					cell.Repaint()
				})
				cell.Draw(func(p *ui.Painter, r ui.Rect) {
					t := theme.ColorsFor(c)
					switch {
					case year == selectedYear():
						p.Fill(r, t.Primary, radius)
					case hovered.Peek():
						p.Fill(r, t.Accent, radius)
					}
				})
				cell.DrawOver(func(p *ui.Painter, r ui.Rect) {
					if year == cursorYear() && grid.FocusVisible() {
						p.FocusRing(r, radius)
					}
				})
				cells[year] = cell
			}
		})
	})

	ui.Effect(func() {
		cy := cursorYear()
		if cc, ok := cells[cy]; ok && cc.Valid() {
			grid.ActiveDescendant(cc)
			if wantScroll {
				cc.ScrollIntoView(ui.ScrollIntoViewOptions{})
				wantScroll = false
			}
		}
	})

	moveYear := func(delta int) {
		curY := cursorYear()
		next := curY + delta
		if next < lo || next > hi {
			return
		}
		wantScroll = true
		m := month
		if !view.Month.IsZero() {
			m = view.Month
		}
		cur := cursor
		if !view.Cursor.IsZero() {
			cur = view.Cursor
		}
		setYear(view, m, cur, next)
	}
	grid.OnShortcut(0, ui.KeyLeft, func() { moveYear(-1) })
	grid.OnShortcut(0, ui.KeyRight, func() { moveYear(1) })
	grid.OnShortcut(0, ui.KeyUp, func() { moveYear(-3) })
	grid.OnShortcut(0, ui.KeyDown, func() { moveYear(3) })
	grid.OnShortcut(0, ui.KeyHome, func() { moveYear(lo - cursorYear()) })
	grid.OnShortcut(0, ui.KeyEnd, func() { moveYear(hi - cursorYear()) })
	chooseCurrent := func() {
		m := month
		if !view.Month.IsZero() {
			m = view.Month
		}
		cur := cursor
		if !view.Cursor.IsZero() {
			cur = view.Cursor
		}
		chooseYear(view, m, cur, cursorYear(), focusHeading)
	}
	grid.OnShortcut(0, ui.KeyEnter, chooseCurrent)
	grid.OnShortcut(0, ui.KeySpace, chooseCurrent)
	grid.OnShortcut(0, ui.KeyEscape, func() {
		view.Month, view.Cursor = opened.Month, opened.Cursor
		view.YearOpen = false
		view.Bump()
		focusHeading()
	})
	return scroll
}

func chooseYear(view *CalendarViewState, month, cursor time.Time, year int, focusHeading func()) {
	setYear(view, month, cursor, year)
	view.YearOpen = false
	view.Bump()
	focusHeading()
}

func setYear(view *CalendarViewState, month, cursor time.Time, year int) {
	next := time.Date(year, month.Month(), 1, 0, 0, 0, 0, month.Location())
	view.Month = next
	view.Cursor = clampToMonth(cursor, next)
	view.Bump()
}

// yearPage returns the years the picker offers. Unbounded, it is one page of
// twelve years centred on the visible year, so the picker opens on a full
// grid rather than a scroll through two centuries. Min and Max bound the
// offered years: with both set the picker lists exactly the bounded years,
// and with one set the page slides inside that bound.
func yearPage(visible int, earliest, latest time.Time) (int, int) {
	const page = 12
	var lo, hi int
	switch {
	case !earliest.IsZero() && !latest.IsZero():
		return yearRange(earliest, latest)
	case !earliest.IsZero():
		lo = max(visible-page/2, earliest.Year())
		hi = lo + page - 1
	case !latest.IsZero():
		hi = min(visible+page/2-1, latest.Year())
		lo = hi - page + 1
	default:
		lo = visible - page/2
		hi = lo + page - 1
	}
	return max(lo, 1), min(hi, 9999)
}

// yearRange returns the years the two bounds cover, in order and clamped to
// the years time.Time can express.
func yearRange(from, to time.Time) (int, int) {
	lo, hi := from.Year(), to.Year()
	if lo > hi {
		lo, hi = hi, lo
	}
	return max(lo, 1), min(hi, 9999)
}

// effectiveMonth resolves the visible month without mutating the state.
func (v *CalendarViewState) effectiveMonth(value, today time.Time) time.Time {
	switch {
	case !v.Month.IsZero():
		return monthStart(v.Month)
	case !value.IsZero():
		return monthStart(value)
	}
	return monthStart(today)
}

// cursorIn resolves the keyboard cursor within month.
func (v *CalendarViewState) cursorIn(month, value, today time.Time) time.Time {
	if !v.Cursor.IsZero() && sameMonth(v.Cursor, month) {
		return dayStart(v.Cursor)
	}
	if !value.IsZero() && sameMonth(value, month) {
		return dayStart(value)
	}
	if !today.IsZero() && sameMonth(today, month) {
		return dayStart(today)
	}
	return month
}

type dayKey struct {
	year  int
	month time.Month
	day   int
}

type yearKey int

// The animated swap between the day grid and the year grid needs a stable
// identity for each grid, independent of its cells.
type dayGridKey struct{}
type yearGridKey struct{}

// dayNumbers are the labels the day cells show, one per day of a month. The
// grid rebuilds on every hover and selection, so formatting them once keeps
// that path allocation-free.
var dayNumbers = func() [32]string {
	var n [32]string
	for i := 1; i < len(n); i++ {
		n[i] = strconv.Itoa(i)
	}
	return n
}()

// Calendar date arithmetic. Only year, month and day participate; the clock
// and location of a stored time are preserved but never compared.
func dayStart(t time.Time) time.Time {
	if t.IsZero() {
		return time.Time{}
	}
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, t.Location())
}

func monthStart(t time.Time) time.Time {
	y, m, _ := t.Date()
	return time.Date(y, m, 1, 0, 0, 0, 0, t.Location())
}

func sameDay(a, b time.Time) bool {
	if a.IsZero() || b.IsZero() {
		return a.IsZero() && b.IsZero()
	}
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	return ay == by && am == bm && ad == bd
}

func sameMonth(a, b time.Time) bool {
	if a.IsZero() || b.IsZero() {
		return false
	}
	ay, am, _ := a.Date()
	by, bm, _ := b.Date()
	return ay == by && am == bm
}

func compareDay(a, b time.Time) int {
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	switch {
	case ay != by:
		if ay < by {
			return -1
		}
		return 1
	case am != bm:
		if am < bm {
			return -1
		}
		return 1
	case ad != bd:
		if ad < bd {
			return -1
		}
		return 1
	}
	return 0
}

func compareMonth(a, b time.Time) int {
	ay, am, _ := a.Date()
	by, bm, _ := b.Date()
	av, bv := ay*12+int(am), by*12+int(bm)
	switch {
	case av < bv:
		return -1
	case av > bv:
		return 1
	}
	return 0
}

func daysIn(t time.Time) int {
	y, m, _ := t.Date()
	return time.Date(y, m+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

func clampToMonth(t, month time.Time) time.Time {
	if t.IsZero() {
		return month
	}
	day := t.Day()
	if last := daysIn(month); day > last {
		day = last
	}
	return time.Date(month.Year(), month.Month(), day, 0, 0, 0, 0, month.Location())
}

// rangePreview returns which days the pending range would cover if the day
// under the pointer completed it. Only a range calendar waiting for its
// second endpoint tracks the pointer, so other grids do not subscribe to moves.
func rangePreview(spec calendarSpec, sel cellSelection, pointerPos *ui.Signal[gridPointer], rtl bool, start time.Time,
	weeks int, cellW, top, rowH float32) func(time.Time) bool {
	if sel.pending == nil || sel.hasPending == nil || spec.disabled {
		return func(time.Time) bool { return false }
	}
	return func(day time.Time) bool {
		if !sel.hasPending() {
			return false
		}
		p := pointerPos.Get()
		if !p.over || p.y < top {
			return false
		}
		row, col := int((p.y-top)/rowH), int(p.x/cellW)
		if row < 0 || row >= weeks || col < 0 || col > 6 {
			return false
		}
		if rtl {
			col = 6 - col
		}
		hovered := start.AddDate(0, 0, row*7+col)
		if spec.disabledDay(hovered) {
			return false
		}
		return DateRange{Start: sel.pending(), End: hovered}.Contains(day)
	}
}
