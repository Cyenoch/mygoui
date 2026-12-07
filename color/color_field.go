package color

import (
	"github.com/Cyenoch/mygoui/internal/formstyle"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ColorFieldOptions configures the hex color field. Its editing buffer
// lives in State, so one field edits one ColorState.
type ColorFieldOptions struct {
	// Label names the input; it defaults to "Hex".
	Label       string
	Description string
	// Error replaces the built-in invalid-hex message.
	Error       string
	Placeholder string
	State       *ColorState
	Disabled    bool
	Required    bool
	FullWidth   bool
	// OnChange reports that the text parsed as another color.
	OnChange func()

	// autofocus focuses the input as it appears, when the picker's panel
	// opens.
	autofocus bool
}

// ColorField is a hex color field. It accepts #rgb, #rgba, #rrggbb
// and #rrggbbaa; text that does not parse keeps the last valid color and shows
// an error announced with RoleStatus.
func ColorField(o ColorFieldOptions) ui.Element {
	c := ui.Current()
	if c == nil || o.State == nil {
		return ui.Element{}
	}
	s := o.State
	s.init()
	initFieldState(s)

	label := o.Label
	if label == "" {
		label = "Hex"
	}
	displayLabel := label
	if o.Required {
		displayLabel += " *"
	}
	placeholder := o.Placeholder
	if placeholder == "" {
		placeholder = "#000000"
	}

	invalid := func() bool {
		return o.Error != "" || s.field.invalid.Get()
	}
	errorMsg := func() string {
		if o.Error != "" {
			return o.Error
		}
		if s.field.invalid.Get() {
			return locale.M().Invalid
		}
		return ""
	}

	ui.Watch(s.Color, func(v, _ mygostyle.Color) {
		if v != s.field.seen {
			s.field.text.Set(s.Hex())
			s.field.seen = v
			s.field.invalid.Set(false)
		}
	})

	attrs := []mygostyle.Attr{
		mygostyle.Gap(theme.Space(2)),
		mygostyle.MinWidth(0),
		mygostyle.FontSize(func() float32 { return theme.ScaleFor(c, theme.Label().Size) }),
		mygostyle.FontWeight(mygostyle.Weight(theme.WeightNormal)),
		mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).Foreground }),
	}
	if o.FullWidth {
		attrs = append(attrs, mygostyle.Width(mygostyle.Fill))
	}

	f := ui.Field(displayLabel, func() {
		groupAttrs := []mygostyle.Attr{
			mygostyle.Height(func() float32 { return theme.ScaleFor(c, theme.HeightInput) }),
			mygostyle.MinWidth(0),
			mygostyle.Align(mygostyle.Center),
			mygostyle.Gap(theme.Space(2)),
			mygostyle.Padding(0, theme.Space(3), 0, theme.Space(3)),
		}
		if o.FullWidth {
			groupAttrs = append(groupAttrs, mygostyle.Width(mygostyle.Fill))
		}
		group := ui.Row().Style(groupAttrs...)

		var input ui.Element
		group.Children(func() {
			swatchRadius := func() float32 { return theme.RadiusScale().LG }
			swatchSize := func() float32 { return theme.ScaleFor(c, 16) }
			swatch := ui.Box().Style(
				mygostyle.Width(swatchSize),
				mygostyle.Height(swatchSize),
				mygostyle.NoShrink(true),
				mygostyle.Radius(swatchRadius),
				mygostyle.Overflow(mygostyle.Clip),
			).Role(ui.RoleNone)
			ui.Effect(func() {
				_ = s.watch()
				swatch.Repaint()
			})
			swatch.Draw(func(p *ui.Painter, r ui.Rect) {
				rad := theme.RadiusScale().LG
				paintSwatch(p, r, s.Value, rad)
				paintSwatchBorder(p, r, rad)
			})

			ed := ui.TextInputBase(s.field.text).
				Placeholder(placeholder).
				Style(
					mygostyle.Grow(1),
					mygostyle.MinWidth(func() float32 { return theme.ScaleFor(c, 120) }),
				)
			if o.autofocus {
				ed.AutoFocus()
			}
			ed.OnChange(func() {
				parsed, err := ParseHex(s.field.text.Peek())
				if err != nil {
					s.field.invalid.Set(true)
					return
				}
				s.field.invalid.Set(false)
				if parsed == s.Value {
					s.field.seen = s.Value
					return
				}
				s.Set(parsed)
				s.field.seen = s.Value
				if o.OnChange != nil {
					o.OnChange()
				}
			})
			input = formstyle.Text(ed)
		})
		formstyle.SurfaceFocusedFunc(group, func() bool { return input.Focused() }, invalid, func() bool { return o.Disabled })
	})
	f.Style(attrs...).Disabled(o.Disabled).Invalid(invalid)

	f.Children(func() {
		ui.Show(func() bool { return o.Description != "" && !invalid() }, func() {
			f.DescribedBy(colorFieldHelpText(c, func() string { return o.Description }, func() mygostyle.Color { return theme.ColorsFor(c).Muted }))
		})
		ui.Show(invalid, func() {
			f.ErrorMessage(colorFieldHelpText(c, errorMsg, func() mygostyle.Color { return theme.ColorsFor(c).Danger }).Role(ui.RoleStatus))
		})
	})

	_ = style.Disabled
	return f.Element
}

func colorFieldHelpText(c *ui.Context, text func() string, color func() mygostyle.Color) ui.Element {
	return ui.Text(text).Style(
		mygostyle.Font(func() string { return theme.FontFamily() }),
		mygostyle.FontSize(func() float32 { return theme.ScaleFor(c, theme.HelpText().Size) }),
		mygostyle.FontWeight(mygostyle.Weight(theme.HelpText().Weight)),
		mygostyle.TextColor(color),
	)
}

func initFieldState(s *ColorState) {
	if s.field.text == nil {
		s.field.text = ui.NewSignal(s.Hex())
		s.field.seen = s.Value
		s.field.ready = true
	}
	if s.field.invalid == nil {
		s.field.invalid = ui.NewSignal(false)
	}
}
