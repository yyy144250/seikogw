package server

import "encoding/json"

// 仅在上游返回完整用量时标记已知；累计事件覆盖旧值，绝不逐块相加。
func (r *record) meter(data []byte) {
	type breakdown struct {
		Cached    int64 `json:"cached_tokens"`
		Reasoning int64 `json:"reasoning_tokens"`
	}
	type detail struct {
		PromptDetails     breakdown `json:"prompt_tokens_details"`
		CompletionDetails breakdown `json:"completion_tokens_details"`
		InputDetails      breakdown `json:"input_tokens_details"`
		OutputDetails     breakdown `json:"output_tokens_details"`
		Hit               int64     `json:"prompt_cache_hit_tokens"`
		In                *int64    `json:"input_tokens"`
		Out               *int64    `json:"output_tokens"`
		Prompt            *int64    `json:"prompt_tokens"`
		Completion        *int64    `json:"completion_tokens"`
	}
	var obj struct {
		ID       string
		Usage    *detail
		Response struct {
			ID    string
			Usage *detail
		}
	}
	if json.Unmarshal(data, &obj) != nil {
		return
	}
	if r.path == responsesPath {
		if obj.Response.ID != "" {
			r.responseID = obj.Response.ID
		} else if obj.ID != "" {
			r.responseID = obj.ID
		}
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
	r.cached = min(*in, max(0, u.PromptDetails.Cached, u.InputDetails.Cached, u.Hit))
	r.reasoning = min(*out, max(0, u.CompletionDetails.Reasoning, u.OutputDetails.Reasoning))
	r.known = true
	r.input, r.output = *in, *out
}
