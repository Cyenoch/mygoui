package form

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui/internal/formstyle"
	"github.com/Cyenoch/mygoui/internal/motion"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TagsInputOptions configures a free-text tag field. Max caps the number of
// tags when positive. A tag already present is rejected unless
// AllowDuplicates is set; tags compare exactly, after trimming spaces.
// A draft still in the editor when the focus leaves the field is committed
// as a tag, unless KeepDraftOnBlur is set.
type TagsInputOptions struct {
	Label, Description, Error string
	Placeholder               string
	AriaLabel                 string
	Required, Disabled        bool
	Invalid, FullWidth        bool
	Max                       int
	AllowDuplicates           bool
	KeepDraftOnBlur           bool
	OnChange                  func()
}

// tagsState keeps transient editing state for one TagsInput.
type tagsState struct {
	draft   *ui.Signal[string]
	refused *ui.Signal[string]
	attempt *ui.Signal[bool]
	focusTo int
}

const (
	tagsFocusNone   = -1
	tagsFocusEditor = -2
)

type tagsStateKey struct{}

// TagsInput edits the caller's tags as removable tokens before a native
// editor. Enter or a comma commits what was typed, and so does the focus
// leaving the field; pasted text splits at commas, tabs and line breaks into
// tags. A tag the options refuse stays in the editor and the field shows it
// as invalid, with the existing token tinted for a duplicate, until the
// draft changes. At Max the editor stops taking text.
//
// Backspace in the empty editor removes the last tag, and Left (Right in a
// right-to-left layout) moves to the last token. The tokens are one group the arrows move
// through, Backspace and Delete remove the focused one and pass the focus
// to its neighbour, and the arrow past the last returns to the editor.
func TagsInput(tags *ui.Signal[[]string], o TagsInputOptions) ui.Element {
	// An error message implies the invalid state.
	o.Invalid = o.Invalid || o.Error != ""
	if tags == nil {
		tags = ui.NewSignalFunc([]string(nil), slices.Equal)
		o.Disabled = true
	}
	var editor ui.Element
	fieldOptions := InputOptions{
		Label: o.Label, Description: o.Description, Error: o.Error,
		Required: o.Required, Disabled: o.Disabled, Invalid: o.Invalid, FullWidth: o.FullWidth,
	}
	if !inputNeedsField(fieldOptions) {
		return tagsShell(tags, o, &editor)
	}
	attrs := []s.Attr{s.MinWidth(0), s.Gap(theme.Space(1))}
	if o.FullWidth {
		attrs = append(attrs, s.Width(s.Fill))
	}
	root := ui.Column().Style(attrs...)
	root.Children(func() {
		if o.Label != "" {
			fieldLabel(o.Label, o.Required, o.Invalid, o.Disabled, &editor)
		}
		tagsShell(tags, o, &editor)
		if o.Description != "" && !o.Invalid {
			Description(o.Description)
		}
		if errText := formstyle.ErrorText(o.Invalid, o.Error); errText != "" {
			FieldError(errText)
		}
	})
	return root
}

type tagsRowItem struct {
	key       tagsTokenKey
	index     int
	total     int
	tag       string
	duplicate bool
}

