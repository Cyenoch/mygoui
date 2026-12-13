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
	checkRow      = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(9), s.MinHeight(28), s.Radius(6))
	checkMotion   = ui.Animate(&ui.Transition{Animation: defaults.Spring.Snappy, Pose: true, Colors: true})
	indicatorFace = s.Of(s.NoShrink(true), s.Background(s.Palette.Surface), s.BorderWidth(1),
		s.BorderColor(s.Palette.BorderStrong), s.GroupHover(s.Background(s.Palette.SurfaceHover)),
		s.GroupPressed(s.Scale(.96)), checkMotion)
	markFace     = s.Of(indicatorFace, s.Size(18), s.Radius(6), s.Align(s.Center), s.Justify(s.Center))
	selectedFace = s.Of(s.Background(s.Palette.Accent), s.BorderColor(s.Palette.Accent),
		s.GroupHover(s.Background(s.Palette.AccentHover), s.BorderColor(s.Palette.AccentHover)))
	switchFace  = s.Of(indicatorFace, s.Direction(s.Horizontal), s.Align(s.Center), s.Width(36), s.Height(22), s.Radius(11), s.Padding(2), s.Background(s.Palette.SurfacePressed))
	switchThumb = s.Of(s.Size(16), s.Radius(8), s.Background(s.Palette.Text),
		ui.Animate(&ui.Transition{Animation: defaults.Spring.Snappy, Position: true, Colors: true}))
)

func (options CheckOptions) build(root ui.Element, label string, render func() ui.Element) ui.Element {
	return labeled(root.Group().BaseStyle(checkRow), label, options.Override, func() { options.Indicator.build(render) })
}

func selectionMark(active func() bool, face s.Attr, glyph func() ui.Element) ui.Element {
	return ui.Box().BaseStyle(face).Style(s.When(active, selectedFace)).Children(func() {
		glyph().Style(s.TextColor(s.Palette.AccentText), s.Scale(0), checkMotion).
			Style(s.When(active, s.Scale(1)))
	})
}

func checkMark[Icon ui.SVGValue](active func() bool, icon Icon) ui.Element {
	return selectionMark(active, markFace, func() ui.Element { return ui.Icon(icon).BaseStyle(s.Size(14)) })
}

func Checkbox(checked *ui.Signal[bool], label string, options CheckOptions) ui.Element {
	return options.build(ui.CheckboxBase(checked), label, func() ui.Element {
		return checkMark(checked.Get, lucide.Check())
	})
}

func CheckboxState(state *ui.Signal[ui.CheckState], label string, options CheckOptions) ui.Element {
	return options.build(ui.CheckboxStateBase(state), label, func() ui.Element {
		return checkMark(func() bool { return state.Get() != ui.CheckOff }, func() *ui.SVG {
			if state.Get() == ui.CheckMixed {
				return lucide.Minus()
			}
			return lucide.Check()
		})
	})
}

func Switch(on *ui.Signal[bool], label string, options CheckOptions) ui.Element {
	return options.build(ui.SwitchBase(on), label, func() ui.Element {
		return ui.Box().BaseStyle(switchFace).Style(s.When(on, selectedFace, s.Justify(s.End))).Children(func() {
			ui.Box().BaseStyle(switchThumb).Style(s.When(on, s.Background(s.Palette.AccentText)))
		})
	})
}
