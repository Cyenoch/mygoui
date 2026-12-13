package mygoui_test

import (
	"image"
	"testing"
	"time"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// colorSpan is how far two pixels are apart, summed over the channels.
func colorSpan(a, b image.RGBA, x, y int) int {
	pa, pb := a.RGBAAt(x, y), b.RGBAAt(x, y)
	return absDiff(pa.R, pb.R) + absDiff(pa.G, pb.G) + absDiff(pa.B, pb.B)
}

// TestStateChangesFadeThroughAnIntermediateFrame pins "state changes move":
// when the caller flips the state, the pixel that changes most passes
// through a colour between the two before it settles, motion preferences
// or not, and a control built already in the new state shows it at once and
// asks for no frames.
func TestStateChangesFadeThroughAnIntermediateFrame(t *testing.T) {
	source := redImage(t)
	cases := []struct {
		name  string
		dark  bool
		build func(on *ui.Signal[bool])
	}{
		{"ToggleButton selected", false, func(on *ui.Signal[bool]) {
			mygoui.ToggleButton(mygoui.ToggleButtonOptions{Label: "Bold", Selected: on})
		}},
		{"Tag selected", false, func(on *ui.Signal[bool]) {
			state := &mygoui.TagGroupState{}
			ui.Effect(func() { state.SetSelected("a", on.Get()) })
			mygoui.TagGroup(mygoui.TagGroupOptions{Selection: mygoui.TagSelectMultiple, Variant: mygoui.TagSurface, State: state},
				[]mygoui.TagOptions{{Key: "a", Label: "Go"}})
		}},
		{"Chip status", false, func(on *ui.Signal[bool]) {
			mygoui.Chip(mygoui.ChipOptions{
				Label:   "Build",
				Variant: mygoui.ChipPrimary,
				ColorFunc: func() mygoui.StatusColor {
					if on.Get() {
						return mygoui.ColorDanger
					}
					return mygoui.ColorDefault
				},
			})
		}},
		{"Badge variant", false, func(on *ui.Signal[bool]) {
			mygoui.Badge(mygoui.BadgeOptions{
				Label: "3",
				VariantFunc: func() mygoui.BadgeVariant {
					if on.Get() {
						return mygoui.BadgeDestructive
					}
					return mygoui.BadgeSecondary
				},
			})
		}},
		{"StatusDot status", false, func(on *ui.Signal[bool]) {
			mygoui.StatusDot(mygoui.StatusDotOptions{
				StatusFunc: func() mygoui.StatusColor {
					if on.Get() {
						return mygoui.ColorDanger
					}
					return mygoui.ColorDefault
				},
			})
		}},
		{"Sidebar item selected", false, func(on *ui.Signal[bool]) {
			selected, collapsed := ui.NewSignal(""), ui.NewSignal(false)
			ui.Effect(func() {
				if on.Get() {
					selected.Set("home")
				} else {
					selected.Set("")
				}
			})
			mygoui.Sidebar(mygoui.SidebarOptions{
				Selected: selected, Collapsed: collapsed, Width: 160,
				Groups: []mygoui.SidebarGroupOptions{{Items: []mygoui.SidebarItemOptions{
					{ID: "home", Label: "Home", Icon: lucide.House()},
				}}},
			})
		}},
		{"ProgressBar colour", false, func(on *ui.Signal[bool]) {
			mygoui.ProgressBar(mygoui.ProgressOptions{
				Value: 60,
				ColorFunc: func() mygoui.IndicatorColor {
					if on.Get() {
						return mygoui.IndicatorDanger
					}
					return mygoui.IndicatorSuccess
				},
			})
		}},
		{"Statistic delta ink", false, func(on *ui.Signal[bool]) {
			mygoui.Statistic(mygoui.StatisticOptions{
				Value: "9", Delta: "1",
				DeltaStatusFunc: func() mygoui.StatusColor {
					if on.Get() {
						return mygoui.ColorDanger
					}
					return mygoui.ColorDefault
				},
			})
		}},
		{"Timeline marker status", false, func(on *ui.Signal[bool]) {
			mygoui.Timeline(mygoui.TimelineOptions{Items: []mygoui.TimelineItem{{
				Title: "Deploy",
				StatusFunc: func() mygoui.StatusColor {
					if on.Get() {
						return mygoui.ColorDanger
					}
					return mygoui.ColorDefault
				},
			}}})
		}},
		{"Button icon swap", false, func(on *ui.Signal[bool]) {
			mygoui.Button(mygoui.ButtonOptions{
				Label: "Copy", IconOnly: true, Variant: mygoui.ButtonOutline,
				IconFunc: func() *ui.SVG {
					if on.Get() {
						return lucide.Check()
					}
					return lucide.Copy()
				},
			})
		}},
		{"Banner appears", false, func(on *ui.Signal[bool]) {
			ui.Show(on, func() {
				mygoui.Banner(mygoui.BannerOptions{Text: "Heads up", Status: mygoui.ColorDanger})
			})
		}},
		{"Alert appears", false, func(on *ui.Signal[bool]) {
			ui.Show(on, func() {
				mygoui.Alert(mygoui.AlertOptions{Title: "Heads up", Status: mygoui.ColorDanger})
			})
		}},
		{"Image arrives", false, func(on *ui.Signal[bool]) {
			mygoui.Image(mygoui.ImageOptions{
				Label: "Photo", Width: 64, Height: 64,
				SourceFunc: func() ui.ImageSource {
					if on.Get() {
						return source
					}
					return nil
				},
				StatusFunc: func() mygoui.ImageStatus {
					if on.Get() {
						return mygoui.ImageReady
					}
					return mygoui.ImageLoading
				},
			})
		}},
		{"Avatar image arrives", false, func(on *ui.Signal[bool]) {
			mygoui.Avatar(mygoui.AvatarOptions{
				Name: "Ada Lovelace", Size: mygoui.AvatarLarge,
				ImageFunc: func() ui.ImageSource {
					if on.Get() {
						return source
					}
					return nil
				},
			})
		}},
	}
	for _, tc := range cases {
		for _, reduced := range []bool{false, true} {
			name := tc.name
			if reduced {
				name += " reduced motion"
			}
			t.Run(name, func(t *testing.T) {
				newTester := func(start bool) (*ui.Tester, *ui.Signal[bool]) {
					on := ui.NewSignal(start)
					tt := ui.NewTesterWith(func() {
						c := ui.Current()
						theme.ApplyMode(tc.dark)
						ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Background(func() s.Color { return theme.ColorsFor(c).Background })).Children(func() {
							tc.build(on)
						})
					}, 240, 160, ui.TesterOptions{ReduceMotion: reduced})
					return tt, on
				}
				snapshot := func(tt *ui.Tester) image.RGBA {
					img := *tt.Image()
					img.Pix = append([]uint8(nil), img.Pix...)
					return img
				}
				tt, on := newTester(false)
				tt.Advance(time.Second)
				off := snapshot(tt)
				on.Set(true)
				tt.Advance(34 * time.Millisecond)
				mid := snapshot(tt)
				tt.Advance(time.Second)
				settled := snapshot(tt)

				bx, by, best := 0, 0, 0
				for y := range settled.Rect.Dy() {
					for x := range settled.Rect.Dx() {
						if d := colorSpan(off, settled, x, y); d > best {
							bx, by, best = x, y, d
						}
					}
				}
				if best < 30 {
					t.Fatalf("the state change paints nothing: largest pixel change %d", best)
				}
				if done := float64(colorSpan(off, mid, bx, by)) / float64(best); done < 0.05 || done > 0.95 {
					t.Fatalf("at 75 ms the pixel (%d, %d) is %.0f%% of the way, want a frame in between", bx, by, done*100)
				}
				if tt.FrameRequested() {
					t.Fatal("the settled control keeps asking for frames")
				}

				built, _ := newTester(true)
				if d := colorSpan(settled, snapshot(built), bx, by); d > 6 {
					t.Fatalf("built in the new state, the pixel is off by %d on the first frame", d)
				}
				if built.FrameRequested() {
					t.Fatal("built in the new state, the control animates in")
				}
			})
		}
	}
}

