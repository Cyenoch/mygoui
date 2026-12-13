package mygoui

import (
	"github.com/Cyenoch/mygoicons/lucide"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type CheckOptions struct {
	Override  Override
	Indicator Slot
}

var (
	checkRow      = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.NoShrink(true), s.Gap(9), s.MinHeight(28), s.Radius(6))
	checkMotion   = ui.Animate(&ui.Transition{Animation: defaults.Spring.Snappy, Pose: true, Colors: true})
	indicatorFace = s.Of(s.NoShrink(true), s.Background(s.Palette.Surface), s.BorderWidth(1),
		s.BorderColor(s.Palette.BorderStrong), s.GroupHover(s.Background(s.Palette.SurfaceHover)),
		s.GroupPressed(s.Scale(.96)), s.Checked(s.Background(s.Palette.Accent), s.BorderColor(s.Palette.Accent)), checkMotion)
	markFace    = s.Of(indicatorFace, s.Size(18), s.Radius(6), s.Align(s.Center), s.Justify(s.Center))
	markGlyph   = s.Of(s.Scale(0), s.Checked(s.Scale(1)), checkMotion)
	checkGlyph  = s.Of(markGlyph, s.Size(14), s.TextColor(s.Palette.AccentText))
	switchFace  = s.Of(indicatorFace, s.Direction(s.Horizontal), s.Align(s.Center), s.Width(36), s.Height(22), s.Radius(11), s.Padding(2), s.Background(s.Palette.SurfacePressed), s.Checked(s.Justify(s.End)))
	switchThumb = s.Of(s.Size(16), s.Radius(8), s.Background(s.Palette.Text), s.Checked(s.Background(s.Palette.AccentText)),
		ui.Animate(&ui.Transition{Animation: defaults.Spring.Snappy, Position: true, Colors: true}))
)

func (options CheckOptions) build(root ui.Element, label string, row s.Attr, render func() ui.Element) ui.Element {
	return labeled(root.Group().BaseStyle(row), label, options.Override, func() { options.Indicator.build(render) })
}

func selectionMark(active func() bool, face s.Attr, glyph func() ui.Element) ui.Element {
	return ui.Box().BaseStyle(face).Checked(active).Children(func() {
		glyph().Checked(active)
	})
}

func checkMark[Icon ui.SVGValue](active func() bool, icon Icon) ui.Element {
	return selectionMark(active, markFace, func() ui.Element { return ui.Icon(icon).BaseStyle(checkGlyph) })
}

func Checkbox(checked *ui.Signal[bool], label string, options CheckOptions) ui.Element {
	return options.build(ui.CheckboxBase(checked), label, checkRow, func() ui.Element {
		return checkMark(checked.Get, lucide.Check())
	})
}

func CheckboxState(state *ui.Signal[ui.CheckState], label string, options CheckOptions) ui.Element {
	return options.build(ui.CheckboxStateBase(state), label, checkRow, func() ui.Element {
		return checkMark(func() bool { return state.Get() != ui.CheckOff }, func() *ui.SVG {
			if state.Get() == ui.CheckMixed {
				return lucide.Minus()
			}
			return lucide.Check()
		})
	})
}

func Switch(on *ui.Signal[bool], label string, options CheckOptions) ui.Element {
	return options.build(ui.SwitchBase(on), label, checkRow, func() ui.Element {
		return ui.Box().BaseStyle(switchFace).Checked(on).Children(func() {
			ui.Box().BaseStyle(switchThumb).Checked(on)
		})
	})
}
