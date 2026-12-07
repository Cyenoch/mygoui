package navigation_test

import (
	"testing"
	"time"

	"github.com/Cyenoch/mygoui/navigation"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// sectionLines returns the visible heights of four stacked body lines, in
// order. A line the growing panel has not revealed has no height.
func sectionLines(tt *ui.Tester) [4]float32 {
	var h [4]float32
	for i, text := range []string{"Alpha line", "Bravo line", "Charlie line", "Delta line"} {
		if r, ok := tt.Find(text); ok {
			h[i] = r.H
		}
	}
	return h
}

// linesShow reports whether all four lines show about want DIP each.
func linesShow(got [4]float32, want float32) bool {
	for _, h := range got {
		if h < want-0.5 || h > want+0.5 {
			return false
		}
	}
	return true
}

func fourLineAccordion(expanded *ui.Signal[[]string]) {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
		navigation.Accordion(navigation.AccordionOptions{
			Expanded: expanded,
			Items: []navigation.AccordionItemOptions{{
				Key: "section", Title: "Section",
				Body: func() {
					ui.Column().Style(s.NoShrink(true)).Children(func() {
						for _, line := range []string{"Alpha line", "Bravo line", "Charlie line", "Delta line"} {
							ui.Text(line).Style(s.FontSize(14), s.FixedLineHeight(20))
						}
					})
				},
			}},
		})
		ui.Box().Label("below").Style(s.Height(4))
	})
}

// TestAccordionPanelGrowsContinuously opens a section and reads the clip
// between frames: the first line shows whole, the next is partly revealed and
// the rest are not yet, so the panel grows instead of appearing.
func TestAccordionPanelGrowsContinuously(t *testing.T) {
	expanded := ui.NewSignalFunc([]string{}, nil)
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		fourLineAccordion(expanded)
	}, 480, 360)
	if got := sectionLines(tt); got != [4]float32{} {
		t.Fatalf("closed section shows lines of %v", got)
	}

	if err := tt.Click("Section"); err != nil {
		t.Fatal(err)
	}
	if got := expanded.Get(); len(got) != 1 || got[0] != "section" {
		t.Fatalf("the header did not expand the section: %v", got)
	}
	tt.Advance(40 * time.Millisecond)
	mid := sectionLines(tt)
	var shown float32
	for i, h := range mid {
		shown += h
		if i > 0 && h > mid[i-1]+0.5 {
			t.Fatalf("the lines are not revealed in order: %v", mid)
		}
	}
	// The panel body is four 20 DIP lines and 16 DIP of bottom padding:
	// partway through, some lines show and the clip cuts the rest.
	if shown <= 0 || shown >= 96 {
		t.Fatalf("after 40 ms the panel shows %v of 96 DIP: no growth", shown)
	}

	tt.Advance(400 * time.Millisecond)
	if got := sectionLines(tt); !linesShow(got, 20) {
		t.Fatalf("settled open lines show %v, want four of 20", got)
	}
}

// TestAccordionReversalKeepsItsProgress closes and reopens mid-animation: the
// panel carries on from the height it reached instead of snapping shut or
// jumping open, and it settles where the last choice put it.
func TestAccordionReversalKeepsItsProgress(t *testing.T) {
	expanded := ui.NewSignalFunc([]string{}, nil)
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		fourLineAccordion(expanded)
	}, 480, 360)
	panelH := func() float32 {
		b, ok := tt.Find("below")
		if !ok {
			t.Fatal("missing below sentinel")
		}
		return b.Y
	}
	baseY := panelH()
	if err := tt.Click("Section"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(400 * time.Millisecond)
	openY := panelH()
	if openY-baseY < 90 {
		t.Fatalf("open panel height %v, want >= 90", openY-baseY)
	}

	// Closing, then reopening 48 ms in.
	if err := tt.Click("Section"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(48 * time.Millisecond)
	closingH := panelH() - baseY
	if closingH <= 20 || closingH >= openY-baseY-1 {
		t.Fatalf("the closing panel did not keep a partial height: %v of %v", closingH, openY-baseY)
	}
	if err := tt.Click("Section"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	reopenedH := panelH() - baseY
	if reopenedH < closingH-2 {
		t.Fatalf("reopening started at %v DIP, below where the close left it (%v)", reopenedH, closingH)
	}
	if reopenedH >= openY-baseY-1 {
		t.Fatalf("reopening jumped open: %v of %v", reopenedH, openY-baseY)
	}

	tt.Advance(400 * time.Millisecond)
	if got := sectionLines(tt); !linesShow(got, 20) {
		t.Fatalf("reopened section settled at %v", got)
	}

	// Closing again settles closed, and a settled panel builds nothing.
	if err := tt.Click("Section"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(400 * time.Millisecond)
	if got := sectionLines(tt); got != [4]float32{} {
		t.Fatalf("closed section settled showing %v", got)
	}
	if tt.HasText("Alpha line") {
		t.Fatal("a settled closed section still builds its panel")
	}
}

// TestAccordionReducedMotionOpensAtOnce pins the reduced-motion contract: the
// panel is fully open in the next frame, with no reveal in between.
func TestAccordionReducedMotionOpensAtOnce(t *testing.T) {
	expanded := ui.NewSignalFunc([]string{}, nil)
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		fourLineAccordion(expanded)
	}, 480, 360)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	if err := tt.Click("Section"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := sectionLines(tt); !linesShow(got, 20) {
		t.Fatalf("reduced motion opened to %v, not all four lines", got)
	}
}

func threeTabs(selected *ui.Signal[int]) {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24)).Children(func() {
		navigation.Tabs(navigation.TabsOptions{
			Selected: selected,
			Items: []navigation.TabOptions{
				{Label: "One", Content: func() {}},
				{Label: "Two", Content: func() {}},
				{Label: "Three", Content: func() {}},
			},
		})
	})
}

