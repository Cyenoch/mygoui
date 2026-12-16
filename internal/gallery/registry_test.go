package gallery

import (
	"slices"
	"strings"
	"sync"
	"testing"
	"unicode/utf8"

	"github.com/Cyenoch/mygostack/fuzzy"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func assertValidTitleSpans(t *testing.T, hit docSearchHit, hl style.Attr) string {
	t.Helper()
	title := hit.Page.Title
	prevEnd := -1
	for i, r := range hit.TitleRanges {
		if r.Start < 0 || r.End <= r.Start || r.End > len(title) {
			t.Fatalf("TitleRanges[%d] = %+v out of bounds for %q (len=%d)", i, r, title, len(title))
		}
		if prevEnd >= 0 && r.Start <= prevEnd {
			t.Fatalf("TitleRanges not strictly sorted/coalesced: prevEnd=%d cur=%+v in %q", prevEnd, r, title)
		}
		if !utf8.ValidString(title[r.Start:r.End]) {
			t.Fatalf("TitleRanges[%d] = %+v splits invalid UTF-8 in %q", i, r, title)
		}
		prevEnd = r.End
	}

	spans := hit.TitleSpansInto(nil, hl)
	var rebuilt strings.Builder
	for _, sp := range spans {
		if !utf8.ValidString(sp.Text) {
			t.Fatalf("span text contains invalid UTF-8: %q", sp.Text)
		}
		rebuilt.WriteString(sp.Text)
	}
	if rebuilt.String() != title {
		t.Fatalf("rebuilt spans %q != title %q", rebuilt.String(), title)
	}
	return rebuilt.String()
}

func TestRegistryCatalogSearchExactOrderAndEmptyReset(t *testing.T) {
	catalog := buildCatalog()

	// Empty and whitespace-only queries restore the full catalog in exact order.
	for _, empty := range []string{"", "   ", "\t\n"} {
		hits := catalog.search(empty)
		if len(hits) != len(catalog.AllPages) {
			t.Fatalf("search(%q) returned %d hits, want %d", empty, len(hits), len(catalog.AllPages))
		}
		for i, h := range hits {
			if h.Page != catalog.AllPages[i] || !h.Exact || len(h.TitleRanges) != 0 {
				t.Fatalf("search(%q)[%d] = %+v, want page %q exact without ranges", empty, i, h, catalog.AllPages[i].ID)
			}
		}
		for _, cat := range catalog.Categories {
			got := visiblePagesInCategory(cat, empty)
			if !slices.Equal(got, cat.Pages) {
				t.Fatalf("visiblePagesInCategory(%q, %q) did not restore exact category order", cat.ID, empty)
			}
		}
	}

	// Exact all-word substring matches preserve original catalog order and stay
	// consistent with p.matches across every category group.
	allCats := append(append(slices.Clone(catalog.Categories), catalog.BlockCategories...), catalog.ScreenCategories...)
	for _, query := range []string{"table", "data table", "button", "dialog", "chart"} {
		qLower := strings.ToLower(query)
		for _, cat := range allCats {
			got := visiblePagesInCategory(cat, query)
			var wantExact []*docPage
			for _, p := range cat.Pages {
				matched := p.matches(query)
				inVisible := slices.Contains(got, p)
				if matched != inVisible {
					t.Fatalf("query %q page %q: p.matches()=%v != visiblePagesInCategory()=%v", query, p.ID, matched, inVisible)
				}
				if matchesAllTerms(p.haystack(), qLower) {
					wantExact = append(wantExact, p)
				}
			}
			if len(got) < len(wantExact) {
				t.Fatalf("query %q cat %q: got %d visible, fewer than %d exact", query, cat.ID, len(got), len(wantExact))
			}
			for i, p := range wantExact {
				if got[i] != p {
					t.Fatalf("query %q cat %q exact[%d] = %q, want %q (exact order must be preserved)", query, cat.ID, i, got[i].ID, p.ID)
				}
			}
		}
	}

	// Synthetic ordering check: an exact-only hit appearing later in the slice
	// must still rank ahead of a fuzzy-only hit appearing earlier.
	pFuzzy := &docPage{ID: "DataTable", Title: "Data table", Category: "Tables"}
	pExact := &docPage{ID: "GridLayout", Title: "Grid", Category: "Layout", Keywords: "dtbl"}
	pFuzzy.initSearchCache()
	pExact.initSearchCache()

	synthCat := &categorySpec{
		ID:    "synth",
		Title: "Synth",
		Pages: []*docPage{pFuzzy, pExact},
	}
	ordered := visiblePagesInCategory(synthCat, "dtbl")
	if len(ordered) != 2 || ordered[0] != pExact || ordered[1] != pFuzzy {
		t.Fatalf("expected exact hit %q before fuzzy hit %q, got %v", pExact.ID, pFuzzy.ID, ordered)
	}
}

func TestRegistryCatalogSearchFuzzyCrossFieldAndSpans(t *testing.T) {
	catalog := buildCatalog()
	hl := style.Of(style.FontWeight(style.Semibold))
	page := &docPage{Title: "Go", Keywords: "observability"}
	hits := catalog.searchPages([]*docPage{page}, "go observability")
	if len(hits) != 1 || !slices.Equal(hits[0].TitleRanges, []fuzzy.Range{{Start: 0, End: 2}}) {
		t.Fatalf("expected Go highlighted even when the keyword wins: %+v", hits)
	}

	// Real catalog abbreviated & cross-field queries.
	cases := []struct {
		name     string
		query    string
		allDocs  bool
		wantID   string
		wantTopN int
		wantHL   bool
	}{
		{name: "abbreviated DataTable", query: "dtbl", wantID: "DataTable", wantTopN: 3, wantHL: true},
		{name: "cross-field CommandPalette", query: "cmd pal", wantID: "CommandPalette", wantTopN: 3, wantHL: true},
		{name: "cross-field tbl sort", query: "tbl sort", wantID: "DataTable", wantTopN: 3, wantHL: true},
		{name: "abbreviated WorkspaceSettings", query: "wrk settings", allDocs: true, wantID: "WorkspaceSettings", wantTopN: 3, wantHL: true},
		{name: "slug match tree-table", query: "tree-table", wantID: "TreeTable", wantTopN: 3, wantHL: false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var hits []docSearchHit
			if tc.allDocs {
				hits = catalog.searchAll(tc.query)
			} else {
				hits = catalog.search(tc.query)
			}
			if len(hits) == 0 {
				t.Fatalf("query %q returned 0 hits", tc.query)
			}

			foundIdx := -1
			for i, h := range hits {
				assertValidTitleSpans(t, h, hl)
				if h.Page.ID == tc.wantID {
					foundIdx = i
				}
				if i > 0 && !hits[i-1].Exact && !h.Exact && hits[i-1].Score < h.Score {
					t.Fatalf("fuzzy hits not sorted by descending score at %d: %d < %d", i, hits[i-1].Score, h.Score)
				}
			}
			if foundIdx < 0 || foundIdx >= tc.wantTopN {
				ids := make([]string, min(len(hits), 8))
				for i := range ids {
					ids[i] = hits[i].Page.ID
				}
				t.Fatalf("query %q: want %q within top %d, got idx=%d (top=%v)", tc.query, tc.wantID, tc.wantTopN, foundIdx, ids)
			}
			if tc.wantHL && len(hits[foundIdx].TitleRanges) == 0 {
				t.Fatalf("query %q hit %q expected non-empty TitleRanges", tc.query, tc.wantID)
			}
		})
	}

	// CJK, emoji, and punctuation cross-field matching with safe UTF-8 spans.
	cjkPages := []*docPage{
		{
			ID:       "TableSortCJK",
			Title:    "数据表格 / DataTable 🚀",
			Category: "表格与列表",
			Keywords: "table sort 排序 筛选 cmd+k",
			Summary:  "支持多列排序与快速过滤的虚拟化数据表格。",
		},
		{
			ID:       "CommandCJK",
			Title:    "命令面板 · Palette",
			Category: "浮层与菜单",
			Keywords: "command palette 快捷键 ⌘K",
			Summary:  "全局模糊命令搜索与快捷触发面板。",
		},
	}
	for _, p := range cjkPages {
		p.initSearchCache()
	}

	for _, tc := range []struct {
		query  string
		wantID string
	}{
		{query: "数据 sort", wantID: "TableSortCJK"},
		{query: "表格 筛选", wantID: "TableSortCJK"},
		{query: "🚀 table", wantID: "TableSortCJK"},
		{query: "命令 pal", wantID: "CommandCJK"},
		{query: "⌘k 面板", wantID: "CommandCJK"},
	} {
		hits := catalog.searchPages(cjkPages, tc.query)
		if len(hits) == 0 || hits[0].Page.ID != tc.wantID {
			t.Fatalf("CJK/punctuation query %q = %+v, want top %q", tc.query, hits, tc.wantID)
		}
		for _, h := range hits {
			assertValidTitleSpans(t, h, hl)
		}
	}

	// Unmatched queries return empty without panicking.
	if got := catalog.searchAll("xyz-unlikely-token-9999"); len(got) != 0 {
		t.Fatalf("expected 0 hits for unmatched query, got %d", len(got))
	}
}

