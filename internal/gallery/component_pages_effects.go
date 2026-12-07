package gallery

import (
	"fmt"

	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/effect"
	"github.com/Cyenoch/mygoui/form"
	"github.com/Cyenoch/mygoui/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// effectsState is the caller-owned state behind the effect demos.
type effectsState struct {
	maskFallback *ui.Signal[bool]

	loading    *ui.Signal[bool]
	loadingSet bool
	pulse      *ui.Signal[bool]

	revealRun      *ui.Signal[int]
	revealForward  *ui.Signal[bool]
	revealFallback *ui.Signal[bool]
}

func effectsDemo(body func(st *effectsState)) func(*State) {
	return func(s *State) {
		st := StateOf[effectsState](s, "effects")
		if !st.loadingSet {
			st.loadingSet = true
			st.maskFallback = ui.NewSignal(false)
			st.loading = ui.NewSignal(true)
			st.pulse = ui.NewSignal(false)
			st.revealRun = ui.NewSignal(0)
			st.revealForward = ui.NewSignal(false)
			st.revealFallback = ui.NewSignal(false)
		}
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.Space12)).Children(func() { body(st) })
	}
}

func effectSwitches(body func()) {
	ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Align(style.Center), style.Gap(theme.Space16)).Children(body)
}

// effectBackdrop is a varied background, which a mask lets through and an
// overpainted surface colour cannot match.
func effectBackdrop(body func()) {
	c := ui.Current()
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Radius(func() float32 { return theme.RadiusScale().LG })).
		Draw(func(p *ui.Painter, r ui.Rect) {
			t := theme.ColorsFor(c)
			from, to := t.InfoSoft.Over(t.Background), t.SuccessSoft.Over(t.Background)
			p.FillGradient(r, ui.LinearGradient{From: from, To: to, Angle: 90}, theme.RadiusScale().LG)
		}).Children(body)
}

func maskListBody(st *effectsState) {
	effectSwitches(func() {
		form.Switch(form.SwitchOptions{On: st.maskFallback, Label: "Fallback"})
	})
	effectBackdrop(func() {
		ui.DynamicOn(st.maskFallback.Get, func(fallback bool) {
			radius := theme.RadiusScale().LG
			// Clip cuts the overflowing rows in the fallback, as the effect's
			// layer does on the shader path.
			list := ui.Column().Style(style.Width(style.Fill), style.Height(theme.Scale(184)), style.Padding(theme.Space12), style.Gap(theme.Space8), style.Radius(func() float32 { return theme.RadiusScale().LG }), style.Overflow(style.Clip))
			list.Children(func() {
				for i := range 5 {
					mygoui.Button(mygoui.ButtonOptions{
						Label: fmt.Sprintf("Release 2.%d", 6-i), Variant: mygoui.ButtonOutline, FullWidth: true,
					}).Key(i)
				}
			})
			effect.Mask(list, effect.MaskOptions{
				Edges: effect.EdgeBottom, Size: 48, Radius: radius, Fallback: fallback,
			})
		})
	})
}

func maskSidesBody(st *effectsState) {
	effectBackdrop(func() {
		ui.DynamicOn(st.maskFallback.Get, func(fallback bool) {
			strip := ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(theme.Space12), style.Gap(theme.Space8), style.Overflow(style.Clip))
			strip.Children(func() {
				for _, tag := range []string{"macOS", "Windows", "Linux", "WebAssembly", "arm64", "amd64", "Metal", "Direct3D", "OpenGL"} {
					mygoui.Badge(mygoui.BadgeOptions{Label: tag, Variant: mygoui.BadgeOutline}).Key(tag)
				}
			})
			effect.Mask(strip, effect.MaskOptions{
				Edges: effect.EdgeLeft | effect.EdgeRight, Fallback: fallback,
			})
		})
	})
}

// effectSurface is the card a loading or arriving block sits on.
func effectSurface(body func()) {
	c := ui.Current()
	ui.Column().Style(
		style.Width(style.Fill), style.MinWidth(0), style.Padding(theme.Space16),
		style.Radius(func() float32 { return theme.RadiusScale().LG }),
		style.Background(func() style.Color { return theme.ColorsFor(c).Surface }),
		style.BorderWidth(theme.Hairline),
		style.BorderColor(func() style.Color { return theme.ColorsFor(c).Border }),
	).Children(body)
}

// effectPlaceholder is a loading card in the application's own layout.
func effectPlaceholder() ui.Element {
	row := ui.Row().Style(style.Width(style.Fill), style.Gap(theme.Space12), style.Align(style.Start))
	row.Children(func() {
		mygoui.Skeleton(mygoui.SkeletonOptions{Width: 40, Height: 40, Circle: true, Animation: mygoui.SkeletonNone})
		ui.Column().Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Gap(theme.Space8)).Children(func() {
			for _, width := range []float32{180, 0, 120} {
				mygoui.Skeleton(mygoui.SkeletonOptions{Width: width, Height: 12, Animation: mygoui.SkeletonNone}).Key(width)
			}
		})
	})
	return row
}