// pillPixel is a point inside a tab that only the selection pill covers: above
// the label ink and inside the rounded corner.
func pillPixel(tab ui.Rect) (int, int) {
	return int(tab.X + tab.W/2), int(tab.Y) + 3
}

// TestTabsIndicatorSlidesAndSettles checks the pill is still under the old tab
// on the frame the new one is chosen, and that it is gone from there once the
// slide settles on the new tab.
func TestTabsIndicatorSlidesAndSettles(t *testing.T) {
	selected := ui.NewSignal(0)
	var colors theme.Palette
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		colors = theme.Colors()
		threeTabs(selected)
	}, 640, 320)

	one := mustFind(t, tt, "One")
	x, y := pillPixel(one)
	wantNavHoverPixel(t, tt.Image(), x, y, colors.Segment, "initial pill")

	if err := tt.Click("Two"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if selected.Get() != 1 {
		t.Fatalf("selection=%d, want 1", selected.Get())
	}
	one, two := mustFind(t, tt, "One"), mustFind(t, tt, "Two")
	x, y = pillPixel(one)
	wantNavHoverPixel(t, tt.Image(), x, y, colors.Segment, "pill on the frame the next tab is chosen")
	x, y = pillPixel(two)
	wantNavHoverPixel(t, tt.Image(), x, y, colors.MutedBackground.Over(colors.Background), "tab the pill has not reached")

	tt.Advance(400 * time.Millisecond)
	x, y = pillPixel(one)
	wantNavHoverPixel(t, tt.Image(), x, y, colors.MutedBackground.Over(colors.Background), "old tab once the slide settles")
	x, y = pillPixel(two)
	wantNavHoverPixel(t, tt.Image(), x, y, colors.Segment, "settled pill")
}

// TestTabsIndicatorSettlesAfterReversal chooses a third tab mid-slide and
// checks the indicator ends on it.
func TestTabsIndicatorSettlesAfterReversal(t *testing.T) {
	selected := ui.NewSignal(0)
	var colors theme.Palette
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		colors = theme.Colors()
		threeTabs(selected)
	}, 640, 320)
	if err := tt.Click("Two"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(100 * time.Millisecond)
	if err := tt.Click("Three"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(400 * time.Millisecond)
	one, three := mustFind(t, tt, "One"), mustFind(t, tt, "Three")
	x, y := pillPixel(one)
	wantNavHoverPixel(t, tt.Image(), x, y, colors.MutedBackground.Over(colors.Background), "first tab after the reversal")
	x, y = pillPixel(three)
	wantNavHoverPixel(t, tt.Image(), x, y, colors.Segment, "pill after the reversal")
}

// TestTabsIndicatorReducedMotion snaps the pill to a new choice at once.
func TestTabsIndicatorReducedMotion(t *testing.T) {
	selected := ui.NewSignal(0)
	var colors theme.Palette
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		colors = theme.Colors()
		threeTabs(selected)
	}, 640, 320)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	if err := tt.Click("Two"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	one, two := mustFind(t, tt, "One"), mustFind(t, tt, "Two")
	x, y := pillPixel(two)
	wantNavHoverPixel(t, tt.Image(), x, y, colors.Segment, "pill at once")
	x, y = pillPixel(one)
	wantNavHoverPixel(t, tt.Image(), x, y, colors.MutedBackground.Over(colors.Background), "old tab at once")
}

