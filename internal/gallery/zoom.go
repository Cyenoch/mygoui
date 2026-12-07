package gallery

import "github.com/egoist/mygo/ui"

var zoomLevels = [...]float32{0.5, 0.67, 0.75, 0.8, 0.9, 1, 1.1, 1.25, 1.5, 1.75, 2, 2.5, 3}

const zoomDefault = 5

func zoom(s *State) {
	c := ui.Current()
	zoomIn := func() {
		s.zoomStep.Set(min(s.zoomStep.Peek()+1, len(zoomLevels)-1-zoomDefault))
	}
	ui.Shortcut(ui.Cmd, ui.KeyEqual, zoomIn)
	ui.Shortcut(ui.Cmd|ui.Shift, ui.KeyEqual, zoomIn)
	ui.Shortcut(ui.Cmd, ui.KeyMinus, func() {
		s.zoomStep.Set(max(s.zoomStep.Peek()-1, -zoomDefault))
	})
	ui.Shortcut(ui.Cmd, ui.Key0, func() {
		s.zoomStep.Set(0)
	})
	ui.Effect(func() {
		c.SetZoom(zoomLevels[zoomDefault+s.zoomStep.Get()])
	})
}
