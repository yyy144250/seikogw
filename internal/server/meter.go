package server

// meter.go 归一化不同协议的用量字段。累计值覆盖旧值，不把分段用量相加。

import "encoding/json"

// 仅在上游返回完整用量时标记已知；累计事件覆盖旧值，绝不逐块相加。
func (r *record) meter(data []byte) {
	if r.path == messagesPath {
		r.meterMessages(data)
		// Messages 的输入计数一旦读到就不再走 Chat 字段，避免两套字段互相覆盖。
		if r.hasMessageInput {
			return
		}
	}
	type breakdown struct {
		Cached    *int64 `json:"cached_tokens"`
		Reasoning *int64 `json:"reasoning_tokens"`
	}
	type detail struct {
		PromptDetails     breakdown `json:"prompt_tokens_details"`
		CompletionDetails breakdown `json:"completion_tokens_details"`
		InputDetails      breakdown `json:"input_tokens_details"`
		OutputDetails     breakdown `json:"output_tokens_details"`
		Hit               *int64    `json:"prompt_cache_hit_tokens"`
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
	// 不同厂商把缓存和推理放在不同字段里。取最大值后再截到总量以内，避免重复累加。
	r.cached, r.cacheReported = 0, false
	for _, n := range []*int64{u.PromptDetails.Cached, u.InputDetails.Cached, u.Hit} {
		if n != nil && *n >= 0 {
			r.cacheReported = true
			r.cached = min(*in, max(r.cached, *n))
		}
	}
	r.reasoning, r.reasoningReported = 0, false
	for _, n := range []*int64{u.CompletionDetails.Reasoning, u.OutputDetails.Reasoning} {
		if n != nil && *n >= 0 {
			r.reasoningReported = true
			r.reasoning = min(*out, max(r.reasoning, *n))
		}
	}
	r.known = true
	r.input, r.output = *in, *out
}

// Messages 将缓存读取和写入单列。message_delta 的输出是累计数，不与起始帧相加。
func (r *record) meterMessages(data []byte) {
	type counts struct {
		In    *int64 `json:"input_tokens"`
		Out   *int64 `json:"output_tokens"`
		Read  *int64 `json:"cache_read_input_tokens"`
		Write *int64 `json:"cache_creation_input_tokens"`
	}
	var v struct {
		Usage   *counts
		Message struct{ Usage *counts }
		Type    string
	}
	if json.Unmarshal(data, &v) != nil {
		return
	}
	u := v.Usage
	if v.Message.Usage != nil {
		u = v.Message.Usage
	}
	if u == nil {
		return
	}
	if u.In != nil && *u.In >= 0 {
		// Messages 把普通输入、缓存读取和缓存写入分开报告。总量要把后两项加回去。
		r.input, r.cached, r.cacheReported, r.cacheWrite = *u.In, 0, false, nil
		if u.Read != nil && *u.Read >= 0 {
			r.cached = *u.Read
			r.input += *u.Read
			r.cacheReported = true
		}
		if u.Write != nil && *u.Write >= 0 {
			r.cacheWrite = u.Write
			r.input += *u.Write
		}
		r.hasMessageInput = true
	}
	if u.Out != nil && *u.Out >= 0 && r.hasMessageInput {
		r.output = *u.Out
		r.known = true
	}
}
