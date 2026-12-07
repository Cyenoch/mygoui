package form_test

import (
	"testing"
	"time"

	"github.com/Cyenoch/mygoui/form"
	"github.com/Cyenoch/mygoui/list"
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// A loading field is where a query is typed while results load: it keeps
// focus and takes text across the flag flipping, and reports busy.
func TestLoadingInputStaysEditableAndReportsBusy(t *testing.T) {
	value := ui.NewSignal("")
	loading := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			form.Input(value, form.InputOptions{Label: "Query", LoadingFunc: loading.Get})
		})
	}, 360, 120)
	if err := tt.Click("Query"); err != nil {
		t.Fatal(err)
	}
	tt.Type("a")
	if tt.FrameRequested() {
		t.Fatal("idle input requested a frame")
	}
	loading.Set(true)
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	tt.Type("b")
	if got := value.Peek(); got != "ab" {
		t.Fatalf("typing while loading committed %q", got)
	}
	if a, ok := tt.AccessByRole(ui.RoleTextField, "Query"); !ok || !a.Busy {
		t.Fatalf("loading input busy=%v found=%v", a.Busy, ok)
	}
	if d, timer := tt.NextTimer(); !tt.FrameRequested() && (!timer || d > 50*time.Millisecond) {
		t.Fatal("loading input does not turn its spinner")
	}
	loading.Set(false)
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	if d, timer := tt.NextTimer(); tt.FrameRequested() || (timer && d <= 50*time.Millisecond) {
		t.Fatalf("spinner kept turning after loading ended (frame=%v timer=%v d=%v)", tt.FrameRequested(), timer, d)
	}
}

// A bare Input is one element: the caller's layout modifiers size the field
// that is painted and clicked, loading or not.
func TestLoadingInputKeepsCallerLayout(t *testing.T) {
	value := ui.NewSignal("")
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		ui.Row().Style(s.Width(600)).Children(func() {
			form.Input(value, form.InputOptions{AriaLabel: "Query", Loading: true}).Style(s.Grow(1))
		})
	}, 640, 80)
	tt.Advance(200 * time.Millisecond)
	a, ok := tt.AccessByRole(ui.RoleTextField, "Query")
	if !ok || a.Bounds.W < 590 {
		t.Fatalf("grown input is %v wide, found=%v", a.Bounds.W, ok)
	}
}

func TestLoadingSearchFieldKeepsSearchEditable(t *testing.T) {
	value := ui.NewSignal("")
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			form.SearchField(value, form.SearchFieldOptions{Label: "Find", Loading: true})
		})
	}, 360, 120)
	tt.Advance(200 * time.Millisecond)
	if err := tt.Click("Find"); err != nil {
		t.Fatal(err)
	}
	tt.Type("go")
	if got := value.Peek(); got != "go" {
		t.Fatalf("search committed %q", got)
	}
	if _, ok := tt.AccessNamed(locale.M().Loading); !ok {
		t.Fatal("no spinner in place of the search icon")
	}
}

// An empty loading popup says so instead of "No results"; with rows it keeps
// them.
func TestLoadingPopupRowsFollowOptions(t *testing.T) {
	fields := map[string]func() func(items []list.ListBoxItem){
		"select": func() func([]list.ListBoxItem) {
			state := &form.SelectState{}
			return func(items []list.ListBoxItem) {
				form.Select(form.SelectOptions{Label: "Fruit", Loading: true, Items: items, State: state})
			}
		},
		"combo box": func() func([]list.ListBoxItem) {
			state := &form.ComboBoxState{}
			return func(items []list.ListBoxItem) {
				form.ComboBox(form.ComboBoxOptions{Label: "Fruit", Loading: true, Items: items, State: state})
			}
		},
		"autocomplete": func() func([]list.ListBoxItem) {
			state := &form.AutocompleteState{}
			return func(items []list.ListBoxItem) {
				form.Autocomplete(form.AutocompleteOptions{Label: "Fruit", Loading: true, Items: items, State: state})
			}
		},
	}
	// The field's own spinner is named Loading too, so the popup's row is
	// the extra mention an empty popup adds.
	mentions := func(t *testing.T, newField func() func([]list.ListBoxItem), items []list.ListBoxItem) int {
		field := newField()
		tt := ui.NewTester(func() {
			theme.ApplyMode(false)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() { field(items) })
		}, 360, 400)
		if err := tt.Click("Fruit"); err != nil {
			t.Fatal(err)
		}
		tt.Key(0, ui.KeyDown) // a select opens on the arrow
		tt.Advance(200 * time.Millisecond)
		if tt.HasText(locale.M().NoResults) {
			t.Fatal("loading popup claims no results")
		}
		if items != nil && !tt.HasText("Alpha") {
			t.Fatal("rows vanished while loading")
		}
		n := 0
		for _, text := range tt.Texts() {
			if text == locale.M().Loading {
				n++
			}
		}
		return n
	}
	for name, newField := range fields {
		t.Run(name, func(t *testing.T) {
			empty, withRows := mentions(t, newField, nil), mentions(t, newField, comboItems())
			if empty <= withRows {
				t.Fatalf("empty popup mentions Loading %d times, popup with rows %d", empty, withRows)
			}
		})
	}
}
