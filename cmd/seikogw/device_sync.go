package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"net/http"
	"time"

	"github.com/yyy144250/seikogw/internal/deviceusage"
	"github.com/yyy144250/seikogw/internal/peer"
)

type cachedUsage struct {
	snapshot deviceusage.Snapshot
	at       int64
}
type SourceStatus struct {
	Exit, Problem string
	Updated       int64
}
type DeviceReport struct {
	Report  OfflineReport
	Sources map[string]SourceStatus
}

func fetchDay(ctx context.Context, l *peer.Link, day string) (deviceusage.Snapshot, string) {
	var s deviceusage.Snapshot
	r, e := l.Do(ctx, http.MethodGet, "/usage?day="+day, nil)
	if e != nil {
		return s, "无法连接"
	}
	defer r.Body.Close()
	if r.StatusCode == 401 || r.StatusCode == 403 {
		return s, "授权已失效"
	}
	if r.StatusCode != 200 {
		return s, "对方暂时无法提供数据"
	}
	data, e := io.ReadAll(io.LimitReader(r.Body, (1<<20)+1))
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if e != nil || len(data) > 1<<20 || !json.Valid(data) || dec.Decode(&s) != nil {
		return s, "摘要格式错误"
	}
	if _, e = (deviceusage.Day{}).Merge(day, s); e != nil {
		return s, "摘要校验失败"
	}
	return s, ""
}

// SyncUsage fetches only the selected UTC day. Do not hold the hub lock
// during I/O, so forgetting a peer also discards its in-flight response.
func (d *Desktop) SyncUsage(day string) (DeviceReport, error) {
	h := &d.devices
	var out DeviceReport
	if !h.pull.TryLock() {
		return out, errors.New("上次同步尚未完成，请稍后刷新")
	}
	defer h.pull.Unlock()
	local, e := d.OfflineUsage(day, nil)
	if e != nil {
		return out, e
	}
	out.Report = local
	out.Sources = map[string]SourceStatus{}
	h.mu.Lock()
	links := maps.Clone(h.links)
	for id, l := range links {
		if !l.Grant.Scope.Usage {
			delete(links, id)
		}
	}
	h.mu.Unlock()
	type result struct {
		id      string
		data    deviceusage.Snapshot
		problem string
	}
	results := make(chan result, len(links))
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	for id, l := range links {
		go func() {
			s, p := fetchDay(ctx, l, day)
			results <- result{id, s, p}
		}()
	}
	fetched := make([]result, 0, len(links))
	for range links {
		fetched = append(fetched, <-results)
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.cache == nil {
		h.cache = map[string]map[string]cachedUsage{}
	}
	merged := deviceusage.Day{}
	for _, r := range fetched {
		if h.links[r.id] != links[r.id] {
			continue
		}
		days := h.cache[r.id]
		if days == nil {
			days = map[string]cachedUsage{}
			h.cache[r.id] = days
		}
		old := days[day]
		for _, v := range days {
			if r.problem == "" && v.snapshot.Exit != r.data.Exit {
				r.problem = "设备编号已变化，请重新配对"
			}
			break
		}
		if r.problem == "" {
			switch {
			case r.data.Exit == local.Local:
				r.problem = "本机摘要已计入"

			case old.snapshot.Day == day && r.data.Revision < old.snapshot.Revision:
				r.problem = "收到旧版本"
			default:
				old = cachedUsage{r.data, time.Now().UnixMilli()}
				days[day] = old
				if len(days) > 8 {
					oldest := ""
					for k, v := range days {
						if k != day && (oldest == "" || v.at < days[oldest].at) {
							oldest = k
						}
					}
					delete(days, oldest)
				}
			}
		}
		status := SourceStatus{Problem: r.problem}
		if old.snapshot.Day == day {
			status.Exit = old.snapshot.Exit
			status.Updated = old.at
			if _, e = merged.Merge(day, old.snapshot); e != nil {
				return DeviceReport{}, e
			}
		}
		out.Sources[r.id] = status
	}
	for id, v := range merged.Report(true) {
		total := out.Report.Origins[id]
		total.Add(v)
		out.Report.Origins[id] = total
	}
	for id, v := range merged.Report(false) {
		out.Report.Exits[id] = v
		out.Report.Total.Add(v)
	}
	return out, nil
}

// Backfill one missing UTC day per tick. The next tick retries partial snapshots.
// Only a completed past day can be considered current.
func (d *Desktop) backfillDay(now time.Time) string {
	h := &d.devices
	h.mu.Lock()
	defer h.mu.Unlock()
	best := ""
	for i := 0; i < 7; i++ {
		n := 1 + (int(now.Unix()/45)+i)%7
		missing := 0
		date := now.UTC().AddDate(0, 0, -n).Truncate(24 * time.Hour)
		day := date.Format(time.DateOnly)
		for id, l := range h.links {
			if l.Grant.Scope.Usage && h.cache[id][day].at < date.Add(24*time.Hour).UnixMilli() {
				missing++
			}
		}
		if missing > 0 {
			best = day
			break
		}
	}
	return best
}
func (d *Desktop) backfill(ctx context.Context) {
	ticker := time.NewTicker(45 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-ticker.C:
			if day := d.backfillDay(now); day != "" {
				_, _ = d.SyncUsage(day)
			}
		}
	}
}
