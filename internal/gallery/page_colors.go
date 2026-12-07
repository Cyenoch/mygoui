package gallery

import (
	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/color"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// colorsState is the single color every control on the page edits, plus the
// popup state of the full picker.
type colorsState struct {
	ready             bool
	Color             color.ColorState
	PickerOpen        *ui.Signal[bool]
	PickerOpenCompact *ui.Signal[bool]
	PickerOpenBare    *ui.Signal[bool]
}

func (st *colorsState) ensure() {
	if st.ready {
		return
	}
	st.ready = true
	st.Color = *color.NewColorState(s.Hex("#6366f1"))
	st.PickerOpen = ui.NewSignal(false)
	st.PickerOpenCompact = ui.NewSignal(false)
	st.PickerOpenBare = ui.NewSignal(false)
}

// colorAreaLargeExample is the full saturation/brightness field.
func colorAreaLargeExample(st *colorsState) {
	ui.Row().Style(s.Wrap(true), s.Gap(theme.Space24), s.Align(s.Start)).Children(func() {
		color.ColorArea(color.ColorAreaOptions{
			Label: "Fill color", State: &st.Color, ShowDots: true,
			Size: theme.Scale(200),
		})
		ui.Column().Style(s.Grow(1), s.MinWidth(theme.Scale(160)), s.Gap(theme.Space8)).Children(func() {
			colorsValue(st)
		})
	})
}

// colorAreaSmallExample trades the dot pattern for a compact square.
func colorAreaSmallExample(st *colorsState) {
	ui.Row().Style(s.Wrap(true), s.Gap(theme.Space16), s.Align(s.Center)).Children(func() {
		color.ColorArea(color.ColorAreaOptions{
			Label: "Small fill color", State: &st.Color, Size: theme.Scale(128),
		})
		colorsValue(st)
	})
}

// colorAreaDisabledExample is read-only.
func colorAreaDisabledExample(st *colorsState) {
	ui.Row().Style(s.Wrap(true), s.Gap(theme.Space16), s.Align(s.Center)).Children(func() {
		color.ColorArea(color.ColorAreaOptions{
			Label: "Locked fill color", State: &st.Color, Disabled: true,
			Size: theme.Scale(160),
		})
		mygoui.Typography("A locked area keeps the current color.", mygoui.TypographyOptions{
			Type: theme.TypeBodyXS, Muted: true,
		})
	})
}

// colorSliderHueExample edits only the hue channel.
func colorSliderHueExample(st *colorsState) {
	ui.Column().Style(s.MaxWidth(theme.Scale(360)), s.Gap(theme.Space16)).Children(func() {
		color.ColorSlider(color.ColorSliderOptions{
			Label: "Hue", State: &st.Color, Channel: color.ChannelHue, ShowOutput: true,
		})
		colorsValue(st)
	})
}

// colorSliderChannelsExample pairs saturation with brightness.
func colorSliderChannelsExample(st *colorsState) {
	ui.Column().Style(s.MaxWidth(theme.Scale(360)), s.Gap(theme.Space16)).Children(func() {
		color.ColorSlider(color.ColorSliderOptions{
			Label: "Saturation", State: &st.Color, Channel: color.ChannelSaturation, ShowOutput: true,
		})
		color.ColorSlider(color.ColorSliderOptions{
			Label: "Brightness", State: &st.Color, Channel: color.ChannelBrightness, ShowOutput: true,
		})
		colorsValue(st)
	})
}

// colorSliderOpacityExample edits the alpha channel.
func colorSliderOpacityExample(st *colorsState) {
	ui.Column().Style(s.MaxWidth(theme.Scale(360)), s.Gap(theme.Space16)).Children(func() {
		color.ColorSlider(color.ColorSliderOptions{
			Label: "Opacity", State: &st.Color, Channel: color.ChannelAlpha, ShowOutput: true,
		})
		colorsValue(st)
	})
}

// colorSliderVerticalExample runs the hue track vertically.
func colorSliderVerticalExample(st *colorsState) {
	ui.Row().Style(s.Wrap(true), s.Gap(theme.Space24), s.Align(s.Start)).Children(func() {
		color.ColorSlider(color.ColorSliderOptions{
			Label: "Vertical hue", State: &st.Color, Channel: color.ChannelHue,
			ShowOutput: true, Vertical: true, Height: theme.Scale(180),
		})
		colorsValue(st)
	})
}

// colorFieldFullExample grows the hex editor to its parent.
func colorFieldFullExample(st *colorsState) {
	ui.Column().Style(s.Gap(theme.Space12)).Children(func() {
		color.ColorField(color.ColorFieldOptions{
			Label: "Hex value", State: &st.Color, FullWidth: true,
			Description: "Edits the same color as the area, sliders and palette",
		})
		colorsValue(st)
	})
}

// colorFieldCompactExample is the intrinsic-width editor.
func colorFieldCompactExample(st *colorsState) {
	color.ColorField(color.ColorFieldOptions{
		Label: "Hex value", State: &st.Color, Description: "Accepts #rgb, #rgba, #rrggbb and #rrggbbaa",
	})
}

// colorFieldDisabledExample is read-only.
func colorFieldDisabledExample(st *colorsState) {
	color.ColorField(color.ColorFieldOptions{
		Label: "Locked hex", State: &st.Color, Disabled: true,
		Description: "A locked field keeps the current color",
	})
}

// colorSwatchSizesExample shows every swatch size.
func colorSwatchSizesExample(st *colorsState) {
	ui.DynamicOn(st.Color.Color, func(col s.Color) {
		ui.Column().Style(s.Gap(theme.Space12)).Children(func() {
			ui.Row().Style(s.Wrap(true), s.Gap(theme.Space8), s.Align(s.Center)).Children(func() {
				for _, size := range []color.ColorSwatchSize{
					color.SwatchXS, color.SwatchSM, color.SwatchMD,
					color.SwatchLG, color.SwatchXL,
				} {
					color.ColorSwatch(color.ColorSwatchOptions{Color: col, Size: size})
				}
			})
			mygoui.Typography("XS through XL at "+st.Color.Hex(), mygoui.TypographyOptions{
				Type: theme.TypeBodyXS, Muted: true,
			})
		})
	})
}

// colorSwatchShapesExample compares circles and square corners.
func colorSwatchShapesExample(st *colorsState) {
	ui.DynamicOn(st.Color.Color, func(col s.Color) {
		ui.Row().Style(s.Wrap(true), s.Gap(theme.Space12), s.Align(s.Center)).Children(func() {
			for _, shape := range []color.ColorSwatchShape{color.SwatchCircle, color.SwatchSquare} {
				for _, size := range []color.ColorSwatchSize{color.SwatchSM, color.SwatchMD, color.SwatchLG} {
					color.ColorSwatch(color.ColorSwatchOptions{
						Color: col, Shape: shape, Size: size,
					})
				}
			}
		})
	})
}

// colorSwatchSelectedExample shows transparency and the selected checkmark.
func colorSwatchSelectedExample(_ *colorsState) {
	ui.Row().Style(s.Wrap(true), s.Gap(theme.Space12), s.Align(s.Center)).Children(func() {
		color.ColorSwatch(color.ColorSwatchOptions{
			Color: s.RGBA(0x63, 0x66, 0xf1, float32(0x66)/255),
			Label: "Translucent swatch", Size: color.SwatchLG, Selected: true,
		})
		color.ColorSwatch(color.ColorSwatchOptions{
			Color: s.Hex("#0ea5e9"), Label: "Opaque swatch",
			Size: color.SwatchLG, Shape: color.SwatchSquare,
		})
		mygoui.Typography("The checkmark marks the current color.", mygoui.TypographyOptions{
			Type: theme.TypeBodyXS, Muted: true,
		})
	})
}

func colorsSwatchSignal(st *colorsState) *ui.Signal[s.Color] {
	picked := ui.NewSignal(st.Color.Color())
	ui.Watch(st.Color.Color, func(v, _ s.Color) {
		picked.Set(v)
	})
	return picked
}

// colorSwatchPickerCircleExample is the default circular palette.
func colorSwatchPickerCircleExample(st *colorsState) {
	picked := colorsSwatchSignal(st)
	ui.Column().Style(s.Gap(theme.Space12)).Children(func() {
		color.ColorSwatchPicker(color.ColorSwatchPickerOptions{
			Label:    "Brand palette",
			Colors:   color.DefaultSwatches(),
			Value:    picked,
			Size:     color.SwatchLG,
			Shape:    color.SwatchCircle,
			OnChange: func() { st.Color.Set(picked.Peek()) },
		})
		ui.DynamicOn(st.Color.Color, func(s.Color) {
			mygoui.Typography("Selected "+st.Color.Hex(), mygoui.TypographyOptions{
				Type: theme.TypeBodyXS, Muted: true,
			})
		})
	})
}

// colorSwatchPickerSquareExample uses square corners and a smaller size.
func colorSwatchPickerSquareExample(st *colorsState) {
	picked := colorsSwatchSignal(st)
	ui.Column().Style(s.Gap(theme.Space12)).Children(func() {
		color.ColorSwatchPicker(color.ColorSwatchPickerOptions{
			Label:    "Square palette",
			Colors:   color.DefaultSwatches()[:6],
			Value:    picked,
			Size:     color.SwatchMD,
			Shape:    color.SwatchSquare,
			OnChange: func() { st.Color.Set(picked.Peek()) },
		})
		ui.DynamicOn(st.Color.Color, func(s.Color) {
			mygoui.Typography("Selected "+st.Color.Hex(), mygoui.TypographyOptions{
				Type: theme.TypeBodyXS, Muted: true,
			})
		})
	})
}

// colorSwatchPickerReadOnlyExample has no selected value.
func colorSwatchPickerReadOnlyExample(_ *colorsState) {
	ui.Column().Style(s.Gap(theme.Space12)).Children(func() {
		color.ColorSwatchPicker(color.ColorSwatchPickerOptions{
			Label:  "Palette without a selection",
			Colors: color.DefaultSwatches()[:6],
			Size:   color.SwatchMD,
		})
		mygoui.Typography("Without a caller-owned Value the palette shows no current color.", mygoui.TypographyOptions{
			Type: theme.TypeBodyXS, Muted: true,
		})
	})
}

// colorPickerDefaultExample opens the full panel.
func colorPickerDefaultExample(st *colorsState) {
	ui.Row().Style(s.Wrap(true), s.Gap(theme.Space16), s.Align(s.Center)).Children(func() {
		color.ColorPicker(color.ColorPickerOptions{
			Label: "Theme color", State: &st.Color, Open: st.PickerOpen,
		})
		colorsValue(st)
	})
}

// colorPickerCompactExample hides the area and alpha channel.
func colorPickerCompactExample(st *colorsState) {
	ui.Row().Style(s.Wrap(true), s.Gap(theme.Space16), s.Align(s.Center)).Children(func() {
		color.ColorPicker(color.ColorPickerOptions{
			Label: "Compact color", State: &st.Color, Open: st.PickerOpenCompact,
			HideArea: true, HideAlpha: true, HideField: true,
			Swatches: color.DefaultSwatches()[:8],
		})
		mygoui.Typography("A shorter panel keeps the hue track and a small palette.", mygoui.TypographyOptions{
			Type: theme.TypeBodyXS, Muted: true,
		})
	})
}

// colorPickerNoSwatchesExample hides the palette.
func colorPickerNoSwatchesExample(st *colorsState) {
	ui.Row().Style(s.Wrap(true), s.Gap(theme.Space16), s.Align(s.Center)).Children(func() {
		color.ColorPicker(color.ColorPickerOptions{
			Label: "Color without palette", State: &st.Color, Open: st.PickerOpenBare,
			Swatches: []s.Color{},
		})
		mygoui.Typography("An empty swatch list hides the palette entirely.", mygoui.TypographyOptions{
			Type: theme.TypeBodyXS, Muted: true,
		})
	})
}

func colorsValue(st *colorsState) {
	ui.Row().Style(s.Align(s.Center), s.Gap(theme.Space8)).Children(func() {
		mygoui.Typography("Hex", mygoui.TypographyOptions{Type: theme.TypeBodyXS, Muted: true})
		ui.DynamicOn(st.Color.Color, func(s.Color) {
			mygoui.Code(st.Color.Hex())
		})
	})
}
