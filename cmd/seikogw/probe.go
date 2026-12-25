package main

// probe.go 用合成提示词测试模型能力。探测直连供应商，不计入任务预算，也不执行工具。

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	models "github.com/yyy144250/seikogw/internal/catalog"
	"github.com/yyy144250/seikogw/internal/codebuddy"
	"github.com/yyy144250/seikogw/internal/config"
	"github.com/yyy144250/seikogw/internal/evaluation"
	"github.com/yyy144250/seikogw/internal/protocol"
	"io"
	"net/http"
	"strings"
	"time"
)

// 主动探测只使用合成提示词，不读取用户会话，不执行模型生成的工具。
func (d *Desktop) Probe(id int64, model, kind string) (string, error) {
	rows, e := d.discoveryCatalog(id)
	if e != nil {
		return "", e
	}
	for _, p := range rows {
		if p.ID == id && p.Enabled {
			return runProbe(p, model, kind)
		}
	}
	return "", errors.New("请启用供应商")
}
func runProbe(p config.SavedProvider, model, kind string) (string, error) {
	key, e := p.DiscoveryKey()
	if e != nil {
		return "", e
	}
	start := time.Now()
	e = probe(context.Background(), p.URL, key, model, kind)
	if evaluation.Supported(kind) && saveAssessment(p.ID, model, kind, start, e) != nil {
		if e != nil {
			return "", fmt.Errorf("%w · 历史未保存", e)
		}
		return kind + " 通过 · 历史未保存", nil
	}
	if e != nil {
		return "", e
	}
	return fmt.Sprintf("%s 通过 · %d ms", kind, time.Since(start).Milliseconds()), nil
}

// 仅复用本机可见的单账号 Chat 目录项。路由组、共享与订阅没有这种绑定。
func chatAccount(i index, m models.Model, rows []config.SavedProvider) (config.SavedProvider, error) {
	s := m.Source
	if !m.Chat || i.Hidden[m.ID] || s.Provider <= 0 || s.Key <= 0 || s.Plan != "" || m.ID != s.Prefix()+"/"+m.Upstream {
		return config.SavedProvider{}, errors.New("请选择可见的 API 对话模型")
	}
	return accountProvider(rows, s.Provider, s.Key)
}

