package gallery

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Cyenoch/mygostack/action"
	"github.com/Cyenoch/mygostack/db"
	"github.com/Cyenoch/mygostack/query"
	"github.com/egoist/mygo/ui"
)

var stackProbeQuery = query.Define(query.Spec[string, string]{
	Name:      "gallery.stack.probe",
	StaleTime: time.Minute,
	Fetch: func(ctx context.Context, key string) (string, error) {
		return key, nil
	},
})

func assertCleanDiagnostics(t *testing.T, tester *ui.Tester) {
	t.Helper()
	for name, diagnostics := range map[string][]string{
		"Untracked":     tester.Untracked(),
		"OwnedWrites":   tester.OwnedWrites(),
		"StaticEffects": tester.StaticEffects(),
		"DisposedMemos": tester.DisposedMemos(),
	} {
		if len(diagnostics) != 0 {
			t.Errorf("%s: %v", name, diagnostics)
		}
	}
	if n := tester.Timers(); n != 0 {
		t.Errorf("leaked timers: %d", n)
	}
}

func TestStackServicesGalleryMountAndCleanup(t *testing.T) {
	var gs *galleryState
	tester := ui.NewTesterWith(func() {
		gs = viewWithOptions(Options{Page: "Button"}, nil, stackServicesOptions{memoryPrefs: true})
	}, 1440, 900, ui.TesterOptions{ReduceMotion: true})

	if gs == nil || gs.stack == nil {
		tester.Close()
		t.Fatal("expected galleryState.stack to be initialized")
	}
	if gs.stack.queries == nil || gs.stack.actions == nil || gs.stack.prefs == nil {
		tester.Close()
		t.Fatalf("expected non-nil stack services: %+v", gs.stack)
	}
	if gs.stack.closed {
		tester.Close()
		t.Fatal("expected stackServices to start open")
	}
	if gs.stack.actions.CommandItems() == nil {
		tester.Close()
		t.Fatal("expected action.Registry.CommandItems() to be initialized")
	}

	tester.Frame()
	assertCleanDiagnostics(t, tester)

	tester.Close()
	if !gs.stack.closed {
		t.Fatal("expected stackServices to close on Gallery unmount")
	}
	if _, err := gs.stack.queries.Ensure(t.Context(), stackProbeQuery, "probe"); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected closed query.Client to return context.Canceled, got %v", err)
	}
	if err := gs.stack.prefs.Reset(t.Context(), "probe"); err == nil {
		t.Fatal("expected closed db.Store.Reset to fail")
	}
	// Closing twice must be a safe no-op.
	gs.stack.close()
	assertCleanDiagnostics(t, tester)
}

func TestStackServicesViewAndViewWithDiagnostics(t *testing.T) {
	for _, tc := range []struct {
		name string
		view func()
	}{
		{name: "View", view: View},
		{name: "ViewWith", view: func() { ViewWith(Options{Page: "Alert"}) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tester := ui.NewTesterWith(tc.view, 1440, 900, ui.TesterOptions{ReduceMotion: true})
			tester.Frame()
			tester.Close()
			assertCleanDiagnostics(t, tester)
		})
	}
}

func TestStackServicesBindingsDisposeBeforeClose(t *testing.T) {
	var svc *stackServices
	var pref *ui.Signal[bool]
	var qRes *query.Result[string]
	invoked := 0

	tester := ui.NewTesterWith(func() {
		svc = newStackServices(stackServicesOptions{memoryPrefs: true})
		svc.queries.SetData(stackProbeQuery, "seed", "ok")
		qRes = query.UseKey(svc.queries, stackProbeQuery, "seed")
		pref = db.Persist(svc.prefs, "gallery.test.dark", false)
		ui.OnCleanup(svc.actions.Register(action.Spec{
			ID:    "gallery.test.ping",
			Label: "Ping",
			Run:   func(action.ExecContext) { invoked++ },
		}))
	}, 320, 240, ui.TesterOptions{ReduceMotion: true})

	tester.Frame()
	if got := qRes.Data(); got != "ok" {
		tester.Close()
		t.Fatalf("expected seeded query data %q, got %q", "ok", got)
	}
	pref.Set(true)
	if !svc.actions.Invoke("gallery.test.ping", action.SourceAPI) || invoked != 1 {
		tester.Close()
		t.Fatalf("expected action invocation count 1, got %d", invoked)
	}
	tester.Frame()

	tester.Close()
	if !svc.closed {
		t.Fatal("expected stackServices to be closed after unmount")
	}
	assertCleanDiagnostics(t, tester)
}
