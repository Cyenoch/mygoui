package mygoui

import (
	"github.com/Cyenoch/mygoui/internal/busy"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LoadingOverlayOptions configures a loading cover. Visible is the caller's
// flag. Label names what is loading to assistive technology; the locale's
// Loading when empty.
type LoadingOverlayOptions struct {
	Visible     bool
	VisibleFunc func() bool
	Label       string
	// ShowLabel prints Label under the spinner, on a plate that keeps it
	// legible over the content.
	ShowLabel bool
}

// LoadingOverlay builds body in a container and, while Visible, covers it
// with a light scrim and a spinner. The covered content keeps its place and still
// shows, but takes neither the pointer nor the keyboard and loses the focus,
// which it gets back when the cover hides unless the user moved it
// meanwhile; the container is busy to assistive technology and the cover is
// a status named by Label. Size the returned container as any other.
func LoadingOverlay(o LoadingOverlayOptions, body func()) ui.Element {
	c := ui.Current()
	isVisible := func() bool {
		if o.VisibleFunc != nil {
			return o.VisibleFunc()
		}
		return o.Visible
	}
	root := ui.Column().Style(s.MinWidth(0), s.Align(s.Stretch))
	if o.VisibleFunc != nil {
		root.Busy(isVisible)
	} else {
		root.Busy(o.Visible)
	}
	shown := busy.Show(isVisible)
	label := o.Label
	if label == "" {
		label = locale.M().Loading
	}
	initVisible := ui.Untrack(isVisible)
	overlayOpen := ui.NewSignal(initVisible).OwnedWrite()
	ignoreInput := ui.NewSignal(initVisible).OwnedWrite()
	return root.Children(func() {
		content := ui.Column().Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Align(s.Stretch))
		content.Children(body)
		ui.Effect(func() {
			on := isVisible()
			if on {
				// Open the overlay before making content inert so pushLayer
				// saves any focused descendant before IgnoreInput clears it.
				overlayOpen.Set(true)
				c.Post(func() {
					if ui.Untrack(isVisible) {
						ignoreInput.Set(true)
					}
				})
			} else {
				// Restore input on content before popLayer runs so setFocus can
				// return focus to the previously focused element.
				ignoreInput.Set(false)
				c.Post(func() {
					if !ui.Untrack(isVisible) {
						overlayOpen.Set(false)
					}
				})
			}
		})
		ui.Show(overlayOpen.Get, func() {
			// An overlay notes the focus as it comes and, gone while the
			// focus is still inside it, gives it back (MyGo ui/layer.go,
			// popLayer): the focus the covered content loses returns when the
			// cover hides unless the user moved it meanwhile.
			takeFocus := ui.Untrack(content.FocusWithin)
			ui.Overlay(func() {
				trap := ui.Box().Style(s.Position(s.Absolute), s.Width(0), s.Height(0)).
					Focusable().FocusRing(false).TabStop(false)
				if takeFocus {
					trap.Focus()
				}
			})
		})
		content.IgnoreInput(ignoreInput.Get)
		ui.Show(func() bool { return isVisible() || shown.Get() > 0 }, func() {
			cover := ui.Box().Style(
				s.Position(s.Absolute),
				s.Top(0), s.Right(0), s.Bottom(0), s.Left(0),
				s.Align(s.Center), s.Justify(s.Center),
				s.Background(func() s.Color { return theme.ColorsFor(c).Background.Alpha(0.4) }),
				ui.LiveOpacity(shown),
			).Role(ui.RoleStatus).Label(label)
			// While visible the cover holds input from the first frame and only its
			// look waits; fading out it lets input through.
			cover.PassThrough(func() bool { return !isVisible() })
			cover.Children(func() {
				if !o.ShowLabel {
					Spinner(SpinnerOptions{Size: SpinnerLarge, Label: label})
					return
				}
				ui.Column().Style(
					s.MaxWidth(theme.Scale(240)),
					s.Align(s.Center),
					s.Gap(theme.Space(2)),
					s.Padding(theme.Space(4), theme.Space(6)),
					s.Radius(theme.RadiusScale().LG),
					s.Background(func() s.Color { return theme.ColorsFor(c).Background.Alpha(0.96) }),
				).Children(func() {
					Spinner(SpinnerOptions{Size: SpinnerLarge, Label: label})
					style.Text(ui.Text(label), theme.SM()).
						Style(s.TextColor(func() s.Color { return theme.ColorsFor(c).MutedForeground })).
						Role(ui.RoleNone)
				})
			})
		})
	})
}
