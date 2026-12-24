package main

// terminal.go 在用户选定的工作目录打开终端，并执行已经生成且内容未变的启动器。

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
)

// 仅打开已经生成且内容未变的启动器。项目目录由原生选择器提供，不拼进 AppleScript 源码。
func (d *Desktop) OpenClient(client string) error {
	if d.chooseWork == nil {
		return errors.New("请使用 macOS 桌面应用")
	}
	dir, e := d.chooseWork()
	if e != nil || dir == "" {
		return e
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	l, ok := d.launch[client]
	if run := d.runs[client]; run != nil {
		l, ok = run.launch, true
	}
	if !ok || d.srv == nil || l.Paused || (l.token == "" && d.active == 0) {
		return errors.New("请先接入并启动网关")
	}
	b, e := os.ReadFile(l.path)
	if e != nil || !bytes.Equal(b, l.content) {
		return errors.New("启动器已改变，请重新接入")
	}
	if err := d.openAt(dir, l.path); err != nil {
		return err
	}
	if l.Revision != "" {
		l.Opened = true
		d.launch[client] = l
	}
	return nil
}

func (d *Desktop) openAt(dir, path string) error {
	if d.openTerminal != nil {
		return d.openTerminal(dir, path)
	}
	if exec.Command("/usr/bin/osascript", "-e", `on run argv
 tell application "Terminal"
  do script ("cd -- " & quoted form of (item 1 of argv) & " && " & quoted form of (item 2 of argv))
  activate
 end tell
end run`, dir, path).Run() != nil {
		return errors.New("无法打开终端，请检查系统自动化权限或复制启动命令")
	}
	return nil
}
