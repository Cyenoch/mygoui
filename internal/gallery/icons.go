package gallery

import (
	"fmt"
	"strings"

	"github.com/Cyenoch/mygoicons/catalog"
	"github.com/Cyenoch/mygoicons/lucide"
	kit "github.com/Cyenoch/mygoui"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type iconItem struct {
	Name string
	ID   string
	SVG  func() *ui.SVG
}

type iconGridRow struct {
	Key   string
	Cols  int
	Items []iconItem
}

var uniqueLucideIcons = loadUniqueLucideIcons()

func loadUniqueLucideIcons() []iconItem {
	col := catalog.Lucide()
	out := make([]iconItem, 0, len(col.Icons))
	for _, ic := range col.Icons {
		if ic.AliasOf != "" || ic.SVG == nil {
			continue
		}
		out = append(out, iconItem{
			Name: ic.Name,
			ID:   ic.ID,
			SVG:  ic.SVG,
		})
	}
	return out
}

var iconCategoryFilters = []struct {
	Label    string
	Keywords []string
}{
	{"All", nil},
	{"Arrows", []string{"arrow", "chevron", "move", "corner", "undo", "redo"}},
	{"Files", []string{"file", "folder", "doc", "clipboard", "save", "archive"}},
	{"UI", []string{"layout", "panel", "sidebar", "grid", "search", "sliders", "menu", "check"}},
	{"Media", []string{"play", "pause", "volume", "mic", "camera", "image", "video", "music"}},
	{"Status", []string{"alert", "info", "check", "shield", "lock", "bell", "flame", "sparkles"}},
}

func matchesIconFilter(ic iconItem, query, group string) bool {
	if group != "" && group != "All" {
		matchedGroup := false
		lowerID := strings.ToLower(ic.ID)
		for _, gf := range iconCategoryFilters {
			if gf.Label == group {
				for _, kw := range gf.Keywords {
					if strings.Contains(lowerID, kw) {
						matchedGroup = true
						break
					}
				}
				break
			}
		}
		if !matchedGroup {
			return false
		}
	}
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return true
	}
	hay := strings.ToLower(ic.Name + " " + ic.ID)
	for _, field := range strings.Fields(q) {
		if !strings.Contains(hay, field) {
			return false
		}
	}
	return true
}

