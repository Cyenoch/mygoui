package uiarc_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/Cyenoch/mygoui/internal/gallery"
	kit "github.com/Cyenoch/mygoui/uiarc"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestJSONViewerExpandSearchHighlightCopyAndInvalid(t *testing.T) {
	for _, reduceMotion := range []bool{false, true} {
		query := ui.NewSignal("")
		var copied string
		tester := ui.NewTesterWith(func() {
			ui.Column().BaseStyle(s.Padding(12), s.Width(560), s.Gap(12)).Children(func() {
				kit.JSONViewer(`{"service":"gateway","nested":{"secret":"vault-token","port":8443},"tags":["edge","prod"]}`, kit.JSONViewerOptions{
					RootName:           "cfg",
					DefaultExpandDepth: 1,
					MaxHeight:          260,
					Query:              query,
					OnCopy:             func(_, _, text string) { copied = text },
				})
				kit.JSONViewer("{invalid json", kit.JSONViewerOptions{})
			})
		}, 620, 480, ui.TesterOptions{ReduceMotion: reduceMotion})
		checkRetained(t, tester)
		tester.Frame()

		if !tester.HasText("Invalid JSON") {
			t.Fatal("expected Invalid JSON alert for malformed input")
		}
		// Depth 1 opens root, so nested should be collapsed showing {2 keys}.
		if tester.HasExactText(`"vault-token"`) {
			t.Fatal("expected nested secret hidden when DefaultExpandDepth=1")
		}
		if !tester.HasText("{2 keys}") {
			t.Fatalf("expected collapsed summary '{2 keys}', got %v", tester.Texts())
		}

		// Search auto-expands matching ancestor and shows match count.
		if err := tester.Click("Search JSON"); err != nil {
			t.Fatal(err)
		}
		tester.Type("vault")
		tester.Frame()
		if !tester.HasText(`"vault-token"`) || !tester.HasExactText("1/1") {
			t.Fatalf("expected search auto-expand and 1/1 match counter, got %v", tester.Texts())
		}

		// Clear search, then use Expand all / Collapse all.
		tester.Key(0, ui.KeyEscape)
		tester.Frame()
		if err := tester.Click("Expand all"); err != nil {
			t.Fatal(err)
		}
		tester.Frame()
		if !tester.HasText(`"vault-token"`) {
			t.Fatal("expected Expand all to reveal nested keys")
		}
		if err := tester.Click("Copy value of cfg.service"); err != nil {
			t.Fatal(err)
		}
		if copied != "gateway" || tester.Clipboard() != "gateway" {
			t.Fatalf("expected copied 'gateway', got copied=%q clip=%q", copied, tester.Clipboard())
		}
		if err := tester.Click("Collapse all"); err != nil {
			t.Fatal(err)
		}
		tester.Frame()
		if tester.HasExactText("service") {
			t.Fatal("expected Collapse all to collapse root")
		}
	}
}

func TestJSONViewerCopiesOriginalSnapshot(t *testing.T) {
	ports := []int{8080}
	child := map[string]any{"ports": ports}
	data := map[string]any{"child": child}
	tester := ui.NewTester(func() { kit.JSONViewer(data, kit.JSONViewerOptions{}) }, 520, 300)
	checkRetained(t, tester)
	ports[0] = 9090
	child["changed"] = true
	for label, want := range map[string]string{
		"Copy JSON":                `{"child":{"ports":[8080]}}`,
		"Copy value of root.child": `{"ports":[8080]}`,
	} {
		if err := tester.Click(label); err != nil {
			t.Fatal(err)
		}
		var compact bytes.Buffer
		if err := json.Compact(&compact, []byte(tester.Clipboard())); err != nil || compact.String() != want {
			t.Errorf("%s copied %q", label, tester.Clipboard())
		}
	}
}

func TestJSONViewerPreservesNumbersAndRejectsTrailingInput(t *testing.T) {
	const raw = `{"id":9007199254740993,"amount":1.2300e-7}`
	for _, data := range []any{raw, []byte(raw), json.RawMessage(raw)} {
		tt := ui.NewTester(func() { kit.JSONViewer(data, kit.JSONViewerOptions{}) }, 520, 300)
		for key, want := range map[string]string{"id": "9007199254740993", "amount": "1.2300e-7"} {
			if err := tt.Click("Copy value of root." + key); err != nil || tt.Clipboard() != want || !tt.HasText(want) {
				t.Errorf("%T %s: display %v, clipboard %q, err %v", data, key, tt.Texts(), tt.Clipboard(), err)
			}
		}
		tt.Close()
	}
	tt := ui.NewTester(func() { kit.JSONViewer(raw+" {}", kit.JSONViewerOptions{}) }, 520, 300)
	defer tt.Close()
	if !tt.HasText("Invalid JSON") {
		t.Fatal("accepted trailing JSON")
	}
}

