package mygoui

import (
	"slices"

	"github.com/Cyenoch/mygoicons/lucide"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DocumentTab describes one open document tab inside DocumentTabs.
type DocumentTab struct {
	Key      string
	Title    string
	Icon     *ui.SVG
	Dirty    bool
	Pinned   bool
	Disabled bool
	Tooltip  string
}

// DocumentTabsOptions configures DocumentTabs.
type DocumentTabsOptions struct {
	Label      string
	NoReorder  bool
	NoClose    bool
	OnClose    func(index int, tab DocumentTab)
	OnReorder  func(from, to int)
	OnAdd      func()
	AddLabel   string
	CloseLabel string
	Style      []s.Attr
}

var (
	docTabBarFace = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Width(s.Fill), s.MinWidth(0),
		s.Height(42), s.Padding(4, 6), s.Gap(4),
		s.Radius(Radii.Control), s.BorderWidth(1),
	)
	docTabListFace = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(4), s.NoShrink(true),
	)
	docTabItemFace = s.Of(
		choiceRow, s.Height(32), s.Padding(0, 8, 0, 10), s.Gap(7),
		s.Radius(Radii.Inner(Radii.Control, 4)), s.BorderWidth(1), s.NoShrink(true),
		s.Cursor(s.CursorPointer), inputMotion,
	)
)

func clampPinnedMove(list []DocumentTab, from, to int) int {
	if from < 0 || from >= len(list) {
		return to
	}
	pinnedEnd := 0
	for pinnedEnd < len(list) && list[pinnedEnd].Pinned {
		pinnedEnd++
	}
	if list[from].Pinned {
		return max(0, min(to, pinnedEnd))
	}
	return max(pinnedEnd, min(to, len(list)))
}

