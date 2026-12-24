package store

import (
	"strings"
	"time"

	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/metering"
)

type HomeReport struct {
	Snapshot, Day, Until, AsOf int64
	ActiveClients              int
	Today                      metering.Portfolio
	Previous                   metering.Usage
	Recent                     []insight.Event
	Launches                   []LaunchObservation
}

type LaunchObservation struct {
	Client, ID, Model, Revision, Key string
	At                               int64
}

// HomeActivity uses one watermark for rankings, chart, evidence, and activity.
// Only the newest eight events cross the bridge in full. Idle refreshes just
// check max(rowid); an explicit refresh or a day change rebuilds the summary.
func (s *Store) HomeActivity(snapshot, day int64, now time.Time) (*HomeReport, error) {
	last, err := s.ActivitySnapshot()
	q := Today(now)
	if err != nil || snapshot == last && day == q.From {
		return nil, err
	}
	r := &HomeReport{Snapshot: last, Day: q.From, Until: q.Until, AsOf: now.UnixMilli()}
	b := metering.NewPortfolio(r.Day, r.Until, "")
	// A launcher version belongs to a configuration, not a process. Find the
	// last two distinct versions observed for one client without inferring a
	// switch time or claiming that other terminals were replaced.
	latest := map[string]LaunchObservation{}
	clients := map[string]bool{}
	err = s.walkAt(Scope{From: r.Day, Until: r.AsOf + 1}, last, func(e *insight.Event) {
		b.Add(e)
		if e.Client != "" && !strings.HasPrefix(e.Client, "peer/") {
			clients[e.Client] = true
		}
		if e.LauncherRevision == "" || e.Client == "" || e.Task.ID != "" || e.OriginDevice != "" {
			return
		}
		v := LaunchObservation{Client: e.Client, ID: e.ID, Model: e.Model, Revision: e.LauncherRevision, At: e.At}
		next, ok := latest[e.Client]
		if !ok {
			v.Key = metering.ConfigurationKey(e)
			latest[e.Client] = v
		} else if next.Revision != v.Revision && (len(r.Launches) == 0 || next.At > r.Launches[0].At) {
			v.Key = metering.ConfigurationKey(e)
			r.Launches = []LaunchObservation{next, v}
		}
	})
	if err != nil {
		return nil, err
	}
	r.ActiveClients = len(clients)
	r.Today = b.Report()
	// The detailed project page remains the source for the full breakdown.
	r.Today.Projects = r.Today.Projects[:min(5, len(r.Today.Projects))]
	for k := range r.Today.Ranks {
		switch k {
		case "Client", "Target":
			r.Today.Ranks[k] = r.Today.Ranks[k][:min(5, len(r.Today.Ranks[k]))]
		default:
			delete(r.Today.Ranks, k)
		}
	}
	prior := now.AddDate(0, 0, -1)
	err = s.walkAt(Scope{From: Today(prior).From, Until: prior.UnixMilli() + 1}, last, r.Previous.Observe)
	if err != nil {
		return nil, err
	}
	r.Recent, err = s.Recent(8, last)
	return r, err
}
