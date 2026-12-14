package mygoui

import (
	"strings"

	style "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	metricFace   = style.Of(choiceRow, style.FontSize(28), style.FontWeight(style.Semibold), style.Gap(8))
	propertyFace = style.Of(choiceRow, style.Gap(12), style.Justify(style.SpaceBetween))
	pageTitle    = style.Of(style.FontSize(24), style.FontWeight(style.Semibold))
	pageBody     = style.Of(style.Overflow(style.Scroll), style.Grow(1), style.MinHeight(0), style.Padding(20), style.Gap(16))
	filterPane   = style.Of(style.Grow(1), style.MinHeight(0), style.Gap(8))
)

type StatOptions struct {
	Card  CardOptions
	Value Override
}

func StatCard[Value ui.StringValue](title string, value Value, options StatOptions) ui.Element {
	return Card(title, options.Card, func() {
		labeled(ui.Row().BaseStyle(metricFace), value, options.Value, nil)
	})
}

func PropertyList(content func(), attrs ...style.Attr) ui.Element {
	return Surface(content, attrs...).BaseStyle(surfaceFace, style.Padding(16), style.Gap(12)).Role(ui.RoleGroup)
}

func KeyValue[Value ui.StringValue](label string, value Value, override Override) ui.Element {
	return labelContent(ui.Row().BaseStyle(propertyFace), value, override, func() {
		ui.Text(label).BaseStyle(style.TextColor(style.Palette.TextMuted))
	})
}

func PageHeader[Title ui.StringValue](title Title, description string, override Override) ui.Element {
	if override.Content.Render == nil {
		override.Content.Render = func() ui.Element {
			return textBlock(style.Of(noticeText, style.MinWidth(0)), description, func() {
				ui.Text(title).BaseStyle(pageTitle).Role(ui.RoleHeading).Level(1)
			})
		}
	}
	return labelContent(ui.Row().BaseStyle(choiceRow, style.Gap(12)), title, override, nil)
}

func SettingsSection(title string, options CardOptions, content func()) ui.Element {
	if options.Heading.Content.Render == nil {
		options.Heading.Content.Render = func() ui.Element { return ui.Text(title).Role(ui.RoleHeading).Level(2) }
	}
	return Card(title, options, content)
}

type SettingsOptions struct {
	Label                   string
	Split                   SplitOptions
	SidebarStyle, BodyStyle []style.Attr
}

func SettingsShell(width *ui.Signal[float32], selected *ui.Signal[string], options SettingsOptions, navigation, body func()) *ui.SplitElement {
	return SplitPane(width, options.Split, func() {
		Sidebar(selected, options.Label, navigation, options.SidebarStyle...).BaseStyle(sidebarFace, style.Width(style.Fill), style.Height(style.Fill))
	}, func() {
		ui.ScrollView().BaseStyle(pageBody).Style(options.BodyStyle...).Children(body)
	})
}

type Collection[Item any, Key comparable] struct {
	Items     func() []Item
	Key       func(Item) Key
	Name      func(Item) string
	Row       func(Item, ui.ListRow)
	Selected  *ui.Signal[Key]
	Query     *ui.Signal[string]
	Search    InputOptions
	List      ListOptions
	Style     []style.Attr
	Empty     string
	EmptyView NoticeOptions
}

func FilterableCollection[Item any, Key comparable](collection Collection[Item, Key]) *ui.ListElement[Item, Key] {
	tokens := CurrentTokens()
	rows := ui.NewMemoFunc(func() []Item {
		items := collection.Items()
		query := strings.ToLower(strings.TrimSpace(collection.Query.Get()))
		if query == "" {
			return items
		}
		return TableRows(items, func(item Item) bool {
			return strings.Contains(strings.ToLower(collection.Name(item)), query)
		}, ui.SortOrder{}, nil)
	}, nil)
	rowFn := collection.Row
	if rowFn == nil {
		rowFn = func(item Item, row ui.ListRow) { ui.Text(collection.Name(item)).BaseStyle(style.SingleLine(true)) }
	}
	highlight := newMatchHighlight(func() []string {
		q := strings.TrimSpace(collection.Query.Get())
		if q == "" {
			return nil
		}
		return []string{q}
	}, tokens)
	var list *ui.ListElement[Item, Key]
	pane := ui.Column().BaseStyle(filterPane).Style(collection.Style...)
	pane.Children(func() {
		SearchInput(collection.Query, collection.Search)
		list = VirtualList(rows, collection.Key, func(item Item, row ui.ListRow) {
			row.Element().HighlightText(highlight)
			rowFn(item, row)
		}, collection.List).RowLabel(collection.Name)
		if collection.Selected != nil {
			list.Select(collection.Selected)
		}
	})
	collectionEmpty(pane, list, rows, func() { EmptyState(collection.Empty, collection.EmptyView) })
	return list
}

type DetailOptions struct {
	Split     SplitOptions
	Present   func() bool
	Content   func()
	Empty     string
	EmptyView NoticeOptions
}

func MasterDetail[Item any, Key comparable](size *ui.Signal[float32], collection Collection[Item, Key], detail DetailOptions) *ui.SplitElement {
	return SplitPane(size, detail.Split, func() { FilterableCollection(collection) }, func() {
		ui.Show(detail.Present, detail.Content, func() { EmptyState(detail.Empty, detail.EmptyView) })
	})
}

type ConfirmOptions struct {
	Title, Message, Confirm, Cancel string
	Trigger                         ButtonOptions
	Destructive                     bool
	Disabled                        func() bool
}

func ConfirmFlow(label string, options ConfirmOptions, run func()) ui.Element {
	open := ui.NewSignal(false)
	cancelLabel := options.Cancel
	if cancelLabel == "" {
		cancelLabel = "Cancel"
	}
	confirmLabel := options.Confirm
	if confirmLabel == "" {
		confirmLabel = "Confirm"
	}
	trigger := Button(label, options.Trigger).OnClick(func() { open.Set(true) })
	if options.Disabled != nil {
		trigger.Disabled(options.Disabled)
		ui.Watch(func() bool { return open.Get() && options.Disabled() }, func(disabled, _ bool) {
			if disabled {
				open.Set(false)
			}
		})
	}
	AlertDialog(open, options.Title, options.Message, ui.AlertButton{Label: cancelLabel}, ui.AlertButton{
		Label: confirmLabel, Destructive: options.Destructive, OnClick: func() {
			if options.Disabled == nil || !options.Disabled() {
				run()
			}
		},
	})
	return trigger
}
