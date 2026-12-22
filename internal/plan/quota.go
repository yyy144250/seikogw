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
	Used    float64
	Minutes int
	Reset   int64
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
	return &Window{used, mins, reset}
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
	if n := len(a); n > 0 && v.At-a[n-1].At < 60 {
		a = a[:n-1]
	}
	a = append(a, v)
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
