package headless_test

import (
	"slices"
	"testing"

	"github.com/Cyenoch/mygoui/uiarc"
	"github.com/egoist/mygo/ui"
)

func TestSearchInputClearNotifiesOnce(t *testing.T) {
	query := ui.NewSignal("old")
	var changes []string
	tt := ui.NewTester(func() {
		uiarc.SearchInput(query, uiarc.InputOptions{Label: "Search"}).OnChange(func() {
			changes = append(changes, query.Peek())
		})
	}, 320, 120)
	defer tt.Close()
	if err := tt.Click("Clear"); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(changes, []string{""}) {
		t.Fatalf("Clear changes = %q", changes)
	}
}
