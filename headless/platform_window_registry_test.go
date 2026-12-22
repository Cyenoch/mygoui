package headless

import (
	"encoding/json"
	"errors"
	"slices"
	"testing"

	"github.com/egoist/mygo"
)

type fakeManagedWindow struct {
	destroyed    bool
	minimized    bool
	restoreCount int
	showCount    int
	focusCount   int
	closeCount   int
	onClosed     []func()
}

func (f *fakeManagedWindow) IsDestroyed() bool { return f.destroyed }
func (f *fakeManagedWindow) IsMinimized() bool { return f.minimized }
func (f *fakeManagedWindow) Restore()          { f.minimized = false; f.restoreCount++ }
func (f *fakeManagedWindow) Show()             { f.showCount++ }
func (f *fakeManagedWindow) Focus()            { f.focusCount++ }
func (f *fakeManagedWindow) Close() {
	f.closeCount++
	f.destroyed = true
	for _, fn := range slices.Clone(f.onClosed) {
		if fn != nil {
			fn()
		}
	}
}
func (f *fakeManagedWindow) OnClosed(fn func()) func() {
	idx := len(f.onClosed)
	f.onClosed = append(f.onClosed, fn)
	return func() { f.onClosed[idx] = nil }
}

func TestWindowRegistryOpenDedupRestoreAndCleanup(t *testing.T) {
	reg := NewWindowRegistry()
	var created []*fakeManagedWindow
	create := func(WindowSessionEntry) (ManagedWindow, error) {
		w := &fakeManagedWindow{}
		created = append(created, w)
		return w, nil
	}

	entry := WindowSessionEntry{Key: "settings", Kind: "utility", StateKey: "win.settings", Title: "Settings", Meta: map[string]string{"tab": "theme"}}
	w1, reused, err := reg.Open(entry, create)
	if err != nil || reused || len(created) != 1 {
		t.Fatalf("first Open failed: reused=%v len=%d err=%v", reused, len(created), err)
	}
	// Mutating caller's Meta must not affect stored snapshot.
	entry.Meta["tab"] = "mutated"

	created[0].minimized = true
	w2, reused, err := reg.Open(entry, create)
	if err != nil || !reused || w1 != w2 || len(created) != 1 {
		t.Fatalf("second Open should reuse existing window: reused=%v len=%d err=%v", reused, len(created), err)
	}
	if created[0].restoreCount != 1 || created[0].focusCount != 1 || created[0].showCount != 1 {
		t.Fatalf("expected reused minimized window to restore+show+focus, got %+v", created[0])
	}

	// Replacing key ignores stale close callback from the old window.
	replacement := &fakeManagedWindow{}
	reg.Register(WindowSessionEntry{Key: "settings", Title: "New Settings"}, replacement)
	created[0].Close()
	if got, ok := reg.Get("settings"); !ok || got != replacement {
		t.Fatalf("stale close callback removed replacement window: got=%v ok=%v", got, ok)
	}

	snap := reg.Snapshot()
	if snap.ActiveKey != "settings" || len(snap.Windows) != 1 || snap.Windows[0].Title != "New Settings" {
		t.Fatalf("unexpected snapshot: %+v", snap)
	}
	replacement.Close()
	if reg.Len() != 0 || reg.ActiveKey() != "" {
		t.Fatalf("expected empty registry after close: len=%d active=%q", reg.Len(), reg.ActiveKey())
	}
}

func TestWindowRegistryConcurrentOpenRace(t *testing.T) {
	reg := NewWindowRegistry()
	var loser *fakeManagedWindow
	w, reused, err := reg.Open(WindowSessionEntry{Key: "doc:1"}, func(WindowSessionEntry) (ManagedWindow, error) {
		winner := &fakeManagedWindow{}
		reg.Register(WindowSessionEntry{Key: "doc:1"}, winner)
		loser = &fakeManagedWindow{}
		return loser, nil
	})
	if err != nil || !reused || w == loser {
		t.Fatalf("expected winner to be returned and reused: reused=%v err=%v", reused, err)
	}
	if loser.closeCount != 1 {
		t.Fatalf("expected duplicate loser window to be closed, closeCount=%d", loser.closeCount)
	}
}

