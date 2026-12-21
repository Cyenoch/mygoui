package gallery

import (
	"slices"

	kit "github.com/Cyenoch/mygoui/uiarc"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func idKey(k string) string { return k }

// galleryKeyedView remounts its subtree only when key() changes, replacing
// deeply nested ui.Show matrices without adding generic type parameters.
func galleryKeyedView(key func() string, render func(string)) {
	memo := ui.NewMemoFunc(func() []string {
		return []string{key()}
	}, slices.Equal[[]string])
	ui.For(memo, idKey, render)
}

// galleryIDList renders a keyed list using the single string ui.For instantiation
// across the gallery so Go does not duplicate ui.List/ui.virtual WASM per struct.
func galleryIDList(ids *ui.Memo[[]string], render func(string)) {
	ui.For(ids, idKey, render)
}

// galleryIDTable renders a DataTable backed by row IDs using a single generic
// instantiation (string, string, *ui.Memo[[]string]) to avoid WASM code bloat.
func galleryIDTable(ids *ui.Memo[[]string], cols []ui.TableColumn, cell func(id string, col int), options kit.TableOptions) *ui.TableElement[string, string] {
	return kit.DataTable(ids, idKey, cols, cell, options)
}

func galleryStaticIDTable(ids []string, cols []ui.TableColumn, cell func(id string, col int), options kit.TableOptions) *ui.TableElement[string, string] {
	memo := ui.NewMemoFunc(func() []string { return ids }, slices.Equal[[]string])
	return galleryIDTable(memo, cols, cell, options)
}

// galleryTogglePill renders a compact toggle pill whose FontWeight stays
// constant across active and inactive states to prevent horizontal layout shift.
func galleryTogglePill(active *ui.Signal[bool], label string, icon func() *ui.SVG, attrs ...s.Attr) ui.Element {
	tokens := kit.CurrentTokens()
	el := ui.ButtonBase().Role(ui.RoleToggleButton).Label(label).Checked(active).
		BaseStyle(
			s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6),
			s.Height(30), s.MinHeight(30), s.Padding(0, 10), s.Radius(9),
			s.BorderWidth(1), s.NoShrink(true), s.Cursor(s.CursorPointer),
			ui.Animate(&ui.Transition{Animation: kit.MotionTokens().Spring.Snappy, Colors: true}),
		).
		Style(s.Dynamic(func() s.Attr {
			t := tokens()
			if active.Get() {
				return s.Of(
					s.Background(t.SurfaceMuted),
					s.BorderColor(t.Foreground),
					s.TextColor(t.Foreground),
				)
			}
			return s.Of(
				s.Background(t.Surface),
				s.BorderColor(t.Border),
				s.TextColor(t.TextSecondary),
				s.Hover(s.BorderColor(t.BorderStrong), s.TextColor(t.Foreground)),
			)
		})).
		Style(attrs...).
		OnClick(func() { active.Set(!active.Peek()) }).
		Children(func() {
			if icon != nil {
				ui.Icon(icon()).BaseStyle(s.Size(13.5), s.NoShrink(true)).AccessHidden(true)
			}
			ui.Text(label).BaseStyle(
				s.FontSize(kit.TypeScale.XS),
				s.FontWeight(kit.TypeScale.LabelWeight),
				s.NoWrap(true),
			)
		})
	return el
}

type galleryKPICardOptions struct {
	Title     string
	AriaLabel string
	Value     func() string
	Delta     func() string
	Dir       func() int
	Positive  func() bool
	Selected  func() bool
	OnClick   func()
	Basis     float32
	MinWidth  float32
	Spark     func() []float64
	Body      func()
}

