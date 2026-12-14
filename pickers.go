package mygoui

import (
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/Cyenoch/mygoicons/lucide"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SelectOptions describes a bounded menu of unique, nonempty values.
// Name maps stored values to display and type-ahead labels.
type SelectOptions struct {
	Label, Placeholder string
	Name               func(string) string
	Trigger            Override
	PanelStyle         []s.Attr
	Item               func(string) Override
}

var (
	pickerTriggerMotion = ui.Animate(&ui.Transition{Animation: defaults.Spring.Snappy, Colors: true, Shadow: true})
	chevronMotion       = ui.Animate(&ui.Transition{Animation: defaults.Spring.Snappy, Pose: true, Colors: true})

	// Never scale anchor triggers on press: popups measure them on pointerdown.
	selectTriggerFace = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.AlignSelf(s.Start),
		s.NoShrink(true), s.MinHeight(ControlHeights.Medium), s.MinWidth(140),
		s.Padding(0, 12), s.Gap(10), s.Radius(Radii.Control), s.BorderWidth(1),
		s.FontSize(TypeScale.SM), s.FontWeight(TypeScale.BodyWeight), s.Cursor(s.CursorPointer),
		pickerTriggerMotion,
	)

	selectFace = s.Of(selectTriggerFace,
		s.Background(s.Palette.Surface), s.TextColor(s.Palette.Text), s.BorderColor(s.Palette.Border),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.BorderColor(s.Palette.BorderStrong)),
		s.Focused(s.BorderColor(s.Palette.BorderStrong)),
		s.Invalid(s.BorderColor(s.Palette.Danger)))

	multiTriggerFace = s.Of(selectTriggerFace, s.MinWidth(160), s.Padding(5, 11, 5, 12), s.Gap(8))

	pickerPanelFace = s.Of(
		s.Padding(6), s.Gap(2), s.Radius(Radii.Control+2), s.Overflow(s.Scroll),
		s.BorderWidth(1), s.MaxHeight(300),
	)

	pickerOptionFace = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.NoShrink(true),
		s.Gap(12), s.MinHeight(36), s.Padding(8, 12), s.Radius(Radii.Control-4),
		s.FontSize(TypeScale.SM), s.FontWeight(TypeScale.BodyWeight), s.Cursor(s.CursorDefault),
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 80 * ms, Ease: defaults.Ease.Standard}, Colors: true}),
	)

	selectChipFace = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.NoShrink(true),
		s.Height(26), s.Padding(0, 5, 0, 9), s.Gap(4), s.Radius(Radii.Pill), s.BorderWidth(1),
		s.FontSize(TypeScale.XS), s.FontWeight(TypeScale.BodyWeight),
	)

	selectMoreChipFace = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
		s.Height(26), s.Padding(0, 8), s.Radius(Radii.Pill), s.BorderWidth(1),
		s.FontSize(TypeScale.XS), s.FontFeatures("tnum"),
	)

	tagShellFace = s.Of(
		s.Direction(s.Horizontal), s.Wrap(true), s.Align(s.Center), s.AlignContent(s.Center),
		s.MinHeight(ControlHeights.Medium), s.MinWidth(80), s.Padding(7), s.Gap(6),
		s.Radius(Radii.Control), s.BorderWidth(1), s.NoShrink(true), s.Cursor(s.CursorText),
		inputMotion,
	)

	tagChipFace = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.NoShrink(true),
		s.Height(28), s.Padding(0, 6, 0, 10), s.Gap(4), s.Radius(Radii.Pill), s.BorderWidth(1),
	)

	tagEditorFace = s.Of(
		s.Grow(1), s.MinWidth(80), s.MinHeight(28), s.Height(28), s.Padding(0, 4),
		s.Overflow(s.Clip), s.Cursor(s.CursorText),
		s.FontSize(TypeScale.SM), s.FontWeight(TypeScale.BodyWeight),
	)
)

func (options SelectOptions) name(value string) string {
	if options.Name != nil {
		return options.Name(value)
	}
	return value
}

