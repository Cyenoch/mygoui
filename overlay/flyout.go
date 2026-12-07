package overlay

import (
	"fmt"
	"math"
	"runtime"

	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/theme"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FlyoutOptions describes a native, independently themed flyout window.
// Exactly one of Parent and Tray is required. Width and Height are window
// DIPs and must be positive.
// Body, Header and Footer must not capture a context or element from another
// build or window. The caller owns the returned window and its state.
type FlyoutOptions struct {
	Parent        *mygo.Window
	Tray          *mygo.Tray
	Anchor        mygo.Rectangle
	Placement     mygo.Placement
	Gap           int
	Width, Height int
	Focusable     bool
	Hidden        bool
	// Dark overrides the system appearance. The caller invalidates the flyout
	// after changing the pointed-to value, as with other window-owned state.
	Dark    *bool
	Surface FlyoutSurfaceOptions
}

// FlyoutSurfaceOptions describes the popover content of a flyout.
// Header replaces the default title and description when provided.
type FlyoutSurfaceOptions struct {
	Title, Description, Label string
	Header, Body, Footer      func()
}

// NewFlyout creates a native flyout at action time, after the app is ready.
// MyGo owns window placement and dismissal; it may panic on native window
// creation failures or if called before the app is ready. WebAssembly does
// not implement native flyout placement and returns an error instead.
func NewFlyout(o FlyoutOptions) (*mygo.Window, error) {
	if runtime.GOOS == "js" {
		return nil, fmt.Errorf("overlay: native flyouts are unavailable on WebAssembly")
	}
	options, err := nativeFlyoutOptions(o)
	if err != nil {
		return nil, err
	}
	return mygo.NewFlyout(options), nil
}

func nativeFlyoutOptions(o FlyoutOptions) (mygo.FlyoutOptions, error) {
	if (o.Parent == nil) == (o.Tray == nil) {
		return mygo.FlyoutOptions{}, fmt.Errorf("overlay: flyout requires exactly one parent or tray")
	}
	if o.Width <= 0 || o.Height <= 0 {
		return mygo.FlyoutOptions{}, fmt.Errorf("overlay: flyout width and height must be positive")
	}
	switch o.Placement {
	case "", mygo.PlacementBottomStart, mygo.PlacementBottom, mygo.PlacementBottomEnd,
		mygo.PlacementTopStart, mygo.PlacementTop, mygo.PlacementTopEnd,
		mygo.PlacementRightStart, mygo.PlacementRight, mygo.PlacementRightEnd,
		mygo.PlacementLeftStart, mygo.PlacementLeft, mygo.PlacementLeftEnd:
	default:
		return mygo.FlyoutOptions{}, fmt.Errorf("overlay: unknown flyout placement %q", o.Placement)
	}
	surface := o.Surface
	return mygo.FlyoutOptions{
		Parent: o.Parent, Tray: o.Tray, Anchor: o.Anchor, Placement: o.Placement,
		Gap: o.Gap, Width: o.Width, Height: o.Height, Focusable: o.Focusable,
		Hidden: o.Hidden, Shadow: true, CornerRadius: int(math.Ceil(float64(theme.RadiusScale().LG))),
		Content: ui.View(func() {
			if o.Dark == nil {
				theme.Apply()
			} else {
				theme.ApplyMode(*o.Dark)
			}
			FlyoutSurface(surface)
		}),
	}, nil
}

// FlyoutAnchor converts committed element bounds from content DIPs to the
// parent window's DIPs, including its current UI zoom. Call during a build or
// input action; update the window with SetAnchor if the target moves.
func FlyoutAnchor(anchor ui.Element) mygo.Rectangle {
	c := ui.Current()
	r := anchor.Bounds()
	z := float64(c.Zoom())
	x := math.Floor(float64(r.X) * z)
	y := math.Floor(float64(r.Y) * z)
	right := math.Ceil(float64(r.X+r.W) * z)
	bottom := math.Ceil(float64(r.Y+r.H) * z)
	return mygo.Rectangle{X: int(x), Y: int(y), Width: int(right - x), Height: int(bottom - y)}
}

// FlyoutSurface builds a scrollable coss popover surface that fills its
// available bounds. Apply the theme at the window root before calling it.
func FlyoutSurface(o FlyoutSurfaceOptions) ui.Element {
	c := ui.Current()
	label := o.Label
	if label == "" {
		label = o.Title
	}
	panel := ui.Box().Style(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.MinWidth(0),
		s.MinHeight(0),
		s.Radius(theme.RadiusScale().LG),
		s.BorderWidth(theme.Hairline),
		s.Dynamic(func() s.Attr {
			t := theme.ColorsFor(c)
			return s.Of(s.Background(t.Popover), s.TextColor(t.PopoverForeground), s.BorderColor(t.Border))
		}),
	)
	if label != "" {
		panel.Label(label)
	}
	if o.Description != "" {
		panel.Description(o.Description)
	}
	panel.Children(func() {
		ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Padding(theme.Space(4))).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.Space(3))).Children(func() {
				if o.Header != nil || o.Title != "" || o.Description != "" {
					ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.Space(1))).Children(func() {
						if o.Header != nil {
							o.Header()
							return
						}
						if o.Title != "" {
							style.Text(ui.Text(o.Title), theme.LG()).Style(s.FontWeight(theme.WeightSemibold)).
								Role(ui.RoleHeading).Level(3)
						}
						if o.Description != "" {
							style.Text(ui.Text(o.Description), theme.SM()).Style(
								s.TextColor(func() s.Color { return theme.ColorsFor(c).MutedForeground }),
							)
						}
					})
				}
				if o.Body != nil {
					ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).Children(o.Body)
				}
				if o.Footer != nil {
					ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(theme.Space(2))).Children(o.Footer)
				}
			})
		})
	})
	return panel
}