func TestWindowRegistrySessionSnapshotJSONAndRestore(t *testing.T) {
	reg := NewWindowRegistry()
	reg.Register(WindowSessionEntry{Key: "main", Kind: "workspace", StateKey: "win.main", Title: "Main"}, &fakeManagedWindow{})
	reg.Register(WindowSessionEntry{Key: "doc:a", Kind: "editor", StateKey: "win.doc.a", Title: "a.go", Meta: map[string]string{"path": "/tmp/a.go"}}, &fakeManagedWindow{})
	reg.SetActive("main")

	data, err := json.Marshal(reg.Snapshot())
	if err != nil {
		t.Fatalf("marshal snapshot: %v", err)
	}
	var state WindowSessionState
	if err := json.Unmarshal(data, &state); err != nil {
		t.Fatalf("unmarshal snapshot: %v", err)
	}
	// Add duplicate and failing entry to verify deduplication and partial restore.
	state.Windows = append(state.Windows,
		WindowSessionEntry{Key: ""},
		WindowSessionEntry{Key: "main"},
		WindowSessionEntry{Key: "broken"},
	)

	restoredReg := NewWindowRegistry()
	wins := map[string]*fakeManagedWindow{}
	wantErr := errors.New("boom")
	count, err := restoredReg.Restore(state, func(e WindowSessionEntry) (ManagedWindow, error) {
		if e.Key == "broken" {
			return nil, wantErr
		}
		w := &fakeManagedWindow{}
		wins[e.Key] = w
		return w, nil
	})
	if count != 2 || !errors.Is(err, wantErr) {
		t.Fatalf("unexpected Restore result: count=%d err=%v", count, err)
	}
	if !slices.Equal(restoredReg.Keys(), []string{"main", "doc:a"}) {
		t.Fatalf("unexpected restored keys: %v", restoredReg.Keys())
	}
	if restoredReg.ActiveKey() != "main" || wins["main"].focusCount != 1 {
		t.Fatalf("expected active window 'main' to be refocused: active=%q focus=%d", restoredReg.ActiveKey(), wins["main"].focusCount)
	}

	restoredReg.CloseAll()
	if restoredReg.Len() != 0 {
		t.Fatalf("expected CloseAll to clear registry, len=%d", restoredReg.Len())
	}
}

func TestCascadeWindowBounds(t *testing.T) {
	work := mygo.Rectangle{X: 0, Y: 25, Width: 800, Height: 600}
	base := mygo.Rectangle{X: 100, Y: 100, Width: 400, Height: 300}

	// No collision keeps clamped base.
	got := CascadeWindowBounds(base, nil, work, mygo.Point{X: 30, Y: 30})
	if got != base {
		t.Fatalf("expected unchanged base %+v, got %+v", base, got)
	}

	// Collision offsets by step.
	existing := []mygo.Rectangle{base, {X: 130, Y: 130, Width: 400, Height: 300}}
	got = CascadeWindowBounds(base, existing, work, mygo.Point{X: 30, Y: 30})
	if got != (mygo.Rectangle{X: 160, Y: 160, Width: 400, Height: 300}) {
		t.Fatalf("expected cascaded offset (160,160), got %+v", got)
	}

	// Wraps back inside work area when hitting bottom-right edge.
	nearEdge := mygo.Rectangle{X: 390, Y: 320, Width: 400, Height: 300}
	got = CascadeWindowBounds(nearEdge, []mygo.Rectangle{nearEdge}, work, mygo.Point{X: 30, Y: 30})
	if got.X != work.X || got.Y != work.Y {
		t.Fatalf("expected wrap to work area origin (%d,%d), got %+v", work.X, work.Y, got)
	}
}

func TestWindowRegistrySimultaneousOpen(t *testing.T) {
	reg := NewWindowRegistry()
	entry := WindowSessionEntry{Key: "shared"}
	created := make(chan *fakeManagedWindow, 2)
	release := make(chan struct{})
	type result struct {
		win    ManagedWindow
		reused bool
		err    error
	}
	results := make(chan result, 2)
	for range 2 {
		go func() {
			win, reused, err := reg.Open(entry, func(WindowSessionEntry) (ManagedWindow, error) {
				w := &fakeManagedWindow{}
				created <- w
				<-release
				return w, nil
			})
			results <- result{win, reused, err}
		}()
	}
	first, second := <-created, <-created
	close(release)
	a, b := <-results, <-results
	winner, ok := reg.Get(entry.Key)
	if !ok || a.err != nil || b.err != nil || a.win != winner || b.win != winner || a.reused == b.reused {
		t.Fatalf("inconsistent open results: %+v %+v", a, b)
	}
	if first.closeCount+second.closeCount != 1 || winner.IsDestroyed() {
		t.Fatal("only the duplicate should close")
	}
}

func TestWindowRegistryFactoryRegistersItsOwnWindow(t *testing.T) {
	reg := NewWindowRegistry()
	w := &fakeManagedWindow{}
	got, _, err := reg.Open(WindowSessionEntry{Key: "doc"}, func(entry WindowSessionEntry) (ManagedWindow, error) {
		reg.Register(entry, w)
		return w, nil
	})
	if err != nil || got != w || w.destroyed || reg.Len() != 1 {
		t.Fatal("Open closed the registered window")
	}
}
