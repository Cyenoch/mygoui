package mygoui

import (
	"runtime"

	style "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type DropdownOptions struct {
	Trigger ButtonOptions
	Menu    ui.PopoverMenuButtonOptions
}

type SplitButtonOptions struct {
	Primary                        bool
	Size                           Size
	ArrowLabel                     string
	Style, ButtonStyle, ArrowStyle []style.Attr
	Menu                           ui.PopoverMenuButtonOptions
}

var (
	menuPanelSurface = style.Of(
		style.Background(style.LightDark(light.SurfaceRaised, dark.SurfaceRaised)),
		style.BorderColor(style.Palette.Border),
		style.TextColor(style.Palette.Text),
		style.Shadow(
			style.BoxShadow{Y: light.Shadows.Floating[0].Y, Blur: light.Shadows.Floating[0].Blur, Color: style.LightDark(light.Shadows.Floating[0].Color, dark.Shadows.Floating[0].Color)},
			style.BoxShadow{Y: light.Shadows.Floating[1].Y, Blur: light.Shadows.Floating[1].Blur, Color: style.LightDark(light.Shadows.Floating[1].Color, dark.Shadows.Floating[1].Color)},
		),
	)
	menuPanelFace = style.Of(
		popupMotion, menuPanelSurface,
		style.Radius(Radii.Control), style.Padding(5), style.BorderWidth(1),
		style.Enter(style.Opacity(0), style.Y(-5), style.Scale(.97)),
		style.Exit(style.Opacity(0), style.Y(-3), style.Scale(.985)),
	)
	menuRowFace = style.Of(
		style.MinHeight(34), style.Padding(0, 11), style.Gap(10),
		style.Radius(Radii.Inner(Radii.Control, 5)),
		style.FontSize(TypeScale.SM), style.FontWeight(TypeScale.BodyWeight),
	)
	menuSeparatorFace = style.Of(
		style.Height(1), style.Margin(4, 0), style.NoShrink(true),
		style.Background(style.LightDark(light.BorderSubtle, dark.BorderSubtle)),
	)

	splitGroupFace = style.Of(
		style.Direction(style.Horizontal), style.Align(style.Stretch), style.AlignSelf(style.Start),
		style.NoShrink(true), style.Radius(Radii.Control), style.BorderWidth(1),
	)
	splitSegmentBase = style.Of(
		style.Direction(style.Horizontal), style.Align(style.Center), style.Justify(style.Center),
		style.NoShrink(true), style.Gap(8), style.FontSize(TypeScale.SM), style.FontWeight(TypeScale.LabelWeight),
		ui.Animate(&ui.Transition{Animation: defaults.Spring.Snappy, Colors: true, Pose: true}),
	)
)

func menuThemeMemo(tokens func() Tokens) *ui.Memo[*ui.Theme] {
	return ui.NewMemo(func() *ui.Theme {
		t := tokens()
		th := t.Theme()
		th.Background = t.SurfaceRaised
		th.Surface = t.SurfaceRaised
		th.SurfaceHover = t.SurfaceMuted
		th.SurfacePressed = t.SurfaceMuted
		th.Accent = t.SurfaceMuted
		th.AccentHover = t.SurfaceMuted
		th.AccentPressed = t.SurfaceMuted
		th.AccentText = t.Foreground
		th.Border = t.Border
		th.Text = t.Foreground
		th.TextMuted = t.TextMuted
		th.Danger = t.Danger
		return th
	})
}

func withChevron(override Override, open func() bool, tokens func() Tokens) Override {
	if override.Trailing == nil {
		override.Trailing = func() { rotatingChevron(open, tokens) }
	}
	return override
}

func menuButton(trigger ui.Element, build func(*ui.Menu), options ui.PopoverMenuButtonOptions) ui.Element {
	options.Panel = style.Of(menuPanelFace, options.Panel)
	options.Item = style.Of(menuRowFace, options.Item)
	options.Separator = style.Of(menuSeparatorFace, options.Separator)
	return trigger.PopoverMenuButton(build, options)
}

