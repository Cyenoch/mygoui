package color

import (
	mygoui "github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/internal/anchored"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/theme"
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ColorPickerOptions configures the color picker: a trigger that opens a
// panel with a color area, channel sliders, a hex field and a palette, all
// editing the same ColorState.
type ColorPickerOptions struct {
	// Label names the trigger for assistive technology.
	Label string
	State *ColorState
	// Open is the caller-owned popover state signal. A nil Open leaves the
	// picker showing only its trigger.
	Open *ui.Signal[bool]
	// Placement places the panel; zero is below the trigger, aligned start.
	Placement mygoui.Placement
	// Flyout opens the panel as a native flyout of the host's window.
	Flyout *mygoui.FlyoutHost
	// Swatches replaces the default palette. An empty, non-nil slice hides
	// the palette.
	Swatches    []mygostyle.Color
	SwatchNames []string
	// HideArea, HideHue, HideAlpha, HideField and HideSwatches omit parts of
	// the panel.
	HideArea, HideHue, HideAlpha, HideField, HideSwatches bool
	Disabled                                              bool
	// OnChange reports that the user picked another color.
	OnChange func()
	// OnOpenChange reports the panel opening or closing through the trigger,
	// Escape or a click outside.
	OnOpenChange func(bool)
}

// defaultSwatchList is the shared palette the picker reads without copying;
// DefaultSwatches hands callers their own copy.
var defaultSwatchList = [...]mygostyle.Color{
	mygostyle.Hex("#ef4444"), mygostyle.Hex("#f97316"), mygostyle.Hex("#eab308"),
	mygostyle.Hex("#22c55e"), mygostyle.Hex("#14b8a6"), mygostyle.Hex("#3b82f6"),
	mygostyle.Hex("#6366f1"), mygostyle.Hex("#a855f7"), mygostyle.Hex("#ec4899"),
	mygostyle.Hex("#71717a"), mygostyle.Hex("#000000"), mygostyle.Hex("#ffffff"),
}

// DefaultSwatches returns the palette a picker shows unless configured
// otherwise: a full hue ring plus black, white and a neutral.
func DefaultSwatches() []mygostyle.Color {
	out := make([]mygostyle.Color, len(defaultSwatchList))
	copy(out, defaultSwatchList[:])
	return out
}

// ColorPicker edits a color through a popup. The trigger shows the color
// and hex value; the panel combines the area, hue and alpha sliders, a hex
// field and a swatch palette, all synchronized through State.
func ColorPicker(o ColorPickerOptions) ui.Element {
	c := ui.Current()
	if c == nil || o.State == nil {
		return ui.Element{}
	}
	s := o.State
	s.init()
	label := o.Label
	if label == "" {
		label = "Color picker"
	}
	root := ui.Row().Style(mygostyle.NoShrink(true), mygostyle.Align(mygostyle.Center))
	root.Children(func() {
		var trigger ui.Element
		expanded := func() bool {
			return o.Open != nil && o.Open.Get()
		}
		hexVal := func() string {
			_ = s.watch()
			return s.Hex()
		}
		trigger = ui.ButtonBase().
			Style(
				mygostyle.Radius(func() float32 { return theme.RadiusScale().SM }),
				mygostyle.Gap(theme.Space(3)),
			).
			Role(ui.RoleColorWell).
			Label(label).
			Expanded(expanded).
			Value(hexVal)
		trigger = style.Disabled(trigger, o.Disabled)
		trigger.OnClick(func() {
			if o.Open != nil && !o.Disabled {
				o.Open.Set(!o.Open.Peek())
			}
		})
		trigger.Children(func() {
			swatch := ui.Box().Style(
				mygostyle.Width(32),
				mygostyle.Height(32),
				mygostyle.NoShrink(true),
				mygostyle.Radius(16),
				mygostyle.Overflow(mygostyle.Clip),
			).Role(ui.RoleNone)
			ui.Effect(func() {
				_ = s.watch()
				swatch.Repaint()
			})
			swatch.Draw(func(p *ui.Painter, r ui.Rect) {
				paintSwatch(p, r, s.Value, 16)
				paintSwatchBorder(p, r, 16)
			})
			style.Text(ui.Text(hexVal), theme.SM()).
				Style(
					mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).Foreground }),
					mygostyle.SingleLine(true),
				)
		})
		if o.Open == nil {
			return
		}
		place := o.Placement
		if place.Side == mygoui.SideAuto && place.Align == mygoui.AlignCenter {
			place.Align = mygoui.AlignStart
		}
		content := func() {
			first := !o.HideArea
			if !o.HideArea {
				ColorArea(ColorAreaOptions{
					Label: "Color area", State: s, Size: 232,
					Disabled: o.Disabled, OnChange: o.OnChange,
					autofocus: true,
				})
			}
			if !o.HideHue {
				ColorSlider(ColorSliderOptions{
					Label: "Hue", State: s, Channel: ChannelHue,
					ShowOutput: true, Disabled: o.Disabled,
					OnChange: o.OnChange, autofocus: !first,
				})
				first = true
			}
			if !o.HideAlpha {
				ColorSlider(ColorSliderOptions{
					Label: "Opacity", State: s, Channel: ChannelAlpha,
					ShowOutput: true, Disabled: o.Disabled,
					OnChange: o.OnChange, autofocus: !first,
				})
				first = true
			}
			if !o.HideField {
				ColorField(ColorFieldOptions{
					Label: "Hex", State: s, FullWidth: true,
					Disabled: o.Disabled, OnChange: o.OnChange,
					autofocus: !first,
				})
			}
			if !o.HideSwatches {
				swatches := o.Swatches
				if swatches == nil {
					swatches = defaultSwatchList[:]
				}
				if len(swatches) > 0 {
					picked := ui.NewSignal(s.Value)
					ui.Watch(s.Color, func(v, _ mygostyle.Color) {
						picked.Set(v)
					})
					ColorSwatchPicker(ColorSwatchPickerOptions{
						Label: "Swatches", Colors: swatches,
						Names: o.SwatchNames, Value: picked,
						Size: SwatchSM, Disabled: o.Disabled,
						OnChange: func() {
							s.Set(picked.Peek())
							if o.OnChange != nil {
								o.OnChange()
							}
						},
					})
				}
			}
		}

		var inPanel bool
		mounted := false
		ui.Watch(o.Open.Get, func(isOpen, wasOpen bool) {
			if !mounted {
				mounted = true
				return
			}
			if !isOpen && wasOpen && inPanel {
				inPanel = false
				trigger.Focus()
			}
			if o.OnOpenChange != nil && isOpen != wasOpen {
				o.OnOpenChange(isOpen)
			}
		})

		if anchored.Flyout(o.Flyout, trigger, o.Open, anchored.FlyoutSpec{
			Placement: place, Fallback: mygoui.SideBottom, Label: label,
			Body: func() {
				ui.Column().Style(
					mygostyle.Width(248),
					mygostyle.Gap(theme.Space(3)),
					mygostyle.Padding(theme.Space(2), theme.Space(2), theme.Space(3), theme.Space(2)),
				).Children(func() { content() })
			},
		}) {
			return
		}

		anchoredPlacement := anchored.Placement(place, mygoui.SideBottom)
		ui.PopoverBase(trigger, o.Open, func(panel ui.Element) {
			anchored.Surface(panel, theme.RadiusScale().LG)
			panel.Style(
				mygostyle.Width(248),
				mygostyle.Shrink(0),
				mygostyle.Direction(mygostyle.Vertical),
				mygostyle.Gap(theme.Space(3)),
				mygostyle.Padding(theme.Space(2), theme.Space(2), theme.Space(3), theme.Space(2)),
				anchored.MotionAttr(anchored.Side(place, mygoui.SideBottom), false),
			).Label(label)
			panel.Children(func() { content() })
			panel.OnFocus(func(bool) {
				inPanel = panel.FocusWithin()
			})
			ui.Effect(func() {
				if panel.FocusWithin() {
					inPanel = true
				}
			})
		}, anchoredPlacement)
	})
	return root
}
