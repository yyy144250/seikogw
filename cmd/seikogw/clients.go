package main

// clients.go 为 Codex CLI 和 Claude Code 生成独立启动器，不改用户原有登录配置。

import (
	"bytes"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"github.com/yyy144250/seikogw/internal/config"
	"github.com/yyy144250/seikogw/internal/server"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync/atomic"
)

// 在网关会话的私有目录中管理启动器，不覆盖用户的登录态、项目规则或全局配置。
type launcher struct {
	Latest   *server.LauncherResult
	Opened   bool // Terminal accepted the launch command, not proof the CLI ran
	latest   *atomic.Pointer[server.LauncherResult]
	Revision string              // 本次安装版本，和临时授权分别生成。
	Provider int64               // 独立线路绑定的供应商。共享网关时为 0
	Account  int64               // 独立线路绑定的密钥
	Paused   bool                // 账号失效后暂停该线路，避免改用其他额度
	token    string              // 独立线路的访问密钥
	access   string              // 保存独立线路密钥的临时文件
	replace  func(config.Config) // 独立线路的热更新函数
	Command  string              // 可复制的启动命令
	Name     string              // 客户端显示名
	Model    string              // 启动时锁定的模型
	path     string              // 启动器脚本路径
	catalog  string              // Codex 单模型目录路径
	content  []byte              // 生成时的启动器内容，打开前用来核对是否被改过
	backup   []byte              // 接入前的备份
}

var safeModel = regexp.MustCompile(`^[a-zA-Z0-9_./:@+-]{1,160}$`)

func launchBody(client, model, addr string) (string, error) {
	if !safeModel.MatchString(model) || strings.HasPrefix(model, "-") {
		return "", errors.New("请填写有效的模型 ID 或别名")
	}
	if client == "claude" {
		return fmt.Sprintf(`unset ANTHROPIC_API_KEY
export ANTHROPIC_AUTH_TOKEN="$key" ANTHROPIC_BASE_URL='http://%s' ANTHROPIC_MODEL='%s'
export CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=1
exec claude --model "$ANTHROPIC_MODEL" "$@"
`, addr, model), nil
	}
	if client == "codex" {
		return fmt.Sprintf(`export SEIKO_CLIENT_KEY="$key"
# 普通终端可能没有 ChatGPT 内置 CLI 的搜索路径，优先使用用户已有的安装。
if ! command -v codex >/dev/null 2>&1; then
  for dir in /Applications/ChatGPT.app/Contents/Resources/codex-cli/CodexCLI.app/Contents/MacOS /Applications/Codex.app/Contents/Resources /opt/homebrew/bin /usr/local/bin; do
    if [ -x "$dir/codex" ] && [ -f "$dir/codex" ]; then
      export PATH="$dir:$PATH"
      break
    fi
  done
fi
if ! command -v codex >/dev/null 2>&1; then
  echo 'SeikoGW 找不到 Codex CLI。请安装后在终端执行 codex --version 确认。' >&2
  exit 127
fi
exec codex -c 'model_provider="seiko"' -c 'model_providers.seiko={name="SeikoGW",base_url="http://%s/v1",env_key="SEIKO_CLIENT_KEY",wire_api="responses"}' -m '%s' "$@"
`, addr, model), nil
	}
	return "", errors.New("未知客户端")
}
func quote(s string) string { return "'" + strings.ReplaceAll(s, "'", "'\\''") + "'" }

