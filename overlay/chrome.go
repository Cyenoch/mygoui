package overlay

import (
	"math"
	"time"

	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	"github.com/egoist/mygo/plugins/glass"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ModalBackdrop selects how a modal shades the content behind it. The zero
// value dims and blurs the background.
type ModalBackdrop uint8

const (
	// ModalBackdropBlur dims and blurs what is behind the overlay with a
	// 4 DIP Gaussian standard deviation.
	ModalBackdropBlur ModalBackdrop = iota
	// ModalBackdropOpaque dims what is behind the overlay without blur.
	ModalBackdropOpaque
	// ModalBackdropTransparent leaves what is behind visible and undimmed.
	ModalBackdropTransparent
)

// paintBackdrop applies a backdrop variant to back. The caller keeps
// the layout (centering, padding, orientation) so Modal, Drawer, Dialog and
// BottomSheet share one paint contract.
func paintBackdrop(back ui.Element, variant ModalBackdrop) ui.Element {
	c := ui.Current()
	switch variant {
	case ModalBackdropTransparent:
		return back
	case ModalBackdropOpaque:
		return back.Style(s.Background(func() s.Color { return theme.ColorsFor(c).Backdrop }))
	default:
		// Material replaces the background, so the dim is painted over the
		// blur with the element's paint callback.
		back = back.Material(glass.Blur{Radius: theme.Effects().BackdropBlur})
		return back.Draw(func(p *ui.Painter, r ui.Rect) {
			p.Fill(r, theme.ColorsFor(c).Backdrop, 0)
		})
	}
}

// innerCorners returns the radii inside a hairline border of a panel
// rounded by outer.
func innerCorners(outer [4]float32) [4]float32 {
	for i, r := range outer {
		outer[i] = max(0, r-theme.Hairline)
	}
	return outer
}

// overlayRadius is the COSS dialog radius.
func overlayRadius() float32 {
	return theme.RadiusScale().XXL
}

// panelElevation adds the overlay shadow, or the hairline inset ring dark
// panels use instead of a shadow.
func shadowAttr(shadows []theme.Shadow) s.Attr {
	bs := style.BoxShadows(shadows)
	if len(bs) == 0 {
		return s.Attr{}
	}
	return s.Shadow(bs[0], bs[1:]...)
}

func panelElevation(e ui.Element) ui.Element {
	c := ui.Current()
	return e.Style(s.Dynamic(func() s.Attr {
		return shadowAttr(theme.OverlayShadows(c.Theme().Dark))
	}))
}

// chrome describes the common scrollable dialog content: heading, body,
// footer and close button.
type chrome struct {
	title, description   string
	header, body, footer func()
	bodyLabel            string
	icon                 func()
	hideClose            bool
	onClose              func()
	centerHeader         func() bool

	titleStyle       theme.TextStyle
	descriptionStyle theme.TextStyle
	padding          float32
	headerGap        float32
	headerBody       float32
	bodyFooter       float32
	closeInset       float32
	headingLevel     int
	maxHeight        func() float32
	fillHeight       bool
	onFixedOverflow  func()
	// flush hands the whole panel to body: no padding, header, footer,
	// close button or scrolling.
	flush bool
	// corners returns the panel's radii inside its border: top left, top
	// right, bottom right, bottom left.
	corners func() [4]float32
}

// fillPanel builds p's sections inside the already styled panel element.
// Header and body exist only when they have content, so sibling spacing
// applies without empty gaps.
func fillPanel(e ui.Element, p chrome) {
	c := ui.Current()
	if p.flush {
		e.Style(s.Direction(s.Vertical), s.MinWidth(0)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0)).Children(p.body)
		})
		return
	}
	winSize := c.Size()
	padding := p.padding
	if padding == 0 {
		padding = theme.Space(6)
	}
	headerGap := p.headerGap
	if headerGap == 0 {
		headerGap = theme.Space(3)
	}
	headerBody := p.headerBody
	if headerBody == 0 {
		headerBody = theme.Space(2)
	}
	bodyFooter := p.bodyFooter
	if bodyFooter == 0 {
		bodyFooter = padding
	}
	closeInset := p.closeInset
	if closeInset == 0 {
		closeInset = theme.Space(2)
	}
	level := p.headingLevel
	if level == 0 {
		level = 2
	}
	hasHeader := p.header != nil || p.title != "" || p.description != "" || p.icon != nil
	hasBody := p.body != nil
	hasFooter := p.footer != nil
	hasClose := p.onClose != nil && !p.hideClose

	cornersAt := func() [4]float32 {
		if p.corners != nil {
			return p.corners()
		}
		return [4]float32{}
	}

	e.Style(s.Direction(s.Vertical), s.MinWidth(0))
	e.Children(func() {
		// The viewport, not the panel, clips to the rounded corners. A
		// square clip inside a rounded one is cut with a mask that MyGo's
		// GPU renderers rasterize on the CPU in every frame the panel
		// moves, as in each frame of an exit copy.
		viewport := ui.ScrollView().Style(
			s.Width(s.Fill),
			s.Grow(1),
			s.MinHeight(0),
			s.Dynamic(func() s.Attr {
				k := cornersAt()
				return s.Radius(k[0], k[1], k[2], k[3])
			}),
		)
		if k := cornersAt(); max(k[0], k[1]) > 0 || max(k[2], k[3]) > 0 {
			viewport.ScrollbarInsets(s.Pad(max(k[0], k[1]), 0, max(k[2], k[3])))
		}
		var headerEl, footerEl ui.Element
		var hdrSize, ftrSize ui.Reader[ui.Size]
		viewport.Children(func() {
			content := ui.Column().Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Padding(padding),
				s.NoShrink(true),
			)
			content.Children(func() {
				if hasHeader {
					h := ui.Column().Ref(&headerEl).Style(
						s.Width(s.Fill),
						s.MinWidth(0),
						s.NoShrink(true),
						s.Gap(headerGap),
						s.Dynamic(func() s.Attr {
							var attrs []s.Attr
							if p.centerHeader != nil && p.centerHeader() {
								attrs = append(attrs, s.TextAlign(s.Center))
							}
							if hasBody {
								attrs = append(attrs, s.Margin(0, 0, headerBody, 0))
							} else if hasFooter {
								gap := bodyFooter
								if winSize.Get().Width < 640 {
									gap = theme.Space(4)
								}
								attrs = append(attrs, s.Margin(0, 0, gap, 0))
							}
							if hasClose {
								if overlap := closeInset + theme.ScaleFor(c, closeButtonSize()) - padding; overlap > 0 {
									attrs = append(attrs, s.PaddingEnd(overlap))
								}
							}
							return s.Of(attrs...)
						}),
					)
					h.Children(func() {
						if p.header != nil {
							p.header()
							return
						}
						if p.icon != nil {
							p.icon()
						}
						if p.title != "" {
							style.Text(ui.Text(p.title), p.titleStyle).Style(
								s.FontWeight(theme.WeightBold),
								s.TextColor(func() s.Color { return theme.ColorsFor(c).PopoverForeground }),
							).Role(ui.RoleHeading).Level(level)
						}
						if p.description != "" {
							style.Text(ui.Text(p.description), p.descriptionStyle).Style(
								s.TextColor(func() s.Color { return theme.ColorsFor(c).MutedForeground }),
							)
						}
					})
				}
				if hasBody {
					// Leave room for a child's focus ring inside the scroll clip.
					margin := s.Margin(0, -bodyBleed, 0, -bodyBleed)
					if hasFooter {
						margin = s.Margin(0, -bodyBleed, bodyFooter, -bodyBleed)
					}
					b := ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Padding(bodyBleed), margin)
					if p.bodyLabel != "" {
						b.Label(p.bodyLabel)
					}
					b.Children(p.body)
				}
				if hasFooter {
					f := ui.Row().Ref(&footerEl).Style(
						s.Justify(s.End),
						s.Align(s.Center),
						s.Gap(theme.Space(2)),
						s.NoShrink(true),
						s.AlignSelf(s.Stretch),
						s.Margin(s.AutoMargin, -padding, -padding, -padding),
						s.Padding(theme.Space(4), theme.Space(6)),
						s.BorderWidth(theme.Hairline, 0, 0, 0),
						s.Dynamic(func() s.Attr {
							t := theme.ColorsFor(c)
							k := cornersAt()
							attrs := []s.Attr{
								s.Radius(0, 0, k[2], k[3]),
								s.Background(t.MutedBackground.Alpha(0.72)),
								s.BorderColor(t.Border),
							}
							if winSize.Get().Width < 640 {
								attrs = append(attrs, s.Direction(s.Vertical), s.Reverse(true), s.Align(s.Stretch))
							}
							return s.Of(attrs...)
						}),
					)
					f.Children(p.footer)
				}
			})
			if headerEl.Valid() {
				hdrSize = headerEl.Size()
			}
			if footerEl.Valid() {
				ftrSize = footerEl.Size()
			}
			overflowFixed := ui.NewMemo(func() float32 {
				if p.maxHeight == nil {
					return 0
				}
				height := max(0, p.maxHeight()-2*theme.Hairline)
				if height <= 0 {
					return 0
				}
				var hdrH, ftrH float32
				if hdrSize != nil {
					hdrH = hdrSize.Get().Height
				}
				if ftrSize != nil {
					ftrH = ftrSize.Get().Height
				}
				fixed := hdrH
				if hasHeader {
					if hasBody {
						fixed += headerBody
					} else if hasFooter {
						gap := bodyFooter
						if winSize.Get().Width < 640 {
							gap = theme.Space(4)
						}
						fixed += gap
					}
				}
				fixed += ftrH
				if hasBody && hasFooter {
					fixed += bodyFooter
				}
				fixed += 2 * padding
				if hasFooter {
					fixed -= padding
				}
				if fixed <= height {
					return 0
				}
				return fixed
			})
			if p.onFixedOverflow != nil {
				var cancelReveal func()
				ui.OnCleanup(func() {
					if cancelReveal != nil {
						cancelReveal()
					}
				})
				ui.Watch(overflowFixed.Get, func(v, _ float32) {
					if cancelReveal != nil {
						cancelReveal()
						cancelReveal = nil
					}
					if v > 0 {
						cancelReveal = c.After(32*time.Millisecond, p.onFixedOverflow)
					}
				})
			}
			content.Style(s.Dynamic(func() s.Attr {
				if p.maxHeight == nil {
					return s.Attr{}
				}
				height := max(0, p.maxHeight()-2*theme.Hairline)
				if height <= 0 {
					return s.Attr{}
				}
				attrs := []s.Attr{s.MaxHeight(height)}
				if fixed := overflowFixed.Get(); fixed > 0 {
					attrs = append(attrs, s.MinHeight(fixed))
				}
				if p.fillHeight {
					attrs = append(attrs, s.Height(height))
				}
				return s.Of(attrs...)
			}))
		})
		if hasClose {
			mygoui.CloseButton(mygoui.CloseButtonOptions{
				Label:   locale.M().Close,
				OnClick: p.onClose,
			}).Style(s.Position(s.Absolute), s.Top(closeInset), s.InsetEnd(closeInset))
		}
	})
}