func selectTriggerColors(t Tokens, open, invalid bool) s.Attr {
	base := s.Of(
		s.Background(t.Surface), s.TextColor(t.Foreground), s.BorderColor(t.Border),
		s.Hover(s.Background(t.SurfaceMuted), s.BorderColor(t.BorderStrong)),
		s.Pressed(s.Background(t.SurfaceMuted), s.BorderColor(t.BorderStrong)),
		s.Focused(s.BorderColor(t.BorderStrong)),
		s.Invalid(s.BorderColor(t.Danger)),
		s.Disabled(s.Opacity(.5), s.Cursor(s.CursorDefault)),
	)
	if open {
		base = s.Of(base, s.Background(t.SurfaceMuted), s.BorderColor(t.BorderStrong))
	}
	if invalid {
		base = s.Of(base, s.BorderColor(t.Danger), s.Focused(s.BorderColor(t.Danger)))
	}
	return base
}

func pickerPanelColors(t Tokens) s.Attr {
	return s.Of(s.Background(t.SurfaceRaised), s.BorderColor(t.Border), t.Shadows.FloatingAttr())
}

func pickerOptionColors(t Tokens) s.Attr {
	return s.Of(
		s.Background(s.Transparent), s.TextColor(t.Foreground),
		s.Hover(s.Background(t.SurfaceMuted)),
		s.Focused(s.Background(t.SurfaceMuted)),
		s.Disabled(s.Opacity(.45), s.Cursor(s.CursorDefault)),
	)
}

func rotatingChevron(open func() bool, tokens func() Tokens) ui.Element {
	return ui.Icon(lucide.ChevronDown()).
		BaseStyle(s.Size(15), s.NoShrink(true), chevronMotion).
		Style(
			s.TextColor(func() s.Color { return tokens().TextMuted }),
			s.Rotate(func() float32 {
				if open() {
					return 180
				}
				return 0
			}),
		).
		AccessHidden(true)
}

func checkGlyph(tokens func() Tokens) ui.Element {
	return ui.Icon(lucide.Check()).
		BaseStyle(s.Size(14), s.NoShrink(true)).
		Style(s.TextColor(func() s.Color { return tokens().Foreground })).
		AccessHidden(true)
}

func Select[Values ui.ListValue[string]](selected *ui.Signal[string], values Values, options SelectOptions) ui.Element {
	tokens := CurrentTokens()
	parts := ui.SelectBase(selected)
	summary := ui.NewMemo(func() string {
		if value := selected.Get(); value != "" {
			return options.name(value)
		}
		return options.Placeholder
	})
	override := options.Trigger
	if override.Content.Render == nil {
		override.Content.Render = func() ui.Element {
			return ui.Text(summary).BaseStyle(s.SingleLine(true), s.Grow(1), s.MinWidth(0)).
				Style(s.TextColor(func() s.Color {
					t := tokens()
					if selected.Get() == "" {
						return t.TextMuted
					}
					return t.Foreground
				}))
		}
	}
	if override.Trailing == nil {
		override.Trailing = func() { rotatingChevron(parts.Open, tokens) }
	}
	fieldInvalid := peekFieldInvalid()
	trigger := parts.Trigger.BaseStyle(selectTriggerFace).
		Style(s.Dynamic(func() s.Attr {
			return selectTriggerColors(tokens(), parts.Open(), fieldInvalid != nil && fieldInvalid())
		})).
		Value(summary)
	labeled(trigger, options.Label, override, nil)
	parts.Popup(func(panel ui.Element) {
		panel.BaseStyle(pickerPanelFace).
			Style(s.Dynamic(func() s.Attr { return pickerPanelColors(tokens()) })).
			Style(options.PanelStyle...)
		ui.For(values, func(value string) string { return value }, func(value string) {
			renderSelectOption(parts.Item(value), value, options.name(value), func() bool { return selected.Get() == value }, options.Item, tokens)
		})
	}, ui.Placement{Offset: 6, MatchWidth: true})
	return trigger
}