// tagsShell builds the field face holding the tokens and the editor.
func tagsShell(tags *ui.Signal[[]string], o TagsInputOptions, editorOut *ui.Element) ui.Element {
	c := ui.Current()
	attrs := []s.Attr{
		s.Wrap(true),
		s.Align(s.Center),
		s.Gap(theme.Space(1)),
		s.Padding(theme.Space(1), theme.Space(1.5)),
		s.MinHeight(theme.Scale(32)),
		s.NoShrink(true),
		s.Cursor(s.CursorText),
	}
	if o.FullWidth {
		attrs = append(attrs, s.Width(s.Fill))
	} else {
		attrs = append(attrs, s.Width(theme.Scale(280)))
	}
	shell := ui.Row().Style(attrs...)
	st := &tagsState{
		draft:   ui.NewSignal(""),
		refused: ui.NewSignal(""),
		attempt: ui.NewSignal(false),
		focusTo: tagsFocusNone,
	}
	changed := func() {
		if o.OnChange != nil {
			o.OnChange()
		}
	}
	ui.Watch(st.draft.Get, func(next, _ string) {
		text, _, _ := strings.Cut(next, ",")
		if strings.TrimSpace(text) != st.refused.Peek() {
			st.attempt.Set(false)
		}
	})

	duplicate := ui.NewMemo(func() int {
		if !st.attempt.Get() || o.AllowDuplicates {
			return -1
		}
		text, _, _ := strings.Cut(st.draft.Get(), ",")
		return slices.Index(tags.Get(), strings.TrimSpace(text))
	})
	full := ui.NewMemo(func() bool {
		return o.Max > 0 && len(tags.Get()) >= o.Max
	})
	refusing := ui.NewMemo(func() bool {
		return st.attempt.Get() && (duplicate.Get() >= 0 || full.Get())
	})
	rtl := c.Direction() == ui.RightToLeft

	var editor ui.Element
	chipEls := make(map[tagsTokenKey]ui.Element)
	focusIndex := func(idx int) {
		list := tags.Peek()
		if idx < 0 || idx >= len(list) {
			if editor.Valid() {
				editor.Focus()
			}
			return
		}
		k := tagsKeyAt(list, idx)
		if el, ok := chipEls[k]; ok && el.Valid() {
			el.Focus()
		} else {
			st.focusTo = idx
		}
	}

	rowsMemo := ui.NewMemoFunc(func() []tagsRowItem {
		list := tags.Get()
		dup := duplicate.Get()
		out := make([]tagsRowItem, len(list))
		for i, tag := range list {
			out[i] = tagsRowItem{
				key:       tagsKeyAt(list, i),
				index:     i,
				total:     len(list),
				tag:       tag,
				duplicate: i == dup,
			}
		}
		return out
	}, func(a, b []tagsRowItem) bool { return slices.Equal(a, b) })

	shell.Children(func() {
		ui.ForStore(rowsMemo, func(it tagsRowItem) tagsTokenKey { return it.key }, func(it *ui.Store[tagsRowItem]) {
			initItem := it.Peek()
			k := initItem.key
			removeFn := func() {
				if o.Disabled {
					return
				}
				cur := it.Peek()
				list := tags.Peek()
				if cur.index < 0 || cur.index >= len(list) || list[cur.index] != cur.tag {
					return
				}
				next := slices.Delete(slices.Clone(list), cur.index, cur.index+1)
				tags.Set(next)
				changed()
			}
			chip := tagsToken(c, initItem.tag, o.Disabled, func() bool { return it.Select(func(r *tagsRowItem) bool { return r.duplicate }).Get() }, removeFn)
			chipEls[k] = chip
			ui.OnCleanup(func() { delete(chipEls, k) })

			chip.Role(ui.RoleListItem).Label(initItem.tag)
			ui.Effect(func() {
				r := it.Get()
				chip.PositionInSet(r.index+1, r.total)
			})
			if !o.Disabled {
				chip.Focusable().TabStop(false)
				if st.focusTo == initItem.index {
					chip.AutoFocus()
					st.focusTo = tagsFocusNone
				}
				back, forward := ui.KeyLeft, ui.KeyRight
				if rtl {
					back, forward = forward, back
				}
				chip.OnKey(func(ev ui.KeyEvent) bool {
					if ev.Mods != 0 {
						return false
					}
					cur := it.Peek()
					list := tags.Peek()
					switch ev.Key {
					case back:
						focusIndex(max(cur.index-1, 0))
					case forward:
						if cur.index+1 >= len(list) {
							focusIndex(tagsFocusEditor)
						} else {
							focusIndex(cur.index + 1)
						}
					case ui.KeyBackspace, ui.KeyDelete:
						if cur.index < 0 || cur.index >= len(list) || list[cur.index] != cur.tag {
							return false
						}
						next := slices.Delete(slices.Clone(list), cur.index, cur.index+1)
						tags.Set(next)
						changed()
						if len(next) == 0 {
							focusIndex(tagsFocusEditor)
						} else if ev.Key == ui.KeyBackspace && cur.index > 0 {
							focusIndex(cur.index - 1)
						} else {
							focusIndex(min(cur.index, len(next)-1))
						}
					default:
						return false
					}
					return true
				})
			}
		})

		// The editor keeps its identity, whatever tokens come before it.
		ui.Box().Key(tagsStateKey{}).Style(s.Grow(1), s.Basis(0), s.MinWidth(theme.Scale(80))).Children(func() {
			editor = tagsEditor(tags, st, o, full.Get, changed, focusIndex)
			if editorOut != nil {
				*editorOut = editor
			}
		})
		if o.Max > 0 {
			tagsCount(tags.Get, o.Max, func() bool { return refusing.Get() && full.Get() })
		}
	})

	if !o.Disabled {
		shell.OnClick(func() {
			if editor.Valid() {
				editor.Focus()
			}
		})
		shell.OnFocusLeave(func() {
			if !o.KeepDraftOnBlur {
				if tagsCommit(tags, st, o) {
					changed()
				}
			}
		})
	}
	return formstyle.SurfaceFocusedFunc(
		shell,
		editor.Focused,
		func() bool { return o.Invalid || refusing.Get() },
		func() bool { return o.Disabled },
	)
}

