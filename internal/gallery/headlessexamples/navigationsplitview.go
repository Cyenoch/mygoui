package headlessexamples

import (
	"github.com/Cyenoch/mygostack/action"
	"github.com/Cyenoch/mygostack/form"
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func NavigationSplitView() {
	page := ui.NewSignal("General")
	drawer := ui.NewSignal(false)
	ui.Watch(page.Get, func(_, _ string) { drawer.Set(false) })
	dark := ui.NewSignal(ui.Untrack(ui.Current().Theme).Dark)
	lightTheme, darkTheme := ui.LightTheme(), ui.DarkTheme()
	model := form.New()
	name := form.NewField(model, "Studio").WithValidate(form.Required("Enter a workspace name."))
	registry := action.NewRegistry(action.RegistryOptions{WithoutRootObserver: true})
	action.Mount(registry)
	registry.Register(action.Spec{
		ID: "theme", Label: "Toggle appearance",
		Shortcuts: []action.Chord{action.Single(ui.Cmd|ui.Shift, ui.KeyD)},
		Run:       func(action.ExecContext) { dark.Set(!dark.Peek()) },
	})
	root := ui.Themed(func() *ui.Theme {
		if dark.Get() {
			return darkTheme
		}
		return lightTheme
	}).Style(s.Width(s.Fill), s.Height(226), s.Background(s.Palette.Surface), s.Radius(12), s.Overflow(s.Clip))
	size := root.Size()
	root.Children(func() {
		headless.NavigationSplitView(headless.NavigationOptions{
			CompactWidth: 400, CompactDrawer: drawer,
			Pane: headless.PaneOptions{Reset: 144, Limits: ui.SplitLimits{FirstMin: 120, FirstMax: 190, SecondMin: 238}},
		}, func() {
			nav := headless.Sidebar(page, "Settings sections")
			nav.Root.Style(s.Padding(8), s.Gap(4)).Children(func() {
				for _, section := range []string{"General", "Keyboard"} {
					nav.Item(section, section, headless.SidebarItemOptions{}).Style(s.Padding(9), s.Radius(8),
						s.Checked(s.Background(s.Palette.Selection)), s.Hover(s.Background(s.Palette.SurfaceHover))).Children(func() { ui.Text(section) })
				}
			})
		}, func() {
			ui.Column().Style(s.Padding(14), s.Gap(12), s.MinWidth(0)).Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
					ui.Show(func() bool { return size.Get().Width < 400 }, func() {
						ui.Button("Settings").OnClick(func() { drawer.Set(true) })
					})
					ui.Text(page).Style(s.FontWeight(s.Semibold))
				})
				ui.Show(func() bool { return page.Get() == "General" }, func() {
					settings := headless.Form(model, "Workspace settings", nil)
					settings.Root.Style(s.Gap(8)).Children(func() {
						field := headless.Field(name)
						field.Root.Style(s.Gap(5)).Children(func() {
							field.Label("Workspace name")
							input := headless.Input(name.Signal()).OnSubmit(settings.SubmitForm)
							field.Control(input.Element).Style(s.Height(32), s.PaddingX(8), s.Background(s.Palette.SurfaceHover), s.Radius(7))
							field.Error().Style(s.TextColor(s.Palette.Danger), s.FontSize(12))
						})
						ui.Checkbox(dark, "Dark appearance")
						settings.Submit("Apply").Style(s.AlignSelf(s.Start), s.Padding(7, 12), s.Background(s.Palette.SurfacePressed), s.Radius(7)).Children(func() {
							ui.Text(func() string {
								if model.Phase() == form.FormSubmitted {
									return "Applied"
								}
								return "Apply"
							})
						})
					})
				}, func() {
					ui.Text("Toggle appearance")
					headless.ShortcutRecorder(registry, "theme", "Appearance shortcut")
					ui.Button("Reset shortcut").Style(s.AlignSelf(s.Start)).OnClick(func() { registry.ResetShortcuts("theme") })
				})
			})
		})
	})
}
