package gallery

import (
	"context"
	"encoding/json"
	"fmt"
	"iter"
	"slices"
	"strings"
	"time"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygostack/ai"
	"github.com/Cyenoch/mygostack/db"
	kit "github.com/Cyenoch/mygoui/uiarc"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func workspaceScreens() []*docPage {
	return []*docPage{
		{
			ID:       "AIWorkbench",
			Title:    "AI Workbench",
			Summary:  "Three-pane AI engineering studio with per-thread Sessions, Two-Lane AIChatThread, code artifacts, and real Tool trace / Token budget.",
			Keywords: "ai workbench assistant aichatthread usesession chatthread jsonviewer usagemeter markdown codeblock trace",
			Filename: "ai_workbench.go",
			WhenToUse: []string{
				"Deliver desktop AI engineering workflows combining multi-session chat, structured tool traces, and token budget observability.",
			},
			Code: `chat := ai.UseSession(threadSession, ai.WithStateSignal(persistedSnap))
kit.Scaffold(kit.ScaffoldOptions{
	Embedded:          true,
	FullWidthTitleBar: true,
	SidebarWidth:      ui.NewSignal[float32](190),
	Sidebar:           func() { kit.SidebarWith(threadID, "AI sessions", kit.SidebarOptions{Borderless: true}, threadsFn) },
	TitleBar:          kit.TitleBarOptions{Embedded: true, Title: "AI Workbench", Trailing: modelSelectFn},
	Content:           func() { kit.AIChatThread(chat, kit.AIChatOptions{Height: 292, OnSend: sendFn}) },
})`,
			Preview: func(reset int) { renderAIWorkbenchScreen(reset) },
		},
		{
			ID:       "DesktopSettings",
			Title:    "Desktop Settings App",
			Summary:  "Native desktop preferences app with searchable categories, ShortcutRecorder bindings, TagInput, and Save bar.",
			Keywords: "desktop settings preferences scaffold shortcutrecorder switch select taginput save reset",
			Filename: "desktop_settings.go",
			WhenToUse: []string{
				"Organize rich desktop application preferences across categories with live shortcut capture and explicit dirty-state persistence.",
			},
			Code: `kit.Scaffold(kit.ScaffoldOptions{
	Embedded:          true,
	FullWidthTitleBar: true,
	SidebarWidth:      ui.NewSignal[float32](184),
	Sidebar:           func() { kit.SidebarWith(category, "Preferences categories", kit.SidebarOptions{Borderless: true}, catsFn) },
	TitleBar:          kit.TitleBarOptions{Embedded: true, Title: "Preferences", Trailing: searchInputFn},
	Content:           func() { kit.SettingsSection("Shortcuts", kit.CardOptions{}, shortcutsFn); kit.ShortcutRecorder(cmdKey, kit.ShortcutRecorderOptions{}) },
})`,
			Preview: func(_ int) { renderDesktopSettingsScreen() },
		},
	}
}

type wbTraceInput struct {
	Target string `json:"target"`
	File   string `json:"file"`
}

type wbTraceOutput struct {
	Target string `json:"target"`
	File   string `json:"file"`
	P95Ms  int    `json:"p95_ms"`
	Spans  int    `json:"spans"`
}

type wbBenchInput struct {
	Target string `json:"target"`
}

type wbBenchOutput struct {
	Target      string `json:"target"`
	NsPerOp     int    `json:"ns_per_op"`
	AllocsPerOp int    `json:"allocs_per_op"`
}

type wbPatchInput struct {
	Filename string `json:"filename"`
	Summary  string `json:"summary"`
	Snippet  string `json:"snippet"`
}

type wbPatchOutput struct {
	Filename string `json:"filename"`
	Applied  bool   `json:"applied"`
}

type wbToolTraceRecord struct {
	ID         string          `json:"id"`
	Tool       string          `json:"tool"`
	State      string          `json:"state"`
	DurationMs int64           `json:"duration_ms"`
	Args       json.RawMessage `json:"args,omitempty"`
	Output     json.RawMessage `json:"output,omitempty"`
}

type wbTraceEnvelope struct {
	Thread string              `json:"thread"`
	Model  string              `json:"model"`
	Usage  ai.Usage            `json:"usage"`
	Steps  []wbToolTraceRecord `json:"steps"`
}

type wbThreadArtifact struct {
	Filename  string
	Snippet   string
	Candidate string
}

func buildWorkbenchSSEChunks(req ai.Request, art wbThreadArtifact, delay time.Duration) []gallerySSEChunk {
	var chunks []gallerySSEChunk
	push := func(seq int, ev ai.Event, d time.Duration) {
		chunks = append(chunks, gallerySSEChunk{
			raw:   encodeGallerySSEEvent(fmt.Sprintf("wb-%d-%d", req.Step, seq), ev),
			delay: d,
		})
	}

	var lastMsg ai.Message
	if len(req.Messages) > 0 {
		lastMsg = req.Messages[len(req.Messages)-1]
	}
	fname := art.Filename
	if fname == "" {
		fname = "workspace.go"
	}
	modelName := req.Model
	if modelName == "" {
		modelName = "Hydrogen 4"
	}

	if req.Step >= 2 {
		push(1, ai.RunStart(req.RunID, ""), 0)
		var reply string
		for _, p := range lastMsg.Parts {
			if p.Kind != ai.PartToolResult {
				continue
			}
			switch p.ToolName {
			case "apply_workspace_patch":
				if p.Outcome == ai.OutcomeDenied {
					reply = fmt.Sprintf("[%s] Discarded candidate patch for %s; workspace baseline unchanged.", modelName, fname)
				} else {
					reply = fmt.Sprintf("[%s] Applied approved patch to %s and verified clean diagnostics.", modelName, fname)
				}
			case "run_benchmark":
				reply = fmt.Sprintf("[%s] Benchmark on %s settled at 412 ns/op with 0 allocs/op.", modelName, fname)
			default:
				reply = fmt.Sprintf("[%s] Verified trace spans on %s: p95 stabilized at 34 ms across 18 spans.", modelName, fname)
			}
		}
		if reply == "" {
			reply = fmt.Sprintf("[%s] Completed tool verification on %s.", modelName, fname)
		}
		push(2, ai.TextDelta(reply), delay)
		push(3, ai.RunFinish(ai.FinishStop, ai.Usage{InputTokens: 1800, OutputTokens: 1400, CachedTokens: 1200, TotalTokens: 3200}), 0)
		chunks = append(chunks, gallerySSEChunk{raw: []byte("data: [DONE]\n\n")})
		return chunks
	}

	prompt := strings.TrimSpace(lastMsg.Text())
	lower := strings.ToLower(prompt)
	push(1, ai.RunStart(req.RunID, ""), 0)

	switch {
	case strings.Contains(lower, "patch"):
		cand := art.Candidate
		if cand == "" {
			cand = art.Snippet + "\n// Guarded against context cancellation."
		}
		argsRaw, _ := json.Marshal(wbPatchInput{
			Filename: fname,
			Summary:  "Applied bounded guard to " + fname,
			Snippet:  cand,
		})
		push(2, ai.ReasoningDelta("Synthesizing minimal patch for "+fname+" and gating on operator approval."), 0)
		push(3, ai.ReasoningDone("sig-wb-patch", false), 0)
		push(4, ai.TextDelta(fmt.Sprintf("[%s] Staged candidate patch for %s — approve to commit.", modelName, fname)), delay)
		callID := "wb-patch-" + req.RunID
		push(5, ai.ToolCallStart(callID, "apply_workspace_patch"), delay)
		push(6, ai.ToolCallDone(callID, argsRaw), 0)
		push(7, ai.RunFinish(ai.FinishToolCalls, ai.Usage{InputTokens: 2100, OutputTokens: 1600, ReasoningTokens: 500, CachedTokens: 1500, TotalTokens: 3700}), 0)

	case strings.Contains(lower, "benchmark"):
		argsRaw, _ := json.Marshal(wbBenchInput{Target: fname})
		push(2, ai.TextDelta(fmt.Sprintf("[%s] Running allocation benchmark against %s...", modelName, fname)), delay)
		callID := "wb-bench-" + req.RunID
		push(3, ai.ToolCallStart(callID, "run_benchmark"), 0)
		push(4, ai.ToolCallDone(callID, argsRaw), 0)
		push(5, ai.RunFinish(ai.FinishToolCalls, ai.Usage{InputTokens: 1600, OutputTokens: 1100, CachedTokens: 1100, TotalTokens: 2700}), 0)

	default:
		argsRaw, _ := json.Marshal(wbTraceInput{Target: prompt, File: fname})
		push(2, ai.ReasoningDelta("Correlating span latency with "+fname+" execution path."), 0)
		push(3, ai.ReasoningDone("sig-wb-trace", false), 0)
		push(4, ai.TextDelta(fmt.Sprintf("[%s] Inspecting trace telemetry for %q on %s...", modelName, prompt, fname)), delay)
		callID := "wb-trace-" + req.RunID
		push(5, ai.ToolCallStart(callID, "inspect_trace"), 0)
		push(6, ai.ToolCallDone(callID, argsRaw), 0)
		push(7, ai.RunFinish(ai.FinishToolCalls, ai.Usage{InputTokens: 1900, OutputTokens: 1300, ReasoningTokens: 400, CachedTokens: 1400, TotalTokens: 3200}), 0)
	}

	chunks = append(chunks, gallerySSEChunk{raw: []byte("data: [DONE]\n\n")})
	return chunks
}

type aiThread struct {
	ID         string
	Title      string
	Time       string
	ContextMD  string
	BeforeCode string
	Snippet    string
	Candidate  string
	Filename   string
	Session    *ai.Session
}

func seedToolCallParts(callID, toolName string, dur time.Duration, argsJSON, outJSON string) []ai.Part {
	return []ai.Part{
		{
			Kind:      ai.PartToolCall,
			ID:        callID,
			ToolName:  toolName,
			Args:      json.RawMessage(argsJSON),
			Output:    json.RawMessage(outJSON),
			ToolState: ai.ToolSucceeded,
			Outcome:   ai.OutcomeOK,
			Duration:  dur,
		},
		{
			Kind:      ai.PartToolResult,
			ID:        callID,
			ToolName:  toolName,
			Output:    json.RawMessage(outJSON),
			ToolState: ai.ToolSucceeded,
			Outcome:   ai.OutcomeOK,
			Duration:  dur,
		},
	}
}

func collectWorkbenchToolTraces(chat *ai.ChatView) []wbToolTraceRecord {
	msgs := chat.Committed()
	var out []wbToolTraceRecord
	for i := range msgs {
		for j := range msgs[i].Parts {
			p := msgs[i].Parts[j]
			if p.Kind != ai.PartToolCall {
				continue
			}
			state := "ok"
			switch {
			case p.Outcome == ai.OutcomeDenied:
				state = "denied"
			case p.ToolState == ai.ToolFailed:
				state = "error"
			case p.ToolState == ai.ToolAwaitingApproval:
				state = "awaiting_approval"
			}
			out = append(out, wbToolTraceRecord{
				ID:         p.ID,
				Tool:       p.ToolName,
				State:      state,
				DurationMs: max(1, p.Duration.Milliseconds()),
				Args:       p.Args,
				Output:     p.Output,
			})
		}
	}
	for _, slot := range chat.ActiveSlots().Get() {
		if slot.Kind != ai.PartToolCall {
			continue
		}
		tv := chat.SlotTool(slot.Index).Get()
		state := "running"
		switch {
		case tv.State == ai.ToolAwaitingApproval:
			state = "awaiting_approval"
		case tv.Outcome == ai.OutcomeDenied:
			state = "denied"
		case tv.State == ai.ToolFailed:
			state = "error"
		case tv.State == ai.ToolSucceeded:
			state = "ok"
		}
		var rawArgs json.RawMessage
		if trimmed := strings.TrimSpace(tv.RawArgs); json.Valid([]byte(trimmed)) {
			rawArgs = json.RawMessage(trimmed)
		}
		out = append(out, wbToolTraceRecord{
			ID:         tv.CallID,
			Tool:       tv.ToolName,
			State:      state,
			DurationMs: max(0, tv.Duration.Milliseconds()),
			Args:       rawArgs,
			Output:     tv.Output,
		})
	}
	return out
}

func renderAIWorkbenchScreen(reset int) {
	tokens := kit.CurrentTokens()
	win := ui.Current()
	prefsStore := viewPrefsStore()
	streamMode := captureGalleryStreamMode()

	collapsed := ui.NewSignal(false)
	model := ui.NewSignal("Hydrogen 4")
	inspectorTab := ui.NewSignal(0)  // 0=Tool trace, 1=Token budget
	traceViewMode := ui.NewSignal(0) // 0=Steps, 1=Raw JSON
	sessionQuery := ui.NewSignal("")
	showDiff := ui.NewSignal(false)
	renameOpen := ui.NewSignal(false)
	renameDraft := ui.NewSignal("")
	activeThreadID := ui.NewSignal("th-1")
	threadSeq := 4

	var threads *ui.Signal[[]aiThread]

	peekThreadByID := func(threadID string) (aiThread, bool) {
		if threads == nil {
			return aiThread{}, false
		}
		for _, th := range threads.Peek() {
			if th.ID == threadID {
				return th, true
			}
		}
		return aiThread{}, false
	}

	makeWorkbenchTools := func() []ai.Tool {
		traceTool := ai.DefineTool(ai.ToolSpec[wbTraceInput, wbTraceOutput]{
			Name:        "inspect_trace",
			Description: "Inspect tail latency spans and lock wait distribution.",
			Approval:    ai.AutoApprove,
			Execute: func(_ context.Context, in wbTraceInput) (wbTraceOutput, error) {
				return wbTraceOutput{
					Target: in.Target,
					File:   in.File,
					P95Ms:  34,
					Spans:  18,
				}, nil
			},
		})
		benchTool := ai.DefineTool(ai.ToolSpec[wbBenchInput, wbBenchOutput]{
			Name:        "run_benchmark",
			Description: "Run deterministic micro-benchmark and report allocations.",
			Approval:    ai.AutoApprove,
			Execute: func(_ context.Context, in wbBenchInput) (wbBenchOutput, error) {
				return wbBenchOutput{
					Target:      in.Target,
					NsPerOp:     412,
					AllocsPerOp: 0,
				}, nil
			},
		})
		patchTool := ai.DefineTool(ai.ToolSpec[wbPatchInput, wbPatchOutput]{
			Name:        "apply_workspace_patch",
			Description: "Apply staged source patch to the active thread's file artifact.",
			Approval:    ai.RequireApproval,
			Execute: func(_ context.Context, in wbPatchInput) (wbPatchOutput, error) {
				return wbPatchOutput{
					Filename: in.Filename,
					Applied:  true,
				}, nil
			},
		})
		return []ai.Tool{traceTool, benchTool, patchTool}
	}

	wbTools := makeWorkbenchTools()
	stepDelay := streamMode.stepDelay

	newWorkbenchSession := func(id string, art wbThreadArtifact, msgs []ai.Message, usage ai.Usage) *ai.Session {
		snap := ai.Snapshot{
			Schema:   1,
			Revision: 1,
			ThreadID: id,
			Model:    model.Peek(),
			Messages: msgs,
			Usage:    usage,
		}
		transport := ai.TransportFunc(func(ctx context.Context, req ai.Request) iter.Seq2[ai.Event, error] {
			return streamGallerySSE(ctx, buildWorkbenchSSEChunks(req, art, stepDelay))
		})
		return ai.NewSession(transport, ai.SessionOptions{
			ThreadID:        id,
			Model:           model.Peek(),
			Tools:           wbTools,
			InitialSnapshot: &snap,
			Clock:           ai.ContextClock(win),
		})
	}

	var th1Parts []ai.Part
	th1Parts = append(th1Parts, ai.ReasoningPart("Correlating api-prod p95 jump with unpooled /health probe traffic."))
	th1Parts = append(th1Parts, seedToolCallParts("t1-c1", "trace_query", 42*time.Millisecond, `{"service":"api-prod"}`, `{"p95_ms":94,"probes_unpooled":true}`)...)
	th1Parts = append(th1Parts, seedToolCallParts("t1-c2", "read_file", 14*time.Millisecond, `{"path":"pool_guard.go"}`, `{"lines":18}`)...)
	th1Parts = append(th1Parts, ai.TextPart("Health-check probes bypassed edge pooling. Adding Cache-Control: no-store and a 50ms context timeout restores steady p95 at 34ms."))

	var th2Parts []ai.Part
	th2Parts = append(th2Parts, seedToolCallParts("t2-c1", "grep_search", 19*time.Millisecond, `{"pattern":"SQLITE_BUSY"}`, `{"matches":7}`)...)
	th2Parts = append(th2Parts, seedToolCallParts("t2-c2", "inspect_schema", 23*time.Millisecond, `{"tables":4}`, `{"journal_mode":"WAL"}`)...)
	th2Parts = append(th2Parts, ai.TextPart("Multiple pooled connections raced on WAL checkpointing. Pinning MaxOpenConns(1) for the write DB eliminates SQLITE_BUSY."))

	var th3Parts []ai.Part
	th3Parts = append(th3Parts, seedToolCallParts("t3-c1", "size_profile", 61*time.Millisecond, `{"target":"./cmd/gallery"}`, `{"saved_kb":380}`)...)
	th3Parts = append(th3Parts, ai.TextPart("Strip DWARF tables with -ldflags=\"-s -w\" and pre-compress with Brotli level 11 for a 62% transfer reduction."))

	var th4Parts []ai.Part
	th4Parts = append(th4Parts, seedToolCallParts("t4-c1", "ui_inspect", 12*time.Millisecond, `{"node":"SearchInput"}`, `{"double_ring":true}`)...)
	th4Parts = append(th4Parts, ai.TextPart("Disable the inner TextInputBase ring with ed.FocusRing(false) and paint focus on the outer pill shell."))

	th1Usage := ai.Usage{InputTokens: 28400, OutputTokens: 14200, CachedTokens: 23900, TotalTokens: 42600}
	th2Usage := ai.Usage{InputTokens: 19200, OutputTokens: 9200, CachedTokens: 15400, TotalTokens: 28400}
	th3Usage := ai.Usage{InputTokens: 12800, OutputTokens: 6400, CachedTokens: 10800, TotalTokens: 19200}
	th4Usage := ai.Usage{InputTokens: 10400, OutputTokens: 5400, CachedTokens: 8900, TotalTokens: 15800}

	th1Snippet := `func probePool(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 50*time.Millisecond)
	defer cancel()
	return db.PingContext(ctx)
}`
	th1Candidate := `func probePool(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 50*time.Millisecond)
	defer cancel()
	if err := ctx.Err(); err != nil {
		return err
	}
	return db.PingContext(ctx)
}`
	th2Snippet := `db.SetMaxOpenConns(1)
_, err := db.Exec("PRAGMA journal_mode=WAL; PRAGMA busy_timeout=5000;")`
	th2Candidate := `db.SetMaxOpenConns(1)
db.SetMaxIdleConns(1)
_, err := db.Exec("PRAGMA journal_mode=WAL; PRAGMA busy_timeout=5000; PRAGMA synchronous=NORMAL;")`
	th3Snippet := `GOOS=js GOARCH=wasm go build -ldflags="-s -w" -o dist/app.wasm ./cmd/gallery`
	th3Candidate := `GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o dist/app.wasm ./cmd/gallery
brotli -f -q 11 dist/app.wasm`
	th4Snippet := `ed.FocusRing(false)
shell.Style(s.FocusWithin(s.BorderColor(t.Foreground)))`
	th4Candidate := `ed.FocusRing(false)
shell.Style(s.FocusWithin(s.BorderColor(t.Foreground), s.BorderWidth(1)))`

	threads = ui.NewSignalFunc([]aiThread{
		{
			ID: "th-1", Title: "Checkout latency trace", Time: "2m",
			Filename:  "pool_guard.go",
			ContextMD: "**Root cause:** Health probes bypassed the shared connection pool after `Cache-Control` was omitted.",
			BeforeCode: `func probePool(ctx context.Context) error {
	return db.PingContext(ctx)
}`,
			Snippet:   th1Snippet,
			Candidate: th1Candidate,
			Session: newWorkbenchSession("th-1", wbThreadArtifact{Filename: "pool_guard.go", Snippet: th1Snippet, Candidate: th1Candidate}, []ai.Message{
				{ID: "m-1", Rev: 1, Role: ai.RoleUser, Parts: []ai.Part{ai.TextPart("Why did p95 latency jump to 94ms on api-prod?")}},
				{ID: "m-2", Rev: 1, Role: ai.RoleAssistant, Model: "Hydrogen 4", Parts: th1Parts, Usage: th1Usage},
			}, th1Usage),
		},
		{
			ID: "th-2", Title: "SQLite WAL lock audit", Time: "1h",
			Filename:   "store.go",
			ContextMD:  "**Recommendation:** Set `PRAGMA busy_timeout = 5000` and serialize writer goroutines through one channel.",
			BeforeCode: `_, err := db.Exec("PRAGMA journal_mode=DELETE;")`,
			Snippet:    th2Snippet,
			Candidate:  th2Candidate,
			Session: newWorkbenchSession("th-2", wbThreadArtifact{Filename: "store.go", Snippet: th2Snippet, Candidate: th2Candidate}, []ai.Message{
				{ID: "m-3", Rev: 1, Role: ai.RoleUser, Parts: []ai.Part{ai.TextPart("Audit SQLITE_BUSY spikes during concurrent telemetry ingestion.")}},
				{ID: "m-4", Rev: 1, Role: ai.RoleAssistant, Model: "Hydrogen 4", Parts: th2Parts, Usage: th2Usage},
			}, th2Usage),
		},
		{
			ID: "th-3", Title: "Wasm bundle size pass", Time: "3h",
			Filename:   "build.sh",
			ContextMD:  "**Result:** Switching icons to lazy tree-shaken imports trims 380 KB gzipped from the Wasm binary.",
			BeforeCode: `GOOS=js GOARCH=wasm go build -o dist/app.wasm ./cmd/gallery`,
			Snippet:    th3Snippet,
			Candidate:  th3Candidate,
			Session: newWorkbenchSession("th-3", wbThreadArtifact{Filename: "build.sh", Snippet: th3Snippet, Candidate: th3Candidate}, []ai.Message{
				{ID: "m-5", Rev: 1, Role: ai.RoleUser, Parts: []ai.Part{ai.TextPart("How can we trim the gallery Wasm output size?")}},
				{ID: "m-6", Rev: 1, Role: ai.RoleAssistant, Model: "Hydrogen 4", Parts: th3Parts, Usage: th3Usage},
			}, th3Usage),
		},
		{
			ID: "th-4", Title: "Sidebar focus ring fix", Time: "1d",
			Filename:   "sidebar.go",
			ContextMD:  "**Fix:** Keep `FocusWithin` border on container while suppressing duplicate inner text ring.",
			BeforeCode: `shell.Style(s.FocusWithin(s.BorderColor(t.Foreground)))`,
			Snippet:    th4Snippet,
			Candidate:  th4Candidate,
			Session: newWorkbenchSession("th-4", wbThreadArtifact{Filename: "sidebar.go", Snippet: th4Snippet, Candidate: th4Candidate}, []ai.Message{
				{ID: "m-7", Rev: 1, Role: ai.RoleUser, Parts: []ai.Part{ai.TextPart("Sidebar search input draws a double focus outline on Tab.")}},
				{ID: "m-8", Rev: 1, Role: ai.RoleAssistant, Model: "Hydrogen 4", Parts: th4Parts, Usage: th4Usage},
			}, th4Usage),
		},
	}, nil)

	ui.OnCleanup(func() {
		for _, th := range threads.Peek() {
			if th.Session != nil {
				th.Session.Close()
			}
		}
	})

	ui.Watch(model.Get, func(m, _ string) {
		for _, th := range threads.Peek() {
			if th.Session != nil {
				th.Session.SetModel(m)
			}
		}
	})

	filteredThreads := ui.NewMemoFunc(func() []aiThread {
		q := strings.ToLower(strings.TrimSpace(sessionQuery.Get()))
		all := threads.Get()
		if q == "" {
			return all
		}
		var out []aiThread
		for _, th := range all {
			if strings.Contains(strings.ToLower(th.Title+" "+th.Filename), q) {
				out = append(out, th)
			}
		}
		return out
	}, nil)

	peekThread := func() aiThread {
		id := activeThreadID.Peek()
		list := threads.Peek()
		for _, th := range list {
			if th.ID == id {
				return th
			}
		}
		if len(list) > 0 {
			return list[0]
		}
		return aiThread{}
	}

	markThreadNow := func(targetID string) {
		cur := slices.Clone(threads.Peek())
		for i := range cur {
			if cur[i].ID == targetID {
				cur[i].Time = "Now"
				threads.Set(cur)
				return
			}
		}
	}

	createNewThread := func() {
		threadSeq++
		id := fmt.Sprintf("th-%d", threadSeq)
		initUsage := ai.Usage{InputTokens: 1600, OutputTokens: 800, CachedTokens: 1200, TotalTokens: 2400}
		var initParts []ai.Part
		initParts = append(initParts, seedToolCallParts(id+"-init", "session_init", 6*time.Millisecond, `{"workspace":"mygoui"}`, `{"ready":true}`)...)
		initParts = append(initParts, ai.TextPart("New workbench session ready. Share a file path, error log, or design question."))

		newSnippet := "// Ready for code context or patch generation."
		newCandidate := "// Ready for code context or patch generation.\nfunc checkWorkspace() error { return nil }"
		newTh := aiThread{
			ID:         id,
			Title:      fmt.Sprintf("New session #%d", threadSeq-4),
			Time:       "Now",
			Filename:   "notes.go",
			ContextMD:  "**Fresh session:** Ask a question or run a workspace diagnostic below.",
			BeforeCode: "// Initial workspace buffer.",
			Snippet:    newSnippet,
			Candidate:  newCandidate,
			Session: newWorkbenchSession(id, wbThreadArtifact{Filename: "notes.go", Snippet: newSnippet, Candidate: newCandidate}, []ai.Message{
				{ID: id + "-m1", Rev: 1, Role: ai.RoleAssistant, Model: model.Peek(), Parts: initParts, Usage: initUsage},
			}, initUsage),
		}
		cur := slices.Clone(threads.Peek())
		cur = append([]aiThread{newTh}, cur...)
		threads.Set(cur)
		activeThreadID.Set(id)
		win.AddToast(ui.Toast{Title: "Started " + newTh.Title})
	}

	deleteActiveThread := func() {
		id := activeThreadID.Peek()
		var removed *ai.Session
		cur := slices.DeleteFunc(slices.Clone(threads.Peek()), func(t aiThread) bool {
			if t.ID == id {
				removed = t.Session
				return true
			}
			return false
		})
		if removed != nil {
			removed.Close()
		}
		threads.Set(cur)
		if len(cur) > 0 {
			activeThreadID.Set(cur[0].ID)
		} else {
			activeThreadID.Set("")
		}
		win.AddToast(ui.Toast{Title: "Deleted session"})
	}

	persistKeyForThread := func(threadID string) string {
		if reset > 0 {
			return fmt.Sprintf("gallery.workbench.r%d.thread.%s", reset, threadID)
		}
		return "gallery.workbench.thread." + threadID
	}

	screenAppScaffold(screenScaffoldConfig{
		Height:            680,
		FullWidthTitleBar: true,
		SidebarWidth:      ui.NewSignal[float32](216),
		SidebarLimits:     ui.SplitLimits{FirstMin: 170, FirstMax: 260, SecondMin: 260},
		SidebarCollapsed:  collapsed,
		ScrollContent:     true,
		ScrollLabel:       "AI workbench body",
		TitleBar: kit.TitleBarOptions{
			Style:     []s.Attr{s.When(phone, s.Wrap(true), s.Padding(8), s.Gap(6))},
			Embedded:  true,
			MinHeight: 46,
			Leading: func() {
				kit.SidebarToggle(collapsed, "Toggle AI workbench sidebar", kit.Override{})
				ui.Text("AI Workbench").BaseStyle(s.FontSize(13.5), s.FontWeight(kit.TypeScale.HeadingWeight), s.SingleLine(true)).
					Style(s.TextColor(func() s.Color { return tokens().Foreground }))
			},
			Trailing: func() {
				kit.Select(model, []string{"Hydrogen 4", "Neon 4", "Flash Lite"}, kit.SelectOptions{
					Label:   "Workbench model",
					Trigger: kit.Override{Style: []s.Attr{s.MinWidth(124), s.MinHeight(30), s.Height(30)}},
				})
				kit.Button("New thread", kit.ButtonOptions{
					Variant: kit.Secondary,
					Size:    kit.Small,
					Override: kit.Override{
						Leading: func() { ui.Icon(lucide.Plus()).BaseStyle(s.Size(13)).AccessHidden(true) },
						Style:   []s.Attr{s.MinHeight(30), s.Height(30), s.Radius(9)},
					},
				}).OnClick(createNewThread)
			},
		},
		Sidebar: func() {
			screenEmbeddedSidebar(activeThreadID, "AI sessions", func(*kit.SidebarItems) {
				ui.Box().BaseStyle(s.Width(s.Fill), s.Padding(8, 10, 4, 10)).Children(func() {
					kit.SearchInput(sessionQuery, kit.InputOptions{
						Label:       "Search sessions",
						Placeholder: "Search sessions...",
						Style:       []s.Attr{s.Width(s.Fill), s.MinHeight(30), s.Height(30)},
					})
				})
			}, func(*kit.SidebarItems) {
				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Padding(10, 12)).Children(func() {
					ui.Text(func() string { return fmt.Sprintf("%d sessions", len(threads.Get())) }).
						BaseStyle(s.FontSize(11), s.FontFeatures("tnum")).
						Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
					kit.BadgeWith("Local", kit.BadgeOptions{Tone: kit.BadgeSuccess, Size: kit.Small, Pill: true})
				})
			}, func(sidebar *kit.SidebarItems) {
				screenSidebarHeading("Sessions")
				ui.Show(func() bool { return len(filteredThreads.Get()) == 0 }, func() {
					ui.Text("No matching sessions").BaseStyle(s.FontSize(12), s.Padding(8, 10)).
						Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
				}, func() {
					filteredThreadIDs := ui.NewMemoFunc(func() []string {
						rows := filteredThreads.Get()
						out := make([]string, len(rows))
						for i, th := range rows {
							out[i] = th.ID + "\x00" + th.Title
						}
						return out
					}, slices.Equal[[]string])
					galleryIDList(filteredThreadIDs, func(rowKey string) {
						threadID, _, _ := strings.Cut(rowKey, "\x00")
						var t aiThread
						for _, th := range filteredThreads.Peek() {
							if th.ID == threadID {
								t = th
								break
							}
						}
						sidebar.Item(t.ID, t.Title, kit.SidebarItemOptions{
							Icon: lucide.MessageSquare(),
							Trailing: func() {
								ui.Text(func() string {
									for _, item := range threads.Get() {
										if item.ID == t.ID {
											return item.Time
										}
									}
									return t.Time
								}).BaseStyle(s.FontSize(10.5), s.NoShrink(true)).
									Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
							},
						})
					})
				})
			})
		},
		Content: func() {
			ui.Show(func() bool { return len(threads.Get()) == 0 }, func() {
				ui.Box().BaseStyle(s.Width(s.Fill), s.Padding(32)).Children(func() {
					kit.EmptyState("No active sessions", kit.NoticeOptions{
						Description: "Start a new AI workbench thread to inspect traces and code artifacts.",
						Override: kit.Override{Trailing: func() {
							kit.Button("New thread", kit.ButtonOptions{Variant: kit.Primary}).OnClick(createNewThread)
						}},
					})
				})
			}, func() {
				galleryKeyedView(activeThreadID.Get, func(tid string) {
					th, ok := peekThreadByID(tid)
					if !ok || th.Session == nil {
						list := threads.Peek()
						if len(list) == 0 || list[0].Session == nil {
							return
						}
						th = list[0]
						tid = th.ID
					}

					snapSig := db.Equal(ai.Snapshot.Equal).Persist(
						prefsStore,
						persistKeyForThread(tid),
						th.Session.Snapshot(),
					)
					chat := ai.UseSession(th.Session, ai.WithStateSignal(snapSig))

					liveThread := func() aiThread {
						for _, item := range threads.Get() {
							if item.ID == tid {
								return item
							}
						}
						return th
					}

					pendingPatch := func() (ai.ApprovalRequest, wbPatchInput, bool) {
						for _, req := range chat.PendingApprovals().Get() {
							if req.ToolName == "apply_workspace_patch" {
								var in wbPatchInput
								_ = json.Unmarshal(req.Args, &in)
								return req, in, true
							}
						}
						return ai.ApprovalRequest{}, wbPatchInput{}, false
					}

					peekPendingPatch := func() (ai.ApprovalRequest, bool) {
						for _, req := range chat.PendingApprovals().Peek() {
							if req.ToolName == "apply_workspace_patch" {
								return req, true
							}
						}
						return ai.ApprovalRequest{}, false
					}

					peekEffectiveCode := func() string {
						for _, req := range chat.PendingApprovals().Peek() {
							if req.ToolName == "apply_workspace_patch" {
								var in wbPatchInput
								if json.Unmarshal(req.Args, &in) == nil && in.Snippet != "" {
									return in.Snippet
								}
							}
						}
						msgs := th.Session.Committed()
						for i := len(msgs) - 1; i >= 0; i-- {
							for j := len(msgs[i].Parts) - 1; j >= 0; j-- {
								p := msgs[i].Parts[j]
								if p.Kind == ai.PartToolCall && p.ToolName == "apply_workspace_patch" && p.Outcome == ai.OutcomeOK {
									var in wbPatchInput
									if json.Unmarshal(p.Args, &in) == nil && in.Snippet != "" {
										return in.Snippet
									}
									return th.Candidate
								}
							}
						}
						return th.Snippet
					}

					committedPatchSnippet := func() (string, bool) {
						msgs := chat.Committed()
						for i := len(msgs) - 1; i >= 0; i-- {
							for j := len(msgs[i].Parts) - 1; j >= 0; j-- {
								p := msgs[i].Parts[j]
								if p.Kind == ai.PartToolCall && p.ToolName == "apply_workspace_patch" && p.Outcome == ai.OutcomeOK {
									var in wbPatchInput
									if json.Unmarshal(p.Args, &in) == nil && in.Snippet != "" {
										return in.Snippet, true
									}
									return th.Candidate, true
								}
							}
						}
						return "", false
					}

					isPatchApplied := func() bool {
						_, ok := committedPatchSnippet()
						return ok
					}

					effectiveCode := func() string {
						if _, in, ok := pendingPatch(); ok && in.Snippet != "" {
							return in.Snippet
						}
						if patched, ok := committedPatchSnippet(); ok && patched != "" {
							return patched
						}
						return th.Snippet
					}

					sendPrompt := func(prompt string) {
						trimmed := strings.TrimSpace(prompt)
						if trimmed == "" {
							return
						}
						if chat.PeekStatus().CanStop() {
							chat.Stop()
						}
						th.Session.SetModel(model.Peek())
						markThreadNow(tid)
						if err := chat.Send(trimmed); err == nil {
							streamMode.settle(th.Session)
						}
					}

					stageOrApplyPatch := func() {
						if req, hasPending := peekPendingPatch(); hasPending {
							if err := chat.ApproveTool(req.CallID); err == nil {
								streamMode.settle(th.Session)
								win.AddToast(ui.Toast{Title: "Applied patch to " + th.Filename, Type: "success"})
							}
							return
						}
						sendPrompt("Stage patch for " + th.Filename)
					}

					rejectPendingPatch := func() {
						if req, hasPending := peekPendingPatch(); hasPending {
							if err := chat.DenyTool(req.CallID, "Rejected by operator"); err == nil {
								streamMode.settle(th.Session)
								win.AddToast(ui.Toast{Title: "Discarded patch for " + th.Filename})
							}
						}
					}

					traceStepsMemo := ui.NewMemoFunc(func() []wbToolTraceRecord {
						return collectWorkbenchToolTraces(chat)
					}, nil)

					screenSplitLayout(func() {
						// Center conversation + code artifact
						ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Wrap(true), s.Width(s.Fill), s.Gap(8)).Children(func() {
							ui.Text(func() string { return liveThread().Title }).
								BaseStyle(s.FontSize(15), s.FontWeight(kit.TypeScale.HeadingWeight)).
								Style(s.TextColor(func() s.Color { return tokens().Foreground }))
							ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Gap(6), s.Wrap(true), s.Align(s.Center)).Children(func() {
								for _, prompt := range []string{"Run benchmark", "Explain trace"} {
									p := prompt
									kit.Button(p, kit.ButtonOptions{
										Variant: kit.Secondary,
										Size:    kit.Small,
										Override: kit.Override{
											Leading: func() { ui.Icon(lucide.Sparkles()).BaseStyle(s.Size(12)).AccessHidden(true) },
											Style:   []s.Attr{s.MinHeight(26), s.Height(26), s.Radius(999), s.Padding(0, 10)},
										},
									}).OnClick(func() { sendPrompt(p) })
								}
								kit.Button("Rename", kit.ButtonOptions{Variant: kit.Ghost, Size: kit.Small}).OnClick(func() {
									renameDraft.Set(peekThread().Title)
									renameOpen.Set(true)
								})
								kit.Button("Delete", kit.ButtonOptions{Variant: kit.Ghost, Size: kit.Small}).OnClick(deleteActiveThread)
							})
						})

						kit.AIChatThread(chat, kit.AIChatOptions{
							Label:           "Workbench conversation",
							AssistantAuthor: model.Peek(),
							Placeholder:     "Ask about traces, diffs, or benchmarks...",
							Height:          292,
							OnSend:          sendPrompt,
							OnApprove: func(_ ai.ApprovalRequest) {
								streamMode.settle(th.Session)
								win.AddToast(ui.Toast{Title: "Applied patch to " + th.Filename, Type: "success"})
							},
							OnDeny: func(_ ai.ApprovalRequest) {
								streamMode.settle(th.Session)
								win.AddToast(ui.Toast{Title: "Discarded patch for " + th.Filename})
							},
						})

						kit.SurfaceMuted(func() {
							ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill), s.Wrap(true), s.Gap(8)).Children(func() {
								kit.MarkdownView(func() string { return liveThread().ContextMD }, kit.MarkdownOptions{})
								ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Gap(6), s.NoShrink(true), s.Align(s.Center)).Children(func() {
									galleryTogglePill(showDiff, "Diff", lucide.GitCompareArrows, s.Height(26), s.MinHeight(26))
									ui.Show(func() bool {
										_, _, hasPending := pendingPatch()
										return hasPending
									}, func() {
										kit.Button("Reject", kit.ButtonOptions{Variant: kit.Ghost, Size: kit.Small}).
											OnClick(rejectPendingPatch)
									})
									kit.Button(func() string {
										if _, _, hasPending := pendingPatch(); hasPending {
											return "Apply patch"
										}
										if isPatchApplied() {
											return "Applied"
										}
										return "Stage patch"
									}, kit.ButtonOptions{Variant: kit.Primary, Size: kit.Small}).
										Disabled(func() bool {
											_, _, hasPending := pendingPatch()
											if hasPending {
												return false
											}
											return isPatchApplied() || chat.Status().Busy()
										}).
										OnClick(stageOrApplyPatch)
								})
							})
							galleryKeyedView(func() string {
								_, _, hasPending := pendingPatch()
								return fmt.Sprintf("%s:%v:%s", tid, showDiff.Get() || hasPending, effectiveCode())
							}, func(_ string) {
								_, hasPending := peekPendingPatch()
								code := peekEffectiveCode()
								if showDiff.Peek() || hasPending {
									before := th.BeforeCode
									if hasPending {
										before = th.Snippet
									}
									kit.DiffViewer(before, code, kit.DiffViewerOptions{
										Filename:  th.Filename,
										Language:  "go",
										MaxHeight: 200,
									})
									return
								}
								kit.CodeBlock(code, kit.CodeBlockOptions{
									Filename:    th.Filename,
									LineNumbers: true,
									Wrap:        true,
									NotifyToast: true,
								})
							})
						}, s.Width(s.Fill), s.Padding(12), s.Gap(8), s.Radius(12))
					}, func() {
						// Right inspector: Tool trace (Steps / Raw JSON) | Token budget (UsageMeter)
						kit.Surface(func() {
							kit.TabsUnderline(inspectorTab, kit.Choices{
								Label: "Workbench inspector tabs",
								Style: []s.Attr{s.Width(s.Fill), s.Gap(14)},
								Items: []kit.Choice{
									{Label: "Tool trace", Override: kit.Override{Style: []s.Attr{s.MinHeight(32), s.Height(32), s.Padding(0, 2, 6, 2), s.FontSize(12.5)}}},
									{Label: "Token budget", Override: kit.Override{Style: []s.Attr{s.MinHeight(32), s.Height(32), s.Padding(0, 2, 6, 2), s.FontSize(12.5)}}},
								},
							})

							ui.Show(func() bool { return inspectorTab.Get() == 0 }, func() {
								blockSegmentedControl(traceViewMode, "Trace view mode", "Steps", "Raw JSON")
								ui.Show(func() bool { return traceViewMode.Get() == 0 }, func() {
									stepIDs := ui.NewMemoFunc(func() []string {
										steps := traceStepsMemo.Get()
										out := make([]string, len(steps))
										for i, st := range steps {
											out[i] = fmt.Sprintf("%s:%d:%s:%s", tid, i, st.ID, st.State)
										}
										return out
									}, slices.Equal[[]string])
									ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(8)).Children(func() {
										galleryIDList(stepIDs, func(key string) {
											steps := traceStepsMemo.Peek()
											var st wbToolTraceRecord
											found := false
											for i, cand := range steps {
												if fmt.Sprintf("%s:%d:%s:%s", tid, i, cand.ID, cand.State) == key {
													st = cand
													found = true
													break
												}
											}
											if !found {
												return
											}
											badgeTone := kit.BadgeSuccess
											badgeText := fmt.Sprintf("%dms", st.DurationMs)
											switch st.State {
											case "awaiting_approval":
												badgeTone = kit.BadgeWarning
												badgeText = "Needs approval"
											case "denied":
												badgeTone = kit.BadgeWarning
												badgeText = "Denied"
											case "error":
												badgeTone = kit.BadgeDanger
												badgeText = "Failed"
											}
											kit.SurfaceMuted(func() {
												ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill), s.Gap(6)).Children(func() {
													ui.Text(st.Tool).BaseStyle(s.Font("monospace"), s.FontSize(12), s.FontWeight(kit.TypeScale.LabelWeight)).
														Style(s.TextColor(func() s.Color { return tokens().Foreground }))
													kit.BadgeWith(badgeText, kit.BadgeOptions{Tone: badgeTone, Size: kit.Small, Pill: true})
												})
												if len(st.Args) > 0 {
													ui.Text(string(st.Args)).
														BaseStyle(s.Font("monospace"), s.FontSize(10.5), s.SingleLine(true), s.MinWidth(0)).
														Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
												}
											}, s.Width(s.Fill), s.Padding(8, 10), s.Gap(4), s.Radius(9))
										})
									})
								}, func() {
									galleryKeyedView(func() string {
										steps := traceStepsMemo.Get()
										u := chat.Usage()
										return fmt.Sprintf("%s:%d:%d:%s", tid, len(steps), u.TotalTokens, chat.ActiveModel())
									}, func(_ string) {
										env := wbTraceEnvelope{
											Thread: tid,
											Model:  chat.Session().Model(),
											Usage:  chat.Session().Usage(),
											Steps:  traceStepsMemo.Peek(),
										}
										rawTrace, _ := json.Marshal(env)
										kit.JSONViewer(rawTrace, kit.JSONViewerOptions{
											RootName:           "trace",
											DefaultExpandDepth: 2,
											MaxHeight:          320,
											Label:              "Tool call trace",
										})
									})
								})
							}, func() {
								ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(14)).Children(func() {
									kit.UsageMeter(func() float64 {
										return min(128, float64(chat.Usage().TotalTokens)/1000.0)
									}, kit.UsageMeterOptions{
										Label:    "Context window",
										Max:      128,
										Unit:     "K",
										WarnAt:   0.75,
										DangerAt: 0.92,
									})
									kit.UsageMeter(func() float64 {
										return min(32, float64(len(traceStepsMemo.Get())))
									}, kit.UsageMeterOptions{
										Label:    "Tool call budget",
										Max:      32,
										Unit:     "calls",
										WarnAt:   0.75,
										DangerAt: 0.90,
									})
									kit.PropertyList(func() {
										kit.KeyValue("Active model", chat.ActiveModel, kit.Override{})
										kit.Separator()
										kit.KeyValue("Input / Output", func() string {
											u := chat.Usage()
											return fmt.Sprintf("%d / %d", u.InputTokens, u.OutputTokens)
										}, kit.Override{})
										kit.Separator()
										kit.KeyValue("Cached tokens", func() string {
											return fmt.Sprintf("%d", chat.Usage().CachedTokens)
										}, kit.Override{})
										kit.Separator()
										kit.KeyValue("Trace steps", func() string {
											return fmt.Sprintf("%d", len(traceStepsMemo.Get()))
										}, kit.Override{})
									}, s.Padding(10, 12), s.Gap(8), s.Radius(10))
								})
							})
						}, s.Width(s.Fill), s.Padding(14), s.Gap(12), s.Radius(12))
					}, 380, 248)
				})
			})
		},
	})

	kit.Dialog(renameOpen, kit.ModalOptions{
		Title: "Rename session",
		Label: "Rename session dialog",
		Style: []s.Attr{s.Width(360)},
		Footer: func() {
			kit.Button("Cancel", kit.ButtonOptions{Variant: kit.Secondary}).OnClick(func() { renameOpen.Set(false) })
			kit.Button("Save title", kit.ButtonOptions{Variant: kit.Primary}).OnClick(func() {
				t := strings.TrimSpace(renameDraft.Peek())
				if t == "" {
					return
				}
				cur := slices.Clone(threads.Peek())
				for i := range cur {
					if cur[i].ID == activeThreadID.Peek() {
						cur[i].Title = t
						break
					}
				}
				threads.Set(cur)
				renameOpen.Set(false)
			})
		},
	}, func() {
		kit.TextInput(renameDraft, kit.InputOptions{Label: "Session title"})
	})
}

