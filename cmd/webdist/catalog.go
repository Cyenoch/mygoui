//go:build !js || !wasm

package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/Cyenoch/mygoicons/catalog/lucidemeta"
	"github.com/Cyenoch/mygoicons/catalog/lucidesvg"
	"github.com/Cyenoch/mygoui/internal/iconcatalog"
	"github.com/egoist/mygo/ui"
)

//go:embed LUCIDE-LICENSE
var license string

func catalogJSON() ([]byte, error) {
	items := iconcatalog.Static()
	if len(items) != iconcatalog.Count || len(items) != lucidesvg.Count() || len(items) != lucidemeta.Count() {
		return nil, fmt.Errorf("inconsistent Lucide catalog: %d icons, %d SVGs, %d metadata records", len(items), lucidesvg.Count(), lucidemeta.Count())
	}
	categories := lucidemeta.Categories()
	rows := make([][7]any, len(items))
	for i, item := range items {
		id, name, svg, ok := lucidesvg.At(i)
		if !ok || id == "" || name == "" || id != item.ID || name != item.Name {
			return nil, fmt.Errorf("inconsistent Lucide identity at %d: %s", i, id)
		}
		if _, err := ui.ParseSVG([]byte(svg)); err != nil {
			return nil, fmt.Errorf("%s: %w", id, err)
		}
		indices := make([]int, len(item.Categories))
		for j, cat := range item.Categories {
			indices[j] = slices.Index(categories, cat)
		}
		aliases := item.Aliases
		if aliases == nil {
			aliases = []string{}
		}
		rows[i] = [7]any{name, id, svg, indices, item.Tags, item.Legacy, aliases}
	}
	var data bytes.Buffer
	enc := json.NewEncoder(&data)
	enc.SetEscapeHTML(false)
	err := enc.Encode(map[string]any{"version": iconcatalog.Version, "lucide": lucidemeta.SnapshotInfo().IconifyVersion, "license": license, "categories": categories, "icons": rows})
	return data.Bytes(), err
}
