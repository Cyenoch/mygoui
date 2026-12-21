package uiarc_test

import (
	"slices"
	"testing"
	"time"

	kit "github.com/Cyenoch/mygoui/uiarc"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type taskItem struct {
	id, title, detail string
}

func TestReorderableListDragKeyboardAndReduceMotion(t *testing.T) {
	items := ui.NewSignalFunc([]taskItem{
		{id: "1", title: "Draft specification", detail: "Architecture"},
		{id: "2", title: "Review tokens", detail: "Design"},
		{id: "3", title: "Ship release", detail: "Ops"},
	}, func(a, b []taskItem) bool { return slices.Equal(a, b) })
	selected := ui.NewSignal("2")
	tokens := kit.Palette(false, kit.Violet)

	tester := ui.NewTesterWith(func() {
		kit.ThemeScope(tokens.Theme(), func() {
			kit.ReorderableList(items, func(it taskItem) string { return it.id }, func(it taskItem, _ ui.ListRow) {
				ui.Column().BaseStyle(s.Gap(2)).Children(func() {
					ui.Text(it.title).BaseStyle(s.FontSize(kit.TypeScale.SM), s.FontWeight(kit.TypeScale.LabelWeight))
					ui.Text(it.detail).BaseStyle(s.FontSize(kit.TypeScale.XS))
				})
			}, kit.ReorderableOptions[taskItem, string]{
				Label:        "Priority queue",
				Style:        []s.Attr{s.Height(200)},
				Selected:     selected,
				ShowPosition: true,
				RowLabel:     func(it taskItem) string { return it.title },
			})
		})
	}, 420, 260, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)

	// Selected row uses neutral SurfaceMuted, NEVER solid Violet accent!
	row, ok := tester.AccessByRole(ui.RoleListItem, "Review tokens")
	if !ok {
		t.Fatal("missing selected row")
	}
	tester.Advance(time.Second)
	got := tester.Image().RGBAAt(int(row.Bounds.X)+60, int(row.Bounds.Y)+8)
	if got.R == tokens.Accent.R && got.G == tokens.Accent.G && got.B == tokens.Accent.B {
		t.Fatalf("ReorderableList leaked solid Accent color %v", got)
	}

	// Keyboard Alt+Up moves "Review tokens" (index 1) to index 0 and keeps focus & selection!
	if err := tester.Focus("Priority queue"); err != nil {
		t.Fatal(err)
	}
	tester.Key(ui.Alt, ui.KeyUp)
	if items.Peek()[0].id != "2" || selected.Peek() != "2" || !tester.Focused("Priority queue") {
		t.Fatalf("Alt+Up failed: order=%v selected=%q focused=%v", items.Peek(), selected.Peek(), tester.Focused("Priority queue"))
	}
	// Keyboard Alt+Down moves "Review tokens" back down to index 1
	tester.Key(ui.Alt, ui.KeyDown)
	if items.Peek()[1].id != "2" || selected.Peek() != "2" {
		t.Fatalf("Alt+Down failed: order=%v selected=%q", items.Peek(), selected.Peek())
	}

	// Pointer drag moves first item below third item
	first, _ := tester.Find("Draft specification")
	third, _ := tester.Find("Ship release")
	tester.Drag(first.Center(), ui.Point{X: third.Center().X, Y: third.Y + third.H + 4})
	if items.Peek()[2].id != "1" {
		t.Fatalf("pointer drag did not reorder: %v", items.Peek())
	}
}
