//go:build !js || !wasm

package gallery

import "github.com/Cyenoch/mygoui/internal/iconcatalog"

var desktopIcons = iconcatalog.Static()

func renderIconsView(state *galleryState) {
	renderIconGrid(state, desktopIcons)
}
