package mygoui

import (
	"github.com/Cyenoch/mygoicons/lucide"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type Reveal uint8

const (
	Crossfade Reveal = iota
	Eclipse
	Split
	Rise
)

// Appearance belongs to one window. ReduceMotion adds to, never cancels,
// the desktop preference.
type Appearance struct {
	Dark, ReduceMotion *ui.Signal[bool]
	Accent             *ui.Signal[Accent]
	Reveal             *ui.Signal[Reveal]
}

func NewAppearance(isDark bool, accent Accent) *Appearance {
	return &Appearance{Dark: ui.NewSignal(isDark), Accent: ui.NewSignal(accent),
		ReduceMotion: ui.NewSignal(false), Reveal: ui.NewSignal(Crossfade)}
}

// KitProvider owns the window theme and motion settings for its lifetime.
// Call once at the root. For a subtree use ThemeScope instead.
func KitProvider(appearance *Appearance, content func()) ui.Element {
	window := ui.Current()
	ui.Watch(appearance.ReduceMotion.Get, func(reduce, _ bool) {
		mode := ui.MotionSystem
		if reduce {
			mode = ui.MotionReduced
		}
		window.SetMotion(mode)
	})
	root := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background))
	progress := ui.NewAnimated(1, ui.Animation{Duration: defaults.Duration.Considered, Ease: defaults.Ease.Standard})
	var reveal Reveal
	var previous s.Color
	ui.Watch(appearance.Dark.Get, func(isDark, _ bool) {
		if previous.IsSet() && !window.Preferences().ReduceMotion && !window.Instant() {
			reveal = appearance.Reveal.Peek()
			progress.Jump(0)
			progress.Set(1)
		}
		previous = Palette(!isDark, appearance.Accent.Peek()).Background
	})
	type themeKey struct {
		dark         bool
		accent       Accent
		highContrast bool
		textScale    float32
	}
	ui.Watch(func() themeKey {
		preferences := window.Preferences()
		return themeKey{appearance.Dark.Get(), appearance.Accent.Get(), preferences.HighContrast, preferences.TextScale}
	}, func(key, _ themeKey) {
		theme := Palette(key.dark, key.accent).Theme()
		window.SetTheme(theme.WithPreferences(ui.Preferences{HighContrast: key.highContrast, TextScale: key.textScale}))
	})
	ui.Effect(func() {
		progress.Get()
		root.Repaint()
	})
	return root.DrawOver(func(painter *ui.Painter, bounds ui.Rect) {
		if value := progress.Peek(); value < 1 && !painter.ReduceMotion() {
			drawReveal(painter, bounds, previous, reveal, value)
		}
	}).Children(content)
}

func drawReveal(painter *ui.Painter, bounds ui.Rect, previous s.Color, reveal Reveal, value float32) {
	veil := previous.Alpha(.65 * (1 - value))
	switch reveal {
	case Crossfade:
		painter.Fill(bounds, veil, 0)
	case Eclipse:
		painter.FillRadialGradient(bounds, ui.RadialGradient{Stops: []ui.GradientStop{
			{At: value, Color: s.Transparent}, {At: min(1, value+.08), Color: veil},
		}}, 0)
	case Split:
		width := bounds.W
		bounds.W *= (1 - value) / 2
		painter.Fill(bounds, veil, 0)
		bounds.X += width - bounds.W
		painter.Fill(bounds, veil, 0)
	case Rise:
		bounds.H *= 1 - value
		painter.Fill(bounds, veil, 0)
	}
}

// ThemeScope keeps native controls and their overlays in the local theme.
func ThemeScope[Theme ui.ThemeValue](theme Theme, content func()) ui.Element {
	return ui.Themed(theme).Children(content)
}

func ThemeSwitch(appearance *Appearance, override Override) ui.Element {
	if override.Content.Render == nil {
		override.Content.Render = func() ui.Element {
			return ui.Icon(func() *ui.SVG {
				if appearance.Dark.Get() {
					return lucide.Sun()
				}
				return lucide.Moon()
			}).BaseStyle(s.Size(16)).ContentTransition(ui.ContentTransition{Animation: defaults.Spring.Snappy})
		}
	}
	return Button("Dark mode", ButtonOptions{Variant: Ghost, Size: Small, Override: override}).
		Role(ui.RoleToggleButton).Checked(appearance.Dark).OnClick(func() { appearance.Dark.Set(!appearance.Dark.Peek()) })
}
