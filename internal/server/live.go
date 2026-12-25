package server

import (
	"context"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/yyy144250/seikogw/internal/insight"
)

// LiveMonitor belongs to one listener. It is never reused across restarts,
// even when an old request takes longer to unwind than Shutdown allows.
type LiveMonitor struct {
	mu     sync.Mutex
	active map[string]LiveCall
	total  int
	lastID string
}

const liveLimit = 128

// Only copy small display fields. No headers, bodies or mutable event slices.
type LiveCall struct {
	ID, Purpose, Client, Model, Upstream, SourceKind, Effort, Protocol, Stage string
	Provider, At                                                              int64
	Attempts                                                                  int
	FirstMS                                                                   float64
}
type LiveSnapshot struct {
	Total  int
	Calls  []LiveCall
	LastID string // finished, but not necessarily written to the async journal yet
}
type liveKey struct{}

func (m *LiveMonitor) Handler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), liveKey{}, m)))
	})
}
func (m *LiveMonitor) Snapshot() LiveSnapshot {
	if m == nil {
		return LiveSnapshot{}
	}
	m.mu.Lock()
	s := LiveSnapshot{Total: m.total, LastID: m.lastID, Calls: make([]LiveCall, 0, len(m.active))}
	for _, v := range m.active {
		s.Calls = append(s.Calls, v)
	}
	m.mu.Unlock()
	sort.Slice(s.Calls, func(i, j int) bool {
		a, b := s.Calls[i], s.Calls[j]
		if a.At == b.At {
			return a.ID < b.ID
		}
		return a.At < b.At
	})
	return s
}

// A ticket belongs to exactly one handler. Under load only the count is
// updated for excess calls, so observing cannot become an admission limit.
type liveTicket struct {
	monitor *LiveMonitor
	id      string
}

func observe(ctx context.Context, e *insight.Event) liveTicket {
	m, _ := ctx.Value(liveKey{}).(*LiveMonitor)
	if m == nil {
		return liveTicket{}
	}
	c := LiveCall{ID: e.ID, Purpose: e.Purpose, Client: e.Client, At: e.At, Model: liveModel(e.Model), Stage: "selecting"}
	if e.Wire != nil {
		c.Effort = e.Wire.Inbound
	}
	m.mu.Lock()
	if m.active == nil {
		m.active = make(map[string]LiveCall)
	}
	m.total++
	if len(m.active) < liveLimit {
		m.active[c.ID] = c
	}
	m.mu.Unlock()
	return liveTicket{m, e.ID}
}
func liveModel(s string) string {
	if len(s) > 240 {
		return "…"
	}
	return strings.Clone(s)
}
func (t liveTicket) finish() {
	if m := t.monitor; m != nil {
		m.mu.Lock()
		delete(m.active, t.id)
		m.total--
		m.lastID = t.id
		m.mu.Unlock()
	}
}
func (t liveTicket) update(f func(*LiveCall)) {
	if m := t.monitor; m != nil {
		m.mu.Lock()
		if c, ok := m.active[t.id]; ok {
			f(&c)
			m.active[t.id] = c
		}
		m.mu.Unlock()
	}
}
func (r *record) waiting(e *insight.Event) {
	r.live.update(func(c *LiveCall) {
		c.Attempts = r.attempts
		c.Upstream, c.SourceKind, c.Provider = liveModel(e.Upstream), e.SourceKind, e.Provider
		c.Protocol = e.Protocol
		c.Stage = "waiting"
	})
}
func (r *record) firstContent() {
	r.first = time.Since(r.start)
	r.live.update(func(c *LiveCall) {
		c.FirstMS = r.first.Seconds() * 1000
		c.Stage = "content"
	})
}
