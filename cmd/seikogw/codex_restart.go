package main

// codex_restart.go 请求系统正常退出 Codex 或 WorkBuddy，超时后不强制杀进程。

import (
	"context"
	"errors"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

// 由系统正常退出，超时或取消时不强制结束进程。
func (d *Desktop) RestartCodex(revision string) error {
	return d.restartCodex(revision, func() error { return restartDesktopApp("Codex") })
}

// RestartWorkBuddy 在配置修订号仍匹配时请求正常退出 WorkBuddy。
func (d *Desktop) RestartWorkBuddy(revision string) error {
	return d.RestartBuddy(buddyID, revision)
}
func (d *Desktop) RestartBuddy(id, revision string) error {
	v, e := d.BuddyStatus(id)
	if e != nil {
		return e
	}
	if v.Warning != "" {
		return errors.New(v.Warning)
	}
	if v.Revision != revision {
		return errors.New("客户端配置已变化，请重新核对")
	}
	if id == codeID {
		return restartDesktopApp("CodeBuddy CN")
	}
	return restartDesktopApp("WorkBuddy")
}
func restartDesktopApp(name string) error {
	if name != "Codex" && name != "WorkBuddy" && name != "CodeBuddy CN" {
		return errors.New("未知应用")
	}
	if runtime.GOOS != "darwin" {
		return errors.New("请手动重启 " + name)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if exec.CommandContext(ctx, "/usr/bin/osascript", "-e", strings.ReplaceAll(`if application "Codex" is running then
 tell application "Codex" to quit
 repeat 80 times
  if not (application "Codex" is running) then exit repeat
  delay 0.25
 end repeat
 if application "Codex" is running then error "still running"
end if`, "Codex", name)).Run() != nil {
		return errors.New("未确认 " + name + " 已退出，请检查自动化权限或手动重启")
	}
	if exec.CommandContext(ctx, "/usr/bin/open", "-a", name).Run() != nil {
		return errors.New("无法打开 " + name + "，请手动打开")
	}
	return nil
}
func (d *Desktop) restartCodex(revision string, restart func() error) error {
	v, err := d.CodexPreview()
	if err != nil {
		return err
	}
	if revision != v.Revision || v.Connected && !v.Current {
		return errors.New("接入状态已变化，请核对配置后重试")
	}
	return restart()
}
