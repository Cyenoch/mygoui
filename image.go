package mygoui

import (
	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ImageStatus is the caller's load state for an Image.
type ImageStatus uint8

const (
	ImageReady ImageStatus = iota
	ImageLoading
	ImageFailed
)

// imageFace keys what the box shows, so that one face fades into the next.
type imageFace uint8

const (
	imageShown imageFace = iota
	imageLoading
	imageFailed
)

// ImageFit selects how the picture fills its box.
type ImageFit uint8

const (
	ImageCover ImageFit = iota
	ImageContain
)

// ImageOptions configures a caller-loaded image. Label is the accessible
// name. A zero Width fills the parent. Height wins over AspectRatio
// (width / height); with neither, the box takes the picture's own ratio, or
// 16:9 while there is none. A nonpositive Radius uses the theme's large radius.
type ImageOptions struct {
	Source        ui.ImageSource
	SourceFunc    func() ui.ImageSource
	Label         string
	Width, Height float32
	AspectRatio   float32
	Fit           ImageFit
	Radius        float32
	Status        ImageStatus
	StatusFunc    func() ImageStatus
	// Fallback adds content under the failed icon.
	Fallback func()
	// OnClick makes a shown picture a button, as for opening a preview.
	OnClick func()
}

// Image shows an already-decoded picture in a rounded box, a skeleton while
// the caller loads it and a fallback when loading failed or there is no
// picture. It never fetches or decodes.
func Image(o ImageOptions) ui.Element {
	c := ui.Current()
	radius := o.Radius
	if radius <= 0 {
		radius = theme.RadiusScale().LG
	}
	sourceOf := func() ui.ImageSource {
		if o.SourceFunc != nil {
			return o.SourceFunc()
		}
		return o.Source
	}
	statusOf := func() ImageStatus {
		if o.StatusFunc != nil {
			return o.StatusFunc()
		}
		return o.Status
	}
	faceOf := func() imageFace {
		st := statusOf()
		if st == ImageReady && hasImage(sourceOf()) {
			return imageShown
		}
		if st == ImageLoading {
			return imageLoading
		}
		return imageFailed
	}
	var e ui.Element
	attrs := []s.Attr{s.NoShrink(true), s.Radius(radius), s.Overflow(s.Clip)}
	if ui.Untrack(faceOf) == imageShown && o.OnClick != nil {
		attrs = append(attrs, s.Cursor(s.CursorPointer))
		e = ui.ButtonBase().FocusRing(true).OnClick(o.OnClick)
	} else {
		e = ui.Box().Role(ui.RoleImage)
	}
	if o.Width > 0 {
		attrs = append(attrs, s.Width(o.Width))
	} else {
		attrs = append(attrs, s.Width(s.Fill), s.MinWidth(0))
	}
	if o.Height > 0 {
		attrs = append(attrs, s.Height(o.Height))
	} else {
		attrs = append(attrs, s.AspectRatio(imageRatio(o)))
	}
	e = e.Style(attrs...).Label(o.Label).Unselectable()
	return e.Children(func() {
		ui.DynamicOn(faceOf, func(face imageFace) {
			switch face {
			case imageShown:
				fit := ui.Cover
				if o.Fit == ImageContain {
					fit = ui.Contain
				}
				ui.Image(sourceOf).Fit(fit).Style(s.Width(s.Fill), s.Height(s.Fill), fadeTransition()).Key(imageShown).Role(ui.RoleNone)
			case imageLoading:
				Skeleton(SkeletonOptions{Radius: radius}).Key(imageLoading).Style(s.Width(s.Fill), s.Height(s.Fill), fadeTransition())
			default:
				ui.Column().Key(imageFailed).Style(
					s.Width(s.Fill),
					s.Height(s.Fill),
					s.Align(s.Center),
					s.Justify(s.Center),
					s.Gap(theme.Space(2)),
					s.Padding(theme.Space(2)),
					s.Background(func() s.Color { return theme.ColorsFor(c).MutedBackground }),
					s.TextColor(func() s.Color { return theme.ColorsFor(c).MutedForeground }),
					fadeTransition(),
				).Children(func() {
					size := theme.ScaleFor(c, theme.IconLG)
					ui.Icon(lucide.ImageOff()).Style(s.Width(size), s.Height(size), s.NoShrink(true))
					if o.Fallback != nil {
						o.Fallback()
					}
				})
			}
		})
	})
}

// imageRatio resolves the box ratio when the caller sets no height.
func imageRatio(o ImageOptions) float32 {
	if o.AspectRatio > 0 {
		return o.AspectRatio
	}
	if w, h := ui.ImageSize(o.Source); w > 0 && h > 0 {
		return w / h
	}
	return 16.0 / 9
}
