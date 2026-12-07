package overlay

import "github.com/egoist/mygo/ui"

func giveFocusBack(target *ui.Element) {
	if target != nil && target.Valid() {
		target.Focus()
	}
}
