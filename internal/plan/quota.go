package plan

import (
	"context"
	"github.com/yyy144250/seikogw/internal/localfile"
	"math"
	"net/http"
	"strconv"
	"time"
)

type Window struct {
	Observed int64
	Used     float64
	Minutes  int
	Reset    int64
}
type Sample struct {
	At                 int64
	Primary, Secondary *Window
}

func window(h http.Header, p string) *Window {
	used, err := strconv.ParseFloat(h.Get(p+"-used-percent"), 64)
	if err != nil || math.IsNaN(used) || used < 0 || used > 100 {
		return nil
	}
	mins, _ := strconv.Atoi(h.Get(p + "-window-minutes"))
	reset, _ := strconv.ParseInt(h.Get(p+"-reset-at"), 10, 64)
	return &Window{Used: used, Minutes: mins, Reset: reset}
}

type samples map[string][]Sample

func (d Driver) ObserveResponse(h http.Header) {
	v := Sample{time.Now().Unix(), window(h, "x-codex-primary"), window(h, "x-codex-secondary")}
	if v.Primary == nil && v.Secondary == nil {
		return
	}
	s := d.Store
	s.mu.Lock()
	defer s.mu.Unlock()
	history := samples{}
	path := s.Path + ".quota.json"
	if localfile.Read(path, &history) != nil || history == nil {
		return
	}
	a := history[d.ID]
	var prev Sample
	if len(a) > 0 {
		prev = a[len(a)-1]
	}
	// Preserve a live window without attributing it to the new observation.
	merge := func(current, old *Window) *Window {
		if current != nil {
			current.Observed = v.At
			return current
		}
		if old == nil || old.Reset <= v.At {
			return nil
		}
		copy := *old
		if copy.Observed == 0 {
			copy.Observed = prev.At
		}
		return &copy
	}
	v.Primary = merge(v.Primary, prev.Primary)
	v.Secondary = merge(v.Secondary, prev.Secondary)
	if n := len(a); n > 0 && v.At-a[n-1].At < 60 {
		a = a[:n-1]
	}
	a = append(a, v)
	s.blocked.Store(d.ID, v.until())
	if len(a) > 720 {
		a = a[len(a)-720:]
	}
	history[d.ID] = a
	_ = localfile.Write(path, history)
}
func (s *Store) History(id string) ([]Sample, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, e := s.load()
	if e != nil {
		return nil, e
	}
	if v.find(id) == nil {
		return nil, denied
	}
	var history samples
	e = localfile.Read(s.Path+".quota.json", &history)
	return history[id], e
}
func (d Driver) Quota(ctx context.Context) ([]Sample, error) {
	if _, e := d.Models(ctx); e != nil {
		return nil, e
	}
	return d.Store.History(d.ID)
}

func (v Sample) until() int64 {
	var end int64
	for _, w := range []*Window{v.Primary, v.Secondary} {
		if w != nil && w.Used >= 100 {
			end = max(end, w.Reset)
		}
	}
	return end
}

// Load once outside the request pool lock. All clients observe new samples.
func (d Driver) LoadQuota() {
	if _, ok := d.Store.blocked.Load(d.ID); ok {
		return
	}
	h, e := d.Store.History(d.ID)
	if e != nil {
		return
	}
	var end int64
	if len(h) > 0 {
		end = h[len(h)-1].until()
	}
	d.Store.blocked.LoadOrStore(d.ID, end)
}
func (d Driver) QuotaUntil() time.Time {
	v, _ := d.Store.blocked.Load(d.ID)
	end, _ := v.(int64)
	return time.Unix(end, 0)
}
