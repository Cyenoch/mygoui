package gallery

import (
	"strings"

	"github.com/Cyenoch/mygoicons/lucide"
	kit "github.com/Cyenoch/mygoui"
	style "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/command"
)

type page struct {
	name, keywords, caption string
	icon                    func() *ui.SVG
	render                  func()
}

var sections = []struct {
	name  string
	pages []page
}{
	{"Library", []page{
		{"Overview", "start dashboard stats", "Native building blocks for desktop and web.", lucide.LayoutGrid, overview},
		{"Actions", "button menu split dropdown context", "Primary actions, menus and keyboard shortcuts.", lucide.MousePointerClick, actions},
		{"Inputs", "select combobox date color slider", "Edit values, choose dates and adjust ranges.", lucide.SlidersHorizontal, inputs},
		{"Forms", "validation async submit file drop", "Validate and submit a workspace profile.", lucide.FormInput, forms},
		{"Feedback", "progress alert toast skeleton", "Communicate status without interrupting work.", lucide.Bell, feedback},
		{"Overlays", "dialog sheet drawer popover tooltip", "Focus, dismissal and confirmation.", lucide.Layers, overlays},
		{"Overrides", "slot custom style icon", "Replace content without replacing behavior.", lucide.Palette, overrides},
	}},
	{"Collections", []page{
		{"Tables", "datatable sort edit 10000", "10,000 rows · Sort by header or type to edit a name.", lucide.TableProperties, tables},
		{"Lists & trees", "virtual list treeview 10000", "Jump across 10,000 rows or expand a folder.", lucide.ListTree, lists},
	}},
	{"Applications", []page{
		{"Inbox", "master detail filterable collection", "Search messages and resize the reading pane.", lucide.Inbox, inbox},
		{"Settings", "settings shell preferences", "A resizable preferences window.", lucide.Settings, settings},
	}},
}

func Pages() []string {
	var names []string
	for _, section := range sections {
		for _, entry := range section.pages {
			names = append(names, entry.name)
		}
	}
	return names
}

var (
	line  = style.Of(style.Direction(style.Horizontal), style.Align(style.Center), style.Gap(12), style.NoShrink(true))
	fill  = style.Of(style.Width(style.Fill), style.Height(style.Fill))
	small = kit.ButtonOptions{Size: kit.Small, Variant: kit.Ghost}
)

func View() {
	appearance := kit.NewAppearance(false, kit.Violet)
	current := ui.NewSignal("Overview")
	query := ui.NewSignal("")
	palette := command.NewState()
	palette.Placeholder = "Search components and examples"
	size := ui.Current().Size()
	kit.KitProvider(appearance, func() {
		toolbar(appearance, palette)
		width := ui.NewSignal[float32](228)
		content := func() {
			for _, section := range sections {
				for _, entry := range section.pages {
					ui.Show(func() bool { return current.Get() == entry.name }, func() {
						ui.ScrollView().Style(style.Grow(1), style.MinHeight(0), style.Padding(26, 32, 40, 32), style.Gap(18)).Children(func() {
							kit.PageHeader(entry.name, entry.caption, kit.Override{})
							entry.render()
						})
					})
				}
			}
		}
		ui.Show(func() bool { return size.Get().Width >= 760 }, func() {
			kit.SplitPane(width, kit.SplitOptions{}, func() { navigation(current, query) }, content).
				Limits(ui.SplitLimits{FirstMin: 190, FirstMax: 310, SecondMin: 480})
		}, content)
		kit.StatusBar("Gallery status", func() {
			ui.Text("mygoui").Style(style.FontWeight(style.Semibold))
			ui.Text("/")
			ui.Text(current)
			ui.Spacer()
			ui.Text(func() string {
				mode := "Light"
				if appearance.Dark.Get() {
					mode = "Dark"
				}
				return mode + " · " + appearance.Accent.Get().String() + " · " + densities[appearance.Spacing.Get()]
			})
		})
		var groups []kit.CommandGroup
		for _, section := range sections {
			group := kit.CommandGroup{Label: section.name}
			for _, entry := range section.pages {
				group.Items = append(group.Items, command.Item{ID: entry.name, Title: entry.name, Keywords: entry.keywords})
			}
			groups = append(groups, group)
		}
		kit.CommandPalette(palette, kit.GroupCommands(groups...), func(name string) {
			query.Set("")
			current.Set(name)
		})
		kit.ToastStack(kit.ToastOptions{})
	})
}

