// Package extensionbridge handles the small, versioned wire protocol of one
// extension page. Identity, authorization and the data source come from Go.
package extensionbridge

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/yyy144250/seikogw/internal/extensions"
)

// Only the aggregate DTO may cross this boundary. Do not expose the query
// result, which includes individual requests, keys and project information.
type Summary struct {
	Period        string   `json:"period"`
	From          int64    `json:"from"`
	Until         int64    `json:"until"`
	Requests      int      `json:"requests"`
	Success       int      `json:"success"`
	Failed        int      `json:"failed"`
	Canceled      int      `json:"canceled"`
	Unconfirmed   int      `json:"unconfirmed"`
	Known         int      `json:"known"`
	Input         *int64   `json:"input"`
	Output        *int64   `json:"output"`
	Cached        *int64   `json:"cached"`
	CacheReported int      `json:"cacheReported"`
	Subscription  int      `json:"subscription"`
	Priced        int      `json:"priced"`
	CostUSD       *float64 `json:"costUSD"`
	CostAccess    bool     `json:"costAccess"`
}
type Query func(context.Context, string) (Summary, error)

type fault struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}
type result struct {
	Type  string   `json:"type"`
	ID    string   `json:"id"`
	Value *Summary `json:"value,omitempty"`
	Error *fault   `json:"error,omitempty"`
}
type finished struct {
	id   string
	data Summary
	err  error
}
type Session struct {
	Allowed func(string) bool
	Reply   func(string)
	Query   Query
	timeout time.Duration
}

// Object fields are case sensitive. Reject duplicate keys before routing.
func object(raw string) map[string]json.RawMessage {
	d := json.NewDecoder(strings.NewReader(raw))
	t, err := d.Token()
	if err != nil || t != json.Delim('{') {
		return nil
	}
	fields := map[string]json.RawMessage{}
	for d.More() {
		key, err := d.Token()
		k, ok := key.(string)
		var value json.RawMessage
		if err != nil || !ok || fields[k] != nil || len(fields) >= 4 || d.Decode(&value) != nil {
			return nil
		}
		fields[k] = value
	}
	if _, err = d.Token(); err != nil {
		return nil
	}
	if _, err = d.Token(); err != io.EOF {
		return nil
	}
	return fields
}
func field(raw json.RawMessage) string {
	var v string
	if json.Unmarshal(raw, &v) != nil {
		return ""
	}
	return v
}
func (s Session) Serve(ctx context.Context, in <-chan string) {
	if s.timeout == 0 {
		s.timeout = 4 * time.Second
	}
	// A canceled request retains its slot until the reader returns. A nil
	// entry also suppresses a completion already waiting in the done queue.
	active := map[string]context.CancelFunc{}
	defer func() {
		for _, cancel := range active {
			if cancel != nil {
				cancel()
			}
		}
	}()
	done := make(chan finished, 3)
	send := func(id string, v *Summary, f *fault) {
		if ctx.Err() != nil || !s.Allowed("") {
			return
		}
		raw, err := json.Marshal(result{"result", id, v, f})
		if err != nil {
			raw, _ = json.Marshal(result{"result", id, nil, &fault{"invalid_result", "汇总数据异常"}})
		}
		s.Reply(string(raw))
	}
	deny := func(id string) {
		send(id, nil, &fault{"permission_denied", "请在扩展详情中授权读取用量统计"})
	}
	var last uint64
	var recent []time.Time
	for {
		select {
		case <-ctx.Done():
			return
		case raw, ok := <-in:
			if !ok || ctx.Err() != nil {
				return
			}
			if len(raw) > 4096 {
				continue
			}
			req := object(raw)
			id, kind := field(req["id"]), field(req["type"])
			n, err := strconv.ParseUint(id, 10, 53)
			if err != nil || n == 0 || strconv.FormatUint(n, 10) != id {
				continue
			}
			if kind == "cancel" && len(req) == 2 {
				if cancel := active[id]; cancel != nil {
					cancel()
					active[id] = nil
				}
				continue
			}
			// SDK IDs increase monotonically within a single MessagePort.
			if kind != "call" || n <= last {
				continue
			}
			last = n
			params := object(string(req["params"]))
			period := field(params["period"])
			if len(req) != 4 || field(req["method"]) != "usage.summary" || len(params) != 1 || period != "today" && period != "7d" && period != "30d" {
				send(id, nil, &fault{"invalid_params", "不支持的方法或时间范围"})
				continue
			}
			if !s.Allowed(extensions.UsageSummary) {
				deny(id)
				continue
			}
			now := time.Now()
			for len(recent) > 0 && now.Sub(recent[0]) >= time.Minute {
				recent = recent[1:]
			}
			if len(active) >= 3 || len(recent) >= 30 {
				send(id, nil, &fault{"rate_limited", "查询过于频繁，请稍后重试"})
				continue
			}
			recent = append(recent, now)
			q, cancel := context.WithTimeout(ctx, s.timeout)
			active[id] = cancel
			go func() {
				var v Summary
				err := errors.New("unavailable")
				if s.Query != nil {
					v, err = s.Query(q, period)
				}
				if q.Err() != nil {
					err = q.Err()
				}
				select {
				case done <- finished{id, v, err}:
				case <-ctx.Done():
				}
			}()
		case x := <-done:
			cancel := active[x.id]
			delete(active, x.id)
			if cancel == nil {
				continue
			}
			cancel()
			switch {
			case errors.Is(x.err, context.Canceled):
				continue
			case !s.Allowed(extensions.UsageSummary):
				deny(x.id)
			case errors.Is(x.err, context.DeadlineExceeded):
				send(x.id, nil, &fault{"timeout", "读取用量超时"})
			case x.err != nil:
				send(x.id, nil, &fault{"unavailable", "暂时无法读取本机用量"})
			default:
				x.data.CostAccess = s.Allowed(extensions.UsageCost)
				if !x.data.CostAccess {
					x.data.CostUSD = nil
				}
				send(x.id, &x.data, nil)
			}
		}
	}
}
