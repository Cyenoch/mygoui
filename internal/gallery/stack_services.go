package gallery

import (
	"context"
	"sync"

	"github.com/Cyenoch/mygostack/action"
	"github.com/Cyenoch/mygostack/db"
	"github.com/Cyenoch/mygostack/db/persist"
	"github.com/Cyenoch/mygostack/query"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

var (
	activeStackMu    sync.RWMutex
	activeStackByWin = map[*ui.Context]*stackServices{}
)

// stackServices holds Gallery-scoped MyGo Stack instances for a mounted View.
type stackServices struct {
	win         *ui.Context
	queries     *query.Client
	actions     *action.Registry
	prefs       *db.Store
	detachQuery func()
	closed      bool
}

type stackServicesOptions struct {
	memoryPrefs bool
	prefs       *db.Store
}

func newStackServices(opts stackServicesOptions) *stackServices {
	var prefs *db.Store
	switch {
	case opts.prefs != nil:
		prefs = opts.prefs
	case opts.memoryPrefs || mygo.CurrentWindow() == nil:
		prefs = persist.OpenMemory()
	default:
		var err error
		prefs, err = persist.OpenApp("mygoui")
		if err != nil {
			prefs = persist.OpenMemory()
		}
	}

	queries := query.NewClient()
	svc := &stackServices{
		queries:     queries,
		actions:     action.NewRegistry(),
		prefs:       prefs,
		detachQuery: queries.AttachApp(),
	}
	ui.OnCleanup(svc.close)
	return svc
}

func (s *stackServices) attachWindow(win *ui.Context) {
	if s == nil || win == nil || s.closed {
		return
	}
	s.win = win
	activeStackMu.Lock()
	activeStackByWin[win] = s
	activeStackMu.Unlock()
}

func currentStackServices() *stackServices {
	win := ui.Current()
	if win == nil {
		return nil
	}
	activeStackMu.RLock()
	svc := activeStackByWin[win]
	activeStackMu.RUnlock()
	return svc
}

// viewPrefsStore returns the mounted Gallery stackServices.prefs store when available,
// or creates an ephemeral memory store scoped to the current component cleanup.
func viewPrefsStore() *db.Store {
	if svc := currentStackServices(); svc != nil && svc.prefs != nil && !svc.closed {
		return svc.prefs
	}
	local := persist.OpenMemory()
	ui.OnCleanup(func() {
		_ = local.Close(context.Background())
	})
	return local
}

func (s *stackServices) close() {
	if s == nil || s.closed {
		return
	}
	s.closed = true
	if s.win != nil {
		activeStackMu.Lock()
		if activeStackByWin[s.win] == s {
			delete(activeStackByWin, s.win)
		}
		activeStackMu.Unlock()
	}
	if s.detachQuery != nil {
		s.detachQuery()
		s.detachQuery = nil
	}
	if s.queries != nil {
		s.queries.Close()
	}
	if s.prefs != nil {
		_ = s.prefs.Close(context.Background())
	}
}
