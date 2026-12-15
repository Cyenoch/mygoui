//go:build !js || !wasm

package gallery

import (
	"fmt"
	"slices"
	"testing"

	"github.com/Cyenoch/mygoui/internal/iconcatalog"
)

func TestCollectionRoutes(t *testing.T) {
	c := buildCatalog()
	for input, want := range map[string]string{"collections/": "collections/", "collections/?q=arrow": "collections/?q=arrow", "collections/tabler/home": "collections/tabler/home", "collections/lucide/search": "search", "collections/lucide/home": "house"} {
		if got := c.parseHash("#/icons/" + input).hash(); got != "#/icons/"+want {
			t.Errorf("%s => %s", input, got)
		}
	}
	for _, bad := range []string{"../home", "%2f", "tabler/", "tabler/a/b", "tabler/-x", "tabler//"} {
		if c.parseHash("#/icons/collections/"+bad).section == "Icons" {
			t.Error(bad)
		}
	}
}
func TestLargeIconScope(t *testing.T) {
	items := make([]iconcatalog.Item, 32000)
	for i := range items {
		items[i].ID = fmt.Sprintf("a-%d", i)
	}
	items[31999].Categories = []string{"test"}
	c := newIndex(items, "tabler", "", "")
	if got := c.filter("^tabler:a-31999$", "test", nil).ids; !slices.Equal(got, []string{"a-31999"}) {
		t.Fatal(got)
	}
	if len(c.filter("", "", []string{"unknown"}).ids) != 0 || c.item("unknown").ID != "" {
		t.Fatal("missing ID resolved to first item")
	}
}
func TestLibraryUpgrade(t *testing.T) {
	lib, err := desktopIcons.upgrade([]byte(`{"version":1,"bag":["home","missing","house","search"]}`))
	if err != nil || !slices.Equal(lib.Bag, []string{"lucide:house", "lucide:search"}) {
		t.Fatal(lib, err)
	}
	lib, err = desktopIcons.upgrade([]byte(`{"version":2,"recent":["tabler:home","lucide:home","../../x:y"],"favoriteCollections":["tabler","tabler"]}`))
	if err != nil || !slices.Equal(lib.Recent, []string{"tabler:home", "lucide:house"}) || len(lib.FavoriteCollections) != 1 {
		t.Fatal(lib, err)
	}
}
