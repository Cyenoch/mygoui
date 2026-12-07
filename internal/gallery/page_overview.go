package gallery

import (
	"fmt"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/form"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/theme"
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func init() {
	RegisterPage(Page{
		ID:          "overview",
		Title:       "Overview",
		Description: "MyGo UI component reference, with live examples and native additions.",
		Group:       "Overview",
		Order:       1,
		Build:       buildOverview,
	})
}

// PagesURL is where the browser build of the gallery is published.
const PagesURL = "https://cyenoch.github.io/mygoui/"

// installCommand adds the library to a module.
const installCommand = "go get github.com/Cyenoch/mygoui"

// galleryDownload is one published build of the gallery. File names are
// stable across releases, so the latest release always resolves them.
type galleryDownload struct {
	Platform, Detail, File string
	Icon                   func() *ui.SVG
}

var galleryDownloads = []galleryDownload{
	{"macOS", "Apple silicon · DMG", "mygoui-gallery-macos-arm64.dmg", lucide.Apple},
	{"Windows", "x64 · EXE", "mygoui-gallery-windows-amd64.exe", lucide.Monitor},
	{"Linux", "x64 · tar.gz", "mygoui-gallery-linux-amd64.tar.gz", lucide.Terminal},
	{"Web", "Opens in the browser", "", lucide.Globe},
}

// URL is the download address of d, or the browser build for Web.
func (d galleryDownload) URL() string {
	if d.File == "" {
		return PagesURL
	}
	return RepositoryURL + "/releases/latest/download/" + d.File
}

type overviewState struct {
	InstallCopied copyFeedback
	Email         *ui.Signal[string]
	Remember      *ui.Signal[bool]
	Notify        *ui.Signal[bool]
}

func (st *overviewState) ensure() {
	if st.Email == nil {
		st.Email = ui.NewSignal("")
	}
	if st.Remember == nil {
		st.Remember = ui.NewSignal(false)
	}
	if st.Notify == nil {
		st.Notify = ui.NewSignal(false)
	}
}

// buildOverview is the gallery's home: what the library is, a live sample,
// what it offers, the catalog and how to get the gallery.
func buildOverview(s *State) ui.Element {
	st := StateOf[overviewState](s, "overview")
	st.ensure()
	groups := s.overviewGroups.of("", func() []pageGroup { return overviewGroups(Pages()) })
	return ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(theme.Scale(theme.Space64))).
		Children(func() {
			ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(theme.Scale(theme.Space40))).Children(func() {
				overviewHero(s, st, groups)
				overviewShowcase(s, st)
			})
			overviewStats(s, groups)
			overviewSection("Built for native apps", func() { overviewFeatures(s) })
			overviewSection("Components", func() { overviewGroupGrid(s, groups) })
			overviewSection("Get the gallery", func() { overviewDownloads(s) })
			overviewFooter()
		})
}

// overviewCompactBelow is the content width under which the home page
// stacks its rows and uses the smaller display size.
const overviewCompactBelow = 560

func componentCount(groups []pageGroup) int {
	count := 0
	for _, group := range groups {
		count += len(group.pages)
	}
	return count
}

