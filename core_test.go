package mygoui_test

import (
	"testing"
	"time"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestButtonActivationAndPendingState(t *testing.T) {
	calls := 0
	loading, disabled := ui.NewSignal(false), ui.NewSignal(false)
	var el ui.Element
	tt := ui.NewTester(func() {
		theme.Apply()
		mygoui.Button(mygoui.ButtonOptions{
			Label: "Save", Ref: &el, LoadingFunc: loading.Get, DisabledFunc: disabled.Get,
			OnClick: func() { calls++ },
		})
	}, 320, 160)
	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	if calls != 1 || !tt.Focused("Save") {
		t.Fatalf("pointer activation calls=%d focus=%v", calls, tt.Focused("Save"))
	}
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeySpace)
	if calls != 3 {
		t.Fatalf("keyboard activations=%d, want 3", calls)
	}
	loading.Set(true)
	tt.Frame()
	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	if calls != 3 {
		t.Fatalf("pending control activated: %d", calls)
	}
	loading.Set(false)
	disabled.Set(true)
	tt.Frame()
	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	if calls != 3 {
		t.Fatalf("disabled control activated: %d", calls)
	}
}

func TestButtonLoadingPreservesNaturalWidthAndSiblingPosition(t *testing.T) {
	for _, tc := range []struct {
		name      string
		icons     bool
		iconOnly  bool
		custom    bool
		textScale float32
	}{
		{name: "label", textScale: 1},
		{name: "icons and label", icons: true, textScale: 1},
		{name: "icon only", icons: true, iconOnly: true, textScale: 1},
		{name: "custom content", custom: true, textScale: 1},
		{name: "enlarged text", icons: true, textScale: 1.5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pending := ui.NewSignal(false)
			calls := 0
			tt := ui.NewTester(func() {
				theme.ApplyMode(false)
				ui.Row().Style(s.Padding(20), s.Gap(12)).Children(func() {
					options := mygoui.ButtonOptions{
						Label: "Export selected records", LoadingFunc: pending.Get, IconOnly: tc.iconOnly,
						OnClick: func() { calls++ },
					}
					if tc.icons {
						options.Icon, options.EndIcon = lucide.Download(), lucide.ChevronDown()
					}
					if tc.custom {
						options.Content = func() { ui.Text("Selection: 123 records") }
					}
					mygoui.Button(options)
					ui.Text("After")
				})
			}, 600, 160)
			tt.SetPreferences(ui.Preferences{TextScale: tc.textScale})
			rest := findRect(t, tt, "Export selected records")
			sibling := findRect(t, tt, "After")
			pending.Set(true)
			tt.Frame()
			tt.Advance(200 * time.Millisecond)
			if got := findRect(t, tt, "Export selected records"); got != rest {
				t.Fatalf("pending geometry = %+v, want %+v", got, rest)
			}
			if got := findRect(t, tt, "After"); got != sibling {
				t.Fatalf("pending shifted sibling from %+v to %+v", sibling, got)
			}
			spinner := findRect(t, tt, locale.M().Loading)
			if spinner.X+spinner.W/2 != rest.X+rest.W/2 ||
				spinner.Y+spinner.H/2 != rest.Y+rest.H/2 {
				t.Fatalf("pending spinner is not centered: spinner=%+v button=%+v", spinner, rest)
			}
			if err := tt.Click("Export selected records"); err != nil {
				t.Fatal(err)
			}
			tt.Key(0, ui.KeyEnter)
			if calls != 0 {
				t.Fatalf("pending button activated %d times", calls)
			}
			pending.Set(false)
			tt.Frame()
			if got := findRect(t, tt, "Export selected records"); got != rest {
				t.Fatalf("restored geometry = %+v, want %+v", got, rest)
			}
			if err := tt.Click("Export selected records"); err != nil {
				t.Fatal(err)
			}
			if calls != 1 {
				t.Fatalf("restored button activations = %d, want 1", calls)
			}
		})
	}
}

func TestCardCompositionKeepsActionsIndependent(t *testing.T) {
	calls := 0
	tt := ui.NewTester(func() {
		theme.Apply()
		mygoui.Card(mygoui.CardOptions{}, func() {
			mygoui.CardHeader(func() {
				mygoui.CardTitle("Scheduled reports")
				mygoui.CardDescription("Choose a schedule and destination.")
			})
			mygoui.CardContent(func() {
				mygoui.Typography("Every Monday", mygoui.TypographyOptions{Type: theme.TypeBodySM})
			})
			mygoui.CardFooter(func() {
				mygoui.Button(mygoui.ButtonOptions{Label: "Edit", Variant: mygoui.ButtonSecondary,
					OnClick: func() { calls++ }})
				mygoui.Button(mygoui.ButtonOptions{Label: "Save", OnClick: func() { calls += 10 }})
			})
		})
	}, 360, 420)
	tt.SetPreferences(ui.Preferences{TextScale: 2})
	if err := tt.Click("Edit"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	if calls != 11 {
		t.Fatalf("card action dispatch=%d, want 11", calls)
	}
	if !tt.HasText("Scheduled reports") || !tt.HasText("Every Monday") {
		t.Fatal("card content missing")
	}
}

func TestChipAndBadgeKeepAccessibleText(t *testing.T) {
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Row().Children(func() {
			mygoui.Chip(mygoui.ChipOptions{Label: "Beta", Color: mygoui.ColorAccent, Variant: mygoui.ChipSoft})
			mygoui.Badge(mygoui.BadgeOptions{Label: "9", Variant: mygoui.BadgeDestructive})
		})
	}, 320, 120)
	if !tt.HasText("Beta") || !tt.HasText("9") {
		t.Fatal("chip or badge lost its label")
	}
}

