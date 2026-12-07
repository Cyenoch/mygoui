package mygoui

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AvatarSize selects a native avatar size.
type AvatarSize uint8

const (
	AvatarMedium AvatarSize = iota
	AvatarSmall
	AvatarLarge
)

// AvatarOptions configures a caller-loaded avatar. Name is the accessible
// name; Fallback overrides generated initials.
type AvatarOptions struct {
	Image     ui.ImageSource
	ImageFunc func() ui.ImageSource
	Name      string
	Fallback  string
	Size      AvatarSize
	Soft      bool
	Ring      bool
	Color     StatusColor
	Badge     func()
}

// Avatar shows an already-loaded image or initials. It never fetches.
func Avatar(o AvatarOptions) ui.Element {
	c := ui.Current()
	size, radius, ts := avatarMetrics(c, o.Size)
	bg := func() s.Color {
		t := theme.ColorsFor(c)
		if o.Soft {
			return statusColors(&t, o.Color).Soft
		}
		return t.Border
	}
	ink := func() s.Color {
		t := theme.ColorsFor(c)
		return statusColors(&t, o.Color).SoftForeground
	}
	initials := o.Fallback
	if initials == "" {
		initials = avatarInitials(o.Name)
	}
	attrs := []s.Attr{s.Width(size), s.Height(size), s.NoShrink(true), s.Radius(radius)}
	if o.Ring {
		attrs = append(attrs, s.Shadow(func() []s.BoxShadow {
			return []s.BoxShadow{{Spread: 2, Color: theme.ColorsFor(c).Background}}
		}))
	}
	imageOf := func() ui.ImageSource {
		if o.ImageFunc != nil {
			return o.ImageFunc()
		}
		return o.Image
	}
	e := ui.Box().Style(attrs...).Role(ui.RoleImage).Label(o.Name)
	e.Children(func() {
		ui.Row().Style(s.Width(size), s.Height(size), s.Align(s.Center), s.Justify(s.Center), s.Radius(radius), s.Overflow(s.Clip), s.Background(bg)).
			Children(func() {
				ui.DynamicOn(func() bool { return hasImage(imageOf()) }, func(shown bool) {
					if shown {
						ui.Image(imageOf).Fit(ui.Cover).Style(s.Width(size), s.Height(size), fadeTransition()).Key(avatarImage{}).Role(ui.RoleNone)
						return
					}
					fallback := style.Text(ui.Text(initials).Key(avatarInitialsKey{}), ts)
					fallback.Style(s.TextColor(ink), s.SingleLine(true), fadeTransition()).Role(ui.RoleNone)
				})
			})
		if o.Badge != nil {
			ui.Box().Style(s.Position(s.Absolute), s.Right(0), s.Bottom(0)).Children(o.Badge)
		}
	})
	return e
}

// avatarMetrics resolves the portrait size, circular radius and fallback type
// role. The overflow count shares them.
func avatarMetrics(c *ui.Context, size AvatarSize) (float32, float32, theme.TextStyle) {
	dip := float32(theme.HeightAvatarMD)
	switch size {
	case AvatarSmall:
		dip = theme.HeightAvatarSM
	case AvatarLarge:
		dip = theme.HeightAvatarLG
	}
	actual := theme.ScaleFor(c, dip)
	return actual, actual / 2, theme.TextStyle{Size: dip * 0.375, LineHeight: dip * 0.5, Weight: theme.WeightMedium}
}

type (
	avatarImage       struct{}
	avatarInitialsKey struct{}
)

func hasImage(source ui.ImageSource) bool {
	w, h := ui.ImageSize(source)
	return w > 0 && h > 0
}

func avatarInitials(name string) string {
	fields := strings.Fields(name)
	if len(fields) == 0 {
		return "?"
	}
	initial := func(word string) string {
		r, _ := utf8.DecodeRuneInString(word)
		if r == utf8.RuneError {
			return ""
		}
		return string(unicode.ToUpper(r))
	}
	first := initial(fields[0])
	if first == "" {
		return "?"
	}
	if len(fields) == 1 {
		return first
	}
	return first + initial(fields[len(fields)-1])
}

// AvatarGroupOptions configures an avatar stack or grid.
type AvatarGroupOptions struct {
	Size    AvatarSize
	Overlap float32
	Ring    bool
	Grid    bool
	Total   int
	Avatars []AvatarOptions
}

// AvatarGroup overlaps avatars by 30% of the group size and optionally adds
// background-colored rings. A Total above the displayed count adds overflow,
// named by the locale's MoreCount. It is a group; name it with Label.
func AvatarGroup(o AvatarGroupOptions) ui.Element {
	c := ui.Current()
	var e ui.Element
	if o.Grid {
		e = ui.Row().Style(s.Wrap(true), s.Gap(theme.Space(3)), s.Align(s.Center))
	} else {
		e = ui.Row().Style(s.Gap(0), s.Align(s.Center))
	}
	e.Role(ui.RoleGroup)
	overlap := o.Overlap
	if overlap == 0 {
		size, _, _ := avatarMetrics(c, o.Size)
		overlap = size * 0.3
	}
	e.Children(func() {
		for i := range o.Avatars {
			a := o.Avatars[i]
			if a.Size == 0 {
				a.Size = o.Size
			}
			if o.Ring && !o.Grid {
				a.Ring = true
			}
			avatar := Avatar(a)
			if !o.Grid {
				// Fills are translucent; an opaque base keeps overlaps from mixing.
				var extra []s.Attr
				extra = append(extra, s.Background(func() s.Color { return theme.ColorsFor(c).Background }))
				if i > 0 {
					extra = append(extra, s.MarginStart(-overlap))
				}
				avatar.Style(extra...)
			}
			avatar.Role(ui.RoleImage)
		}
		if o.Total > len(o.Avatars) {
			dip, radius, ts := avatarMetrics(c, o.Size)
			more := o.Total - len(o.Avatars)
			attrs := []s.Attr{
				s.Align(s.Center),
				s.Justify(s.Center),
				s.NoShrink(true),
				s.MinWidth(dip),
				s.MinHeight(dip),
				s.Padding(0, theme.Space(1.5), 0, theme.Space(1.5)),
				s.Radius(radius),
				s.Background(func() s.Color {
					t := theme.ColorsFor(c)
					return t.Default.Over(t.Background)
				}),
				s.TextColor(func() s.Color { return theme.ColorsFor(c).DefaultSoftForeground }),
			}
			if len(o.Avatars) > 0 && !o.Grid {
				attrs = append(attrs, s.MarginStart(-overlap))
			}
			if o.Ring && !o.Grid {
				attrs = append(attrs, s.Shadow(func() []s.BoxShadow {
					return []s.BoxShadow{{Spread: 2, Color: theme.ColorsFor(c).Background}}
				}))
			}
			count := ui.Row().Style(attrs...).Role(ui.RoleImage).Label(fmt.Sprintf(locale.M().MoreCount, more))
			count.Children(func() {
				style.Text(ui.Text("+"+strconv.Itoa(more)), ts).
					Style(s.SingleLine(true), s.FontFeatures("tnum")).Role(ui.RoleNone)
			})
		}
	})
	return e
}
