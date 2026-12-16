//go:build !js || !wasm

package gallery

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/Cyenoch/mygoui/internal/gallery/iconmatch"
	"github.com/egoist/mygo/ui"
)

type visualFixture struct {
	manifest []byte
	model    []byte
	cents    []byte
	shards   map[string][]byte
}

func makeVisualFixture(t *testing.T, shardKey string) visualFixture {
	t.Helper()
	var model []byte
	model = append(model, "MGIN\x01"...)
	shapes := [17][2]int{
		{24, 36}, {24, 9}, {32, 24},
		{32, 9}, {64, 32}, {64, 9}, {64, 64},
		{64, 9}, {128, 64}, {128, 9}, {128, 128},
		{128, 9}, {192, 128}, {192, 9}, {192, 192},
		{192, 9}, {64, 384},
	}
	oneBits := math.Float32bits(1)
	for _, shape := range shapes {
		n, d := shape[0], shape[1]
		model = binary.LittleEndian.AppendUint16(model, uint16(n))
		model = binary.LittleEndian.AppendUint16(model, uint16(d))
		model = append(model, make([]byte, n*d)...)
		for range n {
			model = binary.LittleEndian.AppendUint32(model, oneBits)
		}
		model = append(model, make([]byte, n*4)...)
	}
	cents := append([]byte("MGIC\x02"), make([]byte, 12*64)...)

	modelSum := fmt.Sprintf("%x", sha256.Sum256(model))
	centsSum := fmt.Sprintf("%x", sha256.Sum256(cents))
	modelFile := "sketch-model." + modelSum[:12] + ".bin"
	centsFile := "centroids." + centsSum[:12] + ".bin"

	shards := make(map[string][]byte, 12)
	type shardMeta struct {
		ID     int    `json:"id"`
		File   string `json:"file"`
		SHA256 string `json:"sha256"`
		Count  int    `json:"count"`
		Bytes  int    `json:"bytes"`
	}
	var shardList []shardMeta
	for i := range 12 {
		key := fmt.Sprintf("mdi:other-%02d", i)
		if i == 0 {
			key = shardKey
		}
		shard := append([]byte("MGIV\x02"), key...)
		shard = append(shard, 0)
		var vec [64]byte
		if i == 0 {
			vec[0] = 64
		}
		shard = append(shard, vec[:]...)
		sum := fmt.Sprintf("%x", sha256.Sum256(shard))
		file := fmt.Sprintf("shards/s%03d.%s.bin", i, sum[:12])
		shards[file] = shard
		shardList = append(shardList, shardMeta{
			ID: i, File: file, SHA256: sum, Count: 1, Bytes: len(shard),
		})
	}
	manifest, err := json.Marshal(map[string]any{
		"version": 2, "descriptorBytes": 64, "k": 12,
		"totalIcons": 12, "totalCollections": 1,
		"modelFile": modelFile, "modelSHA256": modelSum,
		"centroidsFile": centsFile, "centroidsSHA256": centsSum,
		"centroidsBytes": len(cents), "shards": shardList,
	})
	if err != nil {
		t.Fatal(err)
	}
	return visualFixture{
		manifest: manifest,
		model:    model,
		cents:    cents,
		shards:   shards,
	}
}

type visualStub struct {
	fix             visualFixture
	mu              sync.Mutex
	failManifest    bool
	failShardOne    bool
	shardReqs       int
	svgReqs         int
	svgIDs          []string
	shardBlocked    bool
	svgBlocked      bool
	shardStarted    chan struct{}
	svgStarted      chan struct{}
	releaseShards   chan struct{}
	releaseSVG      chan struct{}
	cancelledShards int
	cancelledSVGs   int
}

func newVisualStub(t *testing.T, shardKey string) *visualStub {
	t.Helper()
	isolateIcons(t)
	s := &visualStub{fix: makeVisualFixture(t, shardKey)}
	oldGet := remote.get
	t.Cleanup(func() { remote.get = oldGet })
	remote.get = s.handle
	return s
}

func (s *visualStub) initChannels() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.shardStarted = make(chan struct{}, 16)
	s.svgStarted = make(chan struct{}, 16)
	s.releaseShards = make(chan struct{})
	s.releaseSVG = make(chan struct{})
}

