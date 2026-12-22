package headlessexamples

import (
	"github.com/Cyenoch/mygostack/action"
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func CommandMenu() {
	r := action.NewRegistry()
	order := ui.NewSignal("Newest")
	ids := []action.ID{"Newest", "Oldest", "Name"}
	for _, id := range ids {
		r.Register(action.Spec{
			ID: id, Label: string(id), Checked: func() bool { return order.Get() == string(id) },
			Run: func(action.ExecContext) { order.Set(string(id)) },
		})
	}
	menu := headless.Menu(ui.NewSignal(false), "Sort files")
	menu.Trigger.Value(order).Style(s.AlignSelf(s.Center), s.Padding(9, 14), s.Radius(9),
		s.Background(s.Palette.Surface), s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.Focused(s.Background(s.Palette.Selection))).Children(func() { ui.Text("Sort files") })
	ui.Text(order).Role(ui.RoleStatus).Style(s.AlignSelf(s.Center))
	menu.Popup(func(panel ui.Element) {
		panel.Style(s.Padding(6), s.Background(s.Palette.Surface), s.Radius(10), s.Shadow(s.BoxShadow{Y: 4, Blur: 16, Color: s.RGBA(0, 0, 0, .2)}))
		headless.CommandMenu(menu, r, ids, func(item ui.Element, b ui.Reader[action.ButtonState]) {
			item.Style(s.Padding(8, 12), s.Radius(6),
				s.Hover(s.Background(s.Palette.SurfaceHover)), s.Focused(s.Background(s.Palette.Selection)),
				s.Checked(s.Background(s.Palette.SurfacePressed))).Children(func() {
				ui.Text(func() string { return b.Get().Label })
			})
		})
	})
}
