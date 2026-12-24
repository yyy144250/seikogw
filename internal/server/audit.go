package server

import (
	"github.com/tidwall/gjson"
	"github.com/yyy144250/seikogw/internal/insight"
)

// Observe original provider frames only. Never store arbitrary upstream strings.
func (r *record) observe(data []byte) {
	v := gjson.ParseBytes(data)
	if r.protocol != "" && v.IsObject() {
		r.observeGeneration(v)
	}
	r.observeAudit(v)
}

func (r *record) observeAudit(v gjson.Result) {
	if !v.IsObject() {
		return
	}
	if sub := v.Get("response"); sub.IsObject() {
		v = sub
	} else if msg := v.Get("message"); msg.IsObject() {
		v = msg
	}
	if m := v.Get("model"); m.Type == gjson.String && m.Str != "" && len(m.Str) <= 256 {
		if r.firstModel == "" {
			r.firstModel = m.Str
		} else if m.Str != r.firstModel {
			r.audit.Changed = true
		}
	}
	u := v.Get("usage")
	if !u.IsObject() {
		return
	}
	n := func(key string) gjson.Result { return u.Get(key) }
	in, out := n("input_tokens"), n("output_tokens")
	if !in.Exists() {
		in, out = n("prompt_tokens"), n("completion_tokens")
	}
	for _, key := range []string{"input_tokens", "output_tokens", "completion_tokens", "prompt_tokens", "total_tokens", "cache_read_input_tokens", "cache_creation_input_tokens"} {
		x := n(key)
		if x.Type == gjson.Number && x.Num < 0 {
			r.invalidCount(key, x.Num, 0)
		}
	}
	if total := n("total_tokens"); total.Type == gjson.Number && in.Type == gjson.Number && out.Type == gjson.Number && !n("cache_read_input_tokens").Exists() && !n("cache_creation_input_tokens").Exists() && total.Num != in.Num+out.Num {
		r.audit.TotalMismatch = true
		r.audit.Total = discrepancy("total_tokens", total.Num, in.Num+out.Num)
	}
	for _, key := range []string{"input_tokens_details.cached_tokens", "prompt_tokens_details.cached_tokens", "prompt_cache_hit_tokens", "output_tokens_details.reasoning_tokens", "completion_tokens_details.reasoning_tokens"} {
		limit := in
		if key == "output_tokens_details.reasoning_tokens" || key == "completion_tokens_details.reasoning_tokens" {
			limit = out
		}
		if x := n(key); x.Type == gjson.Number && (x.Num < 0 || limit.Type == gjson.Number && x.Num > limit.Num) {
			r.invalidCount(key, x.Num, max(0, limit.Num))
		}
	}
}

func (r *record) auditResult(expected string) *insight.Audit {
	a := r.audit
	a.Reported = r.firstModel != "" && expected != ""
	a.Different = a.Reported && r.firstModel != expected
	return &a
}

// Reject values outside the exact integer range of the desktop JSON client.
func discrepancy(key string, value, limit float64) *insight.Discrepancy {
	if !(value > -(1<<53) && value < 1<<53 && limit >= 0 && limit < 1<<53) {
		return nil
	}
	return &insight.Discrepancy{Field: key, Value: value, Limit: limit}
}
func (r *record) invalidCount(key string, value, limit float64) {
	r.audit.Invalid = true
	if r.audit.Detail == nil {
		r.audit.Detail = discrepancy(key, value, limit)
	}
}