// TestBlocksRevealWithHeightThenSettle pins content opening and closing: the
// parts below a spoiler or an expander row pass through an in
// between position and then settle, and reduced motion settles at once.
func TestBlocksRevealWithHeightThenSettle(t *testing.T) {
	cases := []struct {
		name  string
		build func(open *ui.Signal[bool])
		// below is the text that sits under the block.
		below string
		// toggle flips the block.
		toggle func(tt *ui.Tester, open *ui.Signal[bool])
	}{
		{"Spoiler", func(open *ui.Signal[bool]) {
			mygoui.Spoiler(mygoui.SpoilerOptions{Expanded: open, MaxHeight: 40}, func() {
				for i := range 8 {
					ui.Text("line").Key(i)
				}
			})
			ui.Text("Below")
		}, "Below", func(tt *ui.Tester, open *ui.Signal[bool]) { open.Set(true) }},
		{"Settings expander", func(open *ui.Signal[bool]) {
			mygoui.SettingsGroup(mygoui.SettingsGroupOptions{Rows: []mygoui.SettingsRow{{
				Title: "Advanced", Expanded: open,
				Rows: []mygoui.SettingsRow{{Title: "Proxy"}, {Title: "DNS"}},
			}}})
			ui.Text("Below")
		}, "Below", func(tt *ui.Tester, open *ui.Signal[bool]) { open.Set(true) }},
	}
	for _, tc := range cases {
		for _, reduced := range []bool{false, true} {
			name := tc.name
			if reduced {
				name += " reduced motion"
			}
			t.Run(name, func(t *testing.T) {
				open := ui.NewSignal(false)
				tt := ui.NewTester(func() {
					theme.ApplyMode(false)
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Gap(8)).Children(func() { tc.build(open) })
				}, 400, 400)
				tt.SetReduceMotion(reduced)
				tt.Advance(time.Second)
				from := findRect(t, tt, tc.below).Y
				tc.toggle(tt, open)
				tt.Frame()
				tt.Advance(100 * time.Millisecond)
				mid := findRect(t, tt, tc.below).Y
				tt.Advance(time.Second)
				to := findRect(t, tt, tc.below).Y
				if to-from < 20 {
					t.Fatalf("opening moved what is below by %v DIPs", to-from)
				}
				if reduced {
					if mid != to {
						t.Fatalf("reduced motion: after 100 ms the block is at %v, want %v at once", mid, to)
					}
				} else if mid <= from+1 || mid >= to-1 {
					t.Fatalf("after 100 ms what is below is at %v, want between %v and %v", mid, from, to)
				}
				if tt.FrameRequested() {
					t.Fatal("the settled block keeps asking for frames")
				}
			})
		}
	}
}
