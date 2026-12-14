package mygoui

import (
	style "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type SplitOptions struct {
	Vertical, Percent bool
	Style             []style.Attr
}

type SidebarItemOptions struct {
	Icon     *ui.SVG
	Style    []style.Attr
	Trailing func()
}

var (
	splitFace   = style.Of(style.Grow(1), style.Align(style.Stretch), style.MinWidth(0), style.MinHeight(0))
	sidebarFace = style.Of(style.Width(224), style.NoShrink(true), style.Padding(10), style.Gap(4),
		style.Background(style.Palette.Surface), style.Overflow(style.Scroll))
	sidebarItemFace = style.Of(choiceRow, style.Gap(8), style.Padding(7, 10), style.Radius(8), style.NoWrap(true),
		style.Hover(style.Background(style.Palette.SurfaceHover)))
	barFace     = style.Of(style.Direction(style.Horizontal), style.Align(style.Center), style.MinWidth(0), style.Background(style.Palette.Surface), style.BorderColor(style.Palette.Border))
	toolbarFace = style.Of(barFace, style.Padding(6, 10), style.Gap(6), style.BorderWidth(0, 0, 1, 0))
	statusFace  = style.Of(barFace, style.NoShrink(true), style.Wrap(true), style.Padding(4, 10), style.Gap(10), style.BorderWidth(1, 0, 0, 0),
		style.FontSize(12), style.TextColor(style.Palette.TextMuted))
)

func SplitPane(size *ui.Signal[float32], options SplitOptions, first, second func()) *ui.SplitElement {
	horizontal, vertical := ui.Split, ui.SplitVertical
	if options.Percent {
		horizontal, vertical = ui.SplitPercent, ui.SplitVerticalPercent
	}
	makeSplit, direction := horizontal, style.Horizontal
	if options.Vertical {
		makeSplit, direction = vertical, style.Vertical
	}
	split := makeSplit(size, first, second)
	split.BaseStyle(splitFace, style.Direction(direction)).Style(options.Style...)
	return split
}

func Sidebar(selected *ui.Signal[string], label string, content func(), attrs ...style.Attr) ui.Element {
	return namedControl(ui.Sidebar(selected, content).BaseStyle(sidebarFace), label, attrs)
}

func SidebarSection(title string, open *ui.Signal[bool], action *ui.SidebarAction, content func(), attrs ...style.Attr) ui.Element {
	return ui.SidebarSectionWith(title, open, ui.SidebarSectionOptions{Action: action}, content).Style(attrs...)
}

// SidebarItem accepts constant row styles under MyGo's dynamic selection layer.
func SidebarItem(id, label string, options SidebarItemOptions) ui.Element {
	item := ui.SidebarItem(id, options.Icon, label).BaseStyle(sidebarItemFace, style.Of(options.Style...))
	if options.Trailing != nil {
		item.Children(options.Trailing)
	}
	return item
}

func Toolbar(label string, content func(), attrs ...style.Attr) ui.Element {
	return namedControl(ui.Toolbar(content).BaseStyle(toolbarFace), label, attrs)
}

func StatusBar(label string, content func(), attrs ...style.Attr) ui.Element {
	return namedControl(ui.Row().BaseStyle(statusFace).Role(ui.RoleStatus), label, attrs).Children(content)
}

func ZStack(content func(), attrs ...style.Attr) ui.Element {
	return ui.ZStack().Style(attrs...).Children(content)
}

// BindShortcut follows a user-editable window shortcut. A zero key unbinds it.
func BindShortcut(key ui.Reader[ui.KeyShortcut], run func()) {
	ui.For(func() []ui.KeyShortcut {
		current := key.Get()
		if current.IsZero() {
			return nil
		}
		return []ui.KeyShortcut{current}
	}, func(current ui.KeyShortcut) ui.KeyShortcut { return current }, func(current ui.KeyShortcut) {
		ui.Shortcut(current.Mods, current.Key, run)
	})
}

// BackDrag attaches a back gesture to a dedicated handle. Distance is the
// full slide in DIPs, negative for a right-to-left drag.
func BackDrag(handle ui.Element, router *ui.Router, distance float32) ui.Element {
	if distance == 0 {
		panic("mygoui: BackDrag requires a nonzero distance")
	}
	var gesture *ui.BackGesture
	var start float32
	cancel := func() {
		gesture.Cancel()
		gesture = nil
	}
	ui.OnCleanup(cancel)
	ui.Watch(router.Location, func(string, string) { cancel() })
	return handle.OnPointer(func(event ui.PointerEvent) {
		if event.Button != 0 && event.Kind != ui.PointerCancel {
			return
		}
		progress := (event.Window.X - start) / distance
		switch event.Kind {
		case ui.PointerPress:
			cancel()
			gesture, start = router.BeginBack(), event.Window.X
		case ui.PointerMove:
			gesture.Update(progress)
		case ui.PointerRelease:
			if progress >= .5 {
				gesture.Finish()
				gesture = nil
			} else {
				cancel()
			}
		case ui.PointerCancel:
			cancel()
		}
	})
}
