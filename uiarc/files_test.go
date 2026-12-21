package uiarc_test

import (
	"errors"
	"path/filepath"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	kit "github.com/Cyenoch/mygoui/uiarc"
	"github.com/egoist/mygo"
	style "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
)

func TestFileDropzoneDragOverridesRestBorder(test *testing.T) {
	theme := kit.Palette(false, kit.Blue).Theme()
	rest := style.Hex("#aa2266")
	tester := ui.NewTesterWith(func() {
		kit.ThemeScope(theme, func() {
			kit.FileDropzone("Import", func([]string, error) {}, kit.FileDropOptions{Override: kit.Override{
				Style: []style.Attr{style.Width(240), style.BorderWidth(4), style.BorderStyle(style.Dashed), style.BorderColor(rest)},
			}})
		})
	}, 320, 160, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)
	zone, found := tester.Find("Import")
	if !found {
		test.Fatal("missing drop target")
	}
	checkBorder := func(want style.Color, solid bool) {
		test.Helper()
		tester.Advance(time.Second)
		frame := tester.Image()
		matches := 0
		for offset := range 80 {
			pixel := frame.RGBAAt(int(zone.Center().X)-40+offset, int(zone.Y)+2)
			if pixel.R == want.R && pixel.G == want.G && pixel.B == want.B {
				matches++
			}
		}
		if matches == 0 || (matches == 80) != solid {
			test.Fatalf("%d/80 border pixels match %v, want solid=%v", matches, want, solid)
		}
	}
	checkBorder(rest, false)
	if !tester.DragFiles(zone.Center()) {
		test.Fatal("drag did not reach drop target")
	}
	checkBorder(theme.Focus, true)
	tester.DragFilesOut()
	checkBorder(rest, false)
}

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

func TestFileDropzoneDataDropDeliversFilePaths(test *testing.T) {
	var received []string
	tester := ui.NewTesterWith(func() {
		kit.FileDropzone("Upload files", func(paths []string, err error) {
			if err != nil {
				test.Fatal(err)
			}
			received = paths
		}, kit.FileDropOptions{Hint: "PNG or SVG up to 10 MB"})
	}, 420, 220, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)

	if !tester.HasExactText("PNG or SVG up to 10 MB") {
		test.Fatal("missing custom dropzone hint")
	}
	zone, found := tester.Find("Upload files")
	if !found {
		test.Fatal("missing dropzone")
	}
	dir := test.TempDir()
	specPath := filepath.Join(dir, "spec.pdf")
	logoPath := filepath.Join(dir, "logo.png")
	data, err := transfer.FileData(specPath, logoPath)
	if err != nil {
		test.Fatal(err)
	}
	if op := tester.DropData(zone.Center(), data, transfer.Copy); op != transfer.Copy {
		test.Fatalf("expected Copy drop operation, got %v", op)
	}
	if !slices.Equal(received, []string{specPath, logoPath}) {
		test.Fatalf("unexpected dropped file paths: %v", received)
	}
}

func TestFileDropzoneZeroLayoutShiftOnDragPreview(test *testing.T) {
	preview := ui.NewSignalFunc([]string(nil), slices.Equal)
	tester := ui.NewTesterWith(func() {
		ui.Column().Style(style.Padding(16), style.Gap(12), style.Width(340)).Children(func() {
			kit.FileDropzoneWithPreview("Import files", func([]string, error) {}, kit.FileDropOptions{}, preview)
			kit.Button("After dropzone", kit.ButtonOptions{})
		})
	}, 380, 260, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)
	tester.Frame()

	zoneBefore, ok1 := tester.Find("Import files")
	btnBefore, ok2 := tester.Find("After dropzone")
	if !ok1 || !ok2 {
		test.Fatalf("missing dropzone or sibling button: %v %v", ok1, ok2)
	}

	dir := test.TempDir()
	files := []string{
		filepath.Join(dir, "alpha.png"),
		filepath.Join(dir, "beta.svg"),
		filepath.Join(dir, "gamma.pdf"),
		filepath.Join(dir, "delta.json"),
	}
	if !tester.DragFiles(zoneBefore.Center()) {
		test.Fatal("expected dropzone to accept file drag")
	}
	preview.Set(files)
	tester.Frame()

	if !tester.HasExactText("alpha.png") || !tester.HasExactText("+1 more") {
		test.Fatalf("expected floating preview bar with alpha.png and +1 more, texts=%v", tester.Texts())
	}
	zoneAfter, _ := tester.Find("Import files")
	btnAfter, _ := tester.Find("After dropzone")
	previewRect, okPrev := tester.Find("alpha.png")
	if !okPrev {
		test.Fatal("missing preview chip bounds")
	}
	if zoneAfter != zoneBefore || btnAfter != btnBefore {
		test.Fatalf("FileDropzone shifted layout on drag preview: zone %v->%v btn %v->%v",
			zoneBefore, zoneAfter, btnBefore, btnAfter)
	}
	if previewRect.Y < zoneAfter.Y || previewRect.Y+previewRect.H > zoneAfter.Y+zoneAfter.H {
		test.Fatalf("floating preview bar %v escaped dropzone bounds %v", previewRect, zoneAfter)
	}
}
