//go:build !js || !wasm

package gallery

import (
	"github.com/Cyenoch/mygoicons/catalog/lucidemeta"
	"github.com/Cyenoch/mygoui/internal/gallery/iconmatch"
	"github.com/Cyenoch/mygoui/internal/iconcatalog"
)

var desktopIcons = indexIcons(iconcatalog.Static(), lucidemeta.SnapshotInfo().IconifyVersion, iconcatalog.License)

func availableIcons() *iconIndex { return desktopIcons }

func renderIconsView(state *galleryState) { renderIconGrid(state, desktopIcons) }

func (v *iconStudio) loadShapes(done func(*iconmatch.Index, error)) {
	done(iconmatch.Open(iconmatch.Embedded, len(v.ids), lucidemeta.CanonicalDigest()))
}
