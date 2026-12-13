package mygoui

import (
	style "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ListOptions styles a virtual viewport and its rows. RowStyle takes constant
// attributes, including state selectors. Zero RowHeight measures row content.
type ListOptions struct {
	Label           string
	Style, RowStyle []style.Attr
	RowHeight       float32
}

var (
	listFace = style.Of(style.Overflow(style.Scroll), style.MinHeight(0), style.Radius(10),
		style.Background(style.Palette.Surface))
	rowHover = style.Of(style.BorderColor(style.Transparent),
		style.Hover(style.BorderColor(style.Palette.BorderStrong)))
	listRow = style.Of(choiceRow, style.Gap(8), style.Padding(6, 10), style.Radius(8), style.BorderWidth(1), rowHover)
)

func styleList[Item any, Key comparable](list *ui.ListElement[Item, Key], options ListOptions) {
	namedControl(list.Element.BaseStyle(listFace), options.Label, options.Style)
	list.RowStyle(style.Of(listRow, style.Of(options.RowStyle...)))
	if options.RowHeight > 0 {
		list.RowHeight(options.RowHeight)
	}
}

func collectionEmpty[Item any, Key comparable](parent ui.Element, list *ui.ListElement[Item, Key], rows ui.Reader[[]Item], render func()) {
	empty := func() bool { return len(rows.Get()) == 0 }
	list.Hidden(empty)
	parent.Children(func() { ui.Show(empty, render) })
}

// VirtualList needs a bounded viewport and stable, unique keys. The native
// list exposes selection, activation, scrolling and FollowEnd directly.
func VirtualList[Item any, Key comparable, Items ui.ListValue[Item]](items Items, key func(Item) Key, row func(Item, ui.ListRow), options ListOptions) *ui.ListElement[Item, Key] {
	list := ui.List(items, key, row)
	styleList(list, options)
	return list
}

// TreeView retains MyGo's disclosure arrow and indentation before the row
// content. Return nil children for a leaf and an empty slice for a folder.
func TreeView[Item any, Key comparable, Items ui.ListValue[Item]](roots Items, key func(Item) Key, children func(Item) []Item, row func(Item, ui.TreeRow), options ListOptions) *ui.TreeElement[Item, Key] {
	tree := ui.Tree(roots, key, children, row)
	styleList(tree.ListElement, options)
	return tree
}
