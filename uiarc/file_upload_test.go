package uiarc_test

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"

	kit "github.com/Cyenoch/mygoui/uiarc"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func uploadTester(t *testing.T, visible *ui.Signal[bool], files *ui.Signal[[]kit.FileUploadItem], opts kit.FileUploadOptions) func(string) {
	t.Helper()
	opts.Dropzone.Pick = func(mygo.OpenDialogOptions) ([]string, error) {
		return []string{"/tmp/data.txt"}, nil
	}
	tester := ui.NewTesterWith(func() {
		ui.Show(visible.Get, func() { kit.FileUpload(files, opts) })
	}, 520, 420, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	tester.Frame()
	return func(label string) {
		t.Helper()
		if label != "" {
			if err := tester.Click(label); err != nil {
				t.Fatal(err)
			}
		}
		synctest.Wait()
		tester.Frame()
	}
}

func TestFileUploadRemount(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		visible := ui.NewSignal(true)
		files := ui.NewSignalFunc([]kit.FileUploadItem{}, nil)
		started := make(chan context.Context, 2)
		step := uploadTester(t, visible, files, kit.FileUploadOptions{
			FileStat: func(string) (int64, error) { return 1, nil },
			Upload: func(ctx context.Context, _ kit.FileUploadItem, progress func(float64)) error {
				started <- ctx
				progress(.5)
				<-ctx.Done()
				return ctx.Err()
			},
		})
		step("Upload files")
		first := <-started
		id := files.Peek()[0].ID
		visible.Set(false)
		step("")
		if item := files.Peek()[0]; first.Err() == nil || item.Status != kit.FileFailed || item.Error == "" || item.Progress != 0 {
			t.Errorf("unmounted upload = %+v, context error = %v", item, first.Err())
		}
		visible.Set(true)
		step("")
		step("Upload files")
		second := <-started
		items := files.Peek()
		if len(items) != 2 || items[0].ID != id || items[1].ID == id || items[0].Status != kit.FileFailed || items[1].Status != kit.FileUploading {
			t.Errorf("queue after adding same path again = %+v", items)
		}
		visible.Set(false)
		step("")
		if second.Err() == nil {
			t.Error("second upload still active")
		}
	})
}

func TestFileUploadMaxSizeRechecked(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		files := ui.NewSignalFunc([]kit.FileUploadItem{}, nil)
		size, statErr := int64(0), errors.New("unavailable")
		var uploads []int64
		step := uploadTester(t, ui.NewSignal(true), files, kit.FileUploadOptions{
			MaxSize:  10,
			FileStat: func(string) (int64, error) { return size, statErr },
			Upload: func(_ context.Context, item kit.FileUploadItem, _ func(float64)) error {
				uploads = append(uploads, item.Size)
				if len(uploads) == 1 {
					return errors.New("offline")
				}
				return nil
			},
		})
		step("Upload files")
		if item := files.Peek()[0]; item.Status != kit.FileFailed || item.Error == "" || len(uploads) != 0 {
			t.Fatalf("stat failure = %+v, uploads = %v", item, uploads)
		}
		size, statErr = 4, nil
		step("Retry data.txt")
		if item := files.Peek()[0]; item.Error != "offline" || item.Size != 4 || len(uploads) != 1 || uploads[0] != 4 {
			t.Fatalf("first attempt = %+v, uploads = %v", item, uploads)
		}
		statErr = errors.New("unavailable")
		step("Retry data.txt")
		if item := files.Peek()[0]; item.Status != kit.FileFailed || item.Error == "offline" || len(uploads) != 1 {
			t.Fatalf("retry stat failure = %+v, uploads = %v", item, uploads)
		}
		size, statErr = 11, nil
		step("Retry data.txt")
		if item := files.Peek()[0]; item.Status != kit.FileFailed || item.Size != 11 || len(uploads) != 1 {
			t.Fatalf("oversized retry = %+v, uploads = %v", item, uploads)
		}
		size = 10
		step("Retry data.txt")
		if item := files.Peek()[0]; item.Status != kit.FileUploaded || item.Size != 10 || len(uploads) != 2 || uploads[1] != 10 {
			t.Fatalf("retry at limit = %+v, uploads = %v", item, uploads)
		}
	})
}
