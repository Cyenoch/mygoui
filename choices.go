package mygoui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type Choice struct {
	Label          string
	Disabled       func() bool
	Override       Override
	RadioIndicator Slot
}

type Choices struct {
	Label string
	Items []Choice
	Style []s.Attr
}

type ToggleItem struct {
	Choice
	On *ui.Signal[bool]
}

var (
	radioFace    = s.Of(markFace, s.Radius(9))
	radioDot     = s.Of(markGlyph, s.Size(8), s.Radius(4), s.Background(s.Palette.AccentText))
	choiceRow    = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.NoShrink(true))
	tabList      = s.Of(choiceRow, s.Gap(4))
	chipRow      = s.Of(s.Direction(s.Horizontal), s.Gap(6), s.Wrap(true))
	choiceButton = s.Of(buttonStyle, buttonSizes[Small], buttonFaces[Ghost], s.TextColor(s.Palette.TextMuted),
		s.Hover(s.TextColor(s.Palette.Text)), s.Checked(s.TextColor(s.Palette.Text)))
	tabFace = s.Of(choiceButton, s.Radius(0), s.BorderWidth(0, 0, 2, 0), s.BorderColor(s.Transparent),
		s.Checked(s.BorderColor(s.Palette.Focus)))
	tray        = s.Of(choiceRow, s.Gap(3), s.Padding(3), s.Radius(12), s.Background(s.LightDark(s.Palette.SurfaceHover, s.Palette.Surface)))
	segmentFace = s.Of(choiceButton, s.Hover(s.Background(s.LightDark(s.Palette.SurfacePressed, s.Palette.SurfaceHover))),
		s.Checked(s.Background(s.LightDark(s.Palette.Surface, s.Palette.SurfacePressed)), s.Shadow(s.BoxShadow{Y: 1, Blur: 3, Color: s.RGB(0, 0, 0).Alpha(.09)})))
	chipFace = s.Of(choiceButton, s.Radius(18), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Checked(s.Background(s.Palette.Accent.Alpha(.10)), s.BorderColor(s.Palette.Focus)))
	radioCardRow = s.Of(checkRow, s.Padding(14), s.Radius(14), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Background(s.Palette.Surface), s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.Checked(s.Background(s.Palette.Accent.Alpha(.06)), s.BorderColor(s.Palette.Focus)), checkMotion)
)

func (choice Choice) setup(root ui.Element) ui.Element {
	if choice.Disabled != nil {
		root.Disabled(choice.Disabled)
	}
	return root
}

func (choice Choice) button(root ui.Element, face s.Attr) {
	labeled(choice.setup(root).BaseStyle(face), choice.Label, choice.Override, nil)
}

func (choices Choices) row(root ui.Element, item func() ui.Element, face s.Attr) ui.Element {
	return root.Label(choices.Label).Style(choices.Style...).Children(func() {
		for _, choice := range choices.Items {
			choice.button(item(), face)
		}
	})
}

func Tabs(selected *ui.Signal[int], choices Choices) ui.Element {
	parts := ui.TabsBase(selected)
	return choices.row(parts.List.BaseStyle(tabList), parts.Tab, tabFace)
}

func SegmentedControl(selected *ui.Signal[int], choices Choices) ui.Element {
	parts := ui.SegmentedBase(selected)
	return choices.row(parts.Group.BaseStyle(tray), parts.Segment, segmentFace)
}

func RadioGroup(selected *ui.Signal[int], choices Choices) ui.Element {
	return radios(selected, choices, checkRow)
}

func RadioCards(selected *ui.Signal[int], choices Choices) ui.Element {
	return radios(selected, choices, radioCardRow)
}

func radios(selected *ui.Signal[int], choices Choices, row s.Attr) ui.Element {
	active := ui.NewSelector(selected)
	return ui.RadioGroup(func() {
		for index, choice := range choices.Items {
			root := choice.setup(ui.RadioBase(selected, index))
			options := CheckOptions{Override: choice.Override, Indicator: choice.RadioIndicator}
			options.build(root, choice.Label, row, func() ui.Element {
				return selectionMark(func() bool { return active.Is(index) }, radioFace, func() ui.Element {
					return ui.Box().BaseStyle(radioDot)
				})
			})
		}
	}).Label(choices.Label).Style(choices.Style...)
}

func ToggleGroup(label string, items []ToggleItem, style ...s.Attr) ui.Element {
	group := ui.ToggleGroup(func() { buildToggles(items, segmentFace) })
	return group.Element.Label(label).BaseStyle(tray).Style(style...)
}

func ChipGroup(label string, items []ToggleItem, style ...s.Attr) ui.Element {
	return ui.Row().Role(ui.RoleGroup).Label(label).FocusGroup(ui.Horizontal).BaseStyle(chipRow).Style(style...).Children(func() {
		buildToggles(items, chipFace)
	})
}

func buildToggles(items []ToggleItem, face s.Attr) {
	for _, item := range items {
		item.button(ui.ToggleBase(item.On), face)
	}
}
