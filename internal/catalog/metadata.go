package catalog

import (
	"encoding/json"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Metadata contains only display fields. The upstream cannot directly set gateway policy.
type Metadata struct {
	ReferenceAt                      int64
	ReferencePrice, ReferenceWindow  bool
	CapabilitiesReported             bool
	Display, Version, Owner, Release string
	Window, MaxOutput                int
	Capabilities                     []string
	Updated                          int64
	Price                            *Price
	Local                            bool
}
type Price struct{ Input, Cache, Output float64 }

func (p Price) Valid() bool {
	return p.Input > 0 && p.Output > 0 && p.Cache >= 0 && p.Input <= 1e6 && p.Output <= 1e6 && p.Cache <= 1e6
}

func number(v any) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case string:
		f, e := strconv.ParseFloat(n, 64)
		if e == nil && !math.IsNaN(f) {
			return f
		}
	}
	return -1
}
func Decode(data []byte) Metadata {
	var obj map[string]any
	if json.Unmarshal(data, &obj) != nil {
		return Metadata{}
	}
	label := func(keys ...string) string {
		for _, k := range keys {
			if v, ok := obj[k].(string); ok && len(v) <= 160 && strings.TrimSpace(v) != "" {
				return v
			}
		}
		return ""
	}
	limit := func(keys ...string) int {
		for _, k := range keys {
			if n := number(obj[k]); n > 0 && n <= 100000000 && math.Trunc(n) == n {
				return int(n)
			}
		}
		return 0
	}
	m := Metadata{Display: label("display_name", "name"), Version: label("version", "revision"), Owner: label("owned_by", "provider"), Window: limit("context_window", "context_length", "max_context_window", "max_model_len"), MaxOutput: limit("max_output_tokens", "max_completion_tokens"), Updated: time.Now().Unix()}
	for k := range obj {
		if k == "capabilities" || strings.HasPrefix(k, "supports_") {
			m.CapabilitiesReported = true
		}
	}
	caps, _ := obj["capabilities"].(map[string]any)
	for _, k := range []string{"tools", "vision", "reasoning", "audio", "structured_outputs", "streaming"} {
		if caps[k] == true || obj["supports_"+k] == true {
			m.Capabilities = append(m.Capabilities, k)
		}
	}
	for _, k := range []string{"input_modalities", "supported_parameters", "capabilities"} {
		if list, ok := obj[k].([]any); ok {
			for _, v := range list {
				if s, ok := v.(string); ok && len(s) < 40 && valid.MatchString(s) && len(m.Capabilities) < 16 && !slices.Contains(m.Capabilities, s) {
					m.Capabilities = append(m.Capabilities, s)
				}
			}
		}
	}
	// Only accept explicit USD per million fields. Ambiguous prices stay unknown.
	if p, ok := obj["pricing"].(map[string]any); ok && p["currency"] == "USD" {
		v := Price{number(p["input_per_million"]), number(p["cache_per_million"]), number(p["output_per_million"])}
		if v.Cache < 0 {
			v.Cache = v.Input
		}
		if v.Valid() {
			m.Price = &v
		}
	}
	return m
}