// overviewHero is the centered opening: status pill, display headline, the
// two main actions and the install command, over a grid that fades out
// around it.
func overviewHero(s *State, st *overviewState, groups []pageGroup) {
	c := ui.Current()
	heroTier := func() int {
		width := overviewWidth(s)
		switch {
		case width < theme.Scale(overviewCompactBelow):
			return 0
		case width >= theme.Scale(900):
			return 2
		default:
			return 1
		}
	}
	cell := theme.Scale(48)
	hero := ui.Column().Style(
		mygostyle.Width(mygostyle.Fill),
		mygostyle.MinWidth(0),
		mygostyle.Align(mygostyle.Center),
		mygostyle.Gap(theme.Scale(theme.Space20)),
		mygostyle.Dynamic(func() mygostyle.Attr {
			top := theme.Scale(theme.Space64)
			switch heroTier() {
			case 0:
				top = theme.Scale(theme.Space24)
			case 2:
				top = theme.Scale(96)
			}
			return mygostyle.Padding(top, 0, theme.Scale(theme.Space8), 0)
		}),
	)
	hero.Draw(func(p *ui.Painter, r ui.Rect) {
		t := theme.ColorsFor(c)
		line := t.Border.Alpha(0.7)
		for x := r.X + r.W/2 - cell/2; x > r.X; x -= cell {
			p.Line(x, r.Y, x, r.Y+r.H, theme.Hairline, line)
			mirror := 2*(r.X+r.W/2) - x
			p.Line(mirror, r.Y, mirror, r.Y+r.H, theme.Hairline, line)
		}
		for y := r.Y + cell/2; y < r.Y+r.H; y += cell {
			p.Line(r.X, y, r.X+r.W, y, theme.Hairline, line)
		}
		clear := t.Background
		clear.A = 0
		p.FillRadialGradient(r, ui.RadialGradient{
			Radius: max(r.W, r.H) * 0.55,
			Stops: []ui.GradientStop{
				{Color: t.Background, At: 0}, {Color: clear, At: 0.45}, {Color: t.Background, At: 1},
			},
		}, 0)
	})
	hero.Children(func() {
		pill := theme.XS()
		pill.Weight = theme.WeightMedium
		ui.Row().Style(
			mygostyle.Align(mygostyle.Center),
			mygostyle.Gap(theme.Space8),
			mygostyle.Padding(theme.Space4, theme.Space12, theme.Space4, theme.Space10),
			mygostyle.Radius(theme.Scale(999)),
			mygostyle.Background(func() mygostyle.Color { return theme.ColorsFor(c).Background }),
			mygostyle.BorderWidth(theme.Hairline),
			mygostyle.BorderColor(func() mygostyle.Color { return theme.ColorsFor(c).Border }),
		).Children(func() {
			dot := theme.Scale(6)
			ui.Box().Style(
				mygostyle.Width(dot),
				mygostyle.Height(dot),
				mygostyle.Radius(dot),
				mygostyle.Background(func() mygostyle.Color { return theme.ColorsFor(c).Success }),
			)
			style.Text(ui.Textf("MyGo 0.11 · %d components", componentCount(groups)), pill).Style(
				mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).MutedForeground }),
				mygostyle.SingleLine(true),
			)
		})
		display := theme.H1()
		display.Size, display.LineHeight = 60, 64
		style.Text(ui.Text("MyGo UI, native in Go"), display).Style(
			mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).Foreground }),
			mygostyle.TextAlign(mygostyle.Center),
			mygostyle.Dynamic(func() mygostyle.Attr {
				sz, lh := float32(60), float32(64)
				switch heroTier() {
				case 0:
					sz, lh = 40, 44
				case 2:
					sz, lh = 76, 80
				}
				scale := theme.TextScaleFor(c)
				return mygostyle.Of(
					mygostyle.FontSize(sz*scale),
					mygostyle.FixedLineHeight(lh*scale),
				)
			}),
		).Role(ui.RoleHeading)
		lead := theme.Base()
		lead.Size, lead.LineHeight = 18, 28
		style.Text(ui.Text("Accessible desktop and web components, built on MyGo."), lead).Style(
			mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).MutedForeground }),
			mygostyle.TextAlign(mygostyle.Center),
			mygostyle.MaxWidth(theme.Scale(520)),
		)
		ui.Row().Style(mygostyle.Wrap(true), mygostyle.Justify(mygostyle.Center), mygostyle.Gap(theme.Space8), mygostyle.Padding(theme.Space8, 0, 0, 0)).Children(func() {
			mygoui.Button(mygoui.ButtonOptions{
				Label: "Browse components", EndIcon: lucide.ArrowRight(), Size: theme.ButtonLarge,
				OnClick: func() {
					if page, ok := pageFor("button"); ok {
						selectPage(s, page)
					}
				},
			})
			mygoui.Button(mygoui.ButtonOptions{
				Label: "Customize", Icon: lucide.Palette(), Variant: mygoui.ButtonOutline, Size: theme.ButtonLarge,
				OnClick: func() { s.AppearanceOpen.Set(true) },
			})
		})
		commandBar(&st.InstallCopied, "Install command", "Copy install command", installCommand).
			Style(mygostyle.MaxWidth(theme.Scale(400)))
	})
}

