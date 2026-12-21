package headless

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
)

// OTPValidation selects which characters an OTPField accepts.
type OTPValidation uint8

const (
	// OTPValidationNumeric accepts ASCII digits 0-9.
	OTPValidationNumeric OTPValidation = iota
	// OTPValidationAlpha accepts ASCII letters A-Z and a-z.
	OTPValidationAlpha
	// OTPValidationAlphanumeric accepts ASCII letters and digits.
	OTPValidationAlphanumeric
	// OTPValidationNone accepts any non-whitespace character.
	OTPValidationNone
)

// OTPFieldOptions configures optional behavior for OTPField.
type OTPFieldOptions struct {
	// Validation selects allowed character classes. Defaults to numeric.
	Validation OTPValidation
	// Normalize optionally transforms the value after whitespace removal and
	// validation filtering. It must be idempotent.
	Normalize func(string) string
	// Mask hides entered characters while true.
	Mask *ui.Signal[bool]
	// ReadOnly prevents user edits while allowing selection and copy.
	ReadOnly *ui.Signal[bool]
	// OnComplete runs when all slots become filled, or when a complete value
	// is pasted into the field.
	OnComplete func(string)
	// OnInvalid runs with the attempted raw string when input contains
	// characters rejected by validation or normalization.
	OnInvalid func(string)
}

// OTPFieldParts groups unstyled, composable parts for a one-time passcode input.
type OTPFieldParts struct {
	Root ui.Element
	st   *otpFieldState
}

type otpFieldState struct {
	root       ui.Element
	value      *ui.Signal[string]
	length     int
	validation OTPValidation
	normalize  func(string) string
	mask       *ui.Signal[bool]
	readOnly   *ui.Signal[bool]
	onComplete func(string)
	onInvalid  func(string)
	slotSigs   []*ui.Signal[string]
	slotEls    []*ui.TextInputElement
}

// OTPField returns unstyled parts for a multi-slot one-time passcode editing
// value across length slots.
func OTPField(value *ui.Signal[string], length int, opts ...OTPFieldOptions) OTPFieldParts {
	if value == nil {
		panic("headless.OTPField: nil value signal")
	}
	if len(opts) > 1 {
		panic("headless.OTPField: expected at most one OTPFieldOptions")
	}
	if length < 1 {
		panic("headless.OTPField: length must be >= 1")
	}
	var o OTPFieldOptions
	if len(opts) == 1 {
		o = opts[0]
	}
	slotSigs := make([]*ui.Signal[string], length)
	for i := range slotSigs {
		slotSigs[i] = ui.NewSignal("")
	}
	st := &otpFieldState{
		value:      value,
		length:     length,
		validation: o.Validation,
		normalize:  o.Normalize,
		mask:       o.Mask,
		readOnly:   o.ReadOnly,
		onComplete: o.OnComplete,
		onInvalid:  o.OnInvalid,
		slotSigs:   slotSigs,
		slotEls:    make([]*ui.TextInputElement, length),
	}
	// Own the watch at the root so removing a slot cannot disconnect the others.
	ui.Watch(value.Get, func(v, _ string) {
		cleaned, _ := st.clean(v)
		st.syncSlots(cleaned)
		if cleaned != v {
			value.Set(cleaned)
		}
	})
	root := ui.Row().Role(ui.RoleGroup).Direction(ui.LeftToRight)
	st.root = root
	// A form may focus the group itself. Forward only direct group focus
	// after MyGo finishes moving focus, leaving slot navigation alone.
	ui.Watch(root.Focused, func(focused, _ bool) {
		if focused {
			st.focusSlot(0)
		}
	})
	return OTPFieldParts{
		Root: root,
		st:   st,
	}
}

func (st *otpFieldState) allowsRune(r rune) bool {
	switch st.validation {
	case OTPValidationNumeric:
		return r >= '0' && r <= '9'
	case OTPValidationAlpha:
		return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
	case OTPValidationAlphanumeric:
		return (r >= '0' && r <= '9') || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
	case OTPValidationNone:
		return !unicode.IsSpace(r)
	default:
		return false
	}
}

func (st *otpFieldState) filterRunes(s string) (clean string, rejected bool) {
	var b strings.Builder
	for _, r := range s {
		if unicode.IsSpace(r) {
			continue
		}
		if r >= 0xFF01 && r <= 0xFF5E {
			r -= 0xFF01 - '!'
		}
		if st.allowsRune(r) {
			b.WriteRune(r)
		} else {
			rejected = true
		}
	}
	return b.String(), rejected
}

// clean removes whitespace, filters by validationType, applies Normalize (if
// set), filters again, and clamps to length.
func (st *otpFieldState) clean(raw string) (string, bool) {
	filtered, rejected := st.filterRunes(raw)
	if st.normalize != nil {
		norm := st.normalize(filtered)
		if norm != filtered {
			var rej2 bool
			filtered, rej2 = st.filterRunes(norm)
			if rej2 {
				rejected = true
			}
		}
	}
	rs := []rune(filtered)
	if len(rs) > st.length {
		rs = rs[:st.length]
	}
	return string(rs), rejected
}

func (st *otpFieldState) syncSlots(val string) {
	rs := []rune(val)
	for i := range st.length {
		if i < len(rs) {
			st.slotSigs[i].Set(string(rs[i]))
		} else {
			st.slotSigs[i].Set("")
		}
	}
}

func (st *otpFieldState) focusSlot(index int) {
	if index < 0 || index >= st.length {
		return
	}
	if el := st.slotEls[index]; el != nil && el.Element.Valid() {
		el.Element.Focus()
	}
}