func TestRegistrySearchMatcherReuseNoBleedAndRace(t *testing.T) {
	catalog := buildCatalog()
	hl := style.Of(style.FontWeight(style.Semibold))

	// Capture ranges from search #1, then run many subsequent searches on the
	// same catalog searcher; search #1's copied TitleRanges must never mutate.
	firstHits := catalog.search("cmd pal")
	if len(firstHits) == 0 {
		t.Fatal("expected hits for cmd pal")
	}
	wantTitle := firstHits[0].Page.Title
	wantRanges := slices.Clone(firstHits[0].TitleRanges)
	wantSpans := firstHits[0].TitleSpansInto(nil, hl)

	for _, q := range []string{"dtbl", "tbl sort", "liq glass", "button", "nonexistent-zzz", "", "chart line", "nav"} {
		_ = catalog.searchAll(q)
	}

	if firstHits[0].Page.Title != wantTitle || !slices.Equal(firstHits[0].TitleRanges, wantRanges) {
		t.Fatalf("TitleRanges mutated after subsequent searches: got %+v, want %+v", firstHits[0].TitleRanges, wantRanges)
	}
	gotSpans := firstHits[0].TitleSpansInto(nil, hl)
	if len(gotSpans) != len(wantSpans) {
		t.Fatalf("TitleSpansInto len mutated after subsequent searches: got %d, want %d", len(gotSpans), len(wantSpans))
	}
	for i := range wantSpans {
		if gotSpans[i].Text != wantSpans[i].Text || (gotSpans[i].Style != (style.Attr{})) != (wantSpans[i].Style != (style.Attr{})) {
			t.Fatalf("TitleSpansInto[%d] mutated after subsequent searches: got %+v, want %+v", i, gotSpans[i], wantSpans[i])
		}
	}

	// Concurrent reads/searches across catalog, category filter, and p.matches (-race).
	queries := []string{"cmd pal", "dtbl", "tbl sort", "liq glass", "dialog", "", "tree-table", "xyz-miss"}
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func(worker int) {
			defer wg.Done()
			var spanBuf []ui.Span
			var hitBuf []docSearchHit
			var rangeSlab []fuzzy.Range
			for iter := 0; iter < 40; iter++ {
				q := queries[(worker+iter)%len(queries)]
				hitBuf, rangeSlab = catalog.searchPagesInto(hitBuf, rangeSlab, catalog.AllDocs, q)
				for _, h := range hitBuf {
					spanBuf = h.TitleSpansInto(spanBuf, hl)
					if len(spanBuf) == 0 && h.Page.Title != "" {
						t.Errorf("empty spans for non-empty title %q", h.Page.Title)
					}
				}
				cat := catalog.Categories[(worker+iter)%len(catalog.Categories)]
				vis := visiblePagesInCategory(cat, q)
				for _, p := range cat.Pages {
					if p.matches(q) != slices.Contains(vis, p) {
						t.Errorf("concurrent mismatch on query %q page %q", q, p.ID)
					}
				}
			}
		}(g)
	}
	wg.Wait()
}

