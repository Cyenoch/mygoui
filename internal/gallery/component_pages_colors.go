package gallery

// colorsComponentState keeps every color page editing the one shared
// ColorState, so area, sliders, field, swatches and picker stay in step.
func colorsComponentState(s *State) *colorsState {
	st := StateOf[colorsState](s, "colors")
	st.ensure()
	return st
}

func init() {
	RegisterComponent(ComponentPage{
		ID: "colorarea", Title: "ColorArea", Group: "Color", Order: 10,
		Description: "A two-dimensional saturation and brightness field for one shared color.",
		Examples: []ComponentExample{
			{Title: "Large with dots", Description: "The full saturation and brightness field at 200 DIP.",
				Demo: func(s *State) { colorAreaLargeExample(colorsComponentState(s)) }},
			{Title: "Compact", Description: "A smaller field without the dot pattern.",
				Demo: func(s *State) { colorAreaSmallExample(colorsComponentState(s)) }},
			{Title: "Disabled", Description: "A locked area keeps the current color and takes no pointer input.",
				Demo: func(s *State) { colorAreaDisabledExample(colorsComponentState(s)) }},
		},
		Code: `color.ColorArea(color.ColorAreaOptions{
    Label: "Fill color", State: &state,
    ShowDots: true, Size: 200,
})`,
		Params: []ComponentParam{
			{"Label", "string", "\"Color area\"", "Names the area for assistive technology."},
			{"State", "*color.ColorState", "required", "The color edited and shown."},
			{"ShowDots", "bool", "false", "Overlays the 2 DIP dot pattern on an 8 DIP grid."},
			{"Size", "float32", "224", "Square side in DIPs; the thumb and gradient scale with it."},
			{"Disabled", "bool", "false", "Locks the area: it dims and takes no pointer input."},
			{"OnChange", "func()", "nil", "Reports a newly picked color."},
		},
		Tokens: []string{"Foreground", "Focus", "FieldBackground", "Border"},
	})

	RegisterComponent(ComponentPage{
		ID: "colorslider", Title: "ColorSlider", Group: "Color", Order: 20,
		Description: "One color channel per gradient track, editing the shared ColorState.",
		Examples: []ComponentExample{
			{Title: "Hue", Description: "One gradient track edits the hue channel.",
				Demo: func(s *State) { colorSliderHueExample(colorsComponentState(s)) }},
			{Title: "Saturation and brightness", Description: "Two channels stay synchronized with the same color.",
				Demo: func(s *State) { colorSliderChannelsExample(colorsComponentState(s)) }},
			{Title: "Opacity", Description: "The alpha track shows the transparency range.",
				Demo: func(s *State) { colorSliderOpacityExample(colorsComponentState(s)) }},
			{Title: "Vertical", Description: "The hue track runs from bottom to top.",
				Demo: func(s *State) { colorSliderVerticalExample(colorsComponentState(s)) }},
		},
		Code: `color.ColorSlider(color.ColorSliderOptions{
    Label: "Hue", State: &state,
    Channel: color.ChannelHue, ShowOutput: true,
})`,
		Params: []ComponentParam{
			{"Label", "string", "channel name", "Names the slider for assistive technology."},
			{"State", "*color.ColorState", "required", "The color edited by the channel."},
			{"Channel", "color.ColorChannel", "ChannelHue", "Hue, saturation, brightness, lightness, red, green, blue or alpha."},
			{"ShowOutput", "bool", "false", "Shows the channel value beside the label."},
			{"Vertical", "bool", "false", "Runs the track vertically."},
			{"Height", "float32", "160", "Vertical slider length in DIPs."},
			{"Format", "func(float64) string", "channel default", "Formats the label, output and accessible value."},
		},
		Tokens: []string{"Foreground", "Focus", "FieldBackground", "Border"},
	})

	RegisterComponent(ComponentPage{
		ID: "colorfield", Title: "ColorField", Group: "Color", Order: 30,
		Description: "A hex editor that parses #rgb, #rgba, #rrggbb and #rrggbbaa text.",
		Examples: []ComponentExample{
			{Title: "Full width", Description: "The editor grows to its parent with help text below.",
				Demo: func(s *State) { colorFieldFullExample(colorsComponentState(s)) }},
			{Title: "Compact", Description: "The intrinsic-width hex editor.",
				Demo: func(s *State) { colorFieldCompactExample(colorsComponentState(s)) }},
			{Title: "Disabled", Description: "A locked field keeps the current color and ignores edits.",
				Demo: func(s *State) { colorFieldDisabledExample(colorsComponentState(s)) }},
		},
		Code: `color.ColorField(color.ColorFieldOptions{
    Label: "Hex value", State: &state, FullWidth: true,
    Description: "Edits the same color as every other control",
})`,
		Params: []ComponentParam{
			{"Label", "string", "\"Hex\"", "Names the input."},
			{"Description", "string", "\"\"", "Help text shown below the field."},
			{"State", "*color.ColorState", "required", "The color edited by the text."},
			{"FullWidth", "bool", "false", "Grows the field to its parent's width."},
			{"Placeholder", "string", "\"#000000\"", "Text shown while the field is empty."},
			{"Disabled", "bool", "false", "Locks the field: it dims and ignores edits."},
		},
		Tokens: []string{"FieldBackground", "FieldHover", "FieldFocus", "FieldBorder", "Danger"},
	})

	RegisterComponent(ComponentPage{
		ID: "colorswatch", Title: "ColorSwatch", Group: "Color", Order: 40,
		Description: "A color chip over a transparency checkerboard, in sizes and shapes.",
		Examples: []ComponentExample{
			{Title: "Sizes", Description: "XS through XL side by side.",
				Demo: func(s *State) { colorSwatchSizesExample(colorsComponentState(s)) }},
			{Title: "Shapes", Description: "Circles and square corners at three sizes.",
				Demo: func(s *State) { colorSwatchShapesExample(colorsComponentState(s)) }},
			{Title: "Transparency and selection", Description: "A checkerboard shows alpha, and the checkmark marks the choice.",
				Demo: func(s *State) { colorSwatchSelectedExample(colorsComponentState(s)) }},
		},
		Code: `color.ColorSwatch(color.ColorSwatchOptions{
    Color: state.Value, Size: color.SwatchLG,
    Shape: color.SwatchCircle,
})`,
		Params: []ComponentParam{
			{"Color", "ui.Color", "required", "The color shown by the chip."},
			{"Label", "string", "hex value", "Names the color for assistive technology."},
			{"Size", "color.ColorSwatchSize", "SwatchMD", "XS, SM, MD, LG or XL."},
			{"Shape", "color.ColorSwatchShape", "SwatchCircle", "Circle or square corners."},
			{"Selected", "bool", "false", "Draws the selected checkmark."},
		},
		Tokens: []string{"FieldBackground", "Border"},
	})

	RegisterComponent(ComponentPage{
		ID: "colorswatchpicker", Title: "ColorSwatchPicker", Group: "Color", Order: 50,
		Description: "A single-choice palette that writes its selection into the shared color.",
		Examples: []ComponentExample{
			{Title: "Circle", Description: "The default circular single-choice palette.",
				Demo: func(s *State) { colorSwatchPickerCircleExample(colorsComponentState(s)) }},
			{Title: "Square", Description: "Square swatches at a smaller size.",
				Demo: func(s *State) { colorSwatchPickerSquareExample(colorsComponentState(s)) }},
			{Title: "No selection", Description: "Without a caller-owned Value the palette shows no current color.",
				Demo: func(s *State) { colorSwatchPickerReadOnlyExample(colorsComponentState(s)) }},
		},
		Code: `picked := ui.NewSignal(state.Value)
color.ColorSwatchPicker(color.ColorSwatchPickerOptions{
    Label: "Brand palette", Colors: color.DefaultSwatches(),
    Value: picked, Size: color.SwatchLG,
    OnChange: func() { state.Set(picked.Peek()) },
})`,
		Params: []ComponentParam{
			{"Label", "string", "\"Swatches\"", "Names the palette for assistive technology."},
			{"Colors", "[]ui.Color", "required", "The colors offered by the palette."},
			{"Names", "[]string", "nil", "Accessible names; missing names use the hex value."},
			{"Value", "*ui.Color", "nil", "Caller-owned selection; nil leaves the palette unselected."},
			{"Size", "color.ColorSwatchSize", "SwatchMD", "Swatch side of every item."},
			{"Shape", "color.ColorSwatchShape", "SwatchCircle", "Circle or square corners."},
			{"Layout", "color.ColorSwatchPickerLayout", "SwatchGrid", "Wrapping grid or a vertical stack."},
			{"OnChange", "func()", "nil", "Reports a newly chosen color."},
		},
		Tokens: []string{"FieldBackground", "Focus", "Border"},
	})

	RegisterComponent(ComponentPage{
		ID: "colorpicker", Title: "ColorPicker", Group: "Color", Order: 60,
		Description: "A trigger whose popup combines area, sliders, hex field and palette.",
		Examples: []ComponentExample{
			{Title: "Default palette", Description: "The trigger shows the live color while the full panel edits it.",
				Demo: func(s *State) { colorPickerDefaultExample(colorsComponentState(s)) }},
			{Title: "Compact panel", Description: "The area, alpha track and hex field are omitted.",
				Demo: func(s *State) { colorPickerCompactExample(colorsComponentState(s)) }},
			{Title: "Without swatches", Description: "An empty swatch list hides the palette.",
				Demo: func(s *State) { colorPickerNoSwatchesExample(colorsComponentState(s)) }},
		},
		Code: `color.ColorPicker(color.ColorPickerOptions{
    Label: "Theme color", State: &state, Open: open,
    Swatches: color.DefaultSwatches(),
})`,
		Params: []ComponentParam{
			{"Label", "string", "\"Color picker\"", "Names the trigger for assistive technology."},
			{"State", "*color.ColorState", "required", "The color edited by the panel."},
			{"Open", "*bool", "nil", "Caller-owned popover state."},
			{"Swatches", "[]ui.Color", "DefaultSwatches", "Palette shown in the panel; empty hides it."},
			{"Placement", "mygoui.Placement", "below start", "Placement of the panel."},
			{"HideArea, HideHue, HideAlpha, HideField, HideSwatches", "bool", "false", "Omits one part of the panel."},
			{"OnChange", "func()", "nil", "Reports a newly picked color."},
		},
		Tokens: []string{"Overlay", "Border", "Foreground", "FieldBackground", "Focus"},
	})
}
