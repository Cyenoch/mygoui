package mygoui

import (
	"fmt"
	"runtime"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	defaultTitleBarHeight    = 52
	defaultTrafficLightX     = 16
	defaultTrafficLightDiam  = 14
	defaultScaffoldCompactW  = 760
	defaultScaffoldSidebarW  = 240
	defaultScaffoldInspector = 220
)

// WindowChrome configures native integrated custom titlebar and desktop window options.
type WindowChrome struct {
	Title                string
	Width, Height        int
	MinWidth, MinHeight  int
	TitleBarHeight       int
	TrafficLightPosition *mygo.Point
	HideWindowButtons    bool
	Vibrancy             mygo.Vibrancy
	VibrancyTint         string
	StateKey             string
	Appearance           *Appearance
	Content              mygo.Content
}

func defaultWindowBackground() string {
	return fmt.Sprintf("light-dark(%s, %s)", formatColorHex(light.Background), formatColorHex(dark.Background))
}

func themeSourceFor(appearance *Appearance) mygo.ThemeSource {
	if appearance == nil || appearance.Dark == nil {
		return mygo.ThemeSystem
	}
	if appearance.Dark.Peek() {
		return mygo.ThemeDark
	}
	return mygo.ThemeLight
}

func applyWindowTheme(w *mygo.Window, appearance *Appearance, vibrant bool) {
	if !mygo.App.IsReady() {
		return
	}
	source := themeSourceFor(appearance)
	mygo.Theme.SetSource(source)
	if w == nil || w.IsDestroyed() {
		return
	}
	w.SetWindowButtonsTheme(source)
	if vibrant || w.IsFlyout() {
		return
	}
	if appearance != nil && appearance.Dark != nil {
		_ = w.SetBackgroundColor(formatColorHex(Palette(appearance.Dark.Peek(), Neutral).Background))
		return
	}
	_ = w.SetBackgroundColor(defaultWindowBackground())
}

// ApplyWindowTheme synchronizes the OS app appearance, window button theme, and window
// backing color with appearance so the native chrome never clashes with the canvas theme.
func ApplyWindowTheme(w *mygo.Window, appearance *Appearance) {
	applyWindowTheme(w, appearance, false)
}

// ConfigureWindow applies integrated titlebar, traffic-light alignment, light-dark backing,
// and optional vibrancy/state persistence defaults onto base without discarding set fields.
func ConfigureWindow(base mygo.WindowOptions, chrome WindowChrome) mygo.WindowOptions {
	if chrome.Title != "" {
		base.Title = chrome.Title
	}
	if chrome.Width > 0 {
		base.Width = chrome.Width
	}
	if chrome.Height > 0 {
		base.Height = chrome.Height
	}
	if chrome.MinWidth > 0 {
		base.MinWidth = chrome.MinWidth
	}
	if chrome.MinHeight > 0 {
		base.MinHeight = chrome.MinHeight
	}
	if base.TitleBarStyle == "" {
		base.TitleBarStyle = mygo.TitleBarHiddenInset
	}
	barH := chrome.TitleBarHeight
	if barH <= 0 {
		barH = base.TitleBarHeight
	}
	if barH <= 0 {
		barH = defaultTitleBarHeight
	}
	base.TitleBarHeight = barH
	if chrome.TrafficLightPosition != nil {
		pt := *chrome.TrafficLightPosition
		base.TrafficLightPosition = &pt
	} else if base.TrafficLightPosition == nil && runtime.GOOS == "darwin" {
		base.TrafficLightPosition = &mygo.Point{
			X: defaultTrafficLightX,
			Y: max(0, (barH-defaultTrafficLightDiam)/2),
		}
	}
	if chrome.HideWindowButtons {
		base.HideWindowButtons = true
	}
	if chrome.Vibrancy != "" {
		base.Vibrancy = chrome.Vibrancy
	}
	if base.BackgroundColor == "" && base.Vibrancy == "" {
		base.BackgroundColor = defaultWindowBackground()
	}
	if chrome.VibrancyTint != "" {
		base.VibrancyTint = chrome.VibrancyTint
	}
	if chrome.StateKey != "" {
		base.StateKey = chrome.StateKey
	}
	if chrome.Content != nil {
		base.Content = chrome.Content
	}
	if chrome.Appearance != nil && mygo.App.IsReady() {
		mygo.Theme.SetSource(themeSourceFor(chrome.Appearance))
	}
	return base
}