func (s *visualStub) handle(ctx context.Context, endpoint string, _ int) (webResponse, error) {
	switch {
	case endpoint == indexSource+"v2/manifest.json":
		s.mu.Lock()
		fail := s.failManifest
		s.mu.Unlock()
		if fail {
			return webResponse{status: 500}, nil
		}
		return webResponse{status: 200, body: s.fix.manifest}, nil
	case strings.HasPrefix(endpoint, indexSource+"v2/sketch-model."):
		return webResponse{status: 200, body: s.fix.model}, nil
	case strings.HasPrefix(endpoint, indexSource+"v2/centroids."):
		return webResponse{status: 200, body: s.fix.cents}, nil
	case strings.HasPrefix(endpoint, indexSource+"v2/shards/"):
		name := strings.TrimPrefix(endpoint, indexSource+"v2/")
		s.mu.Lock()
		s.shardReqs++
		failOne := s.failShardOne && strings.HasPrefix(name, "shards/s001.")
		block := s.shardBlocked
		started, rel := s.shardStarted, s.releaseShards
		s.mu.Unlock()
		if failOne {
			return webResponse{status: 500}, nil
		}
		if block {
			started <- struct{}{}
			select {
			case <-ctx.Done():
				s.mu.Lock()
				s.cancelledShards++
				s.mu.Unlock()
				return webResponse{}, ctx.Err()
			case <-rel:
			}
		}
		return webResponse{status: 200, body: s.fix.shards[name]}, nil
	case strings.HasPrefix(endpoint, apiBase+"mdi.json?icons="):
		queryIDs := strings.Split(strings.TrimPrefix(endpoint, apiBase+"mdi.json?icons="), ",")
		s.mu.Lock()
		s.svgReqs++
		s.svgIDs = append(s.svgIDs, queryIDs...)
		block := s.svgBlocked
		started, rel := s.svgStarted, s.releaseSVG
		s.mu.Unlock()
		if block {
			started <- struct{}{}
			select {
			case <-ctx.Done():
				s.mu.Lock()
				s.cancelledSVGs++
				s.mu.Unlock()
				return webResponse{}, ctx.Err()
			case <-rel:
			}
		}
		icons := map[string]any{}
		for _, id := range queryIDs {
			icons[id] = map[string]any{"body": `<path fill="currentColor" d="M2 2H14V14H2Z"/>`}
		}
		b, _ := json.Marshal(map[string]any{"prefix": "mdi", "icons": icons})
		return webResponse{status: 200, body: b}, nil
	default:
		return webResponse{}, fmt.Errorf("unexpected endpoint %s", endpoint)
	}
}

func mountAllDraw(text *ui.Memo[textResults]) *iconStudio {
	store := desktopIcons.openStore()
	g := &galleryState{iconID: ui.NewSignal(""), iconQuery: ui.NewSignal(""), stack: newStackServices(stackServicesOptions{memoryPrefs: true})}
	v := &iconStudio{iconIndex: desktopIcons, iconStore: store, window: ui.Current(), state: g, panel: ui.NewSignal(drawIcons)}
	v.setupShapes()
	if text == nil {
		text = ui.NewMemoFunc(func() textResults { return textResults{phase: cold} }, nil)
	}
	v.allDraw(text, func(string, string) {})
	return v
}

func settleFrames(tt *ui.Tester, n int) {
	for range n {
		synctest.Wait()
		tt.Frame()
	}
}

func TestDrawHistory(t *testing.T) {
	var b iconmatch.Board
	dot := func(x int) {
		p := iconmatch.Point{X: x, Y: 12}
		b.Begin(p, 2, false)
		b.End(p)
	}
	dot(10)
	first := b.Pixels
	dot(20)
	second := b.Pixels
	b.Undo()
	if b.Pixels != first {
		t.Fatal("undo lost the first stroke")
	}
	b.Begin(iconmatch.Point{X: 30, Y: 30}, 2, false)
	b.Move(iconmatch.Point{X: 60, Y: 60})
	b.Cancel()
	if b.Pixels != first {
		t.Fatal("cancel kept preview ink")
	}
	b.Redo()
	if b.Pixels != second {
		t.Fatal("cancel lost the redo branch")
	}
	b.Undo()
	dot(40)
	branch := b.Pixels
	b.Redo()
	if b.Pixels != branch || branch == second {
		t.Fatal("new stroke did not replace the redo branch")
	}
	base := iconmatch.Raster{255}
	b.Import(base)
	b.Clear()
	b.Undo()
	if b.Pixels != base {
		t.Fatal("undo clear lost imported image")
	}
	b.Undo()
	if b.Pixels != branch {
		t.Fatal("undo import lost the prior drawing")
	}
	b.Redo()
	if b.Pixels != base {
		t.Fatal("redo import lost its pixels")
	}
	b.Redo()
	if b.Pixels != (iconmatch.Raster{}) {
		t.Fatal("redo clear left ink")
	}
}

func TestDrawHistoryLimit(t *testing.T) {
	var b iconmatch.Board
	var want iconmatch.Raster
	const strokes = 140
	for i := range strokes {
		p := iconmatch.Point{X: i % iconmatch.Side, Y: i / iconmatch.Side}
		b.Begin(p, 0, false)
		b.End(p)
		want[i] = 255
	}
	for i := strokes - 1; i >= strokes-128; i-- {
		b.Undo()
		want[i] = 0
		if b.Pixels != want {
			t.Fatalf("undo to stroke %d lost pixels", i)
		}
	}
	b.Undo()
	if b.Pixels != want || b.CanUndoSignal().Peek() {
		t.Fatal("undo went past retained baseline")
	}
	for i := strokes - 128; i < strokes; i++ {
		b.Redo()
		want[i] = 255
		if b.Pixels != want {
			t.Fatalf("redo stroke %d lost pixels", i+1)
		}
	}
}

