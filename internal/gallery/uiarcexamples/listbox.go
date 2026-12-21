package uiarcexamples

import (
	"github.com/Cyenoch/mygostack/selection"
	kit "github.com/Cyenoch/mygoui/uiarc"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Listbox() {
	formats := []string{"PNG", "JPEG", "WebP", "SVG"}
	selectionModel := selection.New[string](selection.Options{Mode: selection.Single, DisallowEmpty: true})
	ui.OnCleanup(ui.Current().After(0, func() {
		selectionModel.Sync(formats)
	}))
	kit.Listbox(selectionModel, formats, "Export format").Style(s.Width(s.Fill), s.MaxWidth(300))
}
