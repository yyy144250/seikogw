package main

import (
	"slices"

	"github.com/yyy144250/seikogw/internal/brief"
	"github.com/yyy144250/seikogw/internal/store"
)

// At one snapshot each request has at most one session (explicit anchor or
// unique parent chain). Reject duplicate anchors before adding any totals.
func readSessionBriefs(db *store.Store, s brief.Source, opts brief.Options) (brief.Preview, error) {
	if s.Kind != "session" || s.ID != "" || len(s.IDs) < 2 || len(s.IDs) > brief.MaxSessions {
		return brief.Preview{}, errBrief
	}
	for i, id := range s.IDs {
		if id == "" || slices.Contains(s.IDs[:i], id) {
			return brief.Preview{}, errBrief
		}
	}
	b, err := brief.New("sessions", opts)
	if err != nil {
		return brief.Preview{}, err
	}
	rows := make([]brief.SessionStats, len(s.IDs))
	var samples []string
	for i, key := range s.IDs {
		r, err := db.SessionReview(key, s.Snapshot)
		if err != nil {
			return brief.Preview{}, err
		}
		row := brief.SessionStats{
			Totals: r.Totals, Cache: r.Billing.Cache,
			Failures: r.Failures, Unconfirmed: r.Unconfirmed, Canceled: r.Canceled,
		}
		if groups := r.Groups["purpose:tokens"]; len(groups) > 0 {
			row.Purpose = groups[0].Key
			row.PurposeTokens = groups[0].Totals.Input + groups[0].Totals.Output
		}
		if groups := r.Groups["model:tokens"]; len(groups) > 0 {
			row.Model = groups[0].Key
			row.ModelTokens = groups[0].Totals.Input + groups[0].Totals.Output
		}
		rows[i] = row
		if opts.Samples {
			id := r.PeakID
			if id == "" {
				// Without token reports there is no measured peak. Use the
				// latest member of this snapshot as an unlabeled example.
				calls, err := db.SessionCalls(key, s.Snapshot, 0)
				if err != nil || len(calls) == 0 {
					return brief.Preview{}, errBrief
				}
				id = calls[0].ID
			}
			samples = append(samples, id)
		}
	}
	b.Sessions(rows)
	events, err := db.Evidence(samples, s.Snapshot)
	if err != nil {
		return brief.Preview{}, err
	}
	for i, event := range events {
		b.SessionSample(i+1, event)
	}
	p, err := b.Finish()
	// Optional samples may be trimmed at the byte limit. Never silently
	// compare a subset of the selected sessions or drop the overall total.
	if err != nil || len(p.Keys) < len(rows)+1 {
		return brief.Preview{}, errBrief
	}
	return p, nil
}
