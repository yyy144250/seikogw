package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/yyy144250/seikogw/internal/agentmcp"
	"github.com/yyy144250/seikogw/internal/store"
)

type agentAccess struct {
	mu              sync.Mutex
	host            agentmcp.Host
	db              *store.Store
	amounts, closed bool
}

type AgentAccessView struct {
	Enabled, Amounts bool
	Codex, Claude    string
	Clients          int
	Calls, LastCall  int64
}

func agentConfigs(path string) (string, string) {
	if !filepath.IsAbs(path) || strings.ContainsAny(path, "\x00\r\n\x7f") {
		return "", ""
	}
	command, _ := json.Marshal(path)
	codex := fmt.Sprintf("[mcp_servers.seikogw]\ncommand = %s\nargs = [\"mcp\"]", command)
	claude, _ := json.MarshalIndent(map[string]any{"mcpServers": map[string]any{"seikogw": map[string]any{"type": "stdio", "command": path, "args": []string{"mcp"}}}}, "", "  ")
	return codex, string(claude)
}

func (a *agentAccess) view() AgentAccessView {
	path, _ := os.Executable()
	codex, claude := agentConfigs(path)
	activity := a.host.Activity()
	return AgentAccessView{Clients: activity.Clients, Calls: activity.Calls, LastCall: activity.LastCall, Enabled: a.db != nil, Amounts: a.amounts, Codex: codex, Claude: claude}
}

func (d *Desktop) AgentAccess() AgentAccessView {
	a := &d.agent
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.view()
}

func (a *agentAccess) stop() {
	a.host.Disable()
	if a.db != nil {
		a.db.Close()
		a.db = nil
	}
	a.amounts = false
}

func (a *agentAccess) shutdown() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.closed = true
	a.stop()
}

// Changing either permission closes the old grant before attempting to
// replace it. A failed change therefore leaves no prior access behind.
func (d *Desktop) SetAgentAccess(enabled, amounts bool) (AgentAccessView, error) {
	return d.setAgentAccess(enabled, amounts, false)
}

// An old checkbox must never be able to turn a revoked grant back on.
func (d *Desktop) SetAgentAmounts(amounts bool) (AgentAccessView, error) {
	return d.setAgentAccess(true, amounts, true)
}

func (d *Desktop) setAgentAccess(enabled, amounts, requireActive bool) (AgentAccessView, error) {
	a := &d.agent
	a.mu.Lock()
	defer a.mu.Unlock()
	if requireActive && a.db == nil {
		return a.view(), errors.New("共享已停止，请重新开启")
	}
	a.stop()
	if !enabled {
		return a.view(), nil
	}
	if a.closed {
		return a.view(), errors.New("应用正在退出")
	}
	dir, err := agentmcp.Directory()
	if err != nil {
		return a.view(), err
	}
	db, err := openStore()
	if err != nil {
		return a.view(), errors.New("无法打开本机用量记录")
	}
	if err = a.host.Enable(dir, db, amounts); err != nil {
		db.Close()
		return a.view(), err
	}
	a.db, a.amounts = db, amounts
	return a.view(), nil
}
