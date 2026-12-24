// Package rollout 只解析用户选择的 Codex 用量快照，不存储会话正文。
package rollout

// read.go 解析用户选中的 Codex JSONL，只提取用量、时间和额度窗口。

import (
	"bufio"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/metering"
	"io"
	"regexp"
	"slices"
	"time"
)

type Window struct {
	Used    *float64 `json:"used_percent"`   // 已用百分比。缺失时为空，不能当成 0
	Minutes int64    `json:"window_minutes"` // 额度窗口长度，分钟
	Reset   int64    `json:"resets_at"`      // 重置时间，Unix 秒
}
type Limits struct {
	Primary   *Window // 主额度窗口
	Secondary *Window // 次额度窗口
}
type Snapshot struct {
	Totals     metering.Totals
	Rows       []insight.Event // 去重后的用量记录
	Limits     Limits          // 最近一次有效额度
	At         int64           // 额度快照时间，Unix 毫秒
	Skipped    int             // 无法识别或计数不合法的行数
	Duplicates int             // 因累计用量重复而跳过的行数
	Files      int             // 实际读取的文件数
	Failed     int             // 读取失败的文件数
}
type counts struct {
	Input     int64 `json:"input_tokens"`            // 输入 Token
	Cached    int64 `json:"cached_input_tokens"`     // 缓存读取 Token
	Output    int64 `json:"output_tokens"`           // 输出 Token
	Reasoning int64 `json:"reasoning_output_tokens"` // 推理 Token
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

// record 是 Codex JSONL 中的一行。只读取用量和额度相关字段。
type record struct {
	Timestamp string // 事件时间，RFC3339
	Type      string // 行类型。turn_context 更新模型，event_msg 可能带用量
	Payload   struct {
		Type  string // 事件类型。token_count 才包含用量
		Model string // 该轮使用的模型名
		Info  *struct {
			Total *counts `json:"total_token_usage"` // 会话累计用量，用于去重
			Last  *counts `json:"last_token_usage"`  // 本轮用量
		}
		Windows *Limits `json:"rate_limits"` // 当时的额度窗口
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
		// 额度刷新可能再次写出上一轮累计用量。累计值相同就视为重复，缺少累计值时不猜测。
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
