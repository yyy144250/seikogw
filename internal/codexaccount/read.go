// Package codexaccount reads display metadata through a short-lived Codex app-server.
package codexaccount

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
	Type          string
	Email         string
	PlanType      string
	WorkspaceName string
}
type Window struct {
	UsedPercent        *float64
	WindowDurationMins int
	ResetsAt           int64
}
type Limits struct {
	Primary, Secondary *Window
	PlanType           string
}
type Snapshot struct {
	Models   []Model
	Limits   *Limits
	Resets   *int
	Identity *Identity
	At       int64
}

type client struct {
	in  *json.Encoder
	out *bufio.Scanner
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