// WindowOptions creates a mygo.WindowOptions configured for an integrated native titlebar.
func WindowOptions(chrome WindowChrome) mygo.WindowOptions {
	return ConfigureWindow(mygo.WindowOptions{}, chrome)
}

// TitleBarSpan selects which window edges a TitleBar reaches and reserves native controls for.
type TitleBarSpan uint8

const (
	// SpanWindow spans the full window width and clears both left and right window controls.
	SpanWindow TitleBarSpan = iota
	// SpanStart clears only the start edge controls (for a full-height sidebar header).
	SpanStart
	// SpanEnd clears only the end edge controls (beside a full-height sidebar).
	SpanEnd
)

// TitleBarOptions configures TitleBar.
type TitleBarOptions struct {
	Title              string
	Label              string
	Span               TitleBarSpan
	MinHeight          float32
	Borderless         bool
	Leading            func()
	Center             func()
	Trailing           func()
	LeadingInset       func() float32
	ShowWindowControls bool
	Window             *mygo.Window
	OnDoubleClick      func()
	Embedded           bool
	Role               ui.AccessRole
	Style              []s.Attr
}

var (
	titleBarBaseFace = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Width(s.Fill), s.MinWidth(0),
		s.NoShrink(true), s.Gap(8), s.BorderColor(s.Palette.Border),
		inputMotion,
	)
	titleBarGroupFace = s.Of(
		choiceRow, s.Gap(8), s.NoShrink(true),
	)
	titleBarCenterFace = s.Of(
		choiceRow, s.Grow(1), s.MinWidth(0), s.Justify(s.Center),
	)
	windowControlBtnFace = s.Of(
		shellIconButtonFace, s.Size(32), s.MinHeight(32), s.Radius(8), s.Pressed(s.Scale(.94)),
	)
)

type rtlTracker struct {
	sig *ui.Signal[ui.Direction]
}

func newRTLTracker(window *ui.Context) rtlTracker {
	sig := ui.NewSignal(ui.Untrack(window.Direction))
	ui.Watch(window.Direction, func(dir, _ ui.Direction) {
		sig.Set(dir)
	})
	return rtlTracker{sig: sig}
}

func (r rtlTracker) isRTL(_ *ui.Context) bool {
	return r.sig.Get() == ui.RightToLeft
}

