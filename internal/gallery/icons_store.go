package gallery

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
)

type iconLibrary struct {
	FavoriteCollections []string `json:"favoriteCollections"`
	Version             int      `json:"version"`
	Favorites           []string `json:"favorites"`
	Recent              []string `json:"recent"`
	Bag                 []string `json:"bag"`
	View                string   `json:"view"`
}

func appendIDs(ids []string, more ...string) []string {
	seen := make(map[string]bool, len(ids)+len(more))
	for _, id := range ids {
		seen[id] = true
	}
	out := slices.Clone(ids)
	for _, id := range more {
		if id != "" && !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}

func toggleID(ids []string, id string) []string {
	if i := slices.Index(ids, id); i >= 0 {
		return slices.Delete(slices.Clone(ids), i, i+1)
	}
	return append(slices.Clone(ids), id)
}

func (c *iconIndex) upgrade(data []byte) (iconLibrary, error) {
	lib := iconLibrary{Version: 2}
	if data != nil {
		lib.Version = 0
		if err := json.Unmarshal(data, &lib); err != nil {
			return iconLibrary{}, err
		}
		if lib.Version != 1 && lib.Version != 2 {
			return iconLibrary{}, fmt.Errorf("unsupported icons version %d", lib.Version)
		}
	}
	for _, set := range []*[]string{&lib.Favorites, &lib.Recent, &lib.Bag} {
		var keys []string
		for _, id := range *set {
			k := IconKey{"lucide", id}
			if lib.Version == 2 {
				var ok bool
				k, ok = parseKey(id)
				if !ok {
					continue
				}
			}
			if k.Prefix == "lucide" {
				k.ID = c.canonical(k.ID)
				if k.ID == "" {
					continue
				}
			}
			keys = append(keys, k.String())
		}
		*set = appendIDs(nil, keys...)
	}
	lib.FavoriteCollections = appendIDs(nil, slices.DeleteFunc(lib.FavoriteCollections, func(p string) bool { return !validPrefix(p) })...)
	lib.Version = 2
	lib.Recent = lib.Recent[:min(32, len(lib.Recent))]
	if lib.View != "Compact" && lib.View != "List" {
		lib.View = "Grid"
	}
	return lib, nil
}
func localIDs(keys []string, prefix string) []string {
	out := []string{}
	for _, k := range keys {
		if id, ok := strings.CutPrefix(k, prefix+":"); ok {
			out = append(out, id)
		}
	}
	return out
}
func (c *iconIndex) decodeLibrary(data []byte) (iconLibrary, error) {
	lib, err := c.upgrade(data)
	lib.Bag = localIDs(lib.Bag, c.prefix)
	lib.Favorites = localIDs(lib.Favorites, c.prefix)
	lib.Recent = localIDs(lib.Recent, c.prefix)
	return lib, err
}

type iconStore struct {
	favorites, recent, bag, collections *ui.Signal[[]string]
	view                                *ui.Signal[string]
}

// Own persistence at window scope so toast actions outlive the Icons page.
// The catalog arrives lazily on the web.
func (g *galleryState) initIconStore() {
	g.iconCatalog = ui.NewSignal((*iconIndex)(nil))
	g.iconStore = ui.NewSignal(iconStore{})
	ui.Watch(g.activeSection.Get, func(section, _ string) {
		if section == "Icons" {
			g.iconCatalog.Set(availableIcons())
		}
	})
	ui.Watch(g.iconCatalog.Get, func(index, _ *iconIndex) {
		if index != nil {
			g.iconStore.Set(index.openStore())
		}
	})
}

func (c *iconIndex) openStore() iconStore {
	window := ui.Current()
	prev, err := readIcons()
	data := prev
	if err == nil && data == nil {
		data, err = readLibrary(true)
	}
	lib, decodeErr := c.upgrade(data)
	if err == nil {
		err = decodeErr
	}
	if err != nil {
		window.AddToast(ui.Toast{Title: "Icon storage unavailable", Description: err.Error(), Type: "error"})
		lib, _ = c.upgrade(nil)
	}
	store := iconStore{ui.NewSignalFunc(lib.Favorites, slices.Equal), ui.NewSignalFunc(lib.Recent, slices.Equal), ui.NewSignalFunc(lib.Bag, slices.Equal), ui.NewSignalFunc(lib.FavoriteCollections, slices.Equal), ui.NewSignal(lib.View)}
	if err != nil {
		return store
	}
	ui.WatchFunc(func() iconLibrary {
		current := lib
		current.View = store.view.Get()
		current.Favorites = store.favorites.Get()
		current.Recent = store.recent.Get()
		current.FavoriteCollections = store.collections.Get()
		current.Bag = store.bag.Get()
		return current
	}, func(current, old iconLibrary) {
		if old.Version == 0 && (prev != nil || data == nil) {
			return
		}
		disk, err := readIcons()
		if err == nil && !bytes.Equal(prev, disk) {
			err = fmt.Errorf("icon library changed in another window; reopen the window")
		}
		if err == nil {
			next, e := json.Marshal(current)
			err = e
			if err == nil {
				err = writeIcons(next)
				if err == nil {
					prev = next
				}
			}
		}
		if err != nil {
			window.AddToast(ui.Toast{ID: "icon-storage", Title: "Couldn’t save icons", Description: err.Error(), Type: "error"})
		}
	}, nil)
	return store
}
func (v *iconStudio) remember(id string) {
	if _, ok := v.byID[id]; !ok {
		return
	}
	ids := appendIDs([]string{v.prefix + ":" + id}, v.recent.Get()...)
	v.recent.Set(ids[:min(len(ids), 32)])
}
