package gallery

import (
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

type route struct{ section, id, query, cats string }

func (r route) hash() string {
	hash := "#/" + strings.ToLower(r.section)
	if r.section == "Icons" {
		if r.id != "" {
			hash += "/" + r.id
		}
		var args []string
		if r.query != "" {
			args = append(args, "q="+url.QueryEscape(r.query))
		}
		if r.cats != "" {
			args = append(args, "cat="+r.cats)
		}
		if len(args) > 0 {
			hash += "?" + strings.Join(args, "&")
		}
		return hash
	}
	if r.id != "" {
		hash += "/" + pageSlug(r.id)
	}
	return hash
}

func (c *galleryCatalog) parseHash(hash string) route {
	fallback := route{section: "Components", id: "TreeTable"}
	path, ok := strings.CutPrefix(hash, "#/")
	if !ok {
		return fallback
	}
	path, raw, hasQuery := strings.Cut(path, "?")
	group, slug, detail := strings.Cut(path, "/")
	if hasQuery && group != "icons" {
		return fallback
	}
	var section string
	var pages []*docPage
	switch group {
	case "components":
		section, pages = "Components", c.AllPages
	case "blocks":
		section, pages = "Blocks", c.AllBlocks
	case "screens":
		section, pages = "Screens", c.AllScreens
	case "icons":
		args, err := url.ParseQuery(raw)
		if err != nil || detail && !iconSlug(slug) {
			return fallback
		}
		if c := availableIcons(); detail && c != nil {
			slug = c.canonical(slug)
			if slug == "" {
				return fallback
			}
		}
		cats := strings.Split(args.Get("cat"), ",")
		cats = slices.DeleteFunc(cats, func(cat string) bool { return !iconSlug(cat) })
		slices.Sort(cats)
		return route{section: "Icons", id: slug, query: limitQuery(args.Get("q")), cats: strings.Join(slices.Compact(cats), ",")}
	default:
		return fallback
	}
	if !detail && section != "Components" {
		return route{section: section}
	}
	for _, page := range pages {
		if pageSlug(page.ID) == slug {
			return route{section: section, id: page.ID}
		}
	}
	return fallback
}

func (g *galleryState) route() route {
	r := route{section: g.activeSection.Get()}
	switch r.section {
	case "Icons":
		r.id, r.query, r.cats = g.iconID.Get(), g.iconQuery.Get(), g.iconGroup.Get()
	case "Components":
		r.id = g.activePage.Get()
	case "Blocks":
		r.id = g.activeBlock.Get()
	case "Screens":
		r.id = g.activeScreen.Get()
	}
	return r
}

// Router.View retains previous page trees. The gallery already owns its
// workspace, so follow only the tab's location and keep one stage mounted.
type browserHistory struct {
	read   func() string
	write  func(hash string, replace bool)
	listen func(func())
	back   func()
	parent string
}

func (h *browserHistory) current(c *galleryCatalog) route {
	hash := h.read()
	r := c.parseHash(hash)
	if canonical := r.hash(); hash != canonical {
		h.write(canonical, true)
	}
	return r
}

func iconSlug(s string) bool {
	for _, r := range s {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-') {
			return false
		}
	}
	return s != ""
}

func (g *galleryState) applyRoute(r route) {
	if r.section == "Icons" {
		g.iconID.Set(r.id)
		g.iconQuery.Set(r.query)
		g.iconGroup.Set(r.cats)
	}
	g.navigateTo(r.section, r.id)
}

func (h *browserHistory) bind(g *galleryState) {
	window := ui.Current()
	var cancel func()
	stop := func() {
		if cancel != nil {
			cancel()
			cancel = nil
		}
	}
	ui.OnCleanup(stop)
	h.listen(func() {
		stop()
		h.parent = ""
		r := h.current(g.catalog)
		if r != ui.Untrack(g.route) {
			g.applyRoute(r)
		}
	})
	ui.Watch(g.route, func(r, prev route) {
		stop()
		hash := r.hash()
		if hash == h.read() {
			return
		}
		if r.section != "Icons" || prev.section != "Icons" {
			h.parent = ""
			h.write(hash, false)
			return
		}
		switch {
		case prev.id == "" && r.id != "":
			h.parent = prev.hash()
			if h.read() != h.parent {
				h.write(h.parent, true)
			}
			h.write(hash, false)
		case r.id == prev.id && r.cats == prev.cats:
			cancel = window.After(180*time.Millisecond, func() { h.write(hash, true) })
		case r.id == "" && hash == h.parent && h.back != nil:
			h.parent = ""
			h.back()
		default:
			h.write(hash, true)
		}
	})
}
