package headless

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo"
)

type fakeNotificationBackend struct {
	supported bool
	err       error
	shown     []mygo.NotificationOptions
	closed    []string
	cleared   int
}

func (f *fakeNotificationBackend) Supported() bool { return f.supported }
func (f *fakeNotificationBackend) Show(opts mygo.NotificationOptions) (func(), error) {
	if f.err != nil {
		return nil, f.err
	}
	f.shown = append(f.shown, opts)
	id := opts.ID
	return func() { f.closed = append(f.closed, id) }, nil
}
func (f *fakeNotificationBackend) ClearAll() { f.cleared++ }

func TestSystemNotifierForegroundPoliciesAndFallback(t *testing.T) {
	if (MyGoNotificationBackend{}).Supported() {
		t.Fatal("MyGoNotificationBackend.Supported must return false before App is ready")
	}

	now := time.Unix(1000, 0)
	fg := true
	var fallbacks []mygo.NotificationOptions
	backend := &fakeNotificationBackend{supported: true}

	n := NewSystemNotifier(SystemNotifierOptions{
		Backend:          backend,
		IsForeground:     func() bool { return fg },
		ForegroundPolicy: ForegroundPassive,
		Cooldown:         10 * time.Second,
		Now:              func() time.Time { return now },
		Fallback:         func(opts mygo.NotificationOptions, _ error) { fallbacks = append(fallbacks, opts) },
		StickyDenied:     true,
	})

	// Foreground active notification downgrades to passive.
	outcome, err := n.Notify(mygo.NotificationOptions{ID: "m1", Group: "chat", Title: "Hi"})
	if err != nil || outcome != NotifySentPassive || backend.shown[0].Level != mygo.NotificationPassive {
		t.Fatalf("expected passive downgrade, got outcome=%v err=%v shown=%+v", outcome, err, backend.shown)
	}

	// Same group inside cooldown is throttled.
	now = now.Add(5 * time.Second)
	outcome, err = n.Notify(mygo.NotificationOptions{ID: "m2", Group: "chat", Title: "Hi again"})
	if err != nil || outcome != NotifyThrottled || len(backend.shown) != 1 {
		t.Fatalf("expected throttled notification, got outcome=%v err=%v len=%d", outcome, err, len(backend.shown))
	}

	// After cooldown, background notification sends active.
	now = now.Add(6 * time.Second)
	fg = false
	outcome, err = n.Notify(mygo.NotificationOptions{ID: "m2", Group: "chat", Title: "Hi again"})
	if err != nil || outcome != NotifySent || backend.shown[1].Level != mygo.NotificationActive {
		t.Fatalf("expected active send after cooldown, got outcome=%v err=%v", outcome, err)
	}

	// Permission denial routes to fallback and sticks until reset.
	backend.err = mygo.ErrNotificationsDenied
	now = now.Add(20 * time.Second)
	outcome, err = n.Notify(mygo.NotificationOptions{ID: "m3", Title: "Denied"})
	if outcome != NotifyFallback || !errors.Is(err, mygo.ErrNotificationsDenied) || len(fallbacks) != 1 {
		t.Fatalf("expected fallback on denied, got outcome=%v err=%v fallbacks=%d", outcome, err, len(fallbacks))
	}
	backend.err = nil
	outcome, err = n.Notify(mygo.NotificationOptions{ID: "m4", Title: "Still sticky"})
	if outcome != NotifyFallback || !errors.Is(err, mygo.ErrNotificationsDenied) || len(backend.shown) != 2 {
		t.Fatalf("expected sticky denial to skip backend, got outcome=%v err=%v shown=%d", outcome, err, len(backend.shown))
	}
	n.ResetPermissionDenied()
	outcome, err = n.Notify(mygo.NotificationOptions{ID: "m5", Title: "Allowed now"})
	if err != nil || outcome != NotifySent || len(backend.shown) != 3 {
		t.Fatalf("expected send after ResetPermissionDenied, got outcome=%v err=%v shown=%d", outcome, err, len(backend.shown))
	}

	// Unsupported backend routes straight to fallback.
	backend.supported = false
	outcome, err = n.Notify(mygo.NotificationOptions{ID: "m6", Title: "Unpackaged"})
	if err != nil || outcome != NotifyFallback || len(fallbacks) != 3 {
		t.Fatalf("expected fallback on unsupported backend, got outcome=%v err=%v fallbacks=%d", outcome, err, len(fallbacks))
	}

	// Close & ClearAll forward to tracked closers and backend.
	n.Close("m1")
	n.ClearAll()
	if len(backend.closed) != 1 || backend.closed[0] != "m1" || backend.cleared != 1 {
		t.Fatalf("unexpected close/clear calls: closed=%v cleared=%d", backend.closed, backend.cleared)
	}
}

func TestSystemNotifierClickRouting(t *testing.T) {
	n := NewSystemNotifier(SystemNotifierOptions{Backend: &fakeNotificationBackend{}})
	var hits []string
	n.OnClick("exact-1", func() { hits = append(hits, "exact") })
	n.OnClickPrefix("chat:", func(id string) { hits = append(hits, "short:"+id) })
	n.OnClickPrefix("chat:dm:", func(id string) { hits = append(hits, "long:"+id) })
	n.OnDefaultClick(func(id string) { hits = append(hits, "default:"+id) })

	if !n.HandleClick("exact-1") || !n.HandleClick("chat:dm:42") || !n.HandleClick("chat:room:1") || !n.HandleClick("other") {
		t.Fatal("expected all clicks to match a handler")
	}
	want := []string{"exact", "long:chat:dm:42", "short:chat:room:1", "default:other"}
	for i := range want {
		if hits[i] != want[i] {
			t.Fatalf("hit %d mismatch: got %v, want %v", i, hits, want)
		}
	}

	n.OnDefaultClick(nil)
	if n.HandleClick("unmatched") {
		t.Fatal("expected unmatched click to return false")
	}
}

