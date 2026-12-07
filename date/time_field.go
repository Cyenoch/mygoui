package date

import (
	"strings"
	"time"

	"github.com/Cyenoch/mygoui/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TimeFieldState is the caller-owned time of day shown by a TimeField. Only
// the clock fields matter; the date part is preserved so the value can be
// stored back into a full timestamp, and is otherwise ignored.
type TimeFieldState struct {
	Value time.Time
	ver   *ui.Signal[uint64]
}

func (s *TimeFieldState) ensure() {
	if s != nil && s.ver == nil {
		s.ver = ui.NewSignal[uint64](0)
	}
}

func (s *TimeFieldState) watch() {
	if s != nil {
		s.ensure()
		_ = s.ver.Get()
	}
}

// Bump notifies reactive observers after a caller mutates Value directly.
func (s *TimeFieldState) Bump() {
	if s != nil {
		s.ensure()
		s.ver.Update(func(n uint64) uint64 { return n + 1 })
	}
}

// Selected returns the time value reactively.
func (s *TimeFieldState) Selected() time.Time {
	if s == nil {
		return time.Time{}
	}
	s.watch()
	return s.Value
}

// TimeFieldOptions configures a time field. The editor is ISO 8601
// HH:MM by default, or hh:mm AM/PM when Hour12 is set.
type TimeFieldOptions struct {
	Label, Description, Error string
	Required, Invalid         bool
	Disabled, FullWidth       bool

	// Width overrides the 104 DIP default. FullWidth wins over Width.
	Width      float32
	Hour12     bool
	Hour12Func func() bool
	// Placeholder shows while the field is empty. Empty uses "HH:MM", or
	// "hh:mm AM" with Hour12.
	Placeholder string
	// PlaceholderFunc optionally resolves the placeholder dynamically.
	PlaceholderFunc func() string
	// Min and Max bound the time as offsets from midnight, inclusive; zero
	// leaves that end open. Step is the interval a time must fall on, counted
	// from Min (or midnight); zero accepts any minute. A time outside them is
	// invalid and is not committed.
	Min, Max, Step time.Duration

	Ref      *ui.Element
	OnChange func(time.Time)
}

// TimeField renders a COSS-style time field. A complete time commits as it is
// typed, keeping the date of the state's value (or today's date when it holds
// none). A nil state uses a component-local copy.
func TimeField(o TimeFieldOptions, st *TimeFieldState) ui.Element {
	// An error message implies the invalid state.
	c := ui.Current()
	o.Invalid = o.Invalid || o.Error != ""
	if c == nil {
		return ui.Element{}
	}
	rootAttrs := []style.Attr{style.MinWidth(0)}
	if o.FullWidth {
		rootAttrs = append(rootAttrs, style.Width(style.Fill))
	}
	root := ui.Box().Style(rootAttrs...)
	state := st
	if state == nil {
		state = &TimeFieldState{}
	}
	state.ensure()
	width := o.Width
	if width == 0 {
		width = 104
	}
	width = theme.Scale(width)
	loc := c.Now().Location()
	if !state.Value.IsZero() {
		loc = state.Value.Location()
	}
	hour12 := func() bool {
		if o.Hour12Func != nil {
			return o.Hour12Func()
		}
		return o.Hour12
	}
	placeholder := func() string {
		if o.PlaceholderFunc != nil {
			if p := o.PlaceholderFunc(); p != "" {
				return p
			}
		}
		if o.Placeholder != "" {
			return o.Placeholder
		}
		if hour12() {
			return "hh:mm AM"
		}
		return "HH:MM"
	}
	spec := timeFieldSpec{
		field: fieldSpec{
			label:       o.Label,
			description: o.Description,
			error:       o.Error,
			required:    o.Required,
			invalid:     o.Invalid,
			disabled:    o.Disabled,
			fullWidth:   o.FullWidth,
		},
		state:       state,
		hour12:      hour12,
		placeholder: placeholder,
		width:       width,
		loc:         loc,
		now:         c.Now(),
		min:         o.Min,
		max:         o.Max,
		step:        o.Step,
		onChange:    o.OnChange,
	}
	buf := newTimeBuffer(spec)

	var field ui.Element
	root.Children(func() {
		field = timeField(spec, buf)
	})
	if o.Ref != nil {
		field.Ref(o.Ref)
	}
	return root
}

type timeFieldSpec struct {
	field       fieldSpec
	state       *TimeFieldState
	hour12      func() bool
	placeholder func() string
	width       float32
	loc         *time.Location
	now         time.Time
	min, max    time.Duration
	step        time.Duration
	onChange    func(time.Time)
}

// accepts reports whether a time of day, as an offset from midnight, lies
// within Min and Max and on the step.
func (s timeFieldSpec) accepts(clock time.Duration) bool {
	if s.min > 0 && clock < s.min || s.max > 0 && clock > s.max {
		return false
	}
	return s.step <= 0 || (clock-s.min)%s.step == 0
}

func timeField(spec timeFieldSpec, buf *timeBuffer) ui.Element {
	field, _ := buildFormField(spec.field, buf.invalid.Get, func(invalid func() bool) ui.Element {
		var input ui.Element
		group := fieldGroupElement(spec.field, spec.width, false, invalid, func() bool {
			return input.Valid() && input.Focused()
		})
		group.Children(func() {
			input = fieldInput(buf.text, spec.placeholder())
			ui.Watch(spec.hour12, func(h12, prev bool) {
				if h12 != prev {
					buf.refresh(spec.state.Value, h12)
				}
			})
			input.OnChange(func() { buf.commit(spec) })
		})
		return group
	})
	return field
}

type timeBuffer struct {
	text      *ui.Signal[string]
	committed time.Time
	invalid   *ui.Signal[bool]
	hour12    bool
}

func newTimeBuffer(spec timeFieldSpec) *timeBuffer {
	h12 := spec.hour12()
	return &timeBuffer{
		text:      ui.NewSignal(formatClock(spec.state.Value, h12)),
		committed: spec.state.Value,
		invalid:   ui.NewSignal(false),
		hour12:    h12,
	}
}

func (b *timeBuffer) refresh(value time.Time, hour12 bool) {
	if sameClock(value, b.committed) && hour12 == b.hour12 {
		return
	}
	b.text.Set(formatClock(value, hour12))
	b.committed = value
	b.invalid.Set(false)
	b.hour12 = hour12
}

func (b *timeBuffer) commit(spec timeFieldSpec) {
	h12 := spec.hour12()
	txt := b.text.Peek()
	if txt == "" {
		b.invalid.Set(false)
		if !b.committed.IsZero() {
			b.committed = time.Time{}
			spec.state.Value = time.Time{}
			spec.state.Bump()
			if spec.onChange != nil {
				spec.onChange(time.Time{})
			}
		}
		return
	}
	hour, minute, ok := parseClock(txt, h12)
	if !ok || !spec.accepts(time.Duration(hour)*time.Hour+time.Duration(minute)*time.Minute) {
		b.invalid.Set(true)
		return
	}
	b.invalid.Set(false)
	y, m, d := spec.state.Value.Date()
	if spec.state.Value.IsZero() {
		y, m, d = spec.now.Date()
	}
	next := time.Date(y, m, d, hour, minute, 0, 0, spec.loc)
	if sameClock(next, b.committed) {
		return
	}
	b.committed = next
	spec.state.Value = next
	spec.state.Bump()
	if spec.onChange != nil {
		spec.onChange(next)
	}
}

func formatClock(t time.Time, hour12 bool) string {
	if t.IsZero() {
		return ""
	}
	if hour12 {
		return t.Format("03:04 PM")
	}
	return t.Format("15:04")
}

func parseClock(text string, hour12 bool) (int, int, bool) {
	text = strings.TrimSpace(text)
	if text == "" {
		return 0, 0, false
	}
	if hour12 {
		text = strings.ToUpper(text)
		for _, layout := range [...]string{"03:04 PM", "3:04 PM"} {
			if t, err := time.Parse(layout, text); err == nil {
				return t.Hour(), t.Minute(), true
			}
		}
		return 0, 0, false
	}
	t, err := time.Parse("15:04", text)
	if err != nil {
		return 0, 0, false
	}
	return t.Hour(), t.Minute(), true
}

func sameClock(a, b time.Time) bool {
	if a.IsZero() || b.IsZero() {
		return a.IsZero() && b.IsZero()
	}
	ah, am, _ := a.Clock()
	bh, bm, _ := b.Clock()
	return ah == bh && am == bm
}
