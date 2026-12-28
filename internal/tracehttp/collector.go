// Package tracehttp exposes only ingestion. Registration, price updates and
// reporting require direct access to the database, never a bearer token.
package tracehttp

import (
	"context"
	"errors"
	"io"
	"log"
	"mime"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"time"

	"github.com/yyy144250/seikogw/internal/tracedb"
	"github.com/yyy144250/seikogw/pkg/apptrace"
)

const DefaultAddr = "127.0.0.1:4319"

type Collector struct {
	srv  *http.Server
	addr string
	done chan struct{}
	err  error
}

// Start binds synchronously, without DNS or a fallback to another interface.
// Caller owns the Store, and must stop the collector before closing it.
func Start(db *tracedb.Store, addr string) (*Collector, error) {
	bind, err := netip.ParseAddrPort(addr)
	if err != nil || !bind.Addr().IsLoopback() || bind.Addr().Zone() != "" {
		return nil, errors.New("采集器只接受本机回环 IP 和端口")
	}
	ln, err := net.Listen("tcp", bind.String())
	if err != nil {
		return nil, err
	}
	c := &Collector{addr: ln.Addr().String(), done: make(chan struct{})}
	c.srv = &http.Server{
		Handler: handler(db), ReadHeaderTimeout: 2 * time.Second, ReadTimeout: 5 * time.Second,
		WriteTimeout: 8 * time.Second, IdleTimeout: 10 * time.Second, MaxHeaderBytes: 8192,
		ErrorLog: log.New(io.Discard, "", 0),
	}
	go func() {
		defer close(c.done)
		if err := c.srv.Serve(ln); !errors.Is(err, http.ErrServerClosed) {
			c.err = err
		}
	}()
	return c, nil
}
func (c *Collector) Endpoint() string      { return "http://" + c.addr }
func (c *Collector) Done() <-chan struct{} { return c.done }
func (c *Collector) Close() error {
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()
	err := c.srv.Shutdown(ctx)
	if err != nil {
		_ = c.srv.Close()
	}
	<-c.done
	return errors.Join(err, c.err)
}

func handler(db *tracedb.Store) http.Handler {
	active := make(chan struct{}, 32)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if r.URL.Path != "/v1/runs" || r.URL.RawQuery != "" {
			w.WriteHeader(404)
			return
		}
		if r.Method != "POST" {
			w.Header().Set("Allow", "POST")
			w.WriteHeader(405)
			return
		}
		key, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok || len(key) != 64 || len(r.Header.Values("Authorization")) != 1 || r.Header.Get("Origin") != "" {
			w.WriteHeader(401)
			return
		}
		if typ, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || typ != "application/json" || r.Header.Get("Content-Encoding") != "" {
			w.WriteHeader(415)
			return
		}
		select {
		case active <- struct{}{}:
			defer func() { <-active }()
		default:
			w.WriteHeader(503)
			return
		}
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, apptrace.MaxBytes))
		if err != nil {
			var tooBig *http.MaxBytesError
			if errors.As(err, &tooBig) {
				w.WriteHeader(413)
			} else {
				w.WriteHeader(400)
			}
			return
		}
		run, err := apptrace.Decode(body, time.Now())
		if err != nil {
			w.WriteHeader(400)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
		defer cancel()
		fresh, err := db.Insert(ctx, key, run)
		switch {
		case errors.Is(err, tracedb.ErrDenied):
			w.WriteHeader(401)
		case errors.Is(err, tracedb.ErrConflict):
			w.WriteHeader(409)
		case err != nil:
			w.WriteHeader(503)
		case fresh:
			w.WriteHeader(201)
		default:
			w.WriteHeader(200)
		}
	})
}
