package navigation

import (
	"fmt"
	"testing"

	"github.com/Cyenoch/mygoui/theme"
	"github.com/egoist/mygo/ui"
)

func TestTabsKeepMountedPreservesLocalStateWithoutHiddenTargets(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(func() {
		theme.Apply()
		Tabs(TabsOptions{
			Selected: selected, KeepMounted: true,
			Items: []TabOptions{
				{Label: "First", Content: func() {
					count := ui.NewSignal(0)
					ui.Column().Children(func() {
						ui.Button(func() string { return fmt.Sprintf("Count %d", count.Get()) }).
							OnClick(func() { count.Set(count.Peek() + 1) })
					})
				}},
				{Label: "Second", Content: func() { ui.Button("Second action") }},
			},
		})
	}, 400, 200)
	if err := tt.Click("Count 0"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Second"); err != nil {
		t.Fatal(err)
	}
	if _, found := tt.Find("Count 1"); found {
		t.Fatal("hidden panel still exposes an input target")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Second action") {
		t.Fatal("hidden controls intercepted keyboard traversal")
	}
	if err := tt.Click("First"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Count 1") {
		t.Fatal("native local state was discarded when its panel was hidden")
	}
	if _, found := tt.Find("Second action"); found {
		t.Fatal("inactive panel still takes layout space")
	}
}