func galleryKPICard(opts galleryKPICardOptions) ui.Element {
	tokens := kit.CurrentTokens()
	basis := opts.Basis
	if basis <= 0 {
		basis = 220
	}
	minW := opts.MinWidth
	if minW <= 0 {
		minW = 160
	}
	aria := opts.AriaLabel
	if aria == "" {
		aria = opts.Title
	}
	role := ui.RoleButton
	if opts.Selected != nil {
		role = ui.RoleRadio
	}
	el := ui.ButtonBase().Role(role).Label(aria)
	if opts.Selected != nil {
		el.Checked(opts.Selected)
	}
	el.BaseStyle(
		s.Direction(s.Vertical), s.Align(s.Start),
		s.Grow(1), s.Basis(basis), s.MinWidth(minW),
		s.Padding(12, 14), s.Gap(6), s.Radius(12), s.BorderWidth(1),
		s.Cursor(s.CursorPointer),
		ui.Animate(&ui.Transition{Animation: kit.MotionTokens().Spring.Snappy, Colors: true}),
	).
		Style(s.Dynamic(func() s.Attr {
			t := tokens()
			if opts.Selected != nil && opts.Selected() {
				return s.Of(s.Background(t.SurfaceMuted), s.BorderColor(t.Foreground))
			}
			return s.Of(
				s.Background(t.Surface),
				s.BorderColor(t.Border),
				s.Hover(s.Background(t.SurfaceMuted), s.BorderColor(t.BorderStrong)),
			)
		}))
	if opts.OnClick != nil {
		el.OnClick(opts.OnClick)
	}
	el.Children(func() {
		ui.Text(opts.Title).BaseStyle(s.FontSize(kit.TypeScale.XS), s.SingleLine(true), s.Width(s.Fill)).
			Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))

		ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Baseline), s.Gap(8), s.Wrap(true)).Children(func() {
			if opts.Value != nil {
				ui.Text(opts.Value).BaseStyle(
					s.FontSize(22), s.FontWeight(kit.TypeScale.HeadingWeight),
					s.FontFeatures("tnum"), s.LetterSpacing(-0.5), s.NoWrap(true),
				).Style(s.TextColor(func() s.Color { return tokens().Foreground }))
			}
			if opts.Delta != nil && opts.Dir != nil && opts.Positive != nil {
				renderDeltaInline(opts.Delta, opts.Dir, opts.Positive, tokens)
			}
		})

		if opts.Body != nil {
			opts.Body()
		}
	})
	return el
}

type galleryStatItem struct {
	Label   string
	Value   func() string
	Caption string
	Delta   string
	Trend   kit.BadgeTone
	Basis   float32
}

func galleryStatStrip(items []galleryStatItem, attrs ...s.Attr) ui.Element {
	row := ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Wrap(true), s.Gap(12), s.Width(s.Fill), s.MinWidth(0)).Style(attrs...)
	row.Children(func() {
		for _, item := range items {
			it := item
			basis := it.Basis
			if basis <= 0 {
				basis = 170
			}
			kit.StatCard(it.Label, it.Value, kit.StatOptions{
				Caption: it.Caption,
				Delta:   it.Delta,
				Trend:   it.Trend,
				Card:    kit.CardOptions{Style: []s.Attr{s.Grow(1), s.Basis(basis), s.MinWidth(130), s.Padding(14)}},
			})
		}
	})
	return row
}

type galleryDirtyBarConfig struct {
	IsDirty      func() bool
	CanSave      func() bool
	CleanText    string
	DirtyText    string
	DiscardLabel string
	SaveLabel    string
	OnDiscard    func()
	OnSave       func()
	BottomFooter bool
}

