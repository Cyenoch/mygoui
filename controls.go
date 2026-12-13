package mygoui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Override applies after component defaults. Use ui.Animate in Style to
// replace transitions, or ui.Animate(nil) to disable them for this instance.
type Override struct {
	Style             []s.Attr
	Leading, Trailing func()
	Content           Slot
}

// Slot replaces or styles the default content without replacing its control.
type Slot struct {
	Style  []s.Attr
	Render func() ui.Element
}

func namedControl(control ui.Element, label string, attrs []s.Attr) ui.Element {
	if label != "" {
		control.Label(label)
	}
	return control.Style(attrs...)
}

func (slot Slot) build(render func() ui.Element) {
	if slot.Render != nil {
		render = slot.Render
	}
	render().Style(slot.Style...)
}

func toggleIcon(override *Override, active *ui.Signal[bool], on, off func() *ui.SVG) {
	if override.Content.Render != nil {
		return
	}
	override.Content.Render = func() ui.Element {
		return ui.Icon(func() *ui.SVG {
			if active.Get() {
				return on()
			}
			return off()
		}).BaseStyle(s.Size(16)).ContentTransition(ui.ContentTransition{Animation: defaults.Spring.Snappy})
	}
}

func labeled[Label ui.StringValue](root ui.Element, label Label, override Override, indicator func()) ui.Element {
	return labelContent(root.Label(label), label, override, indicator)
}

func labelContent[Label ui.StringValue](root ui.Element, label Label, override Override, indicator func()) ui.Element {
	return root.Style(override.Style...).Children(func() {
		if indicator != nil {
			indicator()
		}
		if override.Leading != nil {
			override.Leading()
		}
		if text, ok := any(label).(string); !ok || text != "" || override.Content.Render != nil {
			override.Content.build(func() ui.Element {
				return ui.Text(label).BaseStyle(s.NoWrap(true), s.MaxLines(1))
			})
		}
		if override.Trailing != nil {
			override.Trailing()
		}
	})
}

type ButtonVariant uint8

const (
	Primary ButtonVariant = iota
	Secondary
	Ghost
	Danger
)

type Size uint8

const (
	Medium Size = iota
	Small
	Large
)

type ButtonOptions struct {
	Variant  ButtonVariant
	Size     Size
	Override Override
}

var buttonSizes = [...]s.Attr{
	Small:  s.Of(s.MinHeight(32), s.Padding(6, 12), s.Radius(9)),
	Medium: s.Of(s.MinHeight(38), s.Padding(8, 16), s.Radius(12)),
	Large:  s.Of(s.MinHeight(46), s.Padding(10, 20), s.Radius(15)),
}

var buttonFaces = [...]s.Attr{
	Primary: s.Of(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText),
		s.Hover(s.Background(s.Palette.AccentHover)), s.Pressed(s.Background(s.Palette.AccentPressed))),
	Secondary: s.Of(s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Hover(s.Background(s.Palette.SurfaceHover)), s.Pressed(s.Background(s.Palette.SurfacePressed))),
	Ghost: s.Of(s.Hover(s.Background(s.Palette.SurfaceHover)), s.Pressed(s.Background(s.Palette.SurfacePressed))),
	Danger: s.Of(s.TextColor(s.Palette.Danger), s.Background(s.Palette.Danger.Alpha(.06)),
		s.Hover(s.Background(s.Palette.Danger.Alpha(.10))), s.Pressed(s.Background(s.Palette.Danger.Alpha(.14)))),
}

var buttonStyle = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
	s.Gap(7), s.FontWeight(s.Medium), s.Pressed(s.Scale(.975)),
	ui.Animate(&ui.Transition{Animation: defaults.Spring.Snappy, Colors: true, Pose: true}))

func Button[Label ui.StringValue](label Label, options ButtonOptions) ui.Element {
	root := ui.ButtonBase().BaseStyle(buttonStyle, buttonSizes[options.Size], buttonFaces[options.Variant])
	return labeled(root, label, options.Override, nil)
}
