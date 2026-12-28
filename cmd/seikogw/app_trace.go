package main

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/yyy144250/seikogw/internal/tracedb"
	"github.com/yyy144250/seikogw/internal/tracehttp"
	"github.com/yyy144250/seikogw/pkg/apptrace"
)

// The collector owns its listener and DB handle separately from the model
// gateway. Looking at history neither opens a listener nor reads model accounts.
type traceService struct {
	mu        sync.Mutex
	db        *tracedb.Store
	collector *tracehttp.Collector
	addr      string
	closed    bool
	copyKey   func(string) error
}

func openTraces() (*tracedb.Store, error) {
	path, err := tracedb.Path()
	if err != nil {
		return nil, err
	}
	return tracedb.Open(path)
}
func (s *traceService) active() bool {
	if s.collector == nil {
		return false
	}
	select {
	case <-s.collector.Done():
		return false
	default:
		return true
	}
}
func (s *traceService) stop() error {
	if s.collector == nil {
		return nil
	}
	err := errors.Join(s.collector.Close(), s.db.Close())
	s.collector = nil
	s.db = nil
	return err
}
func (s *traceService) shutdown() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closed = true
	_ = s.stop()
}
func (d *Desktop) TraceListening() bool {
	s := &d.traces
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.active()
}
func (d *Desktop) TraceListen(start bool) error {
	s := &d.traces
	s.mu.Lock()
	defer s.mu.Unlock()
	if !start {
		return s.stop()
	}
	if s.closed {
		return errors.New("应用正在退出")
	}
	if s.active() {
		return nil
	}
	_ = s.stop()
	db, err := openTraces()
	if err != nil {
		return errors.New("无法打开应用记录库")
	}
	addr := s.addr
	if addr == "" {
		addr = tracehttp.DefaultAddr
	}
	c, err := tracehttp.Start(db, addr)
	if err != nil {
		db.Close()
		return errors.New("无法监听本机采集端口")
	}
	s.db, s.collector = db, c
	return nil
}

func withTraceDB[T any](fn func(context.Context, *tracedb.Store) (T, error)) (T, error) {
	var zero T
	db, err := openTraces()
	if err != nil {
		return zero, errors.New("无法打开应用记录库")
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	result, err := fn(ctx, db)
	if err != nil {
		return zero, errors.New("应用记录操作未完成，请检查参数和本机数据库")
	}
	return result, nil
}

func (d *Desktop) TraceApps() ([]apptrace.Scope, error) {
	return withTraceDB(func(ctx context.Context, s *tracedb.Store) ([]apptrace.Scope, error) { return s.Apps(ctx) })
}
func (d *Desktop) TraceReport(q tracedb.Query) (tracedb.Report, error) {
	return withTraceDB(func(ctx context.Context, s *tracedb.Store) (tracedb.Report, error) { return s.Report(ctx, q) })
}
func (d *Desktop) TraceRun(a apptrace.Scope, id string) (tracedb.Detail, error) {
	return withTraceDB(func(ctx context.Context, s *tracedb.Store) (tracedb.Detail, error) { return s.Run(ctx, a, id) })
}
func (d *Desktop) TracePrices(a apptrace.Scope) ([]tracedb.Rate, error) {
	return withTraceDB(func(ctx context.Context, s *tracedb.Store) ([]tracedb.Rate, error) { return s.Prices(ctx, a) })
}
func (d *Desktop) TraceSetPrice(a apptrace.Scope, provider, model string, p apptrace.Price) error {
	_, err := withTraceDB(func(ctx context.Context, s *tracedb.Store) (struct{}, error) {
		return struct{}{}, s.SetPrice(ctx, a, provider, model, p)
	})
	return err
}

// TraceRegister is called only on explicit copy/rotation. The plaintext never
// travels back over the WebView bridge. Failed clipboard writes roll back.
func (d *Desktop) TraceRegister(a apptrace.Scope, rotate bool) error {
	_, err := withTraceDB(func(ctx context.Context, s *tracedb.Store) (struct{}, error) {
		return struct{}{}, s.Issue(ctx, a, rotate, d.traces.copyKey)
	})
	return err
}
