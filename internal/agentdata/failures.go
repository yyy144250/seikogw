package agentdata

import (
	"context"
	"crypto/rand"
	"time"

	"github.com/yyy144250/seikogw/internal/metering"
	"github.com/yyy144250/seikogw/internal/store"
)

type Failure struct {
	Ref      string    `json:"ref"`
	At       time.Time `json:"at"`
	Status   int       `json:"gateway_status,omitempty"`
	Code     string    `json:"diagnostic_code,omitempty"`
	Upstream int       `json:"confirmed_upstream_status,omitempty"`
	Line     int       `json:"line_number_in_sample,omitempty"`
}

type Failures struct {
	Window
	Count int       `json:"failure_count"`
	Rows  []Failure `json:"latest_twelve_failures"`
}

func (r *Reader) Failures(ctx context.Context, now time.Time) (Failures, error) {
	from := now.Add(-24 * time.Hour).UnixMilli()
	p, err := r.db.ActivityContext(ctx, store.ActivityQuery{Outlet: true, From: from, Until: now.UnixMilli() + 1, Outcome: "failure", Limit: 12})
	if err != nil {
		return Failures{}, err
	}
	out := Failures{window(from, now), p.Count, []Failure{}}
	r.failures = map[string]reference{}
	lines := map[string]int{}
	for _, e := range p.Rows {
		f := Failure{Ref: "f_" + rand.Text(), At: time.UnixMilli(e.At).In(now.Location()), Upstream: e.FinalHTTP()}
		if e.Status >= 100 && e.Status <= 599 {
			f.Status = e.Status
		}
		if e.Problem != nil {
			f.Code = e.Problem.Code
		} // Explain resolves only closed findings.
		if e.Provider != 0 && e.AccountRef != "" {
			key := metering.LineKey(&e)
			if lines[key] == 0 {
				lines[key] = len(lines) + 1
			}
			f.Line = lines[key]
		}
		r.failures[f.Ref] = reference{e.ID, p.Snapshot, out.AsOf}
		out.Rows = append(out.Rows, f)
	}
	return out, nil
}

type Progress struct {
	Ref          string    `json:"ref"`
	AsOf         time.Time `json:"as_of"`
	SessionFound bool      `json:"session_found"`
	Evidence     *Evidence `json:"same_session_after_failure,omitempty"`
}

type Evidence struct {
	Ordinary    int `json:"ordinary_calls"`
	Replies     int `json:"ordinary_replies"`
	Tools       int `json:"ordinary_tool_proposals"`
	Failed      int `json:"ordinary_failures"`
	Canceled    int `json:"ordinary_canceled"`
	Unconfirmed int `json:"ordinary_unconfirmed"`
	Auxiliary   int `json:"auxiliary_calls"`
	Unknown     int `json:"unknown_purpose_calls"`
	Overlap     int `json:"excluded_overlapping_calls"`
}

func (r *Reader) Progress(ref string) (Progress, error) {
	link, ok := r.failures[ref]
	if !ok {
		return Progress{}, ErrReference
	}
	p, err := r.db.SessionProgressThrough(link.key, link.snapshot, link.asOf.UnixMilli())
	if err != nil {
		return Progress{}, err
	}
	out := Progress{Ref: ref, AsOf: link.asOf, SessionFound: p.Session != ""}
	if out.SessionFound {
		a := p.Activity
		out.Evidence = &Evidence{a.Ordinary, a.Replies, a.Tools, a.Failures, a.Canceled, a.Unconfirmed, a.Auxiliary, a.Unknown, a.Overlapping}
	}
	return out, nil
}
