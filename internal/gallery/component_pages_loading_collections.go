package gallery

import (
	"github.com/Cyenoch/mygoui/data"
	"github.com/Cyenoch/mygoui/form"
	"github.com/Cyenoch/mygoui/list"
	"github.com/Cyenoch/mygoui/navigation"
	"github.com/Cyenoch/mygoui/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// collectionLoadingState drives the Loading example of each collection: one
// switch sets the flag, the other chooses whether the caller has rows yet.
type collectionLoadingState struct {
	loading, loaded *ui.Signal[bool]
	table           data.TableState
	listBox         list.ListBoxState
	tree            list.TreeState
	command         navigation.CommandState
	ready           bool
}

func collectionLoadingOf(s *State) *collectionLoadingState {
	st := StateOf[collectionLoadingState](s, "collection-loading")
	if !st.ready {
		st.ready = true
		st.loading = ui.NewSignal(false)
		st.loaded = ui.NewSignal(true)
		st.table.Selection.Row = -1
		st.tree.SetExpanded("src", true)
	}
	return st
}

func collectionLoadingSwitches(st *collectionLoadingState) {
	ui.Row().Style(style.Width(style.Fill), style.Gap(theme.Space24)).Children(func() {
		form.Switch(form.SwitchOptions{On: st.loading, Label: "Loading"})
		form.Switch(form.SwitchOptions{On: st.loaded, Label: "Has rows"})
	})
}

func tableLoadingDemo(s *State) {
	st := collectionLoadingOf(s)
	tbl := StateOf[tableState](s, "table")
	tbl.ensure()
	options := tbl.tableExampleOptions(&st.table, 0)
	options.RowsFunc = func() int {
		if st.loaded.Get() {
			return len(tbl.Rows)
		}
		return 0
	}
	options.LoadingFunc = st.loading.Get
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.Space12)).Children(func() {
		collectionLoadingSwitches(st)
		tableExampleFrame(options, func() string { return "" })
	})
}

func listBoxLoadingDemo(s *State) {
	st := collectionLoadingOf(s)
	allItems := []list.ListBoxItem{
		{Key: "apple", Label: "Apple"}, {Key: "banana", Label: "Banana"},
		{Key: "cherry", Label: "Cherry"}, {Key: "grape", Label: "Grape"},
	}
	formsFieldStack(func() {
		collectionLoadingSwitches(st)
		list.ListBox(list.ListBoxOptions{
			Label: "Fruit",
			ItemsFunc: func() []list.ListBoxItem {
				if st.loaded.Get() {
					return allItems
				}
				return nil
			},
			State: &st.listBox, Selection: list.SelectionSingle,
			Empty: "No fruit", LoadingFunc: st.loading.Get,
		})
	})
}

func treeLoadingDemo(s *State) {
	st := collectionLoadingOf(s)
	allNodes := []list.TreeNode{
		{Key: "src", Label: "src", Children: []list.TreeNode{
			{Key: "main.go", Label: "main.go"}, {Key: "util.go", Label: "util.go"},
		}},
		{Key: "docs", Label: "docs", Children: []list.TreeNode{{Key: "readme", Label: "README.md"}}},
		{Key: "go.mod", Label: "go.mod"},
	}
	formsFieldStack(func() {
		collectionLoadingSwitches(st)
		list.Tree(list.TreeOptions{
			Label: "Files",
			NodesFunc: func() []list.TreeNode {
				if st.loaded.Get() {
					return allNodes
				}
				return nil
			},
			State: &st.tree, Selection: list.SelectionSingle,
			LoadingFunc: st.loading.Get,
		})
	})
}

func commandLoadingDemo(s *State) {
	st := collectionLoadingOf(s)
	allItems := []navigation.CommandItem{
		{Key: "new", Label: "New project", Shortcut: "N"},
		{Key: "open", Label: "Open file", Shortcut: "O"},
		{Key: "settings", Label: "Settings"},
	}
	formsFieldStack(func() {
		collectionLoadingSwitches(st)
		navigation.Command(navigation.CommandOptions{
			State: &st.command, Label: "Search actions", Placeholder: "Type a command",
			ItemsFunc: func() []navigation.CommandItem {
				if st.loaded.Get() {
					return allItems
				}
				return nil
			},
			LoadingFunc: st.loading.Get,
		})
	})
}
