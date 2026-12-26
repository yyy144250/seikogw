// Package agentdata projects persisted gateway observations onto a small,
// read-only vocabulary. Never serialize a store, event or metering struct.
package agentdata

import (
	"time"

	"github.com/yyy144250/seikogw/internal/metering"
	"github.com/yyy144250/seikogw/internal/store"
)

// Reader belongs to one serial connection with a fixed permission set.
type Reader struct {
	db       *store.Store
	amounts  bool
	sessions map[string]reference
	failures map[string]reference
}

func New(db *store.Store, amounts bool) *Reader {
	return &Reader{db: db, amounts: amounts}
}

type Usage struct {
	Requests     int64    `json:"requests"`
	Metered      int64    `json:"metered_requests"`
	Unmetered    int64    `json:"unmetered_requests"`
	Input        *int64   `json:"input_tokens,omitempty"`
	Output       *int64   `json:"output_tokens,omitempty"`
	CacheSamples int64    `json:"cache_read_samples"`
	Cached       *int64   `json:"cached_input_tokens,omitempty"`
	Subscription int64    `json:"subscription_requests"`
	Priced       int64    `json:"priced_requests"`
	USD          *float64 `json:"estimated_usd_priced_only,omitempty"`
}

func (r *Reader) usage(t metering.Totals) Usage {
	u := Usage{Requests: t.Requests, Metered: t.Known, Unmetered: t.Requests - t.Known, CacheSamples: t.ReadReported, Subscription: t.Subscription, Priced: t.Priced}
	if t.Known > 0 {
		u.Input = &t.Input
		u.Output = &t.Output
	}
	if t.ReadReported > 0 {
		u.Cached = &t.Cached
	}
	if r.amounts && t.Priced > 0 {
		u.USD = &t.Cost
	}
	return u
}

type Breakdown map[string]Usage

func (r *Reader) categories(rows []metering.Spend) Breakdown {
	out := Breakdown{}
	for _, row := range rows {
		switch row.Kind {
		case "failure", "canceled", "ordinary", "auxiliary", "unknown":
			out[row.Kind] = r.usage(row.Totals)
		}
	}
	return out
}

type Window struct {
	Source string    `json:"source"`
	From   time.Time `json:"from"`
	AsOf   time.Time `json:"as_of"`
}

func window(from int64, now time.Time) Window {
	return Window{"persisted_gateway_outlet", time.UnixMilli(from).In(now.Location()), now.Truncate(time.Millisecond)}
}

type Daily struct {
	Window
	Total      Usage     `json:"total"`
	Unassigned Usage     `json:"without_session"`
	Categories Breakdown `json:"mutually_exclusive_categories"`
}

func (r *Reader) daily(now time.Time) (store.DailySpend, error) {
	snap, err := r.db.ActivitySnapshot()
	if err != nil {
		return store.DailySpend{}, err
	}
	return r.db.DailySpend(now, snap)
}

func (r *Reader) Today(now time.Time) (Daily, error) {
	d, err := r.daily(now)
	if err != nil {
		return Daily{}, err
	}
	return Daily{window(d.Day, now), r.usage(d.Totals), r.usage(d.Unassigned.Totals), r.categories(d.Categories)}, nil
}
