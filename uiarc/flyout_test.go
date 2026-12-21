package uiarc_test

import (
	"testing"

	kit "github.com/Cyenoch/mygoui/uiarc"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestNewFlyoutValidationAndErrorPaths(t *testing.T) {
	if _, err := kit.NewFlyout(kit.FlyoutOptions{Width: 200, Height: 200}); err == nil {
		t.Fatal("expected error when neither Parent, Tray, nor Panel is provided")
	}
	if _, err := kit.NewFlyout(kit.FlyoutOptions{Panel: true, Width: 0, Height: 200}); err == nil {
		t.Fatal("expected error for non-positive width without FitContent")
	}
	if _, err := kit.NewFlyout(kit.FlyoutOptions{Panel: true, Width: 200, Height: 200, Placement: mygo.Placement("invalid")}); err == nil {
		t.Fatal("expected error for unknown placement")
	}
}

func TestFlyoutAnchorZoomConversionAndSurface(t *testing.T) {
	appearance := kit.NewAppearance(false, kit.Neutral)
	var anchorEl ui.Element
	var gotRect mygo.Rectangle
	tester := ui.NewTesterWith(func() {
		kit.KitProvider(appearance, func() {
			ui.Column().Style(s.Padding(20), s.Gap(12)).Children(func() {
				kit.Button("Trigger", kit.ButtonOptions{}).Ref(&anchorEl).OnClick(func() {
					gotRect = kit.FlyoutAnchor(anchorEl)
				})
				kit.FlyoutSurface(kit.FlyoutSurfaceOptions{
					Title:       "Appearance",
					Description: "Theme and density",
					Body:        func() { ui.Text("Light / Dark") },
					Footer:      func() { kit.Button("Done", kit.ButtonOptions{Size: kit.Small}) },
				})
			})
		})
	}, 420, 400, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)

	tester.SetZoom(1.5)
	tester.Click("Trigger")
	b := anchorEl.Bounds()
	if gotRect.Width <= int(b.W) || gotRect.X <= int(b.X) {
		t.Fatalf("expected FlyoutAnchor to scale bounds %v by 1.5x zoom, got %+v", b, gotRect)
	}
	if !tester.HasExactText("Appearance") || !tester.HasExactText("Light / Dark") || !tester.HasExactText("Done") {
		t.Fatalf("missing FlyoutSurface sections: %v", tester.Texts())
	}

	// Vibrancy makes FlyoutSurface transparent so native material shines through.
	tester.SetVibrancy(true)
	if !tester.HasExactText("Appearance") {
		t.Fatal("FlyoutSurface lost content under Vibrancy")
	}
}
