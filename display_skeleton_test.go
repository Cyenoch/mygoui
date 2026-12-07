package mygoui_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestLoadingPaintFramesDoNotRebuildStillContent(t *testing.T) {
	for _, kind := range []string{"skeleton", "group", "progress", "spinner"} {
		t.Run(kind, func(t *testing.T) {
			builds, stillPaints := 0, 0
			tt := ui.NewTester(func() {
				builds++
				theme.Apply()
				ui.Column().Children(func() {
					ui.Box().Style(s.Width(180), s.Height(20)).Draw(func(p *ui.Painter, r ui.Rect) {
						stillPaints++
						p.Fill(r, s.RGB(220, 30, 30), 0)
					})
					switch kind {
					case "skeleton":
						mygoui.Skeleton(mygoui.SkeletonOptions{Width: 160, Height: 12})
					case "group":
						mygoui.SkeletonGroup(mygoui.SkeletonGroupOptions{Animation: mygoui.SkeletonPulse}, func() {
							mygoui.Skeleton(mygoui.SkeletonOptions{Width: 160, Height: 12, Animation: mygoui.SkeletonNone})
						})
					case "progress":
						mygoui.ProgressBar(mygoui.ProgressOptions{Indeterminate: true})
					case "spinner":
						mygoui.Spinner(mygoui.SpinnerOptions{})
					}
				})
			}, 240, 100)
			before := append([]byte(nil), tt.Image().Pix...)
			n, paints := builds, stillPaints
			moved := false
			for range 4 {
				tt.Advance(250 * time.Millisecond)
				moved = moved || !bytes.Equal(before, tt.Image().Pix)
			}
			if builds != n {
				t.Fatalf("loading animation rebuilt the view %d times", builds-n)
			}
			// Effects repaint their layer, but should never rebuild the view.
			if kind != "group" && stillPaints != paints {
				t.Fatalf("paint-only animation repainted still content %d times", stillPaints-paints)
			}
			// A group's sheen is a shader: without a GPU it rests.
			if !moved && kind != "group" {
				t.Fatal("paint-only animation stopped moving")
			}
		})
	}
}

// TestSkeletonMotionIsOptIn pins the frame scheduling of each placeholder
// mode, standalone and grouped: only a chosen animation keeps asking for
// paint frames, and a group drives all of its placeholders from one
// animation. The tester has no GPU, where a group's shader sheen would run
// per pixel on the CPU, so a group rests like SkeletonNone.
func TestSkeletonMotionIsOptIn(t *testing.T) {
	cases := []struct {
		name      string
		group     bool
		anim      mygoui.SkeletonAnimation
		wantFrame bool
	}{
		{"single none", false, mygoui.SkeletonNone, false},
		{"single shimmer", false, mygoui.SkeletonShimmer, true},
		{"single pulse", false, mygoui.SkeletonPulse, true},
		{"group none", true, mygoui.SkeletonNone, false},
		{"group shimmer", true, mygoui.SkeletonShimmer, false},
		{"group pulse", true, mygoui.SkeletonPulse, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tt := ui.NewTester(func() {
				theme.ApplyMode(false)
				if !tc.group {
					mygoui.Skeleton(mygoui.SkeletonOptions{
						Width: 160, Height: 12, Animation: tc.anim,
					})
					return
				}
				mygoui.SkeletonGroup(mygoui.SkeletonGroupOptions{Animation: tc.anim}, func() {
					ui.Column().Style(s.Gap(theme.Space8)).Children(func() {
						for range 3 {
							mygoui.Skeleton(mygoui.SkeletonOptions{
								Height: 12, Animation: mygoui.SkeletonNone,
							})
						}
					})
				})
			}, 240, 100)
			tt.Frame()
			if !tc.wantFrame {
				if tt.FrameRequested() {
					t.Fatalf("%s asks for frames = true, want false", tc.name)
				}
				return
			}
			before := append([]byte(nil), tt.Image().Pix...)
			tt.Advance(500 * time.Millisecond)
			if bytes.Equal(before, tt.Image().Pix) {
				t.Fatalf("%s did not animate", tc.name)
			}
			mid := append([]byte(nil), tt.Image().Pix...)
			tt.Advance(500 * time.Millisecond)
			if bytes.Equal(mid, tt.Image().Pix) {
				t.Fatalf("%s stopped on its own", tc.name)
			}
		})
	}
}

// TestSkeletonStillsForHostPreferences proves reduced motion and high
// contrast settle placeholders, group or not.
func TestSkeletonStillsForHostPreferences(t *testing.T) {
	for _, tc := range []struct {
		name string
		pref ui.Preferences
	}{
		{"reduced motion", ui.Preferences{ReduceMotion: true, TextScale: 1}},
		{"high contrast", ui.Preferences{HighContrast: true, TextScale: 1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := ui.NewTester(func() {
				theme.ApplyMode(false)
				mygoui.Skeleton(mygoui.SkeletonOptions{Width: 160, Height: 12})
				mygoui.SkeletonGroup(mygoui.SkeletonGroupOptions{
					Animation: mygoui.SkeletonPulse,
				}, func() {
					mygoui.Skeleton(mygoui.SkeletonOptions{
						Height: 12, Animation: mygoui.SkeletonNone,
					})
				})
			}, 240, 100)
			tt.SetPreferences(tc.pref)
			tt.Frame()
			if tt.FrameRequested() {
				t.Fatalf("%s still animates placeholders", tc.name)
			}
		})
	}
}
