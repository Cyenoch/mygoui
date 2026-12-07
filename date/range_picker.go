package date

import (
	"time"

	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/internal/anchored"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DateRangePickerOptions configures a range field with a popup range calendar.
// Label names the field and both calendar grids.
type DateRangePickerOptions struct {
	Label, Description, Error string
	Required, Invalid         bool
	Disabled, FullWidth       bool

	Value *DateRange
	// Width overrides the 264 DIP default. FullWidth wins over Width.
	Width float32

	Min, Max      time.Time
	DisabledDates func(time.Time) bool
	FirstWeekday  time.Weekday
	Today         time.Time
	// StartPlaceholder and EndPlaceholder default to "YYYY-MM-DD".
	StartPlaceholder, EndPlaceholder string
	// StartLabel and EndLabel name the two editors. They default to "Start
	// date" and "End date".
	StartLabel, EndLabel string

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

	// State holds the range calendar's selection and view. The picker syncs
	// State.Value from Value while no endpoint is pending.
	State *RangeCalendarState
	// Open is the popup state. Nil keeps it in the component.
	Open      *ui.Signal[bool]
	OpenLabel string
	Placement mygoui.Placement
	// Flyout opens the calendar as a native flyout of the host's window.
	Flyout *mygoui.FlyoutHost

	Ref          *ui.Element
	OnChange     func(DateRange)
	OnOpenChange func(bool)
}

// DateRangePicker renders two ISO date editors and a popup range calendar.
// Completing the range commits it to Value, reports OnChange and closes the
// popup. Editing the text commits an ordered range once both endpoints are
// valid.
func DateRangePicker(o DateRangePickerOptions) ui.Element {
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
		value = new(DateRange)
	}
	open := o.Open
	if open == nil {
		open = ui.NewSignal(false)
	}
	state := o.State
	if state == nil {
		state = &RangeCalendarState{}
	}
	state.ensure()
	if state.Anchor.IsZero() {
		syncRangeCalendar(state, *value)
	}

	width := o.Width
	if width == 0 {
		width = 264
	}
	width = theme.Scale(width)
	spec := rangeFieldSpec{
		field: fieldSpec{
			label:       o.Label,
			description: o.Description,
			error:       o.Error,
			required:    o.Required,
			invalid:     o.Invalid,
			disabled:    o.Disabled,
			fullWidth:   o.FullWidth,
		},
		value:            value,
		min:              o.Min,
		max:              o.Max,
		disabledDates:    o.DisabledDates,
		startPlaceholder: o.StartPlaceholder,
		endPlaceholder:   o.EndPlaceholder,
		startLabel:       o.StartLabel,
		endLabel:         o.EndLabel,
		loc:              locationOf(value.Start),
		width:            width,
		onCommit:         func(r DateRange) { syncRangeCalendar(state, r) },
		onChange:         o.OnChange,
	}
	buf := newRangeBuffer(spec)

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
		field, group = rangeField(spec, buf)
		if !group.Valid() {
			return
		}
		calendar := func() {
			RangeCalendar(RangeCalendarOptions{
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
				autofocus:       true,
				OnChange: func(r DateRange) {
					*value = r
					buf.refresh(r)
					if o.OnChange != nil {
						o.OnChange(r)
					}
					open.Set(false)
				},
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

func syncRangeCalendar(state *RangeCalendarState, value DateRange) {
	next := value.Ordered()
	if sameRange(next, state.Value) {
		return
	}
	state.Value = next
	if !next.Start.IsZero() {
		state.Cursor = dayStart(next.Start)
		state.Month = monthStart(next.Start)
	}
	state.Bump()
}

type rangeFieldSpec struct {
	field            fieldSpec
	value            *DateRange
	min, max         time.Time
	disabledDates    func(time.Time) bool
	startPlaceholder string
	endPlaceholder   string
	startLabel       string
	endLabel         string
	loc              *time.Location
	width            float32
	suffix           func()
	onCommit         func(DateRange)
	onChange         func(DateRange)
}

func rangeField(spec rangeFieldSpec, buf *rangeBuffer) (ui.Element, ui.Element) {
	return buildFormField(spec.field, buf.invalid, func(invalid func() bool) ui.Element {
		return rangeGroup(spec, buf, invalid)
	})
}

func rangeGroup(spec rangeFieldSpec, buf *rangeBuffer, invalid func() bool) ui.Element {
	c := ui.Current()
	startPlaceholder, endPlaceholder := spec.startPlaceholder, spec.endPlaceholder
	if startPlaceholder == "" {
		startPlaceholder = "YYYY-MM-DD"
	}
	if endPlaceholder == "" {
		endPlaceholder = "YYYY-MM-DD"
	}
	startLabel, endLabel := spec.startLabel, spec.endLabel
	if startLabel == "" {
		startLabel = locale.M().StartDate
	}
	if endLabel == "" {
		endLabel = locale.M().EndDate
	}
	var start, end ui.Element
	group := fieldGroupElement(spec.field, spec.width, spec.suffix != nil, invalid, func() bool {
		return (start.Valid() && start.Focused()) || (end.Valid() && end.Focused())
	})
	group.Children(func() {
		start = fieldInput(buf.startText, startPlaceholder)
		start.Label(startLabel)
		start.OnChange(func() { buf.commit(spec) })

		style.Text(ui.Text("–"), theme.SM()).Style(
			s.TextColor(func() s.Color { return theme.ColorsFor(c).FieldPlaceholder }),
			s.Padding(0, theme.Space(1), 0, theme.Space(1)),
			s.NoShrink(true),
		)

		end = fieldInput(buf.endText, endPlaceholder)
		end.Label(endLabel)
		end.OnChange(func() { buf.commit(spec) })

		if spec.suffix != nil {
			spec.suffix()
		}
	})
	return group
}

// rangeBuffer is the editable text of both endpoints and the range it was
// last synchronised with.
type rangeBuffer struct {
	startText, endText       *ui.Signal[string]
	committed                DateRange
	invalidStart, invalidEnd *ui.Signal[bool]
}

func (b *rangeBuffer) invalid() bool {
	return b.invalidStart.Get() || b.invalidEnd.Get()
}

func newRangeBuffer(spec rangeFieldSpec) *rangeBuffer {
	v := spec.value.Ordered()
	return &rangeBuffer{
		startText:    ui.NewSignal(formatISO(v.Start)),
		endText:      ui.NewSignal(formatISO(v.End)),
		committed:    v,
		invalidStart: ui.NewSignal(false),
		invalidEnd:   ui.NewSignal(false),
	}
}

func (b *rangeBuffer) refresh(value DateRange) {
	next := value.Ordered()
	if sameRange(next, b.committed) {
		return
	}
	b.startText.Set(formatISO(next.Start))
	b.endText.Set(formatISO(next.End))
	b.committed = next
	b.invalidStart.Set(false)
	b.invalidEnd.Set(false)
}

// commit parses both endpoints after an edit. An incomplete range stays quiet;
// a complete one is ordered, stored and reported.
func (b *rangeBuffer) commit(spec rangeFieldSpec) {
	startStr := b.startText.Peek()
	endStr := b.endText.Peek()
	start, startOK := parseEndpoint(startStr, spec.loc, spec.min, spec.max, spec.disabledDates)
	end, endOK := parseEndpoint(endStr, spec.loc, spec.min, spec.max, spec.disabledDates)
	startPartial := startStr != "" && len(startStr) < len("2006-01-02")
	endPartial := endStr != "" && len(endStr) < len("2006-01-02")
	b.invalidStart.Set(!startOK && !startPartial)
	b.invalidEnd.Set(!endOK && !endPartial)
	if startPartial || endPartial {
		return
	}

	switch {
	case startStr == "" && endStr == "":
		if !b.committed.Empty() {
			b.committed = DateRange{}
			*spec.value = DateRange{}
			if spec.onCommit != nil {
				spec.onCommit(DateRange{})
			}
			if spec.onChange != nil {
				spec.onChange(DateRange{})
			}
		}
		return
	case startStr == "" || endStr == "":
		// One endpoint is still empty: wait for the other.
		return
	case !startOK || !endOK:
		return
	}
	next := DateRange{Start: start, End: end}.Ordered()
	b.startText.Set(formatISO(next.Start))
	b.endText.Set(formatISO(next.End))
	if sameRange(next, b.committed) {
		return
	}
	b.committed = next
	*spec.value = next
	if spec.onCommit != nil {
		spec.onCommit(next)
	}
	if spec.onChange != nil {
		spec.onChange(next)
	}
}

// parseEndpoint parses one ISO endpoint. Empty text is not an error; an
// impossible, out-of-bounds or disabled date is.
func parseEndpoint(text string, loc *time.Location, min, max time.Time, disabled func(time.Time) bool) (time.Time, bool) {
	if text == "" {
		return time.Time{}, true
	}
	if len(text) < len("2006-01-02") {
		return time.Time{}, false
	}
	d, ok := parseISO(text, loc)
	if !ok || outOfBounds(d, min, max) || (disabled != nil && disabled(d)) {
		return time.Time{}, false
	}
	return d, true
}

func sameRange(a, b DateRange) bool {
	return sameDay(a.Start, b.Start) && sameDay(a.End, b.End)
}
