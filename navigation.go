package mygoui

import (
	"fmt"

	"github.com/Cyenoch/mygoicons/lucide"
	style "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type Disclosure struct {
	Title      string
	Open       *ui.Signal[bool]
	Disabled   func() bool
	Trigger    Override
	PanelStyle []style.Attr
	Content    func()
}

var (
	disclosureFace = style.Of(choiceRow, buttonFaces[Ghost], style.Padding(10, 12), style.Gap(8),
		style.Justify(style.SpaceBetween), style.FontWeight(style.Medium), style.Radius(10))
	disclosureArrow = style.Of(style.Size(16), style.NoShrink(true), style.TextColor(style.Palette.TextMuted),
		style.Checked(style.Rotate(180)), ui.Animate(&ui.Transition{Animation: defaults.Spring.Snappy, Pose: true}))
	disclosurePanel = style.Of(style.NoShrink(true), style.Padding(4, 12, 12, 12), style.Gap(8),
		ui.Animate(&ui.Transition{Animation: defaults.Spring.Smooth}), style.Enter(style.Collapse(true)), style.Exit(style.Collapse(true)))
	pageRow = style.Of(choiceRow, style.Gap(8), style.AlignSelf(style.Start))
)

func (section Disclosure) build(parts *ui.CollapsibleParts) {
	trigger := parts.Trigger.BaseStyle(disclosureFace)
	if section.Disabled != nil {
		trigger.Disabled(section.Disabled)
	}
	if section.Trigger.Trailing == nil {
		section.Trigger.Trailing = func() {
			ui.Icon(lucide.ChevronDown()).BaseStyle(disclosureArrow).Checked(section.Open).AccessHidden(true)
		}
	}
	labeled(trigger, section.Title, section.Trigger, nil)
	parts.Panel(func(panel ui.Element) {
		panel.BaseStyle(disclosurePanel).Style(section.PanelStyle...)
		section.Content()
	})
}

func Collapsible(section Disclosure, attrs ...style.Attr) ui.Element {
	return ui.Column().BaseStyle(style.NoShrink(true)).Style(attrs...).Children(func() {
		section.build(ui.CollapsibleBase(section.Open))
	})
}

func Accordion(sections []Disclosure, attrs ...style.Attr) ui.Element {
	parts := ui.AccordionBase()
	return parts.Root.BaseStyle(surfaceFace).Style(attrs...).Children(func() {
		for index, section := range sections {
			if index != 0 {
				Separator()
			}
			section.build(parts.Item(section.Open))
		}
	})
}

func Breadcrumb[Path ui.ListValue[string]](path Path, label string, choose func(int), attrs ...style.Attr) ui.Element {
	return namedControl(ui.Breadcrumbs(path, choose), label, attrs)
}

type PaginationState struct {
	count ui.Reader[int]
	size  int
	page  *ui.Signal[int]
}

func NewPagination(count ui.Reader[int], size int) *PaginationState {
	if size <= 0 {
		panic("mygoui: page size must be positive")
	}
	pages := &PaginationState{count: count, size: size, page: ui.NewSignal(1)}
	ui.Watch(pages.Pages, func(_, _ int) {
		pages.GoTo(pages.page.Peek())
	})
	return pages
}

func (pages *PaginationState) Pages() int {
	count := pages.count.Get()
	if count <= 0 {
		return 0
	}
	return 1 + (count-1)/pages.size
}

func (pages *PaginationState) Page() int {
	return min(pages.page.Get(), pages.Pages())
}

func (pages *PaginationState) GoTo(page int) {
	pages.page.Set(max(1, min(page, pages.Pages())))
}

func (pages *PaginationState) Bounds() (start, end int) {
	start = max(0, pages.Page()-1) * pages.size
	return start, start + min(pages.size, max(0, pages.count.Get())-start)
}

type PaginationOptions struct {
	Label          string
	Style          []style.Attr
	Previous, Next Override
	Summary        Slot
}

func Pagination(pages *PaginationState, options PaginationOptions) ui.Element {
	return namedControl(ui.Row().BaseStyle(pageRow).Role(ui.RoleNavigation), options.Label, options.Style).Children(func() {
		pageButton(pages, -1, "Previous page", options.Previous)
		options.Summary.build(func() ui.Element {
			return ui.Text(func() string { return fmt.Sprintf("%d / %d", pages.Page(), pages.Pages()) }).BaseStyle(style.NoWrap(true))
		})
		pageButton(pages, 1, "Next page", options.Next)
	})
}

func pageButton(pages *PaginationState, step int, label string, override Override) {
	if override.Content.Render == nil {
		window := ui.Current()
		override.Content.Render = func() ui.Element {
			return ui.Icon(func() *ui.SVG {
				if (step < 0) != (window.Direction() == ui.RightToLeft) {
					return lucide.ChevronLeft()
				}
				return lucide.ChevronRight()
			}).BaseStyle(style.Size(16))
		}
	}
	Button(label, ButtonOptions{Variant: Secondary, Size: Small, Override: override}).Disabled(func() bool {
		if step < 0 {
			return pages.Page() <= 1
		}
		return pages.Page() >= pages.Pages()
	}).OnClick(func() { pages.GoTo(pages.Page() + step) })
}
