package gallery

import (
	"fmt"
	"strings"

	"github.com/Cyenoch/mygoicons/catalog"
	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/form"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/overlay"
	"github.com/Cyenoch/mygoui/theme"
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	iconCellMinWidth = 96
	iconCellHeight   = 76
	iconListHeight   = 380
)

// iconsState is the icon browser: the search the reader typed and the
// matches derived from it. It lists Lucide, the collection the library
// draws with. Twemoji would add 16 MB to the browser gallery and its own
// attribution to every distributed copy.
type iconsState struct {
	set   catalog.Collection
	query *ui.Signal[string]

	// filtered names what results was derived from.
	filtered string
	results  []catalog.Icon
	width    *ui.Signal[float32]
	// built counts the rows of the last pass, for the virtualization test.
	built int
}

func (st *iconsState) ensure() {
	if st.set.Prefix == "" {
		st.set = catalog.Lucide()
	}
	if st.query == nil {
		st.query = ui.NewSignal("")
	}
	if st.width == nil {
		st.width = ui.NewSignal(float32(0))
	}
}

func iconsStateOf(s *State) *iconsState {
	st := StateOf[iconsState](s, "icons")
	st.ensure()
	return st
}

// filter derives the drawings matching the search, once per query. An alias matches by its
// own name and ID and yields the drawing it repeats, once.
func (st *iconsState) filter() {
	st.ensure()
	set := st.set
	rawQuery := st.query.Get()
	if st.results != nil && rawQuery == st.filtered {
		return
	}
	st.filtered = rawQuery
	if st.results == nil {
		st.results = make([]catalog.Icon, 0, len(set.Icons))
	}
	st.results = st.results[:0]
	query := strings.ToLower(strings.TrimSpace(rawQuery))
	byName := make(map[string]catalog.Icon, len(set.Icons))
	for _, icon := range set.Icons {
		byName[icon.Name] = icon
	}
	shown := make(map[string]bool, len(set.Icons))
	for _, icon := range set.Icons {
		if !strings.Contains(strings.ToLower(icon.Name), query) && !strings.Contains(icon.ID, query) {
			continue
		}
		if icon.AliasOf != "" {
			icon = byName[icon.AliasOf]
		}
		if !shown[icon.Name] {
			shown[icon.Name] = true
			st.results = append(st.results, icon)
		}
	}
}

type iconRow struct {
	key     string
	columns int
	icons   []catalog.Icon
}

// iconBrowser searches a collection and copies an icon's Go expression.
func iconBrowser(s *State, st *iconsState) {
	st.ensure()
	c := ui.Current()
	set := st.set
	gap := theme.Scale(theme.Space4)
	var listEl *ui.ListElement[iconRow, string]
	ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(theme.Space12)).Children(func() {
		form.SearchField(st.query, form.SearchFieldOptions{
			AriaLabel: "Search icons", Placeholder: "Go name or Iconify ID", FullWidth: true,
			OnChange: func() {
				if listEl != nil {
					listEl.ScrollTo(0, mygostyle.Start)
				}
			},
		})
		ui.DynamicOn(func() int {
			st.filter()
			return len(st.results)
		}, func(n int) {
			mygoui.Typography(fmt.Sprintf("%d icons · %s %s · %s", n, set.Title, set.Version, set.License),
				mygoui.TypographyOptions{Type: theme.TypeBodyXS, Muted: true})
		})
		ui.Show(func() bool {
			st.filter()
			return len(st.results) == 0
		}, func() {
			mygoui.EmptyState(mygoui.EmptyStateOptions{
				Icon: lucide.SearchX(), Title: "No icons found",
			})
		}, func() {
			rowsFn := func() []iconRow {
				st.filter()
				w := st.width.Get()
				columns := max(1, int((w+gap)/(theme.Scale(iconCellMinWidth)+gap)))
				n := (len(st.results) + columns - 1) / columns
				rows := make([]iconRow, n)
				for r := range n {
					start := r * columns
					end := min(start+columns, len(st.results))
					rows[r] = iconRow{
						key:     fmt.Sprintf("%d:%s", columns, st.results[start].Name),
						columns: columns,
						icons:   st.results[start:end],
					}
				}
				return rows
			}
			listEl = ui.List(rowsFn, func(row iconRow) string { return row.key }, func(row iconRow, _ ui.ListRow) {
				st.built++
				ui.OnCleanup(func() { st.built-- })
				ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(theme.Scale(iconCellHeight)), mygostyle.Gap(gap)).Children(func() {
					for _, icon := range row.icons {
						iconCell(s, set, icon)
					}
					for range row.columns - len(row.icons) {
						ui.Box().Style(mygostyle.Grow(1), mygostyle.Basis(0))
					}
				})
			}).RowHeight(theme.Scale(iconCellHeight)).
				OnWidth(func(w float32) {
					if w != st.width.Peek() {
						st.width.Set(w)
					}
				}).
				Style(
					mygostyle.Width(mygostyle.Fill),
					mygostyle.Height(theme.Scale(iconListHeight)),
					mygostyle.BorderWidth(theme.Hairline),
					mygostyle.BorderColor(func() mygostyle.Color { return theme.ColorsFor(c).Border }),
					mygostyle.Radius(func() float32 { _ = theme.Version(); return theme.RadiusScale().LG }),
				).Label("Icons")
		})
	})
}

