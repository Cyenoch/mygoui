package gallery

import (
	"context"

	"github.com/Cyenoch/mygostack/action"
	"github.com/Cyenoch/mygostack/db"
	"github.com/Cyenoch/mygostack/db/persist"
	"github.com/Cyenoch/mygostack/query"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// stackServices holds Gallery-scoped MyGo Stack instances for a mounted View.
type stackServices struct {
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

func (s *stackServices) close() {
	if s == nil || s.closed {
		return
	}
	s.closed = true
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
