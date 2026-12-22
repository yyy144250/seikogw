package main

import (
	"context"
	"errors"
	"os/exec"
	"runtime"
	"time"
)

// 由系统正常退出，超时或取消时不强制结束进程。
func (d *Desktop) RestartCodex(revision string) error {
	return d.restartCodex(revision, func() error {
		if runtime.GOOS != "darwin" {
			return errors.New("请手动重启 Codex")
		}
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if exec.CommandContext(ctx, "/usr/bin/osascript", "-e", `if application "Codex" is running then
 tell application "Codex" to quit
 repeat 80 times
  if not (application "Codex" is running) then exit repeat
  delay 0.25
 end repeat
 if application "Codex" is running then error "still running"
end if`).Run() != nil {
			return errors.New("未确认 Codex 已退出，请检查自动化权限或手动重启")
		}
		if exec.CommandContext(ctx, "/usr/bin/open", "-a", "Codex").Run() != nil {
			return errors.New("无法打开 Codex，请手动打开")
		}
		return nil
	})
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
