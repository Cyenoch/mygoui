package mygoui

import (
	"strconv"
	"strings"

	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/theme"
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NumberFlipOptions configures a value whose digits roll when it changes.
type NumberFlipOptions struct {
	// Value is shown as given: the caller formats separators, signs and
	// units. A change rolls the digits that differ and fades the rest.
	Value     string
	ValueFunc func() string
	// Style is the text role of the value; the zero value is theme.H2.
	Style theme.TextStyle
	// Color is the ink; the zero value is the foreground.
	Color mygostyle.Color
	// Label is the accessible name; Value when empty.
	Label string
}

// NumberFlip shows a value that rolls its digits to a new one: columns are
// matched from the end, a digit slides out and in over 300 ms in the
// direction of the change, and other characters crossfade. Reduced motion
// crossfades only. At rest it is plain text. Assistive technology reads the
// whole value once.
func NumberFlip(o NumberFlipOptions) ui.Element {
	c := ui.Current()
	text := o.Style
	if text == (theme.TextStyle{}) {
		text = theme.H2()
	}
	ink := func() mygostyle.Color {
		if o.Color.A != 0 {
			return o.Color
		}
		return theme.ColorsFor(c).Foreground
	}
	getValue := func() string {
		if o.ValueFunc != nil {
			return o.ValueFunc()
		}
		return o.Value
	}
	name := func() string {
		if o.Label != "" {
			return o.Label
		}
		return getValue()
	}

	root := ui.Row().Style(mygostyle.MinWidth(0)).Role(ui.RoleText)
	if o.Label != "" {
		root.Label(o.Label)
	} else {
		root.Label(name)
	}

	initial := getValue()
	shown := ui.NewSignal(initial)
	prev := ui.NewSignal(initial)
	rising := ui.NewSignal(true)
	m := theme.Motion()
	anim := ui.Animation{Duration: m.Roll, Ease: m.Ease, NonMotion: true}
	roll := ui.NewAnimated(1, anim)
	ui.Watch(getValue, func(next, _ string) {
		if next == shown.Peek() {
			return
		}
		prev.Set(shown.Peek())
		shown.Set(next)
		rising.Set(numberFlipRising(prev.Peek(), next))
		roll.Jump(0)
		roll.Animate(1, anim)
	})
	rolling := ui.NewMemo(func() bool { return roll.Get() < 1 })

	glyph := func(str string) ui.Element {
		return style.Text(ui.Text(str), text).Style(mygostyle.TextColor(ink), mygostyle.FontFeatures("tnum")).AccessHidden(true)
	}
	return root.Children(func() {
		ui.Show(rolling, func() {
			ui.Dynamic(func() {
				progress := roll.Get
				reduced, line := theme.ReduceMotionFor(c), text.LineHeight*theme.TextScaleFor(c)
				pRunes, qRunes := []rune(prev.Get()), []rune(shown.Get())
				up := rising.Get()
				n := max(len(pRunes), len(qRunes))
				for col := range n {
					p, pok := runeFromEnd(pRunes, n-1-col)
					q, qok := runeFromEnd(qRunes, n-1-col)
					switch {
					case pok && qok && p == q:
						glyph(string(q))
					case !qok:
						glyph(string(p)).Style(ui.LiveOpacity(func() float32 { return 1 - progress() }))
					case !pok:
						glyph(string(q)).Style(ui.LiveOpacity(progress))
					default:
						animateRoll := isDigit(p) && isDigit(q) && !reduced
						numberFlipSlot(glyph, line, p, q, progress, up, animateRoll)
					}
				}
			})
		}, func() {
			ui.Dynamic(func() {
				glyph(shown.Get()).Style(mygostyle.MinWidth(0), mygostyle.SingleLine(true)).Selectable()
			})
		})
	})
}

// numberFlipSlot changes one column. A rolling digit stacks the two glyphs
// in a box one line high that clips them, and slides the stack by a line; any
// other change crossfades the arriving glyph over the leaving one.
func numberFlipSlot(glyph func(string) ui.Element, line float32, from, to rune, progress func() float32, rising, roll bool) {
	if !roll {
		ui.Box().Children(func() {
			glyph(string(to)).Style(ui.LiveOpacity(progress))
			glyph(string(from)).Style(
				mygostyle.Position(mygostyle.Absolute),
				mygostyle.Top(0),
				mygostyle.Left(0),
				ui.LiveOpacity(func() float32 { return 1 - progress() }),
			)
		})
		return
	}
	first, second := from, to
	offset := func() float32 { return -progress() * line }
	if !rising {
		first, second = to, from
		offset = func() float32 { return -(1 - progress()) * line }
	}
	ui.Box().Style(mygostyle.Overflow(mygostyle.ClipY), mygostyle.Height(line)).Children(func() {
		ui.Column().Style(mygostyle.Y(offset)).Children(func() {
			for _, r := range [...]rune{first, second} {
				opacity := progress
				if r == from {
					opacity = func() float32 { return 1 - progress() }
				}
				glyph(string(r)).Style(mygostyle.NoShrink(true), ui.LiveOpacity(opacity))
			}
		})
	})
}

func runeFromEnd(s []rune, i int) (rune, bool) {
	if i >= len(s) {
		return 0, false
	}
	return s[len(s)-1-i], true
}

func isDigit(r rune) bool { return r >= '0' && r <= '9' }

// numberFlipRising reports whether to is the larger number, reading digits,
// a sign and a decimal point; values that are not numbers roll up.
func numberFlipRising(from, to string) bool {
	a, aok := numberFlipParse(from)
	b, bok := numberFlipParse(to)
	return !aok || !bok || b >= a
}

func numberFlipParse(s string) (float64, bool) {
	s = strings.Map(func(r rune) rune {
		if isDigit(r) || r == '.' || r == '-' {
			return r
		}
		return -1
	}, s)
	f, err := strconv.ParseFloat(s, 64)
	return f, err == nil
}