// overviewStats states the catalog in numbers taken from the registered
// pages and published builds.
func overviewStats(s *State, groups []pageGroup) {
	c := ui.Current()
	stats := [...]struct{ value, label string }{
		{fmt.Sprint(componentCount(groups)), "Components"},
		{fmt.Sprint(len(groups)), "Families"},
		{fmt.Sprint(len(galleryDownloads)), "Platforms"},
		{"MIT", "License"},
	}
	colsFn := func() int {
		if overviewWidth(s) < theme.Scale(overviewCompactBelow) {
			return 2
		}
		return len(stats)
	}
	cellWidthFn := func() mygostyle.Length {
		return mygostyle.Px(overviewWidth(s) / float32(colsFn()))
	}
	ui.Row().Style(
		mygostyle.Width(mygostyle.Fill),
		mygostyle.MinWidth(0),
		mygostyle.Wrap(true),
		mygostyle.BorderColor(func() mygostyle.Color { return theme.ColorsFor(c).Border }),
		mygostyle.BorderWidth(theme.Hairline, 0, theme.Hairline, 0),
	).Children(func() {
		for i, stat := range stats {
			cell := ui.Column().Key(stat.label).Style(
				mygostyle.Width(cellWidthFn),
				mygostyle.NoShrink(true),
				mygostyle.Gap(theme.Space4),
				mygostyle.Padding(theme.Scale(theme.Space24), theme.Scale(theme.Space16)),
				mygostyle.BorderColor(func() mygostyle.Color { return theme.ColorsFor(c).Border }),
				mygostyle.Dynamic(func() mygostyle.Attr {
					cols := colsFn()
					left, top := float32(0), float32(0)
					if i%cols > 0 {
						left = theme.Hairline
					}
					if i >= cols {
						top = theme.Hairline
					}
					return mygostyle.BorderWidth(top, 0, 0, left)
				}),
			)
			cell.Children(func() {
				mygoui.Typography(stat.value, mygoui.TypographyOptions{Type: theme.TypeH2})
				mygoui.Typography(stat.label, mygoui.TypographyOptions{Type: theme.TypeBodySM, Muted: true})
			})
		}
	})
}

var overviewFeatureList = [...]struct {
	icon        func() *ui.SVG
	title, text string
}{
	{lucide.MousePointerClick, "Native controls", "Focus, selection and text editing come from MyGo on macOS, Windows, Linux and the web."},
	{lucide.Braces, "Typed Go API", "Options are plain structs, and state stays in your code."},
	{lucide.Accessibility, "Accessible", "Built on native roles, names and keyboard navigation."},
	{lucide.Palette, "Themeable", "Light and dark palettes, accent and radius from one token set."},
}

// overviewFeatures says what the library is built on, two to a row.
func overviewFeatures(s *State) {
	c := ui.Current()
	cardWidthFn := func() mygostyle.Length {
		_, cw := overviewColumns(overviewWidth(s), 280, 2)
		return mygostyle.Px(cw)
	}
	ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Wrap(true), mygostyle.Gap(theme.Scale(theme.Space12)), mygostyle.Align(mygostyle.Stretch)).Children(func() {
		for _, feature := range overviewFeatureList {
			ui.Row().Key(feature.title).Style(
				mygostyle.Width(cardWidthFn),
				mygostyle.NoShrink(true),
				mygostyle.Align(mygostyle.Start),
				mygostyle.Gap(theme.Scale(theme.Space16)),
				mygostyle.Padding(theme.Scale(theme.Space20)),
				mygostyle.Radius(func() float32 { _ = theme.Version(); return theme.RadiusScale().XL }),
				mygostyle.Background(func() mygostyle.Color { return theme.ColorsFor(c).Card }),
				mygostyle.BorderWidth(theme.Hairline),
				mygostyle.BorderColor(func() mygostyle.Color { return theme.ColorsFor(c).Border }),
			).Children(func() {
				box, icon := theme.Scale(36), theme.Scale(theme.IconMD)
				ui.Row().Style(
					mygostyle.Width(box),
					mygostyle.Height(box),
					mygostyle.NoShrink(true),
					mygostyle.Align(mygostyle.Center),
					mygostyle.Justify(mygostyle.Center),
					mygostyle.Radius(func() float32 { _ = theme.Version(); return theme.RadiusScale().LG }),
					mygostyle.Background(func() mygostyle.Color { return theme.ColorsFor(c).MutedBackground }),
				).Children(func() {
					ui.Icon(feature.icon()).Style(mygostyle.Width(icon), mygostyle.Height(icon))
				})
				ui.Column().Style(mygostyle.Grow(1), mygostyle.Basis(0), mygostyle.MinWidth(0), mygostyle.Gap(theme.Space4)).Children(func() {
					mygoui.Typography(feature.title, mygoui.TypographyOptions{Type: theme.TypeH6})
					mygoui.Typography(feature.text, mygoui.TypographyOptions{Type: theme.TypeBodySM, Muted: true})
				})
			})
		}
	})
}

