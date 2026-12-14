package gallery

import (
	"encoding/json"
	"fmt"
	"slices"

	"github.com/egoist/mygo/ui"
)

type iconLibrary struct {
	Version   int      `json:"version"`
	Favorites []string `json:"favorites"`
	Recent    []string `json:"recent"`
	Bag       []string `json:"bag"`
	View      string   `json:"view"`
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

func (c *iconIndex) decodeLibrary(data []byte) (iconLibrary, error) {
	var lib iconLibrary
	if len(data) > 0 {
		if err := json.Unmarshal(data, &lib); err != nil {
			return iconLibrary{}, err
		}
		if lib.Version != 1 {
			return iconLibrary{}, fmt.Errorf("unsupported icons version %d", lib.Version)
		}
	}
	lib.Version = 1
	for _, set := range []*[]string{&lib.Favorites, &lib.Recent, &lib.Bag} {
		for i, id := range *set {
			(*set)[i] = c.canonical(id)
		}
		*set = appendIDs([]string{}, (*set)...)
	}
	lib.Recent = lib.Recent[:min(32, len(lib.Recent))]
	if lib.View != "Compact" && lib.View != "List" {
		lib.View = "Grid"
	}
	return lib, nil
}

type iconStore struct {
	favorites, recent, bag *ui.Signal[[]string]
	view                   *ui.Signal[string]
}

func (c *iconIndex) openStore() iconStore {
	window := ui.Current()
	data, err := readIcons()
	lib, decodeErr := c.decodeLibrary(data)
	if err == nil {
		err = decodeErr
	}
	if err != nil {
		window.AddToast(ui.Toast{Title: "Icon storage unavailable", Description: err.Error(), Type: "error"})
		lib, _ = c.decodeLibrary(nil)
	}
	store := iconStore{ui.NewSignalFunc(lib.Favorites, slices.Equal), ui.NewSignalFunc(lib.Recent, slices.Equal), ui.NewSignalFunc(lib.Bag, slices.Equal), ui.NewSignal(lib.View)}
	if err == nil {
		ui.WatchFunc(func() iconLibrary {
			return iconLibrary{1, store.favorites.Get(), store.recent.Get(), store.bag.Get(), store.view.Get()}
		}, func(current, prev iconLibrary) {
			if prev.Version == 0 {
				return
			}
			data, err := json.Marshal(current)
			if err == nil {
				err = writeIcons(data)
			}
			if err != nil {
				window.AddToast(ui.Toast{ID: "icon-storage", Title: "Couldn’t save icons", Description: err.Error(), Type: "error"})
			}
		}, nil)
	}
	return store
}

func (s iconStore) remember(id string) {
	ids := appendIDs([]string{id}, s.recent.Get()...)
	s.recent.Set(ids[:min(len(ids), 32)])
}