// DocumentTabs renders an IDE/desktop document tab strip powered by beta.13
// ui.TabsBase with drag reordering, close buttons, dirty dot markers, pinned
// tabs, horizontal overflow scroll fading, and an optional trailing + action.
func DocumentTabs(tabs *ui.Signal[[]DocumentTab], selected *ui.Signal[int], options DocumentTabsOptions) ui.Element {
	window := ui.Current()
	tokens := CurrentTokens()

	addLabel := options.AddLabel
	if addLabel == "" {
		addLabel = "New tab"
	}
	closeLabel := options.CloseLabel
	if closeLabel == "" {
		closeLabel = "Close tab"
	}

	background := func() s.Color {
		t := tokens()
		if t.Dark {
			return t.Background
		}
		return t.SurfaceMuted
	}
	bar := ui.Row().BaseStyle(docTabBarFace).
		Style(s.Dynamic(func() s.Attr {
			t := tokens()
			return s.Of(s.Background(background()), s.BorderColor(t.Border), s.TextColor(t.Foreground))
		})).
		Style(options.Style...)
	if options.Label != "" {
		bar.Label(options.Label)
	}

	return bar.Children(func() {
		scrollArea(ScrollAreaOptions{
			Orientation:    ScrollHorizontal,
			HideScrollbars: true,
			FadeEdges:      true,
			FadeSize:       20,
			Style:          []s.Attr{s.Grow(1), s.MinWidth(0)},
		}, background, func() {
			parts := ui.TabsBase(selected)
			if options.Label != "" {
				parts.List.Label(options.Label)
			}
			parts.List.BaseStyle(docTabListFace)

			if !options.NoReorder {
				parts.Reorder(func(from, to int) {
					cur := tabs.Peek()
					clamped := clampPinnedMove(cur, from, to)
					if clamped != from && clamped != from+1 {
						tabs.Set(ui.MoveItems(cur, []int{from}, clamped))
						if options.OnReorder != nil {
							options.OnReorder(from, clamped)
						}
					}
					if clamped != to {
						// TabsBase computes selected from the unclamped drop target `to`; restore actual index.
						actual := from
						if clamped != from && clamped != from+1 {
							actual = clamped
							if clamped > from {
								actual--
							}
						}
						window.Post(func() { selected.Set(actual) })
					}
				})
			}

			if !options.NoClose {
				parts.OnClose(func(i int) {
					cur := tabs.Peek()
					if i < 0 || i >= len(cur) {
						return
					}
					if cur[i].Pinned {
						prevSel := selected.Peek()
						window.Post(func() { selected.Set(prevSel) })
						return
					}
					closed := cur[i]
					if options.OnClose != nil {
						options.OnClose(i, closed)
						return
					}
					tabs.Set(slices.Delete(slices.Clone(cur), i, i+1))
				})
			}

			parts.List.Children(func() {
				ui.For(tabs, func(t DocumentTab) string { return t.Key }, func(initial DocumentTab) {
					key := initial.Key
					current := func() DocumentTab {
						for _, t := range tabs.Get() {
							if t.Key == key {
								return t
							}
						}
						return initial
					}

					tabEl := parts.Tab().Group().Label(func() string { return current().Title }).
						BaseStyle(docTabItemFace).
						Style(s.Dynamic(func() s.Attr {
							t := tokens()
							checkedBg := t.Surface
							checkedBorder := t.Border
							hoverBg := t.Surface.Alpha(.65)
							if t.Dark {
								checkedBg = t.SurfaceRaised
								checkedBorder = t.BorderStrong
								hoverBg = t.SurfaceRaised.Alpha(.55)
							}
							return s.Of(
								s.Background(s.Transparent),
								s.BorderColor(s.Transparent),
								s.TextColor(t.TextSecondary),
								s.Hover(s.Background(hoverBg), s.TextColor(t.Foreground)),
								s.Checked(
									s.Background(checkedBg),
									s.BorderColor(checkedBorder),
									s.TextColor(t.Foreground),
									t.Shadows.RestingAttr(),
								),
								s.Disabled(s.Opacity(.45), s.Cursor(s.CursorDefault)),
							)
						})).
						Disabled(func() bool { return current().Disabled })
					if initial.Tooltip != "" {
						tabEl.Tooltip(initial.Tooltip)
					}

					tabEl.Children(func() {
						if initial.Icon != nil {
							ui.Icon(func() *ui.SVG {
								if ic := current().Icon; ic != nil {
									return ic
								}
								return initial.Icon
							}).BaseStyle(s.Size(14), s.NoShrink(true)).
								Style(s.TextColor(func() s.Color { return tokens().TextMuted })).
								AccessHidden(true)
						}

						ui.Show(func() bool { return !current().Pinned }, func() {
							ui.Text(func() string { return current().Title }).
								BaseStyle(
									s.FontSize(TypeScale.SM), s.FontWeight(TypeScale.LabelWeight),
									s.SingleLine(true), s.MaxWidth(160),
								)
						})

						ui.Show(func() bool { return current().Dirty }, func() {
							ui.Box().BaseStyle(s.Size(6), s.Radius(Radii.Pill), s.NoShrink(true)).
								Style(s.Background(func() s.Color { return tokens().Tones.Sky })).
								AccessHidden(true)
						})

						if !options.NoClose {
							ui.Show(func() bool { return !current().Pinned }, func() {
								closeBtn := parts.CloseButton().Label(func() string { return closeLabel + " " + current().Title }).
									BaseStyle(shellIconButtonFace, s.Size(18), s.Radius(Radii.Pill), s.MarginLeft(2)).
									Style(s.Dynamic(func() s.Attr { return shellIconColors(tokens()) }))
								closeBtn.Children(func() {
									ui.Icon(lucide.X()).BaseStyle(s.Size(11)).AccessHidden(true)
								})
							})
						}
					})
				})
			})
		})

		if options.OnAdd != nil {
			ui.ButtonBase().Label(addLabel).
				BaseStyle(shellIconButtonFace, s.Size(28), s.Radius(Radii.Inner(Radii.Control, 4))).
				Style(s.Dynamic(func() s.Attr { return shellIconColors(tokens()) })).
				OnClick(options.OnAdd).
				Children(func() {
					ui.Icon(lucide.Plus()).BaseStyle(s.Size(15)).AccessHidden(true)
				})
		}
	})
}
