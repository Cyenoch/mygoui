package form

import (
	"path/filepath"
	"strings"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/internal/motion"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// UploadStatus is the caller's state of one listed file.
type UploadStatus uint8

const (
	UploadReady UploadStatus = iota
	UploadUploading
	UploadDone
	UploadFailed
)

// UploadFile is one row of the caller-owned file list. Detail is the muted
// line under the name, such as a size or an error; Progress runs from 0 to 1
// while uploading.
type UploadFile struct {
	Name     string
	Detail   string
	Status   UploadStatus
	Progress float64
}

// UploadOptions configures a file drop zone. The library opens no dialog and
// reads no file: OnFiles receives the dropped paths, and OnChoose together
// with ChooseLabel adds a button for the application's own picker (see
// PickFiles).
//
// Accept lists file extensions, with or without the dot; empty accepts
// every file. Without Multiple only the first accepted file is reported.
// Files renders below the zone, each with a remove button when OnRemove is
// set.
type UploadOptions struct {
	Title       string
	Description string
	ChooseLabel string
	Accept      []string
	Multiple    bool
	Disabled    bool
	Files       []UploadFile
	FilesFunc   func() []UploadFile
	OnFiles     func(paths []string)
	OnChoose    func()
	OnRemove    func(index int)
}

// Upload is a dashed zone that takes files dropped from other applications
// and highlights while they hover over it.
func Upload(o UploadOptions) ui.Element {
	filesOf := func() []UploadFile {
		if o.FilesFunc != nil {
			return o.FilesFunc()
		}
		return o.Files
	}
	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.Space(3)))
	root.Children(func() {
		uploadZone(o)
		ui.Dynamic(func() {
			files := filesOf()
			if len(files) == 0 {
				return
			}
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.Space(2))).Role(ui.RoleList).Children(func() {
				for i, f := range files {
					uploadFileRow(f, o.Disabled, func() { o.OnRemove(i) }, o.OnRemove != nil).
						Key(i).PositionInSet(i+1, len(files))
				}
			})
		})
	})
	return root
}

func uploadZone(o UploadOptions) {
	c := ui.Current()
	over := ui.NewSignal(false)
	border := motion.Color(func() s.Color {
		t := theme.ColorsFor(c)
		if over.Get() {
			return t.Ring
		}
		return t.Input
	})
	fill := motion.Color(func() s.Color {
		t := theme.ColorsFor(c)
		if over.Get() {
			return t.Accent
		}
		return t.Accent.Alpha(0)
	})
	zone := ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Gap(theme.Space(3)),
		s.Padding(theme.Space(6)),
		s.Radius(theme.RadiusScale().XL),
		s.BorderStyle(s.Dashed),
		s.BorderWidth(theme.Hairline),
		s.BorderColor(border.Get),
		s.Background(fill.Get),
	).Role(ui.RoleGroup).Label(o.Title)
	zone = style.Disabled(zone, o.Disabled)
	if !o.Disabled {
		zone.OnFileDragOver(func(v bool) { over.Set(v) })
		zone.OnFileDrop(func(files []string) {
			if paths := uploadAccepted(files, o.Accept, o.Multiple); len(paths) > 0 && o.OnFiles != nil {
				o.OnFiles(paths)
			}
		})
	}
	zone.Children(func() {
		sz36 := theme.Scale(36)
		icon := ui.Box().Style(
			s.Width(sz36),
			s.Height(sz36),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.NoShrink(true),
			s.Radius(theme.RadiusScale().MD),
			s.BorderWidth(theme.Hairline),
			s.BorderColor(func() s.Color { return theme.ColorsFor(c).Border }),
			s.Background(func() s.Color { return theme.ColorsFor(c).Card }),
			s.Shadow(func() []s.BoxShadow { return style.BoxShadows(theme.SurfaceShadows(c.Theme().Dark)) }),
		)
		icon.Children(func() {
			sz18 := theme.Scale(18)
			ui.Icon(lucide.Upload()).Style(
				s.Width(sz18),
				s.Height(sz18),
				s.TextColor(func() s.Color { return theme.ColorsFor(c).Foreground }),
			)
		})
		if o.Title != "" || o.Description != "" {
			ui.Column().Style(s.MinWidth(0), s.Align(s.Center), s.Gap(theme.Space(0.5))).Children(func() {
				if o.Title != "" {
					style.Text(ui.Text(o.Title), theme.SM()).Style(
						s.FontWeight(s.Weight(theme.WeightMedium)),
						s.TextColor(func() s.Color { return theme.ColorsFor(c).Foreground }),
						s.TextAlign(s.Center),
					)
				}
				if o.Description != "" {
					style.Text(ui.Text(o.Description), theme.XS()).Style(
						s.TextColor(func() s.Color { return theme.ColorsFor(c).MutedForeground }),
						s.TextAlign(s.Center),
					)
				}
			})
		}
		if o.OnChoose != nil && o.ChooseLabel != "" {
			mygoui.Button(mygoui.ButtonOptions{
				Label: o.ChooseLabel, Variant: mygoui.ButtonOutline, Size: theme.ButtonSmall,
				OnClick: o.OnChoose,
			}).Style(s.AlignSelf(s.Center))
		}
	})
}