// iconCell is one drawing with its Go name. Activating it copies the
// expression that returns it.
func iconCell(s *State, set catalog.Collection, icon catalog.Icon) {
	c := ui.Current()
	expression := set.Prefix + "." + icon.Name + "()"
	cell := ui.ButtonBase().Key(icon.Name).Style(
		mygostyle.Grow(1),
		mygostyle.Basis(0),
		mygostyle.MinWidth(0),
		mygostyle.Height(mygostyle.Fill),
		mygostyle.Radius(func() float32 { _ = theme.Version(); return theme.RadiusScale().MD }),
		mygostyle.Overflow(mygostyle.Clip),
		mygostyle.Padding(theme.Scale(theme.Space4)),
		mygostyle.Gap(theme.Scale(theme.Space8)),
		mygostyle.Justify(mygostyle.Center),
		mygostyle.Align(mygostyle.Center),
		mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).Foreground }),
		style.DynamicBackgroundAttr(func() (mygostyle.Color, mygostyle.Color, mygostyle.Color) {
			t := theme.ColorsFor(c)
			return mygostyle.Transparent, t.Accent, t.Accent
		}),
	).Label(icon.Name).Description(set.Prefix + ":" + icon.ID)
	cell.Children(func() {
		ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(theme.Scale(theme.Space8)), mygostyle.Align(mygostyle.Center)).Children(func() {
			ui.Icon(icon.SVG()).Style(mygostyle.Width(theme.Scale(20)), mygostyle.Height(theme.Scale(20)))
			style.Text(ui.Text(icon.Name), theme.XS()).Style(
				mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).Muted }),
				mygostyle.SingleLine(true),
				mygostyle.MaxWidth(theme.Scale(iconCellMinWidth-8)),
			)
		})
	})
	cell.OnClick(func() {
		c.WriteClipboard(expression)
		overlay.Toast(&overlaysStateOf(s).toasts, overlay.ToastOptions{
			ID: "icon-copied", Title: "Copied " + expression,
		})
	})
}

// iconSizesExample shows that an icon takes its size from the element and
// its color from the text around it.
func iconSizesExample() {
	c := ui.Current()
	ui.Row().Style(mygostyle.Wrap(true), mygostyle.Gap(theme.Space24), mygostyle.Align(mygostyle.Center)).Children(func() {
		for _, size := range []float32{14, 16, 20, 24, 32} {
			ui.Icon(lucide.Sparkles()).
				Style(mygostyle.Width(theme.Scale(size)), mygostyle.Height(theme.Scale(size))).
				Label(fmt.Sprintf("Sparkles at %.0f", size))
		}
		for _, pick := range []func(theme.Palette) mygostyle.Color{
			func(t theme.Palette) mygostyle.Color { return t.Muted },
			func(t theme.Palette) mygostyle.Color { return t.Primary },
			func(t theme.Palette) mygostyle.Color { return t.Destructive },
		} {
			ui.Row().Style(mygostyle.TextColor(func() mygostyle.Color { return pick(theme.ColorsFor(c)) })).Children(func() {
				ui.Icon(lucide.Heart()).
					Style(mygostyle.Width(theme.Scale(24)), mygostyle.Height(theme.Scale(24))).
					Label("Heart")
			})
		}
	})
}

// iconComponentsExample passes icons to the components that take one.
func iconComponentsExample() {
	ui.Row().Style(mygostyle.Wrap(true), mygostyle.Gap(theme.Space12), mygostyle.Align(mygostyle.Center)).Children(func() {
		mygoui.Button(mygoui.ButtonOptions{Label: "Download", Icon: lucide.Download()})
		mygoui.Button(mygoui.ButtonOptions{
			Label: "Settings", Icon: lucide.Settings(), IconOnly: true, Variant: mygoui.ButtonOutline,
		})
		mygoui.Button(mygoui.ButtonOptions{
			Label: "Delete", Icon: lucide.Trash2(), Variant: mygoui.ButtonDanger,
		})
	})
}

func init() {
	RegisterComponent(ComponentPage{
		ID: "icons", Title: "Icons", Group: "Foundations", Order: 15,
		Description: "Lucide icons from mygoicons, as typed Go functions.",
		Examples: []ComponentExample{
			{
				Title:       "Browse",
				Description: "Search by Go name or Iconify ID; activating an icon copies its expression.",
				Demo:        func(s *State) { iconBrowser(s, iconsStateOf(s)) },
			},
			{
				Title:       "Size and color",
				Description: "The element sets the size; the text color sets the stroke.",
				Demo:        func(s *State) { iconSizesExample() },
			},
			{
				Title:       "In components",
				Description: "Components with an Icon option take the same value.",
				Demo:        func(s *State) { iconComponentsExample() },
			},
		},
		Import: `import (
    "github.com/Cyenoch/mygoicons/lucide"
    "github.com/Cyenoch/mygoui"
    "github.com/egoist/mygo/ui"
)`,
		Code: `ui.Icon(lucide.Search()).Style(style.Width(16), style.Height(16)).Label("Search")

mygoui.Button(mygoui.ButtonOptions{
    Label: "Download", Icon: lucide.Download(),
})`,
		Params: []ComponentParam{
			{"Icon", "*ui.SVG", "nil", "Any mygoicons accessor, such as lucide.Download()."},
			{"IconOnly", "bool", "false", "Shows the icon alone; Label stays the accessible name."},
		},
		Tokens: []string{"Foreground", "Muted", "Accent"},
	})
}
