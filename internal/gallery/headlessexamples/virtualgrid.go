package headlessexamples

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygostack/selection"
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// VirtualGrid shares file identity and selection across both views.
func VirtualGrid() {
	type entry struct {
		name   *ui.Signal[string]
		parent *ui.Signal[*entry]
		text   string
	}
	var files []*entry
	add := func(parent *entry, name, text string) *entry {
		f := &entry{ui.NewSignal(name), ui.NewSignal(parent), text}
		files = append(files, f)
		return f
	}
	root := add(nil, "Studio", "")
	notes := add(root, "Notes", "")
	design := add(root, "Design", "")
	add(root, "Brief.txt", "Build a travel journal.")
	add(root, "Route.txt", "Follow the coast to the lighthouse.")
	add(notes, "Plan.txt", "Sketch the map first.")
	add(notes, "Ideas.txt", "Collect field recordings.")
	add(design, "Colors.txt", "Indigo, clay and sand.")
	add(design, "Type.txt", "Use a serif for headings.")

	folder := ui.NewSignal(root)
	model := selection.New[*entry]()
	selected := model.FocusSignal()
	key := func(f *entry) *entry { return f }
	items := ui.NewMemoFunc(func() []*entry {
		var rows []*entry
		for _, f := range files {
			if f.parent.Get() == folder.Get() {
				rows = append(rows, f)
			}
		}
		return rows
	}, slices.Equal[[]*entry])
	available := func(dir, item *entry, name string) bool {
		for _, f := range files {
			if f != item && f.parent.Peek() == dir && strings.EqualFold(f.name.Peek(), name) {
				return false
			}
		}
		return true
	}

	grid := ui.NewSignal(true)
	preview := ui.NewSignal(false)
	phase := ui.NewSignal(headless.InlineIdle)
	var view ui.Element
	open := func(f *entry) {
		view.Focus()
		if f.text != "" {
			selected.Set(f)
			preview.Set(true)
			return
		}
		model.Clear()
		model.ClearFocus()
		folder.Set(f)
	}
	rename := func() {
		if model.Count() == 1 && model.IsSelected(selected.Peek()) {
			phase.Set(headless.InlineEditing)
		}
	}
	ui.Watch(phase.Get, func(next, _ headless.InlineEditPhase) {
		if next == headless.InlineIdle && ui.Current().FocusTakesText() {
			view.Focus()
		}
	})
	headless.NavigationSplitView(headless.NavigationOptions{
		CompactWidth: 440, Pane: headless.PaneOptions{Reset: 150, Limits: ui.SplitLimits{FirstMin: 126, FirstMax: 200, SecondMin: 268}},
	}, func() {
		children := func(dir *entry) []*entry {
			var out []*entry
			for _, f := range files {
				if f.text == "" && f.parent.Get() == dir {
					out = append(out, f)
				}
			}
			return out
		}
		tree := headless.TreeView([]*entry{root}, key, children, func(f *entry, r ui.TreeRow) {
			r.Element().Style(s.Align(s.Center), s.Radius(7), s.Checked(s.Background(s.Palette.Selection)))
			ui.Text(f.name).Style(s.MinWidth(0), s.SingleLine(true))
		}, headless.TreeOptions[*entry, *entry]{Label: "Folders", Expanded: ui.NewSet(root), ItemLabel: func(f *entry) string { return f.name.Get() }, Prefix: func(r ui.TreeRow) {
			ui.Box().Style(s.Width(r.Depth() * 12))
			r.Arrow().Style(s.Width(24), s.Height(32), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				if r.HasChildren() {
					ui.Text(func() string {
						if r.Expanded() {
							return "▾"
						}
						return "▸"
					})
				}
			})
		}})
		tree.Select(folder).RowHeight(32).Style(s.Height(s.Fill), s.Padding(6))
	}, func() {
		ui.Column().Style(s.Gap(8), s.Width(s.Fill), s.PaddingX(4)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(4)).Children(func() {
				tool := func(label string, icon *ui.SVG, click func()) ui.Element {
					btn := headless.Button(label).OnClick(click).Style(s.Size(32), s.Radius(8), s.NoShrink(true),
						s.Hover(s.Background(s.Palette.SurfaceHover)), s.Disabled(s.TextColor(s.Palette.TextMuted)))
					btn.Children(func() { ui.Icon(icon).Style(s.Size(17)).AccessHidden(true) })
					return btn
				}
				tool("Up", lucide.ArrowUp(), func() { open(folder.Peek().parent.Peek()) }).Disabled(func() bool { return folder.Get() == root })
				ui.Text(func() string { return folder.Get().name.Get() }).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.FontWeight(s.Semibold))
				for _, tiles := range []bool{true, false} {
					label, icon := "Grid", lucide.LayoutGrid()
					if !tiles {
						label, icon = "List", lucide.List()
					}
					tool(label, icon, func() {
						grid.Set(tiles)
						ui.Current().Post(func() { view.Focus() })
					}).Role(ui.RoleToggleButton).Checked(func() bool { return grid.Get() == tiles }).
						Style(s.Checked(s.Background(s.Palette.Selection)))
				}
			})
			ui.DynamicOn(grid.Get, func(tiles bool) {
				box := headless.BoxSelect(model).AutoScroll(ui.NewScrollState())
				options := headless.CollectionOptions[*entry, *entry]{Label: "Workspace files", Multiple: model, ItemLabel: func(f *entry) string { return f.name.Peek() }}
				render := func(f *entry, row ui.ListRow) {
					cell := row.Element().Label(f.name).Style(s.Align(s.Center), s.PaddingX(8), s.Gap(6), s.Radius(9),
						s.Hover(s.Background(s.Palette.SurfaceHover)), s.Checked(s.Background(s.Palette.Accent.Alpha(.16))))
					size := 18
					if tiles {
						box.Item(f, cell)
						cell.Style(s.Justify(s.Center))
						size = 26
					} else {
						cell.Style(s.Direction(s.Horizontal))
					}
					icon, ink := lucide.FileText(), s.Palette.TextMuted
					cell.Drag(f)
					if f.text == "" {
						icon, ink = lucide.Folder(), s.Palette.Accent
						over := headless.DropZone(cell, func(src *entry) bool {
							return src != f && src.parent.Peek() == folder.Peek() && available(f, src, src.name.Peek())
						}, func(src *entry, _ ui.Point) {
							src.parent.Set(f)
							model.SelectOnly(f)
						})
						cell.Style(s.When(over, s.Background(s.Palette.Selection)))
					}
					ui.Icon(icon).Style(s.Size(size), s.TextColor(ink), s.NoShrink(true)).AccessHidden(true)
					ui.Text(f.name).Style(s.SingleLine(true), s.MinWidth(0), s.MaxWidth(s.Fill), s.FontSize(13))
				}
				if tiles {
					view = headless.VirtualGrid(items, key, render, options).CellSize(104, 72).OnActivate(open).Element
					box.Attach(view, func(p *ui.Painter, r ui.Rect) { p.Fill(r, s.Palette.Accent.Alpha(.14), 4) })
				} else {
					view = headless.VirtualList(items, key, render, options).RowHeight(38).OnActivate(open).Element
				}
				view.Style(s.Height(152), s.Gap(4)).OnShortcut(0, ui.KeyF2, rename)
				ui.Watch(selected.Get, func(f, _ *entry) {
					if preview.Peek() && f != nil {
						model.SelectOnly(f)
					}
				})
				headless.QuickPreview(view, items.Get, selected, preview, func(panel ui.Element, f *entry) {
					panel.Label("Quick preview").Style(s.Width(s.Percent(90)), s.MaxWidth(360), s.Padding(20), s.Gap(10), s.Radius(14), s.Background(s.Palette.Surface),
						s.Shadow(s.BoxShadow{Y: 6, Blur: 24, Color: s.RGBA(0, 0, 0, .24)}))
					ui.Text(f.name).Style(s.FontWeight(s.Semibold), s.SingleLine(true))
					if f.text == "" {
						for _, child := range files {
							if child.parent.Peek() == f {
								ui.Text(child.name).Style(s.SingleLine(true))
							}
						}
					} else {
						ui.Text(f.text)
					}
					ui.Button("Close").Style(s.AlignSelf(s.End)).OnClick(func() { preview.Set(false) })
				})
			})
			ui.Show(func() bool { return phase.Get() != headless.InlineIdle }, func() {
				f := selected.Peek()
				edit := headless.InlineEdit(f.name, headless.InlineEditOptions{
					Label: "File name", Phase: phase, BlurAction: headless.InlineBlurCancel,
					Validate: func(name string) string {
						if strings.TrimSpace(name) != name || name == "" || strings.Contains(name, "/") || name == "." || name == ".." {
							return "Invalid name"
						}
						if !available(folder.Peek(), f, name) {
							return "Name in use"
						}
						return ""
					},
				})
				ui.Row().Style(s.Height(32), s.Align(s.Center), s.Gap(6)).Children(func() {
					edit.Input().SetTextSelection(0, len([]rune(f.name.Peek()))).AutoFocus().
						Style(s.Grow(1), s.MinWidth(0), s.Basis(0), s.Height(32), s.PaddingX(8), s.Radius(8), s.Background(s.Palette.SurfaceHover))
					ui.Show(edit.Invalid, func() { ui.Text(edit.Error).Style(s.FontSize(12)) })
				})
			}, func() {
				empty := func() bool { return model.Count() != 1 || !model.IsSelected(selected.Get()) }
				ui.Row().Style(s.Height(32), s.Gap(6), s.Justify(s.End)).Children(func() {
					ui.Show(func() bool { return model.Count() > 1 }, func() {
						ui.Text(func() string { return fmt.Sprintf("%d selected", model.Count()) }).Style(s.FontSize(12), s.AlignSelf(s.Center))
					})
					ui.Button("Rename").Disabled(empty).OnClick(rename)
					ui.Button("Open").Disabled(empty).OnClick(func() { open(selected.Peek()) })
				})
			})
		})
	}).Style(s.Height(236), s.Grow(0))
}