type waitingNotifications struct {
	fakeNotificationBackend
	started chan struct{}
	resume  chan struct{}
}

func (b *waitingNotifications) Show(opts mygo.NotificationOptions) (func(), error) {
	b.started <- struct{}{}
	<-b.resume
	return b.fakeNotificationBackend.Show(opts)
}

func TestSystemNotifierPendingDelivery(t *testing.T) {
	for _, action := range []string{"close", "clear", "deliver"} {
		t.Run(action, func(t *testing.T) {
			backend := &waitingNotifications{started: make(chan struct{}, 2), resume: make(chan struct{})}
			backend.supported = true
			now := time.Unix(100, 0)
			n := NewSystemNotifier(SystemNotifierOptions{
				Backend: backend, Cooldown: time.Minute, Now: func() time.Time { return now },
			})
			opts := mygo.NotificationOptions{ID: "one", Group: "chat"}
			done := make(chan struct{})
			go func() {
				defer close(done)
				n.Notify(opts)
			}()
			<-backend.started
			now = now.Add(2 * time.Minute)
			if got, _ := n.Notify(mygo.NotificationOptions{ID: "two", Group: "chat"}); got != NotifyThrottled {
				t.Fatal("same group sent while permission was pending")
			}
			switch action {
			case "close":
				n.Close(opts.ID)
			case "clear":
				n.ClearAll()
			}
			close(backend.resume)
			<-done
			if action == "deliver" {
				if got, _ := n.Notify(opts); got != NotifyThrottled {
					t.Fatal("cooldown began before delivery")
				}
			} else if len(backend.closed) != 1 {
				t.Fatal("late notification survived dismissal")
			}
			n.Close(opts.ID)
			if len(backend.closed) != 1 {
				t.Fatal("incorrect notification lifetime")
			}
		})
	}
}

func TestSystemNotifierDismissPendingDenial(t *testing.T) {
	for _, clearAll := range []bool{false, true} {
		backend := &waitingNotifications{started: make(chan struct{}, 1), resume: make(chan struct{})}
		backend.supported = true
		backend.err = mygo.ErrNotificationsDenied
		fallbacks := 0
		n := NewSystemNotifier(SystemNotifierOptions{
			Backend: backend, StickyDenied: true, Cooldown: time.Minute,
			Fallback: func(mygo.NotificationOptions, error) { fallbacks++ },
		})
		opts := mygo.NotificationOptions{ID: "pending"}
		done := make(chan NotifyOutcome)
		go func() { outcome, _ := n.Notify(opts); done <- outcome }()
		<-backend.started
		if clearAll {
			n.ClearAll()
		} else {
			n.Close(opts.ID)
		}
		close(backend.resume)
		if got := <-done; got != NotifySuppressed || fallbacks != 0 {
			t.Fatalf("clearAll=%v outcome=%v fallbacks=%d", clearAll, got, fallbacks)
		}
		backend.err = nil
		if got, err := n.Notify(opts); got != NotifySent || err != nil {
			t.Fatalf("dismissed denial affected next send: %v %v", got, err)
		}
	}
}

type authorizingBackend struct {
	fakeNotificationBackend
	started chan struct{}
}

func (b *authorizingBackend) ShowContext(ctx context.Context, _ mygo.NotificationOptions) (func(), error) {
	b.started <- struct{}{}
	<-ctx.Done()
	return nil, ctx.Err()
}

func TestSystemNotifierCancelsAuthorization(t *testing.T) {
	for _, clearAll := range []bool{false, true} {
		backend := &authorizingBackend{started: make(chan struct{})}
		backend.supported = true
		n := NewSystemNotifier(SystemNotifierOptions{Backend: backend})
		done := make(chan NotifyOutcome, 1)
		go func() { outcome, _ := n.Notify(mygo.NotificationOptions{ID: "auth"}); done <- outcome }()
		select {
		case <-backend.started:
		case <-done:
			t.Fatal("bypassed ShowContext")
		}
		if clearAll {
			n.ClearAll()
		} else {
			n.Close("auth")
		}
		select {
		case got := <-done:
			if got != NotifySuppressed {
				t.Fatalf("outcome=%v", got)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("authorization still waiting")
		}
	}
}

func TestSystemNotifierFallbackCanResetPermissionAndResend(t *testing.T) {
	backend := &fakeNotificationBackend{supported: true, err: mygo.ErrNotificationsDenied}
	var n *SystemNotifier
	n = NewSystemNotifier(SystemNotifierOptions{
		Backend: backend, StickyDenied: true,
		Fallback: func(opts mygo.NotificationOptions, _ error) {
			n.ResetPermissionDenied()
			backend.err = nil
			if got, err := n.Notify(opts); got != NotifySent || err != nil {
				t.Fatalf("resend inside fallback: %v %v", got, err)
			}
		},
	})
	if got, err := n.Notify(mygo.NotificationOptions{ID: "retry"}); got != NotifyFallback || !errors.Is(err, mygo.ErrNotificationsDenied) {
		t.Fatalf("fallback: %v %v", got, err)
	}
	n.Close("retry")
	if !slices.Equal(backend.closed, []string{"retry"}) {
		t.Fatalf("closed %v", backend.closed)
	}
}
