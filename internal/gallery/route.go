package gallery

import (
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/Cyenoch/mygostack/router"
	"github.com/egoist/mygo/ui"
)

const overview = "/"

var prefixPattern = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`)
var idPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

func validPrefix(p string) bool { return len(p) <= 128 && prefixPattern.MatchString(p) }
func validID(id string) bool    { return len(id) <= 256 && idPattern.MatchString(id) }

type IconKey struct{ Prefix, ID string }

func (k IconKey) String() string { return k.Prefix + ":" + k.ID }
func parseKey(s string) (IconKey, bool) {
	p, id, _ := strings.Cut(s, ":")
	return IconKey{p, id}, validPrefix(p) && validID(id)
}

type iconSearch struct {
	query string
	cats  string
}

var iconSearchCodec = newIconSearchCodec()

func newIconSearchCodec() router.SearchCodec[iconSearch] {
	codec := router.Search[iconSearch]().
		StrNorm("q", func(s *iconSearch) *string { return &s.query }, "", limitQuery).
		StrCSV("cat", func(s *iconSearch) *string { return &s.cats }, router.CSVOptions{
			Filter: iconSlug, Sort: true, Dedupe: true,
		}).
		WithWriterOptions(router.QueryWriterOptions{PreserveOrder: true, SafeChars: ","})
	if err := codec.Err(); err != nil {
		panic(err)
	}
	return codec
}

type route struct{ section, scope, id, query, cats string }

const headlessHome = "HeadlessButton"

func sectionLabel(section string) string {
	if section == "Components" {
		return "UIArc"
	}
	return section
}

func (r route) slug() string {
	id := r.id
	if r.section == "Headless" {
		id = strings.TrimPrefix(id, "Headless")
	}
	return pageSlug(id)
}

func (r route) hash() string {
	hash := "#/" + strings.ToLower(r.section)
	if r.section == "Icons" {
		if r.scope != "" {
			hash += "/collections/" + strings.TrimPrefix(r.scope, overview)
		}
		if r.id != "" {
			hash += "/" + r.id
		}
		if args := iconSearchCodec.EncodeQuery(iconSearch{query: r.query, cats: r.cats}); args != "" {
			// SafeChars applies to every field, but only category separators are literal.
			if strings.HasPrefix(args, "q=") {
				q, _, _ := strings.Cut(args, "&")
				args = strings.ReplaceAll(q, ",", "%2C") + args[len(q):]
			}
			hash += "?" + args
		}
		return hash
	}
	if r.id != "" {
		hash += "/" + r.slug()
	}
	return hash
}

func (c *galleryCatalog) parseHash(hash string) route {
	fallback := route{section: "Headless", id: headlessHome}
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
	case "headless":
		section, pages = "Headless", c.AllHeadless
	case "components":
		if !detail {
			return route{section: "Components", id: "TreeTable"}
		}
		section, pages = "Components", c.AllPages
	case "blocks":
		section, pages = "Blocks", c.AllBlocks
	case "screens":
		section, pages = "Screens", c.AllScreens
	case "icons":
		args, err := url.ParseQuery(raw)
		if err != nil {
			return fallback
		}
		// Gallery links use the first cat parameter, while StrCSV reads all of them.
		if cats := args["cat"]; len(cats) > 1 {
			args["cat"] = cats[:1]
		}
		search := iconSearchCodec.Decode(router.NewQueryReader(args))
		scope := ""
		if rest, ok := strings.CutPrefix(slug, "collections/"); ok {
			if rest == "" {
				return route{section: "Icons", scope: overview, query: search.query}
			}
			scope, slug, detail = strings.Cut(rest, "/")
			if !validPrefix(scope) || detail && !validID(slug) {
				return fallback
			}
			if scope == "lucide" {
				scope = ""
			}
		}
		if detail && !iconSlug(slug) {
			return fallback
		}
		if c := availableIcons(); scope == "" && detail && c != nil {
			slug = c.canonical(slug)
			if slug == "" {
				return fallback
			}
		}
		return route{section: "Icons", scope: scope, id: slug, query: search.query, cats: search.cats}
	default:
		return fallback
	}
	if !detail && (section == "Blocks" || section == "Screens") {
		return route{section: section}
	}
	for _, page := range pages {
		if (route{section: section, id: page.ID}).slug() == slug {
			return route{section: section, id: page.ID}
		}
	}
	return fallback
}

func (g *galleryState) route() route {
	r := route{section: g.activeSection.Get()}
	switch r.section {
	case "Icons":
		r.scope = g.iconScope.Get()
		r.id, r.query, r.cats = g.iconID.Get(), g.iconQuery.Get(), g.iconGroup.Get()
	case "Headless":
		r.id = g.activeHeadless.Get()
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
		g.iconScope.Set(r.scope)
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
		case prev.scope != r.scope:
			h.parent = ""
			if h.read() != prev.hash() {
				h.write(prev.hash(), true)
			}
			h.write(hash, false)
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
