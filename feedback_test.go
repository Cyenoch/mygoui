package mygoui_test

import (
	"slices"
	"testing"

	kit "github.com/Cyenoch/mygoui"
	style "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestInfoTonePaintsSkyIconInLightAndDark(test *testing.T) {
	appearance := kit.NewAppearance(false, kit.Blue)
	tester := ui.NewTesterWith(func() {
		kit.KitProvider(appearance, func() {
			ui.Column().Style(style.Gap(8)).Children(func() {
				kit.Alert("Info alert", kit.NoticeOptions{Tone: kit.InfoTone})
				kit.Callout("Info callout", kit.NoticeOptions{Tone: kit.InfoTone})
				kit.Banner("Info banner", kit.NoticeOptions{Tone: kit.InfoTone})
			})
		})
	}, 320, 260, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)
	findIconPixel := func(label string, want style.Color) (int, int) {
		test.Helper()
		box, found := tester.Find(label)
		if !found {
			test.Fatalf("missing %s", label)
		}
		frame := tester.Image()
		minX, maxX := int(box.X)+12, int(box.X)+38
		minY, maxY := int(box.Y), int(box.Y+box.H)
		for y := minY; y < maxY; y++ {
			for x := minX; x < maxX; x++ {
				pixel := frame.RGBAAt(x, y)
				if pixel.R == want.R && pixel.G == want.G && pixel.B == want.B {
					return x, y
				}
			}
		}
		test.Fatalf("%s: no pixel matched Sky info color %v in icon area (%d..%d, %d..%d)",
			label, want, minX, maxX, minY, maxY)
		return 0, 0
	}
	labels := []string{"Info alert", "Info callout", "Info banner"}
	coords := make([][2]int, len(labels))
	lightWant := kit.Palette(false, kit.Blue).Info
	for i, label := range labels {
		x, y := findIconPixel(label, lightWant)
		coords[i] = [2]int{x, y}
		checkColor(test, tester, x, y, lightWant)
	}
	before := tester.Stats().Made
	appearance.Dark.Set(true)
	tester.Frame()
	if tester.Stats().Made != before {
		test.Fatal("theme switch remounted info notices")
	}
	darkWant := kit.Palette(true, kit.Blue).Info
	for i := range labels {
		checkColor(test, tester, coords[i][0], coords[i][1], darkWant)
	}
}

func TestFeedbackAnnouncements(test *testing.T) {
	message := ui.NewSignal("Saving")
	warning := ui.NewSignal(false)
	tester := ui.NewTesterWith(func() {
		ui.Column().Children(func() {
			kit.Banner(message, kit.NoticeOptions{})
			ui.Show(warning, func() {
				kit.Alert("Connection lost", kit.NoticeOptions{Tone: kit.ErrorTone})
			})
		})
	}, 400, 240, ui.TesterOptions{})
	checkRetained(test, tester)
	tester.UseScreenReader()
	message.Set("Saved")
	tester.Frame()
	if notices := tester.Announcements(); !slices.Contains(notices, "Saved") {
		test.Fatalf("missing polite status: %v", notices)
	}
	warning.Set(true)
	tester.Frame()
	if alerts := tester.Alerts(); !slices.Equal(alerts, []string{"Connection lost"}) {
		test.Fatalf("expected one urgent announcement: %v", alerts)
	}
}

func TestFeedbackActionsAndSlots(test *testing.T) {
	var created bool
	tester := ui.NewTesterWith(func() {
		ui.Column().Children(func() {
			kit.Callout("Read only", kit.NoticeOptions{
				Tone: kit.WarningTone,
				Icon: kit.Slot{Render: func() ui.Element { return ui.Text("!") }},
			})
			kit.EmptyState("No projects", kit.NoticeOptions{
				Description: "Start with a blank project.",
				Override: kit.Override{Trailing: func() {
					kit.Button("Create", kit.ButtonOptions{}).OnClick(func() { created = true })
				}},
			})
		})
	}, 400, 320, ui.TesterOptions{})
	checkRetained(test, tester)
	if !tester.HasExactText("!") || !tester.HasExactText("Start with a blank project.") {
		test.Fatal("missing custom icon or description")
	}
	tester.Key(0, ui.KeyTab)
	tester.Key(0, ui.KeyEnter)
	if !created {
		test.Fatal("empty state action was unreachable by keyboard")
	}
}

func TestEmptyStateCentersCompactGroup(test *testing.T) {
	tester := ui.NewTesterWith(func() {
		kit.EmptyState("No projects", kit.NoticeOptions{
			Description: "Create your first project.",
			Icon:        kit.Slot{Render: func() ui.Element { return ui.Box().Label("Icon").Style(style.Size(20)) }},
			Override: kit.Override{
				Style:    []style.Attr{style.Height(style.Fill)},
				Trailing: func() { kit.Button("Create", kit.ButtonOptions{}) },
			},
		})
	}, 400, 480, ui.TesterOptions{})
	checkRetained(test, tester)
	icon, hasIcon := tester.Find("Icon")
	description, hasDescription := tester.Find("Create your first project.")
	action, hasAction := tester.Find("Create")
	if !hasIcon || !hasDescription || !hasAction {
		test.Fatal("missing empty state content")
	}
	gap := action.Y - description.Y - description.H
	center := (icon.Y + action.Y + action.H) / 2
	if gap < 0 || gap > action.H || center < 239 || center > 241 {
		test.Fatalf("expected compact group centered at 240, got gap %g and center %g", gap, center)
	}
}

func TestProgressUpdatesWithoutReflow(test *testing.T) {
	value := ui.NewSignal(.25)
	tester := ui.NewTesterWith(func() {
		kit.Progress(value, "Upload", style.Width(180))
	}, 300, 80, ui.TesterOptions{})
	checkRetained(test, tester)
	before := tester.Stats()
	value.Set(.75)
	tester.Frame()
	after := tester.Stats()
	bar, found := tester.AccessByRole(ui.RoleProgress, "Upload")
	if !found || bar.Now != .75 || bar.Bounds.W != 180 {
		test.Fatalf("unexpected progress: %+v", bar)
	}
	if after.Made != before.Made || after.Arranged != before.Arranged {
		test.Fatal("progress update recreated or reflowed the view")
	}
}

func TestReducedMotionLoadingIndicatorsRest(test *testing.T) {
	tester := ui.NewTesterWith(func() {
		ui.Column().Children(func() {
			kit.Spinner("Loading")
			kit.Skeleton(style.Width(120))
		})
	}, 220, 100, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)
	if _, found := tester.AccessByRole(ui.RoleProgress, "Loading"); !found {
		test.Fatal("static indicator lost its progress semantics")
	}
	tester.Frame()
	if tester.FrameRequested() || tester.Timers() != 0 {
		test.Fatal("reduced motion kept loading animations running")
	}
}

func BenchmarkRetainedProgress(bench *testing.B) {
	value := ui.NewSignal(.25)
	tester := ui.NewTesterWith(func() { kit.Progress(value, "Upload") }, 260, 80, ui.TesterOptions{})
	bench.Cleanup(tester.Close)
	bench.ReportAllocs()
	for bench.Loop() {
		value.Set(1 - value.Peek())
		tester.Frame()
	}
}
