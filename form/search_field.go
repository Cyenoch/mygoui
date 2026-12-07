package form

import (
	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui/internal/busy"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SearchFieldOptions configures a search field. Escape and the clear
// button empty the value; Enter reports OnSubmit.
type SearchFieldOptions struct {
	Label, Description, Error string
	Placeholder               string
	AriaLabel                 string
	Variant                   ControlVariant
	Required, Disabled        bool
	ReadOnly, Invalid         bool
	FullWidth                 bool
	OnChange, OnSubmit        func()
	// Loading swaps the search icon for a spinner; the field stays editable.
	Loading     bool
	LoadingFunc func() bool
	AutoFocus   bool
	OnClear     func()
}

// SearchField renders a native search input with the search icon and clear
// action inside a group shell.
func SearchField(value *ui.Signal[string], o SearchFieldOptions) ui.Element {
	// An error message implies the invalid state.
	c := ui.Current()
	o.Invalid = o.Invalid || o.Error != ""
	value = inputTextAnchor(value)
	isLoading := func() bool {
		if o.LoadingFunc != nil {
			return o.LoadingFunc()
		}
		return o.Loading
	}

	build := func() ui.Element {
		attrs := []s.Attr{s.Align(s.Center), s.MinHeight(theme.Scale(32)), s.NoShrink(true)}
		if o.FullWidth {
			attrs = append(attrs, s.Width(s.Fill))
		} else {
			attrs = append(attrs, s.MinWidth(theme.Scale(inputDefaultWidth)))
		}
		row := ui.Row().Style(attrs...)
		row = fieldSurface(row, o.Variant, o.Invalid, o.Disabled)
		shown := busy.Swap(isLoading)

		row.Children(func() {
			iconSize := theme.Scale(theme.IconMD)
			swapGlyph(theme.IconMD, shown, func() {
				ui.Icon(lucide.Search()).Style(
					s.Width(iconSize),
					s.Height(iconSize),
					s.TextColor(func() s.Color { return theme.ColorsFor(c).FieldPlaceholder }),
					ui.LiveOpacity(func() float32 { return 1 - shown.Get() }),
				)
			}).Style(s.MarginStart(theme.Space(3)))

			edAttrs := []s.Attr{
				s.Grow(1),
				s.MinWidth(0),
				s.PaddingStart(theme.Space(2)),
				s.PaddingEnd(theme.Space(2)),
				s.Padding(theme.Scale(5), 0, theme.Scale(5), 0),
			}
			if o.FullWidth {
				edAttrs = append(edAttrs, s.Width(s.Fill))
			}
			clearable := func() bool {
				return value.Get() != "" && !o.Disabled && !o.ReadOnly
			}
			clearValue := func() {
				value.Set("")
				if o.OnClear != nil {
					o.OnClear()
				}
				if o.OnChange != nil {
					o.OnChange()
				}
			}

			ed := ui.TextInputBase(value)
			if o.Placeholder != "" {
				ed.Placeholder(o.Placeholder)
			}
			if o.ReadOnly {
				ed.ReadOnly(true)
			}
			if o.OnChange != nil {
				ed.OnChange(o.OnChange)
			}
			if o.OnSubmit != nil {
				ed.OnSubmit(o.OnSubmit)
			}
			// Escape clears the field before a surrounding shortcut sees it.
			ed.OnTextKey(func(k ui.TextKey) bool {
				if k.Key == ui.KeyEscape && k.Mods == 0 && !o.Disabled && !o.ReadOnly && value.Peek() != "" {
					clearValue()
					k.SetText("")
					return true
				}
				return false
			})

			name := inputAccessibleName(o.Label, o.AriaLabel, o.Placeholder)
			if name == "" {
				name = locale.M().Search
			}
			editor := fieldText(ed.Element).Style(edAttrs...).Label(name)
			if o.AutoFocus {
				editor.AutoFocus()
			}
			if o.LoadingFunc != nil {
				editor.Busy(isLoading)
			} else {
				editor.Busy(o.Loading)
			}

			clearSize := theme.Scale(theme.Space(5))
			clear := ui.ButtonBase().Style(
				s.Width(clearSize),
				s.Height(clearSize),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.NoShrink(true),
				s.Padding(0),
				s.MarginEnd(theme.Space(2)),
				s.Radius(theme.RadiusScale().SM),
				s.TextColor(func() s.Color { return theme.ColorsFor(c).FieldPlaceholder }),
				s.Invisible(func() bool { return value.Get() == "" }),
			).Label(locale.M().Clear).Tooltip(locale.M().Clear).
				Disabled(func() bool { return !clearable() })
			clear = clear.Style(s.Radius(theme.RadiusScale().SM), s.Overflow(s.Clip), style.DynamicBackgroundAttr(func() (normal, hover, pressed s.Color) {
				acc := theme.ColorsFor(c).Accent
				return s.Transparent, acc, acc
			}))
			clear.OnClick(func() {
				if clearable() {
					clearValue()
				}
			})
			clear.Children(func() {
				xs := theme.Scale(theme.IconXS)
				ui.Icon(lucide.X()).Style(s.Width(xs), s.Height(xs), s.NoShrink(true))
			})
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
