package headlessexamples

import (
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Toast() {
	ui.Button("Show stack").Style(s.AlignSelf(s.Center)).OnClick(func() {
		window := ui.Current()
		for _, message := range []ui.Toast{
			{ID: "draft-saved", Title: "Draft saved"},
			{ID: "sync-paused", Title: "Sync paused", Description: "Waiting for a connection."},
			{ID: "link-copied", Title: "Link copied"},
		} {
			window.CloseToast(message.ID)
			window.AddToast(message)
		}
	})
}

// StandaloneToast installs the window viewport once. Gallery already has one.
func StandaloneToast() {
	headless.ToastDeck(headless.ToastDeckOptions{Top: true, Peek: 10, Gap: 8}, func(view ui.Element) {
		view.Style(s.Top(16), s.Right(16), s.Width(300), s.MaxWidth(s.Percent(90)))
	}, func(t *headless.ToastDeckItem) {
		t.Root.Style(s.Background(s.Palette.Inverse), s.Radius(10))
		ui.Row().Style(s.Padding(10, 16), s.Align(s.Center)).Hidden(t.Tucked).Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
				ui.Text(t.Title).Style(s.TextColor(s.Palette.InverseText))
				if t.Description != "" {
					ui.Text(t.Description).Style(s.TextColor(s.Palette.InverseText))
				}
			})
			close := t.CloseButton().Label("Dismiss").Children(func() { ui.Text("Dismiss").Style(s.TextColor(s.Palette.InverseText)) })
			t.FocusTarget(close)
		})
	})
	Toast()
}
