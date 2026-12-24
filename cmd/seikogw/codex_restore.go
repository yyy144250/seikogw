package main

// codex_restore.go 在断开接入时还原 Codex 配置。用户后来改过的字段会保留。

import (
	"bytes"
	"crypto/sha256"
	"reflect"
	"slices"

	"github.com/pelletier/go-toml/v2"
	"github.com/pelletier/go-toml/v2/unstable"
	"github.com/yyy144250/seikogw/internal/server"
)

// 用当前令牌重建接入时的文件并核对旧备份摘要，无需另存明文令牌。
func (f appFiles) restoreConfig() ([]byte, bool) {
	a := f.saved
	if !f.exists {
		return nil, false
	}
	// 文件仍与接入时完全一致，直接还原备份原文。
	if sha256.Sum256(f.data) == a.Applied {
		return a.Original, true
	}
	var current, original, applied map[string]any
	if toml.Unmarshal(f.data, &current) != nil || toml.Unmarshal(a.Original, &original) != nil {
		return nil, false
	}
	providers, _ := current["model_providers"].(map[string]any)
	gateway, _ := providers["seikogw"].(map[string]any)
	token, _ := gateway["experimental_bearer_token"].(string)
	if a.Login {
		headers, _ := gateway["http_headers"].(map[string]any)
		token, _ = headers[server.CodexLoginHeader].(string)
	}
	// 用当前令牌重建接入结果。只有重建后的摘要仍等于备份时，才说明托管字段没被改过。
	data, err := a.render(token)
	if !a.Separate && !a.Login {
		data = f.withMenu(data, a.IDs)
	}
	if err != nil || sha256.Sum256(data) != a.Applied || toml.Unmarshal(data, &applied) != nil {
		return nil, false
	}
	expected, _ := applied["model_providers"].(map[string]any)
	if !reflect.DeepEqual(gateway, expected["seikogw"]) {
		return nil, false
	}
	managed := map[string]bool{}
	selected, _ := current["model"].(string)
	if a.Login {
		if a.BuiltinID != "" {
			if current["openai_base_url"] != applied["openai_base_url"] {
				return nil, false
			}
			managed["openai_base_url"] = true
		}
		// Preserve later native selections. Remove only a managed gateway ID.
		managed["model"] = slices.Contains(a.IDs, selected)
		managed["model_provider"] = current["model_provider"] == "seikogw"
	} else if !a.Separate {
		if len(a.IDs) > 0 && current["model_catalog_json"] != f.menuPath() {
			return nil, false
		}
		if current["model_provider"] != "seikogw" || (selected != a.Model && !slices.Contains(a.IDs, selected)) {
			return nil, false
		}
		managed["model"], managed["model_provider"] = true, true
		managed["model_catalog_json"] = len(a.IDs) > 0
	}

	// 按语法节点定位，避免误删多行字符串或其他表中的同名字段。
	var p unstable.Parser
	p.Reset(f.data)
	var out bytes.Buffer
	pos := 0
	top, inside := true, false
	for p.NextExpression() {
		n := p.Expression()
		k := n.Key()
		if !k.Next() {
			return nil, false
		}
		first := k.Node()
		name := string(first.Data)
		if n.Kind != unstable.KeyValue {
			top = false
			inside = name == "model_providers" && k.Next() && string(k.Node().Data) == "seikogw" && (!k.Next() || a.Login && string(k.Node().Data) == "http_headers" && !k.Next())
		}
		managedDefault := top && managed[name] && !k.Next()
		if !inside && !managedDefault {
			continue
		}
		start := int(first.Raw.Offset)
		end := start
		if n.Kind == unstable.KeyValue {
			raw := n.Value().Raw
			end = int(raw.Offset + raw.Length)
			// The TOML parser may omit the source span for boolean literals.
			if inside && raw.Length == 0 {
				end = start
			}
			if top && original[name] != nil {
				start = int(raw.Offset)
				out.Write(f.data[pos:start])
				// 原始字符串交给 TOML 编码器转义。
				encoded, err := toml.Marshal(map[string]any{"v": original[name]})
				if err != nil {
					return nil, false
				}
				_, value, ok := bytes.Cut(encoded, []byte("="))
				if !ok {
					return nil, false
				}
				out.Write(bytes.TrimSpace(value))
				pos = end
				continue
			}
		}
		start = bytes.LastIndexByte(f.data[:start], '\n') + 1
		if start < pos || end < start {
			return nil, false
		}
		out.Write(f.data[pos:start])
		pos = len(f.data)
		if i := bytes.IndexByte(f.data[end:], '\n'); i >= 0 {
			pos = end + i + 1
		}
	}
	out.Write(f.data[pos:])
	// 只有结果与预期逐项一致才允许写回。不支持的布局保留备份。
	delete(providers, "seikogw")
	check := make(map[string]any)
	if p.Error() != nil || toml.Unmarshal(out.Bytes(), &check) != nil {
		return nil, false
	}
	if len(providers) == 0 && check["model_providers"] == nil {
		delete(current, "model_providers")
	}
	for key, remove := range managed {
		if !remove {
			continue
		}
		delete(current, key)
		if v, ok := original[key]; ok {
			current[key] = v
		}
	}

	if !a.Existed && len(bytes.TrimSpace(out.Bytes())) == 0 && len(current) == 0 {
		return nil, true
	}
	return out.Bytes(), reflect.DeepEqual(check, current)
}
