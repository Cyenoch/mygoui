package form

import (
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NumberFieldState is the caller-owned value of a number field.
// Value and Text return the live signal-backed value and text; SetValue
// updates Value reactively. Zero values are valid before first use.
type NumberFieldState struct {
	Initial float64

	val         *ui.Signal[float64]
	text        *ui.Signal[string]
	handle      ui.Element
	initialized bool
}

func (s *NumberFieldState) init() {
	if s.val == nil {
		s.val = ui.NewSignal(s.Initial)
	}
	if s.text == nil {
		s.text = ui.NewSignal("")
	}
}

// Value returns the committed number.
func (s *NumberFieldState) Value() float64 {
	s.init()
	return s.val.Get()
}

// SetValue updates the committed number.
func (s *NumberFieldState) SetValue(v float64) {
	s.init()
	s.val.Set(v)
}

// ValueSignal returns the signal backing the committed number.
func (s *NumberFieldState) ValueSignal() *ui.Signal[float64] {
	s.init()
	return s.val
}

// Text returns the editor's current text.
func (s *NumberFieldState) Text() string {
	s.init()
	return s.text.Get()
}

// Focus gives keyboard focus to the number editor.
func (s *NumberFieldState) Focus() bool {
	if !s.handle.Valid() {
		return false
	}
	s.handle.Focus()
	return true
}

// NumberFieldOptions configures a number field. Min and Max are nil when
// unbounded; Step defaults to 1. Format replaces the default display, which is
// rounded to the step's decimals.
type NumberFieldOptions struct {
	Label, Description, Error string
	Placeholder               string
	AriaLabel                 string
	Variant                   ControlVariant
	Required, Disabled        bool
	ReadOnly, Invalid         bool
	FullWidth                 bool
	Min, Max                  *float64
	Step                      float64
	Format                    func(float64) string
	OnChange                  func()
}

// numberStep normalizes a step option.
func numberStep(step float64) float64 {
	step = math.Abs(step)
	if step == 0 || math.IsNaN(step) || math.IsInf(step, 0) {
		return 1
	}
	return step
}

// numberDecimals returns the decimals a step needs to be shown exactly.
func numberDecimals(step float64) int {
	s := strconv.FormatFloat(step, 'f', -1, 64)
	if i := strings.IndexByte(s, '.'); i >= 0 {
		return len(s) - i - 1
	}
	return 0
}

// numberRound rounds v to the step's decimals, avoiding binary residue such as
// 0.30000000000000004.
func numberRound(v, step float64) float64 {
	decimals := numberDecimals(step)
	if decimals <= 0 {
		return math.Round(v)
	}
	p := math.Pow(10, float64(decimals))
	return math.Round(v*p) / p
}

// numberFormatValue renders v without locale formatting.
func numberFormatValue(v float64, step float64, format func(float64) string) string {
	v = numberRound(v, step)
	if format != nil {
		return format(v)
	}
	return strconv.FormatFloat(v, 'f', numberDecimals(step), 64)
}

// numberBounds resolves the optional bounds into a usable range.
func numberBounds(o NumberFieldOptions) (lo, hi float64) {
	lo, hi = -math.MaxFloat64, math.MaxFloat64
	if o.Min != nil {
		lo = *o.Min
	}
	if o.Max != nil {
		hi = *o.Max
	}
	if hi < lo {
		lo, hi = hi, lo
	}
	return lo, hi
}

// numberClamp keeps v inside the bounds.
func numberClamp(v, lo, hi float64) float64 {
	switch {
	case v < lo:
		return lo
	case v > hi:
		return hi
	}
	return v
}

// numberParse reads typed text as a finite number.
func numberParse(text string) (float64, bool) {
	v, err := strconv.ParseFloat(strings.TrimSpace(text), 64)
	return v, err == nil && !math.IsNaN(v) && !math.IsInf(v, 0)
}

// numberHold tracks whether a stepper press is held and whether it already stepped.
type numberHold struct {
	start   time.Time
	holding bool
	// stepped marks a press that stepped, so its click does not step again.
	stepped bool
}

// The stepper repeats as AppKit's does: once on press, then every
// numberRepeat after numberRepeatDelay.
const (
	numberRepeatDelay = 400 * time.Millisecond
	numberRepeat      = 80 * time.Millisecond
)

// NumberField renders a native numeric editor between increment and decrement
// buttons. Typing reports each finite in-range number; Enter and leaving the
// field commit the text, clamping out-of-range numbers and returning invalid
// text to the last value.
func NumberField(state *NumberFieldState, o NumberFieldOptions) ui.Element {
	// An error message implies the invalid state.
	c := ui.Current()
	o.Invalid = o.Invalid || o.Error != ""
	if state == nil {
		state = &NumberFieldState{}
	}
	step := numberStep(o.Step)
	lo, hi := numberBounds(o)
	format := func(v float64) string { return numberFormatValue(v, step, o.Format) }
	if !state.initialized {
		initial := state.Initial
		if state.val != nil {
			initial = state.val.Peek()
		}
		v := numberRound(numberClamp(initial, lo, hi), step)
		if state.val == nil {
			state.val = ui.NewSignal(v)
		}
		if state.text == nil {
			state.text = ui.NewSignal(format(v))
		}
		state.initialized = true
	}
	state.init()

	apply := func(v float64) {
		v = numberRound(numberClamp(v, lo, hi), step)
		changed := v != state.val.Peek()
		state.val.Set(v)
		state.text.Set(format(v))
		if changed && o.OnChange != nil {
			o.OnChange()
		}
	}
	commit := func() {
		if v, ok := numberParse(state.text.Peek()); ok {
			apply(v)
		} else {
			state.text.Set(format(state.val.Peek()))
		}
	}
	// Steps start from the typed number, so typing and stepping compose.
	stepBy := func(delta float64) {
		from := state.val.Peek()
		if v, ok := numberParse(state.text.Peek()); ok {
			from = v
		}
		apply(from + delta)
	}

	ui.Watch(state.val.Get, func(next, _ float64) {
		clamped := numberRound(numberClamp(next, lo, hi), step)
		if clamped != next {
			state.val.Set(clamped)
		}
		formatted := format(clamped)
		if state.text.Peek() != formatted {
			state.text.Set(formatted)
		}
	})

	height := theme.Scale(32)
	buttonWidth := theme.Scale(36)

	build := func() ui.Element {
		attrs := []mygostyle.Attr{
			mygostyle.Columns(mygostyle.Tracks(mygostyle.Fixed(buttonWidth), mygostyle.Fr(1), mygostyle.Fixed(buttonWidth))),
			mygostyle.Align(mygostyle.Center),
			mygostyle.MinHeight(height),
			mygostyle.NoShrink(true),
		}
		if o.FullWidth {
			attrs = append(attrs, mygostyle.Width(mygostyle.Fill))
		} else {
			attrs = append(attrs, mygostyle.MinWidth(theme.Scale(inputDefaultWidth)))
		}
		row := ui.Box().Style(attrs...)
		row = fieldSurface(row, o.Variant, o.Invalid, o.Disabled)

		row.Children(func() {
			// Grid children keep visual columns via ColumnStart while building the
			// editor first so Field labels name and focus the editor instead of
			// the decrement stepper.
			button := func(label string, icon *ui.SVG, col int, delta float64, atBound func() bool) {
				b := ui.ButtonBase().Style(
					mygostyle.ColumnStart(col),
					mygostyle.RowStart(1),
					mygostyle.Width(buttonWidth),
					mygostyle.Height(height),
					mygostyle.Align(mygostyle.Center),
					mygostyle.Justify(mygostyle.Center),
					mygostyle.NoShrink(true),
					mygostyle.Padding(0),
					mygostyle.Radius(0),
					mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).FieldForeground }),
				).FocusRing(false).Label(label).Tooltip(label).
					TabStop(false).KeepFocus()
				blocked := func() bool { return o.Disabled || o.ReadOnly || atBound() }
				b = b.Disabled(blocked).Style(style.DynamicBackgroundAttr(func() (normal, hover, pressed mygostyle.Color) {
					acc := theme.ColorsFor(c).Accent
					return mygostyle.Transparent, acc, acc
				}))
				b.Children(func() {
					glyph := theme.Scale(theme.IconMD)
					ui.Icon(icon).Style(mygostyle.Width(glyph), mygostyle.Height(glyph), mygostyle.NoShrink(true))
				})
				var hold numberHold
				var cancel func()
				stopHold := func() {
					hold.holding = false
					if cancel != nil {
						cancel()
						cancel = nil
					}
				}
				ui.OnCleanup(stopHold)
				var schedule func(time.Duration)
				schedule = func(delay time.Duration) {
					cancel = c.After(delay, func() {
						if !hold.holding || blocked() {
							stopHold()
							return
						}
						stepBy(delta)
						schedule(numberRepeat)
					})
				}
				b.OnPointer(func(ev ui.PointerEvent) {
					switch ev.Kind {
					case ui.PointerPress:
						if ev.Button != 0 || blocked() {
							return
						}
						stopHold()
						hold = numberHold{start: c.Now(), holding: true, stepped: true}
						if !state.handle.Focused() {
							state.handle.Focus()
						}
						stepBy(delta)
						schedule(numberRepeatDelay)
					case ui.PointerRelease, ui.PointerCancel:
						stopHold()
					}
				})
				// A click without a press comes from assistive technology.
				b.OnClick(func() {
					if blocked() {
						return
					}
					if hold.stepped {
						hold.stepped = false
						return
					}
					stepBy(delta)
				})
			}

			ed := ui.TextInputBase(state.text)
			if o.Placeholder != "" {
				ed.Placeholder(o.Placeholder)
			}
			if !o.Disabled && !o.ReadOnly {
				ed.OnChange(func() {
					v, ok := numberParse(state.text.Peek())
					if !ok || v < lo || v > hi {
						return
					}
					if v = numberRound(v, step); v != state.val.Peek() {
						state.val.Set(v)
						if o.OnChange != nil {
							o.OnChange()
						}
					}
				})
				ed.OnSubmit(commit)
				ed.OnTextKey(func(k ui.TextKey) bool {
					switch k.Key {
					case ui.KeyUp:
						stepBy(step)
					case ui.KeyDown:
						stepBy(-step)
					case ui.KeyPageUp:
						stepBy(10 * step)
					case ui.KeyPageDown:
						stepBy(-10 * step)
					default:
						return false
					}
					k.SetText(state.text.Peek())
					return true
				})
			}
			editor := fieldText(ed.Element).Ref(&state.handle).Style(
				mygostyle.ColumnStart(2),
				mygostyle.RowStart(1),
				mygostyle.MinWidth(0),
				mygostyle.TextAlign(mygostyle.Center),
				mygostyle.Padding(theme.Scale(5), theme.Space(3), theme.Scale(5), theme.Space(3)),
				mygostyle.FontFeatures("tnum"),
			)
			if name := inputAccessibleName(o.Label, o.AriaLabel, o.Placeholder); name != "" {
				editor.Label(name)
			}
			if o.ReadOnly {
				ed.ReadOnly(true)
			}
			if o.Min != nil || o.Max != nil {
				editor.Range(lo, hi, state.val.Get)
			}
			if !o.Disabled && !o.ReadOnly {
				editor.OnFocusLeave(commit)
			}

			button(locale.M().Decrease, lucide.Minus(), 1, -step, func() bool { return state.val.Get() <= lo })
			button(locale.M().Increase, lucide.Plus(), 3, step, func() bool { return state.val.Get() >= hi })
		})

		return row
	}

	fieldOptions := InputOptions{
		Label:       o.Label,
		Description: o.Description,
		Error:       o.Error,
		Required:    o.Required,
		Disabled:    o.Disabled,
		Invalid:     o.Invalid,
		FullWidth:   o.FullWidth,
	}
	if !inputNeedsField(fieldOptions) {
		return build()
	}
	return inputField(fieldOptions, true, func() { build() })
}
