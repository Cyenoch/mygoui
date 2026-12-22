package headlessexamples

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TaskCenter() {
	notices := headless.NewNotificationStore([]headless.Notification{
		{ID: "release", Group: "Builds", Title: "Release bundle ready", Tone: headless.NoticeSuccess},
	}, headless.NotificationStoreOptions{Limit: 50})

	tasks := headless.NewTaskStore(headless.TaskStoreOptions{
		Concurrency:   2,
		Notifications: notices,
	})

	chipStyle := s.Of(
		s.Padding(6, 10),
		s.Radius(8),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Background(s.Palette.Surface),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.Disabled(s.Opacity(0.45)),
	)
	primaryStyle := s.Of(
		s.Padding(6, 12),
		s.Radius(8),
		s.Background(s.Palette.Accent),
		s.TextColor(s.Palette.AccentText),
		s.Hover(s.Opacity(0.92)),
	)

	exportSeq := 0
	failSeq := 0
	alertSeq := 0

	ui.Column().Style(s.Width(s.Fill), s.MaxWidth(520), s.AlignSelf(s.Center), s.Gap(18)).Children(func() {
		ui.Row().Style(s.Wrap(true), s.Gap(8), s.Align(s.Center)).Children(func() {
			headless.Button("Start export").Style(primaryStyle).OnClick(func() {
				exportSeq++
				n := exportSeq
				tasks.Submit(headless.TaskSpec{
					ID:    fmt.Sprintf("export-%d", n),
					Group: "Exports",
					Title: fmt.Sprintf("Archive export #%d", n),
					Run: func(ctx context.Context, report headless.TaskReporter) error {
						steps := []struct {
							p   float64
							msg string
						}{
							{0.25, "Collecting files"},
							{0.55, "Compressing archive"},
							{0.85, "Writing checksum"},
							{1.0, "Saved 18.4 MB"},
						}
						for _, st := range steps {
							timer := time.NewTimer(250 * time.Millisecond)
							select {
							case <-ctx.Done():
								timer.Stop()
								return ctx.Err()
							case <-timer.C:
								report.Progress(st.p, st.msg)
							}
						}
						return nil
					},
				})
			}).Children(func() { ui.Text("Start export").Style(s.TextColor(s.Palette.AccentText)) })

			headless.Button("Test retry").Style(chipStyle).OnClick(func() {
				failSeq++
				n := failSeq
				var attempts atomic.Int32
				tasks.Submit(headless.TaskSpec{
					ID:    fmt.Sprintf("sync-%d", n),
					Group: "Sync",
					Title: fmt.Sprintf("Remote sync #%d", n),
					Run: func(ctx context.Context, report headless.TaskReporter) error {
						attempt := attempts.Add(1)
						report.Progress(0.35, "Connecting to remote")
						timer := time.NewTimer(200 * time.Millisecond)
						select {
						case <-ctx.Done():
							timer.Stop()
							return ctx.Err()
						case <-timer.C:
						}
						if attempt == 1 {
							return errors.New("connection timed out")
						}
						report.Progress(1.0, "Synchronized on retry")
						return nil
					},
				})
			}).Children(func() { ui.Text("Test retry") })

			headless.Button("Add alert").Style(chipStyle).OnClick(func() {
				alertSeq++
				notices.Add(headless.Notification{
					Group:       "Alerts",
					Title:       fmt.Sprintf("Quota notice #%d", alertSeq),
					Description: "Storage usage reached 85% of workspace limit.",
					Tone:        headless.NoticeWarning,
				})
			}).Children(func() { ui.Text("Add alert") })
		})

		tc := headless.TaskCenter(tasks, "Background tasks")
		tc.Root.Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			ui.Row().Style(s.Wrap(true), s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Text("Tasks").Style(s.FontWeight(600))
				ui.Spacer()
				tc.PauseButton("Pause", "Resume").Style(chipStyle).Children(func() {
					ui.Text(func() string {
						if tasks.Paused() {
							return "Resume"
						}
						return "Pause"
					})
				})
				headless.Show(func() bool { return tasks.FinishedCount() > 0 }, func() {
					tc.ClearFinishedButton("Clear finished").Style(chipStyle).Children(func() { ui.Text("Clear finished") })
				})
			})
			tc.Empty(func() { ui.Text("No tasks running").Style(s.TextColor(s.Palette.TextMuted)) })
			tc.List(func(item headless.TaskItemParts) {
				t := item.Task
				item.Root.Style(s.Width(s.Fill), s.Gap(6), s.Padding(10), s.Radius(8),
					s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Children(func() {
					ui.Row().Style(s.Wrap(true), s.Justify(s.SpaceBetween), s.Align(s.Center), s.Gap(6)).Children(func() {
						ui.Text(t.Title).Style(s.FontWeight(500))
						ui.Text(func() string {
							return fmt.Sprintf("%s · attempt %d", t.Status().String(), t.Attempt())
						}).Style(s.TextColor(s.Palette.TextMuted))
					})
					bar := item.ProgressBar(t.Title)
					bar.Root.Style(s.Width(s.Fill)).Children(func() {
						bar.Track().Style(s.Width(s.Fill), s.Height(6), s.Radius(3), s.Background(s.Palette.SurfacePressed)).Children(func() {
							bar.Indicator().Style(s.Height(6), s.Radius(3), s.Background(func() s.Color {
								switch t.Status() {
								case headless.TaskFailed:
									return s.Palette.Danger
								case headless.TaskSucceeded:
									return s.Palette.Success
								default:
									return s.Palette.Accent
								}
							}))
						})
					})
					ui.Row().Style(s.Wrap(true), s.Justify(s.SpaceBetween), s.Align(s.Center), s.Gap(6)).Children(func() {
						ui.Text(func() string {
							if msg := t.ErrText(); msg != "" {
								return msg
							}
							return t.Message()
						}).Style(s.TextColor(func() s.Color {
							if t.Is(headless.TaskFailed) {
								return s.Palette.Danger
							}
							return s.Palette.TextMuted
						}))
						ui.Row().Style(s.Gap(6)).Children(func() {
							ui.Show(t.CanCancel, func() {
								item.CancelButton("Cancel").Style(chipStyle).Children(func() { ui.Text("Cancel") })
							})
							ui.Show(t.CanRetry, func() {
								item.RetryButton("Retry").Style(chipStyle).Children(func() { ui.Text("Retry") })
							})
							item.RemoveButton("Remove").Style(chipStyle).Children(func() { ui.Text("Remove") })
						})
					})
				})
			})
		})

		nc := headless.NotificationCenter(notices, "Notifications")
		nc.Root.Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
			ui.Row().Style(s.Wrap(true), s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Text("Notifications").Style(s.FontWeight(s.Semibold))
				nc.UnreadStatus(nil).Style(s.TextColor(s.Palette.TextMuted))
				ui.Spacer()
				filters := nc.FilterGroup("Show notifications")
				filters.Root.Style(s.Gap(4)).Children(func() {
					for i, name := range []string{"All", "Unread"} {
						filters.Item(headless.NotificationFilter(i), name).Style(chipStyle, s.Checked(s.Background(s.Palette.SurfacePressed))).Children(func() { ui.Text(name) })
					}
				})
			})
			nc.Empty(func() { ui.Text("All caught up").Style(s.TextColor(s.Palette.TextMuted)) })
			nc.Groups(func(group headless.NotificationGroupParts) {
				group.Root.Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
					ui.Text(group.Group.Key).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
					group.Items(func(item headless.NotificationItemParts) {
						e := item.Entry
						item.Root.Style(s.Width(s.Fill), s.Gap(6), s.Padding(10), s.Radius(10), s.Background(s.Palette.SurfaceHover), headless.DisclosureMotion().Attr()).Children(func() {
							ui.Text(e.Title).Style(s.FontWeight(func() s.Weight {
								if e.Read() {
									return s.Weight(400)
								}
								return s.Weight(600)
							}))
							headless.Show(func() bool { return e.Description() != "" }, func() { ui.Text(e.Description).Style(s.TextColor(s.Palette.TextMuted)) })
							ui.Row().Style(s.Wrap(true), s.Gap(6)).Children(func() {
								headless.Show(func() bool { return e.Action() != "" }, func() { item.ActionButton("").Style(chipStyle).Children(func() { ui.Text(e.Action) }) })
								item.ToggleReadButton("Mark read", "Mark unread").Style(chipStyle).Children(func() {
									ui.Text(func() string {
										if e.Read() {
											return "Mark unread"
										}
										return "Mark read"
									})
								})
								item.DismissButton("Dismiss").Style(chipStyle).Children(func() { ui.Text("Dismiss") })
							})
						})
					})
				})
			})
		})
	})
}
