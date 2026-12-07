package gallery

import (
	"github.com/Cyenoch/mygoui/form"
	"github.com/Cyenoch/mygoui/list"
	"github.com/Cyenoch/mygoui/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// fieldLoadingState drives the Loading example of each field: one switch sets
// the flag, and the popup fields offer their options only once it is off.
type fieldLoadingState struct {
	loading *ui.Signal[bool]
	text    *ui.Signal[string]
	search  *ui.Signal[string]
	sel     form.SelectState
	combo   form.ComboBoxState
	auto    form.AutocompleteState
}

func fieldLoadingStateOf(s *State) *fieldLoadingState {
	st := StateOf[fieldLoadingState](s, "field-loading")
	if st.loading == nil {
		st.loading = ui.NewSignal(false)
		st.text = ui.NewSignal("")
		st.search = ui.NewSignal("")
	}
	return st
}

// fieldLoadingDemo adapts one field body to the Loading example: the switch
// above the field flips the flag the field shows.
func fieldLoadingDemo(body func(st *fieldLoadingState, items func() []list.ListBoxItem)) func(s *State) {
	return func(s *State) {
		st := fieldLoadingStateOf(s)
		items := func() []list.ListBoxItem {
			if st.loading.Get() {
				return nil
			}
			return selectionFruits
		}
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(theme.Scale(340)), style.Gap(theme.Space12)).Children(func() {
			form.Switch(form.SwitchOptions{On: st.loading, Label: "Loading"})
			body(st, items)
		})
	}
}

var (
	inputLoadingDemo = fieldLoadingDemo(func(st *fieldLoadingState, _ func() []list.ListBoxItem) {
		form.Input(st.text, form.InputOptions{
			Label: "Username", Placeholder: "Checking availability", FullWidth: true, LoadingFunc: st.loading.Get,
		})
	})
	textFieldLoadingDemo = fieldLoadingDemo(func(st *fieldLoadingState, _ func() []list.ListBoxItem) {
		form.TextField(form.TextFieldOptions{
			Value: st.text, Label: "Username", Placeholder: "Checking availability", FullWidth: true, LoadingFunc: st.loading.Get,
		})
	})
	searchFieldLoadingDemo = fieldLoadingDemo(func(st *fieldLoadingState, _ func() []list.ListBoxItem) {
		form.SearchField(st.search, form.SearchFieldOptions{
			Label: "Search", Placeholder: "Search by name", FullWidth: true, LoadingFunc: st.loading.Get,
		})
	})
	selectLoadingDemo = fieldLoadingDemo(func(st *fieldLoadingState, items func() []list.ListBoxItem) {
		form.Select(form.SelectOptions{
			Label: "Fruit", Placeholder: "Choose a fruit", ItemsFunc: items, State: &st.sel,
			FullWidth: true, LoadingFunc: st.loading.Get,
		})
	})
	comboBoxLoadingDemo = fieldLoadingDemo(func(st *fieldLoadingState, items func() []list.ListBoxItem) {
		form.ComboBox(form.ComboBoxOptions{
			Label: "Fruit", Placeholder: "Pick a fruit", ItemsFunc: items, State: &st.combo,
			FullWidth: true, LoadingFunc: st.loading.Get,
		})
	})
	autocompleteLoadingDemo = fieldLoadingDemo(func(st *fieldLoadingState, items func() []list.ListBoxItem) {
		form.Autocomplete(form.AutocompleteOptions{
			Label: "Fruit", Placeholder: "Search fruit", ItemsFunc: items, State: &st.auto,
			FullWidth: true, LoadingFunc: st.loading.Get,
		})
	})
)
