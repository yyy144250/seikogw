package main

// model_catalog.go 为独立 Codex 启动器写单模型目录，不修改用户主目录下的 ~/.codex。

import (
	"encoding/json"
	"errors"
	"os"
	"strconv"
	"strings"
)

// 仅对用户主动开启的独立启动器写单模型目录，不修改 ~/.codex。
func (d *Desktop) ConnectProfile(model string, window int) (string, error) {
	if window < 4096 || window > 4000000 {
		return "", errors.New("上下文窗口必须在 4096 到 4000000 Token 之间")
	}
	return d.connect("codex", model, window)
}

func catalogEntry(model string, window int) map[string]any {
	// 不继承其他模型的图像、搜索和高级工具声明。推理档位仅提供已观察的 low。
	entry := map[string]any{
		"slug": model, "display_name": model, "description": "SeikoGW · Responses",
		"default_reasoning_level": "low", "supported_reasoning_levels": []map[string]string{{"effort": "low", "description": "Low"}},
		"shell_type": "unified_exec", "visibility": "list", "supported_in_api": true, "priority": 1,
		"base_instructions":         "You are a coding assistant in Codex CLI. Follow the user's instructions and project guidance. Respect tool permissions, preserve unrelated changes, and report what you verified.",
		"default_reasoning_summary": "none", "supports_reasoning_summaries": false, "support_verbosity": false,
		"truncation_policy": map[string]any{"mode": "tokens", "limit": 10000},
		"context_window":    window, "experimental_supported_tools": []string{}, "input_modalities": []string{"text"},
	}
	return entry
}
func writeCatalog(dir, model string, window int) (string, error) {
	data, e := json.Marshal(map[string]any{"models": []any{catalogEntry(model, window)}})
	if e != nil {
		return "", e
	}
	f, e := os.CreateTemp(dir, "models-*.json")
	if e != nil {
		return "", e
	}
	_, e = f.Write(data)
	if err := f.Close(); e == nil {
		e = err
	}
	if e != nil {
		os.Remove(f.Name())
		return "", e
	}
	return f.Name(), nil
}

func withCatalog(body, path string) string {
	return strings.Replace(body, "exec codex -c ", "exec codex -c "+quote("model_catalog_json="+strconv.Quote(path))+" -c ", 1)
}
