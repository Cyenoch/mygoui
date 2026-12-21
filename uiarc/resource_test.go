package uiarc_test

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	kit "github.com/Cyenoch/mygoui/uiarc"
	"github.com/egoist/mygo/ui"
)

func TestDebounceKeepsLatestAndCancelsOnUnmount(test *testing.T) {
	query := ui.NewSignal("initial")
	visible := ui.NewSignal(true)
	tester := ui.NewTesterWith(func() {
		ui.Show(visible, func() {
			settled := kit.Debounce(query, time.Second)
			ui.Text(settled.Get)
		})
	}, 300, 80, ui.TesterOptions{})
	checkRetained(test, tester)
	if !tester.HasExactText("initial") || tester.Timers() != 0 {
		test.Fatal("initial value should be immediate")
	}
	query.Set("first")
	tester.Frame()
	tester.Advance(600 * time.Millisecond)
	query.Set("last")
	tester.Frame()
	tester.Advance(600 * time.Millisecond)
	if !tester.HasExactText("initial") || tester.Timers() != 1 {
		test.Fatal("superseded value landed or left a timer behind")
	}
	tester.Advance(time.Second)
	if !tester.HasExactText("last") {
		test.Fatal("latest value not published")
	}
	query.Set("abandoned")
	tester.Frame()
	visible.Set(false)
	tester.Frame()
	if tester.Timers() != 0 {
		test.Fatal("unmounted search still owns a pending timer")
	}
}

func TestResourceDropsLateResultAndCancelsOnUnmount(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		key := ui.NewSignal("first")
		visible := ui.NewSignal(true)
		started := make(chan context.Context, 3)
		release := make(chan struct{})
		fetch := func(ctx context.Context, key string) (string, error) {
			started <- ctx
			switch key {
			case "first":
				<-release
			case "third":
				<-ctx.Done()
			}
			return key, nil
		}
		tester := ui.NewTesterWith(func() {
			ui.Show(visible, func() {
				kit.Resource(key.Get, fetch, kit.ResourceView[string]{
					Loading: func() { ui.Text("Loading") },
					Content: func(value *ui.Async[string]) { ui.Text(value) },
				})
			})
		}, 320, 160, ui.TesterOptions{})
		checkRetained(test, tester)
		first := <-started
		if !tester.HasExactText("Loading") {
			test.Fatal("missing initial fallback")
		}
		key.Set("second")
		tester.Frame()
		<-started
		synctest.Wait()
		tester.Frame()
		if first.Err() == nil {
			test.Error("new request did not cancel the previous fetch")
		}
		close(release)
		synctest.Wait()
		tester.Frame()
		if !tester.HasExactText("second") || tester.HasExactText("first") {
			test.Fatal("obsolete response replaced the current result")
		}
		key.Set("third")
		tester.Frame()
		third := <-started
		if !tester.HasExactText("second") {
			test.Fatal("refresh discarded ready content")
		}
		visible.Set(false)
		tester.Frame()
		if third.Err() == nil {
			test.Fatal("unmount did not cancel the pending request")
		}
	})
}

func TestResourceRetriesFailedRequest(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		attempts := make(chan error, 2)
		attempts <- errors.New("offline")
		attempts <- nil
		key := ui.NewSignal("ready")
		tester := ui.NewTesterWith(func() {
			kit.Resource(key.Get, func(ctx context.Context, key string) (string, error) {
				return key, <-attempts
			}, kit.ResourceView[string]{
				Loading: func() { ui.Text("Loading") },
				Failed:  func(err error, retry func()) { ui.Button(err.Error()).OnClick(retry) },
				Content: func(value *ui.Async[string]) { ui.Text(value) },
			})
		}, 320, 120, ui.TesterOptions{})
		checkRetained(test, tester)
		synctest.Wait()
		tester.Frame()
		if err := tester.Click("offline"); err != nil {
			test.Fatal(err)
		}
		synctest.Wait()
		tester.Frame()
		if !tester.HasExactText("ready") || tester.HasExactText("offline") {
			test.Fatal("retry did not recover the content")
		}
	})
}

func BenchmarkDebounceBurst(bench *testing.B) {
	query := ui.NewSignal(0)
	tester := ui.NewTesterWith(func() {
		kit.Debounce(query, time.Second)
	}, 100, 80, ui.TesterOptions{})
	bench.Cleanup(tester.Close)
	bench.ReportAllocs()
	for bench.Loop() {
		query.Set(query.Peek() + 1)
		tester.Frame()
	}
}
