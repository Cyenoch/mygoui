package headlessexamples

import (
	"github.com/Cyenoch/mygostack/action"
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func ContextActions() {
	r := action.NewRegistry()
	pinned := ui.NewSignal(false)
	r.Register(action.Spec{
		ID: "pin", Label: "Pin note", Checked: pinned.Get,
		Run: func(action.ExecContext) { pinned.Set(!pinned.Peek()) },
	})
	ui.Column().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
		target := ui.Button("Meeting notes")
		ui.Text(func() string {
			if pinned.Get() {
				return "Pinned"
			}
			return "Unpinned"
		}).Role(ui.RoleStatus)
		ids := []action.ID{"pin"}
		render := func(el ui.Element, b ui.Reader[action.ButtonState]) {
			el.Style(s.Padding(8, 12), s.Radius(8), s.Background(s.Palette.Surface),
				s.Checked(s.Background(s.Palette.SurfacePressed)),
				s.Focused(s.Background(s.Palette.Selection)), s.Hover(s.Background(s.Palette.SurfaceHover)),
			).Children(func() { ui.Text(func() string { return b.Get().Label }) })
		}
		headless.ContextActions(r, ids, render)
		show := func(menu *headless.MenuParts) {
			menu.Popup(func(panel ui.Element) {
				panel.Style(s.Padding(5), s.Radius(10), s.Background(s.Palette.Surface), s.Shadow(s.BoxShadow{Y: 4, Blur: 16, Color: s.RGBA(0, 0, 0, .2)}))
				headless.CommandMenu(menu, r, ids, render)
			})
		}
		show(headless.ContextMenu(target, ui.NewSignal(false)))
		show(headless.MenuOn(target, ui.NewSignal(false)))
	})
}
