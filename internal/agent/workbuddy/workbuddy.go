package workbuddy

// workbuddy.go 按模型 ID、厂商和地址改写 WorkBuddy 配置，并保留未知字段。

import (
	"bytes"
	"encoding/json"
	"errors"
	"github.com/yyy144250/seikogw/internal/agent"
)

type Adapter struct{}

// Spec 声明 WorkBuddy 使用 Chat 协议，并且可以同时接入多个模型。
func (Adapter) Spec() agent.Spec {
	return agent.Spec{ID: "workbuddy", Name: "WorkBuddy", Protocol: "chat", Multiple: true}
}

// Keep unknown fields and foreign entries as RawMessage to preserve number precision.
// WorkBuddy may encrypt apiKey on launch, so ownership relies on ID, vendor and endpoint.
func (Adapter) Render(data []byte, prev, next agent.Binding) ([]byte, error) {
	var root map[string]json.RawMessage
	var rows []json.RawMessage
	invalid := errors.New("WorkBuddy 模型文件格式异常，未覆盖")
	if data != nil {
		raw := bytes.TrimSpace(data)
		if len(raw) == 0 {
			return nil, invalid
		}
		if raw[0] == '{' {
			if json.Unmarshal(raw, &root) != nil {
				return nil, invalid
			}
			raw = root["models"]
			if raw == nil {
				raw = []byte("[]")
			}
		}
		if json.Unmarshal(raw, &rows) != nil || rows == nil {
			return nil, invalid
		}
	}
	owned := map[string]bool{}
	wanted := map[string]bool{}
	for _, m := range prev.Models {
		owned[m.ID] = true
	}
	for _, m := range next.Models {
		wanted[m.ID] = true
	}
	out := []json.RawMessage{}
	kept := map[string]json.RawMessage{}
	seen := map[string]bool{}
	for _, row := range rows {
		var v struct {
			ID, Vendor, URL string
			Local           bool
		}
		if json.Unmarshal(row, &v) != nil {
			return nil, invalid
		}
		if seen[v.ID] && (owned[v.ID] || wanted[v.ID] || kept[v.ID] != nil) {
			return nil, invalid
		}
		seen[v.ID] = true
		if owned[v.ID] {
			if v.Local || v.Vendor != "SeikoGW" || v.URL != prev.URL {
				return nil, errors.New("托管模型来源被改动，请先核对 WorkBuddy 设置")
			}
			delete(owned, v.ID)
			if wanted[v.ID] {
				// Preserve client-specific settings of retained models.
				kept[v.ID] = row
			}
			continue
		}
		if wanted[v.ID] {
			return nil, errors.New("自定义模型 ID 冲突，已保留原配置")
		}
		out = append(out, row)
	}
	if len(owned) > 0 && len(next.Models) > 0 {
		return nil, errors.New("部分已同步模型在外部删除，请断开后重新选择")
	}
	// Reorder managed entries without changing any third-party entry.
	for _, m := range next.Models {
		if r := kept[m.ID]; r != nil {
			out = append(out, r)
			continue
		}
		v := map[string]any{"id": m.ID, "name": m.Name + " · " + m.Source.Label, "url": next.URL, "vendor": "SeikoGW", "apiKey": next.Token, "supportsToolCall": true}
		if m.Context > 0 {
			v["maxInputTokens"] = m.Context
			v["contextWindow"] = map[string]any{"defaultLength": m.Context, "supportedLengths": []int{m.Context}}
		}
		b, e := json.Marshal(v)
		if e != nil {
			return nil, e
		}
		out = append(out, b)
	}
	if root == nil {
		return json.MarshalIndent(out, "", "  ")
	}
	b, e := json.Marshal(out)
	if e != nil {
		return nil, e
	}
	root["models"] = b
	return json.MarshalIndent(root, "", "  ")
}
