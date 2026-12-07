package gallery

import (
	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/navigation"
	"github.com/Cyenoch/mygoui/overlay"
	"github.com/Cyenoch/mygoui/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// appearanceRadii are the radius bases the gallery offers.
var appearanceRadii = []float32{4, 10, 16}

// appearanceButton opens the theme controls in a popover, so changing them
// never moves the page.
func appearanceButton(s *State) {
	c := ui.Current()
	anchor := mygoui.Button(mygoui.ButtonOptions{
		Label: "Appearance",
		IconFunc: func() *ui.SVG {
			if s.Dark.Get() {
				return lucide.Moon()
			}
			return lucide.Sun()
		},
		IconOnly:    true,
		VariantFunc: func() mygoui.ButtonVariant { return buttonFor(s.AppearanceOpen.Get()) },
		Size:        theme.ButtonSmall,
		OnClick:     func() { s.AppearanceOpen.Set(!s.AppearanceOpen.Peek()) },
	}).Role(ui.RoleToggleButton).Checked(s.AppearanceOpen).Style(style.NoShrink(true), style.AlignSelf(style.Center))
	overlay.Popover(anchor, s.AppearanceOpen, overlay.PopoverOptions{
		Label:     "Appearance settings",
		Placement: mygoui.Placement{Side: mygoui.SideBottom, Align: mygoui.AlignEnd},
		WidthFunc: func() float32 { return theme.ScaleFor(c, 264) },
		Flyout:    &s.Flyouts,
		Body:      func() { appearanceControls(s) },
	})
}

func appearanceControls(s *State) {
	ui.Column().Style(style.Width(style.Fill), style.Gap(theme.Space16)).Children(func() {
		mode := ui.NewSignal(0)
		ui.Watch(s.Dark.Get, func(dark, _ bool) {
			if dark {
				mode.Set(1)
			} else {
				mode.Set(0)
			}
		})
		appearanceRow("Mode", func() {
			navigation.SegmentedControl(navigation.SegmentedControlOptions{
				Selected: mode, Label: "Mode",
				Items:    []navigation.TabOptions{{Label: "Light"}, {Label: "Dark"}},
				OnChange: func(i int) { s.setDark(i == 1) },
			}).Key("mode")
		})
		if !s.SystemFontOnly {
			font := ui.NewSignal(0)
			ui.Watch(s.SystemFont.Get, func(sys, _ bool) {
				if sys {
					font.Set(1)
				} else {
					font.Set(0)
				}
			})
			appearanceRow("Font", func() {
				navigation.SegmentedControl(navigation.SegmentedControlOptions{
					Selected: font, Label: "Font",
					Items:    []navigation.TabOptions{{Label: "Cal Sans"}, {Label: "System"}},
					OnChange: func(i int) { s.SystemFont.Set(i == 1) },
				}).Key("font")
			})
		}
		radius := ui.NewSignal(1)
		ui.Watch(s.Radius.Get, func(cur, _ float32) {
			for i, r := range appearanceRadii {
				if cur == r {
					radius.Set(i)
					return
				}
			}
		})
		items := make([]navigation.TabOptions, len(appearanceRadii))
		for i, r := range appearanceRadii {
			items[i] = navigation.TabOptions{Label: radiusLabel(r)}
		}
		appearanceRow("Radius", func() {
			navigation.SegmentedControl(navigation.SegmentedControlOptions{
				Selected: radius, Label: "Radius", Items: items,
				OnChange: func(i int) { s.Radius.Set(appearanceRadii[i]) },
			}).Key("radius")
		})
		appearanceRow("Primary", func() { swatches(s) })
	})
}

// appearanceRow is one labelled control line in the appearance popover.
func appearanceRow(label string, control func()) {
	ui.Column().Key(label).Style(style.Width(style.Fill), style.Gap(theme.Space8)).Children(func() {
		mygoui.Typography(label, mygoui.TypographyOptions{Type: theme.TypeBodyXS, Muted: true})
		control()
	})
}

func radiusLabel(r float32) string {
	switch r {
	case 4:
		return "Small"
	case 16:
		return "Large"
	}
	return "Medium"
}