// TitleBar builds a native-integrated draggable titlebar that clears macOS traffic lights
// and Windows/Linux window buttons via Context.TitleBar, dims gracefully when the window
// loses focus, and optionally renders custom window controls with MaximizeButton support.
func TitleBar(options TitleBarOptions) ui.Element {
	window := ui.Current()
	tokens := CurrentTokens()
	bar := window.TitleBar()
	active := window.WindowActive()
	vibrant := window.Vibrancy()
	rtlState := newRTLTracker(window)

	minHeight := options.MinHeight
	if minHeight <= 0 {
		minHeight = defaultTitleBarHeight
	}
	role := options.Role
	if role == 0 {
		role = ui.RoleBanner
	}
	label := options.Label
	if label == "" {
		label = options.Title
	}
	if label == "" {
		label = "Title bar"
	}

	root := ui.Row().BaseStyle(titleBarBaseFace).Role(role).Label(label)
	if !options.Embedded {
		root.DragWindow()
		if options.OnDoubleClick != nil {
			root.OnWindowDoubleClick(options.OnDoubleClick)
		}
	}

	isActive := func() bool {
		return options.Embedded || active.Get()
	}

	root.Style(s.Dynamic(func() s.Attr {
		t := tokens()
		height := minHeight
		var startInset, endInset, controlsStart, controlsEnd float32
		rtl := rtlState.isRTL(window)
		if !options.Embedded {
			b := bar.Get()
			zoom := max(window.Zoom(), 0.25)
			height = max(minHeight/zoom, b.Height, b.Bottom)
			startInset, endInset = b.Left, b.Right
			controlsStart, controlsEnd = b.ControlsLeft, b.ControlsRight
			if rtl {
				startInset, endInset = b.Right, b.Left
				controlsStart, controlsEnd = b.ControlsRight, b.ControlsLeft
			}
			switch options.Span {
			case SpanStart:
				endInset, controlsEnd = 0, 0
			case SpanEnd:
				startInset, controlsStart = 0, 0
			}
			if options.LeadingInset != nil {
				startInset = max(0, startInset-max(0, options.LeadingInset()))
			}
		}
		padStart := float32(16)
		if startInset > 0 {
			padStart = startInset + max(12, controlsStart)
		}
		padEnd := float32(16)
		if endInset > 0 {
			padEnd = endInset + max(12, controlsEnd)
		}
		padLeft, padRight := padStart, padEnd
		if rtl {
			padLeft, padRight = padRight, padLeft
		}

		bg := t.Background
		if !options.Embedded && vibrant.Get() {
			bg = s.Transparent
		}
		borderW := float32(1)
		if options.Borderless {
			borderW = 0
		}
		return s.Of(
			s.MinHeight(height),
			s.Padding(0, padRight, 0, padLeft),
			s.Background(bg),
			s.BorderWidth(0, 0, borderW, 0),
			s.BorderColor(t.Border),
			s.TextColor(titleBarInk(t, isActive())),
		)
	})).Style(options.Style...)

	return root.Children(func() {
		if options.Leading != nil {
			ui.Row().BaseStyle(titleBarGroupFace).Children(options.Leading)
		}
		if options.Center != nil || options.Title != "" {
			ui.Row().BaseStyle(titleBarCenterFace).Children(func() {
				if options.Center != nil {
					options.Center()
					return
				}
				ui.Text(options.Title).BaseStyle(
					s.FontSize(TypeScale.SM), s.FontWeight(TypeScale.LabelWeight),
					s.SingleLine(true), s.MinWidth(0),
				).Style(s.TextColor(func() s.Color {
					return titleBarInk(tokens(), isActive())
				}))
			})
		} else {
			ui.Spacer()
		}
		if options.Trailing != nil || options.ShowWindowControls {
			ui.Row().BaseStyle(titleBarGroupFace, s.MaxWidth(s.Fill), s.Wrap(true)).Children(func() {
				if options.Trailing != nil {
					options.Trailing()
				}
				if options.ShowWindowControls {
					windowControls(options.Window, active, tokens)
				}
			})
		}
	})
}

func titleBarInk(t Tokens, active bool) s.Color {
	if active {
		return t.Foreground
	}
	return t.TextMuted
}

func resolveTargetWindow(explicit *mygo.Window) *mygo.Window {
	if explicit != nil {
		return explicit
	}
	return mygo.CurrentWindow()
}

func windowControlButton(icon func() *ui.SVG, label string, active ui.Reader[bool], tokens func() Tokens, danger bool) ui.Element {
	return ui.ButtonBase().Role(ui.RoleButton).Label(label).
		BaseStyle(windowControlBtnFace).
		Style(s.Dynamic(func() s.Attr {
			t := tokens()
			fg := t.TextSecondary
			if !active.Get() {
				fg = t.TextMuted.Alpha(.72)
			}
			hover := s.Hover(s.Background(t.SurfaceMuted), s.TextColor(t.Foreground))
			if danger {
				hover = s.Hover(s.Background(t.Danger.Alpha(.14)), s.TextColor(t.Danger))
			}
			return s.Of(s.Background(s.Transparent), s.TextColor(fg), hover, s.Pressed(s.Background(t.SurfaceMuted)))
		})).
		Children(func() {
			ui.Icon(icon()).BaseStyle(s.Size(14), s.NoShrink(true)).AccessHidden(true)
		})
}

func windowControls(explicit *mygo.Window, active ui.Reader[bool], tokens func() Tokens) {
	ui.Row().BaseStyle(choiceRow, s.Gap(4), s.NoShrink(true)).Children(func() {
		windowControlButton(lucide.Minus, "Minimize", active, tokens, false).OnClick(func() {
			if w := resolveTargetWindow(explicit); w != nil {
				w.Minimize()
			}
		})
		windowControlButton(lucide.Square, "Maximize", active, tokens, false).MaximizeButton().OnClick(func() {
			if w := resolveTargetWindow(explicit); w != nil {
				if w.IsMaximized() {
					w.Unmaximize()
				} else {
					w.Maximize()
				}
			}
		})
		windowControlButton(lucide.X, "Close", active, tokens, true).OnClick(func() {
			if w := resolveTargetWindow(explicit); w != nil {
				w.Close()
			}
		})
	})
}

