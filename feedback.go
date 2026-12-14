package mygoui

import (
	"github.com/Cyenoch/mygoicons/lucide"
	style "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type NoticeTone uint8

const (
	InfoTone NoticeTone = iota
	SuccessTone
	WarningTone
	ErrorTone
)

type NoticeOptions struct {
	Tone        NoticeTone
	Description string
	Icon        Slot
	Override    Override
}

var (
	noticeIcons = [...]struct {
		icon  func() *ui.SVG
		color style.Color
	}{
		InfoTone:    {lucide.Info, style.LightDark(light.Info, dark.Info)},
		SuccessTone: {lucide.CircleCheck, style.Palette.Success},
		WarningTone: {lucide.TriangleAlert, style.Palette.Warning},
		ErrorTone:   {lucide.CircleAlert, style.Palette.Danger},
	}
	noticeFace   = style.Of(surfaceFace, choiceRow, style.Gap(12), style.Padding(14, 16), style.Wrap(true))
	bannerFace   = style.Of(noticeFace, style.Radius(0), style.BorderWidth(0, 0, 1, 0), style.Padding(10, 16))
	emptyFace    = style.Of(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Padding(28), style.Gap(14), style.TextAlign(style.Center))
	emptyText    = style.Of(style.Gap(4), style.MinWidth(0))
	noticeText   = style.Of(emptyText, style.Grow(1))
	noticeLead   = style.Of(style.Direction(style.Horizontal), style.Align(style.Center), style.Gap(12), style.Grow(1), style.Basis(280), style.MinWidth(0))
	noticeTrail  = style.Of(style.Direction(style.Horizontal), style.Align(style.Center), style.Gap(8), style.Wrap(true), style.MinWidth(0), style.MaxWidth(style.Fill))
	progressFace = style.Of(style.MinWidth(40), style.Height(6), style.Radius(3), style.NoShrink(true),
		style.Background(style.Palette.Border), style.TextColor(style.Palette.Accent))
	spinnerFace  = style.Of(style.Size(18), style.NoShrink(true), style.TextColor(style.Palette.TextMuted))
	skeletonFace = style.Of(style.NoShrink(true), style.Height(14), style.Radius(6), style.Background(style.Palette.SurfaceHover))
)

func noticeBody[Title ui.StringValue](title Title, description string, face style.Attr) ui.Element {
	return textBlock(face, description, func() { ui.Text(title).BaseStyle(style.FontWeight(style.Semibold)) })
}

func textBlock(face style.Attr, description string, heading func()) ui.Element {
	return ui.Column().BaseStyle(face).Children(func() {
		heading()
		if description != "" {
			ui.Text(description).BaseStyle(style.TextColor(style.Palette.TextMuted))
		}
	})
}

func notice[Title ui.StringValue](title Title, options NoticeOptions, role ui.AccessRole, face, textFace style.Attr, icon func() *ui.SVG, horizontal bool) ui.Element {
	override := options.Override
	if override.Content.Render == nil {
		override.Content.Render = func() ui.Element { return noticeBody(title, options.Description, textFace) }
	}
	buildIcon := func() ui.Element {
		return ui.Icon(icon()).BaseStyle(style.Size(18), style.NoShrink(true),
			style.TextColor(noticeIcons[options.Tone].color)).AccessHidden(true)
	}
	root := ui.Box().BaseStyle(face).Role(role)
	if !horizontal {
		return labeled(root, title, override, func() { options.Icon.build(buildIcon) })
	}
	return root.Label(title).Style(override.Style...).Children(func() {
		ui.Row().BaseStyle(noticeLead).Children(func() {
			options.Icon.build(buildIcon)
			if override.Leading != nil {
				override.Leading()
			}
			override.Content.build(func() ui.Element { return noticeBody(title, options.Description, textFace) })
		})
		if override.Trailing != nil {
			ui.Row().BaseStyle(noticeTrail).Children(override.Trailing)
		}
	})
}

func Alert[Title ui.StringValue](title Title, options NoticeOptions) ui.Element {
	return notice(title, options, ui.RoleAlert, noticeFace, noticeText, noticeIcons[options.Tone].icon, true)
}

func Callout[Title ui.StringValue](title Title, options NoticeOptions) ui.Element {
	return notice(title, options, ui.RoleGroup, noticeFace, noticeText, noticeIcons[options.Tone].icon, true)
}

func Banner[Title ui.StringValue](title Title, options NoticeOptions) ui.Element {
	return notice(title, options, ui.RoleStatus, bannerFace, noticeText, noticeIcons[options.Tone].icon, true)
}

func EmptyState[Title ui.StringValue](title Title, options NoticeOptions) ui.Element {
	return notice(title, options, ui.RoleGroup, emptyFace, emptyText, lucide.Inbox, false)
}

func Progress[Value ui.FloatValue](value Value, label string, attrs ...style.Attr) ui.Element {
	return namedControl(ui.ProgressBar(value).BaseStyle(progressFace), label, attrs)
}

func Spinner(label string, attrs ...style.Attr) ui.Element {
	window := ui.Current()
	root := ui.Box().BaseStyle(spinnerFace).Role(ui.RoleProgress).Range(0, 1, -1)
	return namedControl(root, label, attrs).Children(func() {
		ui.Show(func() bool { return window.Preferences().ReduceMotion }, func() {
			ui.Icon(lucide.LoaderCircle()).BaseStyle(style.Size(style.Fill)).AccessHidden(true)
		}, func() {
			ui.Spinner().BaseStyle(style.Size(style.Fill)).AccessHidden(true)
		})
	})
}

func Skeleton(attrs ...style.Attr) ui.Element {
	return ui.Box().BaseStyle(skeletonFace).Style(attrs...).AccessHidden(true).PassThrough(true)
}