func TestJSONViewerHighlightOnRetainedRow(t *testing.T) {
	query := ui.NewSignal("")
	tester := ui.NewTesterWith(func() {
		kit.JSONViewer(`{"service":"gateway"}`, kit.JSONViewerOptions{Query: query, HideToolbar: true, HidePathBar: true})
	}, 420, 160, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	before := tester.Image()
	query.Set("gateway")
	tester.Advance(time.Second)
	if slices.Equal(before.Pix, tester.Image().Pix) {
		t.Fatal("no highlight for matching value")
	}
	query.Set("")
	tester.Advance(time.Second)
	if !slices.Equal(before.Pix, tester.Image().Pix) {
		t.Fatal("highlight persisted after clearing query")
	}
}

func TestMarkdownViewAndStreamWithThemeSwitch(t *testing.T) {
	app := kit.NewAppearance(false, kit.Neutral)
	src := ui.NewSignal("# Release Notes\n\n- **Fast** native `Markdown`\n")
	done := ui.NewSignal(false)

	tester := ui.NewTesterWith(func() {
		kit.KitProvider(app, func() {
			ui.Column().BaseStyle(s.Padding(16), s.Width(520), s.Gap(12)).Children(func() {
				kit.MarkdownView("## Static Doc\n\n| Key | Val |\n| --- | --- |\n| OK | true |\n", kit.MarkdownOptions{})
				kit.MarkdownStream(src, done, kit.MarkdownOptions{WrapCode: true})
			})
		})
	}, 580, 420, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	tester.Frame()

	if !tester.HasText("Static Doc") || !tester.HasText("OK") {
		t.Fatalf("expected Markdown table and heading, got %v", tester.Texts())
	}
	done.Set(true)
	tester.Advance(100 * time.Millisecond)
	if !tester.HasText("Release Notes") || !tester.HasText("Markdown") {
		t.Fatalf("expected streamed Markdown content, got %v", tester.Texts())
	}

	// Switch Light -> Dark without untracked reads or remakes.
	app.Dark.Set(true)
	tester.Frame()
}

func TestDiffViewerSplitUnifiedToggleAndCopy(t *testing.T) {
	layout := ui.NewSignal(kit.DiffSplit)
	tester := ui.NewTesterWith(func() {
		ui.Box().BaseStyle(s.Padding(12), s.Width(640)).Children(func() {
			kit.DiffViewer("a := 1\nb := 2\n", "a := 1\nb := 3\nc := 4\n", kit.DiffViewerOptions{
				Filename:     "main.go",
				Layout:       kit.DiffSplit,
				LayoutSignal: layout,
				MaxHeight:    240,
			})
		})
	}, 680, 340, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	tester.Frame()

	if !tester.HasExactText("main.go") || !tester.HasExactText("+2") || !tester.HasExactText("-1") {
		t.Fatalf("expected header stats +2/-1, texts=%v", tester.Texts())
	}
	if err := tester.Click("Unified"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if layout.Peek() != kit.DiffUnified {
		t.Fatalf("expected layout switched to DiffUnified, got %v", layout.Peek())
	}
	if err := tester.Click("Copy updated text"); err != nil {
		t.Fatal(err)
	}
	if tester.Clipboard() != "a := 1\nb := 3\nc := 4\n" {
		t.Fatalf("unexpected diff copy payload: %q", tester.Clipboard())
	}
}

func TestLogViewerFilterSearchFollowEndAndClear(t *testing.T) {
	initial := make([]kit.LogEntry, 0, 120)
	for i := 1; i <= 120; i++ {
		lvl := kit.LogInfo
		msg := fmt.Sprintf("handled request #%03d", i)
		if i == 118 {
			lvl = kit.LogError
			msg = "fatal upstream timeout"
		}
		initial = append(initial, kit.LogEntry{
			ID:        fmt.Sprintf("log-%d", i),
			Timestamp: fmt.Sprintf("10:00:%02d", i%60),
			Level:     lvl,
			Message:   msg,
		})
	}
	entries := ui.NewSignalFunc(initial, nil)
	follow := ui.NewSignal(true)

	tester := ui.NewTesterWith(func() {
		ui.Box().BaseStyle(s.Padding(12), s.Width(640)).Children(func() {
			kit.LogViewer(entries, kit.LogViewerOptions{
				Label:     "Worker logs",
				MaxHeight: 220,
				Follow:    follow,
			})
		})
	}, 680, 340, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	tester.Frame()

	// FollowEnd starts at the end so #120 is visible while #001 is virtualized away.
	if !tester.HasText("handled request #120") || tester.HasText("handled request #001") {
		t.Fatalf("expected virtualized LogViewer at end, texts=%v", tester.Texts())
	}

	// Filter by Error level.
	if err := tester.Click("Error"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if !tester.HasText("fatal upstream timeout") || tester.HasText("handled request #120") {
		t.Fatalf("expected only Error log entry, texts=%v", tester.Texts())
	}

	// Switch back to All, search for "timeout".
	if err := tester.Click("All"); err != nil {
		t.Fatal(err)
	}
	if err := tester.Click("Filter logs"); err != nil {
		t.Fatal(err)
	}
	tester.Type("timeout")
	tester.Frame()
	if !tester.HasText("fatal upstream timeout") || tester.HasText("handled request #120") {
		t.Fatalf("expected search filter for 'timeout', texts=%v", tester.Texts())
	}

	// Copy filtered log and clear.
	if err := tester.Click("Copy logs"); err != nil {
		t.Fatal(err)
	}
	if tester.Clipboard() != "10:00:58 [ERROR] fatal upstream timeout" {
		t.Fatalf("unexpected copied log: %q", tester.Clipboard())
	}

	if err := tester.Click("Clear"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	// Append new line with Follow enabled -> stays visible at end.
	next := append(slices.Clone(entries.Peek()), kit.LogEntry{
		ID: "log-121", Timestamp: "10:01:01", Level: kit.LogInfo, Message: "tail entry #121",
	})
	entries.Set(next)
	tester.Frame()
	if !tester.HasText("tail entry #121") {
		t.Fatalf("expected FollowEnd to reveal tail entry #121, texts=%v", tester.Texts())
	}

	// Clear logs shows EmptyState.
	if err := tester.Click("Clear logs"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if !tester.HasText("No matching log entries") {
		t.Fatalf("expected EmptyState after Clear logs, texts=%v", tester.Texts())
	}
}

func TestGalleryViewersAndActionsRegistered(t *testing.T) {
	pages := gallery.Pages()
	wantIDs := []string{
		"ButtonGroup", "ActionButton", "ConfirmMorph",
		"InlineEdit", "OTPInput", "ShortcutRecorder", "FileUpload",
		"Timeline", "Steps", "DocumentTabs",
		"JSONViewer", "MarkdownView", "DiffViewer", "LogViewer",
	}
	for _, id := range wantIDs {
		if !slices.Contains(pages, id) {
			t.Fatalf("Gallery missing registered viewer/action page %q", id)
		}
	}
	if !slices.Contains(gallery.Categories(), "Developer") {
		t.Fatal("Gallery missing Developer category")
	}
	t.Logf("Total registered Gallery pages: %d", len(pages))
}

func TestJSONViewerCycleMaxDepthSearchCollapseAndMatchNav(t *testing.T) {
	// Circular map & slice must never panic and must display [Circular].
	cyclic := map[string]any{"name": "root"}
	cyclic["self"] = cyclic
	// Deep > 64 map must display [Max depth].
	deep := map[string]any{"leaf": "bottom"}
	for range 70 {
		deep = map[string]any{"child": deep}
	}

	tester := ui.NewTesterWith(func() {
		ui.Column().BaseStyle(s.Padding(12), s.Width(580), s.Gap(10)).Children(func() {
			kit.JSONViewer(cyclic, kit.JSONViewerOptions{
				RootName:           "cycle",
				DefaultExpandDepth: 2,
				MaxHeight:          140,
			})
			kit.JSONViewer(deep, kit.JSONViewerOptions{
				RootName:           "deep",
				DefaultExpandDepth: 80,
				MaxHeight:          140,
			})
		})
	}, 620, 440, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	tester.Frame()

	if !tester.HasExactText("[Circular]") {
		t.Fatalf("expected [Circular] marker for cyclic map, texts=%v", tester.Texts())
	}
	deepRow, ok := tester.Find("deep")
	if !ok {
		t.Fatal("missing deep root row")
	}
	tester.Scroll(ui.Point{X: deepRow.X + 20, Y: deepRow.Y + 20}, 0, 5000)
	tester.Frame()
	if !tester.HasExactText("[Max depth]") {
		t.Fatalf("expected [Max depth] marker for >64 nested map, texts=%v", tester.Texts())
	}

	var copies []string
	query := ui.NewSignal("")
	multiTester := ui.NewTesterWith(func() {
		ui.Box().BaseStyle(s.Padding(12), s.Width(580)).Children(func() {
			kit.JSONViewer(`{"a":{"hit":"one"},"b":{"hit":"two"},"c":{"hit":"three"}}`, kit.JSONViewerOptions{
				RootName:  "multi",
				MaxHeight: 220,
				Query:     query,
				OnCopy:    func(path, _, text string) { copies = append(copies, path+"="+text) },
			})
		})
	}, 620, 340, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, multiTester)
	multiTester.Frame()

	query.Set("hit")
	multiTester.Frame()
	if !multiTester.HasExactText("1/3") {
		t.Fatalf("expected 1/3 match counter, texts=%v", multiTester.Texts())
	}
	// Click Collapse all while searching -> branches must actually collapse and stay collapsed.
	if err := multiTester.Click("Collapse all"); err != nil {
		t.Fatal(err)
	}
	multiTester.Frame()
	if multiTester.HasText(`"one"`) {
		t.Fatalf("expected Collapse all during active search to hide nested leaf 'one', texts=%v", multiTester.Texts())
	}
	// Re-expand all and navigate matches 1/3 -> 2/3 -> 3/3 -> 2/3.
	if err := multiTester.Click("Expand all"); err != nil {
		t.Fatal(err)
	}
	multiTester.Frame()
	if err := multiTester.Click("Next match"); err != nil {
		t.Fatal(err)
	}
	multiTester.Frame()
	if !multiTester.HasExactText("2/3") {
		t.Fatalf("expected 2/3 after clicking Next match, texts=%v", multiTester.Texts())
	}
	// Focus "Search JSON" and press Enter -> Next match (3/3), Shift+Enter -> Previous match (2/3).
	if err := multiTester.Focus("Search JSON"); err != nil {
		t.Fatal(err)
	}
	multiTester.Key(0, ui.KeyEnter)
	multiTester.Frame()
	if !multiTester.HasExactText("3/3") {
		t.Fatalf("expected 3/3 on Enter in search input, texts=%v", multiTester.Texts())
	}
	if !multiTester.HasExactText("multi.c.hit") || !multiTester.HasExactText("string") {
		t.Fatalf("wrong path or type after keyboard navigation: %v", multiTester.Texts())
	}
	multiTester.Key(ui.Shift, ui.KeyEnter)
	multiTester.Frame()
	if !multiTester.HasExactText("2/3") {
		t.Fatalf("expected 2/3 on Shift+Enter in search input, texts=%v", multiTester.Texts())
	}

	// Click Copy path and toolbar Copy JSON -> both must invoke options.OnCopy.
	if err := multiTester.Click("Copy path"); err != nil {
		t.Fatal(err)
	}
	if err := multiTester.Click("Copy JSON"); err != nil {
		t.Fatal(err)
	}
	if len(copies) < 2 {
		t.Fatalf("expected OnCopy invoked for both Copy path and Copy JSON, got %v", copies)
	}
}

func TestLogViewerEmptyIDKeysAndFollowBidirectionalSync(t *testing.T) {
	var raw []kit.LogEntry
	for i := 1; i <= 80; i++ {
		// Deliberately leave ID empty and share timestamp across pairs to test unique index keying.
		raw = append(raw, kit.LogEntry{
			Timestamp: "10:00:00",
			Level:     kit.LogInfo,
			Message:   fmt.Sprintf("dup-ts entry #%03d", i),
		})
	}
	entries := ui.NewSignalFunc(raw, nil)
	follow := ui.NewSignal(true)
	tester := ui.NewTesterWith(func() {
		ui.Box().BaseStyle(s.Padding(12), s.Width(600)).Children(func() {
			kit.LogViewer(entries, kit.LogViewerOptions{
				Label:     "Sync logs",
				MaxHeight: 180,
				Follow:    follow,
			})
		})
	}, 640, 320, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	tester.Frame()

	if !tester.HasText("dup-ts entry #080") {
		t.Fatalf("expected tail entry #080 visible, texts=%v", tester.Texts())
	}

	// Scroll up inside the log list -> list.AtEnd() becomes false and follow signal syncs to false.
	b, ok := tester.Find("Sync logs")
	if !ok {
		t.Fatal("missing Sync logs")
	}
	tester.Scroll(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H - 40}, 0, -400)
	tester.Frame()
	if follow.Peek() {
		t.Fatalf("expected follow signal to turn false after scrolling away from bottom")
	}

	// Externally setting follow to true must scroll back to bottom.
	follow.Set(true)
	tester.Frame()
	if !tester.HasText("dup-ts entry #080") {
		t.Fatalf("expected setting follow=true externally to scroll back to end, texts=%v", tester.Texts())
	}
}
