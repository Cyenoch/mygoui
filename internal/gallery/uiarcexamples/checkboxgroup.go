package uiarcexamples

import (
	"github.com/Cyenoch/mygostack/selection"
	kit "github.com/Cyenoch/mygoui/uiarc"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func CheckboxGroup() {
	files := selection.New[string]()
	ui.OnCleanup(ui.Current().After(0, func() {
		files.Sync([]string{"photos", "videos", "documents"})
		files.Select("photos")
	}))
	kit.CheckboxGroup(files, "Offline access", "All folders", []kit.CheckboxOption[string]{
		{Key: "photos", Label: "Photos"},
		{Key: "videos", Label: "Videos"},
		{Key: "documents", Label: "Documents"},
	}, s.AlignSelf(s.Start))
}
