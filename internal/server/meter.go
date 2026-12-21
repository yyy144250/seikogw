package server

import "encoding/json"

// 仅在上游返回完整用量时标记已知；累计事件覆盖旧值，绝不逐块相加。
func (r *record) meter(data []byte) {
	type detail struct {
		In         *int64 `json:"input_tokens"`
		Out        *int64 `json:"output_tokens"`
		Prompt     *int64 `json:"prompt_tokens"`
		Completion *int64 `json:"completion_tokens"`
	}
	var obj struct {
		Usage    *detail
		Response struct{ Usage *detail }
	}
	if json.Unmarshal(data, &obj) != nil {
		return
	}
	u := obj.Usage
	if obj.Response.Usage != nil {
		u = obj.Response.Usage
	}
	if u == nil {
		return
	}
	in, out := u.In, u.Out
	if in == nil {
		in, out = u.Prompt, u.Completion
	}
	if in == nil || out == nil || *in < 0 || *out < 0 {
		return
	}
	r.known = true
	r.input, r.output = *in, *out
}
