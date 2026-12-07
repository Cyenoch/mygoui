package date

import (
	"strings"
	"time"

	"github.com/Cyenoch/mygoui/internal/formstyle"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DateFieldOptions configures a date field. The value is caller-owned:
// a nil pointer keeps the committed date in the field itself and reports it
// through OnChange only.
type DateFieldOptions struct {
	Label, Description, Error string
	Required, Invalid         bool
	Disabled, FullWidth       bool

	Value *time.Time
	// Width overrides the 160 DIP default. FullWidth wins over Width.
	Width         float32
	Min, Max      time.Time
	DisabledDates func(time.Time) bool
	// Placeholder shows while the field is empty. Empty uses "YYYY-MM-DD".
	Placeholder string

	Ref      *ui.Element
	OnChange func(time.Time)
}

// DateField renders an ISO 8601 date editor (YYYY-MM-DD) in a COSS-style input
// group. A complete, in-bounds date commits as it is typed; partial text
// stays quiet, and an impossible or out-of-bounds date shows the localized
// invalid message.
func DateField(o DateFieldOptions) ui.Element {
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
		width:         dateFieldWidth(o.Width, o.FullWidth),
		onChange:      o.OnChange,
	}
	buf := newDateBuffer(spec)
	var field ui.Element
	root.Children(func() {
		field, _ = dateField(spec, buf)
	})
	if o.Ref != nil {
		field.Ref(o.Ref)
	}
	return root
}

type fieldSpec struct {
	label, description, error string
	required, invalid         bool
	disabled, fullWidth       bool
}

func buildFormField(spec fieldSpec, bufInvalid func() bool, makeGroup func(invalid func() bool) ui.Element) (ui.Element, ui.Element) {
	c := ui.Current()
	label := spec.label
	if spec.required && label != "" {
		label += " *"
	}
	invalid := func() bool {
		return spec.invalid || (bufInvalid != nil && bufInvalid())
	}
	errorMsg := func() string {
		if !invalid() {
			return ""
		}
		return formstyle.ErrorText(true, spec.error)
	}
	attrs := []s.Attr{
		s.Gap(theme.Space(2)),
		s.MinWidth(0),
		s.FontSize(func() float32 { return theme.ScaleFor(c, theme.Label().Size) }),
		s.FontWeight(s.Weight(theme.WeightNormal)),
		s.TextColor(func() s.Color { return theme.ColorsFor(c).Foreground }),
	}
	if spec.fullWidth {
		attrs = append(attrs, s.Width(s.Fill))
	}
	var group ui.Element
	f := ui.Field(label, func() {
		group = makeGroup(invalid)
	})
	f.Style(attrs...).Disabled(spec.disabled).Invalid(invalid)
	f.Children(func() {
		ui.Show(func() bool { return spec.description != "" && !invalid() }, func() {
			f.DescribedBy(fieldHelpText(c, func() string { return spec.description }, func() s.Color { return theme.ColorsFor(c).Muted }))
		})
		ui.Show(invalid, func() {
			f.ErrorMessage(fieldHelpText(c, errorMsg, func() s.Color { return theme.ColorsFor(c).Danger }).Role(ui.RoleStatus))
		})
	})
	return f.Element, group
}

func fieldHelpText(c *ui.Context, text func() string, color func() s.Color) ui.Element {
	return style.Text(ui.Text(text), theme.XS()).Style(s.TextColor(color))
}

// fieldGroupElement creates the input group row styled with the shared COSS
// input surface and reactive focus/invalid border.
func fieldGroupElement(spec fieldSpec, width float32, hasSuffix bool, invalid, focused func() bool) ui.Element {
	padRight := theme.Space(3)
	if hasSuffix {
		padRight = theme.Space(1)
	}
	attrs := []s.Attr{
		s.MinHeight(theme.Scale(32)),
		s.Align(s.Center),
		s.Padding(0, padRight, 0, theme.Space(3)),
	}
	if width > 0 && !spec.fullWidth {
		attrs = append(attrs, s.Width(width))
	}
	if spec.fullWidth {
		attrs = append(attrs, s.Width(s.Fill))
	}
	e := ui.Row().Style(attrs...)
	return formstyle.SurfaceFocusedFunc(e, focused, invalid, func() bool { return spec.disabled })
}

