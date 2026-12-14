package gallery

import "strings"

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
}

type categorySpec struct {
	ID    string
	Title string
	Open  bool
	Pages []*docPage
}

type galleryCatalog struct {
	Categories       []*categorySpec
	ByID             map[string]*docPage
	AllPages         []*docPage
	BlockCategories  []*categorySpec
	BlocksByID       map[string]*docPage
	AllBlocks        []*docPage
	ScreenCategories []*categorySpec
	ScreensByID      map[string]*docPage
	AllScreens       []*docPage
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
	blockCats := buildBlockCategories()
	screenCats := buildScreenCategories()
	byID, all := indexCategories(cats, "Component")
	blocksByID, allBlocks := indexCategories(blockCats, "Block")
	screensByID, allScreens := indexCategories(screenCats, "Screen")
	catalog := &galleryCatalog{
		Categories:       cats,
		ByID:             byID,
		AllPages:         all,
		BlockCategories:  blockCats,
		BlocksByID:       blocksByID,
		AllBlocks:        allBlocks,
		ScreenCategories: screenCats,
		ScreensByID:      screensByID,
		AllScreens:       allScreens,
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
		return strings.TrimSpace(p.Code) != ""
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

func (p *docPage) matches(query string) bool {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return true
	}
	haystack := strings.ToLower(p.Title + " " + p.ID + " " + p.Category + " " + p.Summary + " " + p.Keywords)
	for _, field := range strings.Fields(q) {
		if !strings.Contains(haystack, field) {
			return false
		}
	}
	return true
}

func visiblePagesInCategory(cat *categorySpec, query string) []*docPage {
	var out []*docPage
	for _, p := range cat.Pages {
		if p.matches(query) {
			out = append(out, p)
		}
	}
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
