package mygoui

import (
	"fmt"
	"math"
	"runtime"
	"sync/atomic"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FlyoutSurfaceOptions describes a structured popover surface inside a native Flyout.
type FlyoutSurfaceOptions struct {
	Title       string
	Description string
	Label       string
	Header      func()
	Body        func()
	Footer      func()
	Style       []s.Attr
}

// FlyoutOptions configures NewFlyout / FlyoutHost.
type FlyoutOptions struct {
	Parent              *mygo.Window
	Tray                *mygo.Tray
	Anchor              mygo.Rectangle
	AnchorFunc          func() mygo.Rectangle
	Placement           mygo.Placement
	Gap                 int
	Width, Height       int
	FitContent          bool
	MinWidth, MinHeight int
	MaxWidth, MaxHeight int
	Focusable           bool
	DismissOnBlur       bool
	Hidden              bool
	Panel               bool
	Vibrancy            mygo.Vibrancy
	CornerRadius        int
	Appearance          *Appearance
	Surface             *FlyoutSurfaceOptions
	Content             mygo.Content
}

// FlyoutHost manages a native OS-level flyout or floating panel window with dynamic
// anchor repositioning before Show and configurable blur-dismissal behavior.
type FlyoutHost struct {
	window        *mygo.Window
	anchorFunc    func() mygo.Rectangle
	lastAnchor    mygo.Rectangle
	trayAnchored  bool
	dismissOnBlur atomic.Bool
	explicitClose atomic.Bool
}

// NewFlyout creates a native OS-level flyout (or floating Panel when Panel is true without Parent/Tray).
// Calling Show dynamically refreshes AnchorFunc (or Tray bounds) before presenting so hidden-at-creation
// flyouts never drift onto the primary display center across multi-monitor moves.
func NewFlyout(options FlyoutOptions) (*FlyoutHost, error) {
	if runtime.GOOS == "js" {
		return nil, fmt.Errorf("mygoui: native flyouts are unavailable on WebAssembly")
	}
	if !options.Panel && (options.Parent == nil) == (options.Tray == nil) {
		return nil, fmt.Errorf("mygoui: flyout requires exactly one of Parent or Tray (unless Panel is true)")
	}
	if !options.FitContent && (options.Width <= 0 || options.Height <= 0) {
		return nil, fmt.Errorf("mygoui: flyout Width and Height must be positive when FitContent is false")
	}
	if !isValidPlacement(options.Placement) {
		return nil, fmt.Errorf("mygoui: unknown flyout placement %q", options.Placement)
	}

	width, height := options.Width, options.Height
	if width <= 0 {
		width = 240
	}
	if height <= 0 {
		height = 200
	}
	radius := options.CornerRadius
	if radius <= 0 {
		radius = int(Radii.Control)
	}
	anchor := options.Anchor
	if options.AnchorFunc != nil {
		if latest := options.AnchorFunc(); latest != (mygo.Rectangle{}) {
			anchor = latest
		}
	}

	focusable := options.Focusable || options.DismissOnBlur
	content := options.Content
	if content == nil {
		surface := options.Surface
		appearance := options.Appearance
		content = ui.View(func() {
			if appearance != nil {
				KitProvider(appearance, func() {
					ui.Current().Root().Style(s.Background(s.Transparent))
					if surface != nil {
						FlyoutSurface(*surface)
					}
				})
				return
			}
			ui.Current().Root().Style(s.Background(s.Transparent))
			if surface != nil {
				FlyoutSurface(*surface)
			}
		})
	}

	host := &FlyoutHost{
		anchorFunc:   options.AnchorFunc,
		lastAnchor:   anchor,
		trayAnchored: options.Tray != nil,
	}
	host.dismissOnBlur.Store(options.DismissOnBlur)

	if options.Panel && options.Parent == nil && options.Tray == nil {
		win := mygo.NewWindow(mygo.WindowOptions{
			Width:             width,
			Height:            height,
			UseContentSize:    true,
			Frameless:         true,
			Transparent:       true,
			Panel:             true,
			Hidden:            options.Hidden,
			Vibrancy:          options.Vibrancy,
			CornerRadius:      radius,
			DisableResize:     true,
			DisableMinimize:   true,
			DisableMaximize:   true,
			DisableFullScreen: true,
			Content:           content,
		})
		win.OnBlur(func() {
			if host.dismissOnBlur.Load() && !host.explicitClose.Load() {
				host.Hide()
			}
		})
		host.window = win
		return host, nil
	}

	win := mygo.NewFlyout(mygo.FlyoutOptions{
		Parent:       options.Parent,
		Tray:         options.Tray,
		Anchor:       anchor,
		Placement:    options.Placement,
		Gap:          options.Gap,
		Width:        width,
		Height:       height,
		FitContent:   options.FitContent,
		MinWidth:     options.MinWidth,
		MinHeight:    options.MinHeight,
		MaxWidth:     options.MaxWidth,
		MaxHeight:    options.MaxHeight,
		Focusable:    focusable,
		Hidden:       options.Hidden,
		Shadow:       true,
		Vibrancy:     options.Vibrancy,
		CornerRadius: radius,
		Content:      content,
	})
	host.window = win
	if focusable {
		if options.Parent != nil {
			options.Parent.OnClose(func(*mygo.CloseEvent) {
				host.explicitClose.Store(true)
			})
		}
		win.OnClose(func(e *mygo.CloseEvent) {
			if host.explicitClose.Load() {
				return
			}
			e.PreventDefault()
			if host.dismissOnBlur.Load() {
				win.Hide()
			}
		})
	}
	return host, nil
}

func isValidPlacement(p mygo.Placement) bool {
	switch p {
	case "",
		mygo.PlacementBottomStart, mygo.PlacementBottom, mygo.PlacementBottomEnd,
		mygo.PlacementTopStart, mygo.PlacementTop, mygo.PlacementTopEnd,
		mygo.PlacementRightStart, mygo.PlacementRight, mygo.PlacementRightEnd,
		mygo.PlacementLeftStart, mygo.PlacementLeft, mygo.PlacementLeftEnd:
		return true
	default:
		return false
	}
}

// Window returns the underlying *mygo.Window.
func (h *FlyoutHost) Window() *mygo.Window {
	if h == nil {
		return nil
	}
	return h.window
}

// SetDismissOnBlur controls whether losing focus closes the flyout.
func (h *FlyoutHost) SetDismissOnBlur(dismiss bool) {
	if h != nil {
		h.dismissOnBlur.Store(dismiss)
	}
}

// Reposition recalculates anchor bounds and updates the flyout's screen placement.
func (h *FlyoutHost) Reposition() {
	if h == nil || h.window == nil || h.window.IsDestroyed() {
		return
	}
	if h.anchorFunc != nil {
		if latest := h.anchorFunc(); latest != (mygo.Rectangle{}) {
			h.lastAnchor = latest
			h.window.SetAnchor(latest)
			return
		}
	}
	if h.trayAnchored {
		h.window.SetAnchor(mygo.Rectangle{})
		return
	}
	if h.lastAnchor != (mygo.Rectangle{}) {
		h.window.SetAnchor(h.lastAnchor)
	}
}

// Show refreshes the anchor placement for the current display/bounds and shows the flyout.
func (h *FlyoutHost) Show() {
	if h == nil || h.window == nil || h.window.IsDestroyed() {
		return
	}
	h.explicitClose.Store(false)
	h.Reposition()
	h.window.Show()
}

// ShowInactive refreshes the anchor placement and shows the flyout without taking focus.
func (h *FlyoutHost) ShowInactive() {
	if h == nil || h.window == nil || h.window.IsDestroyed() {
		return
	}
	h.explicitClose.Store(false)
	h.Reposition()
	h.window.ShowInactive()
}

// Hide hides the flyout while keeping its window state intact.
func (h *FlyoutHost) Hide() {
	if h != nil && h.window != nil && !h.window.IsDestroyed() {
		h.window.Hide()
	}
}

// Toggle shows the flyout if hidden, or hides it if visible.
func (h *FlyoutHost) Toggle() {
	if h == nil || h.window == nil || h.window.IsDestroyed() {
		return
	}
	if h.window.IsVisible() {
		h.Hide()
		return
	}
	h.Show()
}

// Close explicitly closes the flyout regardless of DismissOnBlur.
func (h *FlyoutHost) Close() {
	if h == nil || h.window == nil || h.window.IsDestroyed() {
		return
	}
	h.explicitClose.Store(true)
	h.window.Close()
}

// FlyoutAnchor converts an element's committed Bounds from view DIPs into parent-window
// DIPs scaled by the current UI zoom factor, ready for FlyoutOptions.Anchor or SetAnchor.
func FlyoutAnchor(anchor ui.Element) mygo.Rectangle {
	if !anchor.Valid() {
		return mygo.Rectangle{}
	}
	r := anchor.Bounds()
	z := float64(max(ui.Current().Zoom(), 0.25))
	x := math.Floor(float64(r.X) * z)
	y := math.Floor(float64(r.Y) * z)
	right := math.Ceil(float64(r.X+r.W) * z)
	bottom := math.Ceil(float64(r.Y+r.H) * z)
	return mygo.Rectangle{
		X:      int(x),
		Y:      int(y),
		Width:  max(0, int(right-x)),
		Height: max(0, int(bottom-y)),
	}
}

// FlyoutSurface builds a uiarc-aligned elevated popover panel for native flyouts,
// automatically adapting to Vibrancy when active.
func FlyoutSurface(options FlyoutSurfaceOptions) ui.Element {
	tokens := CurrentTokens()
	vibrant := ui.Current().Vibrancy()
	label := options.Label
	if label == "" {
		label = options.Title
	}
	background := func() s.Color {
		if vibrant.Get() {
			return s.Transparent
		}
		return tokens().SurfaceRaised
	}
	panel := ui.Column().BaseStyle(
		s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0),
		s.Radius(Radii.Control), s.BorderWidth(1), s.Overflow(s.Clip),
	).Style(s.Dynamic(func() s.Attr {
		t := tokens()
		return s.Of(s.Background(background()), s.BorderColor(t.Border), s.TextColor(t.Foreground))
	})).Style(options.Style...)
	if label != "" {
		panel.Label(label)
	}
	if options.Description != "" {
		panel.Description(options.Description)
	}
	return panel.Children(func() {
		scrollArea(ScrollAreaOptions{
			FadeEdges: true,
			Style:     []s.Attr{s.Grow(1), s.Width(s.Fill), s.MinHeight(0)},
		}, background, func() {
			ui.Column().BaseStyle(s.Width(s.Fill), s.Padding(16), s.Gap(12), s.MinWidth(0)).Children(func() {
				if options.Header != nil || options.Title != "" || options.Description != "" {
					ui.Column().BaseStyle(s.Gap(4), s.MinWidth(0)).Children(func() {
						if options.Header != nil {
							options.Header()
							return
						}
						if options.Title != "" {
							ui.Text(options.Title).BaseStyle(s.FontSize(TypeScale.Base), s.FontWeight(TypeScale.HeadingWeight)).
								Style(s.TextColor(func() s.Color { return tokens().Foreground })).
								Role(ui.RoleHeading).Level(3)
						}
						if options.Description != "" {
							ui.Text(options.Description).BaseStyle(s.FontSize(TypeScale.SM)).
								Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
						}
					})
				}
				if options.Body != nil {
					ui.Column().BaseStyle(s.Width(s.Fill), s.MinWidth(0)).Children(options.Body)
				}
				if options.Footer != nil {
					ui.Row().BaseStyle(choiceRow, s.Width(s.Fill), s.Justify(s.End), s.Gap(8)).Children(options.Footer)
				}
			})
		})
	})
}
