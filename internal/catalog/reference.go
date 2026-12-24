package catalog

import (
	"encoding/json"
	"errors"
	"io"
	"strings"
	"time"
)

// Reference data is optional. Never infer a reseller's rates from its model name.
var endpoints = map[string]string{
	"https://api.anthropic.com":   "anthropic",
	"https://openrouter.ai/api":   "openrouter",
	"https://api.cerebras.ai":     "cerebras",
	"https://api.openai.com":      "openai",
	"https://api.deepseek.com":    "deepseek",
	"https://api.mistral.ai":      "mistral",
	"https://api.x.ai":            "xai",
	"https://api.groq.com/openai": "groq",
}

type Reference map[string]map[string]Metadata

func ReadReference(r io.Reader) (Reference, error) {
	const limit = 24 << 20
	b, e := io.ReadAll(io.LimitReader(r, limit+1))
	var providers map[string]json.RawMessage
	if e != nil || len(b) > limit || json.Unmarshal(b, &providers) != nil {
		return nil, errors.New("模型参考库格式或大小异常")
	}
	out := Reference{}
	for _, name := range endpoints {
		var data struct {
			Models map[string]struct {
				ID, Name   string
				Release    string `json:"release_date"`
				Modalities struct{ Input []string }

				Reasoning  bool
				Tools      bool `json:"tool_call"`
				Structured bool `json:"structured_output"`
				Limit      struct{ Context, Output int }
				Cost       struct {
					Input, Output float64
					Cache         *float64 `json:"cache_read"`
				}
			}
		}
		if json.Unmarshal(providers[name], &data) != nil {
			continue
		}
		for id, m := range data.Models {
			if m.ID != id || !valid.MatchString(id) || len(m.Name) > 160 || m.Limit.Context < 1 || m.Limit.Context > 100000000 || m.Limit.Output < 0 || m.Limit.Output > m.Limit.Context {
				continue
			}
			v := Metadata{Display: m.Name, Window: m.Limit.Context, MaxOutput: m.Limit.Output}
			if _, err := time.Parse("2006-01-02", m.Release); err == nil {
				v.Release = m.Release
			}
			for _, mod := range m.Modalities.Input {
				switch mod {
				case "text", "image", "audio", "video", "pdf":
					v.Capabilities = append(v.Capabilities, mod)
				}
			}
			if m.Tools {
				v.Capabilities = append(v.Capabilities, "tools")
			}
			if m.Reasoning {
				v.Capabilities = append(v.Capabilities, "reasoning")
			}
			if m.Structured {
				v.Capabilities = append(v.Capabilities, "structured_outputs")
			}
			p := Price{Input: m.Cost.Input, Output: m.Cost.Output, Cache: m.Cost.Input}
			if m.Cost.Cache != nil {
				p.Cache = *m.Cost.Cache
			}
			if p.Valid() {
				v.Price = &p
			}
			if out[name] == nil {
				out[name] = map[string]Metadata{}
			}
			out[name][id] = v
		}
	}
	if len(out["openai"]) == 0 {
		return nil, errors.New("参考库缺少模型，已保留旧版")
	}
	return out, nil
}

func (r Reference) Supplement(url, id string, m Metadata, at int64) Metadata {
	name := endpoints[strings.TrimSuffix(strings.TrimRight(url, "/"), "/v1")]
	v, ok := r[name][id]
	if !ok || name == "" || at <= 0 {
		return m
	}
	if m.Release == "" {
		m.Release = v.Release
	}
	if m.Display == "" {
		m.Display = v.Display
	}
	if m.Window == 0 {
		m.Window = v.Window
		m.ReferenceWindow = true
	}
	if m.MaxOutput == 0 && v.MaxOutput <= m.Window {
		m.MaxOutput = v.MaxOutput
	}
	if !m.CapabilitiesReported && len(m.Capabilities) == 0 {
		m.Capabilities = v.Capabilities
	}
	if m.Price == nil && v.Price != nil {
		m.Price = v.Price
		m.ReferencePrice = true
	}
	m.ReferenceAt = at
	return m
}
