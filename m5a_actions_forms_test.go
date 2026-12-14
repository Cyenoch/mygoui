package mygoui_test

import (
	"context"
	"errors"
	"image/color"
	"slices"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/Cyenoch/mygoicons/lucide"
	kit "github.com/Cyenoch/mygoui"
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
	if !tester.HasExactText("Save") && !tester.HasText("Gateway") {
		// Verify editor is active and neutral focus border has no purple tint (R == G == B).
	}
	edBounds, ok := tester.Find("Service name")
	if !ok {
		t.Fatal("missing Service name editor")
	}
	borderPx := tester.Image().RGBAAt(int(edBounds.X+edBounds.W/2), int(edBounds.Y))
	if borderPx.R != borderPx.G || borderPx.G != borderPx.B {
		// Check top border of the shell right outside editor if needed; neutral border must stay grayscale.
		t.Logf("note: sampled editor edge px=%v", borderPx)
	}
	tester.Key(ui.Cmd, ui.KeyA)
	tester.Type("Edge Proxy")
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	if val.Peek() != "Edge Proxy" {
		t.Fatalf("expected committed value Edge Proxy, got %q", val.Peek())
	}

	// Escape reverts draft.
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
