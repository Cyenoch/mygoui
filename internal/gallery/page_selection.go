package gallery

import (
	"fmt"
	"strings"

	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/form"
	"github.com/Cyenoch/mygoui/list"
	"github.com/Cyenoch/mygoui/theme"
	"github.com/egoist/mygo/ui"
)

type selectionState struct {
	ready bool

	fruitList   list.ListBoxState
	tagList     list.ListBoxState
	sectionList list.ListBoxState
	disabled    list.ListBoxState
	empty       list.ListBoxState

	fruitSelect   form.SelectState
	tagSelect     form.SelectState
	clearSelect   form.SelectState
	sectionSelect form.SelectState
	variantSelect form.SelectState

	combo       form.ComboBoxState
	comboMulti  form.ComboBoxState
	comboCustom form.ComboBoxState
	comboFlat   form.ComboBoxState

	auto      form.AutocompleteState
	autoEmpty form.AutocompleteState
	autoFlat  form.AutocompleteState

	listNote   string
	selectNote string
	comboNote  string
	autoNote   string
}

func (st *selectionState) initState() {
	if st.ready {
		return
	}
	st.ready = true

	st.fruitList.SetSelectedKey("banana")
	st.tagList.Selected().Add("go")
	st.tagList.Selected().Add("typescript")
	st.sectionList.SetSelectedKey("go")

	st.fruitSelect.List.SetSelectedKey("apple")
	st.tagSelect.List.Selected().Add("go")
	st.tagSelect.List.Selected().Add("rust")
	st.clearSelect.List.SetSelectedKey("typescript")
	st.sectionSelect.List.SetSelectedKey("go")

	st.combo.List.SetSelectedKey("go")
	st.combo.SetText("Go")
	st.comboMulti.List.Selected().Add("go")
	st.comboMulti.List.Selected().Add("rust")
	st.auto.List.SetSelectedKey("paris")

	st.listNote = "banana"
	st.selectNote = "apple"
	st.comboNote = "Go"
	st.autoNote = "Paris"
}

// selectionFruits, selectionTags and the other panels are immutable item
// definitions shared by the specimens; all mutable state lives in
// selectionState.
var selectionFruits = []list.ListBoxItem{
	{Key: "apple", Label: "Apple", Description: "Crisp and sweet."},
	{Key: "banana", Label: "Banana"},
	{Key: "cherry", Label: "Cherry", Description: "Two varieties in season."},
	{Key: "dragonfruit", Label: "Dragon fruit", Description: "Unavailable this week.", Disabled: true},
}

var selectionTags = []list.ListBoxItem{
	{Key: "go", Label: "Go"},
	{Key: "typescript", Label: "TypeScript"},
	{Key: "rust", Label: "Rust"},
	{Key: "zig", Label: "Zig"},
	{Key: "elixir", Label: "Elixir"},
}

var selectionFrameworks = []list.ListBoxItem{
	{Key: "go", Label: "Go", Description: "Standard library first."},
	{Key: "rust", Label: "Rust"},
	{Key: "typescript", Label: "TypeScript"},
	{Key: "react", Label: "React"},
	{Key: "vue", Label: "Vue"},
	{Key: "svelte", Label: "Svelte"},
}

var selectionSections = []list.ListBoxSection{
	{
		Key:   "frontend",
		Label: "Frontend",
		Items: []list.ListBoxItem{
			{Key: "react", Label: "React"},
			{Key: "vue", Label: "Vue"},
			{Key: "svelte", Label: "Svelte"},
		},
	},
	{
		Key:   "backend",
		Label: "Backend",
		Items: []list.ListBoxItem{
			{Key: "go", Label: "Go"},
			{Key: "rust", Label: "Rust"},
			{Key: "elixir", Label: "Elixir", Description: "Not on this plan.", Disabled: true},
		},
	},
	{
		Key:   "tools",
		Label: "Tools",
		Items: []list.ListBoxItem{
			{Key: "vite", Label: "Vite"},
			{Key: "biome", Label: "Biome"},
		},
	},
}

var selectionCities = []list.ListBoxItem{
	{Key: "paris", Label: "Paris", Description: "France"},
	{Key: "tokyo", Label: "Tokyo", Description: "Japan"},
	{Key: "lisbon", Label: "Lisbon", Description: "Portugal"},
	{Key: "nairobi", Label: "Nairobi", Description: "Kenya"},
	{Key: "bogota", Label: "Bogotá", Description: "Colombia"},
}

// selectionNote renders the live value reported by a specimen's state.
func selectionNote(prefix, value string) {
	if value == "" {
		value = "none"
	}
	mygoui.Chip(mygoui.ChipOptions{
		Label:   prefix + value,
		Color:   mygoui.ColorAccent,
		Variant: mygoui.ChipSoft,
		Size:    mygoui.ChipSmall,
	})
}