func BenchmarkDrawHistory128(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		var board iconmatch.Board
		for i := range 128 {
			p := iconmatch.Point{X: i % iconmatch.Side, Y: i / iconmatch.Side}
			board.Begin(p, 1, false)
			board.End(p)
		}
		for range 128 {
			board.Undo()
		}
		for range 128 {
			board.Redo()
		}
	}
}

func TestDrawHistoryControls(t *testing.T) {
	var v *iconStudio
	var aborts, locals, searches int
	mounted := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		v = &iconStudio{window: ui.Current()}
		ui.Show(mounted.Get, func() {
			v.sketchPad(func() bool { return true }, sketchCallbacks{
				onAbort:  func() { aborts++ },
				onLocal:  func() { locals++ },
				onRemote: func() { searches++ },
			}, func() {}, nil)
		})
	}, 320, 700)
	defer tt.Close()
	tt.Frame()
	control := func(label string, enabled bool) ui.Rect {
		t.Helper()
		button, ok := tt.AccessNamed(label)
		if !ok || button.Disabled == enabled || button.Offscreen {
			t.Fatalf("expected visible %s enabled=%v, got %+v", label, enabled, button)
		}
		return button.Bounds
	}
	undo := control("Undo stroke", false)
	redo := control("Redo stroke", false)
	pad, ok := tt.Find("Drawing canvas")
	if !ok {
		t.Fatal("missing drawing canvas")
	}
	p := pad.Center()
	q := ui.Point{X: p.X + 40, Y: p.Y + 40}
	tt.Press(p, 0)
	tt.Release(p)
	first := v.board.Pixels
	tt.Press(q, 0)
	tt.Key(ui.Cmd, ui.KeyZ)
	tt.Release(q)
	if v.board.Pixels != first || v.board.Drawing() {
		t.Fatal("undo during a stroke must discard just the preview")
	}
	if control("Undo stroke", true) != undo {
		t.Fatal("undo moved after drawing")
	}
	tt.Press(q, 0)
	tt.Release(q)
	second := v.board.Pixels
	tt.Key(ui.Cmd, ui.KeyZ)
	if v.board.Pixels != first || control("Redo stroke", true) != redo {
		t.Fatal("undo failed or moved the redo control")
	}
	tt.Press(q, 0)
	tt.CancelPress()
	tt.Advance(310 * time.Millisecond)
	if searches != 1 || v.board.Pixels != first {
		t.Fatal("cancel did not settle on the previous drawing")
	}
	aborts, locals = 0, 0
	if err := tt.Click("Redo stroke"); err != nil {
		t.Fatal(err)
	}
	if v.board.Pixels != second || aborts != 1 || locals != 1 || searches != 1 || tt.Timers() != 1 {
		t.Fatalf("redo must interrupt, refresh and debounce once: aborts=%d locals=%d searches=%d timers=%d", aborts, locals, searches, tt.Timers())
	}
	control("Redo stroke", false)
	mounted.Set(false)
	tt.Frame()
	assertCleanDiagnostics(t, tt)
}

func TestLocalDrawThrottleAndFlush(t *testing.T) {
	isolateIcons(t)
	synctest.Test(t, func(t *testing.T) {
		p := &iconPack{Prefix: "test", Icons: map[string]iconData{
			"check": {Body: `<path d="M2 12L9 19L22 5"/>`},
			"cross": {Body: `<path d="M4 4L20 20M20 4L4 20"/>`},
		}}
		c := p.index()
		localCalls := 0
		tt := ui.NewTester(func() {
			v := &iconStudio{
				iconIndex: c,
				window:    ui.Current(),
				state:     &galleryState{iconID: ui.NewSignal(""), iconQuery: ui.NewSignal("")},
				panel:     ui.NewSignal(drawIcons),
				edits:     ui.NewSignal(0),
				stroke:    ui.NewSignal(""),
				dynamic:   map[string]iconPreview{},
			}
			v.results = ui.NewMemoFunc(func() iconResults { return c.filter("", "", nil) }, nil)
			v.setupShapes()
			v.sketchPad(func() bool { return false }, sketchCallbacks{
				onLocal: func() { localCalls++ },
				onClear: func() {},
			}, v.shapeProgress, nil)
		}, 600, 600)
		defer tt.Close()
		tt.Frame()

		pad, ok := tt.Find("Drawing canvas")
		if !ok {
			t.Fatal("missing drawing canvas")
		}
		localCalls = 0

		// Leading edge fires on Press.
		tt.Press(ui.Point{X: pad.X + 20, Y: pad.Y + 20}, 0)
		if localCalls != 1 {
			t.Fatalf("expected 1 leading local call on press, got %d", localCalls)
		}

		// Continuous Move events within the 135ms throttle window must not fire per move.
		// Each MoveTo runs one Frame (+16ms); 4 moves = 64ms < 135ms.
		for step := 1; step <= 4; step++ {
			tt.MoveTo(ui.Point{X: pad.X + 20 + float32(step*15), Y: pad.Y + 20 + float32(step*10)})
		}
		if localCalls != 1 {
			t.Fatalf("expected 0 extra local calls within 135ms throttle window, got %d", localCalls)
		}

		// Trailing edge fires once the 135ms throttle window completes.
		tt.Advance(80 * time.Millisecond)
		if localCalls != 2 {
			t.Fatalf("expected trailing local call after 135ms, got %d", localCalls)
		}

		// Move within next cooldown, then Release must flush immediately and clear timers.
		tt.MoveTo(ui.Point{X: pad.X + 120, Y: pad.Y + 120})
		if localCalls != 2 {
			t.Fatalf("expected move inside new cooldown to defer, got %d", localCalls)
		}
		tt.Release(ui.Point{X: pad.X + 140, Y: pad.Y + 140})
		if localCalls != 3 {
			t.Fatalf("expected immediate flush on pointerup, got %d", localCalls)
		}
		if tt.Timers() != 0 {
			t.Fatalf("expected 0 timers after pointerup flush, got %d", tt.Timers())
		}

		// A quick second tap shares the cooldown started by the previous flush.
		tt.Press(pad.Center(), 0)
		if localCalls != 3 {
			t.Fatal("second press bypassed the cross-stroke cooldown")
		}
		tt.Release(pad.Center())
		if localCalls != 4 || tt.Timers() != 0 {
			t.Fatalf("tap should flush once, got calls=%d timers=%d", localCalls, tt.Timers())
		}
	})
}