// DropdownMenu opens an in-window menu. Override.Trailing replaces the chevron.
func DropdownMenu[Label ui.StringValue](label Label, build func(*ui.Menu), options DropdownOptions) ui.Element {
	tokens := CurrentTokens()
	if options.Menu.Open == nil {
		options.Menu.Open = ui.NewSignal(false)
	}
	options.Trigger.Override = withChevron(options.Trigger.Override, options.Menu.Open.Get, tokens)
	menuTheme := menuThemeMemo(tokens)
	wrapper := ui.Themed(menuTheme.Get).BaseStyle(style.Background(style.Transparent), style.Padding(0), style.AlignSelf(style.Start))
	wrapper.Children(func() {
		trigger := buildButton(label, options.Trigger, false)
		trigger.Style(style.AlignSelf(style.Stretch))
		menuButton(trigger, build, options.Menu)
	})
	return wrapper
}

func contextMenuRowStyle(t Tokens) style.Attr {
	// MyGo drawn ContextMenu panels inherit Theme() from target (ui/menu.go:758,
	// ui/themed.go:135-158) and expose no per-item style or accessDisabled selector
	// (disabled items only call Row.AccessDisabled(true) at ui/menu.go:1169).
	// Override Focused/FocusVisible so highlighted enabled rows stay neutral with
	// legible >= 4.5:1 AccentText shortcuts instead of Palette.Accent purple.
	// On Windows (menusReachUnavailable, ui/menu.go:1902), unavailable rows also
	// take stateFocused on hover/arrow; avoid solid t.Foreground fill and preserve
	// MyGo's AccentText vs TextMuted distinction.
	bg, fg := t.Foreground, t.Background
	if t.Accent == t.SurfaceMuted || isBrightInk(t.AccentForeground) == t.Dark {
		bg, fg = t.SurfaceMuted, t.Foreground
	}
	if runtime.GOOS == "windows" {
		if bg == t.Foreground {
			bg = t.TextSecondary
		}
		hi := style.Background(bg)
		return style.Of(menuRowFace, style.Focused(hi), style.FocusVisible(hi))
	}
	hi := style.Of(style.Background(bg), style.TextColor(fg))
	return style.Of(menuRowFace, style.Focused(hi), style.FocusVisible(hi))
}

// ContextMenu honors MyGo's menu presentation. System menus ignore drawn styles.
func ContextMenu(target ui.Element, build func(*ui.Menu)) ui.Element {
	tokens := CurrentTokens()
	return target.ContextMenu(func(menu *ui.Menu) {
		menu.Style(menuPanelFace).ItemStyle(contextMenuRowStyle(tokens())).SeparatorStyle(menuSeparatorFace)
		build(menu)
	})
}

func splitPrimarySegmentColors(t Tokens, active bool) style.Attr {
	base := style.Of(
		style.Background(t.Foreground), style.TextColor(t.Background),
		style.Hover(style.Background(t.Foreground.Mix(t.Background, .08))),
		style.Pressed(style.Background(t.Foreground.Mix(t.Background, .14))),
		style.Disabled(style.Opacity(.52)),
	)
	if active {
		base = style.Of(base, style.Background(t.Foreground.Mix(t.Background, .08)))
	}
	return base
}

func splitSecondarySegmentColors(t Tokens, active, arrow bool) style.Attr {
	ink := t.Foreground
	if arrow && !active {
		ink = t.TextSecondary
	}
	base := style.Of(
		style.Background(t.Surface), style.TextColor(ink),
		style.Hover(style.Background(t.SurfaceMuted), style.TextColor(t.Foreground)),
		style.Pressed(style.Background(t.SurfaceMuted), style.TextColor(t.Foreground)),
		style.Disabled(style.Opacity(1), style.Background(t.SurfaceMuted), style.TextColor(t.TextMuted)),
	)
	if active {
		base = style.Of(base, style.Background(t.SurfaceMuted), style.TextColor(t.Foreground))
	}
	return base
}