// overviewSection is a titled block of the home page.
func overviewSection(title string, body func()) {
	ui.Column().Key(title).Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(theme.Scale(theme.Space20))).Children(func() {
		mygoui.Typography(title, mygoui.TypographyOptions{Type: theme.TypeH3})
		body()
	})
}

// overviewColumns fits up to max cards of at least minWidth DIPs in width.
func overviewColumns(width, minWidth float32, most int) (int, float32) {
	gap := theme.Scale(theme.Space12)
	cols := most
	for cols > 1 && (width-float32(cols-1)*gap)/float32(cols) < theme.Scale(minWidth) {
		cols--
	}
	return cols, (width - float32(cols-1)*gap) / float32(cols)
}

func overviewDownloads(s *State) {
	c := ui.Current()
	cardWidthFn := func() float32 {
		_, cw := overviewColumns(overviewWidth(s), 160, len(galleryDownloads))
		return cw
	}
	ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Wrap(true), mygostyle.Gap(theme.Scale(theme.Space12))).Children(func() {
		for _, d := range galleryDownloads {
			trailing := lucide.Download()
			label := "Download for " + d.Platform
			if d.File == "" {
				trailing, label = lucide.ExternalLink(), "Open in the browser"
			}
			actionCard(d.Platform, label, cardWidthFn, func() { c.OpenURL(d.URL()) }, func() {
				icon := theme.Scale(theme.IconMD)
				ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(theme.Space12), mygostyle.Align(mygostyle.Center)).Children(func() {
					ui.Icon(d.Icon()).Style(mygostyle.Width(icon), mygostyle.Height(icon), mygostyle.NoShrink(true))
					ui.Column().Style(mygostyle.Grow(1), mygostyle.Basis(0), mygostyle.MinWidth(0), mygostyle.Gap(theme.Space2)).Children(func() {
						mygoui.Typography(d.Platform, mygoui.TypographyOptions{Type: theme.TypeH6, Truncate: true})
						mygoui.Typography(d.Detail, mygoui.TypographyOptions{
							Type: theme.TypeBodyXS, Muted: true, Truncate: true,
						})
					})
					ui.Icon(trailing).Style(
						mygostyle.Width(icon),
						mygostyle.Height(icon),
						mygostyle.NoShrink(true),
						mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).MutedForeground }),
					)
				})
			})
		}
	})
}

// overviewShowcase is a stage of working library components.
func overviewShowcase(s *State, st *overviewState) {
	c := ui.Current()
	pad := theme.Scale(theme.Space12)
	cardWidthFn := func() float32 {
		w := overviewWidth(s) - 2*(pad+theme.Hairline)
		cols, cw := overviewColumns(w, 280, 2)
		if cols == 1 {
			return w
		}
		return cw
	}
	stage := ui.Column().Style(
		mygostyle.Width(mygostyle.Fill),
		mygostyle.MinWidth(0),
		mygostyle.Padding(pad),
		mygostyle.Gap(theme.Scale(theme.Space12)),
		mygostyle.Radius(func() float32 { _ = theme.Version(); return theme.RadiusScale().XL + pad }),
		mygostyle.Background(func() mygostyle.Color { return theme.ColorsFor(c).BackgroundSecondary }),
		mygostyle.BorderWidth(theme.Hairline),
		mygostyle.BorderColor(func() mygostyle.Color { return theme.ColorsFor(c).Border }),
	).Label("Live preview")
	stage.Children(func() {
		overviewShowcaseCards(st, cardWidthFn)
		overviewShowcaseStrip()
	})
}