func (st *otpFieldState) applyInput(index int, raw string, notifyPaste func()) {
	if st.readOnly != nil && st.readOnly.Peek() {
		st.syncSlots(st.value.Peek())
		return
	}
	cleaned, rejected := st.clean(raw)
	if rejected && st.onInvalid != nil {
		st.onInvalid(raw)
	}
	cur := []rune(st.value.Peek())
	prevLen := len(cur)
	in := []rune(cleaned)
	if len(in) == 0 {
		// Clearing this slot (e.g. Backspace/Delete or rejected single char).
		if notifyPaste == nil && !rejected && index < len(cur) {
			cur = append(cur[:index], cur[index+1:]...)
			next := string(cur)
			st.value.Set(next)
			st.syncSlots(next)
			return
		}
		st.syncSlots(string(cur))
		return
	}

	var merged []rune
	var nextFocus int
	if len(in) >= st.length {
		merged = in[:st.length]
		nextFocus = st.length - 1
	} else {
		merged = make([]rune, len(cur))
		copy(merged, cur)
		// Fill gaps with the inserted characters contiguous at index or end.
		pos := min(index, len(merged))
		end := pos + len(in)
		if end > len(merged) {
			grown := make([]rune, end)
			copy(grown, merged)
			merged = grown
		}
		copy(merged[pos:], in)
		if len(merged) > st.length {
			merged = merged[:st.length]
		}
		nextFocus = min(pos+len(in), st.length-1)
	}

	next := string(merged)
	changed := next != st.value.Peek()
	if changed {
		st.value.Set(next)
	}
	st.syncSlots(next)
	if changed && notifyPaste != nil {
		notifyPaste()
	}
	st.focusSlot(nextFocus)
	becameComplete := prevLen < st.length && len(merged) == st.length
	fullPaste := notifyPaste != nil && len(in) == st.length
	if st.onComplete != nil && (becameComplete || fullPaste) {
		// Deliver completion after the change handlers, provided they
		// have not cleared the code or removed this editor.
		ui.Current().Post(func() {
			if st.root.Valid() && st.value.Peek() == next {
				st.onComplete(next)
			}
		})
	}
}

// Input returns the unstyled text input for slot index (0-based).
func (o OTPFieldParts) Input(index int) *ui.TextInputElement {
	st := o.st
	if index < 0 || index >= st.length {
		panic(fmt.Sprintf("headless.OTPField.Input: slot index %d out of range [0, %d)", index, st.length))
	}
	sig := st.slotSigs[index]
	in := ui.TextInputBase(sig)
	st.slotEls[index] = in

	kind := "Character"
	kb := ui.KeyboardDefault
	if st.validation == OTPValidationNumeric {
		kind = "Digit"
		kb = ui.KeyboardNumber
	}
	in.Keyboard(kb).
		Autocorrect(false).
		Capitalize(ui.CapitalizeNone)
	in.Label(fmt.Sprintf("%s %d of %d", kind, index+1, st.length))
	if index == 0 {
		in.Autofill(ui.AutofillOneTimeCode)
	}
	if st.mask != nil {
		in.Password(st.mask)
	}
	if st.readOnly != nil {
		in.ReadOnly(st.readOnly)
	}

	// SetChanged synchronously calls this input's entire OnChange chain.
	// Native edits already run it. Only custom edits need a notification.
	notifying := false
	notify := func() {
		notifying = true
		in.SetChanged()
		notifying = false
	}
	in.OnPaste(func(text string) bool {
		st.applyInput(index, text, notify)
		return true
	})

	in.OnChange(func() {
		if notifying {
			return
		}
		raw := sig.Peek()
		// When editing a filled slot, browsers/editors append the new char
		// next to the existing char (e.g. "12" or "21"). Strip the previous
		// single rune if raw has length 2 so typing replaces the slot cleanly.
		if cur := []rune(st.value.Peek()); index < len(cur) {
			prev := string(cur[index])
			rs := []rune(raw)
			if len(rs) == 2 && (string(rs[0]) == prev || string(rs[1]) == prev) {
				if string(rs[0]) == prev {
					raw = string(rs[1])
				} else {
					raw = string(rs[0])
				}
			}
		}
		st.applyInput(index, raw, nil)
	})

	in.OnTextKey(func(k ui.TextKey) bool {
		switch k.Key {
		case ui.KeyLeft:
			st.focusSlot(index - 1)
			return true
		case ui.KeyRight:
			st.focusSlot(index + 1)
			return true
		case ui.KeyHome:
			st.focusSlot(0)
			return true
		case ui.KeyEnd:
			st.focusSlot(st.length - 1)
			return true
		case ui.KeyBackspace:
			if k.Text() == "" && index > 0 {
				if st.readOnly != nil && st.readOnly.Peek() {
					st.focusSlot(index - 1)
					return true
				}
				cur := []rune(st.value.Peek())
				if index-1 < len(cur) {
					cur = append(cur[:index-1], cur[index:]...)
					next := string(cur)
					st.value.Set(next)
					st.syncSlots(next)
					notify()
				}
				st.focusSlot(index - 1)
				return true
			}
		}
		return false
	})

	return in
}

// Separator returns an unstyled separator element with the given orientation
// (defaults to ui.Horizontal, matching Base UI).
func (o OTPFieldParts) Separator(orientation ...ui.Orientation) ui.Element {
	orient := ui.Horizontal
	if len(orientation) > 0 {
		orient = orientation[0]
	}
	return ui.Box().Role(ui.RoleSeparator).Orientation(orient)
}

// Complete reports whether all OTP slots are currently filled reactively.
func (o OTPFieldParts) Complete() bool {
	return utf8.RuneCountInString(o.st.value.Get()) >= o.st.length
}