// tagsEditor is the native editor after the tokens. It commits the draft on
// Enter and at each comma, and gives Backspace to the last tag while empty.
func tagsEditor(tags *ui.Signal[[]string], st *tagsState, o TagsInputOptions, full func() bool, changed func(), focusIndex func(int)) ui.Element {
	c := ui.Current()
	ed := ui.TextInputBase(st.draft)
	ed.Placeholder(func() string {
		if len(tags.Get()) == 0 {
			return o.Placeholder
		}
		return ""
	})
	ed.ReadOnly(full)
	back := ui.KeyLeft
	if c.Direction() == ui.RightToLeft {
		back = ui.KeyRight
	}
	ed.OnTextKey(func(k ui.TextKey) bool {
		if k.Mods != 0 {
			return false
		}
		list := tags.Peek()
		switch {
		case k.Key == ui.KeyEscape && k.Text() != "":
			k.SetText("")
		case (k.Key == ui.KeyBackspace || k.Key == back) && k.Text() == "" && len(list) > 0:
			if k.Key == ui.KeyBackspace {
				tags.Set(slices.Clone(list[:len(list)-1]))
				changed()
			} else {
				focusIndex(len(list) - 1)
			}
		default:
			return false
		}
		return true
	})
	ed.OnPaste(func(text string) bool {
		parts := tagsSplit(text)
		if len(parts) == 0 || !strings.ContainsAny(text, ",\t\r\n") {
			return false
		}
		before := len(tags.Peek())
		kept := tagsFlush(st, tags, parts, o)
		if d := strings.TrimSpace(st.draft.Peek()); len(kept) > 0 && d != "" {
			kept = append(kept, d)
		}
		if len(kept) > 0 {
			st.draft.Set(strings.Join(kept, ", "))
		}
		if len(tags.Peek()) != before {
			changed()
		}
		return true
	})
	ed.OnChange(func() {
		d := st.draft.Peek()
		if !strings.Contains(d, ",") {
			return
		}
		before := len(tags.Peek())
		parts := strings.Split(d, ",")
		last := parts[len(parts)-1]
		kept := tagsFlush(st, tags, parts[:len(parts)-1], o)
		if len(kept) == 0 {
			st.draft.Set(strings.TrimLeft(last, " "))
		} else {
			if last = strings.TrimSpace(last); last != "" {
				kept = append(kept, last)
			}
			st.draft.Set(strings.Join(kept, ", "))
		}
		if len(tags.Peek()) != before {
			changed()
		}
	})
	ed.OnSubmit(func() {
		if tagsCommit(tags, st, o) {
			changed()
		}
	})
	e := ed.Element
	if name := inputAccessibleName(o.Label, o.AriaLabel, o.Placeholder); name != "" {
		e.Label(name)
	}
	return fieldText(e).Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Padding(theme.Scale(2), theme.Space(1.5), theme.Scale(2), theme.Space(1.5)),
	)
}

// tagsCommit turns the draft into tags. A piece the options refuse stays.
func tagsCommit(tags *ui.Signal[[]string], st *tagsState, o TagsInputOptions) bool {
	before := len(tags.Peek())
	kept := tagsFlush(st, tags, strings.Split(st.draft.Peek(), ","), o)
	st.draft.Set(strings.Join(kept, ", "))
	return len(tags.Peek()) != before
}

// tagsFlush adds the pieces in order and returns those the options refuse,
// the first of which the field then shows as refused.
func tagsFlush(st *tagsState, tags *ui.Signal[[]string], pieces []string, o TagsInputOptions) (refused []string) {
	for _, piece := range pieces {
		if tagsAdd(tags, piece, o) == tagsRefused {
			refused = append(refused, strings.TrimSpace(piece))
		}
	}
	if len(refused) > 0 {
		st.refused.Set(refused[0])
		st.attempt.Set(true)
	}
	return refused
}

type tagsResult int

const (
	tagsAdded tagsResult = iota
	tagsEmpty
	tagsRefused
)

// tagsAdd appends text as a tag when the options accept it.
func tagsAdd(tags *ui.Signal[[]string], text string, o TagsInputOptions) tagsResult {
	text = strings.TrimSpace(text)
	list := tags.Peek()
	switch {
	case text == "":
		return tagsEmpty
	case o.Max > 0 && len(list) >= o.Max:
	case !o.AllowDuplicates && slices.Contains(list, text):
	default:
		tags.Set(append(slices.Clone(list), text))
		return tagsAdded
	}
	return tagsRefused
}

