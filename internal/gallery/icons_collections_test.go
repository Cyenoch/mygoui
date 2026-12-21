//go:build !js || !wasm

package gallery

import (
	"context"
	"fmt"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/Cyenoch/mygoui/internal/iconcatalog"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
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

func TestIconCategoryMembership(t *testing.T) {
	p, err := decodePack("test", []byte(`{"prefix":"test","icons":{"home":{"body":"<path/>"}},"categories":{"Places":["home","home"],"Buildings":["home"]}}`))
	if err != nil {
		t.Fatal(err)
	}
	c := p.index()
	var labels []string
	for _, key := range c.item("home").Categories {
		labels = append(labels, c.category(key))
	}
	if !slices.Equal(labels, []string{"Buildings", "Places"}) {
		t.Fatal(labels)
	}
}

func TestSearchPreviewRetry(t *testing.T) {
	isolateIcons(t)
	synctest.Test(t, func(t *testing.T) {
		old := remote.get
		defer func() { remote.get = old }()
		calls := 0
		remote.get = func(context.Context, string, int) (webResponse, error) {
			calls++
			if calls == 1 {
				return webResponse{status: 503}, nil
			}
			return webResponse{status: 200, body: []byte(`{"prefix":"mdi","icons":{"home":{"body":"<path d='M0 0H8V8Z'/>"}}}`)}, nil
		}
		results := ui.NewSignalFunc([]string{"mdi:home"}, slices.Equal[[]string])
		tt := ui.NewTesterWith(func() {
			v := &iconStudio{iconIndex: desktopIcons, iconStore: desktopIcons.openStore(), window: ui.Current()}
			keys := ui.NewMemoFunc(results.Get, slices.Equal)
			ui.Column().Style(s.Size(s.Fill)).Children(func() { v.searchGrid(keys, nil, nil) })
		}, 600, 600, ui.TesterOptions{ReduceMotion: true})
		defer tt.Close()
		settle := func() {
			tt.Advance(100 * time.Millisecond)
			synctest.Wait()
			settleTester(tt)
		}
		settle()
		if err := tt.Click("mdi:home"); err != nil {
			t.Fatal(err)
		}
		// A later search batch can replace the visible hits while details stay open.
		results.Set([]string{"lucide:house"})
		settleTester(tt)
		if err := tt.Click("Retry preview"); err != nil {
			t.Fatal(calls, err)
		}
		settle()
		if calls != 2 || !tt.HasText("Copy SVG") {
			t.Fatal("retry failed", calls)
		}
	})
}

func TestCollectionPreviewRetryThenMissing(t *testing.T) {
	isolateIcons(t)
	synctest.Test(t, func(t *testing.T) {
		old := remote.get
		defer func() { remote.get = old }()
		calls := 0
		remote.get = func(context.Context, string, int) (webResponse, error) {
			calls++
			if calls == 1 {
				return webResponse{status: 503}, nil
			}
			return webResponse{status: 200, body: []byte(`{"prefix":"mdi","icons":{},"not_found":["missing"]}`)}, nil
		}
		opened := false
		tt := ui.NewTester(func() {
			entries := map[string]collectionInfo{"mdi": {Name: "Test collection", Samples: []string{"missing"}}}
			ui.Column().Style(s.Size(s.Fill)).Children(func() {
				collectionGrid(entries, desktopIcons.openStore(), desktopIcons, func(string, string) { opened = true })
			})
		}, 390, 640)
		defer tt.Close()
		settleFrames(tt, 2)
		if err := tt.Click("Retry preview"); err != nil {
			t.Fatal(err)
		}
		settleFrames(tt, 2)
		if opened || calls != 2 || !tt.HasText("No preview available") || tt.HasText("Retry preview") {
			t.Fatalf("opened=%t, requests=%d, texts=%v", opened, calls, tt.Texts())
		}
		assertCleanDiagnostics(t, tt)
	})
}