// SidebarToggle renders a compact titlebar button that toggles collapsed sidebar state.
func SidebarToggle(collapsed *ui.Signal[bool], label string, override Override) ui.Element {
	if label == "" {
		label = "Toggle sidebar"
	}
	override.Style = append([]s.Attr{
		s.Size(ControlHeights.Small), s.MinHeight(ControlHeights.Small),
		s.Padding(0), s.Radius(10), s.AlignSelf(s.Center),
	}, override.Style...)
	toggleIcon(&override, collapsed, lucide.PanelLeftOpen, lucide.PanelLeftClose)
	return Button(label, ButtonOptions{Variant: Ghost, Size: Small, Override: override}).
		OnClick(func() { collapsed.Set(!collapsed.Peek()) })
}

// ScaffoldOptions configures a desktop window shell combining TitleBar, collapsible Sidebar,
// main Content, optional right Inspector/TOC pane, and optional StatusBar.
type ScaffoldOptions struct {
	TitleBar           TitleBarOptions
	StartBar           TitleBarOptions
	StartBarBordered   bool
	FullWidthTitleBar  bool
	Sidebar            func()
	SidebarWidth       *ui.Signal[float32]
	SidebarCollapsed   *ui.Signal[bool]
	CompactDrawer      *ui.Signal[bool]
	SidebarLimits      ui.SplitLimits
	Inspector          func()
	InspectorWidth     *ui.Signal[float32]
	InspectorCollapsed *ui.Signal[bool]
	InspectorLimits    ui.SplitLimits
	CompactWidth       float32
	Embedded           bool
	Content            func()
	StatusBar          func()
	Style              []s.Attr
}

var scaffoldShellFace = s.Of(
	s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0),
)

