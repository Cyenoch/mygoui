package date

import (
	"time"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/internal/anchored"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DatePickerOptions configures a date field with a popup calendar. Label names
// both the field and the calendar grid.
type DatePickerOptions struct {
	Label, Description, Error string
	Required, Invalid         bool
	Disabled, FullWidth       bool

	Value *time.Time
	// Width overrides the 200 DIP default. FullWidth wins over Width.
	Width float32

	Min, Max      time.Time
	DisabledDates func(time.Time) bool
	FirstWeekday  time.Weekday
	Today         time.Time
	Placeholder   string

	// ShowYearPicker makes the calendar's month heading open a year selector.
	ShowYearPicker bool
	// HideYearPicker overrides ShowYearPicker.
	//
	// Deprecated: leave ShowYearPicker false instead.
	HideYearPicker                        bool
	PrevLabel, NextLabel, YearPickerLabel string
	MonthLabel                            func(time.Time) string
	WeekdayLabel                          func(time.Weekday) string
	DayLabel                              func(time.Time) string

	// State holds the calendar's visible month, cursor and year picker. The
	// picker keeps its Value in step with Value.
	State *CalendarState
	// Open is the popup state. Nil keeps it in the component.
	Open *ui.Signal[bool]
	// OpenLabel names the calendar trigger. Empty uses "Open calendar".
	OpenLabel string
	// Placement places the popup. The zero value uses bottom-center.
	Placement mygoui.Placement
	// Flyout opens the calendar as a native flyout of the host's window.
	Flyout *mygoui.FlyoutHost

	Ref          *ui.Element
	OnChange     func(time.Time)
	OnOpenChange func(bool)
}

// DatePicker renders a date field with a COSS-style popup calendar. Choosing a day
// commits it to Value, reports OnChange and closes the popup.
func DatePicker(o DatePickerOptions) ui.Element {
	// An error message implies the invalid state.
	c := ui.Current()
	o.Invalid = o.Invalid || o.Error != ""
	if c == nil {
		return ui.Element{}
	}
	rootAttrs := []s.Attr{s.MinWidth(0)}
	if o.FullWidth {
		rootAttrs = append(rootAttrs, s.Width(s.Fill))
	}
	root := ui.Box().Style(rootAttrs...)
	value := o.Value
	if value == nil {
		value = new(time.Time)
	}
	open := o.Open
	if open == nil {
		open = ui.NewSignal(false)
	}
	state := o.State
	if state == nil {
		state = &CalendarState{}
	}
	state.ensure()
	syncCalendar(state, *value)

	width := o.Width
	if width == 0 {
		width = 200
	}
	width = theme.Scale(width)
	spec := dateFieldSpec{
		field: fieldSpec{
			label:       o.Label,
			description: o.Description,
			error:       o.Error,
			required:    o.Required,
			invalid:     o.Invalid,
			disabled:    o.Disabled,
			fullWidth:   o.FullWidth,
		},
		value:         value,
		min:           o.Min,
		max:           o.Max,
		disabledDates: o.DisabledDates,
		placeholder:   o.Placeholder,
		loc:           locationOf(*value),
		width:         width,
		onCommit:      func(d time.Time) { syncCalendar(state, d) },
		onChange:      o.OnChange,
	}
	buf := newDateBuffer(spec)

	var field, group, trigger ui.Element
	var inPanel bool
	mounted := false
	ui.Watch(open.Get, func(isOpen, wasOpen bool) {
		if !mounted {
			mounted = true
			return
		}
		if !isOpen && wasOpen && inPanel {
			inPanel = false
			if trigger.Valid() {
				trigger.Focus()
				c.Post(func() {
					if trigger.Valid() && !open.Peek() {
						trigger.Focus()
					}
				})
			}
		}
		if o.OnOpenChange != nil && isOpen != wasOpen {
			o.OnOpenChange(isOpen)
		}
	})

	openLabel := o.OpenLabel
	if openLabel == "" {
		openLabel = locale.M().OpenCalendar
	}

	root.Children(func() {
		spec.suffix = func() {
			trigger = triggerButton(openLabel, open.Get, func() {
				if open.Peek() {
					return
				}
				open.Set(true)
			})
		}
		field, group = dateField(spec, buf)
		if !group.Valid() {
			return
		}
		calendar := func() {
			Calendar(CalendarOptions{
				Label:           o.Label,
				Today:           o.Today,
				Min:             o.Min,
				Max:             o.Max,
				DisabledDates:   o.DisabledDates,
				FirstWeekday:    o.FirstWeekday,
				ShowYearPicker:  o.ShowYearPicker,
				HideYearPicker:  o.HideYearPicker,
				PrevLabel:       o.PrevLabel,
				NextLabel:       o.NextLabel,
				YearPickerLabel: o.YearPickerLabel,
				MonthLabel:      o.MonthLabel,
				WeekdayLabel:    o.WeekdayLabel,
				DayLabel:        o.DayLabel,
				OnChange: func(d time.Time) {
					*value = d
					buf.refresh(d)
					if o.OnChange != nil {
						o.OnChange(d)
					}
					open.Set(false)
				},
				autofocus: true,
			}, state)
		}
		if anchored.Flyout(o.Flyout, group, open, flyoutCalendar(o.Label, o.Placement, calendar)) {
			return
		}
		anchoredPlacement := anchored.Placement(o.Placement, mygoui.SideBottom)
		ui.PopoverBase(group, open, func(panel ui.Element) {
			popoverPanel(panel, o.Placement).Children(func() { calendar() })
			ui.Effect(func() {
				if panel.FocusWithin() {
					inPanel = true
				}
			})
		}, anchoredPlacement)
	})

	if o.Ref != nil {
		field.Ref(o.Ref)
	}
	return root
}

// syncCalendar makes the calendar show the field's value without discarding a
// month the user navigated to for the same value.
func syncCalendar(state *CalendarState, value time.Time) {
	if sameDay(value, state.Value) {
		return
	}
	state.Value = dayStart(value)
	if !value.IsZero() {
		state.Cursor = dayStart(value)
		state.Month = monthStart(value)
	}
	state.Bump()
}

// triggerButton is the calendar icon that opens a picker's popup; it is
// expanded while the popup shows.
func triggerButton(label string, expanded func() bool, onClick func()) ui.Element {
	c := ui.Current()
	size := theme.Scale(24)
	e := ui.ButtonBase().Style(
		s.Width(size),
		s.Height(size),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.NoShrink(true),
		s.Radius(func() float32 { return theme.RadiusScale().Field }),
		s.Overflow(s.Clip),
		s.Cursor(s.CursorPointer),
		style.DynamicBackgroundAttr(func() (normal, hover, pressed s.Color) {
			acc := theme.ColorsFor(c).Accent
			return s.Transparent, acc, acc
		}),
	).FocusRing(true).Label(label).Expanded(expanded)
	if onClick != nil {
		e = e.OnClick(onClick)
	}
	e.Children(func() {
		iconSz := theme.Scale(16)
		ui.Icon(lucide.Calendar()).Style(
			s.Width(iconSz),
			s.Height(iconSz),
			s.TextColor(func() s.Color { return theme.ColorsFor(c).Foreground }),
		)
	})
	return e
}

// flyoutCalendar is the flyout form of a picker's calendar popup.
func flyoutCalendar(label string, place mygoui.Placement, body func()) anchored.FlyoutSpec {
	return anchored.FlyoutSpec{
		Placement: place, Fallback: mygoui.SideBottom, Label: label,
		Body: func() {
			ui.Column().Style(s.Padding(theme.Space(2))).Children(func() { body() })
		},
	}
}

// popoverPanel gives the calendar the coss popover surface and motion.
func popoverPanel(panel ui.Element, place mygoui.Placement) ui.Element {
	anchored.Surface(panel, theme.RadiusScale().LG)
	return panel.Style(
		s.Padding(theme.Space(2)),
		s.Overflow(s.Clip),
		anchored.MotionAttr(anchored.Side(place, mygoui.SideBottom), false),
	)
}
