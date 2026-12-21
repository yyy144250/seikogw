package main

import (
	"errors"
	"github.com/yyy144250/seikogw/internal/rollout"
	"io"
	"os"
	"path/filepath"
)

// 不接受 WebView 指定的路径。每次读取均通过原生选择器确认。
func (d *Desktop) CodexSnapshot() (*rollout.Snapshot, error) {
	if d.chooseRollout == nil {
		return nil, errors.New("请使用桌面应用")
	}
	path, e := d.chooseRollout()
	if e != nil {
		return nil, errors.New("无法打开文件选择器")
	}
	if path == "" {
		return nil, nil
	}
	st, e := os.Lstat(path)
	if e != nil || !st.Mode().IsRegular() || filepath.Ext(path) != ".jsonl" || st.Size() > 256<<20 {
		return nil, errors.New("请选择不超过 256 MiB 的普通 JSONL 文件")
	}
	f, e := os.Open(path)
	if e != nil {
		return nil, errors.New("无法读取所选文件")
	}
	defer f.Close()
	snap, e := rollout.Read(io.LimitReader(f, st.Size()), filepath.Base(path))
	return &snap, e
}