func galleryDirtyBar(cfg galleryDirtyBarConfig) ui.Element {
	tokens := kit.CurrentTokens()
	cleanText := cfg.CleanText
	if cleanText == "" {
		cleanText = "All changes saved"
	}
	dirtyText := cfg.DirtyText
	if dirtyText == "" {
		dirtyText = "Unsaved changes"
	}
	discardLabel := cfg.DiscardLabel
	if discardLabel == "" {
		discardLabel = "Discard"
	}
	saveLabel := cfg.SaveLabel
	if saveLabel == "" {
		saveLabel = "Save changes"
	}
	canSave := func() bool {
		if !cfg.IsDirty() {
			return false
		}
		if cfg.CanSave != nil {
			return cfg.CanSave()
		}
		return true
	}

	bar := ui.Row()
	if cfg.BottomFooter {
		bar.BaseStyle(
			s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween),
			s.Width(s.Fill), s.Padding(10, 16), s.BorderWidth(1, 0, 0, 0), s.Gap(10), s.NoShrink(true),
		).Style(s.Dynamic(func() s.Attr {
			t := tokens()
			return s.Of(s.Background(t.Surface), s.BorderColor(t.Border))
		}))
	} else {
		bar.BaseStyle(
			s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween),
			s.Width(s.Fill), s.Padding(10, 14), s.Radius(12), s.BorderWidth(1), s.Gap(10), s.NoShrink(true),
		).Style(s.Dynamic(func() s.Attr {
			t := tokens()
			if cfg.IsDirty() {
				return s.Of(s.Background(t.SurfaceMuted), s.BorderColor(t.BorderStrong))
			}
			return s.Of(s.Background(t.Surface), s.BorderColor(t.BorderSubtle))
		}))
	}

	bar.Children(func() {
		ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.Box().BaseStyle(s.Size(7), s.Radius(999), s.NoShrink(true)).Style(s.Background(func() s.Color {
				t := tokens()
				if cfg.IsDirty() {
					return t.Warning
				}
				return t.Success
			}))
			ui.Text(func() string {
				if cfg.IsDirty() {
					return dirtyText
				}
				return cleanText
			}).BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontWeight(kit.TypeScale.LabelWeight), s.SingleLine(true), s.Grow(1), s.MinWidth(0)).
				Style(s.TextColor(func() s.Color {
					t := tokens()
					if cfg.IsDirty() {
						return t.Foreground
					}
					return t.TextSecondary
				}))
		})

		ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.NoShrink(true)).Children(func() {
			kit.Button(discardLabel, kit.ButtonOptions{
				Variant: kit.Ghost,
				Size:    kit.Small,
			}).Disabled(func() bool { return !cfg.IsDirty() }).OnClick(cfg.OnDiscard)

			kit.Button(saveLabel, kit.ButtonOptions{
				Variant: kit.Primary,
				Size:    kit.Small,
			}).Disabled(func() bool { return !canSave() }).OnClick(cfg.OnSave)
		})
	})
	return bar
}

// galleryHorizontalScroll builds a horizontal ScrollArea with opaque GPU FadeEdges.
// Callers should pass an s.Palette.* color for fadeColor so edge fades track theme switches.
func galleryHorizontalScroll(label string, fadeColor s.Color, content func(), attrs ...s.Attr) ui.Element {
	style := append([]s.Attr{s.Width(s.Fill), s.MinWidth(0)}, attrs...)
	return kit.ScrollArea(kit.ScrollAreaOptions{
		Label:       label,
		Orientation: kit.ScrollHorizontal,
		FadeEdges:   true,
		FadeColor:   fadeColor,
		FadeSize:    28,
		Style:       style,
	}, content)
}

type screenScaffoldConfig struct {
	Height            float32
	FullWidthTitleBar bool
	SidebarWidth      *ui.Signal[float32]
	SidebarLimits     ui.SplitLimits
	SidebarCollapsed  *ui.Signal[bool]
	CompactWidth      float32
	BrandIcon         func() *ui.SVG
	BrandName         string
	StartBar          *kit.TitleBarOptions
	TitleBar          kit.TitleBarOptions
	Sidebar           func()
	ScrollContent     bool
	ScrollLabel       string
	StatusBar         func()
	Content           func()
}