func BenchmarkRegistryCatalogSearchReuse(b *testing.B) {
	catalog := buildCatalog()
	dst := make([]docSearchHit, 0, len(catalog.AllDocs))
	slab := make([]fuzzy.Range, 0, 256)

	// Warmup matcher and output buffers.
	dst, slab = catalog.searchPagesInto(dst, slab, catalog.AllDocs, "tbl sort")
	if len(dst) == 0 {
		b.Fatal("expected hits for tbl sort")
	}

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		dst, slab = catalog.searchPagesInto(dst, slab, catalog.AllDocs, "tbl sort")
	}
}

func BenchmarkRegistryCategoryFilterReuse(b *testing.B) {
	catalog := buildCatalog()
	cat := catalog.Categories[0]
	s := newDocSearcher()
	dst := make([]*docPage, 0, len(cat.Pages))

	dst = s.filterPagesInto(dst, cat.Pages, "btn")
	if len(dst) == 0 {
		b.Fatal("expected hits for btn")
	}

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		dst = s.filterPagesInto(dst, cat.Pages, "btn")
	}
}

func BenchmarkRegistryPageMatchesFuzzy(b *testing.B) {
	catalog := buildCatalog()
	p := catalog.find("DataTable")
	if !p.matches("tbl sort") {
		b.Fatal("expected DataTable to match tbl sort")
	}

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		if !p.matches("tbl sort") {
			b.Fatal("expected match")
		}
	}
}
