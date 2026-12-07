package gallery

import (
	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/layout"
	"github.com/Cyenoch/mygoui/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	docsSidebarWidth = 260
	docsMaxWidth     = 1000
	landingMaxWidth  = 1120
	docsCompactBelow = layout.CompactWidth
	docsIndexWidth   = 208
	// docsIndexAbove is the width beside the sidebar from which a component
	// page keeps its index next to the content.
	docsIndexAbove = 900
)

func docsCompactFor(c *ui.Context) bool {
	return c.Size().Get().Width < theme.ScaleFor(c, docsCompactBelow)
}

func docsPadding() float32 { return docsPaddingFor(ui.Current()) }

func docsPaddingFor(c *ui.Context) float32 {
	if docsCompactFor(c) {
		return theme.ScaleFor(c, theme.Space16)
	}
	return theme.ScaleFor(c, theme.Space32)
}

// isLanding reports whether the landing page is showing. It owns the whole
// window: no sidebar, a wider centered column and its own title bar.
func isLanding(s *State) bool {
	page, ok := currentPage(s)
	return ok && page.ID == "overview"
}

// sidebarShownFor reports whether the sidebar sits beside the content.
func sidebarShownFor(c *ui.Context, s *State) bool {
	return !docsCompactFor(c) && !s.SidebarClosed.Get() && !isLanding(s)
}

// docsAreaWidthFor is the width right of the sidebar. A sidebar folding away
// has not given its room up yet: the area is then what was laid out last.
func docsAreaWidthFor(c *ui.Context, s *State) float32 {
	width := c.Size().Get().Width
	if sidebarShownFor(c, s) {
		width -= theme.ScaleFor(c, docsSidebarWidth)
	}
	if laid := s.areaLaid.Get(); laid > 0 && laid < width {
		return laid
	}
	return width
}

// indexedPageFor is the component page whose index shows beside the content.
func indexedPageFor(c *ui.Context, s *State) (ComponentPage, bool) {
	if docsAreaWidthFor(c, s) < theme.ScaleFor(c, docsIndexAbove) {
		return ComponentPage{}, false
	}
	page, ok := currentPage(s)
	if !ok {
		return ComponentPage{}, false
	}
	return componentPage(page.ID)
}

func docsContentWidthFor(c *ui.Context, s *State) float32 {
	width := docsAreaWidthFor(c, s)
	if _, ok := indexedPageFor(c, s); ok {
		width -= theme.ScaleFor(c, docsIndexWidth)
	}
	return max(0, min(theme.ScaleFor(c, docsMaxWidth), width)-2*docsPaddingFor(c))
}

func pageWidth(s *State) float32 { return docsContentWidthFor(ui.Current(), s) }

func pageWidthFor(c *ui.Context, s *State) float32 { return docsContentWidthFor(c, s) }

// overviewWidth is the landing page's centered column.
func overviewWidth(_ *State) float32 {
	c := ui.Current()
	width := c.Size().Get().Width
	return max(0, min(theme.Scale(landingMaxWidth), width)-2*docsPaddingFor(c))
}

// docsPageColumn is the page itself: title, description and content, all on
// the content column's left edge.
func docsPageColumn(s *State) {
	c := ui.Current()
	ui.DynamicOn(func() string {
		if page, ok := currentPage(s); ok {
			return page.ID
		}
		return ""
	}, func(id string) {
		page, ok := pageFor(id)
		if !ok {
			page, ok = currentPage(s)
		}
		maxWidth := float32(docsMaxWidth)
		if ok && page.ID == "overview" {
			maxWidth = landingMaxWidth
		}
		// The column sits in the middle of the room between the sidebar and
		// the page index, as the coss docs do, not against the sidebar.
		ui.Column().Ref(&s.docRoot).Style(
			style.Width(style.Fill),
			style.MinWidth(0),
			style.MaxWidth(theme.ScaleFor(c, maxWidth)),
			style.AlignSelf(style.Center),
			style.Dynamic(func() style.Attr {
				pad := docsPaddingFor(c)
				return style.Padding(pad, pad, theme.ScaleFor(c, theme.Space64), pad)
			}),
			style.Gap(theme.ScaleFor(c, theme.Space24)),
		).Children(func() {
			if !ok {
				mygoui.EmptyState(mygoui.EmptyStateOptions{Title: "No components found"})
				return
			}
			if page.ID != "overview" {
				ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.Space8)).Children(func() {
					mygoui.Typography(page.Title, mygoui.TypographyOptions{Type: theme.TypeH2})
					if page.Description != "" {
						mygoui.Typography(page.Description, mygoui.TypographyOptions{
							Type: theme.TypeBody, Muted: true,
						})
					}
				})
			}
			ui.Column().Key(page.ID).Style(style.Width(style.Fill), style.MinWidth(0)).Children(func() {
				page.Build(s)
			})
		})
	})
}