// selectionSelectExampleDefault shows a single-choice trigger.
func selectionSelectExampleDefault(st *selectionState) {
	form.Select(form.SelectOptions{
		Label:       "Fruit",
		Placeholder: "Choose a fruit",
		Items:       selectionFruits,
		State:       &st.fruitSelect,
		FullWidth:   true,
		MaxHeight:   theme.Scale(220),
		OnChange: func(keys []string) {
			st.selectNote = strings.Join(keys, ", ")
		},
	})
	ui.DynamicOn(st.fruitSelect.List.SelectedKey, func(v string) {
		selectionNote("Current fruit: ", v)
	})
}

// selectionSelectExampleSecondary shows the flat secondary trigger face.
func selectionSelectExampleSecondary(st *selectionState) {
	form.Select(form.SelectOptions{
		Label:       "Fruit",
		Placeholder: "Choose a fruit",
		Items:       selectionFruits,
		State:       &st.variantSelect,
		Variant:     form.ControlSecondary,
		FullWidth:   true,
		MaxHeight:   theme.Scale(220),
		OnChange: func(keys []string) {
			st.selectNote = strings.Join(keys, ", ")
		},
	})
	ui.DynamicOn(st.variantSelect.List.SelectedKey, func(v string) {
		selectionNote("Current fruit: ", v)
	})
}

// selectionSelectExampleMultiple shows removable multiple choices.
func selectionSelectExampleMultiple(st *selectionState) {
	form.Select(form.SelectOptions{
		Label:       "Tags",
		Placeholder: "Choose tags",
		Items:       selectionTags,
		Selection:   list.SelectionMultiple,
		State:       &st.tagSelect,
		FullWidth:   true,
		MaxHeight:   theme.Scale(220),
		OnChange: func(keys []string) {
			st.selectNote = strings.Join(keys, ", ")
		},
	})
	ui.DynamicOn(func() int {
		return st.tagSelect.List.SelectionCount(list.SelectionMultiple)
	}, func(n int) {
		selectionNote("Tags: ", fmt.Sprintf("%d selected", n))
	})
}

// selectionSelectExampleClearable shows the clear action on a chosen value.
func selectionSelectExampleClearable(st *selectionState) {
	form.Select(form.SelectOptions{
		Label:       "Framework",
		Placeholder: "Choose a framework",
		Items:       selectionFrameworks,
		Clearable:   true,
		State:       &st.clearSelect,
		FullWidth:   true,
		MaxHeight:   theme.Scale(220),
		OnChange: func(keys []string) {
			st.selectNote = strings.Join(keys, ", ")
		},
	})
}

// selectionSelectExampleSections shows grouped choices in the popup.
func selectionSelectExampleSections(st *selectionState) {
	form.Select(form.SelectOptions{
		Label:       "Service",
		Placeholder: "Choose a service",
		Sections:    selectionSections,
		State:       &st.sectionSelect,
		FullWidth:   true,
		MaxHeight:   theme.Scale(220),
		OnChange: func(keys []string) {
			st.selectNote = strings.Join(keys, ", ")
		},
	})
}

// selectionComboBoxExampleDefault shows the filtering single-choice field.
func selectionComboBoxExampleDefault(st *selectionState) {
	form.ComboBox(form.ComboBoxOptions{
		Label:       "Language",
		Placeholder: "Pick a language",
		Items:       selectionFrameworks,
		Clearable:   true,
		State:       &st.combo,
		FullWidth:   true,
		MaxHeight:   theme.Scale(220),
		OnChange: func(keys []string) {
			st.comboNote = strings.Join(keys, ", ")
		},
	})
}

// selectionComboBoxExampleSecondary shows the flat secondary field face.
func selectionComboBoxExampleSecondary(st *selectionState) {
	form.ComboBox(form.ComboBoxOptions{
		Label:       "Language",
		Placeholder: "Pick a language",
		Items:       selectionFrameworks,
		Clearable:   true,
		State:       &st.comboFlat,
		Variant:     form.ControlSecondary,
		FullWidth:   true,
		MaxHeight:   theme.Scale(220),
		OnChange: func(keys []string) {
			st.comboNote = strings.Join(keys, ", ")
		},
	})
}

// selectionComboBoxExampleMultiple shows removable chips for each choice.
func selectionComboBoxExampleMultiple(st *selectionState) {
	form.ComboBox(form.ComboBoxOptions{
		Label:       "Stack",
		Placeholder: "Add technologies",
		Items:       selectionFrameworks,
		Selection:   list.SelectionMultiple,
		Clearable:   true,
		State:       &st.comboMulti,
		FullWidth:   true,
		MaxHeight:   theme.Scale(220),
		OnChange: func(keys []string) {
			st.comboNote = strings.Join(keys, ", ")
		},
	})
}