// dialogViewport positions the default dialogs in a three-row desktop grid,
// or against the bottom on narrow windows, and returns reactive available bounds.
func dialogViewport(back, panel ui.Element, size ui.Reader[ui.Size]) (availW, availH func() float32) {
	back.Style(
		s.Columns(s.Repeat(1, s.Fr(1))),
		s.JustifyItems(s.Center),
		s.Align(s.Stretch),
		s.Dynamic(func() s.Attr {
			if size.Get().Width < 640 {
				return s.Of(s.Rows(s.Tracks(s.Fr(1), s.FitContent())), s.Padding(theme.Space(12), 0, 0, 0))
			}
			return s.Of(s.Rows(s.Tracks(s.Fr(1), s.FitContent(), s.Fr(3))), s.Padding(theme.Space(4)))
		}),
	)
	panel.Style(s.RowStart(2))
	availW = func() float32 {
		w := size.Get().Width
		if w < 640 {
			return max(w, 0)
		}
		return max(w-2*theme.Space(4), 0)
	}
	availH = func() float32 {
		sz := size.Get()
		if sz.Width < 640 {
			return max(sz.Height-theme.Space(12), 0)
		}
		return max(sz.Height-2*theme.Space(4), 0)
	}
	return availW, availH
}

// softPair returns a soft surface and its foreground for a status.
func softPair(c *ui.Context, status mygoui.StatusColor) (bg, fg s.Color) {
	t := theme.ColorsFor(c)
	if status == mygoui.ColorDefault {
		return t.Default, t.Foreground
	}
	p := mygoui.StatusColors(status)
	return p.Soft, p.SoftForeground
}

