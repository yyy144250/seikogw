//go:build darwin || linux

package agentmcp

import (
	"bufio"
	"context"
	"net"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/yyy144250/seikogw/internal/store"
)

func TestCancelInflight(t *testing.T) {
	a, b := net.Pipe()
	defer a.Close()
	defer b.Close()
	p := proxy{a, bufio.NewReader(a), make(chan struct{}, 1)}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := make(chan error, 1)
	go func() { _, err := p.call(ctx, query{Tool: "today_usage"}); done <- err }()
	b.SetReadDeadline(time.Now().Add(3 * time.Second))
	if _, err := bufio.NewReader(b).ReadString('\n'); err != nil {
		t.Fatal(err)
	}
	cancel()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("canceled call returned data")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("cancellation did not unblock proxy")
	}
}

func TestLocalProtocol(t *testing.T) {
	dir := socketDir(t)
	db, err := store.Open(filepath.Join(t.TempDir(), "db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var h Host
	if err = h.Enable(dir, db, false); err != nil {
		t.Fatal(err)
	}
	defer h.Disable()
	for _, frame := range []string{`{"tool":"today_usage","extra":true}`, `{"tool":"today_usage","tool":"today_usage"}`, `{"tool":"arbitrary"}`, strings.Repeat("a", 600)} {
		p, err := connect(dir)
		if err != nil {
			t.Fatal(err)
		}
		p.c.SetDeadline(time.Now().Add(3 * time.Second))
		if _, err = p.c.Write([]byte(frame + "\n")); err != nil {
			t.Fatal(err)
		}
		if b, err := p.in.ReadByte(); err == nil {
			t.Fatal("unexpected response", b)
		}
		p.c.Close()
	}
	if h.Activity().Calls != 0 {
		t.Fatal(h.Activity())
	}
	p, err := connect(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer p.c.Close()
	var workers sync.WaitGroup
	for range 8 {
		workers.Go(func() {
			_, _ = p.call(t.Context(), query{Tool: "today_usage"})
			_ = h.Activity()
		})
	}
	h.Disable()
	workers.Wait()
	if _, err = p.call(t.Context(), query{Tool: "today_usage"}); err == nil {
		t.Fatal("used revoked grant")
	}
}