// uploadAccepted keeps the paths whose extension is accepted, and only the
// first of them unless multiple.
func uploadAccepted(paths, accept []string, multiple bool) []string {
	var out []string
	for _, path := range paths {
		if !uploadAccepts(path, accept) {
			continue
		}
		out = append(out, path)
		if !multiple {
			break
		}
	}
	return out
}

func uploadAccepts(path string, accept []string) bool {
	if len(accept) == 0 {
		return true
	}
	ext := strings.TrimPrefix(filepath.Ext(path), ".")
	for _, a := range accept {
		if strings.EqualFold(ext, strings.TrimPrefix(a, ".")) {
			return true
		}
	}
	return false
}

func uploadFileRow(f UploadFile, disabled bool, remove func(), removable bool) ui.Element {
	c := ui.Current()
	iconSize := theme.Scale(theme.IconMD)
	row := ui.Row().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Align(s.Center),
		s.Gap(theme.Space(3)),
		s.Padding(theme.Space(2), theme.Space(3)),
		s.Radius(theme.RadiusScale().LG),
		s.BorderWidth(theme.Hairline),
		s.BorderColor(func() s.Color { return theme.ColorsFor(c).Border }),
	).Role(ui.RoleListItem).Label(f.Name)
	row.Children(func() {
		ui.Icon(lucide.File()).Style(
			s.Width(iconSize),
			s.Height(iconSize),
			s.NoShrink(true),
			s.TextColor(func() s.Color { return theme.ColorsFor(c).MutedForeground }),
		)
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.Space(0.5))).Children(func() {
			style.Text(ui.Text(f.Name), theme.SM()).Style(
				s.FontWeight(s.Weight(theme.WeightMedium)),
				s.TextColor(func() s.Color { return theme.ColorsFor(c).Foreground }),
				s.SingleLine(true),
				s.MinWidth(0),
			)
			if f.Detail != "" {
				style.Text(ui.Text(f.Detail), theme.XS()).Style(
					s.TextColor(func() s.Color {
						t := theme.ColorsFor(c)
						if f.Status == UploadFailed {
							return t.DestructiveForeground
						}
						return t.MutedForeground
					}),
					s.SingleLine(true),
					s.MinWidth(0),
				)
			}
			if f.Status == UploadUploading {
				mygoui.ProgressBar(mygoui.ProgressOptions{
					Value: f.Progress, Max: 1, Size: mygoui.ProgressSmall,
				})
			}
		})
		switch f.Status {
		case UploadDone:
			ui.Icon(mygoui.StatusIcon(mygoui.ColorSuccess)).Style(
				s.Width(iconSize),
				s.Height(iconSize),
				s.NoShrink(true),
				s.TextColor(func() s.Color { return theme.ColorsFor(c).SuccessForeground }),
			).Label(locale.M().Uploaded)
		case UploadFailed:
			ui.Icon(mygoui.StatusIcon(mygoui.ColorDanger)).Style(
				s.Width(iconSize),
				s.Height(iconSize),
				s.NoShrink(true),
				s.TextColor(func() s.Color { return theme.ColorsFor(c).DestructiveForeground }),
			).Label(locale.M().UploadFailed)
		}
		if removable {
			mygoui.Button(mygoui.ButtonOptions{
				Label: locale.M().Remove + " " + f.Name, Icon: lucide.X(), IconOnly: true,
				Variant: mygoui.ButtonGhost, Size: theme.ButtonExtraSmall,
				Disabled: disabled, OnClick: remove,
			})
		}
	})
	return row
}