func renderIconsView(state *galleryState) {
	tokens := kit.CurrentTokens()
	window := ui.Current()
	winSize := window.Size()

	columnsForWidth := func(w float32) int {
		switch {
		case w >= 1120:
			return 6
		case w >= 840:
			return 4
		case w >= 560:
			return 3
		default:
			return 2
		}
	}

	filteredIcons := ui.NewMemoFunc(func() []iconItem {
		q := state.iconQuery.Get()
		g := state.iconGroup.Get()
		out := make([]iconItem, 0, 256)
		for _, ic := range uniqueLucideIcons {
			if matchesIconFilter(ic, q, g) {
				out = append(out, ic)
			}
		}
		return out
	}, nil)

	gridRows := ui.NewMemoFunc(func() []iconGridRow {
		items := filteredIcons.Get()
		cols := columnsForWidth(winSize.Get().Width)
		rows := make([]iconGridRow, 0, (len(items)+cols-1)/cols)
		for i := 0; i < len(items); i += cols {
			end := min(i+cols, len(items))
			slice := items[i:end]
			key := fmt.Sprintf("%d:%s:%d", cols, slice[0].ID, len(slice))
			rows = append(rows, iconGridRow{Key: key, Cols: cols, Items: slice})
		}
		return rows
	}, nil)

	ui.Column().
		BaseStyle(s.Width(s.Fill), s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Align(s.Center)).
		Children(func() {
			ui.Column().
				BaseStyle(s.Width(s.Fill), s.MaxWidth(1040), s.Grow(1), s.MinHeight(0), s.Padding(28, 36, 20, 36), s.Gap(18)).
				Children(func() {
					// Header
					ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.End), s.Justify(s.SpaceBetween), s.Gap(16), s.Wrap(true)).Children(func() {
						kit.PageHeaderWith("Icons", kit.PageHeaderOptions{
							Breadcrumb:    []string{"mygoui", "Icons"},
							BreadcrumbFor: "Icons breadcrumb",
							Description:   "Complete deduplicated Lucide vector catalog. Click any icon to copy lucide.<Name>().",
						})
						ui.Text(func() string {
							return fmt.Sprintf("%s of %s icons", formatIntComma(len(filteredIcons.Get())), formatIntComma(len(uniqueLucideIcons)))
						}).BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontFeatures("tnum"), s.NoWrap(true)).
							Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
					})

					// Search + Group chips
					ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(12), s.Wrap(true), s.Width(s.Fill)).Children(func() {
						kit.SearchInput(state.iconQuery, kit.InputOptions{
							Label:       "Search Lucide icons",
							Placeholder: "Search by name or keyword (e.g. arrow-right, shield, terminal)...",
							Style:       []s.Attr{s.Grow(1), s.Basis(260), s.MinHeight(40), s.Height(40)},
						})
						ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6), s.Wrap(true)).Children(func() {
							for _, gf := range iconCategoryFilters {
								label := gf.Label
								active := func() bool { return state.iconGroup.Get() == label }
								ui.ButtonBase().Role(ui.RoleRadio).Label("Icon group "+label).Checked(active).
									BaseStyle(
										s.MinHeight(32), s.Height(32), s.Padding(0, 12), s.Radius(999),
										s.BorderWidth(1), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
									).
									Style(s.Dynamic(func() s.Attr {
										t := tokens()
										if active() {
											return s.Of(s.Background(t.Foreground), s.BorderColor(t.Foreground), s.TextColor(t.Background))
										}
										return s.Of(s.Background(t.Surface), s.BorderColor(t.Border), s.TextColor(t.TextSecondary), s.Hover(s.TextColor(t.Foreground), s.BorderColor(t.BorderStrong)))
									})).
									OnClick(func() { state.iconGroup.Set(label) }).
									Children(func() {
										ui.Text(label).BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontWeight(kit.TypeScale.LabelWeight))
									})
							}
						})
					})

					// Virtualized grid list of icon rows
					ui.Box().BaseStyle(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
						ui.Show(func() bool { return len(filteredIcons.Get()) == 0 }, func() {
							kit.EmptyState("No matching icons", kit.NoticeOptions{
								Description: "Try a broader keyword or switch back to All.",
								Override: kit.Override{
									Trailing: func() {
										kit.Button("Clear icon filter", kit.ButtonOptions{Size: kit.Small, Variant: kit.Secondary}).OnClick(func() {
											state.iconQuery.Set("")
											state.iconGroup.Set("All")
										})
									},
								},
							})
						}, func() {
							list := ui.List(gridRows, func(r iconGridRow) string { return r.Key }, func(r iconGridRow, row ui.ListRow) {
								cols := r.Cols
								row.Element().BaseStyle(s.Direction(s.Horizontal), s.Gap(10), s.Padding(0, 0, 10, 0), s.Width(s.Fill))
								for idx := 0; idx < cols; idx++ {
									if idx >= len(r.Items) {
										ui.Box().BaseStyle(s.Grow(1), s.Basis(0), s.MinWidth(0))
										continue
									}
									ic := r.Items[idx]
									expr := "lucide." + ic.Name + "()"
									ui.ButtonBase().Role(ui.RoleButton).Label(ic.Name).
										BaseStyle(
											s.Direction(s.Vertical), s.Align(s.Center), s.Justify(s.Center),
											s.Grow(1), s.Basis(0), s.MinWidth(0), s.Height(92), s.Padding(10, 8), s.Gap(8),
											s.Radius(14), s.BorderWidth(1), s.Cursor(s.CursorPointer),
										).
										Style(s.Dynamic(func() s.Attr {
											t := tokens()
											return s.Of(
												s.Background(t.Surface),
												s.BorderColor(t.Border),
												s.TextColor(t.Foreground),
												s.Hover(s.Background(t.SurfaceMuted), s.BorderColor(t.BorderStrong)),
												s.Pressed(s.Scale(.97)),
											)
										})).
										OnClick(func() {
											window.WriteClipboardThen(expr, func(err error) {
												if err != nil {
													window.AddToast(ui.Toast{Title: "Failed to copy " + expr, Type: "error"})
													return
												}
												window.AddToast(ui.Toast{Title: "Copied " + expr, Type: "success"})
											})
										}).
										Children(func() {
											ui.Icon(ic.SVG()).BaseStyle(s.Size(22), s.NoShrink(true)).
												Style(s.TextColor(func() s.Color { return tokens().Foreground })).AccessHidden(true)
											ui.Text(ic.ID).BaseStyle(s.FontSize(11), s.SingleLine(true), s.MinWidth(0), s.TextAlign(s.Center)).
												Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
										})
								}
							}).RowHeight(102).
								SelectionColor(s.Transparent).
								SelectionTextColor(s.Palette.Text).
								Style(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0)).
								Label("Lucide icon grid")
							_ = list
						})
					})
				})
		})
}

var _ = lucide.Copy
