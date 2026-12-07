package overlay

import (
	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/content"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/navigation"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AboutLink is an action under the application's description, such as its
// website or issue tracker. Opening a URL is the caller's work.
type AboutLink struct {
	Label   string
	OnClick func()
}

// AboutSection is a titled block of text, such as credits or a licence.
type AboutSection struct {
	Title, Body string
	// Collapsible shows only the title, a disclosure closed until opened,
	// over a monospace body that scrolls when it is long: for a licence.
	Collapsible bool
}

// AboutDialogOptions describes an application. Every part is optional and
// supplied by the caller; the library reads no build or module metadata.
type AboutDialogOptions struct {
	// Icon builds the application's icon or image above its name.
	Icon                       func()
	Name, Version, Description string
	// CopyInfo is the text of the copy button beside the version, such as
	// the version, build and platform a bug report asks for; there is no
	// button without it.
	CopyInfo  string
	Links     []AboutLink
	Sections  []AboutSection
	OnDismiss func()
	Ref       *ui.Element
}

// AboutDialog presents an application's identity in a dialog while open is
// true: icon, name, version and description stay in place while the links
// and sections scroll under them.
func AboutDialog(open *ui.Signal[bool], o AboutDialogOptions) ui.Element {
	options := DialogOptions{
		Title:     o.Name,
		Width:     400,
		OnDismiss: o.OnDismiss,
		Header:    func() { aboutHeader(o) },
		Ref:       o.Ref,
	}
	if len(o.Links) > 0 || len(o.Sections) > 0 {
		options.Body = func() { aboutBody(o) }
	}
	return Dialog(open, options)
}

func aboutHeader(o AboutDialogOptions) {
	c := ui.Current()
	overlap := max(theme.Space(2)+theme.ScaleFor(c, closeButtonSize())-theme.Space(6), 0)
	identity := ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Align(s.Center),
		s.TextAlign(s.Center),
		s.Gap(theme.Space(1)),
		s.PaddingStart(overlap),
	)
	identity.Children(func() {
		if o.Icon != nil {
			ui.Box().Style(s.NoShrink(true), s.Margin(0, 0, theme.Space(2), 0)).Children(o.Icon)
		}
		if o.Name != "" {
			style.Text(ui.Text(o.Name), theme.H4()).Style(s.FontWeight(theme.WeightBold)).
				Role(ui.RoleHeading).Level(2)
		}
		if o.Version != "" || o.CopyInfo != "" {
			ui.Row().Style(s.Align(s.Center), s.Gap(theme.Space(1))).Children(func() {
				if o.Version != "" {
					style.Text(ui.Text(o.Version), theme.SM()).Style(
						s.TextColor(func() s.Color { return theme.ColorsFor(c).MutedForeground }),
					)
				}
				if o.CopyInfo != "" {
					content.CopyButton(content.CopyButtonOptions{Text: o.CopyInfo, Size: theme.ButtonExtraSmall})
				}
			})
		}
		if o.Description != "" {
			style.Text(ui.Text(o.Description), theme.SM()).Style(
				s.TextColor(func() s.Color { return theme.ColorsFor(c).MutedForeground }),
				s.Margin(theme.Space(2), 0, 0, 0),
			)
		}
	})
}

func aboutBody(o AboutDialogOptions) {
	c := ui.Current()
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.Space(4)), s.Padding(theme.Space(2), 0, 0, 0)).Children(func() {
		if len(o.Links) > 0 {
			ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Wrap(true), s.Justify(s.Center), s.Gap(theme.Space(4))).Children(func() {
				for i, link := range o.Links {
					mygoui.Link(mygoui.LinkOptions{Label: link.Label, Icon: lucide.ArrowUpRight(), OnClick: link.OnClick}).Key(i)
				}
			})
		}
		for i, section := range o.Sections {
			if section.Collapsible {
				aboutCollapsible(section).Key(i)
				continue
			}
			ui.Column().Key(i).Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.Space(1))).Children(func() {
				if section.Title != "" {
					style.Text(ui.Text(section.Title), theme.SM()).Style(s.FontWeight(theme.WeightSemibold)).
						Role(ui.RoleHeading).Level(3)
				}
				if section.Body != "" {
					style.Text(ui.Text(section.Body), theme.SM()).Style(
						s.TextColor(func() s.Color { return theme.ColorsFor(c).MutedForeground }),
					)
				}
			})
		}
	})
}

// aboutBodyMaxHeight is how tall a collapsible section's text grows before it
// scrolls.
const aboutBodyMaxHeight = 160

func aboutCollapsible(section AboutSection) ui.Element {
	c := ui.Current()
	// The disclosure pads its trigger and panel by 8 DIPs; the wrapper gives
	// that back so both line up with the sections around it.
	return ui.Column().Style(s.MinWidth(0), s.Margin(0, -theme.Space(2))).Children(func() {
		navigation.Disclosure(navigation.DisclosureOptions{
			Title: section.Title,
			Body: func() {
				ts := theme.Code()
				ts.Size, ts.LineHeight = 12, 18
				ui.ScrollView().Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.MaxHeight(theme.ScaleFor(c, aboutBodyMaxHeight)),
					s.Padding(theme.Space(3)),
					s.Radius(theme.RadiusScale().MD),
					s.Background(func() s.Color { return theme.ColorsFor(c).MutedBackground }),
				).Label(section.Title).Children(func() {
					style.Text(ui.Text(section.Body), ts).Style(
						s.TextColor(func() s.Color { return theme.ColorsFor(c).MutedForeground }),
					).Selectable()
				})
			},
		})
	})
}
