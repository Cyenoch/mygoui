package gallery

import (
	"fmt"
	"slices"

	kit "github.com/Cyenoch/mygoui"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func developerPages() []*docPage {
	return []*docPage{
		{
			ID:       "JSONViewer",
			Title:    "JSON viewer",
			Summary:  "Virtualized collapsible JSON tree with search highlighting, Oklab type colors, expand/collapse controls, and value/path copy.",
			Keywords: "json viewer tree search inspect payload copy",
			Tag:      "New",
			Code: `kit.JSONViewer(payload, kit.JSONViewerOptions{
	RootName:           "response",
	DefaultExpandDepth: 2,
	MaxHeight:          320,
})`,
			WhenToUse: []string{
				"Inspect API payloads, configuration objects, or nested telemetry records interactively.",
			},
			API: []apiRow{
				{"data", "any", "Accepts string, []byte, json.RawMessage, maps, slices, or structs"},
				{"DefaultExpandDepth", "int", "Initial expanded depth (default 1; Collapsed: true collapses root)"},
				{"HideToolbar / HidePathBar", "bool", "Hide search/expand toolbar or bottom selected-path bar"},
			},
			Keyboard: []keyRow{
				{"Up / Down", "Move selection across visible JSON rows"},
				{"Enter", "Expand or collapse selected object/array node"},
			},
			Preview: func(_ int) {
				payload := map[string]any{
					"service": "edge-gateway",
					"version": "2.4.0",
					"healthy": true,
					"replicas": []any{
						map[string]any{"region": "iad", "latencyMs": 14.2, "ready": true},
						map[string]any{"region": "fra", "latencyMs": 28.6, "ready": true},
					},
					"limits": map[string]any{
						"maxConnections": 4096,
						"tlsFallback":    nil,
					},
				}
				kit.JSONViewer(payload, kit.JSONViewerOptions{
					RootName:           "cluster",
					DefaultExpandDepth: 2,
					MaxHeight:          300,
					Label:              "Cluster status JSON",
				})
			},
		},
		{
			ID:       "MarkdownView",
			Title:    "Markdown view",
			Summary:  "Native beta.13 ui/markdown parser and renderer styled with mygoui M0 typography, Oklab code tokens, tables, and alerts.",
			Keywords: "markdown md view stream prose documentation alerts",
			Tag:      "New",
			Code: `kit.MarkdownView(markdownSource, kit.MarkdownOptions{
	WrapCode: true,
})`,
			WhenToUse: []string{
				"Render rich documentation, release notes, or streaming AI responses natively without a WebView.",
			},
			API: []apiRow{
				{"MarkdownView", "func(StringValue, MarkdownOptions)", "Renders complete Markdown document"},
				{"MarkdownStream", "func(StringValue, BoolValue, MarkdownOptions)", "Streams incoming Markdown tokens smoothly until done"},
				{"WrapCode / PreserveLineBreaks", "bool", "Wrap code fences or keep soft breaks"},
			},
			Preview: func(_ int) {
				doc := `# Architecture Overview

Built on **MyGo beta.13** native layout with *Oklab* color mixing and ` + "`TypeScale`" + ` metrics.

> [!TIP]
> Theme tokens adapt automatically between Light and Dark modes.

| Module | Role | Status |
| --- | --- | --- |
| Tokens | Oklab light & dark palette | Ready |
| DiffViewer | Virtualized side-by-side diff | Ready |

` + "```go\n" + `kit.MarkdownView(doc, kit.MarkdownOptions{})
` + "```"
				kit.Surface(func() {
					kit.MarkdownView(doc, kit.MarkdownOptions{WrapCode: true})
				}, s.Padding(20), s.Radius(kit.Radii.Panel))
			},
		},
		{
			ID:       "DiffViewer",
			Title:    "Diff viewer",
			Summary:  "Virtualized side-by-side and unified diff viewer powered by beta.13 ui/editor.DiffView with +N/-M stats and Oklab tints.",
			Keywords: "diff viewer patch unified split compare editor",
			Tag:      "New",
			Code: `kit.DiffViewer(oldSource, newSource, kit.DiffViewerOptions{
	Filename: "actions.go",
	Layout:   kit.DiffSplit,
})`,
			WhenToUse: []string{
				"Compare code revisions, config updates, or generated patches in Split or Unified layout.",
			},
			API: []apiRow{
				{"Filename / Language", "string", "Header label and syntax highlighter language"},
				{"Layout", "DiffLayout", "DiffSplit (side-by-side) or DiffUnified"},
				{"State", "*editor.DiffState", "Optional caller-owned beta.13 DiffState for hunk navigation/review"},
			},
			Preview: func(_ int) {
				oldCode := `package config

type Server struct {
	Host string
	Port int
	TLS  bool
}

func DefaultServer() Server {
	return Server{Host: "127.0.0.1", Port: 8080}
}`
				newCode := `package config

import "time"

type Server struct {
	Host    string
	Port    int
	Timeout time.Duration
	TLS     bool
}

func DefaultServer() Server {
	return Server{
		Host:    "0.0.0.0",
		Port:    8443,
		Timeout: 15 * time.Second,
		TLS:     true,
	}
}`
				kit.DiffViewer(oldCode, newCode, kit.DiffViewerOptions{
					Filename:  "server.go",
					Layout:    kit.DiffSplit,
					MaxHeight: 280,
					Label:     "Config diff",
				})
			},
		},
		{
			ID:       "LogViewer",
			Title:    "Log viewer",
			Summary:  "Virtualized log stream with level filter pills, SearchInput highlighting, beta.13 FollowEnd auto-scroll, and copy/clear.",
			Keywords: "log viewer stream tail followend filter search debug warn error",
			Tag:      "New",
			Code: `entries := ui.NewSignalFunc([]kit.LogEntry{
	{ID: "1", Timestamp: "14:20:01.012", Level: kit.LogInfo, Message: "listening on :8443"},
}, nil)
kit.LogViewer(entries, kit.LogViewerOptions{Label: "Server logs"})`,
			WhenToUse: []string{
				"Stream high-volume application logs, build output, or worker diagnostics with live filtering.",
			},
			API: []apiRow{
				{"Follow", "*ui.Signal[bool]", "Controls FollowEnd auto-scroll to newest entry"},
				{"LevelFilter", "*ui.Signal[int]", "Selected filter (-1 = All, 0..3 = Debug/Info/Warn/Error)"},
				{"Query", "*ui.Signal[string]", "Filter and highlight matching log messages"},
			},
			Preview: func(_ int) {
				seq := 5
				entries := ui.NewSignalFunc([]kit.LogEntry{
					{ID: "1", Timestamp: "14:20:01.012", Level: kit.LogDebug, Message: "loading Oklab theme tokens (Neutral)"},
					{ID: "2", Timestamp: "14:20:01.148", Level: kit.LogInfo, Message: "edge-gateway listening on 0.0.0.0:8443"},
					{ID: "3", Timestamp: "14:20:02.410", Level: kit.LogWarn, Message: "slow upstream response from iad-02 (412ms)"},
					{ID: "4", Timestamp: "14:20:03.005", Level: kit.LogError, Message: "tls handshake timeout for 203.0.113.42"},
					{ID: "5", Timestamp: "14:20:03.620", Level: kit.LogInfo, Message: "reconnected pool iad-02 (latency 18ms)"},
				}, nil)
				demoStack(func() {
					kit.LogViewer(entries, kit.LogViewerOptions{
						Label:     "Runtime logs",
						MaxHeight: 240,
					})
					demoRow(func() {
						kit.Button("Append info line", kit.ButtonOptions{Size: kit.Small, Variant: kit.Secondary}).OnClick(func() {
							seq++
							next := append(slices.Clone(entries.Peek()), kit.LogEntry{
								ID:        fmt.Sprintf("live-%d", seq),
								Timestamp: fmt.Sprintf("14:20:%02d.100", 3+seq),
								Level:     kit.LogInfo,
								Message:   fmt.Sprintf("processed batch #%d in 12ms", seq),
							})
							entries.Set(next)
						})
					})
				})
			},
		},
	}
}