// ProbeEntry validates the exact catalog account before each paid step.
func (d *Desktop) ProbeEntry(entry, kind string) (string, error) {
	if !evaluation.Supported(kind) || !strings.HasPrefix(entry, "api/") {
		return "", errors.New("仅支持 API 目录中的质量抽查")
	}
	d.mu.Lock()
	index, models, rows, e := d.directory()
	d.mu.Unlock()
	if e != nil {
		return "", e
	}
	for _, m := range models {
		if m.ID != entry {
			continue
		}
		p, e := chatAccount(index, m, rows)
		if e != nil {
			return "", e
		}
		return runProbe(p, m.Upstream, kind)
	}
	return "", errors.New("模型或账号已不可用，请刷新目录")
}
func probe(ctx context.Context, url, key, model, kind string) error {
	type M = protocol.Object
	base := strings.TrimSuffix(strings.TrimRight(url, "/"), "/v1")
	path := "/v1/chat/completions"
	body := M{"model": model, "messages": []M{{"role": "user", "content": "Reply OK"}}, "max_tokens": 64}
	task, assess := evaluation.New(kind)
	switch kind {
	case "Chat":
	case "Responses":
		path = "/v1/responses"
		body = M{"model": model, "input": "Reply OK", "max_output_tokens": 64, "store": false}
	case "Messages":
		path = "/v1/messages"
	case "Chat SSE":
		body["stream"] = true
	case "Chat Tools":
		body["tools"] = []M{{"type": "function", "function": M{"name": "ping", "parameters": M{"type": "object", "properties": M{}}}}}
		body["tool_choice"] = M{"type": "function", "function": M{"name": "ping"}}
	default:
		if !assess {
			return errors.New("未知探测类型")
		}
		body = task.Request(model)
	}
	if codebuddy.Match(url) {
		if path != "/v1/chat/completions" || !codebuddy.ChatKey(key) {
			return errors.New("copilotTencent 仅探测 Chat，请确认 ck_ 密钥")
		}
		path = "/chat/completions"
	}
	b, _ := json.Marshal(body)
	r, e := http.NewRequestWithContext(ctx, "POST", base+path, bytes.NewReader(b))
	if e != nil {
		return errors.New("服务地址无效")
	}
	r.Header.Set("Content-Type", "application/json")
	if kind == "Messages" {
		r.Header.Set("Anthropic-Version", "2023-06-01")
	}
	if base == "https://api.anthropic.com" {
		r.Header.Set("X-Api-Key", key)
	} else if key != "" {
		r.Header.Set("Authorization", "Bearer "+key)
	}
	if codebuddy.Match(url) {
		codebuddy.Identify(r)
	}
	client := http.Client{Timeout: 25 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, e := client.Do(r)
	if e != nil {
		return errors.New("探测失败，请检查网络或超时")
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		hint := map[int]string{401: "检查密钥", 403: "检查授权", 404: "检查模型或路径", 429: "检查限流和余额"}[res.StatusCode]
		return fmt.Errorf("%s HTTP %d %s", kind, res.StatusCode, hint)
	}
	invalid := errors.New("未观察到预期的回复格式，能力尚未确认")
	data := io.LimitReader(res.Body, 2<<20)
	if kind == "Chat SSE" {
		sc := bufio.NewScanner(data)
		text := false
		for sc.Scan() {
			line := sc.Text()
			if !strings.HasPrefix(line, "data:") {
				continue
			}
			v := strings.TrimSpace(line[5:])
			if v == "[DONE]" && text {
				return nil
			}
			var part struct {
				Choices []struct{ Delta struct{ Content string } }
			}
			if json.Unmarshal([]byte(v), &part) != nil {
				return invalid
			}
			if len(part.Choices) > 0 && part.Choices[0].Delta.Content != "" {
				text = true
			}
		}
		return invalid
	}
	var obj struct {
		Choices []struct {
			Finish  string `json:"finish_reason"`
			Message struct {
				Content string
				Calls   []struct {
					Type     string
					Function struct{ Name, Arguments string }
				} `json:"tool_calls"`
			}
		}
		Content []struct{ Text string }
		Output  []struct{ Content []struct{ Text string } }
	}
	if assess {
		raw, err := io.ReadAll(io.LimitReader(res.Body, (2<<20)+1))
		if err != nil || len(raw) > 2<<20 || json.Unmarshal(raw, &obj) != nil || len(obj.Choices) != 1 {
			return invalid
		}
		if reason := obj.Choices[0].Finish; reason == "length" || reason == "content_filter" {
			return errors.New("输出已截断或过滤，未完成评测")
		}
		msg := obj.Choices[0].Message
		if len(msg.Calls) == 0 && strings.TrimSpace(msg.Content) == "" {
			return invalid
		}
		if task.Tool != "" {
			if len(msg.Calls) != 1 || msg.Calls[0].Type != "function" || msg.Calls[0].Function.Name != task.Tool {
				return fmt.Errorf("%w · 未按要求返回一次指定工具调用", evaluation.Incorrect)
			}
			if !task.Matches(msg.Calls[0].Function.Arguments) {
				return fmt.Errorf("%w · 工具参数与预期不符", evaluation.Incorrect)
			}
		} else if len(msg.Calls) != 0 || !task.Matches(msg.Content) {
			return fmt.Errorf("%w · 输出格式或内容与预期不符", evaluation.Incorrect)
		}
		return nil
	}
	if json.NewDecoder(data).Decode(&obj) != nil {
		return invalid
	}
	switch kind {
	case "Messages":
		for _, c := range obj.Content {
			if c.Text != "" {
				return nil
			}
		}
	case "Responses":
		for _, o := range obj.Output {
			for _, c := range o.Content {
				if c.Text != "" {
					return nil
				}
			}
		}
	default:
		for _, c := range obj.Choices {
			if kind == "Chat" && c.Message.Content != "" {
				return nil
			}
			if kind == "Chat Tools" {
				for _, f := range c.Message.Calls {
					if f.Function.Name == "ping" && json.Valid([]byte(f.Function.Arguments)) {
						return nil
					}
				}
			}
		}
	}
	return invalid
}