type settingsSnapshot struct {
	strs  [5]string
	bools [8]bool
	dens  int
	doms  []string
	keys  [3]ui.KeyShortcut
}

func (a settingsSnapshot) equals(b settingsSnapshot) bool {
	return a.strs == b.strs && a.bools == b.bools && a.dens == b.dens && a.keys == b.keys && slices.Equal(a.doms, b.doms)
}

func renderDesktopSettingsScreen() {
	tokens := kit.CurrentTokens()
	win := ui.Current()

	collapsed := ui.NewSignal(false)
	category := ui.NewSignal("General")
	query := ui.NewSignal("")
	cacheSizeMB := ui.NewSignal(142)
	cacheNote := ui.NewSignal("Clear local preview thumbnails (142 MB)")

	// Editable preferences signals
	workspaceName := ui.NewSignal("Acme Desktop")
	region := ui.NewSignal("us-east-1 (Virginia)")
	launchAtLogin := ui.NewSignal(true)
	autoUpdate := ui.NewSignal(true)
	domains := ui.NewSignalFunc([]string{"acme.dev", "halden.io"}, slices.Equal[[]string])

	density := ui.NewSignal(1) // 0=Compact, 1=Regular, 2=Relaxed
	fontScale := ui.NewSignal("100% (Default)")
	translucentSidebar := ui.NewSignal(true)
	reduceMotion := ui.NewSignal(false)

	cmdPaletteKey := ui.NewSignal(ui.KeyShortcut{Mods: ui.Cmd, Key: ui.KeyK})
	inspectorKey := ui.NewSignal(ui.KeyShortcut{Mods: ui.Cmd, Key: ui.KeyI})
	newWindowKey := ui.NewSignal(ui.KeyShortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyN})

	desktopBanners := ui.NewSignal(true)
	soundAlerts := ui.NewSignal(false)
	digestFreq := ui.NewSignal("Hourly")
	dndSchedule := ui.NewSignal(true)

	telemetry := ui.NewSignal(false)
	crashReports := ui.NewSignal(true)
	auditRetention := ui.NewSignal("30 days")

	strSigs := [5]*ui.Signal[string]{workspaceName, region, fontScale, digestFreq, auditRetention}
	boolSigs := [8]*ui.Signal[bool]{launchAtLogin, autoUpdate, translucentSidebar, reduceMotion, desktopBanners, soundAlerts, dndSchedule, telemetry}
	keySigs := [3]*ui.Signal[ui.KeyShortcut]{cmdPaletteKey, inspectorKey, newWindowKey}

	readSnapshot := func(peek bool) settingsSnapshot {
		var snap settingsSnapshot
		for i, sig := range strSigs {
			if peek {
				snap.strs[i] = sig.Peek()
			} else {
				snap.strs[i] = sig.Get()
			}
		}
		for i, sig := range boolSigs {
			if peek {
				snap.bools[i] = sig.Peek()
			} else {
				snap.bools[i] = sig.Get()
			}
		}
		// crashReports tracked explicitly alongside boolSigs
		if peek {
			snap.dens = density.Peek()
			snap.doms = slices.Clone(domains.Peek())
		} else {
			snap.dens = density.Get()
			snap.doms = slices.Clone(domains.Get())
		}
		for i, sig := range keySigs {
			if peek {
				snap.keys[i] = sig.Peek()
			} else {
				snap.keys[i] = sig.Get()
			}
		}
		if peek {
			if crashReports.Peek() {
				snap.dens += 10
			}
		} else {
			if crashReports.Get() {
				snap.dens += 10
			}
		}
		return snap
	}

	defaultsSnap := readSnapshot(true)
	saved := ui.NewSignalFunc(defaultsSnap, (settingsSnapshot).equals)

	isDirty := ui.NewMemo(func() bool {
		return !readSnapshot(false).equals(saved.Get())
	})

	applySnapshot := func(s settingsSnapshot) {
		for i, sig := range strSigs {
			sig.Set(s.strs[i])
		}
		for i, sig := range boolSigs {
			sig.Set(s.bools[i])
		}
		crashReports.Set(s.dens >= 10)
		density.Set(s.dens % 10)
		domains.Set(slices.Clone(s.doms))
		for i, sig := range keySigs {
			sig.Set(s.keys[i])
		}
	}

	savePrefs := func() {
		saved.Set(readSnapshot(true))
		win.AddToast(ui.Toast{Title: "Preferences saved", Type: "success"})
	}

	settingRow := func(title string, desc any, control func()) {
		ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Wrap(true), s.Width(s.Fill), s.Gap(12)).Children(func() {
			ui.Column().BaseStyle(s.Grow(1), s.Basis(220), s.MinWidth(180), s.Gap(2)).Children(func() {
				ui.Text(title).BaseStyle(s.FontSize(13), s.FontWeight(kit.TypeScale.LabelWeight)).
					Style(s.TextColor(func() s.Color { return tokens().Foreground }))
				switch d := desc.(type) {
				case string:
					if d != "" {
						ui.Text(d).BaseStyle(s.FontSize(11.5), s.LineHeight(1.4)).
							Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
					}
				case *ui.Signal[string]:
					ui.Text(d).BaseStyle(s.FontSize(11.5), s.LineHeight(1.4)).
						Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
				}
			})
			if control != nil {
				control()
			}
		})
	}

	settingsSectionKeys := []struct {
		Category string
		Keywords string
	}{
		{"General", "workspace name region launch login auto update domains"},
		{"Appearance", "density font scale translucent sidebar motion"},
		{"Shortcuts", "keyboard hotkey command palette inspector window"},
		{"Notifications", "banners alerts digest do not disturb"},
		{"Privacy", "telemetry crash reports audit retention cache"},
	}

	matchesFilter := func(cat string, keywords string) bool {
		q := strings.ToLower(strings.TrimSpace(query.Get()))
		if q == "" {
			return category.Get() == cat
		}
		haystack := strings.ToLower(cat + " " + keywords)
		for _, field := range strings.Fields(q) {
			if !strings.Contains(haystack, field) {
				return false
			}
		}
		return true
	}

	hasAnyMatch := ui.NewMemo(func() bool {
		for _, sec := range settingsSectionKeys {
			if matchesFilter(sec.Category, sec.Keywords) {
				return true
			}
		}
		return false
	})

	screenAppScaffold(screenScaffoldConfig{
		Height:            680,
		FullWidthTitleBar: true,
		SidebarWidth:      ui.NewSignal[float32](184),
		SidebarLimits:     ui.SplitLimits{FirstMin: 150, FirstMax: 220, SecondMin: 260},
		SidebarCollapsed:  collapsed,
		TitleBar: kit.TitleBarOptions{
			Style:     []s.Attr{s.When(phone, s.Wrap(true), s.Padding(8), s.Gap(6))},
			Embedded:  true,
			MinHeight: 46,
			Leading: func() {
				kit.SidebarToggle(collapsed, "Toggle preferences sidebar", kit.Override{})
				ui.Text("Preferences").BaseStyle(s.FontSize(13.5), s.FontWeight(kit.TypeScale.HeadingWeight), s.SingleLine(true)).
					Style(s.TextColor(func() s.Color { return tokens().Foreground }))
			},
			Trailing: func() {
				kit.SearchInput(query, kit.InputOptions{
					Label:       "Filter settings",
					Placeholder: "Search preferences...",
					Style:       []s.Attr{s.Width(190), s.MinHeight(30), s.Height(30)},
				})
				kit.Button("Defaults", kit.ButtonOptions{Variant: kit.Ghost, Size: kit.Small}).OnClick(func() {
					applySnapshot(defaultsSnap)
					win.AddToast(ui.Toast{Title: "Restored default preferences"})
				})
			},
		},
		Sidebar: func() {
			ui.Box().
				BaseStyle(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).
				Style(s.Dynamic(func() s.Attr {
					t := tokens()
					if translucentSidebar.Get() {
						return s.Background(t.SurfaceMuted.Alpha(0.72))
					}
					return s.Background(s.Transparent)
				})).
				Children(func() {
					screenEmbeddedSidebar(category, "Preferences categories", nil, nil, func(sidebar *kit.SidebarItems) {
						sidebar.Item("General", "General", kit.SidebarItemOptions{Icon: lucide.SlidersHorizontal()})
						sidebar.Item("Appearance", "Appearance", kit.SidebarItemOptions{Icon: lucide.Palette()})
						sidebar.Item("Shortcuts", "Shortcuts", kit.SidebarItemOptions{Icon: lucide.Keyboard()})
						sidebar.Item("Notifications", "Notifications", kit.SidebarItemOptions{Icon: lucide.Bell()})
						sidebar.Item("Privacy", "Privacy", kit.SidebarItemOptions{Icon: lucide.ShieldCheck()})
					})
				})
		},
		Content: func() {
			ui.Column().BaseStyle(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
				kit.ScrollArea(kit.ScrollAreaOptions{
					FadeEdges: true,
					FadeColor: s.Palette.Background,
					Label:     "Preferences form",
					Style:     []s.Attr{s.Width(s.Fill), s.Grow(1), s.MinHeight(0)},
				}, func() {
					ui.Column().
						BaseStyle(s.Width(s.Fill), s.MinWidth(0)).
						Style(s.Dynamic(func() s.Attr {
							switch density.Get() {
							case 0:
								return s.Of(s.Padding(12), s.Gap(10))
							case 2:
								return s.Of(s.Padding(22), s.Gap(20))
							default:
								return s.Of(s.Padding(18), s.Gap(16))
							}
						})).
						Children(func() {
							ui.Show(func() bool { return !hasAnyMatch.Get() }, func() {
								kit.EmptyState("No matching preferences", kit.NoticeOptions{
									Description: "Try a different keyword or clear the search filter.",
									Override: kit.Override{
										Trailing: func() {
											kit.Button("Clear filter", kit.ButtonOptions{Variant: kit.Secondary, Size: kit.Small}).OnClick(func() {
												query.Set("")
											})
										},
									},
								})
							})

							ui.Show(func() bool { return matchesFilter("General", settingsSectionKeys[0].Keywords) }, func() {
								kit.SettingsSection("General", kit.CardOptions{
									Description: "Workspace identity, default region, startup behavior, and allowed SSO domains.",
								}, func() {
									settingRow("Workspace name", "Shown in the window titlebar and shared links", func() {
										kit.TextInput(workspaceName, kit.InputOptions{
											Label: "Workspace name",
											Style: []s.Attr{s.Width(210)},
										})
									})
									kit.Separator()
									settingRow("Default region", "Preferred compute region for new workspaces", func() {
										kit.Select(region, []string{"us-east-1 (Virginia)", "eu-central-1 (Frankfurt)", "ap-northeast-1 (Tokyo)"}, kit.SelectOptions{
											Label:   "Default region",
											Trigger: kit.Override{Style: []s.Attr{s.Width(210)}},
										})
									})
									kit.Separator()
									settingRow("Launch at login", "Open Desktop Studio automatically when macOS starts", func() {
										kit.Switch(launchAtLogin, "Launch at login", kit.CheckOptions{})
									})
									kit.Separator()
									settingRow("Automatic updates", "Download signed updates in the background", func() {
										kit.Switch(autoUpdate, "Automatic updates", kit.CheckOptions{})
									})
									kit.Separator()
									ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(6)).Children(func() {
										ui.Text("Allowed workspace domains").BaseStyle(s.FontSize(13), s.FontWeight(kit.TypeScale.LabelWeight)).
											Style(s.TextColor(func() s.Color { return tokens().Foreground }))
										kit.TagInput(domains, []string{"acme.dev", "halden.io", "tidewater.app", "larkspur.dev"}, kit.InputOptions{
											Label:       "Allowed workspace domains",
											Placeholder: "Add domain...",
											Style:       []s.Attr{s.Width(s.Fill)},
										})
									})
								})
							})

							ui.Show(func() bool { return matchesFilter("Appearance", "density font scale translucent sidebar motion") }, func() {
								kit.SettingsSection("Appearance", kit.CardOptions{
									Description: "Control layout density, typography scale, and window surface effects.",
								}, func() {
									settingRow("Interface density", "Spacing rhythm across tables, sidebars, and cards", func() {
										blockSegmentedControl(density, "Interface density", "Compact", "Regular", "Relaxed")
									})
									kit.Separator()
									settingRow("Font scale", "Adjust UI copy legibility", func() {
										kit.Select(fontScale, []string{"90% (Compact)", "100% (Default)", "110% (Large)"}, kit.SelectOptions{
											Label:   "Font scale",
											Trigger: kit.Override{Style: []s.Attr{s.Width(190)}},
										})
									})
									kit.Separator()
									settingRow("Translucent sidebar", "Blend sidebar backdrop with native desktop vibrancy", func() {
										kit.Switch(translucentSidebar, "Translucent sidebar", kit.CheckOptions{})
									})
									kit.Separator()
									settingRow("Reduce motion", "Replace spring transitions with crisp fades", func() {
										kit.Switch(reduceMotion, "Reduce motion", kit.CheckOptions{})
									})
								})
							})

							ui.Show(func() bool { return matchesFilter("Shortcuts", "keyboard hotkey command palette inspector window") }, func() {
								kit.SettingsSection("Shortcuts", kit.CardOptions{
									Description: "Click any recorder to capture a custom native keyboard shortcut.",
								}, func() {
									settingRow("Open command palette", "Jump to any workspace, screen, or action", func() {
										kit.ShortcutRecorder(cmdPaletteKey, kit.ShortcutRecorderOptions{
											Label: "Command palette shortcut",
											Style: []s.Attr{s.Width(210)},
										})
									})
									kit.Separator()
									settingRow("Toggle inspector", "Show or hide the right-hand inspector drawer", func() {
										kit.ShortcutRecorder(inspectorKey, kit.ShortcutRecorderOptions{
											Label: "Inspector shortcut",
											Style: []s.Attr{s.Width(210)},
										})
									})
									kit.Separator()
									settingRow("New workspace window", "Open a fresh window in the current profile", func() {
										kit.ShortcutRecorder(newWindowKey, kit.ShortcutRecorderOptions{
											Label: "New workspace shortcut",
											Style: []s.Attr{s.Width(210)},
										})
									})
								})
							})

							ui.Show(func() bool { return matchesFilter("Notifications", "banners alerts digest do not disturb") }, func() {
								kit.SettingsSection("Notifications", kit.CardOptions{
									Description: "Choose when desktop alerts and activity digests appear.",
								}, func() {
									settingRow("Desktop banners", "Show system notifications for completed builds and mentions", func() {
										kit.Switch(desktopBanners, "Desktop banners", kit.CheckOptions{})
									})
									kit.Separator()
									settingRow("Play sound effects", "Subtle chime on deployment completion", func() {
										kit.Switch(soundAlerts, "Play sound effects", kit.CheckOptions{})
									})
									kit.Separator()
									settingRow("Activity digest", "Batch non-urgent notifications into summaries", func() {
										kit.Select(digestFreq, []string{"Instant", "Hourly", "Daily"}, kit.SelectOptions{
											Label:   "Activity digest",
											Trigger: kit.Override{Style: []s.Attr{s.Width(170)}},
										})
									})
									kit.Separator()
									settingRow("Quiet hours (22:00 – 08:00)", "Mute non-critical alerts overnight", func() {
										kit.Switch(dndSchedule, "Quiet hours", kit.CheckOptions{})
									})
								})
							})

							ui.Show(func() bool { return matchesFilter("Privacy", "telemetry crash reports audit retention cache") }, func() {
								kit.SettingsSection("Privacy", kit.CardOptions{
									Description: "Manage diagnostics, local audit history, and cached artifacts.",
								}, func() {
									settingRow("Usage telemetry", "Share anonymized performance metrics", func() {
										kit.Switch(telemetry, "Usage telemetry", kit.CheckOptions{})
									})
									kit.Separator()
									settingRow("Automatic crash reports", "Send sanitized stack traces on unexpected exits", func() {
										kit.Switch(crashReports, "Automatic crash reports", kit.CheckOptions{})
									})
									kit.Separator()
									settingRow("Local audit retention", "How long workspace action logs stay on disk", func() {
										kit.Select(auditRetention, []string{"7 days", "30 days", "90 days"}, kit.SelectOptions{
											Label:   "Local audit retention",
											Trigger: kit.Override{Style: []s.Attr{s.Width(170)}},
										})
									})
									kit.Separator()
									settingRow("Cached build previews", cacheNote, func() {
										kit.Button(func() string {
											if cacheSizeMB.Get() == 0 {
												return "Cleared"
											}
											return "Clear cache"
										}, kit.ButtonOptions{
											Variant: kit.Secondary,
											Size:    kit.Small,
										}).Disabled(func() bool { return cacheSizeMB.Get() == 0 }).OnClick(func() {
											cacheSizeMB.Set(0)
											cacheNote.Set("Local preview cache cleared (0 MB · just now)")
											win.AddToast(ui.Toast{Title: "Cleared 142 MB local cache", Type: "success"})
										})
									})
								})
							})
						})
				})

				galleryDirtyBar(galleryDirtyBarConfig{
					IsDirty:      isDirty.Get,
					CleanText:    "All preferences saved",
					DirtyText:    "Unsaved changes",
					DiscardLabel: "Reset",
					SaveLabel:    "Save changes",
					OnDiscard:    func() { applySnapshot(saved.Peek()) },
					OnSave:       savePrefs,
					BottomFooter: true,
				})
			})
		},
	})
}
