package navigation

import (
	"slices"
	"strconv"

	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StatusBarTone is the face of a status bar: the neutral strip, or a warning
// or error face on the whole bar.
type StatusBarTone uint8

const (
	StatusBarNeutral StatusBarTone = iota
	StatusBarWarning
	StatusBarError
)

// StatusBarOptions configures a window's status strip. Message is the
// transient text at the leading edge: the caller sets it, and clears it when
// it no longer applies. MessageFunc and ItemsFunc supply reactive updates when
// set. Items are the permanent trailing items.
type StatusBarOptions struct {
	Message     string
	MessageFunc func() string
	Label       string
	Tone        StatusBarTone
	Items       []StatusBarItemOptions
	ItemsFunc   func() []StatusBarItemOptions
}

// StatusBarProgress is a small progress track in an item: Value runs from 0
// to 1.
type StatusBarProgress struct {
	Value         float64
	Indeterminate bool
}

// StatusBarItemOptions configures one trailing item: text, an icon, a
// progress track, or any of them. OnClick makes it a button, whose Label or
// Text names it for assistive technology and whose tooltip is Tooltip, or
// Label. Label also names an icon standing alone, before the text when there
// is one. Separator draws a short rule between groups and ignores the rest.
//
// When the bar is too narrow, the message keeps a minimum width and items
// leave in order of Priority, the lowest first and the later of equal ones
// before the earlier; a rule stays only between items that remain.
type StatusBarItemOptions struct {
	Text      string
	Icon      *ui.SVG
	Label     string
	Tooltip   string
	Progress  *StatusBarProgress
	Priority  int
	Separator bool
	OnClick   func()
}

// statusBarMessageMin is the least width of the message, before scaling.
const statusBarMessageMin = 96

// StatusBar builds a compact strip for the bottom of a window. The message
// is a status region, so assistive technology reads each change of it; the
// trailing items are one focus stop whose Left and Right arrows move among
// the pressable ones. The row measures itself from the layout of the frame
// before, so a resize settles in the next frame; meanwhile it clips what
// does not fit.
func StatusBar(o StatusBarOptions) ui.Element {
	c := ui.Current()
	faceOf := func() (face, ink s.Color, pal theme.Palette) {
		pal = theme.ColorsFor(c)
		face = pal.MutedBackground
		ink = legibleInk(pal.MutedForeground, pal.Foreground, pal.MutedBackground.Over(pal.Background))
		switch o.Tone {
		case StatusBarWarning:
			face = pal.Warning
			ink = readableOn(face)
		case StatusBarError:
			face = pal.Destructive
			ink = readableOn(face)
		}
		return face, ink, pal
	}
	pad, gap := scale(theme.Space(2)), scale(theme.Space(2))
	root := ui.Row().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.NoShrink(true),
		s.Align(s.Center),
		s.Overflow(s.Clip),
		s.Height(scale(theme.Space(6))),
		s.Padding(0, pad, 0, pad),
		s.Gap(gap),
		s.Background(func() s.Color { face, _, _ := faceOf(); return face }),
		s.TextColor(func() s.Color { _, ink, _ := faceOf(); return ink }),
		s.BorderColor(func() s.Color { return theme.ColorsFor(c).Border }),
		s.BorderWidth(hairline, 0, 0, 0),
	).Role(ui.RoleGroup)
	if o.Label != "" {
		root.Label(o.Label)
	}
	rootSize := root.Size()
	msgOf := func() string {
		if o.MessageFunc != nil {
			return o.MessageFunc()
		}
		return o.Message
	}
	itemsOf := func() []StatusBarItemOptions {
		if o.ItemsFunc != nil {
			return o.ItemsFunc()
		}
		return o.Items
	}
	var keys []string
	byKey := make(map[string]StatusBarItemOptions)
	keyed := ui.NewMemoFunc(func() []string {
		items := itemsOf()
		ks := statusBarKeys(items)
		byKey = make(map[string]StatusBarItemOptions, len(items))
		for i, k := range ks {
			byKey[k] = items[i]
		}
		keys = ks
		return ks
	}, slices.Equal[[]string])
	itemSizes := make(map[string]ui.Reader[ui.Size])
	lastWidths := make(map[string]float32)
	shownMemo := ui.NewMemoFunc(func() []bool {
		ks := keyed.Get()
		items := make([]StatusBarItemOptions, len(ks))
		widths := make([]float32, len(ks))
		for i, k := range ks {
			items[i] = byKey[k]
			if sz, ok := itemSizes[k]; ok {
				if w := sz.Get().Width; w > 0 {
					lastWidths[k] = w
				}
			}
			widths[i] = lastWidths[k]
		}
		room := rootSize.Get().Width - 2*pad - gap - theme.ScaleFor(c, statusBarMessageMin)
		return statusBarFit(items, widths, room, theme.ScaleFor(c, theme.Space(0.5)))
	}, slices.Equal[[]bool])

	root.Children(func() {
		// The region is built while empty too: a live region reads the
		// changes of an element that was already there.
		style.Text(ui.Text(msgOf), theme.XS()).Style(
			s.SingleLine(true),
			s.Grow(1),
			s.Basis(0),
			s.MinWidth(scale(statusBarMessageMin)),
		).Role(ui.RoleStatus).ContentTransition(ui.ContentTransition{})
		if o.ItemsFunc == nil && len(o.Items) == 0 {
			return
		}
		row := ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Gap(scale(theme.Space(0.5)))).FocusGroup(ui.Horizontal)
		row.Children(func() {
			ui.For(keyed, func(k string) string { return k }, func(k string) {
				it := byKey[k]
				el := buildStatusBarItem(it, faceOf, o.Tone).Key(k)
				itemSizes[k] = el.Size()
				ui.OnCleanup(func() {
					if _, exists := byKey[k]; !exists {
						delete(itemSizes, k)
						delete(lastWidths, k)
					}
				})
				hiddenFn := func() bool {
					ks := keys
					shown := shownMemo.Get()
					for idx, key := range ks {
						if key == k && idx < len(shown) && !shown[idx] {
							return true
						}
					}
					return false
				}
				el.Hidden(hiddenFn).AccessHidden(hiddenFn)
			})
		})
	})
	return root
}

