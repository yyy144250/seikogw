package store

import (
	"fmt"
	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/metering"
	"time"
)

type Alert struct {
	Key, Category, Title, Model, Purpose, Request string
	At                                            int64
	Count                                         int
}
type AlertPage struct {
	Snapshot, Expires int64
	Items             []Alert
}

// Alerts uses a bounded slice of the time index. An unchanged watermark
// permits reuse until the first observation leaves the rolling window.
func (s *Store) Alerts(snapshot int64, now time.Time) (*AlertPage, error) {
	end, err := s.ActivitySnapshot()
	if err != nil || end == snapshot && snapshot > 0 {
		return nil, err
	}
	rows, err := s.rangeObservations(300, now.Add(-insight.BurstWindow).UnixMilli(), now.UnixMilli()+1, end, 0)
	if err != nil {
		return nil, err
	}
	out := &AlertPage{Snapshot: end, Items: []Alert{}}
	covered := map[string]bool{}
	indices := map[string]int{}
	var b insight.Bursts
	for i := range rows {
		e := &rows[i]
		if !outlet(e) {
			continue
		}
		expires := e.At + insight.BurstWindow.Milliseconds() + 1
		if out.Expires == 0 || expires < out.Expires {
			out.Expires = expires
		}
		b.Observe(e)
		kind := e.Incident()
		category := ""
		switch kind {
		case "授权失败":
			category = "auth"
		case "上游限流或额度", "本机预算或请求限制":
			category = "limit"
		case "推理档位变化", "工具能力受限", "返回模型标识变化":
			category = "change"
		}
		if category == "" {
			continue
		}
		covered[e.ID] = true
		key := insight.Fingerprint(fmt.Sprintf("%q|%q|%q|%q|%q|%q", e.ProjectID, e.AccountRef, insight.SessionScope(e), metering.ConfigurationKey(e), kind, e.Purpose))
		if j, ok := indices[key]; ok {
			out.Items[j].Count++
			continue
		}
		indices[key] = len(out.Items)
		out.Items = append(out.Items, Alert{key, category, kind, e.Model, e.Purpose, e.ID, e.At, 1})
	}
	for _, burst := range b.Latest() {
		if covered[burst.Sample] {
			continue
		}
		key := burst.Group
		out.Items = append(out.Items, Alert{key, "burst", fmt.Sprintf("连续失败 · HTTP %d", burst.Status), burst.Model, burst.Purpose, burst.Sample, burst.Last, burst.Count})
	}
	return out, nil
}