func MultiSelect[Values ui.ListValue[string]](selected *ui.Signal[[]string], values Values, options SelectOptions) ui.Element {
	tokens := CurrentTokens()
	parts := ui.SelectBaseMultiple(selected)
	summary := ui.NewMemo(func() string {
		chosen := selected.Get()
		if len(chosen) == 0 {
			return options.Placeholder
		}
		var out strings.Builder
		for index, value := range chosen {
			if index > 0 {
				out.WriteString(", ")
			}
			out.WriteString(options.name(value))
		}
		return out.String()
	})
	visibleChips := ui.NewMemoFunc(func() []string {
		chosen := selected.Get()
		if len(chosen) > 2 {
			return chosen[:2]
		}
		return chosen
	}, slices.Equal[[]string])
	removeChoice := func(value string) {
		cur := selected.Peek()
		if idx := slices.Index(cur, value); idx >= 0 {
			selected.Set(slices.Delete(slices.Clone(cur), idx, idx+1))
		}
	}
	override := options.Trigger
	if override.Content.Render == nil {
		override.Content.Render = func() ui.Element {
			return ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(5), s.Grow(1), s.MinWidth(0)).Children(func() {
				ui.Show(func() bool { return len(selected.Get()) == 0 }, func() {
					ui.Text(options.Placeholder).BaseStyle(s.SingleLine(true), s.Grow(1), s.MinWidth(0)).
						Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
				})
				ui.For(visibleChips, func(v string) string { return v }, func(value string) {
					ui.Row().BaseStyle(selectChipFace).
						Style(s.Dynamic(func() s.Attr {
							t := tokens()
							bg := t.SurfaceMuted
							if parts.Open() {
								bg = t.Surface
							}
							return s.Of(s.Background(bg), s.BorderColor(t.Border), s.TextColor(t.Foreground))
						})).
						Children(func() {
							ui.Text(options.name(value)).BaseStyle(s.SingleLine(true), s.MaxWidth(110))
							ui.ButtonBase().KeepFocus().Label("Remove "+options.name(value)).
								BaseStyle(shellIconButtonFace, s.Size(16), s.Radius(Radii.Pill)).
								Style(s.Dynamic(func() s.Attr { return shellIconColors(tokens()) })).
								OnClick(func() { removeChoice(value) }).
								Children(func() { ui.Icon(lucide.X()).BaseStyle(s.Size(11)) })
						})
				})
				ui.Show(func() bool { return len(selected.Get()) > 2 }, func() {
					ui.Row().BaseStyle(selectMoreChipFace).
						Style(s.Dynamic(func() s.Attr {
							t := tokens()
							bg := t.SurfaceMuted
							if parts.Open() {
								bg = t.Surface
							}
							return s.Of(s.Background(bg), s.BorderColor(t.Border), s.TextColor(t.TextSecondary))
						})).
						Children(func() {
							ui.Text(func() string { return "+" + strconv.Itoa(len(selected.Get())-2) })
						})
				})
			})
		}
	}
	if override.Trailing == nil {
		override.Trailing = func() {
			ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(4), s.NoShrink(true)).Children(func() {
				ui.Show(func() bool { return len(selected.Get()) > 0 }, func() {
					ui.ButtonBase().KeepFocus().Label("Clear selection").
						BaseStyle(shellIconButtonFace, s.Size(22), s.Radius(Radii.Pill)).
						Style(s.Dynamic(func() s.Attr { return shellIconColors(tokens()) })).
						OnClick(func() { selected.Set([]string{}) }).
						Children(func() { ui.Icon(lucide.X()).BaseStyle(s.Size(13)) })
				})
				rotatingChevron(parts.Open, tokens)
			})
		}
	}
	fieldInvalid := peekFieldInvalid()
	trigger := parts.Trigger.BaseStyle(multiTriggerFace).
		Style(s.Dynamic(func() s.Attr {
			return selectTriggerColors(tokens(), parts.Open(), fieldInvalid != nil && fieldInvalid())
		})).
		Value(summary)
	labeled(trigger, options.Label, override, nil)
	parts.Popup(func(panel ui.Element) {
		panel.BaseStyle(pickerPanelFace).
			Style(s.Dynamic(func() s.Attr { return pickerPanelColors(tokens()) })).
			Style(options.PanelStyle...)
		ui.For(values, func(value string) string { return value }, func(value string) {
			renderSelectOption(parts.Item(value), value, options.name(value), func() bool { return slices.Contains(selected.Get(), value) }, options.Item, tokens)
		})
	}, ui.Placement{Offset: 6, MatchWidth: true})
	return trigger
}