func TestAllDrawMultiStrokeDebounceAndCancellation(t *testing.T) {
	stub := newVisualStub(t, "mdi:house")

	synctest.Test(t, func(t *testing.T) {
		stub.initChannels()
		tt := ui.NewTester(func() { mountAllDraw(nil) }, 900, 700)
		defer tt.Close()

		settleFrames(tt, 8)
		if tt.HasText("Preparing visual search…") {
			t.Fatal("visual index did not finish loading")
		}

		pad, ok := tt.Find("Drawing canvas")
		if !ok {
			t.Fatal("missing canvas")
		}

		// Stroke 1: press -> moves -> release. No remote requests during move or right on release.
		tt.Press(ui.Point{X: pad.X + 20, Y: pad.Y + 40}, 0)
		tt.Frame()
		for i := 1; i <= 4; i++ {
			tt.MoveTo(ui.Point{X: pad.X + 20 + float32(i*15), Y: pad.Y + 40 - float32(i*5)})
			tt.Frame()
		}
		tt.Release(ui.Point{X: pad.X + 95, Y: pad.Y + 20})
		tt.Frame()

		stub.mu.Lock()
		sr, sv := stub.shardReqs, stub.svgReqs
		stub.mu.Unlock()
		if sr != 0 || sv != 0 {
			t.Fatalf("expected 0 remote requests during stroke 1, got shards=%d svg=%d", sr, sv)
		}

		// Wait 200ms (< 300ms debounce): still 0 remote requests.
		tt.Advance(200 * time.Millisecond)
		settleFrames(tt, 1)
		stub.mu.Lock()
		sr, sv = stub.shardReqs, stub.svgReqs
		stub.mu.Unlock()
		if sr != 0 || sv != 0 {
			t.Fatalf("expected 0 remote requests before 300ms debounce, got shards=%d svg=%d", sr, sv)
		}

		// Stroke 2 starts before 300ms: cancels Stroke 1 debounce timer.
		tt.Press(ui.Point{X: pad.X + 95, Y: pad.Y + 20}, 0)
		tt.Frame()
		tt.MoveTo(ui.Point{X: pad.X + 140, Y: pad.Y + 50})
		tt.Frame()
		tt.Release(ui.Point{X: pad.X + 160, Y: pad.Y + 60})
		tt.Frame()

		// Block shards for Stroke 2 so we can interrupt it mid-flight with Stroke 3.
		stub.mu.Lock()
		stub.shardBlocked = true
		stub.mu.Unlock()

		tt.Advance(320 * time.Millisecond)
		settleFrames(tt, 1)
		<-stub.shardStarted

		// Stroke 3 presses while Stroke 2's shards are in-flight: must cancel Stroke 2.
		tt.Press(ui.Point{X: pad.X + 30, Y: pad.Y + 80}, 0)
		tt.Frame()
		synctest.Wait()

		stub.mu.Lock()
		cs := stub.cancelledShards
		stub.shardBlocked = false
		stub.mu.Unlock()
		if cs == 0 {
			t.Fatal("expected in-flight shard requests to be cancelled on new pointerdown")
		}
		close(stub.releaseShards)
		settleFrames(tt, 1)

		// Finish Stroke 3, wait for debounce + shards + SVG batch (blocked to test SVG cancellation too).
		stub.mu.Lock()
		stub.svgBlocked = true
		stub.mu.Unlock()
		tt.MoveTo(ui.Point{X: pad.X + 80, Y: pad.Y + 120})
		tt.Frame()
		tt.Release(ui.Point{X: pad.X + 110, Y: pad.Y + 120})
		tt.Frame()

		tt.Advance(320 * time.Millisecond)
		settleFrames(tt, 1)
		tt.Advance(60 * time.Millisecond)
		settleFrames(tt, 1)
		<-stub.svgStarted

		// Stroke 4 presses while SVG batch fetch is in-flight: must cancel SVG request.
		tt.Press(ui.Point{X: pad.X + 50, Y: pad.Y + 50}, 0)
		tt.Frame()
		synctest.Wait()

		stub.mu.Lock()
		csv := stub.cancelledSVGs
		stub.svgBlocked = false
		stub.mu.Unlock()
		if csv == 0 {
			t.Fatal("expected in-flight SVG batch request to be cancelled on new pointerdown")
		}
		close(stub.releaseSVG)

		// Finish Stroke 4 and allow final debounce -> shards -> SVG batch to complete.
		tt.MoveTo(ui.Point{X: pad.X + 70, Y: pad.Y + 90})
		tt.Frame()
		tt.Release(ui.Point{X: pad.X + 90, Y: pad.Y + 90})
		tt.Frame()

		tt.Advance(320 * time.Millisecond)
		settleFrames(tt, 1)
		tt.Advance(80 * time.Millisecond)
		settleFrames(tt, 1)

		if !tt.HasText("mdi:house") {
			t.Fatal("expected final settled match mdi:house")
		}
		if tt.Timers() != 0 {
			t.Fatalf("expected 0 active timers after settle, got %d", tt.Timers())
		}
	})
}

