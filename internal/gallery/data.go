package gallery

import (
	"cmp"
	"fmt"
	"strings"

	kit "github.com/Cyenoch/mygoui"
	style "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const count = 10_000

func recordName(index int) string { return fmt.Sprintf("Record %05d", index) }

func recordKey(index int) int { return index }

func records() []int {
	items := make([]int, count)
	for index := range items {
		items[index] = index + 1
	}
	return items
}

func jump(list func() *ui.ListElement[int, int]) {
	kit.Button("First row", small).OnClick(func() { list().ScrollTo(0, style.Start) })
	kit.Button("Last row", small).OnClick(func() { list().ScrollToEnd() })
}

func tables() {
	demo("Records", `kit.DataTable(rows, key, columns, cell, kit.TableOptions{}).Sort(order).Select(selected).TypeToEdit()`, func() {
		items := records()
		names := make([]*ui.Signal[string], count+1)
		for _, index := range items {
			names[index] = ui.NewSignal(recordName(index))
		}
		query := ui.NewSignal("")
		order := ui.NewSignal(ui.SortOrder{})
		var table *ui.TableElement[int, int]
		row(func() {
			kit.SearchInput(query, kit.InputOptions{Label: "Filter records", Placeholder: "Filter records", Style: []style.Attr{style.Width(200)}})
			ui.Spacer()
			jump(func() *ui.ListElement[int, int] { return table.Rows })
		})
		rows := func() []int {
			term := strings.ToLower(strings.TrimSpace(query.Get()))
			var match func(int) bool
			if term != "" {
				match = func(index int) bool { return strings.Contains(strings.ToLower(names[index].Get()), term) }
			}
			return kit.TableRows(items, match, order.Get(), func(column string, left, right int) int {
				if column == "Name" {
					return strings.Compare(names[left].Get(), names[right].Get())
				}
				return cmp.Compare(left, right)
			})
		}
		columns := []ui.TableColumn{{Title: "Name", Sortable: true, MinWidth: 160}, {Title: "Group", Width: 130}, {Title: "ID", Width: 90, Align: style.End, Sortable: true}}
		table = kit.DataTable(rows, recordKey, columns, func(index, column int) {
			switch column {
			case 0:
				ui.EditableText(names[index])
			case 1:
				ui.Text([]string{"Design", "Product", "Engineering"}[index%3])
			case 2:
				ui.Textf("%d", index)
			}
		}, kit.TableOptions{Label: "Records", Style: []style.Attr{style.Height(420)}, Empty: func() {
			kit.EmptyState("No matching records", kit.NoticeOptions{})
		}}).Sort(order).Select(ui.NewSignal(1)).TypeToEdit()
	})
}

func lists() {
	demo("Virtual list", `kit.VirtualList(items, key, row, kit.ListOptions{RowHeight: 36}).Select(selected)`, func() {
		var list *ui.ListElement[int, int]
		row(func() { jump(func() *ui.ListElement[int, int] { return list }) })
		list = kit.VirtualList(records(), recordKey, func(index int, row ui.ListRow) {
			ui.Text(recordName(index))
		}, kit.ListOptions{Label: "Results", RowHeight: 36, Style: []style.Attr{style.Height(216)}}).Select(ui.NewSignal(1)).RowLabel(recordName)
	})
	demo("Project tree", `kit.TreeView(roots, key, children, row, kit.ListOptions{}).Expanded(expanded)`, func() {
		folders := map[string][]string{"Source": {"main.go", "view.go"}, "Assets": {"brand.svg", "preview.png"}}
		kit.TreeView([]string{"Source", "Assets"}, func(name string) string { return name }, func(name string) []string {
			return folders[name]
		}, func(name string, row ui.TreeRow) { ui.Text(name) }, kit.ListOptions{Label: "Project files", Style: []style.Attr{style.Height(190)}}).
			Select(ui.NewSignal("Source")).Expanded(ui.NewSet("Source"))
	})
}

func inbox() {
	type message struct{ subject, body string }
	messages := []message{
		{"Design review", "The revised layout is ready. Can you check the compact view before Friday?"},
		{"Release notes", "The new keyboard shortcuts and themes are ready for release."},
		{"Weekly digest", "Three projects shipped this week. Thanks for the thoughtful reviews."},
	}
	selected := ui.NewSignal(0)
	demo("Messages", `kit.MasterDetail(width, collection, detail)`, func() {
		kit.MasterDetail(ui.NewSignal[float32](210), kit.Collection[int, int]{
			Items: func() []int { return []int{0, 1, 2} }, Key: recordKey,
			Name: func(index int) string { return messages[index].subject }, Selected: selected,
			Query: ui.NewSignal(""), Search: kit.InputOptions{Label: "Search mail", Placeholder: "Search mail"},
			List: kit.ListOptions{Label: "Messages"}, Empty: "No messages", Style: []style.Attr{style.PaddingEnd(12)},
		}, kit.DetailOptions{
			Split:   kit.SplitOptions{Style: []style.Attr{style.Height(340), style.Grow(0)}},
			Present: func() bool { return selected.Get() >= 0 }, Empty: "Select a message",
			Content: func() {
				ui.Column().Style(style.Padding(16), style.Gap(14)).Children(func() {
					ui.Text(func() string { return messages[selected.Get()].subject }).Style(style.FontSize(18), style.FontWeight(style.Semibold))
					ui.Text(func() string { return messages[selected.Get()].body })
					kit.Button("Close message", small).Style(style.AlignSelf(style.Start)).OnClick(func() { selected.Set(-1) })
				})
			},
		}).Limits(ui.SplitLimits{FirstMin: 145, SecondMin: 190})
	})
}

func settings() {
	selected := ui.NewSignal("General")
	demo("Preferences", `kit.SettingsShell(width, selected, kit.SettingsOptions{Label: "Preferences"}, navigation, content)`, func() {
		kit.SettingsShell(ui.NewSignal[float32](166), selected, kit.SettingsOptions{
			Label: "Preferences", Split: kit.SplitOptions{Style: []style.Attr{style.Height(360), style.Grow(0)}},
		}, func() {
			for _, title := range []string{"General", "Alerts"} {
				kit.SidebarItem(title, title, kit.SidebarItemOptions{})
			}
		}, func() {
			for _, section := range []struct{ title, first, second string }{{"General", "Auto-save", "Cloud sync"}, {"Alerts", "Email", "Desktop"}} {
				first, second := ui.NewSignal(true), ui.NewSignal(false)
				ui.Show(func() bool { return selected.Get() == section.title }, func() {
					kit.SettingsSection(section.title, kit.CardOptions{}, func() {
						kit.Switch(first, section.first, kit.CheckOptions{})
						kit.Switch(second, section.second, kit.CheckOptions{})
					})
				})
			}
		}).Limits(ui.SplitLimits{FirstMin: 125, SecondMin: 220})
	})
}