// statusIcon builds a 40 DIP status medallion with a 20 DIP glyph.
func statusIcon(status mygoui.StatusColor, glyph *ui.SVG) func() {
	return func() {
		c := ui.Current()
		box := ui.Box().Style(
			s.Width(theme.Space(10)),
			s.Height(theme.Space(10)),
			s.NoShrink(true),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Radius(overlayRadius()),
			s.Dynamic(func() s.Attr {
				bg, fg := softPair(c, status)
				return s.Of(s.Background(bg), s.TextColor(fg))
			}),
		)
		box.Children(func() {
			iconSz := theme.ScaleFor(c, theme.IconLG)
			ui.Icon(glyph).Style(s.Width(iconSz), s.Height(iconSz), s.NoShrink(true))
		})
	}
}

// resolveSide resolves the effective placement side.
func resolveSide(p mygoui.Placement, fallback mygoui.Side) mygoui.Side {
	if p.Side == mygoui.SideAuto {
		return fallback
	}
	return p.Side
}

// The optional overlay arrow is 12 DIPs wide and 6 DIPs tall, its base on the
// panel's edge facing the anchor, as OverlayArrow places the 12×12 art whose
// filled bezier (M0 0C5.48 8 6.5 8 12 0Z) is 12 wide and 6 tall.
const (
	arrowWidth  = 12
	arrowHeight = 6

	// bodyBleed keeps focus rings inside the scroll viewport.
	bodyBleed = 3
)