// tagsSplit cuts pasted text into tag candidates at commas, tabs and line
// breaks.
func tagsSplit(text string) []string {
	return strings.FieldsFunc(text, func(r rune) bool {
		return r == ',' || r == '\t' || r == '\n' || r == '\r'
	})
}

// tagsTokenKey identifies a token by its text, so removing one tag leaves
// the others in place and only the removed token fades. A repeated tag
// keeps its place by its position among its equals.
type tagsTokenKey struct {
	tag  string
	same int
}

// tagsKeyAt returns the key of tags[i].
func tagsKeyAt(tags []string, i int) tagsTokenKey {
	same := 0
	for _, earlier := range tags[:i] {
		if earlier == tags[i] {
			same++
		}
	}
	return tagsTokenKey{tags[i], same}
}

// tagsCount shows how many of the allowed tags are in use.
func tagsCount(tags func() []string, max int, refused func() bool) {
	c := ui.Current()
	ink := motion.Color(func() s.Color {
		t := theme.ColorsFor(c)
		if refused() {
			return t.Destructive
		}
		return t.MutedForeground
	})
	style.Text(ui.Text(func() string {
		return strconv.Itoa(len(tags())) + "/" + strconv.Itoa(max)
	}), theme.XS()).Style(
		s.SingleLine(true),
		s.Shrink(0),
		s.PaddingEnd(theme.Space(1)),
		s.TextColor(ink.Get),
	)
}

// tagsToken is one tag with its remove button, a stop of the token group
// that Tab skips. The button keeps the focus where it was, so Backspace
// keeps removing tags from the editor. A refused duplicate tints its token.
func tagsToken(c *ui.Context, tag string, disabled bool, refused func() bool, remove func()) ui.Element {
	radius := theme.RadiusScale().SM
	m := theme.Motion()
	chip := ui.Row().Style(
		s.Align(s.Center),
		s.Gap(theme.Space(0.5)),
		s.NoShrink(true),
		s.MaxWidth(s.Percent(100)),
		s.PaddingStart(theme.Space(2)),
		s.PaddingEnd(theme.Space(0.5)),
		s.Height(theme.Scale(22)),
		s.Radius(radius),
		s.Enter(s.Opacity(0)),
		s.Exit(s.Opacity(0)),
		ui.Animate(&ui.Transition{
			Animation: ui.Animation{Duration: m.State, Ease: m.Ease},
			Opacity:   true,
			Colors:    true,
		}),
	).FocusRing(false)

	tint := motion.Color(func() s.Color {
		if refused() {
			return theme.ColorsFor(c).Destructive.Alpha(0.2)
		}
		return s.Transparent
	})
	ui.Effect(func() {
		_ = tint.Get()
		_ = chip.Focused()
		_ = theme.ColorsFor(c)
		chip.Repaint()
	})
	chip.Draw(func(p *ui.Painter, r ui.Rect) {
		t := theme.ColorsFor(c)
		p.Fill(r, t.Secondary, radius)
		p.Fill(r, tint.Peek(), radius)
		if chip.Focused() {
			p.Border(r, t.Ring, 1.5, radius)
		}
	})
	chip.Children(func() {
		style.Text(ui.Text(tag), theme.XS()).Style(
			s.FontWeight(s.Weight(theme.WeightMedium)),
			s.TextColor(func() s.Color { return theme.ColorsFor(c).SecondaryForeground }),
			s.SingleLine(true),
			s.MinWidth(0),
		)
		size := theme.Scale(18)
		b := ui.ButtonBase().Style(
			s.Width(size),
			s.Height(size),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.NoShrink(true),
			s.Padding(0),
			s.Radius(radius-2),
			s.Overflow(s.Clip),
			s.TextColor(func() s.Color { return theme.ColorsFor(c).MutedForeground }),
			style.DynamicBackgroundAttr(func() (normal, hover, pressed s.Color) {
				acc := theme.ColorsFor(c).Accent
				return s.Transparent, acc, acc
			}),
		).FocusRing(false).TabStop(false).KeepFocus().
			Label(fmt.Sprintf(locale.M().RemoveNamed, tag))
		b = style.Disabled(b, disabled)
		b.Children(func() {
			xs := theme.Scale(theme.IconXS)
			ui.Icon(lucide.X()).Style(s.Width(xs), s.Height(xs), s.NoShrink(true))
		})
		if !disabled {
			b.OnClick(remove)
		}
	})
	return chip
}