// statusBarKeys is the identity of each item: its Label, else its Text, else
// its place, which a repeated identity falls back to as well.
func statusBarKeys(items []StatusBarItemOptions) []string {
	keys := make([]string, len(items))
	seen := make(map[string]bool, len(items))
	for i, it := range items {
		key := it.Label
		if key == "" {
			key = it.Text
		}
		if key == "" || seen[key] {
			key = "#" + strconv.Itoa(i)
		}
		seen[key], keys[i] = true, key
	}
	return keys
}

// statusBarFit returns which items show in room: the lowest priorities leave
// first until the rest fit, and a separator shows only between items that
// show. Every item shows while a width is still unknown.
func statusBarFit(items []StatusBarItemOptions, widths []float32, room, gap float32) []bool {
	shown := make([]bool, len(items))
	for _, w := range widths {
		if w <= 0 || room <= 0 {
			for j := range shown {
				shown[j] = true
			}
			return shown
		}
	}
	for i := range shown {
		shown[i] = true
	}
	separator := make([]bool, len(items))
	for i := range items {
		separator[i] = items[i].Separator
	}
	// order lists the items by when they leave.
	order := make([]int, 0, len(items))
	for i := range items {
		if !items[i].Separator {
			order = append(order, i)
		}
	}
	slices.SortStableFunc(order, func(a, b int) int {
		if items[a].Priority != items[b].Priority {
			return items[a].Priority - items[b].Priority
		}
		return b - a
	})
	for leaving := 0; ; leaving++ {
		settleSeparators(separator, shown)
		total, count := float32(0), 0
		for i, show := range shown {
			if show {
				total += widths[i]
				count++
			}
		}
		if total+gap*float32(count-1) <= room+0.5 || leaving == len(order) {
			return shown
		}
		shown[order[leaving]] = false
	}
}

