package headlessexamples

import (
	"slices"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func ReorderableList() {
	queue := ui.NewSignalFunc([]string{"Cover", "Introduction", "Field notes", "Credits"}, slices.Equal)
	selected := ui.NewSignal("Introduction")
	name := func(title string) string { return title }
	headless.ReorderableList(queue, name, func(title string, r ui.ListRow) {
		r.Element().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Padding(0, 8),
			s.Cursor(s.CursorGrab), s.Radius(6), s.Hover(s.Background(s.Palette.SurfaceHover)),
			s.Checked(s.Background(s.Palette.Accent.Alpha(.18))))
		ui.Icon(lucide.GripVertical()).Style(s.Size(16)).AccessHidden(true)
		ui.Text(title)
	}, headless.ReorderableOptions[string, string]{Label: "Book order", Selected: selected, RowLabel: name}).
		RowHeight(40).Style(s.Height(160))
}
