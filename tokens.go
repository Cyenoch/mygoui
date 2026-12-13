// Package mygoui builds native, retained MyGo controls. Create them in a
// window view and keep application state in caller-owned signals.
package mygoui

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type Accent uint8

const (
	Neutral Accent = iota
	Violet
	Blue
	Green
	Amber
	Orange
	Coral
	Rose
)

func (accent Accent) String() string {
	names := [...]string{"Neutral", "Violet", "Blue", "Green", "Amber", "Orange", "Coral", "Rose"}
	if int(accent) < len(names) {
		return names[accent]
	}
	return fmt.Sprintf("Accent(%d)", accent)
}

type Tones struct {
	Teal, Sky, Orchid, Violet, Rose, Amber, Green s.Color
}

type Tokens struct {
	Background, Surface, SurfaceRaised, SurfaceMuted     s.Color
	BorderSubtle, Border, BorderStrong                   s.Color
	Foreground, TextSecondary, TextMuted                 s.Color
	Accent, AccentStrong, AccentSubtle, AccentForeground s.Color
	Success, Warning, Danger, Info                       s.Color
	Tones                                                Tones
	Resting, Raised, Floating                            s.BoxShadow
	Dark                                                 bool
}

func gray(lightness float32) s.Color { return s.Oklch(lightness, 0, 0) }

var neutrals = [...]s.Color{
	gray(1), gray(.99), gray(.978), gray(.958), gray(.915), gray(.84),
	gray(.72), gray(.59), gray(.46), gray(.34), gray(.23), gray(.15),
}

// NeutralScale returns Arc's absolute ramp from white to near-black.
func NeutralScale() [12]s.Color { return neutrals }

func shadow(offset, blur, alpha float32) s.BoxShadow {
	return s.BoxShadow{Y: offset, Blur: blur, Color: s.RGB(0, 0, 0).Alpha(alpha)}
}

func withSemanticTokens(tokens Tokens) Tokens {
	tokens.Success, tokens.Warning = tokens.Tones.Green, tokens.Tones.Amber
	tokens.Danger, tokens.Info = tokens.Tones.Rose, tokens.Tones.Sky
	return tokens
}

var light = withSemanticTokens(Tokens{
	Background: neutrals[0], Surface: neutrals[0], SurfaceRaised: neutrals[0], SurfaceMuted: neutrals[2],
	BorderSubtle: gray(.965), Border: gray(.935), BorderStrong: gray(.82),
	Foreground: neutrals[11], TextSecondary: neutrals[8], TextMuted: gray(.55),
	Tones: Tones{
		Teal: s.Oklch(.50, .095, 182), Sky: s.Oklch(.51, .11, 240), Orchid: s.Oklch(.52, .17, 322),
		Violet: s.Oklch(.51, .16, 290), Rose: s.Oklch(.53, .18, 10),
		Amber: s.Oklch(.545, .12, 68), Green: s.Oklch(.50, .12, 162),
	},
	Resting: shadow(1, 2, .035), Raised: shadow(6, 18, .065), Floating: shadow(20, 48, .105),
})

var dark = withSemanticTokens(Tokens{
	Dark:       true,
	Background: gray(.19), Surface: gray(.215), SurfaceRaised: gray(.24), SurfaceMuted: gray(.26),
	BorderSubtle: gray(.25), Border: gray(.29), BorderStrong: gray(.40),
	Foreground: gray(.96), TextSecondary: gray(.77), TextMuted: gray(.65),
	Tones: Tones{
		Teal: s.Oklch(.79, .13, 182), Sky: s.Oklch(.79, .095, 236), Orchid: s.Oklch(.76, .15, 322),
		Violet: s.Oklch(.74, .125, 290), Rose: s.Oklch(.71, .155, 8),
		Amber: s.Oklch(.83, .12, 78), Green: s.Oklch(.79, .14, 162),
	},
	Resting: shadow(1, 2, .18), Raised: shadow(8, 22, .22), Floating: shadow(22, 55, .34),
})

var accents = [...]struct{ day, dayStrong, ink, night, nightStrong s.Color }{
	Neutral: {gray(.33), gray(.24), neutrals[0], gray(.80), gray(.91)},
	Violet:  {s.Hex("#7747ff"), s.Hex("#5528ce"), neutrals[0], s.Hex("#a78bff"), s.Hex("#c7b7ff")},
	Blue:    {s.Hex("#0562ef"), s.Hex("#074db7"), neutrals[0], s.Hex("#6ba3ff"), s.Hex("#a4c7ff")},
	Green:   {s.Hex("#0db879"), s.Hex("#087c54"), s.Hex("#102016"), s.Hex("#53dca6"), s.Hex("#93efd0")},
	Amber:   {s.Hex("#f3ad20"), s.Hex("#9c6300"), s.Hex("#20190d"), s.Hex("#ffcb62"), s.Hex("#ffe0a1")},
	Orange:  {s.Hex("#f48120"), s.Hex("#aa4700"), s.Hex("#17130f"), s.Hex("#ffad5e"), s.Hex("#ffd0a0")},
	Coral:   {s.Hex("#f15f55"), s.Hex("#b92c27"), s.Hex("#21110f"), s.Hex("#ff9386"), s.Hex("#ffc1ba")},
	Rose:    {s.Hex("#ed4e9d"), s.Hex("#ae2570"), s.Hex("#250f1b"), s.Hex("#ff8bc5"), s.Hex("#ffc0df")},
}

// Palette returns independent, concrete colors for custom drawing or editing.
// In styles prefer s.Palette, which follows the nearest native theme at paint time.
func Palette(isDark bool, accent Accent) Tokens {
	colors := accents[accent]
	palette := light
	if isDark {
		palette = dark
		palette.Accent, palette.AccentStrong, palette.AccentForeground = colors.night, colors.nightStrong, dark.Background
		palette.AccentSubtle = colors.night.Alpha(.16)
	} else {
		palette.Accent, palette.AccentStrong, palette.AccentForeground = colors.day, colors.dayStrong, colors.ink
		palette.AccentSubtle = colors.day.Alpha(.12)
	}
	return palette
}

// Theme maps tokens to native roles. Hover and press move away from the ink
// to preserve label contrast even on lighter accents with dark labels.
func (tokens Tokens) Theme() *ui.Theme {
	theme := ui.LightTheme()
	if tokens.Dark {
		theme = ui.DarkTheme()
	}
	theme.Background, theme.Surface = tokens.Background, tokens.Surface
	theme.SurfaceHover, theme.SurfacePressed = tokens.SurfaceMuted, tokens.Surface.Mix(tokens.Foreground, .10)
	theme.Text, theme.TextMuted = tokens.Foreground, tokens.TextMuted
	theme.Border, theme.BorderStrong = tokens.Border, tokens.BorderStrong
	theme.Accent, theme.AccentText = tokens.Accent, tokens.AccentForeground
	edge := neutrals[0]
	ink := tokens.AccentForeground
	if 299*int(ink.R)+587*int(ink.G)+114*int(ink.B) > 128000 {
		edge = neutrals[11]
	}
	theme.AccentHover, theme.AccentPressed = tokens.Accent.Mix(edge, .08), tokens.Accent.Mix(edge, .16)
	theme.Focus, theme.Selection = tokens.AccentStrong, tokens.Accent.Alpha(.25)
	theme.Danger, theme.Warning, theme.Success = tokens.Danger, tokens.Warning, tokens.Success
	theme.FontSize, theme.Radius, theme.Spacing = 14, 10, 4
	return theme
}