func renderSelectOption(item ui.Element, value, display string, isSelected func() bool, itemOverride func(string) Override, tokens func() Tokens) {
	var override Override
	if itemOverride != nil {
		override = itemOverride(value)
	}
	if override.Content.Render == nil {
		override.Content.Render = func() ui.Element {
			return ui.Text(display).BaseStyle(s.SingleLine(true), s.Grow(1), s.MinWidth(0))
		}
	}
	prevTrailing := override.Trailing
	override.Trailing = func() {
		ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.NoShrink(true)).Children(func() {
			if prevTrailing != nil {
				prevTrailing()
			}
			ui.Show(isSelected, func() { checkGlyph(tokens) })
		})
	}
	item.FocusRing(false).BaseStyle(pickerOptionFace).Style(s.Dynamic(func() s.Attr { return pickerOptionColors(tokens()) }))
	labeled(item, display, override, nil)
}

func readStringList[Values ui.ListValue[string]](values Values) []string {
	switch list := any(values).(type) {
	case []string:
		return list
	case func() []string:
		return list()
	case *ui.Signal[[]string]:
		return list.Get()
	case *ui.Memo[[]string]:
		return list.Get()
	}
	return nil
}

func matchSuggestions(all []string, query string, excludeExact bool) []string {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return all
	}
	var starts, contains []string
	for _, option := range all {
		if excludeExact && strings.EqualFold(option, q) {
			continue
		}
		lower := strings.ToLower(option)
		switch {
		case strings.HasPrefix(lower, q):
			starts = append(starts, option)
		case strings.Contains(lower, q):
			contains = append(contains, option)
		}
	}
	return append(starts, contains...)
}

func matchHighlightColor(t Tokens) s.Color {
	if t.Accent == Palette(t.Dark, Neutral).Accent {
		return t.Foreground.Alpha(.13)
	}
	alpha := float32(.18)
	if t.Dark {
		alpha = .24
	}
	return t.Accent.Alpha(alpha)
}

func newMatchHighlight(terms func() []string, initial Tokens) *ui.TextHighlight {
	return &ui.TextHighlight{Terms: terms, Color: matchHighlightColor(initial)}
}

func syncPopupSignal(open *ui.Signal[bool], shown *ui.Memo[[]string], onClose func()) *ui.Signal[bool] {
	popupOpen := ui.NewSignal(false)
	ui.Watch(func() bool { return open.Get() && len(shown.Get()) > 0 }, func(on, _ bool) { popupOpen.Set(on) })
	ui.Watch(popupOpen.Get, func(on, _ bool) {
		if !on && open.Peek() && len(shown.Peek()) > 0 {
			open.Set(false)
			if onClose != nil {
				onClose()
			}
		}
	})
	return popupOpen
}

