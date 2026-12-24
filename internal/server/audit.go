package server

import (
	"github.com/tidwall/gjson"
	"github.com/yyy144250/seikogw/internal/insight"
)

// Observe original provider frames only. Never store arbitrary upstream strings.
func (r *record) observe(data []byte) {
	v := gjson.ParseBytes(data)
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
	for _, x := range []gjson.Result{in, out, n("total_tokens"), n("cache_read_input_tokens"), n("cache_creation_input_tokens")} {
		if x.Type == gjson.Number && x.Num < 0 {
			r.audit.Invalid = true
		}
	}
	if total := n("total_tokens"); total.Type == gjson.Number && in.Type == gjson.Number && out.Type == gjson.Number && !n("cache_read_input_tokens").Exists() && !n("cache_creation_input_tokens").Exists() && total.Num != in.Num+out.Num {
		r.audit.TotalMismatch = true
	}
	for _, key := range []string{"input_tokens_details.cached_tokens", "prompt_tokens_details.cached_tokens", "prompt_cache_hit_tokens", "output_tokens_details.reasoning_tokens", "completion_tokens_details.reasoning_tokens"} {
		limit := in
		if key == "output_tokens_details.reasoning_tokens" || key == "completion_tokens_details.reasoning_tokens" {
			limit = out
		}
		if x := n(key); x.Type == gjson.Number && (x.Num < 0 || limit.Type == gjson.Number && x.Num > limit.Num) {
			r.audit.Invalid = true
		}
	}
}

func (r *record) auditResult(expected string) *insight.Audit {
	a := r.audit
	a.Reported = r.firstModel != "" && expected != ""
	a.Different = a.Reported && r.firstModel != expected
	return &a
}
