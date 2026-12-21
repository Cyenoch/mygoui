package headlessexamples

import (
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Toast() {
	ui.Button("Save draft").OnClick(func() {
		ui.Current().AddToast(ui.Toast{ID: "draft-saved", Title: "Draft saved"})
	})
}

// StandaloneToast installs the window viewport once. Gallery already has one.
func StandaloneToast() {
	headless.ToastViewport(func(view ui.Element) {
		view.Style(s.AlignSelf(s.Center), s.Margin(16, 0, 0, 0), s.Gap(8))
	}, func(t headless.ToastParts) {
		t.Root.Style(s.Background(s.Palette.Inverse), s.Radius(10), s.Padding(10, 16))
		ui.Text(t.Title).Style(s.TextColor(s.Palette.InverseText))
	})
	Toast()
}
