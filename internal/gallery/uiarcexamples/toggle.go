package uiarcexamples

import (
	"github.com/Cyenoch/mygoicons/lucide"
	kit "github.com/Cyenoch/mygoui/uiarc"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Toggle() {
	pinned := ui.NewSignal(false)
	kit.Toggle(pinned, kit.Choice{Label: "Pin note", Override: kit.Override{
		Leading: func() { ui.Icon(lucide.Pin()).BaseStyle(s.Size(14)) },
	}}).Style(s.AlignSelf(s.Start))
}
