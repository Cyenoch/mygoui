package mygoui_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	kit "github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/internal/gallery"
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
		if !tester.HasText(`"vault-token"`) || !tester.HasExactText("1 match") {
			t.Fatalf("expected search auto-expand and 1 match, got %v", tester.Texts())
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

func TestGalleryM5aAllFourteenPagesRegistered(t *testing.T) {
	pages := gallery.Pages()
	wantIDs := []string{
		"ButtonGroup", "ActionButton", "ConfirmMorph",
		"InlineEdit", "OTPInput", "ShortcutRecorder", "FileUpload",
		"Timeline", "Steps", "DocumentTabs",
		"JSONViewer", "MarkdownView", "DiffViewer", "LogViewer",
	}
	for _, id := range wantIDs {
		if !slices.Contains(pages, id) {
			t.Fatalf("Gallery missing registered M5a page %q", id)
		}
	}
	if !slices.Contains(gallery.Categories(), "Developer") {
		t.Fatal("Gallery missing Developer category")
	}
	t.Logf("Total registered Gallery pages: %d", len(pages))
}
