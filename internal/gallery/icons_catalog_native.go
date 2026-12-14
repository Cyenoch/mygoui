//go:build !js || !wasm

package gallery

import (
	"github.com/Cyenoch/mygoicons/catalog/lucidemeta"
	"github.com/Cyenoch/mygoui/internal/iconcatalog"
)

var desktopIcons = indexIcons(iconcatalog.Static(), lucidemeta.SnapshotInfo().IconifyVersion, iconcatalog.License)

func availableIcons() *iconIndex { return desktopIcons }

func renderIconsView(state *galleryState) { renderIconGrid(state, desktopIcons) }
