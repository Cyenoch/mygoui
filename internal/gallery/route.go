package gallery

import (
	"strings"

	"github.com/egoist/mygo/ui"
)

type route struct{ section, id string }

func (r route) hash() string {
	hash := "#/" + strings.ToLower(r.section)
	if r.id != "" {
		hash += "/" + pageSlug(r.id)
	}
	return hash
}

func (c *galleryCatalog) parseHash(hash string) route {
	fallback := route{"Components", "TreeTable"}
	path, ok := strings.CutPrefix(hash, "#/")
	if !ok {
		return fallback
	}
	group, slug, detail := strings.Cut(path, "/")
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
		section = "Icons"
	default:
		return fallback
	}
	if !detail && section != "Components" {
		return route{section, ""}
	}
	for _, page := range pages {
		if pageSlug(page.ID) == slug {
			return route{section, page.ID}
		}
	}
	return fallback
}

func (g *galleryState) route() route {
	r := route{section: g.activeSection.Get()}
	switch r.section {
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
}

func (h *browserHistory) current(c *galleryCatalog) route {
	hash := h.read()
	r := c.parseHash(hash)
	if canonical := r.hash(); hash != canonical {
		h.write(canonical, true)
	}
	return r
}

func (h *browserHistory) bind(g *galleryState) {
	h.listen(func() {
		r := h.current(g.catalog)
		if r != ui.Untrack(g.route) {
			g.navigateTo(r.section, r.id)
		}
	})
	ui.Watch(g.route, func(r, prev route) {
		if hash := r.hash(); hash != h.read() {
			h.write(hash, false)
		}
	})
}
