package headlessexamples

import (
	"path"

	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TreeView() {
	children := map[string][]string{
		"Project":       {"Project/src", "Project/tests", "Project/README.md"},
		"Project/src":   {"Project/src/app.go", "Project/src/view.go"},
		"Project/tests": {"Project/tests/view_test.go"},
	}
	selected := ui.NewSignal("Project")
	headless.TreeView([]string{"Project"}, func(name string) string { return name },
		func(name string) []string { return children[name] },
		func(name string, r ui.TreeRow) {
			r.Element().Style(s.Align(s.Center), s.Radius(6), s.Checked(s.Background(s.Palette.Accent.Alpha(.18))))
			ui.Text(path.Base(name))
		}, headless.TreeOptions[string, string]{
			Label: "Project files", ItemLabel: path.Base, Expanded: ui.NewSet("Project"),
			Prefix: func(r ui.TreeRow) {
				ui.Box().Style(s.Width(float32(r.Depth()) * 16))
				r.Arrow().Style(s.Width(24), s.Height(30), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					if r.HasChildren() {
						ui.Text(func() string {
							if r.Expanded() {
								return "▾"
							}
							return "▸"
						}).AccessHidden(true)
					}
				})
			},
		}).Select(selected).RowHeight(32).Style(s.Height(192))
}
