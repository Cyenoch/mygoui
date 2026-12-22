package headlessexamples

import (
	"fmt"
	"time"

	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func PullToRefresh() {
	busy := ui.NewSignal(false)
	count := ui.NewSignal(4)
	window := ui.Current()
	var cancel func()
	ui.OnCleanup(func() {
		if cancel != nil {
			cancel()
		}
	})
	ui.Column().Style(s.Width(s.Fill), s.MaxWidth(320), s.Gap(8)).Children(func() {
		view := ui.ScrollView().Label("Inbox").Style(s.Height(124), s.Radius(10), s.Background(s.Palette.Surface),
			s.Focused(s.Background(s.Palette.SurfaceHover)))
		request := headless.PullToRefresh(view, busy, func() {
			cancel = window.After(700*time.Millisecond, func() {
				count.Set(count.Peek() + 1)
				busy.Set(false)
			})
		})
		view.Children(func() {
			for i, subject := range []string{"Weekly digest", "Project notes", "Travel plans", "Lunch on Friday"} {
				ui.Text(func() string {
					if i == 0 {
						return fmt.Sprintf("%s #%d", subject, count.Get())
					}
					return subject
				}).Style(s.Padding(12, 14), s.NoShrink(true))
			}
		})
		ui.Button("Refresh inbox").Busy(busy).Disabled(busy).OnClick(request).Style(s.AlignSelf(s.End))
	})
}
