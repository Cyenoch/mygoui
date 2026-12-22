package headlessexamples

import (
	"fmt"
	"slices"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygostack/action"
	"github.com/Cyenoch/mygostack/history"
	"github.com/Cyenoch/mygostack/selection"
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type mailMessage struct {
	folder, sender, subject, body string
	read, flagged                 *ui.Signal[bool]
}

func Workspace() {
	messages := []*mailMessage{
		{"Inbox", "Maya Chen", "Review the release notes", "Could you check the migration steps before we publish on Friday?", ui.NewSignal(true), ui.NewSignal(false)},
		{"Inbox", "Theo Park", "Design review", "I moved the review to 2 pm. Bring the latest sketches.", ui.NewSignal(false), ui.NewSignal(false)},
		{"Inbox", "Ana Silva", "Travel plans", "The hotel is a short walk from the station. See you there!", ui.NewSignal(false), ui.NewSignal(true)},
		{"Sent", "To Maya Chen", "Shared the prototype", "The new build is ready for your team to try.", ui.NewSignal(true), ui.NewSignal(false)},
		{"Archive", "Ben King", "Project kickoff", "Thanks for joining. I added the milestones to our calendar.", ui.NewSignal(true), ui.NewSignal(false)},
	}
	const compactWidth = 620
	folder := ui.NewSignal("Inbox")
	// History tracks moves only. Read and flag edits stay with the message.
	archived := history.NewStack([]*mailMessage(nil))
	rows := ui.NewMemoFunc(func() []*mailMessage {
		moves, current := archived.State(), folder.Get()
		var visible []*mailMessage
		for _, m := range messages {
			name := m.folder
			if slices.Contains(moves, m) {
				name = "Archive"
			}
			if name == current {
				visible = append(visible, m)
			}
		}
		return visible
	}, slices.Equal[[]*mailMessage])
	chosen := selection.New[*mailMessage](selection.Options{DisallowEmpty: true})
	ui.WatchFunc(rows.Get, func(items, _ []*mailMessage) { chosen.Sync(items) }, nil)
	selected := ui.NewMemoFunc(chosen.SelectedInOrder, slices.Equal[[]*mailMessage])

	frame := ui.Column().Style(s.Width(s.Fill), s.Height(272), s.Radius(12), s.Overflow(s.Clip), s.Background(s.Palette.Surface))
	size := frame.Size()
	compact := func() bool { return size.Get().Width < compactWidth }
	folders, drawer := ui.NewSignal(false), ui.NewSignal(false)
	hidden, reading := ui.NewSignal(false), ui.NewSignal(false)
	ui.Watch(compact, func(narrow, _ bool) {
		hidden.Set(narrow)
		reading.Set(false)
	})
	ui.Watch(folder.Get, func(_, _ string) {
		drawer.Set(false)
		reading.Set(false)
	})
	archive := func(items ...*mailMessage) {
		archived.Push(slices.Concat(archived.Peek(), items))
		ui.Current().AddToast(ui.Toast{ID: "mail-archive", Title: fmt.Sprintf("Archived: %d", len(items))})
		reading.Set(false)
	}
	commands := action.NewRegistry()
	toggle := func(id action.ID, label string, field func(*mailMessage) *ui.Signal[bool]) action.Spec {
		all := func() bool {
			items := selected.Get()
			for _, m := range items {
				if !field(m).Get() {
					return false
				}
			}
			return len(items) > 0
		}
		return action.Spec{ID: id, Label: label, Checked: all, Run: func(action.ExecContext) {
			next := !all()
			for _, m := range selected.Get() {
				field(m).Set(next)
			}
		}}
	}
	commands.RegisterAll(
		toggle("read", "Read", func(m *mailMessage) *ui.Signal[bool] { return m.read }),
		toggle("flag", "Flag", func(m *mailMessage) *ui.Signal[bool] { return m.flagged }),
		action.Spec{ID: "archive", Label: "Archive", Visible: func() bool { return folder.Get() != "Archive" },
			Run: func(action.ExecContext) { archive(selected.Get()...) }},
	)
	ids := []action.ID{"read", "flag", "archive"}
	render := func(el ui.Element, state ui.Reader[action.ButtonState]) {
		el.Style(s.Padding(6, 9), s.Radius(7), s.Checked(s.Background(s.Palette.Selection)),
			s.Hover(s.Background(s.Palette.SurfaceHover)), s.Focused(s.Background(s.Palette.SurfacePressed))).
			Children(func() { ui.Text(func() string { return state.Get().Label }) })
	}
	reader := func() {
		ui.Column().Style(s.Padding(14), s.Gap(10), s.Align(s.Start), s.Overflow(s.Scroll)).Children(func() {
			ui.Dynamic(func() {
				items := selected.Get()
				if len(items) == 0 {
					return
				}
				if len(items) > 1 {
					ui.Text(fmt.Sprintf("%d selected", len(items))).Style(s.FontWeight(s.Semibold))
					for _, m := range items {
						ui.Text(m.subject)
					}
					return
				}
				m := items[0]
				ui.Text(m.subject).Style(s.FontWeight(s.Semibold))
				ui.Text(m.sender).Style(s.TextColor(s.Palette.TextMuted))
				ui.Text(m.body)
				ui.Checkbox(m.read, "Read")
				ui.Checkbox(m.flagged, "Flagged")
			})
		})
	}
	row := func(group headless.CheckboxGroupParts[*mailMessage], m *mailMessage) {
		checked := func() bool { return chosen.IsSelected(m) }
		ui.Row().Style(s.Align(s.Center), s.NoShrink(true), s.Radius(8), s.Overflow(s.Clip)).Children(func() {
			group.Item(m, "Select "+m.subject).Style(s.Padding(8), s.AlignSelf(s.Stretch), s.When(checked, s.Background(s.Palette.Selection))).Children(func() {
				ui.Box().Style(headless.ControlMotion().Attr(), s.Size(16), s.Radius(5), s.Align(s.Center), s.Justify(s.Center),
					s.BorderWidth(1), s.BorderColor(s.Palette.TextMuted),
					s.When(checked, s.Background(s.Palette.Accent), s.BorderColor(s.Palette.Accent))).Children(func() {
					headless.Show(checked, func() {
						ui.Icon(lucide.Check()).AccessHidden(true).Style(s.Size(14), s.TextColor(s.Palette.AccentText), headless.IndicatorMotion().Attr())
					})
				})
			})
			var options headless.SwipeActionsOptions
			if folder.Peek() != "Archive" {
				options.Left = []headless.SwipeAction{{Label: "Archive", OnClick: func() { archive(m) },
					Render: func(b ui.Element) {
						b.Style(s.Background(s.Palette.SurfacePressed)).Children(func() { ui.Text("Archive") })
					}}}
			}
			options.OnActivate = func() {
				mods := ui.Current().Modifiers()
				chosen.Click(m, mods)
				if mods&(ui.Cmd|ui.Shift) != 0 {
					return
				}
				m.read.Set(true)
				reading.Set(compact())
			}
			open := ui.NewSignal(headless.SwipeDirection(0))
			headless.SwipeActions(open, m.subject, options, func(face ui.Element) {
				face.Style(s.Direction(s.Vertical), s.Align(s.Start), s.Padding(8), s.Gap(3),
					s.Background(s.Palette.Surface), s.Hover(s.Background(s.Palette.SurfaceHover)),
					s.When(checked, s.Background(s.Palette.Selection))).Children(func() {
					ui.Text(func() string {
						name := m.sender
						if !m.read.Get() {
							name = "• " + name
						}
						if m.flagged.Get() {
							name += "  ★"
						}
						return name
					}).Style(s.FontWeight(s.Semibold))
					ui.Text(m.subject).Style(s.When(func() bool { return !checked() }, s.TextColor(s.Palette.TextMuted)))
				})
				context := ui.NewSignal(false)
				ui.Watch(context.Get, func(show, _ bool) {
					if show && !checked() {
						chosen.SelectOnly(m)
					}
				})
				menu := headless.ContextMenu(face, context)
				menu.Popup(func(panel ui.Element) {
					panel.Style(s.Padding(5), s.Radius(10), s.Background(s.Palette.Surface),
						s.Shadow(s.BoxShadow{Y: 4, Blur: 16, Color: s.RGBA(0, 0, 0, .2)}))
					headless.CommandMenu(menu, commands, ids, render)
				})
			}).Style(s.Basis(0), s.Grow(1), s.MinWidth(0))
		})
	}
	list := func() {
		group := headless.CheckboxGroup(chosen, "Messages")
		group.Root.Style(s.Overflow(s.Scroll), s.Padding(6), s.Gap(4)).Children(func() {
			ui.Show(func() bool { return len(rows.Get()) == 0 }, func() { ui.Text("No messages") })
			ui.For(rows, func(m *mailMessage) *mailMessage { return m }, func(m *mailMessage) {
				row(group, m)
			})
		})
	}
	frame.Children(func() {
		headless.Workspace(headless.WorkspaceOptions{
			Navigation: headless.NavigationOptions{
				Pane:         headless.PaneOptions{Collapsed: folders, Reset: 152, Limits: ui.SplitLimits{FirstMin: 104, FirstMax: 240, SecondMin: 500}},
				CompactWidth: compactWidth, CompactDrawer: drawer, FullWidthTitleBar: true,
				TitleBar: func(_ func() float32) {
					headless.TitleBar(headless.TitleBarOptions{Label: "Mail", Embedded: true}).Style(s.Gap(8), s.Padding(0, 8)).Children(func() {
						ui.Show(reading, func() {
							ui.Button("Back").OnClick(func() { reading.Set(false) })
						}, func() {
							ui.Button("Folders").OnClick(func() {
								if compact() {
									drawer.Set(true)
								} else {
									folders.Set(!folders.Peek())
								}
							})
						})
						ui.Text(func() string {
							if compact() && chosen.Count() > 1 {
								return fmt.Sprintf("%d selected", chosen.Count())
							}
							return folder.Get()
						}).Style(s.FontWeight(s.Semibold))
						ui.Spacer()
						ui.Show(archived.CanUndo, func() {
							ui.Button("Undo").OnClick(func() {
								archived.Undo()
								if folder.Peek() == "Archive" {
									reading.Set(false)
								}
							})
						})
						ui.Show(func() bool { return !compact() }, func() {
							ui.Button("Details").OnClick(func() { hidden.Set(!hidden.Peek()) })
						})
					})
				},
			},
			Sidebar: func() {
				tree := headless.Sidebar(folder, "Mailboxes")
				tree.Root.Style(s.Padding(8), s.Gap(3)).Children(func() {
					for _, name := range []string{"Inbox", "Sent", "Archive"} {
						tree.Item(name, name, headless.SidebarItemOptions{}).Style(s.Padding(8), s.Radius(7), s.Hover(s.Background(s.Palette.SurfaceHover)),
							s.Checked(s.Background(s.Palette.Selection))).Children(func() { ui.Text(name) })
					}
				})
			},
			Content: func() {
				ui.Show(func() bool { return chosen.Count() > 0 }, func() {
					ui.Row().Style(s.Padding(0, 6), s.Gap(4), s.Align(s.Center), s.Wrap(true)).Children(func() {
						headless.ContextActions(commands, ids, render)
					})
				})
				ui.Show(reading, reader, list)
			},
			InspectorPane: headless.PaneOptions{Collapsed: hidden, Reset: 300, Limits: ui.SplitLimits{FirstMin: 260, SecondMin: 220, SecondMax: 440}},
			Inspector:     reader,
		})
	})
}