func screenAppScaffold(cfg screenScaffoldConfig) ui.Element {
	tokens := kit.CurrentTokens()
	height := cfg.Height
	if height <= 0 {
		height = 680
	}
	compactW := cfg.CompactWidth
	if compactW <= 0 {
		compactW = 900
	}
	limits := cfg.SidebarLimits
	if limits.FirstMin == 0 {
		limits = ui.SplitLimits{FirstMin: 150, FirstMax: 240, SecondMin: 260}
	}

	var startBar kit.TitleBarOptions
	if cfg.StartBar != nil {
		startBar = *cfg.StartBar
	} else if cfg.BrandName != "" {
		startBar = kit.TitleBarOptions{
			Embedded:  true,
			MinHeight: 46,
			Leading: func() {
				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(7)).Children(func() {
					if cfg.BrandIcon != nil {
						ui.Icon(cfg.BrandIcon()).BaseStyle(s.Size(15)).
							Style(s.TextColor(func() s.Color { return tokens().Foreground })).AccessHidden(true)
					}
					ui.Text(cfg.BrandName).BaseStyle(s.FontSize(13), s.FontWeight(kit.TypeScale.LabelWeight), s.SingleLine(true)).
						Style(s.TextColor(func() s.Color { return tokens().Foreground }))
				})
			},
		}
	}

	contentFn := cfg.Content
	if cfg.ScrollContent && cfg.Content != nil {
		scrollLabel := cfg.ScrollLabel
		if scrollLabel == "" {
			scrollLabel = "Screen workspace"
		}
		inner := cfg.Content
		contentFn = func() {
			kit.ScrollArea(kit.ScrollAreaOptions{
				FadeEdges: true,
				FadeColor: s.Palette.Background,
				Label:     scrollLabel,
				Style:     []s.Attr{s.Grow(1), s.Width(s.Fill), s.MinHeight(0)},
			}, inner)
		}
	}

	host := ui.Box().BaseStyle(s.Width(s.Fill), s.MinWidth(0))
	hostSz := host.Size()
	isNarrowHost := func() bool {
		w := hostSz.Get().Width
		return w > 0 && w < 640
	}
	collapsed := cfg.SidebarCollapsed
	if collapsed == nil {
		collapsed = ui.NewSignal(false)
	}
	ui.Watch(isNarrowHost, func(narrow, prev bool) {
		if narrow != prev {
			collapsed.Set(narrow)
		}
	})

	titleBar := cfg.TitleBar
	titleBar.Style = append(slices.Clone(titleBar.Style), s.When(isNarrowHost, s.Wrap(true), s.Padding(8), s.Gap(6)))

	return host.Children(func() {
		ui.Box().
			BaseStyle(s.Width(s.Fill), s.MinWidth(0), s.Overflow(s.Clip)).
			Style(s.Dynamic(func() s.Attr {
				t := tokens()
				if isNarrowHost() {
					return s.Of(s.Height(760), s.Radius(0), s.BorderWidth(0), s.Background(t.Background))
				}
				return s.Of(s.Height(height), s.Radius(14), s.BorderWidth(1), s.Background(t.Background), s.BorderColor(t.Border))
			})).
			Children(func() {
				kit.Scaffold(kit.ScaffoldOptions{
					Embedded:          true,
					FullWidthTitleBar: cfg.FullWidthTitleBar,
					SidebarWidth:      cfg.SidebarWidth,
					SidebarLimits:     limits,
					SidebarCollapsed:  collapsed,
					CompactWidth:      compactW,
					StartBar:          startBar,
					TitleBar:          titleBar,
					Sidebar:           cfg.Sidebar,
					Content:           contentFn,
					StatusBar:         cfg.StatusBar,
				})
			})
	})
}

func screenSplitLayout(main, inspector func(), mainBasis, inspectorBasis float32) ui.Element {
	if mainBasis <= 0 {
		mainBasis = 390
	}
	if inspectorBasis <= 0 {
		inspectorBasis = 236
	}
	return ui.Row().BaseStyle(
		s.Direction(s.Horizontal), s.Wrap(true), s.Align(s.Start),
		s.Width(s.Fill), s.Padding(16), s.Gap(14), s.MinWidth(0),
	).Children(func() {
		ui.Column().BaseStyle(s.Grow(1), s.Basis(mainBasis), s.MinWidth(260), s.Gap(12)).Children(main)
		ui.Column().BaseStyle(s.Grow(1), s.Basis(inspectorBasis), s.MinWidth(220), s.MaxWidth(340), s.Gap(12)).Children(inspector)
	})
}
