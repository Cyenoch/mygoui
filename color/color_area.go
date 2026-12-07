package color

import (
	"math"
	"strconv"

	"github.com/Cyenoch/mygoui/theme"
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ColorAreaOptions configures the two-dimensional color area. X chooses
// saturation and Y chooses brightness, in the hue kept by State.
type ColorAreaOptions struct {
	// Label names the area for assistive technology, such as "Fill color".
	Label string
	// State is the color edited and shown.
	State *ColorState
	// ShowDots overlays the subtle dot pattern.
	ShowDots bool
	Disabled bool
	// Size is the square's side in DIPs. Zero uses the 224 DIP maximum.
	Size float32
	// OnChange reports that the user picked a new color.
	OnChange func()

	// autofocus focuses the area as it appears, when the picker's panel
	// opens.
	autofocus bool
}

// ColorArea is a saturation/brightness area: a square gradient with
// a draggable thumb. Arrows move saturation and brightness by one percent, ten
// with Shift; PageUp and PageDown move brightness by ten; Home and End go to
// the extremes of saturation. Right to left, saturation grows to the left.
//
// Assistive technology reads one slider whose number is the saturation and
// whose value text holds both channels: a MyGo element exposes one range.
func ColorArea(o ColorAreaOptions) ui.Element {
	c := ui.Current()
	if c == nil || o.State == nil {
		return ui.Element{}
	}
	s := o.State
	s.init()
	size := o.Size
	if size <= 0 {
		size = 224
	}
	label := o.Label
	if label == "" {
		label = "Color area"
	}

	pressed := ui.NewSignal(false)
	var area ui.Element
	area = ui.Box().Style(
		mygostyle.Width(mygostyle.Fill),
		mygostyle.MaxWidth(size),
		mygostyle.AspectRatio(1),
		mygostyle.NoShrink(true),
		mygostyle.Radius(func() float32 { return theme.RadiusScale().XXL }),
		mygostyle.Cursor(mygostyle.CursorCrosshair),
	).Focusable().FocusRing(false).Role(ui.RoleSlider).
		Label(label).
		Range(0, 100, func() float64 {
			_ = s.watch()
			return s.Saturation() * 100
		}).
		Step(1).
		Value(func() string {
			_ = s.watch()
			return strconv.FormatInt(int64(math.Round(s.Saturation()*100)), 10) + "%, " +
				strconv.FormatInt(int64(math.Round(s.Brightness()*100)), 10) + "%"
		}).
		Disabled(o.Disabled).
		Ref(&area)
	if o.autofocus {
		area.AutoFocus()
	}

	notify := func(before mygostyle.Color) {
		if o.OnChange != nil && s.Value != before {
			o.OnChange()
		}
	}
	set := func(x, y, width, height float32) {
		rtl := c.Direction() == ui.RightToLeft
		before := s.Value
		if width > 0 {
			f := clamp(float64(x/width), 0, 1)
			if rtl {
				f = 1 - f
			}
			s.SetSaturation(f)
		}
		if height > 0 {
			s.SetBrightness(1 - float64(clamp(float64(y/height), 0, 1)))
		}
		notify(before)
	}

	area.OnPointer(func(ev ui.PointerEvent) {
		if o.Disabled {
			return
		}
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button != 0 {
				return
			}
			pressed.Set(true)
			r := area.Bounds()
			set(ev.X, ev.Y, r.W, r.H)
		case ui.PointerMove:
			if !pressed.Peek() {
				return
			}
			r := area.Bounds()
			set(ev.X, ev.Y, r.W, r.H)
		case ui.PointerRelease, ui.PointerCancel:
			pressed.Set(false)
		}
	})

	area.OnKey(func(ev ui.KeyEvent) bool {
		if o.Disabled {
			return false
		}
		step := 0.01
		if ev.Mods&ui.Shift != 0 {
			step = 0.1
		}
		before := s.Value
		less, more := ui.KeyLeft, ui.KeyRight
		if c.Direction() == ui.RightToLeft {
			less, more = more, less
		}
		switch ev.Key {
		case less:
			s.SetSaturation(s.Saturation() - step)
		case more:
			s.SetSaturation(s.Saturation() + step)
		case ui.KeyPageDown:
			s.SetBrightness(s.Brightness() - 0.1)
		case ui.KeyPageUp:
			s.SetBrightness(s.Brightness() + 0.1)
		case ui.KeyDown:
			s.SetBrightness(s.Brightness() - step)
		case ui.KeyUp:
			s.SetBrightness(s.Brightness() + step)
		case ui.KeyHome:
			s.SetSaturation(0)
		case ui.KeyEnd:
			s.SetSaturation(1)
		default:
			return false
		}
		notify(before)
		return true
	})

	white := mygostyle.RGB(255, 255, 255)
	clear := mygostyle.Transparent
	black := mygostyle.RGB(0, 0, 0)
	ui.Effect(func() {
		_ = s.watch()
		_ = c.Direction()
		area.Repaint()
	})
	area.Draw(func(p *ui.Painter, r ui.Rect) {
		radius := theme.RadiusScale().XXL
		hue := hsvColor(s.Hue(), 1, 1)
		angle := gradientAngle(false, c.Direction() == ui.RightToLeft)
		p.FillGradient(r, ui.LinearGradient{From: white, To: hue, Angle: angle}, radius)
		p.FillGradient(r, ui.LinearGradient{From: clear, To: black, Angle: 180}, radius)
		p.Border(r, mygostyle.RGBA(0, 0, 0, 0.1), 1, radius)
		if o.ShowDots {
			const gap = 8
			dot := mygostyle.RGBA(255, 255, 255, 0.2)
			p.Clip(r, radius, func() {
				for y := r.Y; y < r.Y+r.H; y += gap {
					for x := r.X; x < r.X+r.W; x += gap {
						p.Fill(ui.Rect{X: x - 1, Y: y - 1, W: 2, H: 2}, dot, 1)
					}
				}
			})
		}
	})

	area.Children(func() {
		m := theme.Motion()
		pressScale := ui.AnimateTo(func() float32 {
			if pressed.Get() && !o.Disabled {
				return theme.Effects().ThumbPressScale
			}
			return 1
		}, ui.Animation{Duration: m.State, Ease: m.Ease})

		thumb := ui.Box().Style(
			mygostyle.Position(mygostyle.Absolute),
			mygostyle.Width(1),
			mygostyle.Height(1),
			mygostyle.Scale(pressScale.Get),
			mygostyle.Left(func() mygostyle.Length {
				_ = s.watch()
				at := float32(s.Saturation() * 100)
				if c.Direction() == ui.RightToLeft {
					at = 100 - at
				}
				return mygostyle.Percent(at)
			}),
			mygostyle.Top(func() mygostyle.Length {
				_ = s.watch()
				return mygostyle.Percent(float32((1 - s.Brightness()) * 100))
			}),
		).Role(ui.RoleNone)

		ui.Effect(func() {
			_ = s.watch()
			_ = area.FocusVisible()
			thumb.Repaint()
		})
		thumb.Draw(func(p *ui.Painter, r ui.Rect) {
			thumbSize := theme.ScaleFor(c, 16)
			cx, cy := r.X+r.W/2, r.Y+r.H/2
			paintThumb(p, cx, cy, thumbSize, s.Value)
			if area.FocusVisible() {
				half := thumbSize / 2
				p.FocusRing(ui.Rect{X: cx - half, Y: cy - half, W: thumbSize, H: thumbSize}, half)
			}
		})
	})
	return area
}
