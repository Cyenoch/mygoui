package color

import (
	"slices"
	"strings"

	"github.com/Cyenoch/mygoui/internal/motion"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// swatchHoverScale is a picker swatch's hover face. The swatch shows the
// color itself, which a tint would change, so hover grows it instead, at once
// as every hover shows.
const swatchHoverScale = 1.1

// ColorSwatchSize is the swatch scale.
type ColorSwatchSize uint8

// Swatch sizes.
const (
	SwatchMD ColorSwatchSize = iota
	SwatchXS
	SwatchSM
	SwatchLG
	SwatchXL
)

// side returns the size's side in DIPs.
func (s ColorSwatchSize) side() float32 {
	switch s {
	case SwatchXS:
		return 16
	case SwatchSM:
		return 24
	case SwatchLG:
		return 36
	case SwatchXL:
		return 40
	}
	return 32
}

// ColorSwatchShape is the swatch shape.
type ColorSwatchShape uint8

// Swatch shapes.
const (
	SwatchCircle ColorSwatchShape = iota
	SwatchSquare
)

func swatchRadius(size ColorSwatchSize, shape ColorSwatchShape) float32 {
	if shape == SwatchSquare {
		return 6
	}
	switch size {
	case SwatchXS:
		return 8
	case SwatchSM:
		return 12
	case SwatchLG, SwatchXL:
		return 24
	}
	return 16
}

// ColorSwatchOptions configures a color chip. Label names the color for
// assistive technology; it defaults to the hex value.
type ColorSwatchOptions struct {
	Color        mygostyle.Color
	Label        string
	Size         ColorSwatchSize
	Shape        ColorSwatchShape
	Selected     bool
	SelectedFunc func() bool
}

// ColorSwatch is a color chip: the color over a checkerboard for
// transparency, with a hairline border and a native accessible name.
func ColorSwatch(o ColorSwatchOptions) ui.Element {
	c := ui.Current()
	if c == nil {
		return ui.Element{}
	}
	side := o.Size.side()
	radius := swatchRadius(o.Size, o.Shape)
	label := o.Label
	if label == "" {
		label = FormatHex(o.Color)
	}
	isSelected := func() bool {
		if o.SelectedFunc != nil {
			return o.SelectedFunc()
		}
		return o.Selected
	}
	e := ui.Box().Style(
		mygostyle.Width(side),
		mygostyle.Height(side),
		mygostyle.NoShrink(true),
		mygostyle.Radius(radius),
		mygostyle.Overflow(mygostyle.Clip),
	).Role(ui.RoleImage).Label(label).
		Description(func() string {
			if isSelected() {
				return locale.M().Selected
			}
			return ""
		})

	tick := motion.Progress(isSelected)
	ui.Effect(func() {
		_ = tick.Get()
		_ = isSelected()
		e.Repaint()
	})
	e.Draw(func(p *ui.Painter, r ui.Rect) {
		paintSwatch(p, r, o.Color, radius)
		paintSwatchBorder(p, r, radius)
		if v := tick.Peek(); v > 0 {
			drawn := float32(1)
			if isSelected() {
				drawn = v
			}
			ink := mygostyle.RGB(255, 255, 255)
			if luminance(o.Color) > 0.6 {
				ink = mygostyle.RGB(0, 0, 0)
			}
			paintCheckmark(p, r, ink.Alpha(v), drawn)
		}
	})
	return e
}

// ColorSwatchPickerLayout stacks the swatch grid or runs it as a column.
type ColorSwatchPickerLayout uint8

// Swatch picker layouts.
const (
	SwatchGrid ColorSwatchPickerLayout = iota
	SwatchStack
)

// ColorSwatchPickerOptions configures a single-choice palette.
type ColorSwatchPickerOptions struct {
	// Label names the group for assistive technology.
	Label  string
	Colors []mygostyle.Color
	// Names optionally names each color in turn, such as "Ocean". Missing or
	// empty names fall back to the color's hex value.
	Names []string
	// Value is the caller-owned selection signal. A click or the arrow keys
	// choose a color into it. A nil Value keeps the choice inside the picker.
	Value    *ui.Signal[mygostyle.Color]
	Size     ColorSwatchSize
	Shape    ColorSwatchShape
	Layout   ColorSwatchPickerLayout
	Disabled bool
	// OnChange reports that the user chose another color.
	OnChange func()
}

// ColorSwatchPicker is a palette of swatches. It is a native radio
// group: Tab reaches the chosen swatch, arrows rove among them and choose,
// and Space or Enter chooses the focused one.
func ColorSwatchPicker(o ColorSwatchPickerOptions) ui.Element {
	c := ui.Current()
	if c == nil {
		return ui.Element{}
	}
	side := o.Size.side()
	itemRadius := pickerRadii(o.Size, o.Shape)
	border := float32(2)
	switch o.Size {
	case SwatchXS:
		border = 1
	case SwatchLG, SwatchXL:
		border = 3
	}
	label := o.Label
	if label == "" {
		label = "Swatches"
	}
	cursor := mygostyle.CursorPointer
	if o.Disabled {
		cursor = mygostyle.CursorDefault
	}
	content := side - 2*border

	initIdx := -1
	if o.Value != nil {
		initIdx = slices.Index(o.Colors, o.Value.Peek())
	}
	selected := ui.NewSignal(initIdx)
	if o.Value != nil {
		ui.Watch(o.Value.Get, func(v, _ mygostyle.Color) {
			if idx := slices.Index(o.Colors, v); idx != selected.Peek() {
				selected.Set(idx)
			}
		})
	}

	groupAttrs := []mygostyle.Attr{
		mygostyle.Gap(theme.Space(2)),
		mygostyle.Align(mygostyle.Center),
	}
	if o.Layout == SwatchStack {
		groupAttrs = append(groupAttrs, mygostyle.Direction(mygostyle.Vertical), mygostyle.Shrink(0))
	} else {
		groupAttrs = append(groupAttrs, mygostyle.Direction(mygostyle.Horizontal), mygostyle.Wrap(true), mygostyle.Width(mygostyle.Fill))
	}

	group := ui.RadioGroup(func() {
		m := theme.Motion()
		for i, col := range o.Colors {
			i, col := i, col
			name := pickerName(o, i, col)
			chosen := func() bool { return selected.Get() == i }
			borderCol := motion.Color(func() mygostyle.Color {
				if chosen() {
					return col
				}
				return mygostyle.Transparent
			})
			hovered := ui.NewSignal(false)

			item := ui.RadioBase(selected, i).
				Style(
					mygostyle.Width(side),
					mygostyle.Height(side),
					mygostyle.Align(mygostyle.Center),
					mygostyle.Justify(mygostyle.Center),
					mygostyle.NoShrink(true),
					mygostyle.Radius(itemRadius),
					mygostyle.Cursor(cursor),
					mygostyle.BorderWidth(border),
					mygostyle.BorderColor(borderCol.Get),
				).
				FocusRing(true).
				Label(name).
				Tooltip(name)
			item.OnHover(func(in bool) { hovered.Set(in) })

			item.Children(func() {
				chosenScale := ui.AnimateTo(func() float32 {
					if chosen() {
						return 0.77
					}
					return 1
				}, ui.Animation{Duration: m.State, Ease: m.Ease})

				innerRadius := itemRadius
				if o.Shape == SwatchSquare && o.Size == SwatchSM && chosen() {
					innerRadius = 6
				}
				// Hover grows the outer wrapper instantaneously while the chosen
				// inner swatch shrinks smoothly over the state motion duration.
				ui.Box().Style(
					mygostyle.Width(content),
					mygostyle.Height(content),
					mygostyle.Scale(func() float32 {
						if !chosen() && hovered.Get() && !o.Disabled {
							return swatchHoverScale
						}
						return 1
					}),
				).Role(ui.RoleNone).Children(func() {
					swatch := ui.Box().Style(
						mygostyle.Width(content),
						mygostyle.Height(content),
						mygostyle.Scale(chosenScale.Get),
					).Role(ui.RoleNone)
					swatch.Draw(func(p *ui.Painter, r ui.Rect) {
						rad := itemRadius
						if o.Shape == SwatchSquare && o.Size == SwatchSM && chosen() {
							rad = 6
						}
						paintSwatch(p, r, col, rad)
					})
					_ = innerRadius
				})

				ink := mygostyle.RGB(255, 255, 255)
				if luminance(col) > 0.5 {
					ink = mygostyle.RGB(0, 0, 0)
				}
				checkScale := ui.AnimateTo(func() float32 {
					if chosen() {
						return 1
					}
					return 0.8
				}, ui.Animation{Duration: m.State, Ease: m.Ease})
				checkOpacity := ui.AnimateTo(func() float32 {
					if chosen() {
						return 1
					}
					return 0
				}, ui.Animation{Duration: m.State, Ease: m.Ease, NonMotion: true})

				check := ui.Box().Style(
					mygostyle.Position(mygostyle.Absolute),
					mygostyle.Left(0),
					mygostyle.Top(0),
					mygostyle.Width(content),
					mygostyle.Height(content),
					mygostyle.Scale(checkScale.Get),
					mygostyle.Opacity(checkOpacity.Get),
				).Role(ui.RoleNone)
				check.Draw(func(p *ui.Painter, r ui.Rect) {
					paintCheckmark(p, r, ink, 1)
				})
			})

			item.OnChange(func() {
				if o.Value != nil {
					o.Value.Set(col)
				}
				if o.OnChange != nil {
					o.OnChange()
				}
			})
		}
	}).Style(groupAttrs...).Label(label).Disabled(o.Disabled)

	return style.Disabled(group, o.Disabled)
}

func pickerRadii(size ColorSwatchSize, shape ColorSwatchShape) (item float32) {
	if shape == SwatchSquare {
		switch size {
		case SwatchXS:
			return 6
		case SwatchSM:
			return 8
		}
		return 12
	}
	switch size {
	case SwatchXS:
		return 8
	case SwatchSM:
		return 12
	case SwatchLG, SwatchXL:
		return 24
	}
	return 16
}

func pickerName(o ColorSwatchPickerOptions, i int, col mygostyle.Color) string {
	if i < len(o.Names) {
		if name := strings.TrimSpace(o.Names[i]); name != "" {
			return name
		}
	}
	return FormatHex(col)
}
