package headlessexamples

import (
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func LongPress() {
	pinned := ui.NewSignal(false)
	read := ui.NewSignal(false)
	status := func() string {
		value := "Unread"
		if read.Get() {
			value = "Read"
		}
		if pinned.Get() {
			value += " · Pinned"
		}
		return value
	}
	headless.LongPress("Toggle read status", func() { read.Set(!read.Peek()) }, func() { pinned.Set(!pinned.Peek()) }).
		Value(status).Description("Hold or press Shift+F10 to toggle the pin.").
		Style(s.Width(s.Fill), s.MaxWidth(280), s.Justify(s.SpaceBetween), s.Padding(12, 16), s.Radius(10), s.Gap(10), s.Background(s.Palette.Surface),
			s.Hover(s.Background(s.Palette.SurfaceHover)), s.Focused(s.Background(s.Palette.Selection)),
			s.Pressed(s.Background(s.Palette.SurfacePressed))).Children(func() {
		ui.Text("Travel plans").Style(s.FontWeight(s.Semibold))
		ui.Text(status).Style(s.TextColor(s.Palette.TextMuted))
	})
}
