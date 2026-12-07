package form

import (
	"math"
	"slices"
	"unicode"

	"github.com/Cyenoch/mygoui/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MaskInputOptions configures a masked input. In Mask, 9 takes a digit, A a
// letter and * either; every other rune is a literal the input writes itself.
// The mask has no escape, so 9, A and * cannot be literals.
type MaskInputOptions struct {
	Mask                      string
	Label, Description, Error string
	Placeholder               string
	AriaLabel                 string
	Variant                   ControlVariant
	Required, Disabled        bool
	ReadOnly, Invalid         bool
	FullWidth                 bool
	OnChange, OnSubmit        func()
}

// maskState is the per-field state kept across builds.
type maskState struct {
	shown []rune
	raw   []rune
	// selection is the selection before an edit, which places the edit made.
	selection [2]int
	// undo and redo hold raw values. kind is the direction of the last
	// change that joined the step at the top of undo: one character typed
	// after another, or deleted after another, makes one step.
	undo, redo []string
	kind       int
	// toEnd puts the caret after the text an undo or a redo set.
	toEnd bool
}

// maskUndoDepth caps the steps of undo.
const maskUndoDepth = 100

// MaskInput is a native editor constrained to Mask. The caller's value holds
// only the characters typed into the mask's slots, so "99/99/9999" showing
// 12/25/1999 stores "12251999"; MaskFormat renders it elsewhere.
//
// Literals appear as the slot after them fills, and those ending the mask
// once it is full. The slots still empty show as underscores while the
// editor has the focus or text, unless a Placeholder owns the empty field.
// Text typed or pasted anywhere is fitted to the slots from that point: a
// character its slot does not take is dropped, as is whatever overflows the
// mask, and removing a character moves the later ones back. A paste that
// holds more characters than the mask has slots, as a phone number with its
// country code does, keeps the last ones. Backspace and Delete over a
// literal remove the character beyond it, and a removal that would move a
// later character into a slot that rejects it is refused. The caret stays
// with the edit. Undo and redo step through the raw values, a run of typing
// or deleting being one step.
func MaskInput(value *ui.Signal[string], o MaskInputOptions) ui.Element {
	// An error message implies the invalid state.
	o.Invalid = o.Invalid || o.Error != ""
	value = inputTextAnchor(value)
	fieldOptions := InputOptions{
		Label: o.Label, Description: o.Description, Error: o.Error,
		Required: o.Required, Disabled: o.Disabled, Invalid: o.Invalid, FullWidth: o.FullWidth,
	}
	if !inputNeedsField(fieldOptions) {
		return maskEditor(value, o)
	}
	var editor ui.Element
	inputField(fieldOptions, true, func() { editor = maskEditor(value, o) })
	return editor
}

// MaskFormat renders raw slot characters through mask, as MaskInput shows
// them. Characters their slot does not take are skipped.
func MaskFormat(mask, raw string) string {
	text, _ := maskFormat([]rune(mask), []rune(raw))
	return string(text)
}

// maskEditor binds the editor to the formatted text of the signal and turns
// what the user did to that text into the next raw value.
func maskEditor(value *ui.Signal[string], o MaskInputOptions) ui.Element {
	mask := []rune(o.Mask)
	initShown, initRaw := maskFormat(mask, []rune(value.Peek()))
	display := ui.NewSignal(string(initShown))
	st := &maskState{shown: initShown, raw: initRaw}

	var ed *ui.TextInputElement
	syncing := false
	pendingCaret := -1
	setRaw := func(next, formatted []rune, caret int, recordUndo bool) {
		prevRaw := string(st.raw)
		st.raw = next
		st.shown = formatted
		syncing = true
		pendingCaret = caret
		display.Set(string(formatted))
		if ed != nil && ed.Valid() {
			ed.SetTextSelection(caret, caret)
		}
		if recordUndo && string(next) != prevRaw {
			st.record(prevRaw, len(next)-len([]rune(prevRaw)))
		}
		if string(next) != prevRaw {
			value.Set(string(next))
			if o.OnChange != nil {
				o.OnChange()
			}
		}
		syncing = false
	}

	ui.Watch(value.Get, func(nextVal, _ string) {
		if syncing {
			return
		}
		formatted, nextRaw := maskFormat(mask, []rune(nextVal))
		st.raw = nextRaw
		st.shown = formatted
		display.Set(string(formatted))
	})

	var e ui.Element
	// The ghost slots sit over the editor, in a box that is its size.
	attrs := []style.Attr{style.MinWidth(0)}
	if o.FullWidth {
		attrs = append(attrs, style.Width(style.Fill))
	}
	frame := ui.Box().Style(attrs...)
	frame.Children(func() {
		ed = ui.TextInputBase(display)
		if o.Placeholder != "" {
			ed.Placeholder(o.Placeholder)
		}
		if o.ReadOnly {
			ed.ReadOnly(true)
		}
		if o.OnSubmit != nil {
			ed.OnSubmit(o.OnSubmit)
		}
		if !o.ReadOnly && !o.Disabled {
			maskBindKeys(ed, st, value, &pendingCaret, mask, o.OnChange)
			ed.OnChange(func() {
				if st.toEnd {
					pendingCaret = len(st.shown)
					ed.SetTextSelection(len(st.shown), len(st.shown))
					st.toEnd = false
				}
				edited := []rune(display.Peek())
				if slices.Equal(edited, st.shown) {
					return
				}
				_, caret := ed.TextSelection()
				next, caret := maskEdit(mask, st.raw, st.shown, edited, st.selection, caret)
				formatted, _ := maskFormat(mask, next)
				setRaw(next, formatted, caret, true)
				start, end := ed.TextSelection()
				if pendingCaret >= 0 {
					start, end = pendingCaret, pendingCaret
				}
				st.selection = [2]int{start, end}
			})
		}
		e = ed.Element
		if name := inputAccessibleName(o.Label, o.AriaLabel, o.Placeholder); name != "" {
			e.Label(name)
		}
		edAttrs := []style.Attr{
			style.Padding(theme.Scale(5), theme.Space(3), theme.Scale(5), theme.Space(3)),
			style.MinHeight(theme.Scale(32)),
			style.Shrink(0),
		}
		if o.FullWidth {
			edAttrs = append(edAttrs, style.Width(style.Fill))
		} else {
			edAttrs = append(edAttrs, style.MinWidth(theme.Scale(inputDefaultWidth)))
		}
		e = fieldSurface(fieldText(e).Style(edAttrs...), o.Variant, o.Invalid, o.Disabled)
		if !o.ReadOnly && !o.Disabled {
			recordSel := func() {
				start, end := ed.TextSelection()
				st.selection = [2]int{start, end}
			}
			e.OnPointer(func(ev ui.PointerEvent) {
				if ev.Kind == ui.PointerRelease {
					recordSel()
				}
			})
			e.OnKey(func(ui.KeyEvent) bool {
				recordSel()
				return false
			})
			ui.Effect(func() {
				_ = display.Get()
				_ = e.Focused()
				if pendingCaret >= 0 && ed != nil && ed.Valid() {
					c := pendingCaret
					pendingCaret = -1
					ed.SetTextSelection(c, c)
				}
				recordSel()
			})
		}
		maskGhost(e, mask, value, o)
	})
	return e
}

// maskBindKeys gives the editor's undo, redo and paste to the raw value: the
// editor's own would bring back text as it stood between an edit and its
// formatting, which reads as a new edit.
func maskBindKeys(ed *ui.TextInputElement, st *maskState, value *ui.Signal[string], pendingCaret *int, mask []rune, changed func()) {
	ed.OnTextKey(func(k ui.TextKey) bool {
		start, end := ed.TextSelection()
		st.selection = [2]int{start, end}
		if k.Mods&ui.Cmd == 0 || k.Mods&^(ui.Cmd|ui.Shift) != 0 {
			return false
		}
		var from, to *[]string
		switch {
		case k.Key == ui.KeyZ && k.Mods == ui.Cmd:
			from, to = &st.undo, &st.redo
		case k.Key == ui.KeyZ, k.Key == ui.KeyY && k.Mods == ui.Cmd:
			from, to = &st.redo, &st.undo
		default:
			return false
		}
		if len(*from) == 0 {
			return true
		}
		last := len(*from) - 1
		step := (*from)[last]
		*from = (*from)[:last]
		*to = append(*to, value.Peek())
		formatted, nextRaw := maskFormat(mask, []rune(step))
		st.raw, st.shown, st.kind, st.toEnd = nextRaw, formatted, 0, true
		*pendingCaret = len(formatted)
		value.Set(string(nextRaw))
		k.SetText(string(formatted))
		if changed != nil {
			changed()
		}
		return true
	})
	ed.OnPaste(func(text string) bool {
		kept := maskPasteTail(mask, text)
		if kept == "" {
			return false
		}
		formatted, nextRaw := maskFormat(mask, []rune(kept))
		ed.ReplaceText(0, math.MaxInt, string(formatted))
		st.record(string(st.raw), len(nextRaw)-len(st.raw))
		st.raw, st.shown = nextRaw, formatted
		value.Set(string(nextRaw))
		ed.SetTextSelection(len(formatted), len(formatted))
		if changed != nil {
			changed()
		}
		return true
	})
}

// record notes that raw was replaced by a value delta runes longer, as a
// step of undo; a run of typing or of deleting is a single step.
func (s *maskState) record(raw string, delta int) {
	kind := 0
	if delta == 1 || delta == -1 {
		kind = delta
	}
	s.redo = s.redo[:0]
	if kind != 0 && kind == s.kind && len(s.undo) > 0 {
		return
	}
	s.kind = kind
	if len(s.undo) == maskUndoDepth {
		s.undo = s.undo[1:]
	}
	s.undo = append(s.undo, raw)
}

// maskPasteTail returns the end of pasted text that the mask can hold when
// the text carries at least as many characters for its slots as the mask has,
// as a phone number does with its country code, and "" when the paste is
// shorter and joins the text at the caret.
func maskPasteTail(mask []rune, text string) string {
	slots := maskSlotsBefore(mask, len(mask))
	var taken []rune
	for _, r := range text {
		for _, m := range mask {
			if maskSlot(m) && maskAccepts(m, r) {
				taken = append(taken, r)
				break
			}
		}
	}
	if len(taken) < slots {
		return ""
	}
	return string(taken[len(taken)-slots:])
}

type maskGhostState struct {
	text, ghost string
	show        bool
}

// maskGhost shows the slots raw leaves empty as underscores after the text,
// by drawing the text itself invisibly in front of them.
func maskGhost(e ui.Element, mask []rune, value *ui.Signal[string], o MaskInputOptions) {
	if o.Disabled || o.ReadOnly {
		return
	}
	c := ui.Current()
	parts := ui.NewMemo(func() maskGhostState {
		_, raw := maskFormat(mask, []rune(value.Get()))
		t, _ := maskFormat(mask, raw)
		if len(t) == 0 && (o.Placeholder != "" || !e.Focused()) || len(t) >= len(mask) {
			return maskGhostState{}
		}
		g := make([]rune, 0, len(mask)-len(t))
		for _, m := range mask[len(t):] {
			if maskSlot(m) {
				m = '_'
			}
			g = append(g, m)
		}
		return maskGhostState{text: string(t), ghost: string(g), show: true}
	})
	ui.Show(func() bool { return parts.Get().show }, func() {
		fieldText(ui.RichText(func() {
			ui.Text(func() string { return parts.Get().text }).Style(style.TextColor(style.Transparent))
			ui.Text(func() string { return parts.Get().ghost }).Style(style.TextColor(func() style.Color { return theme.ColorsFor(c).MutedForeground }))
		})).Style(
			style.SingleLine(true),
			style.Position(style.Absolute),
			style.InsetStart(theme.Space(3)),
			style.Top(theme.Scale(5)),
		).IgnoreInput(true).AccessHidden(true)
	})
}

// maskSlot reports whether a mask rune takes a typed character.
func maskSlot(m rune) bool { return m == '9' || m == 'A' || m == '*' }

// maskAccepts reports whether slot m takes r.
func maskAccepts(m, r rune) bool {
	switch m {
	case '9':
		return unicode.IsDigit(r)
	case 'A':
		return unicode.IsLetter(r)
	}
	return unicode.IsDigit(r) || unicode.IsLetter(r)
}

// maskNextSlot returns the index of the first slot at or after i, or -1.
func maskNextSlot(mask []rune, i int) int {
	for ; i < len(mask); i++ {
		if maskSlot(mask[i]) {
			return i
		}
	}
	return -1
}

// maskSlotAt returns the index of slot number k, or -1 without one.
func maskSlotAt(mask []rune, k int) int {
	for i, m := range mask {
		if !maskSlot(m) {
			continue
		}
		if k == 0 {
			return i
		}
		k--
	}
	return -1
}

// maskSlotsBefore counts the slots in mask[:i].
func maskSlotsBefore(mask []rune, i int) int {
	n := 0
	for _, m := range mask[:min(i, len(mask))] {
		if maskSlot(m) {
			n++
		}
	}
	return n
}

// maskFormat fits raw into mask and returns the text shown with the raw
// characters kept. Rune i of the text sits at mask[i].
func maskFormat(mask, raw []rune) (text, kept []rune) {
	at := 0
	for _, r := range raw {
		slot := maskNextSlot(mask, at)
		if slot < 0 {
			break
		}
		if !maskAccepts(mask[slot], r) {
			continue
		}
		text = append(append(text, mask[at:slot]...), r)
		kept = append(kept, r)
		at = slot + 1
	}
	if len(kept) > 0 && maskNextSlot(mask, at) < 0 {
		text = append(text, mask[at:]...)
	}
	return text, kept
}

// maskSpan finds what the change from shown to edited kept at either end. It
// reads the edit from the selection before it and the caret after it, since
// a comparison of the texts cannot place an edit among equal characters; it
// compares them when the two do not account for the change, as after a drop.
func maskSpan(shown, edited []rune, selection [2]int, caret int) (prefix, suffix int) {
	prefix = min(selection[0], caret)
	suffix = len(edited) - caret
	if prefix >= 0 && suffix >= 0 && prefix+suffix <= min(len(shown), len(edited)) &&
		slices.Equal(shown[:prefix], edited[:prefix]) &&
		slices.Equal(shown[len(shown)-suffix:], edited[caret:]) {
		return prefix, suffix
	}
	prefix, suffix = 0, 0
	for prefix < len(shown) && prefix < len(edited) && shown[prefix] == edited[prefix] {
		prefix++
	}
	for suffix < min(len(shown), len(edited))-prefix &&
		shown[len(shown)-1-suffix] == edited[len(edited)-1-suffix] {
		suffix++
	}
	return prefix, suffix
}

// maskEdit turns the change from shown, the formatted text of raw, to edited
// into the next raw value and the caret in its formatted text. selection is
// the selection shown had before the change and caret the caret after it.
func maskEdit(mask, raw, shown, edited []rune, selection [2]int, caret int) ([]rune, int) {
	prefix, suffix := maskSpan(shown, edited, selection, caret)
	typed := edited[prefix : len(edited)-suffix]
	// raw[from:to] are the slot characters the change removed.
	from, to := maskSlotsBefore(mask, prefix), maskSlotsBefore(mask, len(shown)-suffix)
	if len(typed) == 0 && from == to && selection[0] == selection[1] {
		// Only a literal went: take the character beyond it instead.
		if selection[0] > prefix {
			from = max(from-1, 0)
		} else {
			to = min(to+1, len(raw))
		}
	}
	next := slices.Clone(raw[:from])
	// fit appends the runes their slots take and reports whether all fit.
	fit := func(runes []rune) bool {
		all := true
		for _, r := range runes {
			slot := maskSlotAt(mask, len(next))
			if slot >= 0 && maskAccepts(mask[slot], r) {
				next = append(next, r)
			} else {
				all = false
			}
		}
		return all
	}
	fit(typed)
	at := len(next)
	if !fit(raw[to:]) && len(typed) == 0 {
		// Closing the gap would push a later character into a slot that
		// rejects it: keep the text rather than lose that character.
		return raw, min(selection[0], len(shown))
	}
	return next, maskCaret(mask, next, at, len(typed) > 0)
}

// maskCaret places the caret after at raw characters of next's formatted
// text: past the literals that follow when the user typed, before them when
// the user deleted.
func maskCaret(mask, next []rune, at int, typed bool) int {
	if typed && at >= len(next) {
		text, _ := maskFormat(mask, next)
		return len(text)
	}
	if typed {
		return maskSlotAt(mask, at)
	}
	return maskSlotAt(mask, at-1) + 1
}
