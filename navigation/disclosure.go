package navigation

import (
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/theme"
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DisclosureOptions configures a single disclosure. Open is caller-owned and
// persists the expansion; the disclosure keeps it internally when nil. Body
// builds the content shown while open. Actions builds optional trailing
// header controls outside the trigger.
type DisclosureOptions struct {
	Key      string
	Title    string
	Open     *ui.Signal[bool]
	Disabled bool
	Actions  func()
	Body     func()
}

// Disclosure builds a header trigger over a panel that grows and fades into
// view over the shared collapsible animation. Enter and Space toggle it while
// focused; reduced motion snaps it open and closed.
func Disclosure(o DisclosureOptions) ui.Element {
	el, _ := disclosure(o, nil, 0, nil)
	return el
}

func disclosure(o DisclosureOptions, opens []*ui.Signal[bool], index int, headers []ui.Element) (ui.Element, ui.Element) {
	c := ui.Current()
	root := ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.NoShrink(true))
	if o.Key != "" {
		root.Key(o.Key)
	}
	open := o.Open
	if open == nil {
		open = ui.NewSignal(false)
	}
	if index < len(opens) {
		opens[index] = open
	}
	var tr ui.Element
	var parts *ui.CollapsibleParts
	root.Children(func() {
		glyph := &ui.Path{}
		header := ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Align(mygostyle.Center), mygostyle.NoShrink(true))
		header.Children(func() {
			parts = ui.CollapsibleBase(open)
			tr = parts.Trigger.Style(
				mygostyle.Grow(1),
				mygostyle.Align(mygostyle.Center),
				mygostyle.Gap(scale(theme.Space(2))),
				mygostyle.Padding(scale(theme.Space(1)), scale(theme.Space(2))),
				mygostyle.Radius(theme.RadiusScale().MD),
			).FocusRing(true).Label(o.Title)
			chevron := ui.AnimateTo(func() float32 {
				if open.Get() {
					return 1
				}
				return 0
			}, ui.Animation{Duration: theme.Motion().Reveal, Ease: theme.Motion().Ease})
			tr.Children(func() {
				style.Text(ui.Text(o.Title), theme.SM()).Style(
					mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).Foreground }),
					mygostyle.FontWeight(theme.WeightMedium),
					mygostyle.Grow(1),
					mygostyle.SingleLine(true),
				)
				ind := ui.Box().Style(mygostyle.Width(scale(theme.IconMD)), mygostyle.Height(scale(theme.IconMD)), mygostyle.NoShrink(true))
				ui.Effect(func() {
					_ = chevron.Get()
					_ = theme.ColorsFor(c)
					ind.Repaint()
				})
				ind.Draw(func(p *ui.Painter, r ui.Rect) {
					drawChevronDown(p, glyph, r, 180*chevron.Peek(), 1.5, theme.ColorsFor(c).Foreground)
				})
			})
			tr = style.Disabled(tr, o.Disabled)
			if o.Actions != nil {
				ui.Row().Style(mygostyle.Align(mygostyle.Center), mygostyle.NoShrink(true)).Children(o.Actions)
			}
		})
		parts.Panel(func(panel ui.Element) {
			panel.Style(
				mygostyle.Width(mygostyle.Fill),
				mygostyle.MinWidth(0),
				mygostyle.Padding(scale(theme.Space(2))),
				mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).Muted }),
				panelTransition(),
			)
			if o.Body != nil {
				o.Body()
			}
		})
	})
	return root, tr
}

// DisclosureGroupOptions configures a group of disclosures. Multiple allows
// more than one open at a time; each disclosure keeps its own caller-owned
// Open. Items declares the disclosures in order.
type DisclosureGroupOptions struct {
	Multiple bool
	Label    string
	Items    []DisclosureOptions
}

// DisclosureGroup builds a column of disclosures and, in single mode, closes
// the others when one opens. Up and Down move the focus between the
// triggers, Home and End to the first and the last; each stays a Tab stop. Expansion stays in the *ui.Signal[bool] each disclosure
// was given.
func DisclosureGroup(o DisclosureGroupOptions) ui.Element {
	root := ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.NoShrink(true)).Role(ui.RoleGroup)
	if o.Label != "" {
		root.Label(o.Label)
	}
	headers := make([]ui.Element, len(o.Items))
	opens := make([]*ui.Signal[bool], len(o.Items))
	enabled := func(i int) bool { return !o.Items[i].Disabled }
	root.Children(func() {
		for i := range o.Items {
			_, tr := disclosure(o.Items[i], opens, i, headers)
			headers[i] = tr
			if !o.Items[i].Disabled {
				rove(tr, headers, i, enabled, ui.KeyUp, ui.KeyDown)
			}
		}
	})
	if !o.Multiple {
		keep := -1
		for i, sig := range opens {
			if sig != nil && sig.Peek() {
				keep = i
			}
		}
		if keep >= 0 && opens[keep] != nil {
			ui.Watch(func() int {
				_ = opens[keep].Get()
				return keep
			}, func(_, _ int) {
				for i, sig := range opens {
					if i != keep && sig != nil && sig.Peek() {
						sig.Set(false)
					}
				}
			})
		}
		for i, sig := range opens {
			if sig == nil || o.Items[i].Disabled {
				continue
			}
			idx := i
			ui.Watch(sig.Get, func(on, _ bool) {
				if !on {
					return
				}
				for j, other := range opens {
					if j != idx && other != nil && other.Peek() {
						other.Set(false)
					}
				}
			})
		}
	}
	return root
}
