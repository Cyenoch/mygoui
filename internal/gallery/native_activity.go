package gallery

import examples "github.com/Cyenoch/mygoui/internal/gallery/headlessexamples"

func activityPages() []*docPage {
	return []*docPage{
		headlessPage("TaskCenter", "Task Center", examples.TaskCenter,
			"Queue exports, cancel work, retry failures and review grouped notifications.",
			[]apiRow{
				{"store", "*TaskStore / *NotificationStore", "—", "Manage queued/running jobs and grouped notification history."},
				{"label", "string", "Tasks / Notifications", "Provides the accessible region name."},
				{"opts", "TaskStoreOptions / NotificationStoreOptions", "optional", "Configure concurrency, history limit, grouping, clock, and notification bridging."},
			},
			"Expose task progress with headless.Progress and announce unread totals with a polite status region.",
			keyRow{"Tab / Shift+Tab", "Move between task and notification actions."},
			keyRow{"Arrow keys", "Switch notification filter options in the toggle group."},
		),
	}
}
