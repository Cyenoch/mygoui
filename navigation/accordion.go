package navigation

import (
	"slices"

	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AccordionVariant selects the accordion surface.
type AccordionVariant uint8

const (
	// AccordionDefault separates sections on the window background.
	AccordionDefault AccordionVariant = iota
	// AccordionSurface places the sections on a surface container.
	AccordionSurface
)

// AccordionOptions configures an accordion. Expanded is caller-owned; when it
// is nil the accordion keeps its expansion internally. Multiple allows more
// than one open section; the default is one.
type AccordionOptions struct {
	Variant       AccordionVariant
	Multiple      bool
	Expanded      *ui.Signal[[]string]
	HideSeparator bool
	Label         string
	// Items declares the sections in order.
	Items    []AccordionItemOptions
	OnChange func(key string, expanded bool)
}

// AccordionItemOptions configures one section. Key identifies it in Expanded
// and defaults to Title. Actions builds trailing header controls outside the
// disclosure toggle. Body builds the panel.
type AccordionItemOptions struct {
	Key           string
	Title         string
	Disabled      bool
	HideSeparator bool
	Actions       func()
	Body          func()
}

// Accordion builds a column of sections. Up and Down move the keyboard focus
// between headers, Home and End to the first and the last; Enter and Space
// toggle the focused section. Each header is a Tab stop, and Tab goes on
// into its actions and its open panel. The panel grows and fades, its height and
// opacity both over the shared collapsible animation, and its indicator turns
// with the same progress; reduced motion settles all of them at once.
func Accordion(o AccordionOptions) ui.Element {
	c := ui.Current()
	attrs := []s.Attr{s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true)}
	if o.Variant == AccordionSurface {
		// The surface variant is one rounded panel: its radius rounds the
		// first and last headers and clips its children, as upstream's
		// per-corner trigger rules do. The default variant draws on the page
		// with square header faces, so it is not clipped.
		radius := min(scale(theme.Space(8)), theme.RadiusScale().XXXL)
		attrs = append(attrs,
			s.Background(func() s.Color { return theme.ColorsFor(c).Surface }),
			s.TextColor(func() s.Color { return theme.ColorsFor(c).SurfaceForeground }),
			s.Radius(radius),
			s.Overflow(s.Clip),
		)
	}
	root := ui.Column().Style(attrs...).Role(ui.RoleGroup)
	if o.Label != "" {
		root.Label(o.Label)
	}
	expanded := o.Expanded
	if expanded == nil {
		expanded = ui.NewSignalFunc[[]string](nil, slices.Equal[[]string])
	}
	headers := make([]ui.Element, len(o.Items))
	enabled := func(i int) bool { return !o.Items[i].Disabled }
	root.Children(func() {
		for i := range o.Items {
			headers[i] = accordionItem(o, expanded, i, len(o.Items), o.Items[i], headers, enabled)
		}
	})
	return root
}

// accordionItem builds one section and returns its trigger element.
func accordionItem(o AccordionOptions, expanded *ui.Signal[[]string], index, count int, itemOpts AccordionItemOptions, headers []ui.Element, enabled func(int) bool) ui.Element {
	c := ui.Current()
	key := itemOpts.Key
	if key == "" {
		key = itemOpts.Title
	}
	item := ui.Column().Style(s.NoShrink(true), s.MinWidth(0)).Key(key)
	variant := o.Variant
	hide := itemOpts.HideSeparator || o.HideSeparator

	open := ui.NewSignal(slices.Contains(expanded.Peek(), key))
	ui.WatchFunc(expanded.Get, func(keys, _ []string) {
		want := slices.Contains(keys, key)
		if open.Peek() != want {
			open.Set(want)
		}
	}, slices.Equal[[]string])
	ui.Watch(open.Get, func(on, _ bool) {
		cur := expanded.Peek()
		if slices.Contains(cur, key) == on {
			return
		}
		expanded.Set(updateExpandedKey(cur, key, on, o.Multiple))
		if o.OnChange != nil {
			o.OnChange(key, on)
		}
	})

	var tr ui.Element
	var parts *ui.CollapsibleParts
	item.Children(func() {
		if index < count-1 && !hide {
			var sepAttrs []s.Attr
			if variant == AccordionSurface {
				sepAttrs = []s.Attr{
					s.Position(s.Absolute), s.Bottom(0), s.Height(hairline), s.Radius(2),
					s.InsetStart(s.Percent(3)), s.Width(s.Percent(94)),
					s.Background(func() s.Color { return theme.ColorsFor(c).SurfaceForeground.Alpha(0.06) }),
				}
			} else {
				sepAttrs = []s.Attr{
					s.Position(s.Absolute), s.Bottom(0), s.Height(hairline), s.Radius(2),
					s.InsetStart(0), s.InsetEnd(0),
					s.Background(func() s.Color { return theme.ColorsFor(c).Separator }),
				}
			}
			ui.Box().Style(sepAttrs...).Role(ui.RoleNone)
		}
		glyph := &ui.Path{}
		header := ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Padding(0))
		header.Children(func() {
			parts = ui.CollapsibleBase(open)
			tr = parts.Trigger.Style(
				s.Grow(1),
				s.Align(s.Center),
				s.Gap(scale(theme.Space(2))),
				s.Padding(scale(theme.Space(4)), 0),
			).FocusRing(false).Label(itemOpts.Title)
			tr.DrawOver(func(p *ui.Painter, r ui.Rect) {
				if tr.FocusVisible() {
					p.FocusRing(ui.Rect{X: r.X + 4, Y: r.Y + 4, W: r.W - 8, H: r.H - 8}, theme.RadiusScale().MD)
				}
			})
			ui.Effect(func() {
				_ = tr.FocusVisible()
				tr.Repaint()
			})
			chevron := ui.AnimateTo(func() float32 {
				if open.Get() {
					return 1
				}
				return 0
			}, ui.Animation{Duration: theme.Motion().Reveal, Ease: theme.Motion().Ease})
			tr.Children(func() {
				style.Text(ui.Text(itemOpts.Title), theme.SM()).Style(
					s.TextColor(func() s.Color { return theme.ColorsFor(c).Foreground }),
					s.FontWeight(theme.WeightMedium),
					s.Grow(1),
					s.SingleLine(true),
				)
				ind := ui.Box().Style(s.Width(scale(theme.IconMD)), s.Height(scale(theme.IconMD)), s.NoShrink(true))
				ui.Effect(func() {
					_ = chevron.Get()
					_ = theme.ColorsFor(c)
					ind.Repaint()
				})
				ind.Draw(func(p *ui.Painter, r ui.Rect) {
					drawChevronDown(p, glyph, r, 180*chevron.Peek(), 1.5, theme.ColorsFor(c).Muted)
				})
			})
			tr = style.Disabled(tr, itemOpts.Disabled)
			if !itemOpts.Disabled {
				rove(tr, headers, index, enabled, ui.KeyUp, ui.KeyDown)
			}
			if itemOpts.Actions != nil {
				ui.Row().Style(s.Align(s.Center), s.NoShrink(true)).Children(itemOpts.Actions)
			}
		})
		parts.Panel(func(panel ui.Element) {
			panel.Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Gap(scale(theme.Space(2))),
				s.Padding(0, 0, scale(theme.Space(4)), 0),
				s.TextColor(func() s.Color { return theme.ColorsFor(c).Muted }),
				panelTransition(),
			)
			if itemOpts.Body != nil {
				itemOpts.Body()
			}
		})
	})
	return tr
}
