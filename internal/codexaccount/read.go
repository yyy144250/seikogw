// Package codexaccount reads display metadata through a short-lived Codex app-server.
package codexaccount

// read.go 启动短生命周期的 Codex App Server，读取登录身份和额度快照。

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os/exec"
	"time"
)

type Identity struct {
	Type          string // 登录方式，例如 chatgpt 或 apiKey
	Email         string // 登录邮箱。页面默认打码
	PlanType      string // 订阅档位
	WorkspaceName string // 工作区名称
}
type Window struct {
	UsedPercent        *float64 // 已用百分比。缺失时为空
	WindowDurationMins int      // 窗口长度，分钟
	ResetsAt           int64    // 重置时间，Unix 秒
}
type Limits struct {
	Primary   *Window // 主额度窗口
	Secondary *Window // 次额度窗口
	PlanType  string  // 额度所属订阅档位
}
type Snapshot struct {
	Models   []Model   // 原生模型列表
	Limits   *Limits   // 当前额度。查询失败时为空
	Resets   *int      // 可用重置次数
	Identity *Identity // 当前登录身份
	At       int64     // 快照时间，Unix 毫秒
}

// client 通过标准输入输出与临时 App Server 交换 JSON-RPC 消息。
type client struct {
	in  *json.Encoder  // 向 Codex 写入请求
	out *bufio.Scanner // 从 Codex 读取响应行
}

func (c client) call(id int, method string, params any, dest any) error {
	err := errors.New("Codex 未返回有效响应，请检查版本和登录状态")
	if c.in.Encode(map[string]any{"id": id, "method": method, "params": params}) != nil {
		return err
	}
	for c.out.Scan() {
		var msg struct {
			ID     *int
			Method string
			Result json.RawMessage
		}
		if json.Unmarshal(c.out.Bytes(), &msg) != nil || msg.ID == nil || *msg.ID != id || msg.Method != "" {
			continue
		}
		if len(msg.Result) == 0 || string(msg.Result) == "null" || json.Unmarshal(msg.Result, dest) != nil {
			return err
		}
		return nil
	}
	return err
}

func read(in io.Writer, out io.Reader) (Snapshot, error) {
	c := client{json.NewEncoder(in), bufio.NewScanner(out)}
	c.out.Buffer(nil, 4<<20)
	var s Snapshot
	if err := c.call(1, "initialize", map[string]any{"clientInfo": map[string]string{"name": "seikogw", "version": "1.0"}}, &struct{}{}); err != nil {
		return s, err
	}
	if err := c.in.Encode(map[string]string{"method": "initialized"}); err != nil {
		return s, errors.New("Codex 初始化失败")
	}
	var res struct{ Account *Identity }
	if err := c.call(2, "account/read", map[string]bool{"refreshToken": false}, &res); err != nil {
		return s, err
	}
	s.Identity = res.Account
	if res.Account != nil && res.Account.Type == "chatgpt" {
		var quota struct {
			RateLimits            *Limits
			RateLimitResetCredits *struct{ AvailableCount *int }
		}
		if c.call(3, "account/rateLimits/read", map[string]any{}, &quota) == nil {
			s.Limits = quota.RateLimits
			if quota.RateLimitResetCredits != nil {
				s.Resets = quota.RateLimitResetCredits.AvailableCount
			}
		}
		s.Models = c.models()
	}
	s.At = time.Now().UnixMilli()
	return s, nil
}

// Binary 查找本机可用的 Codex 可执行文件。
func Binary() (string, error) {
	var path string
	for _, name := range []string{"/Applications/ChatGPT.app/Contents/Resources/codex-cli/CodexCLI.app/Contents/MacOS/codex", "/Applications/Codex.app/Contents/Resources/codex", "codex", "/opt/homebrew/bin/codex", "/usr/local/bin/codex"} {
		if p, err := exec.LookPath(name); err == nil {
			path = p
			break
		}
	}
	if path == "" {
		return "", errors.New("未找到 Codex，请先安装 Codex CLI")
	}
	return path, nil
}

// Read 启动临时 App Server，读取登录身份、额度和原生模型列表。
func Read() (Snapshot, error) {
	path, err := Binary()
	if err != nil {
		return Snapshot{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, "app-server", "--listen", "stdio://")
	cmd.Dir = "/"
	in, err := cmd.StdinPipe()
	if err != nil {
		return Snapshot{}, err
	}
	defer in.Close()
	out, err := cmd.StdoutPipe()
	if err != nil {
		return Snapshot{}, err
	}
	if cmd.Start() != nil {
		return Snapshot{}, errors.New("无法启动 Codex 账号查询")
	}
	s, err := read(in, out)
	if ctx.Err() != nil && err != nil {
		err = errors.New("Codex 查询超时，请稍后重试")
	}
	in.Close()
	cancel()
	cmd.Wait()
	return s, err
}
