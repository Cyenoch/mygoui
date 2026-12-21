package gallery

import (
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"github.com/Cyenoch/mygostack/fuzzy"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type docSection struct {
	ID    string
	Title string
}

var standardSections = []docSection{
	{ID: "preview", Title: "Preview"},
	{ID: "usage", Title: "Usage"},
	{ID: "examples", Title: "Examples"},
	{ID: "variants", Title: "Variants & States"},
	{ID: "when-to-use", Title: "When to use"},
	{ID: "api", Title: "API reference"},
	{ID: "keyboard", Title: "Keyboard interactions"},
	{ID: "accessibility", Title: "Accessibility"},
	{ID: "motion", Title: "Motion"},
	{ID: "responsive", Title: "Responsive behavior"},
	{ID: "performance", Title: "Performance"},
	{ID: "ai-notes", Title: "Notes for AI"},
	{ID: "related", Title: "Related"},
}

type apiRow struct {
	Name        string
	Type        string
	Default     string
	Description string
}

type keyRow struct {
	Keys        string
	Description string
}

type exampleSpec struct {
	Title    string
	Filename string
	Code     string
	Preview  func(reset int)
}

type docPage struct {
	ID            string
	Title         string
	Kind          string
	Category      string
	Summary       string
	Keywords      string
	Filename      string
	Code          string
	WhenToUse     []string
	WhenNotToUse  []string
	API           []apiRow
	Keyboard      []keyRow
	A11yNote      string
	Examples      []exampleSpec
	Accessibility []string
	Motion        []string
	Responsive    []string
	Performance   []string
	AINotes       []string
	Related       []string
	Preview       func(reset int)
	Variants      func(reset int)

	searchReady    bool
	searchHaystack string
	searchMeta     string
}

type categorySpec struct {
	ID    string
	Title string
	Open  bool
	Pages []*docPage
}

type galleryCatalog struct {
	HeadlessCategories []*categorySpec
	HeadlessByID       map[string]*docPage
	AllHeadless        []*docPage
	Categories         []*categorySpec
	ByID               map[string]*docPage
	AllPages           []*docPage
	BlockCategories    []*categorySpec
	BlocksByID         map[string]*docPage
	AllBlocks          []*docPage
	ScreenCategories   []*categorySpec
	ScreensByID        map[string]*docPage
	AllScreens         []*docPage
	AllDocs            []*docPage
	searcher           *docSearcher
}

func styledPage(name, title string, view func(), summary string, params []apiRow, keys ...keyRow) *docPage {
	ex := compiledExample("uiarcexamples", name, title, view)
	return &docPage{
		ID: name, Title: title, Summary: summary, Filename: ex.Filename,
		Preview: ex.Preview, Code: ex.Code, API: params, Keyboard: keys,
	}
}

func indexCategories(cats []*categorySpec, kind string) (map[string]*docPage, []*docPage) {
	byID := make(map[string]*docPage, 96)
	var all []*docPage
	for _, cat := range cats {
		for _, p := range cat.Pages {
			p.Kind = kind
			p.Category = cat.Title
			if p.Filename == "" {
				p.Filename = strings.ToLower(strings.ReplaceAll(p.ID, " ", "_")) + ".go"
			}
			p.initSearchCache()
			byID[p.ID] = p
			all = append(all, p)
		}
	}
	return byID, all
}

func buildCatalog() *galleryCatalog {
	cats := []*categorySpec{
		{ID: "controls", Title: "Controls", Open: true, Pages: controlsPages()},
		{ID: "inputs", Title: "Inputs & Form", Open: true, Pages: inputsAndFormPages()},
		{ID: "pickers", Title: "Pickers", Open: true, Pages: pickersPages()},
		{ID: "dates-color", Title: "Dates & Color", Open: false, Pages: datesAndColorPages()},
		{ID: "tables-lists", Title: "Tables & Lists", Open: true, Pages: tablesAndListsPages()},
		{ID: "overlays-menus", Title: "Overlays & Menus", Open: false, Pages: overlaysAndMenusPages()},
		{ID: "display-feedback", Title: "Display & Feedback", Open: false, Pages: displayAndFeedbackPages()},
		{ID: "navigation", Title: "Navigation", Open: false, Pages: navigationPages()},
		{ID: "developer", Title: "Developer", Open: true, Pages: developerPages()},
		{ID: "social-media", Title: "Motion & Media", Open: true, Pages: socialAndMediaPages()},
		{ID: "charts", Title: "Charts", Open: true, Pages: chartsPages()},
		{ID: "desktop-shell", Title: "Desktop & Shell", Open: false, Pages: desktopAndShellPages()},
	}
	headlessCats := headlessCategories()
	headlessByID, allHeadless := indexCategories(headlessCats, "Headless")
	blockCats := buildBlockCategories()
	screenCats := buildScreenCategories()
	byID, all := indexCategories(cats, "Component")
	blocksByID, allBlocks := indexCategories(blockCats, "Block")
	screensByID, allScreens := indexCategories(screenCats, "Screen")
	allDocs := make([]*docPage, 0, len(allHeadless)+len(all)+len(allBlocks)+len(allScreens))
	allDocs = append(allDocs, allHeadless...)
	allDocs = append(allDocs, all...)
	allDocs = append(allDocs, allBlocks...)
	allDocs = append(allDocs, allScreens...)
	catalog := &galleryCatalog{
		HeadlessCategories: headlessCats,
		HeadlessByID:       headlessByID,
		AllHeadless:        allHeadless,
		Categories:         cats,
		ByID:               byID,
		AllPages:           all,
		BlockCategories:    blockCats,
		BlocksByID:         blocksByID,
		AllBlocks:          allBlocks,
		ScreenCategories:   screenCats,
		ScreensByID:        screensByID,
		AllScreens:         allScreens,
		AllDocs:            allDocs,
		searcher:           newDocSearcher(),
	}
	enrichCatalogDocs(catalog)
	return catalog
}

func (c *galleryCatalog) find(id string) *docPage {
	if p, ok := c.ByID[id]; ok {
		return p
	}
	if p, ok := c.ByID["TreeTable"]; ok {
		return p
	}
	if len(c.AllPages) > 0 {
		return c.AllPages[0]
	}
	return nil
}

func (c *galleryCatalog) findBlock(id string) *docPage {
	if id == "" {
		return nil
	}
	if p, ok := c.BlocksByID[id]; ok {
		return p
	}
	return nil
}

func (c *galleryCatalog) findScreen(id string) *docPage {
	if id == "" {
		return nil
	}
	if p, ok := c.ScreensByID[id]; ok {
		return p
	}
	return nil
}

func (c *galleryCatalog) findAny(id string) (string, *docPage) {
	if p := c.HeadlessByID[id]; p != nil {
		return "Headless", p
	}
	if p, ok := c.ByID[id]; ok {
		return "Components", p
	}
	if p, ok := c.BlocksByID[id]; ok {
		return "Blocks", p
	}
	if p, ok := c.ScreensByID[id]; ok {
		return "Screens", p
	}
	return "", nil
}

func (p *docPage) hasSection(id string) bool {
	if p == nil {
		return false
	}
	switch id {
	case "preview":
		return true
	case "usage":
		return p.Kind != "Headless" && strings.TrimSpace(p.Code) != ""
	case "examples":
		return len(p.Examples) > 0
	case "variants":
		return p.Variants != nil
	case "when-to-use":
		return len(p.WhenToUse) > 0 || len(p.WhenNotToUse) > 0
	case "api":
		return len(p.API) > 0
	case "keyboard":
		return len(p.Keyboard) > 0
	case "accessibility":
		return len(p.Accessibility) > 0 || p.A11yNote != ""
	case "motion":
		return len(p.Motion) > 0
	case "responsive":
		return len(p.Responsive) > 0
	case "performance":
		return len(p.Performance) > 0
	case "ai-notes":
		return len(p.AINotes) > 0
	case "related":
		return len(p.Related) > 0
	default:
		return false
	}
}

const (
	docFieldTitle = iota
	docFieldMeta
	docFieldKeywords
	docFieldSummary
	docFieldCount
)

func docFieldWeight(field int) int {
	switch field {
	case docFieldTitle:
		return 5
	case docFieldMeta:
		return 3
	case docFieldKeywords:
		return 2
	case docFieldSummary:
		return 2
	default:
		return 0
	}
}

func buildDocSearchHaystack(p *docPage) string {
	return strings.ToLower(p.Title + " " + p.ID + " " + p.Category + " " + p.Summary + " " + p.Keywords)
}

func buildDocSearchMeta(p *docPage) string {
	slug := pageSlug(p.ID)
	if slug == "" {
		return strings.TrimSpace(p.ID + " " + p.Category)
	}
	if p.ID == "" && p.Category == "" {
		return slug
	}
	return strings.TrimSpace(slug + " " + p.ID + " " + p.Category)
}

func (p *docPage) initSearchCache() {
	if p == nil {
		return
	}
	p.searchHaystack = buildDocSearchHaystack(p)
	p.searchMeta = buildDocSearchMeta(p)
	p.searchReady = true
}

func (p *docPage) haystack() string {
	if p.searchReady {
		return p.searchHaystack
	}
	return buildDocSearchHaystack(p)
}

func (p *docPage) searchField(field int) string {
	switch field {
	case docFieldTitle:
		return p.Title
	case docFieldMeta:
		if p.searchReady {
			return p.searchMeta
		}
		return buildDocSearchMeta(p)
	case docFieldKeywords:
		return p.Keywords
	case docFieldSummary:
		return p.Summary
	default:
		return ""
	}
}

func matchesAllTerms(haystack, qLower string) bool {
	n := len(qLower)
	i := 0
	for i < n {
		if b := qLower[i]; b < utf8.RuneSelf {
			if b == ' ' || b == '\t' || b == '\n' || b == '\r' || b == '\v' || b == '\f' {
				i++
				continue
			}
		} else {
			r, size := utf8.DecodeRuneInString(qLower[i:])
			if unicode.IsSpace(r) {
				i += size
				continue
			}
		}
		start := i
		for i < n {
			if b := qLower[i]; b < utf8.RuneSelf {
				if b == ' ' || b == '\t' || b == '\n' || b == '\r' || b == '\v' || b == '\f' {
					break
				}
				i++
			} else {
				r, size := utf8.DecodeRuneInString(qLower[i:])
				if unicode.IsSpace(r) {
					break
				}
				i += size
			}
		}
		if !strings.Contains(haystack, qLower[start:i]) {
			return false
		}
	}
	return true
}

type compiledQueryEntry struct {
	query   string
	pattern fuzzy.Pattern
	valid   bool
}

var catalogQueryCache struct {
	mu      sync.Mutex
	entries [8]compiledQueryEntry
	next    int
}

func compileCatalogPattern(query string) fuzzy.Pattern {
	catalogQueryCache.mu.Lock()
	for i := range catalogQueryCache.entries {
		e := &catalogQueryCache.entries[i]
		if e.valid && e.query == query {
			pat := e.pattern
			catalogQueryCache.mu.Unlock()
			return pat
		}
	}
	catalogQueryCache.mu.Unlock()

	pat := fuzzy.Compile(query, fuzzy.WithCrossFieldTerms(true), fuzzy.WithMinScore(1))

	catalogQueryCache.mu.Lock()
	catalogQueryCache.entries[catalogQueryCache.next] = compiledQueryEntry{
		query:   query,
		pattern: pat,
		valid:   true,
	}
	catalogQueryCache.next = (catalogQueryCache.next + 1) % len(catalogQueryCache.entries)
	catalogQueryCache.mu.Unlock()
	return pat
}

// docSearchHit represents a matched docPage along with its match tier and safe
// copied UTF-8 highlight byte ranges for Page.Title.
type docSearchHit struct {
	Page        *docPage
	Exact       bool
	Score       int
	TitleRanges []fuzzy.Range
}

// TitleSpansInto splits Page.Title into plain and highlighted UI spans,
// reusing dst[:0] without mutating or retaining Matcher scratch state.
func (h docSearchHit) TitleSpansInto(dst []ui.Span, highlight style.Attr) []ui.Span {
	if h.Page == nil {
		return dst[:0]
	}
	return fuzzy.SpansInto(dst, h.Page.Title, h.TitleRanges, highlight)
}

// docSearcher reuses a single fuzzy.Matcher and scratch buffers across catalog
// queries so repeated searches avoid per-keystroke buffer thrash.
type docSearcher struct {
	mu          sync.Mutex
	matcher     *fuzzy.Matcher
	matches     []fuzzy.FieldMatch
	matchByPage []int
}

func newDocSearcher() *docSearcher {
	return &docSearcher{matcher: fuzzy.NewMatcher()}
}

var docSearcherPool = sync.Pool{
	New: func() any {
		return newDocSearcher()
	},
}

func (s *docSearcher) matchesPage(p *docPage, pat fuzzy.Pattern) bool {
	s.mu.Lock()
	_, ok := s.matcher.MatchFields(pat, docFieldCount, func(field int) (string, int) {
		return p.searchField(field), docFieldWeight(field)
	})
	s.mu.Unlock()
	return ok
}

func (s *docSearcher) runFuzzyLocked(pages []*docPage, pat fuzzy.Pattern) {
	s.matches = s.matcher.SearchFieldsInto(s.matches, pat, len(pages), docFieldCount, docFieldWeight,
		func(i, field int) string { return pages[i].searchField(field) })

	if cap(s.matchByPage) < len(pages) {
		s.matchByPage = make([]int, len(pages))
	} else {
		s.matchByPage = s.matchByPage[:len(pages)]
		clear(s.matchByPage)
	}
	for mi, fm := range s.matches {
		s.matchByPage[fm.Index] = mi + 1
	}
}

func (s *docSearcher) filterPagesInto(dst []*docPage, pages []*docPage, query string) []*docPage {
	dst = dst[:0]
	if len(pages) == 0 {
		return dst
	}
	trimmed := strings.TrimSpace(query)
	if trimmed == "" {
		return append(dst, pages...)
	}

	qLower := strings.ToLower(trimmed)
	pat := compileCatalogPattern(trimmed)

	s.mu.Lock()
	defer s.mu.Unlock()

	s.runFuzzyLocked(pages, pat)

	for i, p := range pages {
		if p == nil || !matchesAllTerms(p.haystack(), qLower) {
			continue
		}
		if s.matchByPage[i] > 0 {
			s.matchByPage[i] = -s.matchByPage[i]
		}
		dst = append(dst, p)
	}
	for _, fm := range s.matches {
		if s.matchByPage[fm.Index] <= 0 {
			continue
		}
		if p := pages[fm.Index]; p != nil {
			dst = append(dst, p)
		}
	}
	return dst
}

func (s *docSearcher) searchPagesInto(
	dst []docSearchHit,
	rangeSlab []fuzzy.Range,
	pages []*docPage,
	query string,
) ([]docSearchHit, []fuzzy.Range) {
	dst = dst[:0]
	rangeSlab = rangeSlab[:0]
	if len(pages) == 0 {
		return dst, rangeSlab
	}
	trimmed := strings.TrimSpace(query)
	if trimmed == "" {
		for _, p := range pages {
			if p == nil {
				continue
			}
			dst = append(dst, docSearchHit{Page: p, Exact: true})
		}
		return dst, rangeSlab
	}

	qLower := strings.ToLower(trimmed)
	pat := compileCatalogPattern(trimmed)

	s.mu.Lock()
	defer s.mu.Unlock()

	s.runFuzzyLocked(pages, pat)

	// Exact all-word substring hits keep their original catalog order.
	for i, p := range pages {
		if p == nil || !matchesAllTerms(p.haystack(), qLower) {
			continue
		}
		hit := docSearchHit{Page: p, Exact: true}
		if mi := s.matchByPage[i]; mi > 0 {
			hit.Score = s.matches[mi-1].Score
			s.matchByPage[i] = -mi
		}
		dst = append(dst, hit)
	}

	// Fuzzy-only hits rank below exact hits by descending fuzzy score.
	for _, fm := range s.matches {
		if s.matchByPage[fm.Index] <= 0 {
			continue
		}
		p := pages[fm.Index]
		if p == nil {
			continue
		}
		dst = append(dst, docSearchHit{Page: p, Score: fm.Score})
	}

	// Highlight title terms even when keywords or metadata won the match.
	for i := range dst {
		start := len(rangeSlab)
		ranges := s.matcher.FieldRangesInto(rangeSlab[start:], dst[i].Page.Title, pat)
		rangeSlab = append(rangeSlab, ranges...)
		end := len(rangeSlab)
		dst[i].TitleRanges = rangeSlab[start:end:end]
	}
	return dst, rangeSlab
}

func (c *galleryCatalog) search(query string) []docSearchHit {
	if c == nil {
		return nil
	}
	return c.searchPages(c.AllPages, query)
}

func (c *galleryCatalog) searchAll(query string) []docSearchHit {
	if c == nil {
		return nil
	}
	return c.searchPages(c.AllDocs, query)
}

func (c *galleryCatalog) searchPages(pages []*docPage, query string) []docSearchHit {
	hits, _ := c.searchPagesInto(nil, nil, pages, query)
	return hits
}

func (c *galleryCatalog) searchPagesInto(
	dst []docSearchHit,
	rangeSlab []fuzzy.Range,
	pages []*docPage,
	query string,
) ([]docSearchHit, []fuzzy.Range) {
	if c != nil && c.searcher != nil {
		return c.searcher.searchPagesInto(dst, rangeSlab, pages, query)
	}
	s := docSearcherPool.Get().(*docSearcher)
	hits, slab := s.searchPagesInto(dst, rangeSlab, pages, query)
	docSearcherPool.Put(s)
	return hits, slab
}

func (p *docPage) matches(query string) bool {
	if p == nil {
		return false
	}
	trimmed := strings.TrimSpace(query)
	if trimmed == "" {
		return true
	}
	if matchesAllTerms(p.haystack(), strings.ToLower(trimmed)) {
		return true
	}
	pat := compileCatalogPattern(trimmed)
	s := docSearcherPool.Get().(*docSearcher)
	ok := s.matchesPage(p, pat)
	docSearcherPool.Put(s)
	return ok
}

func visiblePagesInCategory(cat *categorySpec, query string) []*docPage {
	if cat == nil || len(cat.Pages) == 0 {
		return nil
	}
	if strings.TrimSpace(query) == "" {
		return cat.Pages
	}
	s := docSearcherPool.Get().(*docSearcher)
	out := s.filterPagesInto(nil, cat.Pages, query)
	docSearcherPool.Put(s)
	return out
}

// Pages returns all registered component IDs in catalog order.
func Pages() []string {
	cat := buildCatalog()
	ids := make([]string, len(cat.AllPages))
	for i, p := range cat.AllPages {
		ids[i] = p.ID
	}
	return ids
}

// PageTitles returns all registered component titles in catalog order.
func PageTitles() []string {
	cat := buildCatalog()
	titles := make([]string, len(cat.AllPages))
	for i, p := range cat.AllPages {
		titles[i] = p.Title
	}
	return titles
}

// Categories returns the sidebar category names in catalog order.
func Categories() []string {
	cat := buildCatalog()
	names := make([]string, len(cat.Categories))
	for i, c := range cat.Categories {
		names[i] = c.Title
	}
	return names
}

// Blocks returns all registered block IDs in catalog order.
func Blocks() []string {
	cat := buildCatalog()
	ids := make([]string, len(cat.AllBlocks))
	for i, b := range cat.AllBlocks {
		ids[i] = b.ID
	}
	return ids
}

// BlockCategories returns the Blocks sidebar category names in catalog order.
func BlockCategories() []string {
	cat := buildCatalog()
	names := make([]string, len(cat.BlockCategories))
	for i, c := range cat.BlockCategories {
		names[i] = c.Title
	}
	return names
}

// Screens returns all registered screen IDs in catalog order.
func Screens() []string {
	cat := buildCatalog()
	ids := make([]string, len(cat.AllScreens))
	for i, s := range cat.AllScreens {
		ids[i] = s.ID
	}
	return ids
}

// ScreenCategories returns the Screens sidebar category names in catalog order.
func ScreenCategories() []string {
	cat := buildCatalog()
	names := make([]string, len(cat.ScreenCategories))
	for i, c := range cat.ScreenCategories {
		names[i] = c.Title
	}
	return names
}
