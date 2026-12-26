package agentmcp

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net"
	"os"
	"sync"
	"time"

	"github.com/yyy144250/seikogw/internal/agentdata"
	"github.com/yyy144250/seikogw/internal/store"
)

const timeout = 12 * time.Second

// Host owns the listening socket for one desktop grant. A new grant gets
// independent lifetime, connections, permissions and reference maps.
type Host struct {
	mu     sync.Mutex
	active *grant
}

type grant struct {
	ctx             context.Context
	cancel          context.CancelFunc
	lock            *os.File
	listener        *net.UnixListener
	db              *store.Store
	amounts         bool
	workers         sync.WaitGroup
	mu              sync.Mutex
	clients         map[net.Conn]bool
	calls, lastCall int64
}

// Activity is per-grant and memory-only. It records valid tool invocations,
// including unsuccessful lookups, never arguments, outputs or client names.
type Activity struct {
	Clients         int
	Calls, LastCall int64
}

func (h *Host) Activity() Activity {
	h.mu.Lock()
	defer h.mu.Unlock()
	g := h.active
	if g == nil {
		return Activity{}
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	return Activity{len(g.clients), g.calls, g.lastCall}
}

// Enable borrows db until Disable returns. Changing permissions requires
// disabling first, which also invalidates existing stdio processes.
func (h *Host) Enable(dir string, db *store.Store, amounts bool) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.active != nil || db == nil {
		return unavailable
	}
	l, lock, err := listen(dir)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(context.Background())
	g := &grant{ctx: ctx, cancel: cancel, db: db, listener: l, lock: lock, amounts: amounts, clients: map[net.Conn]bool{}}
	h.active = g
	g.workers.Go(g.accept)
	return nil
}

func (h *Host) Disable() {
	h.mu.Lock()
	defer h.mu.Unlock()
	g := h.active
	if g == nil {
		return
	}
	g.cancel()
	g.listener.Close()
	g.mu.Lock()
	for conn := range g.clients {
		conn.Close()
	}
	g.mu.Unlock()
	g.workers.Wait()
	g.lock.Close()
	h.active = nil
}

func (g *grant) accept() {
	for {
		c, err := g.listener.AcceptUnix()
		if err != nil {
			return
		}
		g.mu.Lock()
		if g.ctx.Err() != nil || len(g.clients) >= 8 || !sameUser(c) {
			g.mu.Unlock()
			c.Close()
			continue
		}
		g.clients[c] = true
		g.mu.Unlock()
		g.workers.Go(func() { g.serve(c) })
	}
}

type response struct {
	Data    json.RawMessage `json:"data,omitempty"`
	Expired bool            `json:"expired,omitempty"`
}

func (g *grant) serve(c net.Conn) {
	defer func() { c.Close(); g.mu.Lock(); delete(g.clients, c); g.mu.Unlock() }()
	reader := agentdata.New(g.db, g.amounts)
	in := bufio.NewReaderSize(c, 512)
	for {
		// Idle agents stay attached. Only a partially sent frame has a deadline.
		c.SetReadDeadline(time.Time{})
		if _, err := in.Peek(1); err != nil {
			return
		}
		c.SetReadDeadline(time.Now().Add(time.Second * 3))
		b, err := in.ReadSlice('\n')
		if err != nil {
			return
		}
		var q query
		if json.Unmarshal(b, &q) != nil || !q.valid() {
			return
		}
		// Require exactly the canonical frame the proxy emits.
		frame, _ := json.Marshal(q)
		if !bytes.Equal(frame, b[:len(b)-1]) {
			return
		}
		g.mu.Lock()
		g.calls++
		g.lastCall = time.Now().UnixMilli()
		g.mu.Unlock()
		ctx, cancel := context.WithTimeout(g.ctx, timeout)
		report, err := lookup(ctx, reader, q)
		result := response{Expired: errors.Is(err, agentdata.ErrReference)}
		if err == nil {
			result.Data, _ = json.Marshal(report)
		}
		if ctx.Err() != nil {
			cancel()
			return
		}
		cancel()
		c.SetWriteDeadline(time.Now().Add(time.Second))
		if g.ctx.Err() != nil || json.NewEncoder(c).Encode(result) != nil {
			return
		}
	}
}

func lookup(ctx context.Context, r *agentdata.Reader, q query) (any, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	switch q.Tool {
	case "today_usage":
		return r.Today(time.Now())
	case "today_sessions":
		return r.Sessions(time.Now())
	case "session_review":
		return r.Review(q.Ref)
	case "recent_failures":
		return r.Failures(ctx, time.Now())
	case "failure_progress":
		return r.Progress(q.Ref)
	}
	return nil, unavailable
}