// overviewShowcaseStrip lines up the action and status variants.
func overviewShowcaseStrip() {
	c := ui.Current()
	ui.Row().Style(
		mygostyle.Width(mygostyle.Fill),
		mygostyle.MinWidth(0),
		mygostyle.Wrap(true),
		mygostyle.Align(mygostyle.Center),
		mygostyle.Gap(theme.Space8),
		mygostyle.Padding(theme.Scale(theme.Space16), theme.Scale(theme.Space24)),
		mygostyle.Radius(func() float32 { _ = theme.Version(); return theme.RadiusScale().XL }),
		mygostyle.Background(func() mygostyle.Color { return theme.ColorsFor(c).Card }),
		mygostyle.BorderWidth(theme.Hairline),
		mygostyle.BorderColor(func() mygostyle.Color { return theme.ColorsFor(c).Border }),
	).Label("Variants preview").Children(func() {
		for _, button := range [...]struct {
			label   string
			variant mygoui.ButtonVariant
		}{
			{"Default", mygoui.ButtonPrimary}, {"Secondary", mygoui.ButtonSecondary},
			{"Outline", mygoui.ButtonOutline}, {"Ghost", mygoui.ButtonGhost},
			{"Destructive", mygoui.ButtonDanger},
		} {
			mygoui.Button(mygoui.ButtonOptions{
				Label: button.label, Variant: button.variant, Size: theme.ButtonSmall,
			}).Key(button.label)
		}
		ui.Row().Style(mygostyle.Grow(1))
		mygoui.Badge(mygoui.BadgeOptions{Label: "Stable", Variant: mygoui.BadgeSuccess})
		mygoui.Badge(mygoui.BadgeOptions{Label: "Beta", Variant: mygoui.BadgeOutline})
	})
}

func overviewShowcaseCards(st *overviewState, cardWidthFn func() float32) {
	cardWidthAttr := mygostyle.Width(func() mygostyle.Length { return mygostyle.Px(cardWidthFn()) })
	ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Wrap(true), mygostyle.Gap(theme.Scale(theme.Space12)), mygostyle.Align(mygostyle.Stretch)).Children(func() {
		ui.Column().Key("account").Style(cardWidthAttr, mygostyle.NoShrink(true)).Children(func() {
			mygoui.Card(mygoui.CardOptions{Label: "Account preview"}, func() {
				mygoui.CardHeader(func() {
					mygoui.CardTitle("Create an account")
					mygoui.CardDescription("Native fields, focus and validation.")
				})
				mygoui.CardContent(func() {
					ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(theme.Space16)).Children(func() {
						form.Input(st.Email, form.InputOptions{
							Label: "Email", Placeholder: "you@example.com", FullWidth: true,
						})
						form.Checkbox(form.CheckboxOptions{Label: "Remember me", Checked: st.Remember})
					})
				}).Style(mygostyle.Grow(1))
				mygoui.CardFooter(func() {
					mygoui.Button(mygoui.ButtonOptions{Label: "Create account"})
					mygoui.Button(mygoui.ButtonOptions{Label: "Cancel", Variant: mygoui.ButtonGhost})
				})
			}).Style(mygostyle.Grow(1))
		})
		ui.Column().Key("status").Style(cardWidthAttr, mygostyle.NoShrink(true)).Children(func() {
			mygoui.Card(mygoui.CardOptions{Label: "Status preview"}, func() {
				mygoui.CardHeader(func() {
					mygoui.CardTitle("Deployment")
					mygoui.CardDescription("Status, progress and settings.")
				})
				mygoui.CardContent(func() {
					ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(theme.Space16)).Children(func() {
						ui.Row().Style(mygostyle.Wrap(true), mygostyle.Gap(theme.Space8)).Children(func() {
							mygoui.Badge(mygoui.BadgeOptions{Label: "Live", Variant: mygoui.BadgeSuccess})
							mygoui.Badge(mygoui.BadgeOptions{Label: "v0.1.0", Variant: mygoui.BadgeOutline})
						})
						mygoui.ProgressBar(mygoui.ProgressOptions{
							Label: "Upload", Value: 64, Max: 100, ShowOutput: true,
						})
						form.Switch(form.SwitchOptions{On: st.Notify, Label: "Email me on failure"})
					})
				}).Style(mygostyle.Grow(1))
				mygoui.CardFooter(func() {
					mygoui.Button(mygoui.ButtonOptions{Label: "View logs", Variant: mygoui.ButtonOutline})
				})
			}).Style(mygostyle.Grow(1))
		})
	})
}