// TestTabsSecondaryUnderline checks the accent rule sits on the selected tab's
// bottom edge, two DIP thick, and that the tab is square rather than a pill.
func TestTabsSecondaryUnderline(t *testing.T) {
	selected := ui.NewSignal(0)
	var colors theme.Palette
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		colors = theme.Colors()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Background(colors.Background)).Children(func() {
			navigation.Tabs(navigation.TabsOptions{
				Variant:  navigation.TabsSecondary,
				Selected: selected,
				Items: []navigation.TabOptions{
					{Label: "One", Content: func() {}},
					{Label: "Two", Content: func() {}},
				},
			})
		})
	}, 640, 320)
	one := mustFind(t, tt, "One")
	x := int(one.X + one.W/2)
	wantNavHoverPixel(t, tt.Image(), x, int(one.Y+one.H)-1, colors.Foreground, "underline")
	wantNavHoverPixel(t, tt.Image(), x, int(one.Y+one.H)-4, colors.Background, "above the underline")
	wantNavHoverPixel(t, tt.Image(), int(one.X)+6, int(one.Y)+6, colors.Background, "secondary tab face")
}

// TestDropdownEscapeCloses checks Escape dismisses the panel and keeps a
// caller-owned open flag in step.
func TestDropdownEscapeCloses(t *testing.T) {
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		navigation.Dropdown(navigation.DropdownOptions{
			Open: open, Label: "Actions",
			Menu: navigation.MenuOptions{Sections: []navigation.MenuSectionOptions{{
				Items: []navigation.MenuItemOptions{{Key: "edit", Label: "Edit"}},
			}}},
		})
	}, 640, 480)
	if err := tt.Click("Actions"); err != nil {
		t.Fatal(err)
	}
	if !open.Get() || !tt.HasText("Edit") {
		t.Fatal("the trigger did not open the menu")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if open.Get() || tt.HasText("Edit") {
		t.Fatal("Escape did not close the panel")
	}
}

// TestDropdownEntryFade verifies the menu appears and remains usable with
// both normal and reduced motion; it shares the page background color.
func TestDropdownEntryFade(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		open := ui.NewSignal(false)
		tt := ui.NewTester(func() {
			theme.ApplyMode(false)
			navigation.Dropdown(navigation.DropdownOptions{Open: open, Label: "Actions",
				Menu: navigation.MenuOptions{Sections: []navigation.MenuSectionOptions{{Items: []navigation.MenuItemOptions{{Label: "Edit"}}}}}})
		}, 640, 480)
		if reduced {
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
		}
		if err := tt.Click("Actions"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(300 * time.Millisecond)
		if !open.Get() || !tt.HasText("Edit") {
			t.Fatal("menu did not settle open")
		}
	}
}

// TestPaginationSummaryLayout checks the summary shares the row on a wide
// pagination and stacks above the controls below the 640 DIP breakpoint.
func TestPaginationSummaryLayout(t *testing.T) {
	page := ui.NewSignal(2)
	view := func() {
		theme.ApplyMode(false)
		ui.Column().Style(s.Width(s.Fill), s.Padding(24)).Children(func() {
			navigation.Pagination(navigation.PaginationOptions{
				Page: page, Pages: 12, Siblings: 1,
				Summary: func() { ui.Text("Showing 11-20 of 120 results") },
			})
		})
	}
	wide := ui.NewTester(view, 900, 240)
	summary := mustFind(t, wide, "Showing 11-20 of 120 results")
	next := mustFind(t, wide, "Next")
	if summary.X >= next.X {
		t.Fatalf("summary at %v is not before the controls at %v", summary.X, next.X)
	}
	if d := abs32(summary.Y + summary.H/2 - (next.Y + next.H/2)); d > 2 {
		t.Fatalf("summary and controls are %v DIP apart vertically, want one row", d)
	}

	narrow := ui.NewTester(view, 600, 320)
	narrow.Frame()
	narrow.Frame()
	summary = mustFind(t, narrow, "Showing 11-20 of 120 results")
	next = mustFind(t, narrow, "Next")
	if next.Y < summary.Y+summary.H {
		t.Fatalf("narrow: controls at %v do not stack below the summary ending at %v",
			next.Y, summary.Y+summary.H)
	}
}

func mustFind(t *testing.T, tt *ui.Tester, label string) ui.Rect {
	t.Helper()
	r, ok := tt.Find(label)
	if !ok {
		t.Fatalf("%q is not shown", label)
	}
	return r
}