func buildCombo[Values ui.ListValue[string]](
	committed *ui.Signal[string],
	values Values,
	options InputOptions,
	freeText bool,
) *ui.TextInputElement {
	tokens := CurrentTokens()
	fieldInvalid := peekFieldInvalid()
	draft := committed
	if !freeText {
		draft = ui.NewSignal(committed.Peek())
	}
	open := ui.NewSignal(false)
	filtering := ui.NewSignal(false)
	hiOpt := ui.NewSignal("")
	hiSel := ui.NewSelector(hiOpt)
	var focused bool
	var quietText *string

	var editor *ui.TextInputElement
	setDraftQuiet := func(next string) {
		if draft.Peek() == next {
			return
		}
		q := next
		quietText = &q
		editor.ReplaceText(0, math.MaxInt, next)
	}

	shown := ui.NewMemoFunc(func() []string {
		if !open.Get() {
			return nil
		}
		all := readStringList(values)
		if !filtering.Get() {
			return all
		}
		q := strings.TrimSpace(draft.Get())
		if q == "" {
			return all
		}
		return matchSuggestions(all, q, freeText)
	}, slices.Equal[[]string])

	popupOpen := syncPopupSignal(open, shown, func() { filtering.Set(false) })

	ui.WatchFunc(shown.Get, func(items, _ []string) {
		if len(items) == 0 {
			hiOpt.Set("")
			return
		}
		cur := hiOpt.Peek()
		if cur != "" && slices.Contains(items, cur) {
			return
		}
		if !filtering.Peek() {
			if sel := committed.Peek(); sel != "" && slices.Contains(items, sel) {
				hiOpt.Set(sel)
				return
			}
		}
		hiOpt.Set(items[0])
	}, slices.Equal[[]string])

	ui.Watch(draft.Get, func(v, _ string) {
		if quietText != nil {
			expected := *quietText
			quietText = nil
			if expected == v {
				return
			}
		}
		if !focused || !ui.Current().FocusTakesText() {
			return
		}
		filtering.Set(true)
		if !open.Peek() {
			open.Set(true)
		}
		if items := shown.Peek(); len(items) > 0 {
			hiOpt.Set(items[0])
		}
	})

	if !freeText {
		ui.Watch(committed.Get, func(next, _ string) {
			if filtering.Peek() && focused {
				return
			}
			setDraftQuiet(next)
		})
	}

	choose := func(value string) {
		open.Set(false)
		filtering.Set(false)
		if !freeText {
			committed.Set(value)
		}
		setDraftQuiet(value)
	}

	hl := newMatchHighlight(func() []string {
		if !filtering.Get() {
			return nil
		}
		if q := strings.TrimSpace(draft.Get()); q != "" {
			return []string{q}
		}
		return nil
	}, ui.Untrack(tokens))

	shell := ui.Row().Group().BaseStyle(shellBoxFace, s.Padding(0, 10, 0, 12), s.Gap(8)).
		Style(s.Dynamic(func() s.Attr {
			t := tokens()
			invalid := fieldInvalid != nil && fieldInvalid()
			base := inputBorderedStyle(t, t.Border, true, invalid)
			if open.Get() && !invalid {
				base = s.Of(base, s.BorderColor(t.BorderStrong), s.Background(t.SurfaceMuted))
			}
			return base
		})).
		Style(options.Style...)

	shell.Children(func() {
		ui.Icon(lucide.Search()).BaseStyle(s.Size(15), s.NoShrink(true)).
			Style(s.Dynamic(func() s.Attr {
				t := tokens()
				if draft.Get() != "" {
					return s.TextColor(t.Foreground)
				}
				return s.Of(s.TextColor(t.TextMuted), s.GroupFocusWithin(s.TextColor(t.Foreground)))
			}))

		editor = configureShellEditor(ui.TextInputBase(draft), options, tokens)
		editor.AutoComplete(ui.AutoCompleteList)
		editor.Role(ui.RoleComboBox).Expanded(popupOpen)

		ui.Show(func() bool { return draft.Get() != "" }, func() {
			ui.ButtonBase().KeepFocus().Label("Clear").
				BaseStyle(shellIconButtonFace, s.Size(22), s.Radius(Radii.Pill)).
				Style(s.Dynamic(func() s.Attr { return shellIconColors(tokens()) })).
				OnClick(func() {
					if !textEditorEditable(editor, &focused) {
						return
					}
					if !freeText {
						committed.Set("")
					}
					setDraftQuiet("")
					filtering.Set(false)
					open.Set(true)
				}).
				Children(func() { ui.Icon(lucide.X()).BaseStyle(s.Size(13)) })
		})

		ui.ButtonBase().KeepFocus().Label("Toggle options").
			BaseStyle(shellIconButtonFace, s.Size(24), s.Radius(Radii.Pill)).
			Style(s.Dynamic(func() s.Attr { return shellIconColors(tokens()) })).
			OnClick(func() {
				if !textEditorEditable(editor, &focused) {
					return
				}
				if open.Peek() {
					open.Set(false)
					filtering.Set(false)
					return
				}
				filtering.Set(false)
				open.Set(true)
			}).
			Children(func() { rotatingChevron(popupOpen.Get, tokens) })
	})

	shell.OnClick(func() { editor.Focus() })

	editor.OnClick(func() {
		if !ui.Current().FocusTakesText() {
			return
		}
		filtering.Set(false)
		open.Set(true)
		if !freeText {
			editor.SetTextSelection(0, math.MaxInt)
		}
	})

	editor.OnFocus(func(in bool) {
		focused = in
		if !in {
			open.Set(false)
			filtering.Set(false)
			if !freeText {
				setDraftQuiet(committed.Peek())
			}
		}
	})

	editor.OnTextKey(func(k ui.TextKey) bool {
		if k.Mods != 0 || !ui.Current().FocusTakesText() {
			return false
		}
		items := shown.Peek()
		switch k.Key {
		case ui.KeyDown, ui.KeyUp:
			if !open.Peek() {
				filtering.Set(false)
				open.Set(true)
				items = shown.Peek()
				if len(items) > 0 {
					if k.Key == ui.KeyUp {
						hiOpt.Set(items[len(items)-1])
					} else if cur := committed.Peek(); cur != "" && slices.Contains(items, cur) {
						hiOpt.Set(cur)
					} else {
						hiOpt.Set(items[0])
					}
				}
				return true
			}
			if len(items) == 0 {
				return true
			}
			idx := slices.Index(items, hiOpt.Peek())
			dir := 1
			if k.Key == ui.KeyUp {
				dir = -1
			}
			if idx < 0 {
				if dir > 0 {
					idx = 0
				} else {
					idx = len(items) - 1
				}
			} else {
				idx = min(max(idx+dir, 0), len(items)-1)
			}
			hiOpt.Set(items[idx])
			return true
		case ui.KeyEnter:
			if open.Peek() && len(items) > 0 {
				if target := hiOpt.Peek(); target != "" && slices.Contains(items, target) {
					choose(target)
					return true
				}
			}
		case ui.KeyEscape:
			if open.Peek() {
				open.Set(false)
				filtering.Set(false)
				return true
			}
		}
		return false
	})

	ui.PopoverBase(shell, popupOpen, func(panel ui.Element) {
		panel.KeepFocus().Role(ui.RoleListBox).
			BaseStyle(pickerPanelFace).
			Style(s.Dynamic(func() s.Attr {
				t := tokens()
				hl.Color = matchHighlightColor(t)
				return pickerPanelColors(t)
			}))
		editor.Controls(panel)
		ui.For(shown, func(v string) string { return v }, func(opt string) {
			row := ui.Row().KeepFocus().FocusRing(false).Role(ui.RoleOption).Label(opt).
				BaseStyle(pickerOptionFace).
				Checked(func() bool { return hiSel.Is(opt) }).
				AccessSelected(func() bool { return committed.Get() == opt }).
				Style(s.Dynamic(func() s.Attr {
					t := tokens()
					return s.Of(pickerOptionColors(t), s.Checked(s.Background(t.SurfaceMuted)))
				}))
			row.OnHover(func(in bool) {
				if in {
					hiOpt.Set(opt)
				}
			})
			row.OnClick(func() { choose(opt) })
			row.Children(func() {
				ui.Text(opt).BaseStyle(s.SingleLine(true), s.Grow(1), s.MinWidth(0)).HighlightText(hl)
				ui.Show(func() bool { return committed.Get() == opt }, func() { checkGlyph(tokens) })
			})
			ui.Effect(func() {
				if hiSel.Is(opt) {
					row.Reveal(ui.Rect{W: 1, H: 36})
				}
			})
		})
	}, ui.Placement{Offset: 6, MatchWidth: true})

	return editor
}

