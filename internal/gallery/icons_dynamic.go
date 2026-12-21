package gallery

import (
	"fmt"
	"strings"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui/internal/iconcatalog"
	kit "github.com/Cyenoch/mygoui/uiarc"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (c *iconIndex) routeScope() string {
	if c.pack == nil {
		return ""
	}
	return c.prefix
}
func (c *iconIndex) title() string {
	if c.pack == nil {
		return "Lucide"
	}
	return c.pack.Info.Name
}
func (c *iconIndex) credit() string {
	if c.pack == nil {
		return "ISC  ·  Feather MIT"
	}
	return strings.Trim(c.pack.Info.Author.Name+"  ·  "+c.license, " ·")
}
func (c *iconIndex) category(key string) string {
	if label, ok := c.labels[key]; ok {
		return label
	}
	return key
}
func (c *iconIndex) copyLabel(ic iconcatalog.Item) string {
	if c.pack == nil {
		return expression(ic)
	}
	return "ui.MustParseSVG(...)"
}

type iconPreview struct {
	drawing
	err error
}

func (v *iconStudio) previewFor(id string) iconPreview {
	if cached, ok := v.dynamic[id]; ok {
		return cached
	}
	d, err := v.pack.draw(id)
	p := iconPreview{d, err}
	if len(v.dynamic) >= 192 {
		clear(v.dynamic)
	}
	v.dynamic[id] = p
	return p
}
func (v *iconStudio) graphic(ic iconcatalog.Item) ui.Element {
	if v.pack == nil {
		return ui.Icon(func() *ui.SVG { return v.drawing(ic) })
	}
	p := v.previewFor(ic.ID)
	if p.err != nil {
		return ui.Icon(lucide.CircleQuestionMark()).Label("Static preview unavailable")
	}
	if !p.mono {
		return ui.Image(p.svg).Element
	}
	return ui.Icon(func() *ui.SVG {
		width := v.stroke.Get()
		if width == "" || p.stroke == "" || width == p.stroke {
			return p.svg
		}
		key := ic.ID + ":" + width
		if svg := v.cache[key]; svg != nil {
			return svg
		}
		d, err := p.styled(iconStyle{stroke: width}).parse()
		if err != nil {
			return nil
		}
		if len(v.cache) >= 192 {
			clear(v.cache)
		}
		v.cache[key] = d.svg
		return d.svg
	})
}
func (v *iconStudio) dynamicSource(id, format string) string {
	p := v.previewFor(id)
	switch format {
	case "ID":
		return id
	case "Raw SVG":
		return p.raw
	case "Styled SVG":
		return p.styled(v.style()).raw
	case "MyGo":
		return p.drawing.goCode(v.style())
	default:
		return v.prefix + ":" + id
	}
}
func collectionButton(g *galleryState) {
	kit.Button("All Collections", kit.ButtonOptions{Variant: kit.Secondary, Override: kit.Override{Leading: func() { ui.Icon(lucide.Layers()).Style(s.Size(16)) }}}).Style(s.Width(s.Fill), s.Height(44)).OnClick(func() { g.applyRoute(route{section: "Icons", scope: overview}) })
}
func iconWorkspace(g *galleryState, builtin *iconIndex) {
	ui.DynamicOn(g.iconStore.Get, func(store iconStore) {
		if store.bag != nil {
			renderIconWorkspace(g, builtin, store)
		}
	})
}
func renderIconWorkspace(g *galleryState, builtin *iconIndex, store iconStore) {
	semantic := semanticResource(g.stack.queries, g.iconQuery)
	ui.DynamicOn(g.iconScope.Get, func(scope string) {
		switch scope {
		case "":
			resolved := func() bool { id := g.iconID.Get(); return builtin.canonical(id) == id }
			if !ui.Untrack(resolved) {
				ui.Current().Post(func() {
					if g.activeSection.Peek() == "Icons" && g.iconScope.Peek() == "" {
						if g.history != nil {
							g.applyRoute(g.history.current(g.catalog))
						} else {
							g.applyRoute(g.catalog.parseHash(g.route().hash()))
						}
					}
				})
			}
			ui.Show(resolved, func() { renderIconGrid(g, builtin, store, semantic) })
		case overview:
			collectionOverview(g, store, builtin, semantic)
		default:
			state, retry := iconLoader(g.stack.queries, scope)
			ui.Dynamic(func() {
				st := state.Get()
				if st.data == nil {
					collectionButton(g)
				}
				switch st.phase {
				case reading, fetching, cold:
					kit.EmptyState("Loading "+scope+"…", kit.NoticeOptions{})
				case failed, stale:
					loadError(st.err, retry)
				}
			})
			session := newIconGridSession()
			ui.DynamicOn(func() string {
				if data := state.Get().data; data != nil {
					return data.index.digest
				}
				return ""
			}, func(digest string) {
				if digest != "" {
					session.render(g, state.Peek().data.index, store, semantic)
				}
			})
		}
	})
}
func loadError(err error, retry func()) {
	ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Padding(8), s.Gap(8), s.Width(s.Fill)).Children(func() {
		ui.Text(err.Error()).Style(s.FontSize(13), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
		kit.Button("Retry", kit.ButtonOptions{Variant: kit.Secondary}).OnClick(retry)
	})
}

func (d drawing) goCode(style iconStyle) string {

	kind := "Image"
	ink := ""
	if d.mono {
		kind = "Icon"
		ink = fmt.Sprintf(`, s.TextColor(s.Hex(%q))`, style.color)
		style.color = ""
	}
	return fmt.Sprintf(`package icons

import (
 s "github.com/egoist/mygo/style"
 "github.com/egoist/mygo/ui"
)

var drawing = ui.MustParseSVG([]byte(%q))

func Icon() ui.Element {
 return ui.%s(drawing).Style(s.Size(%d)%s)
}
`, d.styled(style).raw, kind, style.size, ink)
}
