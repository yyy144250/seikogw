package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

const (
	analysisRequestLimit  = 64 << 10
	analysisResponseLimit = 128 << 10
	analysisAnswerLimit   = 16 << 10
)

// 本次上游自报计量仅供展示，不写调用日志、评测历史或任务计量。
type AnalysisResult struct {
	Notice, Answer string
	Input, Output  *int64
}

func sendAnalysis(ctx context.Context, a preparedAnalysis) AnalysisResult {
	if len(a.body) > analysisRequestLimit || ctx.Err() != nil {
		return AnalysisResult{Notice: "本次分析未发送"}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.dest.endpoint, bytes.NewReader(a.body))
	if err != nil {
		return AnalysisResult{Notice: "服务地址无效，未发送"}
	}
	req.Header.Set("Authorization", "Bearer "+a.dest.key)
	req.Header.Set("Content-Type", "application/json")
	// 单次 POST，仅 HTTP/1.1。无系统代理、连接复用、自动重定向或重放。
	req.GetBody = nil
	tr := &http.Transport{DisableKeepAlives: true, DisableCompression: true, MaxResponseHeaderBytes: 32 << 10}
	tr.Protocols = new(http.Protocols)
	tr.Protocols.SetHTTP1(true)
	defer tr.CloseIdleConnections()
	res, err := tr.RoundTrip(req)
	if err != nil {
		return AnalysisResult{Notice: "直连失败，未重试，上游仍可能计费"}
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		if res.StatusCode/100 == 3 {
			return AnalysisResult{Notice: "上游要求重定向，已拒绝跳转"}
		}
		return AnalysisResult{Notice: fmt.Sprintf("上游返回 HTTP %d，未重试", res.StatusCode)}
	}
	raw, err := io.ReadAll(io.LimitReader(res.Body, analysisResponseLimit+1))
	if err != nil || len(raw) > analysisResponseLimit {
		return AnalysisResult{Notice: "回复不完整或超出大小限制"}
	}
	return readAnalysis(raw, a.dest.key, a.dest.target.MaxOutput)
}

func readAnalysis(raw []byte, key string, maxOutput int) AnalysisResult {
	var reply struct {
		Error   json.RawMessage
		Choices []struct {
			Finish  string `json:"finish_reason"`
			Message struct {
				Role, Content string
				Calls         []json.RawMessage `json:"tool_calls"`
				Function      *json.RawMessage  `json:"function_call"`
			}
		}
		Usage struct {
			Input  *int64 `json:"prompt_tokens"`
			Output *int64 `json:"completion_tokens"`
		}
	}
	r := AnalysisResult{Notice: "未收到完整的 Chat 文本回复"}
	if json.Unmarshal(raw, &reply) != nil || (len(reply.Error) > 0 && string(reply.Error) != "null") {
		return r
	}
	valid := func(n *int64) *int64 {
		if n == nil || *n < 0 || *n > 1<<53-1 {
			return nil
		}
		return n
	}
	r.Input, r.Output = valid(reply.Usage.Input), valid(reply.Usage.Output)
	if len(reply.Choices) != 1 {
		return r
	}
	c := reply.Choices[0]
	m := c.Message
	switch {
	case len(m.Calls) > 0 || m.Function != nil || c.Finish == "tool_calls" || c.Finish == "function_call":
		r.Notice = "回复要求调用工具，已拒绝执行"
	case c.Finish == "content_filter":
		r.Notice = "回答已被上游过滤，无法复核"
	case c.Finish == "length" || len(m.Content) > analysisAnswerLimit || r.Output != nil && *r.Output > int64(maxOutput):
		r.Notice = "回答截断或过长，无法复核"
	case c.Finish == "stop" && m.Role == "assistant" && strings.TrimSpace(m.Content) != "" && !strings.Contains(m.Content, key):
		r.Answer, r.Notice = m.Content, ""
	}
	return r
}
