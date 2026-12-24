package peer

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"
)

// Connection records local observations only. A successful status check proves
// reachability of the sharing service, not model quality or a completed request.
type Connection struct {
	SeenAt, FailedAt, RecoveredAt int64
	Revoked                       bool
	Used                          *int
}

func (l *Link) ServiceID() string { return serviceID(l.certificate) }

func (l *Link) Connection() Connection {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.observed
}

func (l *Link) observe(start time.Time, r *http.Request, res *http.Response, err error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if start.Before(l.previous) || r.Context().Err() == context.Canceled {
		return
	}
	l.previous = start
	c := &l.observed
	now := time.Now().UnixMilli()
	if err != nil {
		c.FailedAt = now
		return
	}
	if c.FailedAt > 0 {
		c.RecoveredAt = now
		c.FailedAt = 0
	}
	c.SeenAt = now
	// Upstream inference may itself return 401. Only control paths report
	// revoked device grants here. No inference header is trusted as a counter.
	if r.Method == http.MethodGet {
		c.Revoked = res.StatusCode == http.StatusUnauthorized
		if r.URL.Path == "/model/status" {
			if n, err := strconv.Atoi(res.Header.Get("Seiko-Grant-Used")); err == nil && n >= 0 &&
				(l.Grant.Scope.Limit == 0 || n <= l.Grant.Scope.Limit) && (c.Used == nil || n >= *c.Used) {
				c.Used = &n
			}
		}
	}
}

// PauseModel gates future admissions. It neither cancels work already
// admitted nor moves or resets the counter. Revoke cancels in-flight work.
func (h *Host) PauseModel(id string, paused bool) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	for key, g := range h.active {
		if g.ID == id && g.ctx.Err() == nil && len(g.Scope.Models) > 0 {
			g.Paused = paused
			h.active[key] = g
			return nil
		}
	}
	return errors.New("模型授权不存在或已到期，请刷新后重试")
}
