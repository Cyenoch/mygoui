package headlessexamples

import (
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Sidebar() {
	selected := ui.NewSignal("Design")
	open := ui.NewSignal(true)
	tree := headless.Sidebar(selected, "Teams")
	tree.Root.Style(s.Width(220), s.Gap(3), s.AlignSelf(s.Center)).Children(func() {
		headless.SidebarSection("Projects", open).Style(s.Padding(8)).Children(func() {
			ui.Text(func() string {
				if open.Get() {
					return "▾  Projects"
				}
				return "▸  Projects"
			}).Style(s.FontWeight(s.Semibold))
		})
		ui.Show(open, func() {
			for _, team := range []string{"Design", "Engineering", "Support"} {
				tree.Item(team, team, headless.SidebarItemOptions{}).Style(s.Padding(8, 18), s.Radius(8), s.Checked(s.Background(s.Palette.Selection)), s.Hover(s.Background(s.Palette.SurfaceHover))).Children(func() { ui.Text(team) })
			}
		})
	})
}
