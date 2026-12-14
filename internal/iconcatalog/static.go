//go:build !js || !wasm

package iconcatalog

import (
	_ "embed"
	"github.com/Cyenoch/mygoicons/catalog"
	"github.com/Cyenoch/mygoicons/catalog/lucidemeta"
	"github.com/Cyenoch/mygoicons/catalog/lucidesvg"
)

//go:embed LUCIDE-LICENSE
var License string

// Static is shared by the desktop gallery and the web asset exporter.
func Static() []Item {
	icons := catalog.Lucide().Icons
	aliases := make(map[string][]string)
	for _, icon := range icons {
		if icon.AliasOf != "" {
			aliases[icon.AliasOf] = append(aliases[icon.AliasOf], icon.ID)
		}
	}
	items := make([]Item, 0, lucidemeta.Count())
	for _, icon := range icons {
		if icon.AliasOf != "" {
			continue
		}
		meta, ok := lucidemeta.Lookup(icon.ID)
		id, name, source, found := lucidesvg.At(len(items))
		if !found || id != icon.ID || name != icon.Name || !ok || meta.Name != icon.Name {
			panic("Lucide metadata mismatch: " + icon.ID)
		}
		items = append(items, Item{
			Name: icon.Name, ID: icon.ID, SVG: icon.SVG, Source: source,
			Categories: meta.Categories, Tags: meta.Tags, Legacy: meta.Legacy, Aliases: aliases[icon.Name],
		})
	}
	return items
}