// SplitButton builds a joined two-segment capsule matching Button sizing and uiarc styling.
// Disable Group for both segments or Button for the main action alone.
func SplitButton(label string, action func(), build func(*ui.Menu), options SplitButtonOptions) ui.SplitButtonParts {
	tokens := CurrentTokens()
	if options.Menu.Open == nil {
		options.Menu.Open = ui.NewSignal(false)
	}
	menuOpen := options.Menu.Open
	height := ControlHeights.Medium
	padX := float32(16)
	arrowW := float32(38)
	switch options.Size {
	case Small:
		height, padX, arrowW = ControlHeights.Small, 12, 34
	case Large:
		height, padX, arrowW = ControlHeights.Large, 20, 42
	}
	window := ui.Current()
	innerRadius := Radii.Inner(Radii.Control, 1)
	leadCorners := style.Radius(innerRadius, 0, 0, innerRadius)
	trailCorners := style.Radius(0, innerRadius, innerRadius, 0)
	isRTL := func() bool { return window.Direction() == ui.RightToLeft }

	menuTheme := menuThemeMemo(tokens)
	group := ui.Themed(menuTheme.Get).Role(ui.RoleGroup).
		BaseStyle(splitGroupFace, style.MinHeight(height)).
		Style(style.Dynamic(func() style.Attr {
			t := tokens()
			if options.Primary {
				return style.Of(style.Background(t.Foreground), style.BorderColor(t.Foreground), style.TextColor(t.Background))
			}
			return style.Of(style.Background(t.Surface), style.BorderColor(t.Border), style.TextColor(t.Foreground))
		})).
		Style(options.Style...)

	var btn, arrow ui.Element

	group.Children(func() {
		btn = ui.ButtonBase().Role(ui.RoleButton).Label(label).
			BaseStyle(splitSegmentBase, style.Padding(0, padX), style.MinHeight(height-2)).
			Style(style.Dynamic(func() style.Attr {
				t := tokens()
				corners := leadCorners
				if isRTL() {
					corners = trailCorners
				}
				if options.Primary {
					return style.Of(corners, splitPrimarySegmentColors(t, false))
				}
				return style.Of(corners, splitSecondarySegmentColors(t, false, false))
			})).
			Style(options.ButtonStyle...).
			OnClick(action)
		btn.Children(func() {
			ui.Text(label).BaseStyle(style.NoWrap(true), style.MaxLines(1))
		})

		ui.Box().BaseStyle(style.Width(1), style.NoShrink(true)).Style(style.Dynamic(func() style.Attr {
			t := tokens()
			if options.Primary {
				return style.Background(t.Foreground.MixOklab(t.Background, .18))
			}
			return style.Background(t.BorderSubtle)
		}))

		arrowLabel := options.ArrowLabel
		if arrowLabel == "" {
			arrowLabel = "More options"
		}
		arrow = ui.ButtonBase().Role(ui.RoleButton).
			BaseStyle(splitSegmentBase, style.Width(arrowW), style.MinHeight(height-2), style.Padding(0)).
			Style(style.Dynamic(func() style.Attr {
				t := tokens()
				corners := trailCorners
				if isRTL() {
					corners = leadCorners
				}
				if options.Primary {
					return style.Of(corners, splitPrimarySegmentColors(t, menuOpen.Get()))
				}
				return style.Of(corners, splitSecondarySegmentColors(t, menuOpen.Get(), true))
			}))
		arrow.Children(func() {
			rotatingChevron(menuOpen.Get, tokens).Style(style.TextColor(func() style.Color {
				t := tokens()
				if options.Primary {
					return t.Background
				}
				if menuOpen.Get() {
					return t.Foreground
				}
				return t.TextMuted
			}))
		})
		menuButton(namedControl(arrow, arrowLabel, options.ArrowStyle), build, options.Menu)
	})

	btn.OnKey(func(k ui.KeyEvent) bool {
		if k.Key == ui.KeyDown && k.Mods == ui.Alt {
			menuOpen.Set(true)
			return true
		}
		if k.Key == ui.KeyRight && k.Mods == 0 {
			arrow.Focus()
			return true
		}
		return false
	})
	arrow.OnKey(func(k ui.KeyEvent) bool {
		if k.Key == ui.KeyLeft && k.Mods == 0 {
			btn.Focus()
			return true
		}
		return false
	})

	return ui.SplitButtonParts{Group: group, Button: btn, Arrow: arrow}
}

// MenuCheckbox toggles checked on selection. OnClick replaces that binding.
func MenuCheckbox(menu *ui.Menu, label string, checked *ui.Signal[bool]) *ui.MenuItem {
	return menu.Item(label).Checked(checked.Get()).OnClick(func() { checked.Set(!checked.Peek()) })
}

// MenuRadio writes value to selected when chosen. OnClick replaces that binding.
func MenuRadio[Value comparable](menu *ui.Menu, label string, selected *ui.Signal[Value], value Value) *ui.MenuItem {
	return menu.Item(label).Radio(selected.Get() == value).OnClick(func() { selected.Set(value) })
}
