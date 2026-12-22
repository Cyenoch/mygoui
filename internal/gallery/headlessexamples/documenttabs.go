package headlessexamples

import (
	"slices"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/command"
)

func DocumentTabs() {
	files := ui.NewSignalFunc([]headless.DocumentTab{
		{Key: "notes", Title: "Notes"},
		{Key: "draft", Title: "Draft", Dirty: true},
	}, nil)
	selected := ui.NewSignal(1)
	buffers := map[string]*ui.Signal[string]{
		"notes": ui.NewSignal("Packing list"),
		"draft": ui.NewSignal("Book the train to Kyoto."),
	}
	active := ui.NewMemo(func() string {
		if i := selected.Get(); i >= 0 && i < len(files.Get()) {
			return files.Get()[i].Key
		}
		return ""
	})

	ui.Column().Style(s.Gap(8), s.MinWidth(0), s.Width(s.Fill), s.MaxWidth(580), s.AlignSelf(s.Center)).Children(func() {
		docs := headless.DocumentTabs(files, selected, headless.DocumentTabsOptions{Label: "Open notes"})
		docs.List.Style(s.Gap(4), s.Wrap(true)).Children(func() {
			ui.For(files, func(file headless.DocumentTab) string { return file.Key }, func(file headless.DocumentTab) {
				docs.Tab(file).Style(s.Padding(4, 6), s.Gap(4), s.Radius(6),
					s.Checked(s.Background(s.Palette.SurfacePressed))).Children(func() {
					ui.Text(file.Title)
					docs.CloseButton(file).Label("Close " + file.Title).Group().Style(s.Size(24)).Children(func() {
						closeIcon := ui.Icon(lucide.X()).AccessHidden(true).Style(s.Size(14))
						if file.Dirty {
							motion := headless.ControlMotion().Attr()
							closeIcon.Style(motion, s.Opacity(0), s.GroupHover(s.Opacity(1)))
							ui.Box().AccessHidden(true).Style(s.Attach(s.AnchorCenter, s.AnchorCenter),
								s.Size(6), s.Radius(3), s.Background(s.Palette.Text),
								motion, s.GroupHover(s.Opacity(0)))
						}
					})
				})
			})
		})
		ui.DynamicOn(active.Get, func(key string) {
			if key == "" {
				ui.Text("No open notes")
				return
			}
			buffer := buffers[key]
			open, query, replacement := ui.NewSignal(false), ui.NewSignal(""), ui.NewSignal("")
			find := headless.FindReplace(open, query, buffer.Get, headless.FindBarOptions{Label: "Search note"})
			var editor *ui.TextAreaElement
			preview := ui.NewSignal(false)
			palette := command.NewState()
			palette.Label = "Note commands"
			palette.Width, palette.Height = 360, 96
			headless.CommandPaletteItems(palette, func() []command.Item {
				return []command.Item{{ID: "find", Title: "Find and replace"}, {ID: "preview", Title: "Toggle split preview"}}
			}, nil, func(id string) {
				switch id {
				case "find":
					find.SetOpen(true)
				case "preview":
					preview.Set(!preview.Peek())
				}
			}, headless.CommandPaletteView{Panel: func(back, panel ui.Element) {
				back.Style(s.Background(s.RGBA(0, 0, 0, .24)))
				panel.Style(s.Padding(12), s.Radius(12), s.Gap(8), s.Background(s.Palette.Surface))
			}})
			headless.SplitPane(ui.NewSignal[float32](50), headless.SplitOptions{
				Percent: true, Second: true, Collapsed: func() bool { return !preview.Get() }, Reset: 50,
				Limits: ui.SplitLimits{FirstMin: 100, SecondMin: 100}, Style: []s.Attr{s.Height(112), s.Grow(0)},
			}, func() {
				editor = ui.TextArea(buffer)
				editor.OnShortcut(ui.Cmd|ui.Shift, ui.KeyP, func() { palette.Open.Set(true) })
				editor.OnShortcut(ui.Cmd, ui.KeyF, func() { find.SetOpen(true) })
				editor.Label("Note text").Style(s.Height(112), s.MinWidth(0)).OnChange(func() {
					list := files.Peek()
					for i, file := range list {
						if file.Key == key && !file.Dirty {
							next := slices.Clone(list)
							next[i].Dirty = true
							files.Set(next)
						}
					}
				})
			}, func() {
				ui.Text(buffer).Label("Note preview").Style(s.Padding(8))
			})
			ui.Effect(func() {
				if hit, ok := find.Match(); ok && find.Open() {
					editor.SetTextSelection(hit.Start, hit.End)
				}
			})
			find.Bar(func(bar ui.Element) {
				bar.Style(s.Direction(s.Vertical), s.Align(s.Stretch), s.Gap(6))
				ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
					find.Input().Placeholder("Find").Style(s.Basis(0), s.MinWidth(0), s.Grow(1), s.Height(32), s.PaddingX(8), s.Radius(7), s.Background(s.Palette.SurfaceHover))
					find.Status().Style(s.FontSize(12), s.NoWrap(true))
					find.Next("Next match").Style(s.Padding(6)).Children(func() { ui.Text("Next") })
					find.Done("Close search").Style(s.Padding(6)).Children(func() { ui.Text("Done") })
				})
				ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Align(s.Center)).Children(func() {
					ui.TextInput(replacement).Label("Replacement").Placeholder("Replace with").Style(s.Grow(1), s.MinWidth(0), s.Basis(0))
					for _, label := range []string{"Replace", "All"} {
						ui.Button(label).Disabled(func() bool { return !find.HasMatches() }).OnClick(func() {
							find.Replace(replacement.Peek(), label == "All", func(a, b int, text string) { editor.ReplaceText(a, b, text) })
						})
					}
				})
			})
			headless.Show(func() bool { return !find.Open() }, func() {
				ui.Row().Style(s.Gap(6), s.Wrap(true)).Children(func() {
					ui.Button("Find and replace").OnClick(func() { find.SetOpen(true) })
					ui.Button("Commands").OnClick(func() { palette.Open.Set(true) })
				})
			})
		})
		ui.Button("Reopen closed note").Style(s.AlignSelf(s.Start)).Disabled(func() bool { return !docs.CanRestore() }).
			OnClick(docs.Restore)
	})
}