// settleSeparators shows each separator that has a shown item before it and
// after it, with no other separator between, and hides the others. Items
// that are separators are marked in separator; the rest of shown is theirs.
func settleSeparators(separator, shown []bool) {
	lastSeparator, sawItem := -1, false
	for i := range shown {
		switch {
		case !separator[i]:
			if shown[i] {
				sawItem = true
				if lastSeparator >= 0 {
					shown[lastSeparator] = true
				}
				lastSeparator = -1
			}
		case sawItem && lastSeparator < 0:
			lastSeparator = i
			shown[i] = false
		default:
			shown[i] = false
		}
	}
}

// buildStatusBarItem builds one trailing item.
func buildStatusBarItem(o StatusBarItemOptions, faceOf func() (face, ink s.Color, pal theme.Palette), tone StatusBarTone) ui.Element {
	c := ui.Current()
	if o.Separator {
		return ui.Box().Style(
			s.Width(hairline),
			s.Height(scale(theme.Space(3))),
			s.NoShrink(true),
			s.Margin(0, scale(theme.Space(1))),
			s.Background(func() s.Color { _, ink, _ := faceOf(); return ink.Alpha(0.32) }),
		).Role(ui.RoleNone)
	}
	var item ui.Element
	itemAttrs := []s.Attr{
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Shrink(0),
		s.Gap(scale(theme.Space(1))),
		s.Height(scale(theme.Space(5))),
		s.Padding(0, scale(theme.Space(1.5))),
	}
	if o.OnClick != nil {
		item = ui.ButtonBase().FocusRing(true)
		hover := func() s.Color {
			_, ink, pal := faceOf()
			if tone != StatusBarNeutral {
				return ink.Alpha(0.18)
			}
			return pal.Accent
		}
		item.Style(
			s.Radius(theme.RadiusScale().SM),
			s.Overflow(s.Clip),
			style.DynamicBackgroundAttr(func() (s.Color, s.Color, s.Color) {
				hv := hover()
				return s.Transparent, hv, hv
			}),
		)
		if tone == StatusBarNeutral {
			item.Style(s.Dynamic(func() s.Attr {
				return s.Hover(s.TextColor(theme.ColorsFor(c).Foreground))
			}))
		}
		item.OnClick(o.OnClick)
	} else {
		item = ui.Box()
	}
	item.Style(itemAttrs...)
	// A text item is read as its text; a name is for the button, and for
	// an icon standing alone.
	switch {
	case o.Label != "" && o.Text != "":
		item.Label(o.Label + ", " + o.Text)
	case o.Label != "":
		item.Label(o.Label)
	case o.OnClick != nil:
		item.Label(o.Text)
	}
	switch {
	case o.Tooltip != "":
		item.Tooltip(o.Tooltip)
	case o.OnClick != nil && o.Label != "":
		item.Tooltip(o.Label)
	}
	item.Children(func() {
		if o.Icon != nil {
			glyph := scale(theme.IconXS)
			ui.Icon(o.Icon).Style(s.Width(glyph), s.Height(glyph), s.NoShrink(true))
		}
		if o.Text != "" {
			style.Text(ui.Text(o.Text), theme.XS()).Style(s.SingleLine(true), s.FontFeatures("tnum"))
		}
		if p := o.Progress; p != nil {
			// A toned face keeps one ink in both appearances, so the track
			// follows the ink, not the window's appearance.
			ui.Themed(func() *ui.Theme {
				onFace := *c.Theme()
				_, ink, _ := faceOf()
				onFace.Dark = ink == s.RGB(255, 255, 255) || (tone == StatusBarNeutral && onFace.Dark)
				return &onFace
			}).Style(
				s.Background(s.Transparent), s.Width(scale(64)), s.NoShrink(true),
			).Children(func() {
				mygoui.ProgressBar(mygoui.ProgressOptions{
					Value: p.Value, Max: 1, Indeterminate: p.Indeterminate, Size: mygoui.ProgressSmall,
					Color: mygoui.IndicatorDefault,
				}).Label(statusBarProgressName(o))
			})
		}
	})
	return item
}

// statusBarProgressName names a progress track by its item.
func statusBarProgressName(o StatusBarItemOptions) string {
	if o.Label != "" {
		return o.Label
	}
	return o.Text
}
