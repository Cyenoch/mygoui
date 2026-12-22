package headless

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestTabPanelRetainedFade(t *testing.T) {
	index := ui.NewSignal(0)
	builds := 0
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Size(100), s.Background(s.RGB(0, 0, 0))).Children(func() {
			tabs := Tabs(index, "Tabs")
			var second ui.Element
			tabs.List.Children(func() {
				caption(tabs.Tab().Label("A"), "A")
				second = tabs.Tab().Label("B")
				caption(second, "B")
			})
			tabs.Panel(1, second, "Page").Style(s.Size(72), s.Background(s.RGB(255, 255, 255))).Children(func() {
				builds++
				ui.Button("Edit")
			})
		})
	}, 100, 100)
	defer tt.Close()
	for range 2 {
		index.Set(1)
		tt.Frame()
		if err := tt.Focus("Edit"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(32 * time.Millisecond)
		if got := tt.Image().RGBAAt(50, 80).R; got == 0 || got == 255 {
			t.Fatalf("expected partial opacity, got %d", got)
		}
		tt.Advance(200 * time.Millisecond)
		if got := tt.Image().RGBAAt(50, 80).R; got != 255 {
			t.Fatalf("expected opaque panel, got %d", got)
		}
		index.Set(0)
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleButton, "Edit"); ok {
			t.Fatal("hidden button remains accessible")
		}
		tt.Advance(200 * time.Millisecond)
	}
	if builds != 1 {
		t.Fatalf("panel built %d times", builds)
	}
	displayNoReactivityWarnings(t, tt)
}

func TestDisclosureExit(t *testing.T) {
	open := ui.NewSignal(true)
	var below ui.Element
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Size(120), s.Background(s.RGB(0, 0, 0))).Children(func() {
			c := Collapsible(open, "Details")
			caption(c.Trigger, "Details")
			c.Panel(func(panel ui.Element) {
				panel.Style(s.Size(72), s.Background(s.RGB(255, 255, 255)))
				ui.Button("Edit")
			})
			below = ui.Box().Style(s.Height(8))
		})
	}, 120, 120)
	defer tt.Close()
	expanded := below.LayoutBounds().Y
	open.Set(false)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "Edit"); ok {
		t.Fatal("exiting button remains accessible")
	}
	tt.Advance(32 * time.Millisecond)
	partial := below.LayoutBounds().Y
	if got := tt.Image().RGBAAt(50, 65).R; got == 0 || got == 255 {
		t.Fatalf("expected fading panel, got %d", got)
	}
	tt.Advance(200 * time.Millisecond)
	if collapsed := below.LayoutBounds().Y; !(collapsed < partial && partial < expanded) {
		t.Fatalf("sibling position during collapse: %v -> %v -> %v", expanded, partial, collapsed)
	}
	if got := tt.Image().RGBAAt(50, 65).R; got != 0 {
		t.Fatalf("expected empty background, got %d", got)
	}
}