func TestToggleButtonUpdatesCallerStateWithoutCallback(t *testing.T) {
	selected := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		mygoui.ToggleButton(mygoui.ToggleButtonOptions{Label: "Bold", Selected: selected})
	}, 320, 160)
	if err := tt.Click("Bold"); err != nil {
		t.Fatal(err)
	}
	if !selected.Get() {
		t.Fatal("toggle did not update the caller-owned bool")
	}
}

func TestButtonVariantFuncDrivesLinkUnderlineAndGroupBorders(t *testing.T) {
	variant := ui.NewSignal(mygoui.ButtonGhost)
	var linkBtn, segB ui.Element
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Gap(12), s.Padding(12)).Children(func() {
			mygoui.Button(mygoui.ButtonOptions{
				Label:       "Docs",
				VariantFunc: variant.Get,
				Ref:         &linkBtn,
			})
			mygoui.ButtonGroup(mygoui.ButtonGroupOptions{},
				mygoui.ButtonOptions{Label: "A", VariantFunc: variant.Get},
				mygoui.ButtonOptions{Label: "B", VariantFunc: variant.Get, Ref: &segB},
			)
		})
	}, 320, 200)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	tt.Frame()

	variant.Set(mygoui.ButtonLink)
	tt.Frame()
	r := linkBtn.Bounds()
	rest := tt.Image()
	tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	tt.Frame()
	hover := tt.Image()
	diff := 0
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			if rest.RGBAAt(x, y) != hover.RGBAAt(x, y) {
				diff++
			}
		}
	}
	if diff == 0 {
		t.Fatal("button switched to ButtonLink via VariantFunc did not underline on hover")
	}

	variant.Set(mygoui.ButtonOutline)
	tt.MoveTo(ui.Point{X: 0, Y: 0})
	tt.Frame()
	sr := segB.Bounds()
	img := tt.Image()
	// Joined second segment strips its leading border; center-edge pixel should match surface, not border ink.
	edge := img.RGBAAt(int(sr.X), int(sr.Y+sr.H/2))
	inside := img.RGBAAt(int(sr.X)+4, int(sr.Y+sr.H/2))
	if edge != inside {
		t.Fatalf("joined segment switched to ButtonOutline drew shared left border: edge=%+v inside=%+v", edge, inside)
	}
}

func TestButtonUpdatesRadiusOnThemePreferenceChange(t *testing.T) {
	theme.Configure(theme.Preferences{Radius: 1})
	defer theme.Configure(theme.Preferences{})

	var btn ui.Element
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		ui.Box().Style(s.Padding(12)).Children(func() {
			mygoui.Button(mygoui.ButtonOptions{Label: "Go", Variant: mygoui.ButtonPrimary, Ref: &btn})
		})
	}, 200, 100)
	tt.Frame()
	r := btn.Bounds()
	sharpCorner := tt.Image().RGBAAt(int(r.X)+1, int(r.Y)+1)
	bg := tt.Image().RGBAAt(0, 0)
	if sharpCorner == bg {
		t.Fatalf("square corner pixel = %+v, want primary fill distinct from background %+v", sharpCorner, bg)
	}

	theme.UpdatePreferences(func(p *theme.Preferences) { p.Radius = 16 })
	tt.Frame()
	roundCorner := tt.Image().RGBAAt(int(r.X)+1, int(r.Y)+1)
	if roundCorner != bg {
		t.Fatalf("rounded corner pixel = %+v, want background %+v after radius preference update", roundCorner, bg)
	}
}

func TestButtonGroupPreservesFocusAndUpdatesRadiusOnPreferenceChange(t *testing.T) {
	theme.Configure(theme.Preferences{Radius: 1})
	defer theme.Configure(theme.Preferences{})

	var first ui.Element
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		ui.Box().Style(s.Padding(12)).Children(func() {
			mygoui.ButtonGroup(mygoui.ButtonGroupOptions{},
				mygoui.ButtonOptions{Label: "First", Variant: mygoui.ButtonPrimary, Ref: &first},
				mygoui.ButtonOptions{Label: "Second", Variant: mygoui.ButtonPrimary},
			)
		})
	}, 260, 100)
	tt.Frame()
	first.Focus()
	tt.Frame()
	if !first.Focused() {
		t.Fatal("first grouped button did not receive focus")
	}

	r := first.Bounds()
	bg := tt.Image().RGBAAt(0, 0)
	if sharpCorner := tt.Image().RGBAAt(int(r.X)+1, int(r.Y)+1); sharpCorner == bg {
		t.Fatalf("outer corner pixel = %+v, want primary fill distinct from background %+v", sharpCorner, bg)
	}

	theme.UpdatePreferences(func(p *theme.Preferences) { p.Radius = 16 })
	tt.Frame()
	if !first.Focused() {
		t.Fatal("button group dropped keyboard focus when theme radius preference updated")
	}
	if roundCorner := tt.Image().RGBAAt(int(r.X)+1, int(r.Y)+1); roundCorner != bg {
		t.Fatalf("outer corner pixel = %+v, want background %+v after radius preference update", roundCorner, bg)
	}
}