func navigation(current, query *ui.Signal[string]) {
	ui.Column().Style(fill, style.Background(style.Palette.Surface)).Children(func() {
		kit.SearchInput(query, kit.InputOptions{Label: "Filter pages", Placeholder: "Filter pages", Style: []style.Attr{style.Margin(14, 12, 4, 12)}})
		kit.Sidebar(current, "Gallery pages", func() {
			for _, section := range sections {
				kit.SidebarSection(section.name, nil, nil, func() {
					for _, entry := range section.pages {
						terms := strings.ToLower(entry.name + " " + entry.keywords)
						kit.SidebarItem(entry.name, entry.name, kit.SidebarItemOptions{Icon: entry.icon()}).Hidden(func() bool {
							return !strings.Contains(terms, strings.ToLower(strings.TrimSpace(query.Get())))
						})
					}
				})
			}
		}, style.Width(style.Fill), style.Grow(1), style.NoShrink(false), style.MinHeight(0))
	})
}

var densities = map[float32]string{3.5: "Compact", 4: "Regular", 4.5: "Relaxed"}

func toolbar(appearance *kit.Appearance, palette *command.State) {
	size := ui.Current().Size()
	brand := func() {
		ui.Icon(lucide.Layers()).Style(style.Size(22), style.TextColor(style.Palette.Accent))
		ui.Text("mygoui").Style(style.FontWeight(style.Bold), style.FontSize(18))
	}
	find := func() {
		kit.Button("Find", kit.ButtonOptions{Size: kit.Small, Variant: kit.Secondary, Override: kit.Override{Trailing: func() {
			kit.Kbd(ui.KeyShortcut{Mods: ui.Cmd, Key: ui.KeyK}, kit.Override{})
		}}}).OnClick(func() { palette.Open.Set(true) })
	}
	menus := func() {
		menu := kit.DropdownOptions{Trigger: small}
		kit.DropdownMenu("Accent", func(menu *ui.Menu) {
			for accent := kit.Neutral; accent <= kit.Rose; accent++ {
				kit.MenuRadio(menu, accent.String(), appearance.Accent, accent)
			}
		}, menu)
		kit.DropdownMenu("Density", func(menu *ui.Menu) {
			for _, spacing := range []float32{3.5, 4, 4.5} {
				kit.MenuRadio(menu, densities[spacing], appearance.Spacing, spacing)
			}
		}, menu)
		kit.DropdownMenu("Reveal", func(menu *ui.Menu) {
			for index, name := range []string{"Crossfade", "Eclipse", "Split", "Rise"} {
				kit.MenuRadio(menu, name, appearance.Reveal, kit.Reveal(index))
			}
		}, menu)
	}
	switches := func() {
		kit.Switch(appearance.ReduceMotion, "Reduce motion", kit.CheckOptions{})
		kit.ThemeSwitch(appearance, kit.Override{})
	}
	ui.Show(func() bool { return size.Get().Width < 840 }, func() {
		ui.Column().BaseStyle(style.NoShrink(true), style.Padding(8, 12), style.Gap(6),
			style.Background(style.Palette.Surface), style.BorderWidth(0, 0, 1, 0), style.BorderColor(style.Palette.Border)).Children(func() {
			ui.Row().BaseStyle(line, style.Wrap(true), style.Justify(style.SpaceBetween)).Children(func() {
				row(func() { brand(); find() })
				row(switches)
			})
			row(menus)
		})
	}, func() {
		kit.Toolbar("Appearance", func() {
			brand()
			ui.Spacer()
			find()
			menus()
			switches()
		}, style.Padding(10, 16), style.Gap(10))
	})
}
