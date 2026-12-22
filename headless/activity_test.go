package headless

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestNotificationStoreHistoryGroupingAndReadClear(t *testing.T) {
	now := time.Unix(1_000_000, 0)
	var store *NotificationStore
	var win *ui.Context

	tt := ui.NewTester(func() {
		win = ui.Current()
		store = NewNotificationStore([]Notification{
			{ID: "a", Group: "Builds", Title: "Build #1", Tone: NoticeSuccess},
			{ID: "b", Group: "Sync", Title: "Sync #1", Tone: NoticeInfo, Read: true},
			{ID: "c", Group: "Builds", Title: "Build #2", Tone: NoticeWarning},
		}, NotificationStoreOptions{
			Limit: 3,
			Clock: func() time.Time { return now },
		})

		nc := NotificationCenter(store, "Inbox")
		nc.Root.Children(func() {
			nc.UnreadStatus(nil)
			filters := nc.FilterGroup("Filter")
			filters.Root.Children(func() {
				filters.Item(NotificationsAll, "All").Children(func() { ui.Text("All") })
				filters.Item(NotificationsUnread, "Unread").Children(func() { ui.Text("Unread") })
			})
			nc.MarkAllReadButton("Mark all read").Children(func() { ui.Text("Mark all read") })
			nc.ClearReadButton("Clear read").Children(func() { ui.Text("Clear read") })
			nc.Groups(func(g NotificationGroupParts) {
				g.Root.Children(func() {
					ui.Text(func() string { return fmt.Sprintf("%s:%d", g.Group.Key, g.Group.Unread()) })
					g.MarkReadButton("Read " + g.Group.Key).Children(func() { ui.Text("Read " + g.Group.Key) })
					g.ClearButton("Clear " + g.Group.Key).Children(func() { ui.Text("Clear " + g.Group.Key) })
					g.Items(func(item NotificationItemParts) {
						item.Root.Children(func() {
							ui.Text(item.Entry.Title)
							item.ToggleReadButton("Read "+item.Entry.ID, "Unread "+item.Entry.ID).Children(func() {
								ui.Text(item.Entry.ID)
							})
							item.DismissButton("Dismiss " + item.Entry.ID).Children(func() { ui.Text("x") })
						})
					})
				})
			})
			nc.Empty(func() { ui.Text("Empty inbox") })
		})
	}, 600, 600)
	defer func() {
		tt.Close()
		if len(tt.Untracked()) != 0 || len(tt.StaticEffects()) != 0 {
			t.Fatalf("untracked=%v static=%v", tt.Untracked(), tt.StaticEffects())
		}
	}()
	tt.Frame()

	if store.TotalCount() != 3 || store.UnreadCount() != 2 || store.ReadCount() != 1 {
		t.Fatalf("counts total=%d unread=%d read=%d", store.TotalCount(), store.UnreadCount(), store.ReadCount())
	}
	if _, ok := tt.AccessByRole(ui.RoleRegion, "Inbox"); !ok {
		t.Fatal("missing Inbox region")
	}
	if groups := store.Groups(); len(groups) != 2 || groups[0].Key != "Builds" || groups[0].Unread() != 2 {
		t.Fatalf("unexpected groups: %+v", groups)
	}

	// Adding a 4th item evicts the oldest ("c") because Limit is 3, and puts the new entry first.
	now = now.Add(time.Minute)
	id := store.NotifyToast(win, Notification{ID: "d", Group: "Alerts", Title: "Disk almost full", Tone: NoticeError})
	tt.Frame()
	if id != "d" {
		t.Fatalf("got id %q, want d", id)
	}
	snap := store.Snapshot()
	if len(snap) != 3 || snap[0].ID != "d" || snap[2].ID != "b" {
		t.Fatalf("unexpected history after eviction: %+v", snap)
	}
	if _, ok := tt.AccessByRole(ui.RoleStatus, "Disk almost full"); !ok {

		t.Fatalf("expected bridged toast for Disk almost full")
	}

	// Updating an existing ID replaces it in place and moves it to the front.
	store.Add(Notification{ID: "a", Group: "Builds", Title: "Build #1 updated", Read: false})
	tt.Frame()
	if snap := store.Snapshot(); snap[0].ID != "a" || snap[0].Title != "Build #1 updated" {
		t.Fatalf("expected updated item a at front: %+v", snap)
	}

	// Filter to unread hides read item "b".
	store.SetFilter(NotificationsUnread)
	tt.Frame()
	if got := store.Filtered(); len(got) != 2 {
		t.Fatalf("expected 2 unread items, got %d", len(got))
	}
	if tt.HasExactText("Sync #1") {
		t.Fatal("read item should be hidden under Unread filter")
	}

	// Mark single item read updates count and removes it from Unread view without losing others.
	if err := tt.Click("Read d"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if store.UnreadCount() != 1 || len(store.Filtered()) != 1 {
		t.Fatalf("after marking d read: unread=%d filtered=%d", store.UnreadCount(), len(store.Filtered()))
	}

	// Clear read removes "b" and "d", leaving only "a".
	if err := tt.Click("Clear read"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if store.TotalCount() != 1 || store.Snapshot()[0].ID != "a" {
		t.Fatalf("unexpected snapshot after ClearRead: %+v", store.Snapshot())
	}

	// Mark group read clears the remaining unread item in Builds, triggering Empty under Unread filter.
	if err := tt.Click("Read Builds"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if store.UnreadCount() != 0 || !tt.HasExactText("Empty inbox") {
		t.Fatalf("expected empty unread inbox, unread=%d", store.UnreadCount())
	}

	// Clear group removes "a" completely.
	store.SetFilter(NotificationsAll)
	tt.Frame()
	if removed := store.ClearGroup("Builds"); removed != 1 || store.TotalCount() != 0 {
		t.Fatalf("ClearGroup removed=%d total=%d", removed, store.TotalCount())
	}
}

func waitUntil(t *testing.T, tt *ui.Tester, desc string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		tt.Frame()
		if cond() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", desc)
}

func TestTaskStoreConcurrencyProgressCancelAndRetry(t *testing.T) {
	var notices *NotificationStore
	var tasks *TaskStore
	tt := ui.NewTester(func() {
		notices = NewNotificationStore(nil)
		tasks = NewTaskStore(TaskStoreOptions{
			Concurrency:   1,
			Notifications: notices,
		})
		tc := TaskCenter(tasks, "Job center")
		tc.Root.Children(func() {
			tc.PauseButton("Pause", "Resume").Children(func() { ui.Text("Pause toggle") })
			tc.RetryFailedButton("Retry failed").Children(func() { ui.Text("Retry failed") })
			tc.CancelAllButton("Cancel all").Children(func() { ui.Text("Cancel all") })
			tc.ClearFinishedButton("Clear finished").Children(func() { ui.Text("Clear finished") })
			tc.List(func(item TaskItemParts) {
				item.Root.Children(func() {
					ui.Text(item.Task.Title)
					item.ProgressBar(item.Task.Title)
					item.CancelButton("Cancel " + item.Task.ID).Children(func() { ui.Text("Cancel") })
					item.RetryButton("Retry " + item.Task.ID).Children(func() { ui.Text("Retry") })
				})
			})
		})
	}, 600, 600)
	defer func() {
		tt.Close()
		if len(tt.Untracked()) != 0 || len(tt.StaticEffects()) != 0 {
			t.Fatalf("untracked=%v static=%v", tt.Untracked(), tt.StaticEffects())
		}
	}()
	tt.Frame()

	firstStarted := make(chan struct{})
	firstRelease := make(chan struct{})
	var firstAttempts atomic.Int32

	t1 := tasks.Submit(TaskSpec{
		ID:    "t1",
		Group: "Sync",
		Title: "Sync workspace",
		Run: func(ctx context.Context, report TaskReporter) error {
			n := firstAttempts.Add(1)
			report.Progress(0.4, "Uploading")
			if n == 1 {
				close(firstStarted)
				select {
				case <-ctx.Done():
					return ctx.Err()
				case <-firstRelease:
					return errors.New("boom")
				}
			}
			report.Progress(1.0, "Done")
			return nil
		},
	})

	secondStarted := make(chan struct{})
	t2 := tasks.Submit(TaskSpec{
		ID:            "t2",
		Group:         "Index",
		Title:         "Rebuild index",
		Indeterminate: true,
		Run: func(ctx context.Context, report TaskReporter) error {
			close(secondStarted)
			<-ctx.Done()
			return ctx.Err()
		},
	})

	select {
	case <-firstStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("first task never started")
	}
	waitUntil(t, tt, "t1 running with progress 0.4 and t2 queued", func() bool {
		return t1.Status() == TaskRunning && math.Abs(t1.Progress()-0.4) < 0.01 && t2.Status() == TaskQueued
	})
	if tasks.RunningCount() != 1 || tasks.QueuedCount() != 1 {
		t.Fatalf("expected concurrency=1: running=%d queued=%d", tasks.RunningCount(), tasks.QueuedCount())
	}

	// Cancel queued t2 before it ever starts.
	if !tasks.Cancel("t2") {
		t.Fatal("expected Cancel(t2) to succeed")
	}
	tt.Frame()
	if t2.Status() != TaskCanceled {
		t.Fatalf("expected t2 canceled, got %v", t2.Status())
	}
	select {
	case <-secondStarted:
		t.Fatal("canceled queued task should never execute")
	default:
	}

	// Release t1 so attempt 1 fails and emits a failure notification with Retry action.
	close(firstRelease)
	waitUntil(t, tt, "t1 failed and notification recorded", func() bool {
		return t1.Status() == TaskFailed && notices.UnreadCount() >= 1
	})
	if t1.ErrText() != "boom" || !t1.CanRetry() {
		t.Fatalf("unexpected failed state: err=%q canRetry=%v", t1.ErrText(), t1.CanRetry())
	}

	// Retry t1 via its notification's action callback.
	var failedNotice Notification
	for _, n := range notices.Snapshot() {
		if n.TaskID == "t1" {
			failedNotice = n
			break
		}
	}
	if failedNotice.Action != "Retry" || failedNotice.OnAction == nil {
		t.Fatalf("expected retry action on failure notification, got %+v", failedNotice)
	}
	failedNotice.OnAction()
	waitUntil(t, tt, "t1 succeeded on attempt 2", func() bool {
		return t1.Status() == TaskSucceeded && t1.Attempt() == 2 && math.Abs(t1.Progress()-1.0) < 0.01
	})

	// ClearFinished removes both settled tasks.
	if removed := tasks.ClearFinished(); removed != 2 || len(tasks.Tasks()) != 0 {
		t.Fatalf("ClearFinished removed=%d remaining=%d", removed, len(tasks.Tasks()))
	}
}

func TestTaskStoreIgnoresStaleCompletionAfterCancel(t *testing.T) {
	var tasks *TaskStore
	tt := ui.NewTester(func() {
		tasks = NewTaskStore(TaskStoreOptions{Concurrency: 1})
	}, 320, 240)
	defer func() {
		tt.Close()
		if len(tt.Untracked()) != 0 || len(tt.StaticEffects()) != 0 {
			t.Fatalf("untracked=%v static=%v", tt.Untracked(), tt.StaticEffects())
		}
	}()
	tt.Frame()

	started := make(chan struct{})
	release := make(chan struct{})
	done := make(chan struct{})

	task := tasks.Submit(TaskSpec{
		ID:    "stale",
		Title: "Slow job",
		Run: func(ctx context.Context, report TaskReporter) error {
			close(started)
			<-release
			// Intentionally ignore ctx and report stale progress + nil error.
			report.Progress(0.99, "Stale update")
			close(done)
			return nil
		},
	})

	<-started
	waitUntil(t, tt, "task running", func() bool { return task.Status() == TaskRunning })

	if !tasks.Cancel("stale") {
		t.Fatal("Cancel failed")
	}
	close(release)
	<-done
	waitUntil(t, tt, "worker exit", func() bool { return tasks.QueueStatus().Running == 0 })
	if task.Status() != TaskCanceled {
		t.Fatalf("stale completion overwrote canceled state: %v", task.Status())
	}
	if task.Message() == "Stale update" || task.Progress() >= 0.9 {
		t.Fatalf("stale progress leaked: msg=%q progress=%v", task.Message(), task.Progress())
	}
}

func TestTaskStorePauseAndResume(t *testing.T) {
	var tasks *TaskStore
	tt := ui.NewTester(func() {
		tasks = NewTaskStore(TaskStoreOptions{Concurrency: 2})
	}, 320, 240)
	defer tt.Close()
	tt.Frame()

	tasks.Pause()
	if !tasks.Paused() {
		t.Fatal("expected paused")
	}

	started := make(chan struct{}, 1)
	job := tasks.Submit(TaskSpec{
		ID:    "paused-job",
		Title: "Queued while paused",
		Run: func(ctx context.Context, report TaskReporter) error {
			started <- struct{}{}
			return nil
		},
	})
	tt.Frame()
	if job.Status() != TaskQueued {
		t.Fatalf("expected queued while paused, got %v", job.Status())
	}
	select {
	case <-started:
		t.Fatal("task ran while queue was paused")
	default:
	}

	tasks.Resume()
	waitUntil(t, tt, "paused job succeeded after resume", func() bool {
		return job.Status() == TaskSucceeded
	})
}

func TestTaskStoreRetryBeforePostedUpdatesAndShutdown(t *testing.T) {
	var tasks *TaskStore
	tt := ui.NewTester(func() { tasks = NewTaskStore(TaskStoreOptions{Concurrency: 2}) }, 320, 240)
	defer tt.Close()
	tt.Frame()

	var attempts atomic.Int32
	posted := make(chan struct{})
	release := make(chan struct{})
	releaseWorker := sync.OnceFunc(func() { close(release) })
	defer releaseWorker()
	canceled := make(chan struct{})
	job := tasks.Submit(TaskSpec{ID: "job", Run: func(ctx context.Context, r TaskReporter) error {
		if attempts.Add(1) == 1 {
			r.Progress(.9, "old")
			r.Message("obsolete")
			close(posted)
			<-release
			r.Progress(.99, "late")
			return errors.New("old failure")
		}
		<-ctx.Done()
		close(canceled)
		return ctx.Err()
	}})
	select {
	case <-posted:
	case <-time.After(2 * time.Second):
		t.Fatal("missing progress")
	}
	if !tasks.Cancel(job.ID) || !tasks.Retry(job.ID) {
		t.Fatal("retry after cancellation failed")
	}
	waitUntil(t, tt, "second attempt running", func() bool { return job.Status() == TaskRunning && attempts.Load() == 2 })
	if job.Progress() != 0 || job.Message() == "old" || job.Message() == "obsolete" || job.Err() != nil {
		t.Fatalf("stale attempt: %v %q %v", job.Progress(), job.Message(), job.Err())
	}
	releaseWorker()
	waitUntil(t, tt, "old worker exit", func() bool { return tasks.QueueStatus().Running == 1 })
	if job.Status() != TaskRunning || job.Progress() != 0 || job.Err() != nil {
		t.Fatal("old worker changed the new attempt")
	}
	tasks.Pause()
	var ran atomic.Bool
	pending := tasks.Submit(TaskSpec{Run: func(context.Context, TaskReporter) error { ran.Store(true); return nil }})
	tasks.Close()
	tasks.Close()
	select {
	case <-canceled:
	case <-time.After(2 * time.Second):
		t.Fatal("running worker was not canceled")
	}
	waitUntil(t, tt, "queue shutdown", func() bool { return tasks.QueueStatus().Running == 0 })
	if tasks.ActiveCount() != 0 || tasks.FinishedCount() != 2 || tasks.Paused() || tasks.QueueStatus().Pending != 0 || ran.Load() {
		t.Fatalf("unexpected shutdown state: %+v", tasks.QueueStatus())
	}
	for _, job := range []*Task{job, pending} {
		if job.Status() != TaskCanceled || job.CanRetry() || !errors.Is(job.Err(), context.Canceled) || tasks.Retry(job.ID) {
			t.Fatalf("closed task %s: %s %v", job.ID, job.Status(), job.Err())
		}
	}
}

func TestNotificationStoreTaskIdentityAndRetry(t *testing.T) {
	var notices *NotificationStore
	var tasks *TaskStore
	tt := ui.NewTester(func() {
		notices = NewNotificationStore([]Notification{{Title: "auto"}, {ID: "notice-1", Title: "manual"}, {ID: "task-x", Title: "unrelated"}})
		tasks = NewTaskStore(TaskStoreOptions{Notifications: notices})
	}, 320, 240)
	defer tt.Close()
	tt.Frame()
	notices.Add(Notification{ID: "notice-3"})
	if id := notices.Add(Notification{}); id == "notice-3" || notices.TotalCount() != 5 {
		t.Fatalf("notification collision: %+v", notices.Snapshot())
	}

	failure := errors.New("failed")
	spec := TaskSpec{ID: "x", Run: func(context.Context, TaskReporter) error { return failure }}
	first := tasks.Submit(spec)
	waitUntil(t, tt, "first failure", func() bool { return first.Status() == TaskFailed })
	old := notices.Snapshot()[0]
	if old.ID == "task-x" || old.OnAction == nil || first.Err() != failure || notices.TotalCount() != 6 {
		t.Fatalf("failure notification: %+v", old)
	}
	old.OnAction()
	waitUntil(t, tt, "second failure", func() bool { return first.Status() == TaskFailed && first.Attempt() == 2 })
	old.OnAction()
	if first.Attempt() != 2 || notices.TotalCount() != 6 {
		t.Fatal("stale retry or duplicate entry")
	}
	retry := notices.Snapshot()[0].OnAction
	tasks.Remove(first.ID)
	if n := notices.Snapshot()[0]; n.Action != "" || n.OnAction != nil {
		t.Fatal("removed task still offers retry")
	}
	replacement := tasks.Submit(spec)
	waitUntil(t, tt, "replacement failure", func() bool { return replacement.Status() == TaskFailed })
	retry()
	if replacement.Attempt() != 1 || notices.TotalCount() != 7 {
		t.Fatal("reused ID inherited previous task action or history")
	}
	tasks.ClearFinished()
	if n := notices.Snapshot()[0]; n.Action != "" || n.OnAction != nil {
		t.Fatal("cleared task still offers retry")
	}
}

func TestCancelAllLeavesReplacementAttemptsQueued(t *testing.T) {
	var tasks *TaskStore
	tt := ui.NewTester(func() { tasks = NewTaskStore() }, 320, 240)
	defer tt.Close()
	tasks.Pause()
	tasks.Submit(TaskSpec{ID: "replace"})
	retried := tasks.Submit(TaskSpec{ID: "retry"})
	var replacement *Task
	tasks.Submit(TaskSpec{ID: "first", OnStatus: func(_ *Task, status TaskStatus, _ error) {
		if status == TaskCanceled {
			tasks.Remove("replace")
			replacement = tasks.Submit(TaskSpec{ID: "replace"})
			tasks.Cancel("retry")
			tasks.Retry("retry")
		}
	}})
	if count := tasks.CancelAll(); count != 1 || replacement.Status() != TaskQueued || retried.Status() != TaskQueued {
		t.Fatalf("canceled %d, replacement %v, retry %v", count, replacement.Status(), retried.Status())
	}
}

func TestRetryFailedSkipsReusedID(t *testing.T) {
	var tasks *TaskStore
	tt := ui.NewTester(func() { tasks = NewTaskStore() }, 320, 240)
	defer tt.Close()
	fail := func(context.Context, TaskReporter) error { return errors.New("offline") }
	tasks.Submit(TaskSpec{ID: "old", Run: fail})
	var replacement *Task
	tasks.Submit(TaskSpec{ID: "first", Run: fail, OnStatus: func(job *Task, status TaskStatus, _ error) {
		if status == TaskQueued && job.Attempt() == 2 {
			tasks.Remove("old")
			replacement = tasks.Submit(TaskSpec{ID: "old"})
			tasks.Cancel("old")
		}
	}})
	waitUntil(t, tt, "both failures", func() bool { return tasks.FailedCount() == 2 })
	tasks.Pause()
	if count := tasks.RetryFailed(); count != 1 || replacement.Status() != TaskCanceled {
		t.Fatalf("retried %d, replacement %v", count, replacement.Status())
	}
}

func TestTaskStoreReentrantRetryAndWorkerCancellation(t *testing.T) {
	var tasks *TaskStore
	tt := ui.NewTester(func() { tasks = NewTaskStore() }, 320, 240)
	defer tt.Close()
	tt.Frame()
	tasks.Pause()
	wrapped := fmt.Errorf("worker: %w", context.Canceled)
	job := tasks.Submit(TaskSpec{ID: "task-1", OnStatus: func(job *Task, status TaskStatus, err error) {
		if status == TaskQueued && job.Attempt() == 1 {
			tasks.Cancel(job.ID)
			tasks.Retry(job.ID)
		}
	}, Run: func(context.Context, TaskReporter) error { return wrapped }})
	if tasks.QueueStatus().Pending != 1 || job.Attempt() != 2 {
		t.Fatalf("duplicate enqueue: %+v", tasks.QueueStatus())
	}
	if tasks.Submit(TaskSpec{}).ID == job.ID {
		t.Fatal("generated task ID collision")
	}
	tasks.Resume()
	waitUntil(t, tt, "worker cancellation", func() bool { return job.Status().Terminal() })
	if job.Status() != TaskCanceled || job.Err() != wrapped || job.ErrText() != "" || tasks.FailedCount() != 0 {
		t.Fatalf("unexpected cancellation: %s %v", job.Status(), job.Err())
	}
}

func TestTaskProgressCustomRange(t *testing.T) {
	value := ui.NewSignal(math.NaN())
	var bar ProgressParts
	tt := ui.NewTester(func() {
		bar = taskProgress(value, "Export", []ProgressOptions{{Min: 10, Max: 110}})
	}, 320, 80)
	defer tt.Close()
	if bar.Status() != ProgressIndeterminate {
		t.Fatal("lost indeterminate progress")
	}
	for _, fraction := range []float64{0, .25, 1} {
		value.Set(fraction)
		tt.Frame()
		if bar.Fraction() != float32(fraction) {
			t.Fatalf("progress = %v, want %v", bar.Fraction(), fraction)
		}
	}
}
