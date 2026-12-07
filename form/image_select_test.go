package form

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

var imageSelectItems = []ImageSelectItem{
	{Value: "light", Label: "Light"},
	{Value: "dark", Label: "Dark"},
	{Value: "system", Label: "System", Disabled: true},
}

func TestImageSelectSingleChoosesWithClickAndArrows(t *testing.T) {
	value := ui.NewSignal("light")
	changes := 0
	tt := ui.NewTester(func() {
		ImageSelect(ImageSelectOptions{
			AriaLabel: "Theme", Items: imageSelectItems, Value: value,
			OnChange: func() { changes++ },
		})
	}, 520, 200)
	if err := tt.Click("Dark"); err != nil {
		t.Fatal(err)
	}
	if got := value.Peek(); got != "dark" || changes != 1 {
		t.Fatalf("a click chose %q with %d changes, want dark and 1", got, changes)
	}
	tt.Key(0, ui.KeyLeft)
	if got := value.Peek(); got != "light" {
		t.Fatalf("Left chose %q, want light", got)
	}
	if err := tt.Click("System"); err != nil {
		t.Fatal(err)
	}
	if got := value.Peek(); got != "light" {
		t.Fatalf("a disabled tile chose %q", got)
	}
}

func TestImageSelectMultipleTogglesTiles(t *testing.T) {
	values := ui.NewSignalFunc([]string{"light"}, slices.Equal)
	changes := 0
	tt := ui.NewTester(func() {
		ImageSelect(ImageSelectOptions{
			AriaLabel: "Themes", Items: imageSelectItems, Values: values,
			OnChange: func() { changes++ },
		})
	}, 520, 200)
	if err := tt.Click("Dark"); err != nil {
		t.Fatal(err)
	}
	if got := values.Peek(); !slices.Equal(got, []string{"light", "dark"}) {
		t.Fatalf("a click left %v, want light and dark", got)
	}
	// Space toggles the focused tile off again.
	tt.Key(0, ui.KeySpace)
	if got := values.Peek(); !slices.Equal(got, []string{"light"}) || changes != 2 {
		t.Fatalf("Space left %v with %d changes, want [light] and 2", got, changes)
	}
}