// Connect 为指定客户端生成启动器，并返回可复制的启动命令。
func (d *Desktop) Connect(client, model string) (string, error) {
	return d.connect(client, model, 0)
}
func (d *Desktop) connect(client, model string, window int) (string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.srv == nil || d.active == 0 {
		return "", errors.New("请先启动网关")
	}
	if !d.supportsLauncher(client) {
		return "", errors.New("当前网关不支持此启动器的协议")
	}
	if d.model != "" && model != d.model {
		return "", errors.New("该网关只允许 " + d.model)
	}
	if d.route == unifiedRoute {
		if err := d.validateLaunch(client, model); err != nil {
			return "", err
		}
	}
	if d.launch[client].token != "" {
		return "", errors.New("请先断开独立线路")
	}
	return d.installLauncher(client, model, window, "")
}
func (d *Desktop) validateLaunch(client, model string) error {
	idx, ms, _, err := d.directory()
	if err != nil {
		return err
	}
	supported := false
	for _, m := range ms {
		if m.ID == model && !idx.Hidden[model] {
			for _, spec := range launcherSpecs {
				if spec.ID == client {
					supported = spec.Protocol == "responses" && m.Responses || spec.Protocol == "messages" && m.Messages
				}
			}
			break
		}
	}
	if !supported {
		return errors.New("模型已不可用或协议不兼容，请从模型库重新选择")
	}
	return nil
}
func (d *Desktop) installLauncher(client, model string, window int, token string) (string, error) {
	body, err := launchBody(client, model, d.address)
	if token == "" && (d.planID != "" || d.route == unifiedRoute && (strings.HasPrefix(model, "chatgpt/") || strings.HasPrefix(model, "group/"))) && client == "codex" {
		body = strings.Replace(body, `wire_api="responses"`, `wire_api="responses",request_max_retries=0,stream_max_retries=0`, 1)
	}
	if err != nil {
		return "", err
	}
	if d.launch == nil {
		d.launch = map[string]launcher{}
	}
	if d.dir == "" {
		dir, e := os.MkdirTemp("", "SeikoGW-")
		if e != nil {
			return "", e
		}
		d.dir = dir
	}
	path := filepath.Join(d.dir, client)
	old, e := os.ReadFile(path)
	if e != nil && !os.IsNotExist(e) {
		return "", e
	}
	prev, exists := d.launch[client]
	if exists && !bytes.Equal(prev.content, old) {
		return "", errors.New("启动器已被手动修改，未覆盖")
	}
	if exists {
		old = prev.backup
	}
	var catalog string
	if window > 0 {
		catalog, e = writeCatalog(d.dir, model, window)
		if e != nil {
			return "", e
		}
		body = withCatalog(body, catalog)
	}
	shared := token == ""
	var latest *atomic.Pointer[server.LauncherResult]
	var revision string
	if shared {
		revision = uuid.NewString()
		token = uuid.NewString()
	}
	// Publish the script last. An old terminal keeps its grant until shutdown.
	access := filepath.Join(d.dir, client+"-"+uuid.NewString()+".key")
	published := false
	defer func() {
		if !published {
			os.Remove(access)
			if catalog != "" {
				os.Remove(catalog)
			}
			if shared {
				d.clients.entries.Delete(token)
			}
		}
	}()
	if e = os.WriteFile(access, []byte(token), 0600); e != nil {
		return "", e
	}
	if shared {
		latest = new(atomic.Pointer[server.LauncherResult])
		entry := server.Launcher{ConfiguredWindow: window, Latest: latest, Client: client, Revision: revision, Model: model}
		d.clients.entries.Store(token, server.LauncherHandler(d.shared, entry, token, d.token))
	}
	content := []byte("#!/bin/sh\nset -eu\nkey=$(cat " + quote(access) + ")\n" + body)
	if e = atomicWrite(path, content); e != nil {
		return "", e
	}
	published = true
	if exists {
		os.Remove(prev.access)
	}
	if prev.catalog != "" {
		os.Remove(prev.catalog)
	}
	l := launcher{latest: latest, Revision: revision, access: access, Command: quote(path), Name: client, Model: model, path: path, catalog: catalog, content: content, backup: old}
	if shared {
		if d.launchKeys == nil {
			d.launchKeys = map[string]string{}
		}
		d.launchKeys[revision] = token
	}
	d.launch[client] = l
	return l.Command, nil
}
func atomicWrite(path string, data []byte) error {
	f, e := os.CreateTemp(filepath.Dir(path), ".stage-")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = f.Write(data)
	if closeErr := f.Close(); e == nil {
		e = closeErr
	}
	if e != nil {
		return e
	}
	if e = os.Chmod(f.Name(), 0700); e != nil {
		return e
	}
	return os.Rename(f.Name(), path)
}

// Disconnect 删除该客户端的启动器，并停止对应独立线路。
func (d *Desktop) Disconnect(client string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	l, ok := d.launch[client]
	if !ok {
		return nil
	}
	data, e := os.ReadFile(l.path)
	if e != nil {
		return e
	}
	if !bytes.Equal(data, l.content) {
		return errors.New("启动器已变化，未覆盖")
	}
	if len(l.backup) > 0 {
		e = atomicWrite(l.path, l.backup)
	} else {
		e = os.Remove(l.path)
	}
	if e == nil {
		if l.catalog != "" {
			os.Remove(l.catalog)
		}
		if l.token != "" {
			d.clients.entries.Delete(l.token)
		}
		os.Remove(l.access)
		delete(d.launch, client)
	}
	return e
}
func (d *Desktop) clearClients() {
	if d.dir != "" {
		// Existing terminal sessions retain their shared grant until gateway shutdown.
		for _, key := range d.launchKeys {
			d.clients.entries.Delete(key)
		}
		d.launchKeys = nil
		for _, l := range d.projectLaunches {
			os.Remove(l.path)
			os.Remove(l.access)
		}
		d.projectLaunches = nil
		for _, l := range d.launch {
			os.Remove(l.path)
			if l.token != "" {
				d.clients.entries.Delete(l.token)
			}
			os.Remove(l.access)
			if l.catalog != "" {
				os.Remove(l.catalog)
			}
		}
		os.Remove(d.dir)
	}
	d.launch = nil
	d.dir = ""
}
