package form

import (
	"time"
	"unicode/utf8"

	"github.com/Cyenoch/mygoui/internal/formstyle"
	"github.com/Cyenoch/mygoui/internal/motion"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// OTPState is the caller-owned value of a one-time-code field. Value returns
// the accepted characters; Complete reports whether Value fills Length.
type OTPState struct {
	Initial string

	val       *ui.Signal[string]
	complete  *ui.Signal[bool]
	completed string
}

func (s *OTPState) init() {
	if s.val == nil {
		s.val = ui.NewSignal(s.Initial)
	}
	if s.complete == nil {
		s.complete = ui.NewSignal(false)
	}
}

// Value returns the accepted code.
func (s *OTPState) Value() string {
	s.init()
	return s.val.Get()
}

// SetValue updates the code.
func (s *OTPState) SetValue(v string) {
	s.init()
	s.val.Set(v)
}

// ValueSignal returns the signal backing Value.
func (s *OTPState) ValueSignal() *ui.Signal[string] {
	s.init()
	return s.val
}

// Complete reports whether Value fills Length.
func (s *OTPState) Complete() bool {
	s.init()
	return s.complete.Get()
}

// OTPOptions configures a one-time-code field. Length defaults to 6
// and is capped at 12.
// Filter, when set, decides which characters are accepted; the default keeps
// printable ASCII without spaces. OnComplete runs once each time the value
// reaches Length. OnChange reports changes to the accepted value.
type OTPOptions struct {
	Label, Description, Error string
	AriaLabel                 string
	Variant                   ControlVariant
	Required, Disabled        bool
	ReadOnly, Invalid         bool
	Length                    int
	Filter                    func(rune) bool
	OnChange                  func(value string)
	OnComplete                func(value string)
}

// InputOTP renders one native editor over slot guides. The editor
// keeps native focus, caret, selection and input methods; the guides, values
// and caret are painted from its committed text. Rejecting characters can
// reposition the caret when the native editor receives the filtered value.
func InputOTP(state *OTPState, o OTPOptions) ui.Element {
	// An error message implies the invalid state.
	c := ui.Current()
	o.Invalid = o.Invalid || o.Error != ""
	if state == nil {
		state = &OTPState{}
	}
	length := o.Length
	if length <= 0 {
		length = 6
	}
	if length > 12 {
		length = 12
	}
	filter := o.Filter
	if filter == nil {
		filter = otpPrintableASCII
	}

	if state.val == nil {
		state.val = ui.NewSignal(otpSanitize(state.Initial, length, filter))
	}
	state.init()
	syncCompletion := func(sanitized string) {
		state.complete.Set(utf8.RuneCountInString(sanitized) >= length)
		if state.complete.Peek() {
			state.completed = sanitized
		} else {
			state.completed = ""
		}
	}

	// Keep the caller's value within the field before the editor reads it.
	initial := otpSanitize(state.val.Peek(), length, filter)
	syncCompletion(initial)
	ui.Watch(state.val.Get, func(next, _ string) {
		sanitized := otpSanitize(next, length, filter)
		if sanitized != next {
			state.val.Set(sanitized)
		}
		syncCompletion(sanitized)
	})

	radius := theme.RadiusScale().Field
	slotHeight := theme.Scale(32)
	gap := float32(theme.Space(2))

	build := func() ui.Element {
		container := ui.Row().Style(
			mygostyle.Gap(gap),
			mygostyle.Height(slotHeight),
			mygostyle.Align(mygostyle.Center),
			mygostyle.Width(mygostyle.Fill),
			mygostyle.MinWidth(theme.Scale(float32(length)*32+float32(length-1)*8)),
		)

		var slotShadows []theme.Shadow
		if o.Variant == ControlPrimary {
			// One slice per build, not one per slot.
			slotShadows = theme.FieldShadows(c.Theme().Dark)
		}

		var ed *ui.TextInputElement
		var slots []ui.Element
		repaintSlots := func() {
			for _, sl := range slots {
				if sl.Valid() {
					sl.Repaint()
				}
			}
		}
		container.Children(func() {
			for index := range length {
				slot := ui.Box().Key(index).Style(
					mygostyle.Width(slotHeight),
					mygostyle.Height(slotHeight),
					mygostyle.Align(mygostyle.Center),
					mygostyle.Justify(mygostyle.Center),
					mygostyle.Radius(radius),
					mygostyle.Overflow(mygostyle.Clip),
				)
				if o.Variant == ControlPrimary {
					slot = style.Shadow(slot, slotShadows)
				}
				border := motion.Color(func() mygostyle.Color {
					return formstyle.FieldFaceMode(c.Theme().Dark, false, o.Invalid).Border
				})
				ui.Effect(func() {
					_ = border.Get()
					_ = state.val.Get()
					_ = theme.ColorsFor(c)
					if ed != nil {
						_ = ed.Focused()
					}
					slot.Repaint()
				})
				charAt := func() string {
					cur := 0
					for _, r := range state.val.Get() {
						if cur == index {
							return string(r)
						}
						cur++
					}
					return ""
				}
				slot.Draw(func(p *ui.Painter, r ui.Rect) {
					t := theme.ColorsFor(c)
					focusedNow := ed != nil && ed.Valid() && ed.Focused()
					var selStart, selEnd int
					activeIndex := -1
					if focusedNow {
						selStart, selEnd = ed.TextSelection()
						activeIndex = min(selEnd, length-1)
					}
					active := focusedNow && index == activeIndex
					face := formstyle.FieldFaceMode(c.Theme().Dark, false, o.Invalid)
					face.Border = border.Peek()
					if active {
						face = formstyle.FieldFaceMode(c.Theme().Dark, true, o.Invalid)
					}
					if selStart != selEnd && index >= selStart && index < selEnd {
						face.Fill = t.Selection
					}
					p.Fill(r, face.Fill, radius)
					p.Border(r, face.Border, theme.Hairline, radius)
					if active {
						formstyle.FieldRing(p, r, radius, face.Ring)
						if charAt() == "" {
							// Blink at 500 ms a phase, but repaint only at the
							// boundary instead of at every display frame.
							visible := true
							if !p.ReduceMotion() {
								const phase = 500
								now := p.Now().UnixMilli()
								left := now % phase
								visible = left < phase/2
								p.RepaintAfter(time.Duration(phase-left) * time.Millisecond)
							}
							if visible {
								w := theme.ScaleFor(c, 2)
								h := theme.ScaleFor(c, 16)
								p.Fill(ui.Rect{
									X: r.X + (r.W-w)/2,
									Y: r.Y + (r.H-h)/2,
									W: w,
									H: h,
								}, t.FieldPlaceholder, w/2)
							}
						}
					}
				})
				slot.Children(func() {
					ui.Show(func() bool { return charAt() != "" }, func() {
						style.Text(ui.Text(charAt), theme.SM()).Style(
							mygostyle.FontWeight(mygostyle.Weight(theme.WeightMedium)),
							mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).FieldForeground }),
							mygostyle.LetterSpacing(theme.Scale(-0.27)),
						)
					})
				})
				slots = append(slots, slot)
			}

			previous := state.val.Peek()
			ed = ui.TextInputBase(state.val)
			if o.Filter == nil {
				ed.Keyboard(ui.KeyboardASCII)
			}
			if o.ReadOnly {
				ed.ReadOnly(true)
			}
			ed.OnChange(func() {
				sanitized := otpSanitize(state.val.Peek(), length, filter)
				if sanitized != state.val.Peek() {
					state.val.Set(sanitized)
				}
				state.complete.Set(utf8.RuneCountInString(sanitized) >= length)
				if state.complete.Peek() {
					if state.completed != sanitized {
						state.completed = sanitized
						if o.OnComplete != nil {
							o.OnComplete(sanitized)
						}
					}
				} else {
					state.completed = ""
				}
				if sanitized != previous {
					previous = sanitized
					if o.OnChange != nil {
						o.OnChange(sanitized)
					}
				}
				repaintSlots()
			})
			name := inputAccessibleName(o.Label, o.AriaLabel, "")
			if name == "" {
				name = locale.M().VerificationCode
			}
			edEl := ed.Element.Style(
				mygostyle.Position(mygostyle.Absolute),
				mygostyle.Left(0), mygostyle.Top(0), mygostyle.Right(0), mygostyle.Bottom(0),
				mygostyle.Padding(0),
				mygostyle.Opacity(0),
			).Label(name)
			edEl.OnKey(func(ui.KeyEvent) bool {
				repaintSlots()
				return false
			})
			edEl.OnPointer(func(ui.PointerEvent) {
				repaintSlots()
			})
		})
		if o.Disabled {
			container = style.Disabled(container, true)
		}
		return container
	}

	fieldOptions := InputOptions{
		Label:       o.Label,
		Description: o.Description,
		Error:       o.Error,
		Required:    o.Required,
		Disabled:    o.Disabled,
		Invalid:     o.Invalid,
	}
	if !inputNeedsField(fieldOptions) {
		return build()
	}
	return inputField(fieldOptions, true, func() { build() })
}

// otpPrintableASCII keeps the characters a one-time code can hold: visible
// ASCII, without spaces or control characters.
func otpPrintableASCII(r rune) bool { return r >= 0x21 && r <= 0x7e }

// otpSanitize filters s and keeps at most length accepted runes. A value that
// already satisfies the filter and the length is returned untouched, so the
// steady state of a field does not allocate on every build.
func otpSanitize(s string, length int, filter func(rune) bool) string {
	n := 0
	clean := true
	for _, r := range s {
		if !filter(r) {
			clean = false
			continue
		}
		n++
		if n > length {
			clean = false
		}
	}
	if clean {
		return s
	}
	out := make([]rune, 0, min(n, length))
	for _, r := range s {
		if filter(r) {
			if len(out) == length {
				break
			}
			out = append(out, r)
		}
	}
	return string(out)
}