func shimmerBody(st *effectsState) {
	effectSwitches(func() {
		form.Switch(form.SwitchOptions{On: st.loading, Label: "Loading"})
		form.Switch(form.SwitchOptions{On: st.pulse, Label: "Pulse"})
	})
	effectSurface(func() {
		ui.Dynamic(func() {
			if !st.loading.Get() {
				ui.Column().Style(style.Gap(theme.Space4)).Children(func() {
					mygoui.Typography("Ada Lovelace", mygoui.TypographyOptions{Type: theme.TypeH6})
					mygoui.Paragraph("Wrote the first published program.", true)
				})
				return
			}
			placeholder := effectPlaceholder().Label("Loading profile").Busy(true)
			effect.Shimmer(placeholder, effect.ShimmerOptions{Pulse: st.pulse.Get()})
		})
	})
}

func revealBody(st *effectsState) {
	effectSwitches(func() {
		mygoui.Button(mygoui.ButtonOptions{
			Label: "Generate", Variant: mygoui.ButtonSecondary, Size: theme.ButtonSmall,
			OnClick: func() { st.revealRun.Update(func(n int) int { return n + 1 }) },
		})
		form.Switch(form.SwitchOptions{On: st.revealForward, Label: "Forward"})
		form.Switch(form.SwitchOptions{On: st.revealFallback, Label: "Fallback"})
	})
	ui.Show(func() bool { return st.revealRun.Get() > 0 }, func() {
		effectSurface(func() {
			ui.Dynamic(func() {
				run := st.revealRun.Get()
				direction := effect.RevealDown
				if st.revealForward.Get() {
					direction = effect.RevealForward
				}
				// A new key is a new element, so each run reveals again.
				summary := ui.Column().Key(run).Style(style.Width(style.Fill), style.Gap(theme.Space4))
				summary.Children(func() {
					mygoui.Typography(fmt.Sprintf("Summary %d", run), mygoui.TypographyOptions{Type: theme.TypeH6})
					mygoui.Paragraph("Build finished in 42 seconds. 128 tests passed, none skipped. Artifacts were uploaded to the release bucket and signed.", true)
				})
				effect.Reveal(summary, effect.RevealOptions{Direction: direction, Fallback: st.revealFallback.Get()})
			})
		})
	})
}

func init() {
	RegisterComponent(ComponentPage{
		ID: "mask", Title: "Mask", Group: "Foundations", Order: 103,
		Description: "Fades the edges of any element to transparency where its content is cut.",
		Examples: []ComponentExample{
			{Title: "Bottom edge over a gradient", Demo: effectsDemo(maskListBody)},
			{Title: "Both sides", Demo: effectsDemo(maskSidesBody)},
		},
		Code: `preview := ui.Column().Style(style.Height(184), style.Radius(10), style.Overflow(style.Clip))
preview.Children(func() { /* rows that continue past the bottom */ })
effect.Mask(preview, effect.MaskOptions{
    Edges:  effect.EdgeBottom,
    Size:   48,
    Radius: 10,
})`,
		Params: []ComponentParam{
			{"e", "ui.Element", "required", "The element to fade, after its children and styling. Use ScrollFade for a scroll viewport."},
			{"Edges", "effect.Edges", "all", "Physical EdgeTop, EdgeRight, EdgeBottom and EdgeLeft flags."},
			{"Size", "float32", "Effects.FadeEdge", "Fade depth in DIPs."},
			{"Surface", "ui.Color", "shadow", "Opaque color behind the element; the fallback blends into it."},
			{"Radius", "float32", "0", "The element's corner radius, which the fallback follows."},
			{"Fallback", "bool", "false", "Shades the edges instead of masking them, as without a GPU."},
		},
		Tokens: []string{"Foreground"},
	})

	RegisterComponent(ComponentPage{
		ID: "shimmer", Title: "Shimmer", Group: "Foundations", Order: 104,
		Description: "One loading highlight across placeholders in your own layout.",
		Examples: []ComponentExample{
			{Title: "Loading card", Demo: effectsDemo(shimmerBody)},
		},
		Code: `var loading bool

line := mygoui.SkeletonOptions{Height: 12, Animation: mygoui.SkeletonNone}
placeholder := ui.Column().Style(style.Gap(8)).Label("Loading profile").Busy(true)
placeholder.Children(func() {
    mygoui.Skeleton(line)
    mygoui.Skeleton(line)
})
if loading {
    effect.Shimmer(placeholder, effect.ShimmerOptions{})
}`,
		Params: []ComponentParam{
			{"e", "ui.Element", "required", "The element holding the placeholders; apply it only while loading."},
			{"Pulse", "bool", "false", "Fades the content to half and back instead of sweeping a band."},
		},
		Tokens: []string{"MutedBackground"},
	})

	RegisterComponent(ComponentPage{
		ID: "reveal", Title: "Reveal", Group: "Foundations", Order: 105,
		Description: "Wipes arriving content in once, behind a soft front.",
		Examples: []ComponentExample{
			{Title: "Arriving summary", Demo: effectsDemo(revealBody)},
		},
		Code: `var arrived bool

if arrived {
    summary := ui.Column().Style(style.Gap(4))
    summary.Children(func() { /* the content that arrived */ })
    effect.Reveal(summary, effect.RevealOptions{})
}`,
		Params: []ComponentParam{
			{"e", "ui.Element", "required", "Content that arrives; it reveals when first built."},
			{"Direction", "effect.RevealDirection", "RevealDown", "RevealDown, RevealUp, RevealForward or RevealBackward."},
			{"Fallback", "bool", "false", "Fades in without a travelling front, as under reduced motion."},
		},
	})
}
