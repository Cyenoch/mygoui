package mygoui_test

import (
	"errors"
	"slices"
	"testing"
	"testing/synctest"

	kit "github.com/Cyenoch/mygoui"
	"github.com/egoist/mygo"
	style "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestFileDropzonePaths(test *testing.T) {
	disabled := ui.NewSignal(false)
	var received []string
	tester := ui.NewTesterWith(func() {
		kit.FileDropzone("Import", func(paths []string, err error) {
			if err != nil {
				test.Fatal(err)
			}
			received = paths
		}, kit.FileDropOptions{Override: kit.Override{
			Style:   []style.Attr{style.Height(112)},
			Content: kit.Slot{Render: func() ui.Element { return ui.Text("Drop here") }},
		}}).Disabled(disabled)
	}, 420, 240, ui.TesterOptions{})
	checkRetained(test, tester)
	zone, found := tester.Find("Import")
	if !found || zone.H != 112 || !tester.HasExactText("Drop here") {
		test.Fatalf("custom drop target lost label, style or content: %v", zone)
	}
	point := zone.Center()
	paths := []string{"/tmp/a", "/tmp/b"}
	if !tester.DragFiles(point) || !tester.DropFiles(point, paths...) || !slices.Equal(received, paths) {
		test.Fatalf("drop lost paths: %v", received)
	}
	disabled.Set(true)
	tester.Frame()
	if tester.DropFiles(point, "/tmp/c") || !slices.Equal(received, paths) {
		test.Fatal("disabled target accepted a file")
	}
}

func TestFilePickerLifecycle(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		visible := ui.NewSignal(true)
		failure := errors.New("access denied")
		calls, delivered := 0, 0
		var lastErr error
		var lastPaths []string
		release := make(chan struct{})
		pick := func(options mygo.OpenDialogOptions) ([]string, error) {
			if !options.Multiple {
				return nil, errors.New("missing multiple selection")
			}
			calls++
			switch calls {
			case 1:
				return nil, nil
			case 2:
				return nil, failure
			case 3:
				return []string{"a", "b"}, nil
			default:
				<-release
				return []string{"late"}, nil
			}
		}
		tester := ui.NewTesterWith(func() {
			ui.Show(visible, func() {
				kit.FileDropzone("Browse", func(paths []string, err error) {
					delivered++
					lastPaths, lastErr = paths, err
				}, kit.FileDropOptions{Dialog: mygo.OpenDialogOptions{Multiple: true}, Pick: pick})
			})
		}, 420, 240, ui.TesterOptions{})
		checkRetained(test, tester)
		if err := tester.Focus("Browse"); err != nil {
			test.Fatal(err)
		}
		tester.Key(0, ui.KeyEnter)
		settleForm(tester)
		if calls != 1 || delivered != 0 {
			test.Fatal("picker cancellation must not deliver files")
		}
		tester.Click("Browse")
		settleForm(tester)
		if delivered != 1 || lastErr != failure {
			test.Fatal("picker error did not reach the caller")
		}
		tester.Click("Browse")
		settleForm(tester)
		if delivered != 2 || lastErr != nil || !slices.Equal(lastPaths, []string{"a", "b"}) {
			test.Fatal("picker did not recover from error")
		}
		tester.Click("Browse")
		tester.Click("Browse")
		visible.Set(false)
		tester.Frame()
		close(release)
		settleForm(tester)
		if calls != 4 || delivered != 2 {
			test.Fatalf("duplicate picker or stale result: calls=%d delivered=%d", calls, delivered)
		}
	})
}
