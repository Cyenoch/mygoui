package uiarc_test

import (
	"math"
	"slices"
	"testing"
	"time"

	kit "github.com/Cyenoch/mygoui/uiarc"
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

func TestBannerChineseNarrowAndLargeTextScale(test *testing.T) {
	for _, tc := range []struct {
		name      string
		width     float32
		textScale float32
		expectRow bool
	}{
		{"WideDesktop", 1200, 1.0, true},
		{"MediumNarrowScaled", 900, 1.5, true},
		{"NarrowScaled", 640, 1.5, false},
		{"SplitPaneNarrowScaled", 416, 1.5, false},
	} {
		test.Run(tc.name, func(test *testing.T) {
			appearance := kit.NewAppearance(false, kit.Blue)
			titleText := "当前尚未登录协作空间，部分云端同步与实时协作功能已暂停"
			descText := "完成账号登录后即可恢复工作区同步与成员状态更新。"
			var primaryClicks, secondaryClicks int
			tester := ui.NewTesterWith(func() {
				kit.KitProvider(appearance, func() {
					kit.Banner(titleText, kit.NoticeOptions{
						Tone:        kit.WarningTone,
						Description: descText,
						Override: kit.Override{
							Trailing: func() {
								kit.Button("立即登录协作账号", kit.ButtonOptions{Size: kit.Small}).OnClick(func() { primaryClicks++ })
								kit.Button("切换本地浏览模式", kit.ButtonOptions{Size: kit.Small, Variant: kit.Secondary}).OnClick(func() { secondaryClicks++ })
							},
						},
					})
				})
			}, tc.width, 400, ui.TesterOptions{ReduceMotion: true})
			checkRetained(test, tester)
			tester.SetPreferences(ui.Preferences{TextScale: tc.textScale})

			banner, hasBanner := tester.Find(titleText)
			desc, hasDesc := tester.Find(descText)
			btn1, hasBtn1 := tester.Find("立即登录协作账号")
			btn2, hasBtn2 := tester.Find("切换本地浏览模式")
			if !hasBanner || !hasDesc || !hasBtn1 || !hasBtn2 {
				test.Fatalf("missing banner parts: banner=%v desc=%v btn1=%v btn2=%v", hasBanner, hasDesc, hasBtn1, hasBtn2)
			}
			// Must not overflow horizontally beyond the viewport or banner bounds.
			for name, b := range map[string]ui.Rect{
				"banner": banner, "desc": desc, "btn1": btn1, "btn2": btn2,
			} {
				if b.X < -0.5 || b.X+b.W > tc.width+0.5 || b.X+b.W > banner.X+banner.W+0.5 {
					test.Fatalf("%s overflowed horizontally at width=%g scale=%g: %v (banner=%v)", name, tc.width, tc.textScale, b, banner)
				}
			}
			// Description must keep readable horizontal room (not squeezed into 1-2 char vertical column).
			minReadableW := float32(200)
			if tc.width <= 420 {
				minReadableW = 280
			}
			if desc.W < minReadableW {
				test.Fatalf("Chinese description squeezed too narrow (%g < %g) at width=%g scale=%g: desc=%v btn1=%v btn2=%v",
					desc.W, minReadableW, tc.width, tc.textScale, desc, btn1, btn2)
			}
			if tc.expectRow {
				// On wide desktop, actions stay on the same row as the text block.
				if btn1.Y >= desc.Y+desc.H {
					test.Fatalf("expected single-row banner on wide layout, wrapped: desc=%v btn1=%v", desc, btn1)
				}
			} else {
				// On narrow + 1.5x scaled layouts, actions wrap cleanly below the text block.
				if btn1.Y < desc.Y+desc.H-0.5 {
					test.Fatalf("expected actions to wrap below Chinese text at width=%g scale=%g: desc=%v btn1=%v", tc.width, tc.textScale, desc, btn1)
				}
			}
			if err := tester.Click("立即登录协作账号"); err != nil {
				test.Fatal(err)
			}
			if err := tester.Click("切换本地浏览模式"); err != nil {
				test.Fatal(err)
			}
			if primaryClicks != 1 || secondaryClicks != 1 {
				test.Fatalf("unexpected clicks: %d, %d", primaryClicks, secondaryClicks)
			}
		})
	}

	// Trailing wrapped in a Row by the caller behaves identically.
	test.Run("TrailingRowNarrowScaled", func(test *testing.T) {
		appearance := kit.NewAppearance(false, kit.Blue)
		titleText := "接管提示：当前节点由远端协作会话接管中"
		tester := ui.NewTesterWith(func() {
			kit.KitProvider(appearance, func() {
				kit.Banner(titleText, kit.NoticeOptions{
					Tone: kit.InfoTone,
					Override: kit.Override{
						Trailing: func() {
							ui.Row().Style(style.Gap(8)).Children(func() {
								kit.Button("取消接管", kit.ButtonOptions{Size: kit.Small, Variant: kit.Secondary})
								kit.Button("查看运行状态", kit.ButtonOptions{Size: kit.Small})
							})
						},
					},
				})
			})
		}, 640, 300, ui.TesterOptions{ReduceMotion: true})
		checkRetained(test, tester)
		tester.SetPreferences(ui.Preferences{TextScale: 1.5})
		banner, ok := tester.Find(titleText)
		btn1, hasBtn1 := tester.Find("取消接管")
		btn2, hasBtn2 := tester.Find("查看运行状态")
		if !ok || !hasBtn1 || !hasBtn2 {
			test.Fatalf("missing banner or action buttons: %v %v %v", ok, hasBtn1, hasBtn2)
		}
		if banner.X+banner.W > 640.5 || btn2.X+btn2.W > 640.5 {
			test.Fatalf("banner or trailing row overflowed 640 DIP: banner=%v btn2=%v", banner, btn2)
		}
		if btn1.Y < banner.Y+10 {
			test.Fatalf("unexpected button placement: banner=%v btn1=%v", banner, btn1)
		}
	})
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

func TestProgressAndUsageMeterRangeTransitions(t *testing.T) {
	type ratio float32
	value := ui.NewSignal(-1.0)
	tester := ui.NewTesterWith(func() {
		ui.Column().Children(func() {
			kit.ProgressWith(value, kit.ProgressOptions{Label: "Upload", ShowValue: true})
			kit.Progress(ratio(.25), "Quarter")
			kit.UsageMeter(value, kit.UsageMeterOptions{Label: "Quota", Max: 2})
		})
	}, 280, 180, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	if bar, ok := tester.AccessByRole(ui.RoleProgress, "Quarter"); !ok || bar.Now != .25 {
		t.Fatalf("named float32 lost its value: %+v", bar)
	}
	for _, tc := range []struct {
		value, progress, meter float64
		header, reading        string
	}{
		{-1, -1, 0, "…", "0%"},
		{.5, .5, .5, "50%", "25%"},
		{3, 1, 2, "100%", "150%"},
		{math.NaN(), 0, 0, "…", "0%"},
	} {
		value.Set(tc.value)
		tester.Frame()
		bar, found := tester.AccessByRole(ui.RoleProgress, "Upload")
		if !found || bar.Min != 0 || bar.Max != 1 {
			t.Fatalf("progress range at %v: %+v", tc.value, bar)
		}
		if tc.progress < 0 && !(bar.Now < bar.Min) || tc.progress >= 0 && bar.Now != tc.progress {
			t.Fatalf("progress at %v: %+v", tc.value, bar)
		}
		meter, found := tester.AccessByRole(ui.RoleMeter, "Quota")
		if !found || meter.Min != 0 || meter.Max != 2 || meter.Now != tc.meter {
			t.Fatalf("meter at %v: %+v", tc.value, meter)
		}
		if !tester.HasExactText(tc.header) || !tester.HasExactText(tc.reading) {
			t.Fatalf("readings at %v: %v", tc.value, tester.Texts())
		}
	}
}

func TestReducedMotionLoadingIndicatorsRest(test *testing.T) {
	tester := ui.NewTesterWith(func() {
		ui.Column().Children(func() {
			kit.Spinner("Loading")
			kit.SpinnerWith(kit.Large, "Large loading")
			kit.Skeleton(style.Width(120))
			kit.ProgressCircle(ui.NewSignal(.5), "Sync", kit.ProgressCircleOptions{ShowValue: true})
			kit.UsageMeter(ui.NewSignal(85.0), kit.UsageMeterOptions{Label: "Storage", Unit: "GB", Max: 100})
		})
	}, 320, 260, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)
	if _, found := tester.AccessByRole(ui.RoleProgress, "Loading"); !found {
		test.Fatal("static indicator lost its progress semantics")
	}
	if _, found := tester.AccessByRole(ui.RoleMeter, "Storage"); !found {
		test.Fatal("missing RoleMeter on UsageMeter")
	}
	if !tester.HasExactText("50%") {
		test.Fatalf("missing circle text: %v", tester.Texts())
	}
	tester.Frame()
	if tester.FrameRequested() || tester.Timers() != 0 {
		test.Fatal("reduced motion kept loading animations running")
	}
	if storageEl, found := tester.Find("85 / 100 GB"); found {
		tester.MoveTo(storageEl.Center())
		tester.Advance(700 * time.Millisecond)
		if !tester.HasExactText("Near limit") {
			test.Fatalf("expected Near limit tooltip on UsageMeter hover, texts=%v", tester.Texts())
		}
	}
}

func TestAlertCalloutBannerDismissLoadingOverlayAndResult(test *testing.T) {
	dismissed := 0
	busy := ui.NewSignal(true)
	clicks := 0
	retried := 0
	tester := ui.NewTesterWith(func() {
		ui.Column().Style(style.Padding(12), style.Gap(10)).Children(func() {
			kit.Alert("Sync paused", kit.NoticeOptions{
				Tone:        kit.WarningTone,
				Description: "Reconnect to resume.",
				OnDismiss:   func() { dismissed++ },
			})
			kit.Callout("Tip", kit.NoticeOptions{Tone: kit.InfoTone, Description: "Inline note."})
			kit.Banner("Maintenance", kit.NoticeOptions{Inverted: true, OnDismiss: func() { dismissed++ }})
			kit.LoadingOverlay(busy, kit.LoadingOverlayOptions{Label: "Refreshing", ShowLabel: true}, func() {
				kit.Button("Underlying", kit.ButtonOptions{}).OnClick(func() { clicks++ })
			})
			kit.Result(kit.ResultOptions{
				Tone:        kit.SuccessTone,
				Title:       "Published",
				Description: "Live for all members.",
				Actions:     func() { kit.Button("Done", kit.ButtonOptions{}).OnClick(func() { retried++ }) },
			})
		})
	}, 460, 560, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)

	// Dismiss Alert.
	if err := tester.Click("Dismiss"); err != nil {
		test.Fatal(err)
	}
	if dismissed != 1 {
		test.Fatalf("expected 1 dismiss, got %d", dismissed)
	}
	// While LoadingOverlay is visible, clicks on Underlying button are blocked.
	_ = tester.Click("Underlying")
	if clicks != 0 {
		test.Fatalf("LoadingOverlay allowed click through while busy: %d", clicks)
	}
	busy.Set(false)
	tester.Frame()
	if err := tester.Click("Underlying"); err != nil {
		test.Fatal(err)
	}
	if clicks != 1 {
		test.Fatalf("Underlying button did not respond after LoadingOverlay hid: %d", clicks)
	}
	if err := tester.Click("Done"); err != nil {
		test.Fatal(err)
	}
	if retried != 1 || !tester.HasExactText("Published") {
		test.Fatal("Result action failed")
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

func TestUsageMeterCustomLabels(t *testing.T) {
	val := ui.NewSignal(50.0)
	tester := ui.NewTesterWith(func() {
		ui.Column().Style(style.Width(220), style.Padding(12), style.Gap(12)).Children(func() {
			kit.ProgressWith(ui.NewSignal(0.5), kit.ProgressOptions{Label: "Bundle upload", ShowValue: true})
			kit.UsageMeter(val, kit.UsageMeterOptions{
				Label:          "显存",
				Unit:           "GB",
				Max:            100,
				NearLimitLabel: "接近上限",
				OverLimitLabel: "超出上限",
			})
			kit.UsageMeter(ui.NewSignal(85.0), kit.UsageMeterOptions{
				Label: "Default meter",
				Max:   100,
			})
		})
	}, 260, 220, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	tester.Frame()

	meterBefore, ok1 := tester.AccessByRole(ui.RoleMeter, "")
	defaultBefore, ok2 := tester.Find("Default meter")
	if !ok1 || !ok2 {
		t.Fatalf("missing meter elements: %v %v", ok1, ok2)
	}

	val.Set(85.0)
	tester.Frame()
	if meterVal, found := tester.Find("85 / 100 GB"); found {
		tester.MoveTo(meterVal.Center())
		tester.Advance(700 * time.Millisecond)
		if !tester.HasExactText("接近上限") {
			t.Fatalf("expected custom near-limit tooltip on hover: %v", tester.Texts())
		}
	}
	if defVal, found := tester.Find("85%"); found {
		tester.MoveTo(defVal.Center())
		tester.Advance(700 * time.Millisecond)
		if !tester.HasExactText("Near limit") {
			t.Fatalf("expected default near-limit tooltip on hover: %v", tester.Texts())
		}
	}

	val.Set(98.0)
	tester.Frame()
	if meterVal, found := tester.Find("98 / 100 GB"); found {
		tester.MoveTo(meterVal.Center())
		tester.Advance(700 * time.Millisecond)
		if !tester.HasExactText("超出上限") {
			t.Fatalf("expected custom over-limit tooltip on hover: %v", tester.Texts())
		}
	}
	meterAfter, _ := tester.AccessByRole(ui.RoleMeter, "")
	defaultAfter, _ := tester.Find("Default meter")
	if meterAfter.Bounds != meterBefore.Bounds || defaultAfter != defaultBefore {
		t.Fatalf("UsageMeter geometry shifted across thresholds: meter %v->%v below %v->%v",
			meterBefore.Bounds, meterAfter.Bounds, defaultBefore, defaultAfter)
	}
}

func TestProgressWithZeroLayoutShift(t *testing.T) {
	prog := ui.NewSignal(0.42)
	tester := ui.NewTesterWith(func() {
		ui.Column().Style(style.Width(200), style.Padding(12), style.Gap(10)).Children(func() {
			kit.ProgressWith(prog, kit.ProgressOptions{Label: "Asset archive upload", ShowValue: true})
			kit.Button("After progress", kit.ButtonOptions{})
		})
	}, 240, 140, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	tester.Frame()

	lblBefore, _ := tester.Find("Asset archive upload")
	btnBefore, _ := tester.Find("After progress")
	prog.Set(1.0)
	tester.Frame()
	lblAfter, _ := tester.Find("Asset archive upload")
	btnAfter, _ := tester.Find("After progress")
	if lblAfter.H != lblBefore.H || btnAfter.Y != btnBefore.Y {
		t.Fatalf("ProgressWith shifted layout at 100%%: lbl %v->%v btn %v->%v",
			lblBefore, lblAfter, btnBefore, btnAfter)
	}
}
