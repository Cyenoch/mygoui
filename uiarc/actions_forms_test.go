package uiarc_test

import (
	"context"
	"errors"
	"image/color"
	"math"
	"slices"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/Cyenoch/mygoicons/lucide"
	kit "github.com/Cyenoch/mygoui/uiarc"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestButtonGroupSharedSinglePixelBorderAndOrientations(t *testing.T) {
	var clicked []string
	for _, orientation := range []kit.ButtonGroupOrientation{kit.ButtonGroupHorizontal, kit.ButtonGroupVertical} {
		clicked = nil
		tester := ui.NewTesterWith(func() {
			kit.ButtonGroup([]kit.ButtonGroupItem{
				{Label: "First", OnClick: func() { clicked = append(clicked, "first") }},
				{Label: "Second", OnClick: func() { clicked = append(clicked, "second") }},
				{Label: "Disabled", Disabled: true, OnClick: func() { clicked = append(clicked, "disabled") }},
			}, kit.ButtonGroupOptions{
				Label:       "Actions",
				Orientation: orientation,
			})
		}, 400, 260, ui.TesterOptions{ReduceMotion: true})
		checkRetained(t, tester)
		tester.Frame()

		b1, ok1 := tester.Find("First")
		b2, ok2 := tester.Find("Second")
		if !ok1 || !ok2 {
			t.Fatalf("missing segments in orientation %v", orientation)
		}
		if orientation == kit.ButtonGroupHorizontal {
			// Adjacent segments overlap by 1px so their right/left borders share 1px seam (b2.X == b1.X+b1.W-1).
			if diff := (b1.X + b1.W) - b2.X; diff < 0.9 || diff > 1.1 {
				t.Fatalf("expected 1px shared horizontal border overlap, got %v (b1=%v b2=%v)", diff, b1, b2)
			}
		} else {
			if diff := (b1.Y + b1.H) - b2.Y; diff < 0.9 || diff > 1.1 {
				t.Fatalf("expected 1px shared vertical border overlap, got %v (b1=%v b2=%v)", diff, b1, b2)
			}
		}

		if err := tester.Click("Second"); err != nil {
			t.Fatal(err)
		}
		_ = tester.Click("Disabled")
		if !slices.Equal(clicked, []string{"second"}) {
			t.Fatalf("unexpected clicks for orientation %v: %v", orientation, clicked)
		}
	}
}

func TestActionButtonLifecycleReentryCancelAndReduceMotion(t *testing.T) {
	for _, reduceMotion := range []bool{false, true} {
		synctest.Test(t, func(t *testing.T) {
			visible := ui.NewSignal(true)
			var runs atomic.Int32
			release := make(chan struct{})
			started := make(chan context.Context, 2)
			shouldErr := false

			tester := ui.NewTesterWith(func() {
				ui.Show(visible, func() {
					kit.ActionButton("Deploy", func(ctx context.Context) error {
						runs.Add(1)
						started <- ctx
						select {
						case <-release:
							if shouldErr {
								return errors.New("boom")
							}
							return nil
						case <-ctx.Done():
							return ctx.Err()
						}
					}, kit.ActionButtonOptions{
						LoadingLabel: "Deploying...",
						SuccessLabel: "Deployed",
						ErrorLabel:   "Failed",
						ResetAfter:   500 * time.Millisecond,
					})
				})
			}, 360, 140, ui.TesterOptions{ReduceMotion: reduceMotion})
			checkRetained(t, tester)
			tester.Frame()

			if err := tester.Click("Deploy"); err != nil {
				t.Fatal(err)
			}
			tester.Frame()
			<-started
			if !tester.HasExactText("Deploying...") {
				t.Fatalf("expected LoadingLabel, got %v", tester.Texts())
			}

			// Re-entrant click during ActionLoading must be ignored.
			_ = tester.Click("Deploy")
			tester.Frame()
			if runs.Load() != 1 {
				t.Fatalf("expected 1 run during loading, got %d", runs.Load())
			}

			close(release)
			synctest.Wait()
			tester.Frame()
			if !tester.HasExactText("Deployed") {
				t.Fatalf("expected SuccessLabel, got %v", tester.Texts())
			}

			tester.Advance(600 * time.Millisecond)
			if !tester.HasExactText("Deploy") {
				t.Fatalf("expected auto-reset to Idle label, got %v", tester.Texts())
			}

			// Unmount while loading cancels context cleanly.
			release = make(chan struct{})
			shouldErr = true
			if err := tester.Click("Deploy"); err != nil {
				t.Fatal(err)
			}
			tester.Frame()
			ctx := <-started
			visible.Set(false)
			tester.Frame()
			if ctx.Err() == nil {
				t.Fatal("expected unmount to cancel in-flight ActionButton context")
			}
			close(release)
			synctest.Wait()
			tester.Frame()
		})
	}
}

func TestConfirmMorphExpandEscapeTimeoutAndConfirm(t *testing.T) {
	for _, reduceMotion := range []bool{false, true} {
		synctest.Test(t, func(t *testing.T) {
			confirmed := 0
			cancelled := 0
			tester := ui.NewTesterWith(func() {
				kit.ConfirmMorph("Delete item", func(context.Context) error {
					confirmed++
					return nil
				}, kit.ConfirmMorphOptions{
					Prompt:         "Delete?",
					ConfirmLabel:   "Yes, delete",
					DoneLabel:      "Deleted",
					Destructive:    true,
					ConfirmTimeout: 800 * time.Millisecond,
					ResultTimeout:  400 * time.Millisecond,
					OnCancel:       func() { cancelled++ },
				})
			}, 480, 140, ui.TesterOptions{ReduceMotion: reduceMotion})
			checkRetained(t, tester)
			tester.Frame()

			// Open confirming pill, then press Escape to return to idle.
			if err := tester.Click("Delete item"); err != nil {
				t.Fatal(err)
			}
			tester.Frame()
			if !tester.HasExactText("Delete?") || !tester.HasExactText("Yes, delete") {
				t.Fatalf("expected confirming pill, got %v", tester.Texts())
			}
			tester.Key(0, ui.KeyEscape)
			tester.Frame()
			if cancelled != 1 || !tester.HasExactText("Delete item") {
				t.Fatalf("expected Escape to cancel, cancelled=%d texts=%v", cancelled, tester.Texts())
			}

			// Open again, let timeout expire while pointer is away.
			if err := tester.Click("Delete item"); err != nil {
				t.Fatal(err)
			}
			tester.MoveTo(ui.Point{X: 440, Y: 120})
			tester.Advance(900 * time.Millisecond)
			if cancelled != 2 || !tester.HasExactText("Delete item") {
				t.Fatalf("expected confirm timeout to cancel, cancelled=%d texts=%v", cancelled, tester.Texts())
			}

			// Open again and confirm.
			if err := tester.Click("Delete item"); err != nil {
				t.Fatal(err)
			}
			tester.Advance(500 * time.Millisecond)
			if err := tester.Click("Yes, delete"); err != nil {
				t.Fatal(err)
			}
			synctest.Wait()
			tester.Frame()
			if confirmed != 1 || !tester.HasExactText("Deleted") {
				t.Fatalf("expected confirmed=1 and DoneLabel, confirmed=%d texts=%v", confirmed, tester.Texts())
			}
			tester.Advance(500 * time.Millisecond)
			if !tester.HasExactText("Delete item") {
				t.Fatalf("expected auto-reset to idle, got %v", tester.Texts())
			}
		})
	}
}

func TestInlineEditCommitEscapeBlurAndNeutralFocus(t *testing.T) {
	val := ui.NewSignal("Gateway")
	blurVal := ui.NewSignal("Initial")
	app := kit.NewAppearance(false, kit.Violet)
	tester := ui.NewTesterWith(func() {
		kit.KitProvider(app, func() {
			ui.Column().BaseStyle(s.Padding(20), s.Gap(12)).Children(func() {
				kit.InlineEdit(val, kit.InlineEditOptions{
					Label:       "Service name",
					Placeholder: "Empty",
					ShowActions: true,
				})
				kit.InlineEdit(blurVal, kit.InlineEditOptions{
					Label:      "Blur cancel field",
					BlurAction: kit.InlineBlurCancel,
				})
				kit.Button("Outside", kit.ButtonOptions{})
			})
		})
	}, 460, 260, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	tester.Frame()

	// Click to edit, type new text, press Enter to commit.
	if err := tester.Click("Service name"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if !tester.HasExactText("Save") || !tester.HasExactText("Cancel") {
		t.Fatalf("expected active editor with Save and Cancel buttons, texts=%v", tester.Texts())
	}
	if !tester.Focused("Service name") {
		t.Fatal("expected posted focus on active Service name editor")
	}
	edBounds, ok := tester.Find("Service name")
	if !ok {
		t.Fatal("missing Service name editor")
	}
	img := tester.Image()
	bgPx := img.RGBAAt(2, 2)
	foundBorder := false
	for dy := -8; dy <= 2; dy++ {
		y := int(edBounds.Y) + dy
		if y < 0 {
			continue
		}
		px := img.RGBAAt(int(edBounds.X+edBounds.W/2), y)
		if px != bgPx {
			foundBorder = true
			if absDiffU8(px.R, px.B) > 2 {
				t.Fatalf("expected neutral grayscale focus border under Violet accent, got px=%v at y=%d", px, y)
			}
		}
	}
	if !foundBorder {
		t.Fatal("expected visible focus border above InlineEdit text input")
	}
	tester.Key(ui.Cmd, ui.KeyA)
	tester.Type("Edge Proxy")
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	if val.Peek() != "Edge Proxy" {
		t.Fatalf("expected committed value Edge Proxy, got %q", val.Peek())
	}
	if !tester.Focused("Service name") {
		t.Fatal("expected window.Post refocus back onto Service name display button after Enter")
	}

	// Escape reverts draft and returns focus to display button.
	if err := tester.Click("Service name"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	tester.Key(ui.Cmd, ui.KeyA)
	tester.Type("Discard Me")
	tester.Key(0, ui.KeyEscape)
	tester.Frame()
	if val.Peek() != "Edge Proxy" {
		t.Fatalf("expected Escape to revert to Edge Proxy, got %q", val.Peek())
	}
	if !tester.Focused("Service name") {
		t.Fatal("expected window.Post refocus back onto Service name display button after Escape")
	}

	// BlurCancel reverts on focus leave.
	if err := tester.Click("Blur cancel field"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	tester.Key(ui.Cmd, ui.KeyA)
	tester.Type("Temporary")
	if err := tester.Click("Outside"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if blurVal.Peek() != "Initial" {
		t.Fatalf("expected InlineBlurCancel to revert to Initial, got %q", blurVal.Peek())
	}
}

func TestOTPInputGroupsPasteBackspaceAndNeutralFocus(t *testing.T) {
	code := ui.NewSignal("")
	completed := ""
	app := kit.NewAppearance(false, kit.Violet)
	tester := ui.NewTesterWith(func() {
		kit.KitProvider(app, func() {
			ui.Column().BaseStyle(s.Padding(20), s.Gap(12)).Children(func() {
				kit.OTPInput(code, kit.OTPInputOptions{
					Label:      "Verify code",
					Groups:     []int{3, 3},
					OnComplete: func(v string) { completed = v },
				})
				kit.OTPInput(ui.NewSignal("12"), kit.OTPInputOptions{
					Label:  "Invalid OTP",
					Length: 4,
					Error:  "Invalid token",
				})
				kit.OTPInput(ui.NewSignal("9999"), kit.OTPInputOptions{
					Label:    "Disabled OTP",
					Length:   4,
					Disabled: true,
				})
			})
		})
	}, 480, 300, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	tester.Frame()

	if !tester.HasExactText("Invalid token") {
		t.Fatal("expected OTP error message")
	}

	if err := tester.Focus("Verify code"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	// Check active slot border is neutral (R == G == B) even under Violet accent!
	otpBounds, ok := tester.Find("Verify code")
	if !ok {
		t.Fatal("missing Verify code")
	}
	// Sample top border of first slot (x+16, y+1).
	slotBorder := tester.Image().RGBAAt(int(otpBounds.X+16), int(otpBounds.Y+1))
	if absDiffU8(slotBorder.R, slotBorder.B) > 4 {
		t.Fatalf("expected neutral Foreground OTP focus border under Violet theme, got %v", slotBorder)
	}

	tester.Type("12")
	tester.Key(0, ui.KeyBackspace)
	if code.Peek() != "1" {
		t.Fatalf("expected Backspace to step back to '1', got %q", code.Peek())
	}
	// Paste full 6-digit code via clipboard.
	tester.SetClipboard("482-910")
	tester.Key(ui.Cmd, ui.KeyV)
	tester.Frame()
	if code.Peek() != "482910" || completed != "482910" {
		t.Fatalf("expected pasted 482910 and OnComplete, got code=%q completed=%q", code.Peek(), completed)
	}
}

func TestShortcutRecorderCapturesRendersKbdAndClears(t *testing.T) {
	shortcut := ui.NewSignal(ui.KeyShortcut{})
	recState := false
	tester := ui.NewTesterWith(func() {
		ui.Box().BaseStyle(s.Padding(20)).Children(func() {
			kit.ShortcutRecorder(shortcut, kit.ShortcutRecorderOptions{
				Label:       "Launcher key",
				OnRecording: func(on bool) { recState = on },
			})
		})
	}, 420, 140, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	tester.Frame()

	if !tester.HasExactText("Record shortcut") {
		t.Fatalf("expected placeholder, got %v", tester.Texts())
	}
	if err := tester.Click("Launcher key"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if !recState || !tester.HasExactText("Press shortcut...") {
		t.Fatalf("expected recording state, recState=%v texts=%v", recState, tester.Texts())
	}
	// Esc cancels without recording.
	tester.Key(0, ui.KeyEscape)
	tester.Frame()
	if recState || !shortcut.Peek().IsZero() {
		t.Fatalf("expected Esc to cancel recording cleanly, recState=%v val=%v", recState, shortcut.Peek())
	}

	// Start recording and press Cmd+Shift+K.
	if err := tester.Click("Launcher key"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	tester.Key(ui.Cmd|ui.Shift, ui.KeyK)
	tester.Frame()
	want := ui.KeyShortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyK}
	if shortcut.Peek() != want {
		t.Fatalf("expected %v, got %v", want, shortcut.Peek())
	}
	if !tester.HasExactText("K") {
		t.Fatalf("expected Kbd cap 'K' rendered, texts=%v", tester.Texts())
	}

	if err := tester.Click("Clear shortcut"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if !shortcut.Peek().IsZero() {
		t.Fatalf("expected cleared shortcut, got %v", shortcut.Peek())
	}
}

func TestStepsHorizontalVerticalSelectionAndError(t *testing.T) {
	step := ui.NewSignal(1)
	selectedIdx := -1
	tester := ui.NewTesterWith(func() {
		ui.Column().BaseStyle(s.Padding(16), s.Gap(20), s.Width(520)).Children(func() {
			kit.Steps([]kit.StepItem{
				{Title: "Account", Description: "Profile"},
				{Title: "Security", Description: "Keys"},
				{Title: "Deploy", Description: "Rollout"},
			}, step, kit.StepsOptions{
				Label: "Wizard",
				OnSelect: func(i int) {
					selectedIdx = i
					step.Set(i)
				},
			})
			kit.Steps([]kit.StepItem{
				{Title: "Build", Description: "Done"},
				{Title: "Test", Error: "Flaky unit test"},
			}, 1, kit.StepsOptions{
				Orientation: kit.StepsVertical,
				Label:       "Pipeline",
			})
		})
	}, 600, 360, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	tester.Frame()

	if !tester.HasExactText("Flaky unit test") {
		t.Fatal("expected error step message")
	}
	// Clicking completed step 0 ("Account") navigates back.
	if err := tester.Click("Account"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if selectedIdx != 0 || step.Peek() != 0 {
		t.Fatalf("expected selecting completed step 0, got selected=%d step=%d", selectedIdx, step.Peek())
	}
	// Upcoming step 2 ("Deploy") is not clickable.
	_ = tester.Click("Deploy")
	if step.Peek() != 0 {
		t.Fatalf("expected upcoming step to remain unclickable, got %d", step.Peek())
	}

	// Horizontal step titles must stay centered under their circular markers without clipping.
	for _, title := range []string{"Account", "Security", "Deploy"} {
		btn, okBtn := tester.AccessByRole(ui.RoleButton, title)
		if !okBtn {
			t.Fatalf("missing step button %q", title)
		}
		var titleRect ui.Rect
		if titleInfo, ok := tester.AccessByRole(ui.RoleText, title); !ok {
			t.Fatalf("missing text bounds for %q", title)
		} else {
			titleRect = titleInfo.Bounds
		}
		if math.Abs(float64(btn.Bounds.Center().X-titleRect.Center().X)) > 1.0 {
			t.Fatalf("step %q marker and label misaligned: markerX=%.1f labelX=%.1f",
				title, btn.Bounds.Center().X, titleRect.Center().X)
		}
	}
}

func TestTimelineRendersConnectorsIconsSlotsAndExpandable(t *testing.T) {
	tester := ui.NewTesterWith(func() {
		ui.Box().BaseStyle(s.Padding(16), s.Width(480)).Children(func() {
			kit.Timeline([]kit.TimelineItem{
				{
					Actor:       "CI",
					Title:       "build passed",
					Description: "All checks green",
					Time:        "12:00",
					Tone:        kit.TimelineSuccess,
					Icon:        lucide.Check(),
					Content:     func() { kit.Badge("v1.0.0", kit.Override{}) },
				},
				{
					Actor:      "Deploy",
					Title:      "rolled out",
					Time:       "12:05",
					Tone:       kit.TimelineInfo,
					Expandable: true,
					Content:    func() { ui.Text("Expanded detail payload") },
				},
				{
					Title: "waiting for approval",
					Time:  "Now",
				},
			}, kit.TimelineOptions{Label: "Feed", Pending: true})
		})
	}, 520, 360, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	tester.Frame()

	for _, want := range []string{"CI", "build passed", "All checks green", "12:00", "v1.0.0", "waiting for approval"} {
		if !tester.HasText(want) {
			t.Fatalf("missing timeline text %q in %v", want, tester.Texts())
		}
	}
	if tester.HasExactText("Expanded detail payload") {
		t.Fatal("expected collapsed expandable detail initially")
	}
	if err := tester.Click("rolled out"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if !tester.HasExactText("Expanded detail payload") {
		t.Fatal("expected expandable detail after click")
	}
}

func TestFileUploadQueueUploadCancelRetryAndReduceMotion(t *testing.T) {
	for _, reduceMotion := range []bool{false, true} {
		synctest.Test(t, func(t *testing.T) {
			files := ui.NewSignalFunc([]kit.FileUploadItem{}, nil)
			var attempts atomic.Int32
			release := make(chan struct{})
			started := make(chan context.Context, 2)

			tester := ui.NewTesterWith(func() {
				ui.Box().BaseStyle(s.Padding(16), s.Width(480)).Children(func() {
					kit.FileUpload(files, kit.FileUploadOptions{
						Label:   "Drop artifacts",
						Accept:  []string{".json", ".txt"},
						MaxSize: 5000,
						Dropzone: kit.FileDropOptions{
							Pick: func(_ mygo.OpenDialogOptions) ([]string, error) {
								return []string{"/tmp/config.json", "/tmp/bad.exe"}, nil
							},
						},
						FileStat: func(_ string) (int64, error) { return 1024, nil },
						Upload: func(ctx context.Context, _ kit.FileUploadItem, onProgress func(float64)) error {
							n := attempts.Add(1)
							started <- ctx
							onProgress(0.5)
							select {
							case <-release:
								if n == 1 {
									return errors.New("network drop")
								}
								return nil
							case <-ctx.Done():
								return ctx.Err()
							}
						},
					})
				})
			}, 540, 420, ui.TesterOptions{ReduceMotion: reduceMotion})
			checkRetained(t, tester)
			tester.Frame()

			if err := tester.Click("Drop artifacts"); err != nil {
				t.Fatal(err)
			}
			synctest.Wait()
			tester.Advance(450 * time.Millisecond)
			<-started
			// Check invalid extension error and uploading item.
			if !tester.HasText("config.json") || !tester.HasText("bad.exe") || !tester.HasText("File type is not accepted.") {
				t.Fatalf("unexpected upload queue texts: %v", tester.Texts())
			}

			// Complete first upload with failure, then retry to success.
			close(release)
			synctest.Wait()
			tester.Advance(450 * time.Millisecond)
			if !tester.HasText("network drop") {
				t.Fatalf("expected upload failure message, got %v", tester.Texts())
			}

			release = make(chan struct{})
			if err := tester.Click("Retry config.json"); err != nil {
				t.Fatal(err)
			}
			tester.Frame()
			<-started
			close(release)
			synctest.Wait()
			tester.Frame()
			if !tester.HasText("Uploaded") {
				t.Fatalf("expected Uploaded status after retry, got %v", tester.Texts())
			}

			// Remove invalid file.
			if err := tester.Click("Remove bad.exe"); err != nil {
				t.Fatal(err)
			}
			tester.Advance(400 * time.Millisecond)
			if tester.HasText("bad.exe") {
				t.Fatalf("expected bad.exe removed, got %v", tester.Texts())
			}
		})
	}
}

func TestDocumentTabsDirtyCloseAndAdd(t *testing.T) {
	tabs := ui.NewSignalFunc([]kit.DocumentTab{
		{Key: "pin", Title: "Pinned", Icon: lucide.Pin(), Pinned: true},
		{Key: "a", Title: "alpha.go", Dirty: true},
		{Key: "b", Title: "beta.go"},
	}, nil)
	selected := ui.NewSignal(1)
	added := 0

	tester := ui.NewTesterWith(func() {
		ui.Box().BaseStyle(s.Padding(16), s.Width(500)).Children(func() {
			kit.DocumentTabs(tabs, selected, kit.DocumentTabsOptions{
				Label: "Docs",
				OnAdd: func() {
					added++
					next := append(slices.Clone(tabs.Peek()), kit.DocumentTab{Key: "c", Title: "gamma.go"})
					tabs.Set(next)
					selected.Set(len(next) - 1)
				},
			})
		})
	}, 560, 140, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	tester.Frame()

	// Add new tab.
	if err := tester.Click("New tab"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if added != 1 || len(tabs.Peek()) != 4 || selected.Peek() != 3 {
		t.Fatalf("expected added tab at index 3, added=%d len=%d sel=%d", added, len(tabs.Peek()), selected.Peek())
	}

	// Close beta.go via close button.
	if err := tester.Click("Close tab beta.go"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if len(tabs.Peek()) != 3 || tester.HasExactText("beta.go") {
		t.Fatalf("expected beta.go closed, tabs=%v", tabs.Peek())
	}
}

func absDiffU8(a, b uint8) int {
	if a > b {
		return int(a - b)
	}
	return int(b - a)
}

var _ = color.RGBA{}

func TestOTPInputDarkAndLightSingleNeutralBorder(t *testing.T) {
	for _, dark := range []bool{false, true} {
		code := ui.NewSignal("")
		app := kit.NewAppearance(dark, kit.Violet)
		tester := ui.NewTesterWith(func() {
			kit.KitProvider(app, func() {
				ui.Box().BaseStyle(s.Padding(20), s.Width(420)).
					Style(s.Background(kit.Palette(dark, kit.Violet).Background)).
					Children(func() {
						kit.OTPInput(code, kit.OTPInputOptions{
							Label:  "OTP dark check",
							Groups: []int{3, 3},
						})
					})
			})
		}, 460, 140, ui.TesterOptions{ReduceMotion: true})
		checkRetained(t, tester)
		tester.Frame()

		if err := tester.Focus("OTP dark check"); err != nil {
			t.Fatal(err)
		}
		tester.Frame()

		bounds, ok := tester.Find("OTP dark check")
		if !ok {
			t.Fatal("missing OTP input")
		}
		img := tester.Image()
		bgPx := img.RGBAAt(4, 4)
		// Outer halo above slot border (Y-3) must match surrounding window background (no outer focus ring or dark grey bar).
		outerPx := img.RGBAAt(int(bounds.X+bounds.W-8), int(bounds.Y-3))
		if absDiffU8(outerPx.R, bgPx.R) > 3 || absDiffU8(outerPx.G, bgPx.G) > 3 || absDiffU8(outerPx.B, bgPx.B) > 3 {
			t.Fatalf("dark=%v expected transparent OTP outer wrapper without focus ring or bar, bg=%v outer=%v", dark, bgPx, outerPx)
		}
		// Active slot border at Y+1 must stay neutral grayscale even under Violet accent.
		slotBorder := img.RGBAAt(int(bounds.X+16), int(bounds.Y+1))
		if absDiffU8(slotBorder.R, slotBorder.B) > 3 {
			t.Fatalf("dark=%v expected neutral single focus border, got %v", dark, slotBorder)
		}
	}
}

func TestConfirmMorphHoverResultTimeoutEscapeRetryAndRefocus(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var attempts atomic.Int32
		tester := ui.NewTesterWith(func() {
			ui.Box().BaseStyle(s.Padding(24)).Children(func() {
				kit.ConfirmMorph("Purge cache", func(context.Context) error {
					if attempts.Add(1) == 1 {
						return errors.New("boom")
					}
					return nil
				}, kit.ConfirmMorphOptions{
					ConfirmLabel:   "Confirm purge",
					DoneLabel:      "Purged",
					ErrorLabel:     "Purge failed",
					ConfirmTimeout: 600 * time.Millisecond,
					ResultTimeout:  400 * time.Millisecond,
				})
			})
		}, 460, 140, ui.TesterOptions{ReduceMotion: true})
		checkRetained(t, tester)
		tester.Frame()

		// Open confirming -> trigger error on first attempt.
		if err := tester.Click("Purge cache"); err != nil {
			t.Fatal(err)
		}
		tester.Advance(400 * time.Millisecond)
		if err := tester.Click("Confirm purge"); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		tester.Frame()
		if !tester.HasExactText("Purge failed") || !tester.HasExactText("Retry") {
			t.Fatalf("expected error pill with Retry button, texts=%v", tester.Texts())
		}

		// Hover inside then leave during ConfirmError: resultTimeout must re-arm and reset to idle.
		if err := tester.Hover("Retry"); err != nil {
			t.Fatal(err)
		}
		tester.Advance(500 * time.Millisecond)
		if !tester.HasExactText("Purge failed") {
			t.Fatalf("expected hover to pause error timeout, texts=%v", tester.Texts())
		}
		tester.MoveTo(ui.Point{X: 430, Y: 120})
		tester.Advance(450 * time.Millisecond)
		if !tester.HasExactText("Purge cache") {
			t.Fatalf("expected error timeout to re-arm after hover leave, texts=%v", tester.Texts())
		}

		// Second failure, test Retry -> ConfirmDone -> Escape immediately returns to idle & refocuses trigger.
		if err := tester.Click("Purge cache"); err != nil {
			t.Fatal(err)
		}
		tester.Frame()
		// Retry succeeded on 2nd overall attempt? attempts=1 already failed, so let's reset attempts=0 to hit Retry first, or directly test Escape from Done.
		if err := tester.Click("Confirm purge"); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		tester.Frame()
		if !tester.HasExactText("Purged") {
			t.Fatalf("expected Purged done state, texts=%v", tester.Texts())
		}
		tester.Frame()
		tester.Key(0, ui.KeyEscape)
		tester.Frame()
		if !tester.HasExactText("Purge cache") || !tester.Focused("Purge cache") {
			t.Fatalf("expected Escape in ConfirmDone to reset to idle and focus trigger, focused=%v texts=%v", tester.Focused("Purge cache"), tester.Texts())
		}

		// Also verify Retry button actually invokes onConfirm and completes when attempts resets to 0.
		attempts.Store(0)
		if err := tester.Click("Purge cache"); err != nil {
			t.Fatal(err)
		}
		tester.Frame()
		if err := tester.Click("Confirm purge"); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		tester.Frame()
		if !tester.HasExactText("Retry") {
			t.Fatalf("expected Retry button on failure, texts=%v", tester.Texts())
		}
		if err := tester.Click("Retry"); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		tester.Frame()
		if !tester.HasExactText("Purged") {
			t.Fatalf("expected Retry to succeed to Purged, texts=%v", tester.Texts())
		}
	})
}

func TestInlineEditErrorClearsOnDraftChange(t *testing.T) {
	val := ui.NewSignal("Gateway")
	tester := ui.NewTesterWith(func() {
		ui.Box().BaseStyle(s.Padding(16), s.Width(320)).Children(func() {
			kit.InlineEdit(val, kit.InlineEditOptions{
				Label: "Endpoint",
				Validate: func(v string) string {
					if v == "" {
						return "Endpoint is required"
					}
					return ""
				},
			})
		})
	}, 380, 140, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	tester.Frame()

	if err := tester.Click("Endpoint"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	tester.Key(ui.Cmd, ui.KeyA)
	tester.Key(0, ui.KeyBackspace)
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	if !tester.HasExactText("Endpoint is required") {
		t.Fatalf("expected validation error, texts=%v", tester.Texts())
	}
	tester.Type("api")
	tester.Frame()
	if tester.HasExactText("Endpoint is required") {
		t.Fatalf("expected stale InlineError to clear on draft change, texts=%v", tester.Texts())
	}
}

func TestShortcutRecorderCancelButtonDuringRecordingPreservesValue(t *testing.T) {
	shortcut := ui.NewSignal(ui.KeyShortcut{Mods: ui.Cmd, Key: ui.KeyK})
	tester := ui.NewTesterWith(func() {
		ui.Box().BaseStyle(s.Padding(20)).Children(func() {
			kit.ShortcutRecorder(shortcut, kit.ShortcutRecorderOptions{
				Label: "Command shortcut",
			})
		})
	}, 420, 140, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	tester.Frame()

	// Start recording while existing shortcut Cmd+K is set.
	if err := tester.Click("Command shortcut"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if !tester.HasExactText("Press shortcut...") {
		t.Fatalf("expected recording prompt, texts=%v", tester.Texts())
	}
	// Clicking the '×' button while recording must cancel recording WITHOUT clearing Cmd+K.
	if err := tester.Click("Cancel recording"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	want := ui.KeyShortcut{Mods: ui.Cmd, Key: ui.KeyK}
	if shortcut.Peek() != want || !tester.HasExactText("K") {
		t.Fatalf("expected existing shortcut preserved when cancelling recording, got %v texts=%v", shortcut.Peek(), tester.Texts())
	}
}

func TestInlineEditAndShortcutRecorderZeroLayoutShift(t *testing.T) {
	val := ui.NewSignal("Gateway")
	shortcut := ui.NewSignal(ui.KeyShortcut{})
	tester := ui.NewTesterWith(func() {
		ui.Column().BaseStyle(s.Padding(16), s.Gap(12), s.Width(320)).Children(func() {
			kit.InlineEdit(val, kit.InlineEditOptions{
				Label:       "Service",
				ShowActions: true,
				Validate: func(v string) string {
					if v == "" {
						return "Required"
					}
					return ""
				},
			})
			kit.Button("After inline", kit.ButtonOptions{})
			ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10)).Children(func() {
				kit.ShortcutRecorder(shortcut, kit.ShortcutRecorderOptions{Label: "Hot key"})
				kit.Button("After shortcut", kit.ButtonOptions{})
			})
		})
	}, 420, 260, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	tester.Frame()

	afterInline0, _ := tester.Find("After inline")
	afterShort0, _ := tester.Find("After shortcut")

	// Enter InlineEdit editing + validation error state; sibling below must not move.
	if err := tester.Click("Service"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	afterInline1, _ := tester.Find("After inline")
	tester.Key(ui.Cmd, ui.KeyA)
	tester.Key(0, ui.KeyBackspace)
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	if !tester.HasExactText("Required") {
		t.Fatalf("expected Required validation error, texts=%v", tester.Texts())
	}
	afterInline2, _ := tester.Find("After inline")
	if afterInline1.Y != afterInline0.Y || afterInline2.Y != afterInline0.Y {
		t.Fatalf("InlineEdit shifted sibling below: idle=%v editing=%v error=%v", afterInline0, afterInline1, afterInline2)
	}
	if err := tester.Click("Cancel"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()

	// Record and clear shortcut; sibling beside ShortcutRecorder must not move.
	if err := tester.Click("Hot key"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	afterShort1, _ := tester.Find("After shortcut")
	tester.Key(ui.Cmd, ui.KeyK)
	tester.Frame()
	afterShort2, _ := tester.Find("After shortcut")
	if afterShort1 != afterShort0 || afterShort2 != afterShort0 {
		t.Fatalf("ShortcutRecorder shifted sibling: idle=%v rec=%v set=%v", afterShort0, afterShort1, afterShort2)
	}
}

func TestFileUploadStaleRetryRaceAndWildcardAccept(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var run atomic.Int32
		gate1 := make(chan struct{})
		gate2 := make(chan struct{})
		started1 := make(chan struct{})
		started2 := make(chan context.Context, 1)

		files := ui.NewSignalFunc([]kit.FileUploadItem{}, nil)
		tester := ui.NewTesterWith(func() {
			ui.Box().BaseStyle(s.Padding(16), s.Width(480)).Children(func() {
				kit.FileUpload(files, kit.FileUploadOptions{
					Label:  "Wildcard upload",
					Accept: []string{"*"},
					Dropzone: kit.FileDropOptions{
						Pick: func(_ mygo.OpenDialogOptions) ([]string, error) {
							return []string{"/tmp/firmware.bin"}, nil
						},
					},
					FileStat: func(_ string) (int64, error) { return 512, nil },
					Upload: func(ctx context.Context, _ kit.FileUploadItem, prog func(float64)) error {
						n := run.Add(1)
						prog(0.5)
						if n == 1 {
							close(started1)
							<-gate1 // Simulate late return ignoring ctx after retry starts.
							return errors.New("stale attempt 1")
						}
						started2 <- ctx
						select {
						case <-gate2:
							return nil
						case <-ctx.Done():
							return ctx.Err()
						}
					},
				})
			})
		}, 520, 320, ui.TesterOptions{ReduceMotion: true})
		checkRetained(t, tester)
		tester.Frame()

		// Wildcard Accept: ["*"] must accept arbitrary extension like .bin.
		if err := tester.Click("Wildcard upload"); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		tester.Frame()
		<-started1

		// Mark failed so Retry starts run #2 while run #1 is still finishing late.
		list := slices.Clone(files.Peek())
		list[0].Status = kit.FileFailed
		list[0].Error = "timed out"
		files.Set(list)
		tester.Frame()

		if err := tester.Click("Retry firmware.bin"); err != nil {
			t.Fatal(err)
		}
		tester.Frame()
		ctx2 := <-started2

		// Let stale run #1 finish while run #2 is active: must NOT delete run #2's cancel or mark failed.
		close(gate1)
		synctest.Wait()
		tester.Frame()
		if tester.HasText("stale attempt 1") {
			t.Fatalf("stale run #1 must not overwrite active run #2, texts=%v", tester.Texts())
		}

		// Removing while run #2 is active must still cancel ctx2 (proving stale run #1 did not delete run #2's cancel handle).
		if err := tester.Click("Remove firmware.bin"); err != nil {
			t.Fatal(err)
		}
		tester.Advance(400 * time.Millisecond)
		if ctx2.Err() == nil {
			t.Fatal("expected run #2 cancel handle to stay intact and cancel on Remove")
		}
	})
}

func TestDocumentTabsDragPinBoundaryDeleteFocusAndReactiveUpdates(t *testing.T) {
	for _, reduceMotion := range []bool{false, true} {
		tabs := ui.NewSignalFunc([]kit.DocumentTab{
			{Key: "pin", Title: "Pinned", Icon: lucide.Pin(), Pinned: true},
			{Key: "a", Title: "alpha.go", Dirty: true},
			{Key: "b", Title: "beta.go"},
		}, nil)
		selected := ui.NewSignal(2) // beta.go selected
		tester := ui.NewTesterWith(func() {
			ui.Box().BaseStyle(s.Padding(16), s.Width(500)).Children(func() {
				kit.DocumentTabs(tabs, selected, kit.DocumentTabsOptions{Label: "Docs"})
			})
		}, 560, 140, ui.TesterOptions{ReduceMotion: reduceMotion})
		checkRetained(t, tester)
		tester.Frame()

		// Drag selected tab "beta.go" to the far left (before pinned tab); pinned clamping must preserve selection on "beta.go".
		pinBounds, okPin := tester.Find("Pinned")
		betaBounds, okBeta := tester.Find("beta.go")
		if !okPin || !okBeta {
			t.Fatalf("missing tab bounds: pin=%v beta=%v", okPin, okBeta)
		}
		tester.Drag(
			ui.Point{X: betaBounds.X + betaBounds.W/2, Y: betaBounds.Y + betaBounds.H/2},
			ui.Point{X: pinBounds.X + 4, Y: pinBounds.Y + pinBounds.H/2},
		)
		tester.Advance(400 * time.Millisecond)
		cur := tabs.Peek()
		if cur[0].Key != "pin" || cur[1].Key != "b" {
			t.Fatalf("expected pinned tab at 0 and beta.go clamped to index 1, got %v", cur)
		}
		if selected.Peek() != 1 || cur[selected.Peek()].Key != "b" {
			t.Fatalf("expected selected index clamped to 1 (beta.go), got selected=%d", selected.Peek())
		}

		// Focus Pinned tab and press Delete; closing a pinned tab is rejected and selected must not drift out of sync!
		if err := tester.Focus("Pinned"); err != nil {
			t.Fatal(err)
		}
		tester.Frame()
		prevSel := selected.Peek()
		tester.Key(0, ui.KeyDelete)
		tester.Advance(50 * time.Millisecond)
		if len(tabs.Peek()) != 3 || selected.Peek() != prevSel {
			t.Fatalf("expected Delete on pinned tab blocked and selected preserved (%d), got len=%d sel=%d", prevSel, len(tabs.Peek()), selected.Peek())
		}

		// Reactive Title & Disabled update without losing tabs.
		updated := slices.Clone(tabs.Peek())
		updated[1].Title = "beta_renamed.go"
		updated[2].Disabled = true
		tabs.Set(updated)
		tester.Frame()
		if !tester.HasExactText("beta_renamed.go") {
			t.Fatalf("expected reactive title update to beta_renamed.go, texts=%v", tester.Texts())
		}
		if alpha, ok := tester.AccessByRole(ui.RoleTab, "alpha.go"); !ok || !alpha.Disabled {
			t.Fatal("reordered alpha tab should be disabled")
		}
		clean, ok := tester.Find("Close tab beta_renamed.go")
		updated = slices.Clone(updated)
		updated[1].Dirty = true
		tabs.Set(updated)
		tester.Advance(time.Second)
		dirty, found := tester.Find("Close tab beta_renamed.go")
		if !ok || !found || dirty.X <= clean.X {
			t.Fatal("dirty marker did not appear before the renamed close button")
		}
	}
}

func TestStepsVerticalSingleFocusAndTimelineExpandReduceMotion(t *testing.T) {
	for _, reduceMotion := range []bool{false, true} {
		step := ui.NewSignal(2)
		tester := ui.NewTesterWith(func() {
			ui.Column().BaseStyle(s.Padding(16), s.Gap(16), s.Width(480)).Children(func() {
				kit.Steps([]kit.StepItem{
					{Title: "Plan", Description: "Draft"},
					{Title: "Build", Description: "Compile"},
					{Title: "Ship", Description: "Release"},
				}, step, kit.StepsOptions{
					Orientation: kit.StepsVertical,
					Label:       "Vertical Wizard",
					OnSelect:    func(i int) { step.Set(i) },
				})
				kit.Timeline([]kit.TimelineItem{
					{
						Title:      "deploy",
						Time:       "14:20",
						Expandable: true,
						Content:    func() { ui.Text("Rollout logs ready") },
					},
				}, kit.TimelineOptions{Label: "Activity"})
			})
		}, 540, 460, ui.TesterOptions{ReduceMotion: reduceMotion})
		checkRetained(t, tester)
		tester.Frame()

		// Vertical interactive Steps has 3 steps ("Plan", "Build", "Ship") -> must expose ONLY 1 button per step (+ 1 "deploy" Timeline button = 4 total).
		btnCount := 0
		planCount := 0
		buildCount := 0
		shipCount := 0
		for _, n := range tester.Access().Nodes {
			if n.Role == ui.RoleButton {
				btnCount++
				switch n.Label {
				case "Plan":
					planCount++
				case "Build":
					buildCount++
				case "Ship":
					shipCount++
				}
			}
		}
		if planCount != 1 || buildCount != 1 || shipCount != 1 || btnCount != 4 {
			t.Fatalf("reduceMotion=%v expected 1 button per step (total 4 buttons), got plan=%d build=%d ship=%d total=%d", reduceMotion, planCount, buildCount, shipCount, btnCount)
		}

		// Expandable Timeline item opens & closes cleanly in both ReduceMotion false/true.
		if tester.HasExactText("Rollout logs ready") {
			t.Fatal("expected Timeline expandable detail hidden initially")
		}
		if err := tester.Click("deploy"); err != nil {
			t.Fatal(err)
		}
		tester.Advance(500 * time.Millisecond)
		if !tester.HasExactText("Rollout logs ready") {
			t.Fatalf("reduceMotion=%v expected Timeline expanded detail visible, texts=%v", reduceMotion, tester.Texts())
		}
		if err := tester.Click("deploy"); err != nil {
			t.Fatal(err)
		}
		tester.Advance(500 * time.Millisecond)
		if tester.HasExactText("Rollout logs ready") {
			t.Fatalf("reduceMotion=%v expected Timeline detail collapsed", reduceMotion)
		}
	}
}

func TestDocumentTabsCloseHitSlop(t *testing.T) {
	tabs := ui.NewSignalFunc([]kit.DocumentTab{
		{Key: "a", Title: "alpha.go"},
		{Key: "b", Title: "beta.go"},
	}, nil)
	selected := ui.NewSignal(1)
	tester := ui.NewTesterWith(func() {
		ui.Box().BaseStyle(s.Padding(16), s.Width(400)).Children(func() {
			kit.DocumentTabs(tabs, selected, kit.DocumentTabsOptions{Label: "Docs"})
		})
	}, 440, 100, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	tester.Frame()

	closeBox, ok := tester.Find("Close tab alpha.go")
	if !ok {
		t.Fatal("missing Close tab alpha.go button")
	}
	tester.ClickAt(ui.Point{X: closeBox.Center().X, Y: closeBox.Y - 2})
	tester.Frame()
	if len(tabs.Peek()) != 1 || tester.HasExactText("alpha.go") {
		t.Fatalf("expected HitSlop above close button to close alpha.go, tabs=%v", tabs.Peek())
	}
}
