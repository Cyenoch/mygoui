package mygoui

import (
	"sync"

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
	Spacing            *ui.Signal[float32]
}

func NewAppearance(isDark bool, accent Accent) *Appearance {
	return &Appearance{Dark: ui.NewSignal(isDark), Accent: ui.NewSignal(accent),
		ReduceMotion: ui.NewSignal(false), Reveal: ui.NewSignal(Crossfade), Spacing: ui.NewSignal[float32](4)}
}

var tokenScopes struct {
	mu    sync.RWMutex
	stack []func() Tokens
	byRef map[*ui.Theme]func() Tokens
}

func pushTokenScope(reader func() Tokens) func() {
	tokenScopes.mu.Lock()
	tokenScopes.stack = append(tokenScopes.stack, reader)
	tokenScopes.mu.Unlock()
	return func() {
		tokenScopes.mu.Lock()
		if len(tokenScopes.stack) > 0 {
			tokenScopes.stack = tokenScopes.stack[:len(tokenScopes.stack)-1]
		}
		tokenScopes.mu.Unlock()
	}
}

func peekTokenScope() func() Tokens {
	tokenScopes.mu.RLock()
	defer tokenScopes.mu.RUnlock()
	if len(tokenScopes.stack) == 0 {
		return nil
	}
	return tokenScopes.stack[len(tokenScopes.stack)-1]
}

// CurrentTokens returns a reactive Tokens reader bound to the nearest KitProvider
// or ThemeScope (including nested ThemeScopes), falling back to TokensOf(ui.Current().Theme()).
// Call inside a view or component builder, and invoke the returned reader inside bindings.
func CurrentTokens() func() Tokens {
	if scoped := peekTokenScope(); scoped != nil {
		return scoped
	}
	window := ui.Current()
	return func() Tokens {
		theme := window.Theme()
		tokenScopes.mu.RLock()
		reader := tokenScopes.byRef[theme]
		tokenScopes.mu.RUnlock()
		if reader != nil {
			return reader()
		}
		return TokensOf(theme)
	}
}

func windowTokensFallback() Tokens {
	return TokensOf(ui.Current().Theme())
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
		spacing      float32
	}
	ui.Watch(func() themeKey {
		preferences := window.Preferences()
		spacing := float32(4)
		if appearance.Spacing != nil {
			spacing = appearance.Spacing.Get()
		}
		return themeKey{appearance.Dark.Get(), appearance.Accent.Get(), preferences.HighContrast, preferences.TextScale, spacing}
	}, func(key, _ themeKey) {
		theme := Palette(key.dark, key.accent).Theme()
		theme.Spacing = key.spacing
		window.SetTheme(theme.WithPreferences(ui.Preferences{HighContrast: key.highContrast, TextScale: key.textScale}))
	})
	ui.Effect(func() {
		progress.Get()
		root.Repaint()
	})
	windowTokens := ui.NewMemo(func() Tokens {
		return Palette(appearance.Dark.Get(), appearance.Accent.Get())
	})
	return root.DrawOver(func(painter *ui.Painter, bounds ui.Rect) {
		if value := progress.Peek(); value < 1 && !painter.ReduceMotion() {
			drawReveal(painter, bounds, previous, reveal, value)
		}
	}).Children(func() {
		defer pushTokenScope(windowTokens.Get)()
		content()
	})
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

// ThemeScope keeps native controls, overlays, and scoped Tokens in the local theme.
func ThemeScope[Theme ui.ThemeValue](theme Theme, content func()) ui.Element {
	parent := peekTokenScope()
	if parent == nil {
		parent = windowTokensFallback
	}
	var reader func() Tokens
	var trackTheme func() *ui.Theme
	switch value := any(theme).(type) {
	case *ui.Theme:
		if value == nil {
			reader = parent
		} else {
			resolved := TokensOf(value)
			reader = func() Tokens { return resolved }
		}
	case func() *ui.Theme:
		reader = func() Tokens {
			if local := value(); local != nil {
				return TokensOf(local)
			}
			return parent()
		}
	case *ui.Signal[*ui.Theme]:
		trackTheme = value.Get
	case *ui.Memo[*ui.Theme]:
		trackTheme = value.Get
	case *ui.Async[*ui.Theme]:
		trackTheme = value.Get
	}
	if trackTheme != nil {
		memo := ui.NewMemo(func() Tokens {
			if local := trackTheme(); local != nil {
				return TokensOf(local)
			}
			return parent()
		})
		reader = memo.Get
		var registered []*ui.Theme
		ui.Watch(trackTheme, func(current, _ *ui.Theme) {
			if current == nil {
				return
			}
			tokenScopes.mu.Lock()
			if tokenScopes.byRef == nil {
				tokenScopes.byRef = map[*ui.Theme]func() Tokens{}
			}
			tokenScopes.byRef[current] = reader
			tokenScopes.mu.Unlock()
			registered = append(registered, current)
		})
		ui.OnCleanup(func() {
			tokenScopes.mu.Lock()
			for _, ref := range registered {
				delete(tokenScopes.byRef, ref)
			}
			tokenScopes.mu.Unlock()
		})
	}
	return ui.Themed(theme).Children(func() {
		defer pushTokenScope(reader)()
		content()
	})
}

func ThemeSwitch(appearance *Appearance, override Override) ui.Element {
	toggleIcon(&override, appearance.Dark, lucide.Sun, lucide.Moon)
	return Button("Dark mode", ButtonOptions{Variant: Ghost, Size: Small, Override: override}).
		Role(ui.RoleToggleButton).Checked(appearance.Dark).OnClick(func() { appearance.Dark.Set(!appearance.Dark.Peek()) })
}
