package main

// capabilities.go 声明可自动启动的客户端，以及当前网关实际开放的协议。

import "slices"

// Protocols are available gateway entry points. Model/tool support is checked separately.
type LauncherSpec struct {
	ID       string // 客户端标识，例如 codex、claude
	Name     string // 显示名
	Protocol string // 该客户端需要的网关协议
}

var launcherSpecs = []LauncherSpec{
	{"codex", "Codex CLI", "responses"},
	{"claude", "Claude Code", "messages"},
}

func (d *Desktop) protocols() []string {
	if d.planID != "" {
		return []string{"responses", "chat"}
	}
	return []string{"responses", "messages", "chat"}
}

func (d *Desktop) supportsLauncher(id string) bool {
	for _, spec := range launcherSpecs {
		if spec.ID == id {
			return slices.Contains(d.protocols(), spec.Protocol)
		}
	}
	return false
}