// selectionComboBoxExampleCustom keeps typed text that matches no option.
func selectionComboBoxExampleCustom(st *selectionState) {
	form.ComboBox(form.ComboBoxOptions{
		Label:             "Tool",
		Description:       "Type any name and press Enter to keep it.",
		Placeholder:       "Type a tool",
		Items:             selectionFrameworks,
		AllowsCustomValue: true,
		State:             &st.comboCustom,
		FullWidth:         true,
		MaxHeight:         theme.Scale(220),
		OnChange: func(keys []string) {
			st.comboNote = strings.Join(keys, ", ")
		},
	})
	ui.DynamicOn(st.comboCustom.Custom, func(v string) {
		selectionNote("Custom value: ", v)
	})
}

// selectionAutocompleteExampleFiltering shows the searchable popup list.
func selectionAutocompleteExampleFiltering(st *selectionState) {
	form.Autocomplete(form.AutocompleteOptions{
		Label:             "Destination",
		Placeholder:       "Choose a city",
		SearchPlaceholder: "Filter cities",
		SearchLabel:       "Filter destinations",
		Items:             selectionCities,
		Clearable:         true,
		State:             &st.auto,
		FullWidth:         true,
		MaxHeight:         theme.Scale(220),
		OnChange: func(keys []string) {
			st.autoNote = strings.Join(keys, ", ")
		},
	})
}

// selectionAutocompleteExampleSecondary shows the flat secondary trigger.
func selectionAutocompleteExampleSecondary(st *selectionState) {
	form.Autocomplete(form.AutocompleteOptions{
		Label:             "Destination",
		Placeholder:       "Choose a city",
		SearchPlaceholder: "Filter cities",
		SearchLabel:       "Filter destinations",
		Items:             selectionCities,
		Clearable:         true,
		State:             &st.autoFlat,
		Variant:           form.ControlSecondary,
		FullWidth:         true,
		MaxHeight:         theme.Scale(220),
		OnChange: func(keys []string) {
			st.autoNote = strings.Join(keys, ", ")
		},
	})
}

// selectionAutocompleteExampleEmpty shows the message for no matches.
func selectionAutocompleteExampleEmpty(st *selectionState) {
	form.Autocomplete(form.AutocompleteOptions{
		Label:       "Saved destination",
		Placeholder: "No destinations",
		Empty:       "No destinations yet",
		State:       &st.autoEmpty,
		FullWidth:   true,
		MaxHeight:   theme.Scale(160),
	})
}

// selectionListBoxExampleSingle shows single selection with a disabled row.
func selectionListBoxExampleSingle(st *selectionState) {
	list.ListBox(list.ListBoxOptions{
		Label:     "Fruit",
		Items:     selectionFruits,
		Selection: list.SelectionSingle,
		State:     &st.fruitList,
		MaxHeight: theme.Scale(220),
		OnSelectionChange: func(keys []string) {
			st.listNote = strings.Join(keys, ", ")
		},
	})
	ui.DynamicOn(st.fruitList.SelectedKey, func(v string) {
		selectionNote("Fruit: ", v)
	})
}

// selectionListBoxExampleMultiple shows multiple selection.
func selectionListBoxExampleMultiple(st *selectionState) {
	list.ListBox(list.ListBoxOptions{
		Label:     "Tags",
		Items:     selectionTags,
		Selection: list.SelectionMultiple,
		State:     &st.tagList,
		MaxHeight: theme.Scale(220),
		OnSelectionChange: func(keys []string) {
			st.listNote = fmt.Sprintf("%d tags", len(keys))
		},
	})
	ui.DynamicOn(func() int {
		return st.tagList.SelectionCount(list.SelectionMultiple)
	}, func(n int) {
		selectionNote("Tags: ", fmt.Sprintf("%d selected", n))
	})
}

// selectionListBoxExampleSections shows labelled groups in order.
func selectionListBoxExampleSections(st *selectionState) {
	list.ListBox(list.ListBoxOptions{
		Label:     "Services",
		Sections:  selectionSections,
		Selection: list.SelectionSingle,
		State:     &st.sectionList,
		MaxHeight: theme.Scale(240),
		OnSelectionChange: func(keys []string) {
			st.listNote = strings.Join(keys, ", ")
		},
	})
}

// selectionListBoxExampleDisabled dims the list and stops activation.
func selectionListBoxExampleDisabled(st *selectionState) {
	list.ListBox(list.ListBoxOptions{
		Label:     "Archived labels",
		Items:     selectionFruits[:2],
		Selection: list.SelectionSingle,
		State:     &st.disabled,
		Disabled:  true,
		MaxHeight: theme.Scale(160),
	})
}

// selectionListBoxExampleEmpty states why the list has no rows.
func selectionListBoxExampleEmpty(st *selectionState) {
	list.ListBox(list.ListBoxOptions{
		Label:     "Saved filters",
		Selection: list.SelectionMultiple,
		State:     &st.empty,
		MaxHeight: theme.Scale(160),
		Empty:     "No saved filters yet",
	})
}
