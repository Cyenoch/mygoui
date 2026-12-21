package uiarc

import (
	"context"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FileUploadStatus is the explicit lifecycle state of a FileUploadItem.
type FileUploadStatus uint8

const (
	FileReady FileUploadStatus = iota
	FileUploading
	FileUploaded
	FileFailed
)

// FileUploadItem describes one queued, uploading, completed, or failed file.
type FileUploadItem struct {
	ID       string
	Name     string
	Path     string
	Size     int64
	Status   FileUploadStatus
	Progress float64 // 0..1
	Error    string
}

// FileUploadOptions configures FileUpload.
type FileUploadOptions struct {
	Label      string
	Hint       string
	Accept     []string
	MaxSize    int64
	SingleFile bool
	Dropzone   FileDropOptions
	Upload     func(ctx context.Context, item FileUploadItem, onProgress func(float64)) error
	FileStat   func(path string) (int64, error)
	OnAdd      func(paths []string)
	OnRetry    func(id string)
	OnRemove   func(id string)
	Style      []s.Attr
}

func formatFileBytes(bytes int64) string {
	if bytes <= 0 {
		return "0 B"
	}
	if bytes < 1024 {
		return strconv.FormatInt(bytes, 10) + " B"
	}
	if bytes < 1024*1024 {
		return strconv.FormatInt((bytes+512)/1024, 10) + " KB"
	}
	mb := float64(bytes) / (1024 * 1024)
	if mb >= 10 {
		return fmt.Sprintf("%.0f MB", mb)
	}
	return fmt.Sprintf("%.1f MB", mb)
}

func fileTypeIcon(name string) *ui.SVG {
	ext := strings.ToLower(filepath.Ext(name))
	switch ext {
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".svg":
		return lucide.FileImage()
	case ".zip", ".gz", ".tar", ".tgz", ".rar", ".7z":
		return lucide.FileArchive()
	case ".txt", ".md", ".json", ".yaml", ".yml", ".go", ".ts", ".tsx", ".csv", ".log":
		return lucide.FileText()
	default:
		return lucide.File()
	}
}

func matchesAcceptedExt(name string, accept []string) bool {
	if len(accept) == 0 {
		return true
	}
	lower := strings.ToLower(name)
	for _, pat := range accept {
		p := strings.ToLower(strings.TrimSpace(pat))
		if p == "" || p == "*" || p == "*/*" {
			return true
		}
		if strings.HasPrefix(p, ".") {
			if strings.HasSuffix(lower, p) {
				return true
			}
		} else if strings.Contains(lower, p) {
			return true
		}
	}
	return false
}

var fileRowFace = s.Of(
	s.Direction(s.Horizontal), s.Align(s.Center), s.Width(s.Fill), s.MinWidth(0),
	s.Padding(10, 10, 10, 12), s.Gap(12), s.Radius(Radii.Control), s.BorderWidth(1),
	ui.Animate(&ui.Transition{Animation: defaults.Spring.Smooth, Opacity: true, Height: true}),
	s.Enter(s.Collapse(true), s.Opacity(0)),
	s.Exit(s.Collapse(true), s.Opacity(0)),
)

// FileUpload composes FileDropzone with a reactive file queue supporting tabular
// sizes, Progress bars, status indicators, error retry, item removal, and Enter/Exit transitions.
func FileUpload(files *ui.Signal[[]FileUploadItem], options FileUploadOptions) ui.Element {
	window := ui.Current()
	tokens := CurrentTokens()

	label := options.Label
	if label == "" {
		label = "Upload files"
	}
	hint := options.Hint
	if hint == "" {
		hint = options.Dropzone.Hint
	}
	if hint == "" {
		hint = "Drag & drop files here, or click to browse"
	}
	statFn := options.FileStat
	if statFn == nil {
		statFn = func(path string) (int64, error) {
			info, err := os.Stat(path)
			if err != nil {
				return 0, err
			}
			return info.Size(), nil
		}
	}

	type uploadTask struct {
		gen    uint64
		cancel context.CancelFunc
	}
	var mu sync.Mutex
	cancels := map[string]uploadTask{}
	var uploadGen uint64
	nextSeq := 0
	cancelItem := func(id string) {
		mu.Lock()
		if task, ok := cancels[id]; ok {
			task.cancel()
			delete(cancels, id)
		}
		mu.Unlock()
	}
	ui.OnCleanup(func() {
		mu.Lock()
		for id, task := range cancels {
			task.cancel()
			delete(cancels, id)
		}
		mu.Unlock()
	})

	var root ui.Element
	updateItem := func(id string, edit func(*FileUploadItem)) {
		list := slices.Clone(files.Peek())
		changed := false
		for i := range list {
			if list[i].ID == id {
				edit(&list[i])
				changed = true
				break
			}
		}
		if changed {
			files.Set(list)
		}
	}

	canRetry := func(it FileUploadItem) bool {
		return options.Upload != nil && matchesAcceptedExt(it.Name, options.Accept) && (options.MaxSize <= 0 || it.Size <= options.MaxSize)
	}

	startUpload := func(item FileUploadItem) {
		if !canRetry(item) {
			return
		}
		cancelItem(item.ID)
		ctx, cancel := context.WithCancel(context.Background())
		mu.Lock()
		uploadGen++
		runGen := uploadGen
		cancels[item.ID] = uploadTask{gen: runGen, cancel: cancel}
		mu.Unlock()

		updateItem(item.ID, func(it *FileUploadItem) {
			it.Status = FileUploading
			it.Progress = 0
			it.Error = ""
		})

		go func() {
			err := options.Upload(ctx, item, func(p float64) {
				clamped := max(0.0, min(1.0, p))
				window.Post(func() {
					if !root.Valid() || ctx.Err() != nil {
						return
					}
					updateItem(item.ID, func(it *FileUploadItem) {
						if it.Status == FileUploading {
							it.Progress = max(it.Progress, clamped)
						}
					})
				})
			})
			window.Post(func() {
				mu.Lock()
				if task, ok := cancels[item.ID]; ok && task.gen == runGen {
					delete(cancels, item.ID)
				}
				mu.Unlock()
				if !root.Valid() || ctx.Err() != nil {
					return
				}
				updateItem(item.ID, func(it *FileUploadItem) {
					if err != nil {
						it.Status = FileFailed
						it.Error = err.Error()
					} else {
						it.Status = FileUploaded
						it.Progress = 1
						it.Error = ""
					}
				})
			})
		}()
	}

	dropErr := ui.NewSignal("")
	dropOpts := options.Dropzone
	dropOpts.Hint = hint
	if !options.SingleFile && !dropOpts.Dialog.Multiple {
		dropOpts.Dialog.Multiple = true
	}

	receive := func(paths []string, err error) {
		if err != nil {
			dropErr.Set(err.Error())
			return
		}
		dropErr.Set("")
		if len(paths) == 0 {
			return
		}
		if options.OnAdd != nil {
			options.OnAdd(paths)
			return
		}
		if options.SingleFile && len(paths) > 1 {
			paths = paths[:1]
		}
		var added []FileUploadItem
		for _, p := range paths {
			nextSeq++
			name := filepath.Base(p)
			size, _ := statFn(p)
			item := FileUploadItem{
				ID:     fmt.Sprintf("%s#%d", p, nextSeq),
				Name:   name,
				Path:   p,
				Size:   size,
				Status: FileReady,
			}
			if !matchesAcceptedExt(name, options.Accept) {
				item.Status = FileFailed
				item.Error = "File type is not accepted."
			} else if options.MaxSize > 0 && size > options.MaxSize {
				item.Status = FileFailed
				item.Error = "Exceeds max size of " + formatFileBytes(options.MaxSize) + "."
			}
			added = append(added, item)
		}
		if options.SingleFile {
			for _, old := range files.Peek() {
				cancelItem(old.ID)
			}
			files.Set(added)
		} else {
			next := append(slices.Clone(files.Peek()), added...)
			files.Set(next)
		}
		if options.Upload != nil {
			for _, item := range added {
				if item.Status == FileReady {
					startUpload(item)
				}
			}
		}
	}

	root = ui.Column().BaseStyle(s.Width(s.Fill), s.MinWidth(0), s.Gap(10)).Style(options.Style...)
	return root.Children(func() {
		FileDropzone(label, receive, dropOpts)

		ui.Show(func() bool { return dropErr.Get() != "" }, func() {
			ui.Text(dropErr).BaseStyle(s.FontSize(TypeScale.XS)).
				Style(s.TextColor(func() s.Color { return tokens().Danger }))
		})

		ui.Show(func() bool { return len(files.Get()) > 0 }, func() {
			ui.Column().Role(ui.RoleList).Label("Upload queue").
				BaseStyle(s.Width(s.Fill), s.MinWidth(0), s.Gap(6)).
				Children(func() {
					ui.For(files, func(it FileUploadItem) string { return it.ID }, func(initial FileUploadItem) {
						id := initial.ID
						current := func() FileUploadItem {
							for _, it := range files.Get() {
								if it.ID == id {
									return it
								}
							}
							return initial
						}

						row := ui.Row().Role(ui.RoleListItem).BaseStyle(fileRowFace).
							Style(s.Dynamic(func() s.Attr {
								t := tokens()
								border := t.BorderSubtle
								if current().Status == FileFailed {
									border = t.Border.MixOklab(t.Danger, .45)
								}
								return s.Of(s.Background(t.SurfaceMuted), s.BorderColor(border), s.TextColor(t.Foreground))
							}))

						row.Children(func() {
							ui.Icon(fileTypeIcon(initial.Name)).BaseStyle(s.Size(18), s.NoShrink(true)).
								Style(s.TextColor(func() s.Color { return tokens().TextSecondary })).AccessHidden(true)

							ui.Column().BaseStyle(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
								ui.Text(func() string { return current().Name }).
									BaseStyle(s.FontSize(TypeScale.SM), s.FontWeight(TypeScale.LabelWeight), s.SingleLine(true)).
									Style(s.TextColor(func() s.Color { return tokens().Foreground }))

								ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6), s.MinWidth(0)).Children(func() {
									ui.Text(func() string { return formatFileBytes(current().Size) }).
										BaseStyle(s.FontSize(TypeScale.XS), s.FontFeatures("tnum")).
										Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
									ui.Text("·").BaseStyle(s.FontSize(TypeScale.XS)).
										Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
									ui.Text(func() string {
										it := current()
										switch it.Status {
										case FileUploading:
											pct := int(math.Round(max(0, min(1, it.Progress)) * 100))
											return "Uploading " + strconv.Itoa(pct) + "%"
										case FileUploaded:
											return "Uploaded"
										case FileFailed:
											if it.Error != "" {
												return it.Error
											}
											return "Upload failed"
										default:
											return "Ready"
										}
									}).BaseStyle(s.FontSize(TypeScale.XS), s.FontFeatures("tnum"), s.SingleLine(true)).
										Style(s.TextColor(func() s.Color {
											t := tokens()
											if current().Status == FileFailed {
												return t.Danger
											}
											return t.TextMuted
										}))
								})

								ui.Show(func() bool { return current().Status == FileUploading }, func() {
									Progress(func() float64 { return current().Progress }, initial.Name+" progress", s.Height(4), s.MarginTop(3))
								})
							})

							ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(2), s.NoShrink(true)).Children(func() {
								ui.Show(func() bool { return current().Status == FileUploading }, func() {
									SpinnerWith(Small, "Uploading "+initial.Name)
								})
								ui.Show(func() bool {
									st := current().Status
									return st == FileUploaded || st == FileReady
								}, func() {
									ui.Box().BaseStyle(s.Size(26), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
										ui.Icon(lucide.Check()).BaseStyle(s.Size(14), s.NoShrink(true)).
											Style(s.TextColor(func() s.Color { return tokens().Success })).
											AccessHidden(true)
									})
								})
								ui.Show(func() bool {
									it := current()
									return it.Status == FileFailed && (options.OnRetry != nil || canRetry(it))
								}, func() {
									headless.Button("Retry "+initial.Name).
										BaseStyle(shellIconButtonFace, s.Size(26), s.Radius(Radii.Pill), s.Pressed(s.Scale(.92))).
										Style(s.Dynamic(func() s.Attr { return shellIconColors(tokens()) })).
										OnClick(func() {
											if options.OnRetry != nil {
												options.OnRetry(id)
												return
											}
											for _, item := range files.Peek() {
												if item.ID == id {
													startUpload(item)
													break
												}
											}
										}).
										Children(func() {
											ui.Icon(lucide.RotateCw()).BaseStyle(s.Size(14)).AccessHidden(true)
										})
								})

								headless.Button("Remove "+initial.Name).
									BaseStyle(shellIconButtonFace, s.Size(26), s.Radius(Radii.Pill), s.Pressed(s.Scale(.92))).
									Style(s.Dynamic(func() s.Attr { return shellIconColors(tokens()) })).
									OnClick(func() {
										cancelItem(id)
										if options.OnRemove != nil {
											options.OnRemove(id)
											return
										}
										next := slices.DeleteFunc(slices.Clone(files.Peek()), func(it FileUploadItem) bool {
											return it.ID == id
										})
										files.Set(next)
									}).
									Children(func() {
										ui.Icon(lucide.X()).BaseStyle(s.Size(14)).AccessHidden(true)
									})
							})
						})
					})
				})
		})
	})
}
