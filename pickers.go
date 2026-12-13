package mygoui

import (
	"strings"

	"github.com/Cyenoch/mygoicons/lucide"
	style "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SelectOptions describes a bounded menu of unique, nonempty values.
// Name maps stored values to display and type-ahead labels.
type SelectOptions struct {
	Label, Placeholder string
	Name               func(string) string
	Trigger            Override
	PanelStyle         []style.Attr
	Item               func(string) Override
}

var (
	selectFace = style.Of(buttonStyle, buttonSizes[Medium], buttonFaces[Secondary],
		style.MinWidth(140), style.Justify(style.SpaceBetween),
		style.Focused(style.BorderColor(style.Palette.Focus)), style.Invalid(style.BorderColor(style.Palette.Danger)))
	selectPanel = style.Of(style.Padding(4), style.Gap(2), style.Radius(12), style.Overflow(style.Scroll),
		style.Background(style.Palette.Surface), style.BorderWidth(1), style.BorderColor(style.Palette.Border),
		style.Shadow(style.BoxShadow{Y: 6, Blur: 18, Color: style.RGB(0, 0, 0).Alpha(.12)}))
	selectItem = style.Of(choiceRow, style.Gap(8), style.Padding(7, 10), style.Radius(8),
		style.Focused(style.Background(style.Palette.SurfaceHover)),
		style.Checked(style.FontWeight(style.Semibold), style.BorderColor(style.Palette.Focus)),
		style.BorderWidth(0, 0, 0, 2), style.BorderColor(style.Transparent))
	tagFace = style.Of(inputFace, style.Direction(style.Horizontal), style.Align(style.Center),
		style.Gap(5), style.Wrap(true), style.Padding(5, 8))
)

func (options SelectOptions) name(value string) string {
	if options.Name != nil {
		return options.Name(value)
	}
	return value
}

func Select[Values ui.ListValue[string]](selected *ui.Signal[string], values Values, options SelectOptions) ui.Element {
	return selectMenu(ui.SelectBase(selected), values, options, func() string {
		if value := selected.Get(); value != "" {
			return options.name(value)
		}
		return options.Placeholder
	})
}

func MultiSelect[Values ui.ListValue[string]](selected *ui.Signal[[]string], values Values, options SelectOptions) ui.Element {
	return selectMenu(ui.SelectBaseMultiple(selected), values, options, func() string {
		chosen := selected.Get()
		if len(chosen) == 0 {
			return options.Placeholder
		}
		var summary strings.Builder
		for index, value := range chosen {
			if index > 0 {
				summary.WriteString(", ")
			}
			summary.WriteString(options.name(value))
		}
		return summary.String()
	})
}

func selectMenu[Values ui.ListValue[string]](parts *ui.SelectParts[string], values Values, options SelectOptions, summary func() string) ui.Element {
	text := ui.NewMemo(summary)
	trigger := parts.Trigger.BaseStyle(selectFace).Value(text)
	if options.Trigger.Content.Render == nil {
		options.Trigger.Content.Render = func() ui.Element { return ui.Text(text).BaseStyle(style.SingleLine(true)) }
	}
	if options.Trigger.Trailing == nil {
		options.Trigger.Trailing = func() { ui.Icon(lucide.ChevronDown()).BaseStyle(style.Size(15), style.NoShrink(true)) }
	}
	labeled(trigger, options.Label, options.Trigger, nil)
	parts.Popup(func(panel ui.Element) {
		panel.BaseStyle(selectPanel).Style(options.PanelStyle...)
		ui.For(values, func(value string) string { return value }, func(value string) {
			var override Override
			if options.Item != nil {
				override = options.Item(value)
			}
			labeled(parts.Item(value).BaseStyle(selectItem), func() string { return options.name(value) }, override, nil)
		})
	}, ui.Placement{Offset: 4, MatchWidth: true})
	return trigger
}

// MyGo owns suggestion rows and token chips. The kit styles the field, not
// those internal parts. Pass bounded suggestions; native rows are not virtual.
func Combobox[Values ui.ListValue[string]](selected *ui.Signal[string], values Values, options InputOptions) *ui.TextInputElement {
	return options.line(ui.Combobox(selected, values), inputFace)
}

func Autocomplete[Values ui.ListValue[string]](value *ui.Signal[string], suggestions Values, options InputOptions) *ui.TextInputElement {
	return options.line(ui.Autocomplete(value, suggestions), inputFace)
}

func TagInput[Values ui.ListValue[string]](tags *ui.Signal[[]string], suggestions Values, options InputOptions) *ui.TokenFieldElement {
	field := ui.TokenField(tags, suggestions)
	field.BaseStyle(tagFace).Style(options.Style...)
	if options.Label != "" {
		field.Label(options.Label)
	}
	return field.Placeholder(options.Placeholder)
}
