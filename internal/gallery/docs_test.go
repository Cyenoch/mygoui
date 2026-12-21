package gallery

import (
	"strings"
	"testing"
)

func TestCatalogDocsIntegrityAcrossAllEntries(t *testing.T) {
	cat := buildCatalog()
	if len(cat.AllPages) != 121 {
		t.Fatalf("expected 121 components, got %d", len(cat.AllPages))
	}
	if len(cat.AllBlocks) != 22 {
		t.Fatalf("expected 22 blocks, got %d", len(cat.AllBlocks))
	}
	if len(cat.AllScreens) != 12 {
		t.Fatalf("expected 12 screens, got %d", len(cat.AllScreens))
	}

	checkEntries := func(section string, pages []*docPage) {
		for _, p := range pages {
			if strings.TrimSpace(p.Code) == "" {
				t.Errorf("%s/%s missing Code for Usage section", section, p.ID)
			}
			if len(p.Accessibility) == 0 || len(p.Motion) == 0 || len(p.Responsive) == 0 || len(p.Performance) == 0 || len(p.AINotes) == 0 {
				t.Errorf("%s/%s missing enriched doc sections (a11y=%d motion=%d resp=%d perf=%d ai=%d)",
					section, p.ID, len(p.Accessibility), len(p.Motion), len(p.Responsive), len(p.Performance), len(p.AINotes))
			}
			if len(p.Related) == 0 {
				t.Errorf("%s/%s has empty Related list", section, p.ID)
			}
			for _, rel := range p.Related {
				if _, target := cat.findAny(rel); target == nil {
					t.Errorf("%s/%s Related ID %q does not exist in catalog", section, p.ID, rel)
				}
			}
			for _, row := range p.API {
				if row.Name == "" || row.Type == "" || row.Description == "" {
					t.Errorf("%s/%s has incomplete apiRow: %+v", section, p.ID, row)
				}
			}
			md := buildPageMarkdown(section, p)
			if strings.Contains(md, `kit "github.com/Cyenoch/mygoui"`) {
				t.Errorf("%s/%s must import kit from the UIArc subpackage", section, p.ID)
			}
			if !strings.Contains(md, "# "+p.Title) || !strings.Contains(md, "## Notes for AI") {
				t.Errorf("%s/%s generated incomplete Markdown", section, p.ID)
			}
			for _, forbidden := range []string{"More like this in Pro", "Get Pro"} {
				if strings.Contains(md, forbidden) {
					t.Errorf("%s/%s contains forbidden commercial text %q", section, p.ID, forbidden)
				}
			}
		}
	}

	checkEntries("Components", cat.AllPages)
	checkEntries("Blocks", cat.AllBlocks)
	checkEntries("Screens", cat.AllScreens)
}
