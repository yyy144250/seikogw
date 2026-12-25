package main

import (
	"errors"
	"slices"
	"time"

	"github.com/yyy144250/seikogw/internal/brief"
	"github.com/yyy144250/seikogw/internal/metering"
	"github.com/yyy144250/seikogw/internal/store"
)

var errBrief = errors.New("缺少可核查的记录，请返回原页面并刷新")

// AnalysisPreview reads the selected snapshot, never a frontend-supplied event.
func (d *Desktop) AnalysisPreview(s brief.Source, opts brief.Options) (brief.Preview, error) {
	db, err := openStore()
	if err != nil {
		return brief.Preview{}, errBrief
	}
	defer db.Close()
	p, err := readBrief(db, s, opts)
	if err != nil {
		return brief.Preview{}, errBrief
	}
	return p, nil
}

func readBrief(db *store.Store, s brief.Source, opts brief.Options) (brief.Preview, error) {
	watermark, err := db.ActivitySnapshot()
	if err != nil || s.Snapshot < 0 || s.Snapshot > watermark || (s.Kind != "request" && s.Snapshot == 0) {
		return brief.Preview{}, errBrief
	}
	if s.Snapshot == 0 {
		s.Snapshot = watermark
	}
	if len(s.IDs) > 0 {
		return readSessionBriefs(db, s, opts)
	}
	b, err := brief.New(s.Kind, opts)
	if err != nil {
		return brief.Preview{}, err
	}
	var ids []string
	switch s.Kind {
	case "request":
		if s.ID == "" {
			return brief.Preview{}, errBrief
		}
		ids = []string{s.ID}
	case "daily":
		if s.From <= 0 || s.Until <= s.From {
			return brief.Preview{}, errBrief
		}
		r, err := db.DailySpend(time.UnixMilli(s.Until-1), s.Snapshot)
		if err != nil || r.Day != s.From || r.Totals.Requests == 0 {
			return brief.Preview{}, errBrief
		}
		b.Daily(r.Totals, r.Unassigned.Totals, r.Categories, r.Sessions.Tokens, r.Purposes.Tokens)
		add := func(id string) {
			if id != "" && !slices.Contains(ids, id) {
				ids = append(ids, id)
			}
		}
		for _, g := range r.Categories {
			if g.Kind == "failure" || g.Kind == "auxiliary" {
				add(g.PeakID)
			}
		}
		add(r.Unassigned.PeakID)
		for _, g := range r.Sessions.Tokens[:min(3, len(r.Sessions.Tokens))] {
			add(g.PeakID)
		}
	case "session":
		r, err := db.SessionReview(s.ID, s.Snapshot)
		if err != nil {
			return brief.Preview{}, err
		}
		b.Session(r.Totals, r.Attempts, r.Failures, r.Unconfirmed, r.Canceled)
		b.Billing(r.Billing)
		for _, axis := range []string{"purpose:tokens", "model:tokens"} {
			groups := r.Groups[axis]
			b.Omit(max(0, len(groups)-3))
			for _, g := range groups[:min(3, len(groups))] {
				b.Group(axis == "model:tokens", g.Key, g.Other, g.Totals)
			}
		}
		if r.PeakID != "" {
			ids = append(ids, r.PeakID)
		}
		for _, f := range r.Findings {
			for _, id := range []string{f.ID, f.PreviousID} {
				if id != "" && !slices.Contains(ids, id) {
					ids = append(ids, id)
				}
			}
		}
	case "quality":
		q := metering.QualityQuery{SingleAccount: s.SingleAccount, From: s.From, Until: s.Until, Snapshot: s.Snapshot, Provider: s.Provider, Model: s.Model, SourceKind: s.SourceKind, AccountRef: s.Account}
		r, err := db.QualityReview(q)
		if err != nil || r.Current.Requests+r.Previous.Requests == 0 {
			return brief.Preview{}, errBrief
		}
		b.Quality(s.Until-s.From, r.Common, r.Verdict)
		for i, p := range []metering.QualityPeriod{r.Current, r.Previous} {
			b.Period(i == 1, p.Requests, p.Success, p.Matched, p.MatchedSuccess, p.Excluded, p.Unknown, p.Unverified, p.Adjusted, r.Common > 0 && r.Verdict != "insufficient")
		}
		b.Comparison(r)
		ids = r.Samples
	}
	if opts.Samples || s.Kind == "request" {
		if len(ids) > brief.MaxSamples {
			b.Omit(len(ids) - brief.MaxSamples)
			ids = ids[:brief.MaxSamples]
		}
		events, err := db.Evidence(ids, s.Snapshot)
		if err != nil {
			return brief.Preview{}, err
		}
		for _, e := range events {
			b.Request(e)
			if opts.Related {
				c, err := db.RequestContext(&e, s.Snapshot)
				if err != nil {
					return brief.Preview{}, err
				}
				b.Related(&e, c)
			}
		}
	}
	p, err := b.Finish()
	if opts.Related {
		p.Snapshot = s.Snapshot
	}
	return p, err
}