func overviewFooter() {
	c := ui.Current()
	ui.Row().Style(
		mygostyle.Width(mygostyle.Fill),
		mygostyle.Wrap(true),
		mygostyle.Gap(theme.Space8),
		mygostyle.Align(mygostyle.Center),
		mygostyle.Padding(theme.Space24, 0, 0, 0),
		mygostyle.BorderColor(func() mygostyle.Color { return theme.ColorsFor(c).Border }),
		mygostyle.BorderWidth(theme.Hairline, 0, 0, 0),
	).Children(func() {
		mygoui.Typography("MIT licensed. Design from coss ui.", mygoui.TypographyOptions{
			Type: theme.TypeBodyXS, Muted: true,
		}).Style(mygostyle.Grow(1))
		mygoui.Link(mygoui.LinkOptions{
			Label: "Source", Icon: lucide.ExternalLink(),
			OnClick: func() { c.OpenURL(RepositoryURL) },
		})
	})
}

// overviewGroups returns the navigation groups except Overview, in the same
// order as the sidebar.
func overviewGroups(all []Page) []pageGroup {
	var groups []pageGroup
	for _, group := range pageGroups(filterPagesInOrder(all)) {
		if group.name == "Overview" {
			continue
		}
		groups = append(groups, group)
	}
	return groups
}

// overviewGroupGrid gives each component family one navigation target.
func overviewGroupGrid(s *State, groups []pageGroup) {
	c := ui.Current()
	cardWidthFn := func() float32 {
		_, cw := overviewColumns(overviewWidth(s), 200, 3)
		return cw
	}
	ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Wrap(true), mygostyle.Gap(theme.Scale(theme.Space12)), mygostyle.Align(mygostyle.Start)).Children(func() {
		for _, group := range groups {
			count := fmt.Sprintf("%d components", len(group.pages))
			if len(group.pages) == 1 {
				count = "1 component"
			}
			actionCard(group.name, "Browse "+group.name, cardWidthFn, func() { selectPage(s, group.pages[0]) }, func() {
				ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Align(mygostyle.Center), mygostyle.Gap(theme.Space12)).Children(func() {
					if glyph := groupIcons[group.name]; glyph != nil {
						tile, size := theme.Scale(36), theme.Scale(theme.IconMD)
						ui.Row().Style(
							mygostyle.Width(tile),
							mygostyle.Height(tile),
							mygostyle.NoShrink(true),
							mygostyle.Justify(mygostyle.Center),
							mygostyle.Align(mygostyle.Center),
							mygostyle.Radius(func() float32 { _ = theme.Version(); return theme.RadiusScale().LG }),
							mygostyle.Background(func() mygostyle.Color { return theme.ColorsFor(c).MutedBackground }),
						).Children(func() {
							ui.Icon(glyph()).Style(mygostyle.Width(size), mygostyle.Height(size))
						})
					}
					ui.Column().Style(mygostyle.Grow(1), mygostyle.Basis(0), mygostyle.MinWidth(0), mygostyle.Gap(theme.Space4)).Children(func() {
						mygoui.Typography(group.name, mygoui.TypographyOptions{Type: theme.TypeH6, Truncate: true})
						mygoui.Typography(count, mygoui.TypographyOptions{Type: theme.TypeBodyXS, Muted: true})
					})
					icon := theme.Scale(theme.IconSM)
					ui.Icon(lucide.ArrowRight()).Style(
						mygostyle.Width(icon),
						mygostyle.Height(icon),
						mygostyle.NoShrink(true),
						mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).MutedForeground }),
					)
				})
			})
		}
	})
}

// actionCard is a bordered card that is one native button.
func actionCard(key, label string, widthFn func() float32, onClick, body func()) {
	c := ui.Current()
	card := ui.ButtonBase().Key(key).Style(
		mygostyle.Width(func() mygostyle.Length { return mygostyle.Px(widthFn()) }),
		mygostyle.NoShrink(true),
		mygostyle.Padding(theme.Scale(theme.Space16)),
		mygostyle.Radius(func() float32 { _ = theme.Version(); return theme.RadiusScale().XL }),
		mygostyle.Overflow(mygostyle.Clip),
		mygostyle.Justify(mygostyle.Start),
		mygostyle.Align(mygostyle.Center),
		mygostyle.BorderWidth(theme.Hairline),
		mygostyle.BorderColor(func() mygostyle.Color { return theme.ColorsFor(c).Border }),
		style.DynamicBackgroundAttr(func() (mygostyle.Color, mygostyle.Color, mygostyle.Color) {
			t := theme.ColorsFor(c)
			return t.Card, t.Accent, t.Accent
		}),
	).FocusRing(true).Label(label)
	card.Children(body)
	card.OnClick(onClick)
}
