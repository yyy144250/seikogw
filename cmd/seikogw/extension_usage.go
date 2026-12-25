package main

import (
	"context"
	"errors"
	"time"

	"github.com/yyy144250/seikogw/internal/extensionbridge"
	"github.com/yyy144250/seikogw/internal/store"
)

// Never let a page choose an arbitrary time or correlation filter. Use the
// desktop's local calendar, outlet scope and persisted outcome semantics.
func extensionUsage(ctx context.Context, period string) (extensionbridge.Summary, error) {
	var x extensionbridge.Summary
	days := map[string]int{"today": 1, "7d": 7, "30d": 30}[period]
	if days == 0 {
		return x, errors.New("无效的时间范围")
	}
	if err := ctx.Err(); err != nil {
		return x, err
	}
	now := time.Now()
	q := store.Today(now.AddDate(0, 0, 1-days))
	q.Until = now.UnixMilli() + 1
	q.Outlet = true
	q.Limit = 1
	db, err := openStore()
	if err != nil {
		return x, err
	}
	defer db.Close()
	p, err := db.ActivityContext(ctx, q)
	if err != nil {
		return x, err
	}
	t := p.Totals
	x = extensionbridge.Summary{Period: period, From: q.From, Until: q.Until,
		Requests: p.Count, Success: p.Successful, Failed: p.Failures, Canceled: p.Canceled, Unconfirmed: p.Unconfirmed,
		Known: int(t.Known), CacheReported: int(t.ReadReported), Subscription: int(t.Subscription), Priced: int(t.Priced)}
	if t.Known > 0 {
		x.Input = &t.Input
		x.Output = &t.Output
	}
	if t.ReadReported > 0 {
		x.Cached = &t.Cached
	}
	// The bridge checks cost permission at delivery time.
	if t.Priced > 0 {
		x.CostUSD = &t.Cost
	}
	return x, nil
}