// Scaffold builds an integrated desktop application shell. When FullWidthTitleBar is false and
// Sidebar is provided, the sidebar extends into the title band with traffic-light clearance
// while the content TitleBar smoothly yields or claims inset space as the sidebar collapses.
func Scaffold(options ScaffoldOptions) ui.Element {
	window := ui.Current()
	tokens := CurrentTokens()
	vibrant := window.Vibrancy()
	winSize := window.Size()

	compactW := options.CompactWidth
	if compactW <= 0 {
		compactW = defaultScaffoldCompactW
	}
	isCompact := func() bool {
		if options.Embedded && options.CompactWidth <= 0 {
			return false
		}
		return winSize.Get().Width < compactW
	}

	sidebarW := options.SidebarWidth
	if sidebarW == nil {
		sidebarW = ui.NewSignal[float32](defaultScaffoldSidebarW)
	}
	sidebarLimits := options.SidebarLimits
	if sidebarLimits == (ui.SplitLimits{}) {
		sidebarLimits = ui.SplitLimits{FirstMin: 180, FirstMax: 340, SecondMin: 360}
	}

	inspectorW := options.InspectorWidth
	if inspectorW == nil {
		inspectorW = ui.NewSignal[float32](defaultScaffoldInspector)
	}
	inspectorLimits := options.InspectorLimits
	if inspectorLimits == (ui.SplitLimits{}) {
		inspectorLimits = ui.SplitLimits{FirstMin: 360, SecondMin: 180, SecondMax: 320}
	}

	sidebarHidden := func() bool {
		if options.Sidebar == nil {
			return true
		}
		if isCompact() {
			return true
		}
		return options.SidebarCollapsed != nil && options.SidebarCollapsed.Get()
	}

	compactDrawer := options.CompactDrawer
	if compactDrawer == nil {
		compactDrawer = ui.NewSignal(false)
	}
	if options.Sidebar != nil && (!options.Embedded || options.CompactWidth > 0) {
		if options.SidebarCollapsed != nil {
			ui.Watch(options.SidebarCollapsed.Get, func(cur, prev bool) {
				if isCompact() && cur != prev {
					compactDrawer.Set(!compactDrawer.Peek())
				}
			})
		}
		ui.Watch(isCompact, func(compact, _ bool) {
			if !compact && compactDrawer.Peek() {
				compactDrawer.Set(false)
			}
		})
	}

	root := ui.Column().BaseStyle(scaffoldShellFace).
		Style(s.Dynamic(func() s.Attr {
			t := tokens()
			bg := t.Background
			if !options.Embedded && vibrant.Get() {
				bg = s.Transparent
			}
			return s.Of(s.Background(bg), s.TextColor(t.Foreground))
		})).
		Style(options.Style...)

	renderContentBody := func() {
		bodyWrap := func() {
			ui.Column().BaseStyle(scaffoldShellFace).Children(options.Content)
		}
		if options.Inspector == nil {
			bodyWrap()
			return
		}
		var inspectorCollapsed func() bool
		if options.InspectorCollapsed != nil {
			inspectorCollapsed = options.InspectorCollapsed.Get
		}
		SplitPane(inspectorW, SplitOptions{
			Second:    true,
			Limits:    inspectorLimits,
			Collapsed: inspectorCollapsed,
		}, bodyWrap, func() {
			ui.Column().BaseStyle(scaffoldShellFace).Children(options.Inspector)
		})
	}

	renderSidebarPane := func() {
		ui.Column().BaseStyle(scaffoldShellFace).
			Style(s.Dynamic(func() s.Attr {
				t := tokens()
				bg := t.Background
				if !options.Embedded && vibrant.Get() {
					bg = s.Transparent
				}
				return s.Of(s.Background(bg), s.TextColor(t.Foreground))
			})).
			Children(func() {
				if !options.FullWidthTitleBar {
					startBar := options.StartBar
					startBar.Embedded = startBar.Embedded || options.Embedded
					startBar.Span = SpanStart
					startBar.Borderless = !options.StartBarBordered
					if startBar.MinHeight <= 0 {
						startBar.MinHeight = options.TitleBar.MinHeight
					}
					if startBar.Role == 0 {
						startBar.Role = ui.RoleGroup
					}
					if startBar.Label == "" {
						startBar.Label = "Sidebar header"
					}
					TitleBar(startBar)
				}
				ui.Column().BaseStyle(s.Width(s.Fill), s.Grow(1), s.MinWidth(0), s.MinHeight(0)).Children(options.Sidebar)
			})
	}

	return root.Children(func() {
		if options.FullWidthTitleBar {
			bar := options.TitleBar
			bar.Embedded = bar.Embedded || options.Embedded
			bar.Span = SpanWindow
			TitleBar(bar)
			if options.Sidebar != nil {
				SplitPane(sidebarW, SplitOptions{
					Limits:    sidebarLimits,
					Collapsed: sidebarHidden,
					Style:     []s.Attr{s.Grow(1), s.MinHeight(0)},
				}, renderSidebarPane, renderContentBody)
			} else {
				ui.Column().BaseStyle(s.Width(s.Fill), s.Grow(1), s.MinWidth(0), s.MinHeight(0)).Children(renderContentBody)
			}
		} else {
			mainArea := func() {
				ui.Column().BaseStyle(scaffoldShellFace).Children(func() {
					bar := options.TitleBar
					bar.Embedded = bar.Embedded || options.Embedded
					bar.Span = SpanWindow
					if bar.LeadingInset == nil && options.Sidebar != nil {
						bar.LeadingInset = func() float32 {
							if sidebarHidden() {
								return 0
							}
							return sidebarW.Get()
						}
					}
					TitleBar(bar)
					ui.Column().BaseStyle(s.Width(s.Fill), s.Grow(1), s.MinWidth(0), s.MinHeight(0)).Children(renderContentBody)
				})
			}
			if options.Sidebar != nil {
				SplitPane(sidebarW, SplitOptions{
					Limits:    sidebarLimits,
					Collapsed: sidebarHidden,
					Style:     []s.Attr{s.Grow(1), s.MinHeight(0)},
				}, renderSidebarPane, mainArea)
			} else {
				mainArea()
			}
		}
		if options.StatusBar != nil {
			options.StatusBar()
		}
		if options.Sidebar != nil {
			ui.Show(isCompact, func() {
				Drawer(compactDrawer, ModalOptions{
					Side:  DrawerLeft,
					Label: "Navigation",
					Style: []s.Attr{s.Padding(0), s.Width(280)},
				}, func() {
					ui.Column().BaseStyle(scaffoldShellFace).Children(options.Sidebar)
				})
			})
		}
	})
}