// fieldInput styles a native text editor as one date-input-group input.
func fieldInput(text *ui.Signal[string], placeholder string) ui.Element {
	ed := ui.TextInputBase(text).Placeholder(placeholder).Style(s.Grow(1), s.MinWidth(0), s.Padding(0))
	return formstyle.Text(ed).FocusRing(false)
}

type dateFieldSpec struct {
	field         fieldSpec
	value         *time.Time
	min, max      time.Time
	disabledDates func(time.Time) bool
	placeholder   string
	loc           *time.Location
	width         float32
	suffix        func()
	onCommit      func(time.Time)
	onChange      func(time.Time)
}

// dateField builds the field and returns it with the input group, which
// DatePicker anchors its popover to.
func dateField(spec dateFieldSpec, buf *dateBuffer) (ui.Element, ui.Element) {
	return buildFormField(spec.field, buf.invalid.Get, func(invalid func() bool) ui.Element {
		return dateGroup(spec, buf, invalid)
	})
}

func dateGroup(spec dateFieldSpec, buf *dateBuffer, invalid func() bool) ui.Element {
	placeholder := spec.placeholder
	if placeholder == "" {
		placeholder = "YYYY-MM-DD"
	}
	var input ui.Element
	group := fieldGroupElement(spec.field, spec.width, spec.suffix != nil, invalid, func() bool {
		return input.Valid() && input.Focused()
	})
	group.Children(func() {
		input = fieldInput(buf.text, placeholder)
		input.OnChange(func() { buf.commit(spec) })
		if spec.suffix != nil {
			spec.suffix()
		}
	})
	return group
}

// dateBuffer is the editable text and the value it was last synchronised with.
// It lives in the component's build state, not in the caller's options.
type dateBuffer struct {
	text      *ui.Signal[string]
	committed time.Time
	invalid   *ui.Signal[bool]
}

func newDateBuffer(spec dateFieldSpec) *dateBuffer {
	return &dateBuffer{
		text:      ui.NewSignal(formatISO(*spec.value)),
		committed: *spec.value,
		invalid:   ui.NewSignal(false),
	}
}

// refresh follows a value changed outside the editor.
func (b *dateBuffer) refresh(value time.Time) {
	if sameDay(value, b.committed) {
		return
	}
	b.text.Set(formatISO(value))
	b.committed = value
	b.invalid.Set(false)
}

// commit parses the text after an edit and reports a complete valid date.
func (b *dateBuffer) commit(spec dateFieldSpec) {
	txt := b.text.Peek()
	if txt == "" {
		b.invalid.Set(false)
		if !b.committed.IsZero() {
			b.committed = time.Time{}
			*spec.value = time.Time{}
			if spec.onCommit != nil {
				spec.onCommit(time.Time{})
			}
			if spec.onChange != nil {
				spec.onChange(time.Time{})
			}
		}
		return
	}
	if len(txt) < len("2006-01-02") {
		// Still typing: partial text is not an error.
		b.invalid.Set(false)
		return
	}
	parsed, ok := parseISO(txt, spec.loc)
	if !ok || outOfBounds(parsed, spec.min, spec.max) ||
		(spec.disabledDates != nil && spec.disabledDates(parsed)) {
		b.invalid.Set(true)
		return
	}
	b.invalid.Set(false)
	if sameDay(parsed, b.committed) {
		return
	}
	b.committed = parsed
	*spec.value = parsed
	if spec.onCommit != nil {
		spec.onCommit(parsed)
	}
	if spec.onChange != nil {
		spec.onChange(parsed)
	}
}

func dateFieldWidth(width float32, full bool) float32 {
	if full {
		return 0
	}
	if width > 0 {
		return theme.Scale(width)
	}
	return theme.Scale(160)
}

func locationOf(value time.Time) *time.Location {
	c := ui.Current()
	if !value.IsZero() {
		return value.Location()
	}
	return c.Now().Location()
}

func formatISO(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format("2006-01-02")
}

func parseISO(text string, loc *time.Location) (time.Time, bool) {
	d, err := time.ParseInLocation("2006-01-02", strings.TrimSpace(text), loc)
	if err != nil {
		return time.Time{}, false
	}
	return dayStart(d), true
}

func outOfBounds(d, min, max time.Time) bool {
	if !min.IsZero() && compareDay(d, min) < 0 {
		return true
	}
	return !max.IsZero() && compareDay(d, max) > 0
}