func Combobox[Values ui.ListValue[string]](selected *ui.Signal[string], values Values, options InputOptions) *ui.TextInputElement {
	return buildCombo(selected, values, options, false)
}

func Autocomplete[Values ui.ListValue[string]](value *ui.Signal[string], suggestions Values, options InputOptions) *ui.TextInputElement {
	return buildCombo(value, suggestions, options, true)
}

// TagInputElement wraps the rebuilt TagInput control and retains full API compatibility.
type TagInputElement struct {
	ui.Element
	shell     ui.Element
	editor    *ui.TextInputElement
	draft     *ui.Signal[string]
	given     *ui.Signal[bool]
	popupOpen *ui.Signal[bool]
}

func (t *TagInputElement) Label(s string) *TagInputElement {
	t.editor.Label(s)
	return t
}

func (t *TagInputElement) Tooltip[V ui.StringValue](v V) *TagInputElement {
	t.shell.Tooltip(v)
	t.editor.Description(v)
	return t
}

func (t *TagInputElement) Placeholder[V ui.StringValue](v V) *TagInputElement {
	t.editor.Placeholder(v)
	return t
}

func (t *TagInputElement) Focus() { t.editor.Focus() }

func (t *TagInputElement) AutoFocus(options ...ui.FocusOptions) *TagInputElement {
	t.editor.AutoFocus(options...)
	return t
}

