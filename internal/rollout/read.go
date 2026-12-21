// Package rollout 只解析用户选择的 Codex 用量快照，不存储会话正文。
package rollout

import (
	"bufio"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/yyy144250/seikogw/internal/insight"
	"io"
	"regexp"
	"slices"
	"time"
)

type Window struct {
	Used    *float64 `json:"used_percent"`
	Minutes int64    `json:"window_minutes"`
	Reset   int64    `json:"resets_at"`
}
type Limits struct{ Primary, Secondary *Window }
type Snapshot struct {
	Rows                               []insight.Event
	Limits                             Limits
	At                                 int64
	Skipped, Duplicates, Files, Failed int
}
type counts struct {
	Input     int64 `json:"input_tokens"`
	Cached    int64 `json:"cached_input_tokens"`
	Output    int64 `json:"output_tokens"`
	Reasoning int64 `json:"reasoning_output_tokens"`
}

// 必填计数缺失不能当作零，否则不兼容的文件会生成虚假的空请求。
func (c *counts) UnmarshalJSON(data []byte) error {
	type fields counts
	v := fields{Input: -1, Output: -1}
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	*c = counts(v)
	return nil
}

type record struct {
	Timestamp string
	Type      string
	Payload   struct {
		Type, Model string
		Info        *struct {
			Total *counts `json:"total_token_usage"`
			Last  *counts `json:"last_token_usage"`
		}
		Windows *Limits `json:"rate_limits"`
	}
}

var modelID = regexp.MustCompile("^[a-zA-Z0-9._:/-]{1,100}$")

func valid(w *Window) bool {
	return w != nil && w.Used != nil && *w.Used >= 0 && *w.Used <= 100 && w.Minutes > 0
}

// rate_limits 更新也可能重复上一轮用量，用累计计数去重。缺少累计值时不猜测。
func Read(r io.Reader, filename string) (Snapshot, error) {
	var out Snapshot
	session := fmt.Sprintf("%x", sha256.Sum256([]byte(filename)))[:16]
	seen := map[counts]bool{}
	model := "未报告模型"
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 65536), 16<<20)
	for sc.Scan() {
		var v record
		if json.Unmarshal(sc.Bytes(), &v) != nil {
			out.Skipped++
			continue
		}
		p := v.Payload
		if v.Type == "turn_context" {
			model = "未报告模型"
			if modelID.MatchString(p.Model) {
				model = p.Model
			}
			continue
		}
		if v.Type != "event_msg" || p.Type != "token_count" {
			continue
		}
		stamp, err := time.Parse(time.RFC3339Nano, v.Timestamp)
		if err != nil {
			out.Skipped++
			continue
		}
		at := stamp.UnixMilli()
		if w := p.Windows; w != nil && at >= out.At {
			if !valid(w.Primary) {
				w.Primary = nil
			}
			if !valid(w.Secondary) {
				w.Secondary = nil
			}
			if w.Primary != nil || w.Secondary != nil {
				out.At = at
				out.Limits = *w
			}
		}
		if p.Info == nil || p.Info.Total == nil || p.Info.Last == nil {
			out.Skipped++
			continue
		}
		total, c := *p.Info.Total, *p.Info.Last
		if seen[total] {
			out.Duplicates++
			continue
		}
		if c.Input < 0 || c.Output < 0 || c.Input > 1e10 || c.Output > 1e10 || c.Cached < 0 || c.Cached > c.Input || c.Reasoning < 0 || c.Reasoning > c.Output || total.Input < c.Input || total.Output < c.Output {
			out.Skipped++
			continue
		}
		seen[total] = true
		out.Rows = append(out.Rows, insight.Event{ID: fmt.Sprintf("%s-%d", session, len(out.Rows)), Session: session, Path: "local", At: at, Model: model, Known: true, Input: c.Input, Cached: c.Cached, Output: c.Output, Reasoning: c.Reasoning})
		if len(out.Rows) > 10000 {
			return Snapshot{}, errors.New("单文件超过一万条用量记录")
		}
	}
	if sc.Err() != nil {
		return Snapshot{}, errors.New("读取失败或单行超过 16 MiB")
	}
	if len(out.Rows) == 0 && out.At == 0 {
		return Snapshot{}, errors.New("没有识别到 Codex 用量或额度快照")
	}
	slices.Reverse(out.Rows)
	insight.Diagnose(out.Rows)
	return out, nil
}