// closeButtonSize is mygoui.CloseButton's box, which the header reserves
// room for.
func closeButtonSize() float32 { return theme.Space(6) }

// paintArrow draws the arrow outside the panel's edge facing the
// anchor, along the edge at along of its length, where arrowAlong puts the
// anchor's center. The panel must not Clip, or the protruding part disappears.
//
// The painter fills rectangles, not paths: the bezier's outline is drawn as a
// square turned 45° with rounded corners, clipped to the arrow's half of it,
// which leaves the same 12 DIP base and 6 DIP rounded tip.
func paintArrow(p *ui.Painter, r ui.Rect, side mygoui.Side, fill s.Color, along float32) {
	paintArrowShape(p, r, side, fill, along, 0)
}

// paintOutlinedArrow draws paintArrow's arrow with the panel's hairline
// around its two sides, and takes the panel's own hairline off its base so
// the arrow reads as part of the panel. Without the outline an arrow on a
// light surface has the fill of the page behind it and disappears.
func paintOutlinedArrow(p *ui.Painter, r ui.Rect, side mygoui.Side, fill, border s.Color, along float32) {
	paintArrowShape(p, r, side, border, along, theme.Hairline)
	paintArrowShape(p, r, side, fill, along, 0)
	half := float32(arrowWidth) / 2
	var seam ui.Rect
	switch side {
	case mygoui.SideTop:
		seam = ui.Rect{X: r.X + r.W*along - half, Y: r.Y + r.H - theme.Hairline, W: arrowWidth, H: theme.Hairline}
	case mygoui.SideLeft:
		seam = ui.Rect{X: r.X + r.W - theme.Hairline, Y: r.Y + r.H*along - half, W: theme.Hairline, H: arrowWidth}
	case mygoui.SideRight:
		seam = ui.Rect{X: r.X, Y: r.Y + r.H*along - half, W: theme.Hairline, H: arrowWidth}
	default:
		seam = ui.Rect{X: r.X + r.W*along - half, Y: r.Y, W: arrowWidth, H: theme.Hairline}
	}
	p.Fill(seam, fill, 0)
}