func (t *TagInputElement) Query(q *ui.Signal[string]) *TagInputElement {
	if v := q.Peek(); v != t.draft.Peek() {
		t.editor.ReplaceText(0, math.MaxInt, v)
	}
	ui.Watch(t.draft.Get, func(v, _ string) { q.Set(v) })
	ui.Watch(q.Get, func(v, _ string) {
		if v != t.draft.Peek() {
			t.editor.ReplaceText(0, math.MaxInt, v)
		}
	})
	t.editor.AutoComplete(ui.AutoCompleteList)
	t.editor.Role(ui.RoleComboBox).Expanded(t.popupOpen)
	t.given.Set(true)
	return t
}

func TagInput[Values ui.ListValue[string]](tags *ui.Signal[[]string], suggestions Values, options InputOptions) *TagInputElement {
	tokens := CurrentTokens()
	fieldInvalid := peekFieldInvalid()
	draft := ui.NewSignal("").OwnedWrite()
	given := ui.NewSignal(false).OwnedWrite()
	open := ui.NewSignal(false)
	hiOpt := ui.NewSignal("")
	hiSel := ui.NewSelector(hiOpt)
	var focused bool

	add := func(raw string) {
		val := strings.TrimSpace(raw)
		if val == "" || slices.Contains(tags.Peek(), val) {
			return
		}
		tags.Set(append(slices.Clip(tags.Peek()), val))
	}
	remove := func(tok string) {
		cur := tags.Peek()
		if idx := slices.Index(cur, tok); idx >= 0 {
			tags.Set(slices.Delete(slices.Clone(cur), idx, idx+1))
		}
	}

	var editor *ui.TextInputElement
	shown := ui.NewMemoFunc(func() []string {
		q := strings.TrimSpace(draft.Get())
		if !open.Get() || q == "" {
			return nil
		}
		all := readStringList(suggestions)
		if !given.Get() {
			all = matchSuggestions(all, q, false)
		}
		have := tags.Get()
		var out []string
		for _, item := range all {
			if !slices.Contains(have, item) {
				out = append(out, item)
			}
		}
		return out
	}, slices.Equal[[]string])

	popupOpen := syncPopupSignal(open, shown, nil)

	ui.WatchFunc(shown.Get, func(items, _ []string) {
		if len(items) == 0 {
			hiOpt.Set("")
			return
		}
		if cur := hiOpt.Peek(); cur == "" || !slices.Contains(items, cur) {
			hiOpt.Set(items[0])
		}
	}, slices.Equal[[]string])

	ui.Watch(draft.Get, func(v, _ string) {
		if strings.Contains(v, ",") {
			parts := strings.Split(v, ",")
			for _, part := range parts[:len(parts)-1] {
				add(part)
			}
			editor.ReplaceText(0, math.MaxInt, parts[len(parts)-1])
			return
		}
		if focused && strings.TrimSpace(v) != "" {
			open.Set(true)
		} else if strings.TrimSpace(v) == "" {
			open.Set(false)
		}
	})

	hl := newMatchHighlight(func() []string {
		if q := strings.TrimSpace(draft.Get()); q != "" {
			return []string{q}
		}
		return nil
	}, ui.Untrack(tokens))

	shell := ui.Row().Role(ui.RoleNone).BaseStyle(tagShellFace).
		Style(s.Dynamic(func() s.Attr {
			t := tokens()
			return inputBorderedStyle(t, t.Border, true, fieldInvalid != nil && fieldInvalid())
		})).
		Style(options.Style...)

	shell.Children(func() {
		ui.For(tags, func(v string) string { return v }, func(tok string) {
			ui.Row().BaseStyle(tagChipFace).
				Style(s.Dynamic(func() s.Attr {
					t := tokens()
					return s.Of(s.Background(t.SurfaceMuted), s.BorderColor(t.Border), s.TextColor(t.Foreground))
				})).
				Children(func() {
					ui.Text(tok).BaseStyle(s.FontSize(TypeScale.SM), s.FontWeight(TypeScale.BodyWeight), s.NoWrap(true))
					ui.Box().KeepFocus().Role(ui.RoleButton).Label("Remove "+tok).
						BaseStyle(shellIconButtonFace, s.Size(18), s.Radius(Radii.Pill)).
						Style(s.Dynamic(func() s.Attr {
							t := tokens()
							return s.Of(
								s.Background(s.Transparent), s.TextColor(t.TextSecondary),
								s.Hover(s.Background(t.Surface), s.TextColor(t.Foreground)),
							)
						})).
						OnClick(func() { remove(tok) }).
						Children(func() { ui.Icon(lucide.X()).BaseStyle(s.Size(12)) })
				})
		})
		editor = ui.TextInputBase(draft)
		editor.BaseStyle(tagEditorFace).
			Style(s.Dynamic(func() s.Attr {
				t := tokens()
				return s.Of(s.TextColor(t.Foreground), s.PlaceholderColor(t.TextMuted))
			}))
		if options.Label != "" {
			editor.Label(options.Label)
		}
		if options.Placeholder != "" {
			editor.Placeholder(options.Placeholder)
		}
		if list, ok := any(suggestions).([]string); !ok || len(list) > 0 {
			editor.AutoComplete(ui.AutoCompleteList)
			editor.Role(ui.RoleComboBox).Expanded(popupOpen)
		}
	})

	shell.OnClick(func() { editor.Focus() })

	editor.OnFocus(func(in bool) {
		focused = in
		if !in {
			open.Set(false)
		}
	})

	editor.OnTextKey(func(k ui.TextKey) bool {
		if k.Mods != 0 || !ui.Current().FocusTakesText() {
			return false
		}
		items := shown.Peek()
		switch k.Key {
		case ui.KeyDown, ui.KeyUp:
			if !open.Peek() || len(items) == 0 {
				return false
			}
			idx := slices.Index(items, hiOpt.Peek())
			if k.Key == ui.KeyDown {
				idx = min(max(idx+1, 0), len(items)-1)
			} else if idx < 0 {
				idx = len(items) - 1
			} else {
				idx = max(idx-1, 0)
			}
			hiOpt.Set(items[idx])
			return true
		case ui.KeyEnter:
			if open.Peek() && len(items) > 0 {
				if target := hiOpt.Peek(); target != "" && slices.Contains(items, target) {
					add(target)
					editor.ReplaceText(0, math.MaxInt, "")
					open.Set(false)
					return true
				}
			}
			if strings.TrimSpace(draft.Peek()) != "" {
				add(draft.Peek())
				editor.ReplaceText(0, math.MaxInt, "")
				open.Set(false)
				return true
			}
		case ui.KeyBackspace:
			if draft.Peek() == "" {
				if cur := tags.Peek(); len(cur) > 0 {
					remove(cur[len(cur)-1])
				}
				return true
			}
		case ui.KeyEscape:
			if open.Peek() {
				open.Set(false)
				return true
			}
		}
		return false
	})

	ui.PopoverBase(shell, popupOpen, func(panel ui.Element) {
		panel.KeepFocus().Role(ui.RoleListBox).
			BaseStyle(pickerPanelFace).
			Style(s.Dynamic(func() s.Attr {
				t := tokens()
				hl.Color = matchHighlightColor(t)
				return pickerPanelColors(t)
			}))
		editor.Controls(panel)
		ui.For(shown, func(v string) string { return v }, func(opt string) {
			row := ui.Row().KeepFocus().FocusRing(false).Role(ui.RoleOption).Label(opt).
				BaseStyle(pickerOptionFace).
				Checked(func() bool { return hiSel.Is(opt) }).
				Style(s.Dynamic(func() s.Attr {
					t := tokens()
					return s.Of(pickerOptionColors(t), s.Checked(s.Background(t.SurfaceMuted)))
				}))
			row.OnHover(func(in bool) {
				if in {
					hiOpt.Set(opt)
				}
			})
			row.OnClick(func() {
				add(opt)
				editor.ReplaceText(0, math.MaxInt, "")
				open.Set(false)
			})
			ui.Effect(func() {
				if hiSel.Is(opt) {
					row.Reveal(ui.Rect{W: 1, H: 36})
				}
			})
			row.Children(func() {
				ui.Text(opt).BaseStyle(s.SingleLine(true), s.Grow(1), s.MinWidth(0)).HighlightText(hl)
			})
		})
	}, ui.Placement{Offset: 6, MatchWidth: true})

	return &TagInputElement{Element: shell, shell: shell, editor: editor, draft: draft, given: given, popupOpen: popupOpen}
}