func TestDrawUndoEraseAndClearBehavior(t *testing.T) {
	stub := newVisualStub(t, "mdi:house")

	synctest.Test(t, func(t *testing.T) {
		stub.initChannels()
		var v *iconStudio
		tt := ui.NewTester(func() { v = mountAllDraw(nil) }, 900, 700)
		defer tt.Close()

		settleFrames(tt, 8)
		pad, ok := tt.Find("Drawing canvas")
		if !ok {
			t.Fatal("missing canvas")
		}

		drawStroke := func(x1, y1, x2, y2 float32) {
			tt.Press(ui.Point{X: pad.X + x1, Y: pad.Y + y1}, 0)
			tt.Frame()
			tt.MoveTo(ui.Point{X: pad.X + (x1+x2)/2, Y: pad.Y + (y1+y2)/2})
			tt.Frame()
			tt.Release(ui.Point{X: pad.X + x2, Y: pad.Y + y2})
			tt.Frame()
		}

		// 1. Clear during pending debounce: cancels timer and fires 0 shard calls.
		drawStroke(30, 30, 80, 80)
		if tt.Timers() == 0 {
			t.Fatal("expected pending debounce timer after stroke release")
		}
		if err := tt.Click("Clear drawing"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if tt.Timers() != 0 {
			t.Fatalf("expected 0 timers after Clear, got %d", tt.Timers())
		}
		tt.Advance(500 * time.Millisecond)
		settleFrames(tt, 1)
		stub.mu.Lock()
		calls := stub.shardReqs
		stub.mu.Unlock()
		if calls != 0 {
			t.Fatalf("expected Clear to cancel pending debounce, got %d shard calls", calls)
		}

		// 2. Clear while shards are in-flight (uncached): cancels contexts and clears results.
		stub.mu.Lock()
		stub.shardBlocked = true
		stub.mu.Unlock()
		drawStroke(30, 30, 80, 80)
		tt.Advance(320 * time.Millisecond)
		settleFrames(tt, 1)
		<-stub.shardStarted
		if err := tt.Click("Clear drawing"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		synctest.Wait()
		stub.mu.Lock()
		sc := stub.cancelledShards
		stub.shardBlocked = false
		stub.mu.Unlock()
		if sc == 0 {
			t.Fatal("expected Clear to cancel in-flight shard requests")
		}
		close(stub.releaseShards)
		settleFrames(tt, 1)
		if tt.HasText("mdi:house") || tt.Timers() != 0 {
			t.Fatalf("expected clean state after Clear, timers=%d", tt.Timers())
		}

		// 3. Draw 2 strokes and let them settle (populates shard cache).
		drawStroke(20, 20, 60, 20)
		drawStroke(120, 120, 160, 160)
		tt.Advance(320 * time.Millisecond)
		settleFrames(tt, 1)
		tt.Advance(80 * time.Millisecond)
		settleFrames(tt, 1)
		if !tt.HasText("mdi:house") || !tt.HasText("12 searched · 12 / 12 shards") {
			t.Fatal("expected settled neural search results")
		}

		// Undo once (canvas still non-empty): debounces instead of firing immediately.
		if err := tt.Click("Undo stroke"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if tt.Timers() != 1 {
			t.Fatalf("expected 1 debounce timer after non-empty Undo, got %d", tt.Timers())
		}

		// Undo second time within 300ms (canvas becomes empty): cancels debounce and clears immediately.
		if err := tt.Click("Undo stroke"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if tt.HasText("mdi:house") {
			t.Fatal("expected results to clear immediately when Undo empties canvas")
		}
		if tt.Timers() != 0 {
			t.Fatalf("expected 0 timers after Undo emptied canvas, got %d", tt.Timers())
		}
		tt.Advance(500 * time.Millisecond)
		settleFrames(tt, 1)
		if tt.HasText("mdi:house") || tt.HasText("12 searched · 12 / 12 shards") {
			t.Fatal("expected no search after Undo emptied canvas")
		}

		// 4. Test Eraser: partial erase debounces, full erase clears immediately without firing remote work.
		drawStroke(40, 40, 40, 40)
		drawStroke(140, 140, 140, 140)
		tt.Advance(320 * time.Millisecond)
		settleFrames(tt, 1)
		tt.Advance(80 * time.Millisecond)
		settleFrames(tt, 1)
		if !tt.HasText("mdi:house") {
			t.Fatal("expected mdi:house before erase")
		}

		if err := tt.Click("Eraser"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		drawStroke(40, 40, 40, 40)
		if tt.Timers() != 1 {
			t.Fatalf("expected 1 debounce timer after partial erase, got %d", tt.Timers())
		}
		tt.Advance(320 * time.Millisecond)
		settleFrames(tt, 1)
		tt.Advance(80 * time.Millisecond)
		settleFrames(tt, 1)
		if tt.Timers() != 0 || !tt.HasText("mdi:house") {
			t.Fatalf("expected debounced search to settle after partial erase, timers=%d", tt.Timers())
		}

		// Erase remaining dot so canvas becomes empty: must clear immediately and leave 0 timers.
		drawStroke(140, 140, 140, 140)
		if v.board.Pixels != (iconmatch.Raster{}) {
			t.Fatal("expected board to be empty after erasing remaining ink")
		}
		if tt.HasText("mdi:house") {
			t.Fatal("expected results to clear immediately when Erase emptied canvas")
		}
		if tt.Timers() != 0 {
			t.Fatalf("expected 0 timers when Erase emptied canvas, got %d", tt.Timers())
		}
		tt.Advance(500 * time.Millisecond)
		settleFrames(tt, 1)
		if tt.HasText("mdi:house") {
			t.Fatal("expected no search results after Erase emptied canvas")
		}
	})
}

func TestDrawUnmountAndCollectionSwitchCleanup(t *testing.T) {
	stub := newVisualStub(t, "mdi:house")

	synctest.Test(t, func(t *testing.T) {
		stub.initChannels()
		mounted := ui.NewSignal(true)
		scope := ui.NewSignal(overview)
		tt := ui.NewTester(func() {
			store := desktopIcons.openStore()
			ui.Show(mounted.Get, func() {
				ui.DynamicOn(scope.Get, func(s string) {
					if s != overview {
						return
					}
					g := &galleryState{iconID: ui.NewSignal(""), iconQuery: ui.NewSignal(""), iconScope: scope, stack: newStackServices(stackServicesOptions{memoryPrefs: true})}
					v := &iconStudio{iconIndex: desktopIcons, iconStore: store, window: ui.Current(), state: g, panel: ui.NewSignal(drawIcons)}
					v.setupShapes()
					text := ui.NewMemoFunc(func() textResults { return textResults{phase: cold} }, nil)
					v.allDraw(text, func(string, string) {})
				})
			})
		}, 900, 700)
		defer tt.Close()

		settleFrames(tt, 8)
		pad, ok := tt.Find("Drawing canvas")
		if !ok {
			t.Fatal("missing canvas")
		}

		// Unmount while remote debounce timer is pending: must cancel timer and fire 0 requests.
		tt.Press(ui.Point{X: pad.X + 20, Y: pad.Y + 20}, 0)
		tt.Frame()
		tt.Release(ui.Point{X: pad.X + 70, Y: pad.Y + 70})
		tt.Frame()
		mounted.Set(false)
		tt.Frame()
		if tt.Timers() != 0 {
			t.Fatalf("expected 0 timers after unmount during debounce, got %d", tt.Timers())
		}
		tt.Advance(500 * time.Millisecond)
		settleFrames(tt, 1)
		stub.mu.Lock()
		calls := stub.shardReqs
		stub.mu.Unlock()
		if calls != 0 {
			t.Fatalf("expected 0 shard calls after unmount, got %d", calls)
		}

		// Remount, trigger in-flight shard request, then unmount (simulating tab/page switch).
		mounted.Set(true)
		settleFrames(tt, 8)
		pad, ok = tt.Find("Drawing canvas")
		if !ok {
			t.Fatal("missing canvas on remount")
		}
		stub.mu.Lock()
		stub.shardBlocked = true
		stub.mu.Unlock()
		tt.Press(ui.Point{X: pad.X + 25, Y: pad.Y + 25}, 0)
		tt.Frame()
		tt.Release(ui.Point{X: pad.X + 75, Y: pad.Y + 75})
		tt.Frame()
		tt.Advance(320 * time.Millisecond)
		settleFrames(tt, 1)
		<-stub.shardStarted

		mounted.Set(false)
		tt.Frame()
		synctest.Wait()
		stub.mu.Lock()
		sc := stub.cancelledShards
		stub.shardBlocked = false
		stub.mu.Unlock()
		if sc == 0 {
			t.Fatal("expected in-flight shard requests to cancel on unmount")
		}
		close(stub.releaseShards)
		tt.Advance(500 * time.Millisecond)
		settleFrames(tt, 1)
		if tt.Timers() != 0 {
			t.Fatalf("expected 0 timers after unmount cleanup, got %d", tt.Timers())
		}

		// Remount, start debounce, then switch collection scope (overview -> "").
		stub.initChannels()
		mounted.Set(true)
		settleFrames(tt, 8)
		pad, ok = tt.Find("Drawing canvas")
		if !ok {
			t.Fatal("missing canvas after remount")
		}
		stub.mu.Lock()
		callsBeforeSwitch := stub.shardReqs
		stub.mu.Unlock()
		tt.Press(ui.Point{X: pad.X + 30, Y: pad.Y + 30}, 0)
		tt.Frame()
		tt.Release(ui.Point{X: pad.X + 80, Y: pad.Y + 80})
		tt.Frame()
		scope.Set("")
		tt.Frame()
		if tt.Timers() != 0 {
			t.Fatalf("expected 0 timers after collection switch, got %d", tt.Timers())
		}
		tt.Advance(500 * time.Millisecond)
		settleFrames(tt, 1)
		stub.mu.Lock()
		callsAfterSwitch := stub.shardReqs
		stub.mu.Unlock()
		if callsAfterSwitch != callsBeforeSwitch {
			t.Fatalf("expected 0 shard calls after collection switch, got %d", callsAfterSwitch-callsBeforeSwitch)
		}
	})
}

func TestAllDrawTextQueryPreviewGateRecovery(t *testing.T) {
	hasSVG := func(stub *visualStub, id string) bool {
		stub.mu.Lock()
		defer stub.mu.Unlock()
		return slices.Contains(stub.svgIDs, id)
	}

	t.Run("OpenClearUndoAndErase", func(t *testing.T) {
		stub := newVisualStub(t, "mdi:house")

		synctest.Test(t, func(t *testing.T) {
			stub.initChannels()
			var queryKeys *ui.Signal[[]string]
			var v *iconStudio
			tt := ui.NewTester(func() {
				queryKeys = ui.NewSignalFunc([]string{"mdi:alpha"}, slices.Equal)
				text := ui.NewMemoFunc(func() textResults {
					return textResults{phase: ready, keys: queryKeys.Get()}
				}, nil)
				v = mountAllDraw(text)
			}, 900, 700)
			defer tt.Close()

			// Opening with an active text query and empty canvas must still fetch SVG previews.
			settleFrames(tt, 8)
			tt.Advance(80 * time.Millisecond)
			settleFrames(tt, 1)
			if !hasSVG(stub, "alpha") {
				t.Fatal("expected initial empty-canvas text query preview fetch for mdi:alpha")
			}

			pad, ok := tt.Find("Drawing canvas")
			if !ok {
				t.Fatal("missing canvas")
			}

			// Drawing pauses preview fetching during PointerPress/PointerMove; Clear unpauses on empty canvas.
			tt.Press(ui.Point{X: pad.X + 30, Y: pad.Y + 30}, 0)
			tt.Frame()
			queryKeys.Set([]string{"mdi:beta"})
			tt.MoveTo(ui.Point{X: pad.X + 60, Y: pad.Y + 60})
			tt.Advance(80 * time.Millisecond)
			settleFrames(tt, 1)
			if hasSVG(stub, "beta") {
				t.Fatal("expected no SVG fetch during active PointerMove")
			}
			tt.Release(ui.Point{X: pad.X + 80, Y: pad.Y + 80})
			tt.Frame()
			if err := tt.Click("Clear drawing"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			tt.Advance(80 * time.Millisecond)
			settleFrames(tt, 1)
			if !hasSVG(stub, "beta") {
				t.Fatal("expected text query preview fetch for mdi:beta after Clear")
			}

			// Undo to empty must unpause and fetch updated text-query previews.
			tt.Press(ui.Point{X: pad.X + 35, Y: pad.Y + 35}, 0)
			tt.Frame()
			tt.Release(ui.Point{X: pad.X + 35, Y: pad.Y + 35})
			tt.Frame()
			queryKeys.Set([]string{"mdi:gamma"})
			if err := tt.Click("Undo stroke"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			tt.Advance(80 * time.Millisecond)
			settleFrames(tt, 1)
			if !hasSVG(stub, "gamma") {
				t.Fatal("expected text query preview fetch for mdi:gamma after Undo to empty")
			}

			// Erase to empty: paused during Press/Move, resumed on Release once canvas is empty.
			tt.Press(ui.Point{X: pad.X + 40, Y: pad.Y + 40}, 0)
			tt.Frame()
			tt.Release(ui.Point{X: pad.X + 40, Y: pad.Y + 40})
			tt.Frame()
			tt.Advance(320 * time.Millisecond)
			settleFrames(tt, 1)
			tt.Advance(80 * time.Millisecond)
			settleFrames(tt, 1)

			if err := tt.Click("Eraser"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			queryKeys.Set([]string{"mdi:delta"})
			tt.Press(ui.Point{X: pad.X + 40, Y: pad.Y + 40}, 0)
			tt.Frame()
			tt.Advance(80 * time.Millisecond)
			settleFrames(tt, 1)
			if hasSVG(stub, "delta") {
				t.Fatal("expected no SVG fetch while erasing before Release")
			}
			tt.Release(ui.Point{X: pad.X + 40, Y: pad.Y + 40})
			tt.Frame()
			if v.board.Pixels != (iconmatch.Raster{}) {
				t.Fatal("expected board to be empty after erase")
			}
			tt.Advance(80 * time.Millisecond)
			settleFrames(tt, 1)
			if !hasSVG(stub, "delta") {
				t.Fatal("expected text query preview fetch for mdi:delta after Erase to empty")
			}
		})
	})

	t.Run("FailedVisualLoadOnEmptyCanvas", func(t *testing.T) {
		stub := newVisualStub(t, "mdi:house")
		stub.failManifest = true

		synctest.Test(t, func(t *testing.T) {
			stub.initChannels()
			tt := ui.NewTester(func() {
				text := ui.NewMemoFunc(func() textResults {
					return textResults{phase: ready, keys: []string{"mdi:epsilon"}}
				}, nil)
				mountAllDraw(text)
			}, 900, 700)
			defer tt.Close()

			settleFrames(tt, 8)
			tt.Advance(80 * time.Millisecond)
			settleFrames(tt, 1)
			if !hasSVG(stub, "epsilon") {
				t.Fatal("expected text query preview fetch for mdi:epsilon when visual index fails to load")
			}
		})
	})
}

func TestAllDrawSearchDoesNotFlashStaleKeys(t *testing.T) {
	stub := newVisualStub(t, "mdi:stale-only")
	// Block cache writes so shard 0 is not cached across searches, allowing the
	// second search to pause mid-fetching before any shard returns.
	path, err := cachePath(overview)
	if err != nil {
		t.Fatal(err)
	}
	cacheDir := filepath.Dir(path)
	if err := os.MkdirAll(filepath.Dir(cacheDir), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cacheDir, nil, 0600); err != nil {
		t.Fatal(err)
	}
	stub.failShardOne = true

	synctest.Test(t, func(t *testing.T) {
		stub.initChannels()
		var v *iconStudio
		tt := ui.NewTester(func() { v = mountAllDraw(nil) }, 900, 700)
		defer tt.Close()

		settleFrames(tt, 8)
		pad, ok := tt.Find("Drawing canvas")
		if !ok {
			t.Fatal("missing canvas")
		}

		// First search ends in stale due to shard 1 failing; stale keys must stay hidden.
		tt.Press(ui.Point{X: pad.X + 30, Y: pad.Y + 30}, 0)
		tt.Frame()
		tt.Release(ui.Point{X: pad.X + 70, Y: pad.Y + 70})
		tt.Frame()
		tt.Advance(320 * time.Millisecond)
		settleFrames(tt, 2)
		if !tt.HasText("Local matches · Incomplete index") {
			t.Fatal("expected stale status after partial shard failure")
		}
		if tt.HasText("mdi:stale-only") {
			t.Fatal("expected discarded stale keys to remain hidden")
		}

		// Drop successful in-memory shards too, so the second search cannot publish fresh hits yet.
		v.state.stack.queries.EvictUnused()
		stub.mu.Lock()
		stub.failShardOne = false
		stub.shardBlocked = true
		stub.mu.Unlock()

		tt.Press(ui.Point{X: pad.X + 80, Y: pad.Y + 80}, 0)
		tt.Frame()
		tt.Release(ui.Point{X: pad.X + 120, Y: pad.Y + 120})
		tt.Frame()
		tt.Advance(320 * time.Millisecond)
		settleFrames(tt, 1)
		<-stub.shardStarted

		if tt.HasText("mdi:stale-only") {
			t.Fatal("flashed discarded stale keys while new search was fetching")
		}

		stub.mu.Lock()
		stub.shardBlocked = false
		stub.mu.Unlock()
		close(stub.releaseShards)
		tt.Advance(80 * time.Millisecond)
		settleFrames(tt, 2)
		if !tt.HasText("mdi:stale-only") {
			t.Fatal("expected fresh search results after shards completed")
		}
	})
}