// paintArrowShape fills the arrow, grown outward by grow on its sides and
// tip.
func paintArrowShape(p *ui.Painter, r ui.Rect, side mygoui.Side, fill s.Color, along, grow float32) {
	half := float32(arrowWidth) / 2
	height := arrowHeight + grow
	var band ui.Rect
	var cx, cy float32
	switch side {
	case mygoui.SideTop:
		cx, cy = r.X+r.W*along, r.Y+r.H
		band = ui.Rect{X: cx - half - grow, Y: cy, W: arrowWidth + 2*grow, H: height}
	case mygoui.SideLeft:
		cx, cy = r.X+r.W, r.Y+r.H*along
		band = ui.Rect{X: cx, Y: cy - half - grow, W: height, H: arrowWidth + 2*grow}
	case mygoui.SideRight:
		cx, cy = r.X, r.Y+r.H*along
		band = ui.Rect{X: cx - height, Y: cy - half - grow, W: height, H: arrowWidth + 2*grow}
	default:
		cx, cy = r.X+r.W*along, r.Y
		band = ui.Rect{X: cx - half - grow, Y: cy - height, W: arrowWidth + 2*grow, H: height}
	}
	// The square's diagonal is the arrow's width, so its apex is the tip.
	side2 := half*0.70711 + grow
	p.Clip(band, 0, func() {
		p.Transform(ui.Rotation(45).Around(cx, cy), func() {
			p.Fill(ui.Rect{X: cx - side2, Y: cy - side2, W: 2 * side2, H: 2 * side2}, fill, 1.6+grow)
		})
	})
}

// arrowAlong returns where along the edge the arrow points, as a fraction of
// its length: the anchor's center, kept half an arrow plus a DIP inside
// either end.
func arrowAlong(panel, anchor ui.Element, side mygoui.Side) float32 {
	const middle = 0.5
	pr, ar := panel.LayoutBounds(), anchor.LayoutBounds()
	vertical := side == mygoui.SideTop || side == mygoui.SideBottom
	size, center, start := pr.W, ar.X+ar.W/2, pr.X
	if !vertical {
		size, center, start = pr.H, ar.Y+ar.H/2, pr.Y
	}
	if size <= 0 || ar.W <= 0 || ar.H <= 0 {
		return middle
	}
	margin := (arrowWidth/2 + 1) / size
	if margin >= middle {
		return middle
	}
	return min(1-margin, max(margin, (center-start)/size))
}

func sideFromUI(side ui.Side, fallback mygoui.Side) mygoui.Side {
	switch side {
	case ui.SideTop:
		return mygoui.SideTop
	case ui.SideBottom:
		return mygoui.SideBottom
	case ui.SideLeft:
		return mygoui.SideLeft
	case ui.SideRight:
		return mygoui.SideRight
	default:
		return fallback
	}
}

// arrowSide returns the side the panel settled on, using MyGo's attached
// placement when available and falling back to layout bounds otherwise.
func arrowSide(panel, anchor ui.Element, want mygoui.Side) mygoui.Side {
	if pl := panel.AttachedPlacement(); pl.Side != 0 {
		return sideFromUI(pl.Side, want)
	}
	pr, ar := panel.LayoutBounds(), anchor.LayoutBounds()
	if pr.W <= 0 || pr.H <= 0 || ar.W <= 0 || ar.H <= 0 {
		return want
	}
	best, gap := want, float32(math.Inf(1))
	consider := func(side mygoui.Side, d float32) {
		if d = float32(math.Abs(float64(d))); d < gap {
			best, gap = side, d
		}
	}
	consider(mygoui.SideBottom, pr.Y-(ar.Y+ar.H))
	consider(mygoui.SideTop, ar.Y-(pr.Y+pr.H))
	consider(mygoui.SideRight, pr.X-(ar.X+ar.W))
	consider(mygoui.SideLeft, ar.X-(pr.X+pr.W))
	return best
}
