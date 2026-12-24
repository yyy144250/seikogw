package main

// snapshot.go 通过系统文件选择器读取 Codex 会话用量。快照只留在内存，不写入 SQLite。

import (
	"errors"
	"github.com/yyy144250/seikogw/internal/rollout"
	"io"
	"os"
	"path/filepath"
	"sort"
)

// 不接受 WebView 指定的路径。每次读取均通过原生选择器确认。
func (d *Desktop) CodexSnapshot() (*rollout.Snapshot, error) {
	if d.chooseRollout == nil {
		return nil, errors.New("请使用桌面应用")
	}
	paths, e := d.chooseRollout()
	if e != nil {
		return nil, errors.New("无法打开文件选择器")
	}

	if len(paths) == 0 {
		return nil, nil
	}
	if len(paths) > 64 {
		return nil, errors.New("一次最多选择 64 个会话文件")
	}
	out := new(rollout.Snapshot)
	seen := map[string]bool{}
	var size int64
	var last error
	for _, path := range paths {
		name := filepath.Base(path)
		if seen[name] {
			out.Failed++
			continue
		}
		st, err := os.Lstat(path)
		if err != nil || !st.Mode().IsRegular() || filepath.Ext(path) != ".jsonl" {
			last = errors.New("请选择普通 JSONL 文件")
			out.Failed++
			continue
		}
		size += st.Size()
		if size > 256<<20 {
			return nil, errors.New("本次文件合计超过 256 MiB，请减少选择")
		}
		snap, err := readSnapshot(path, st.Size())
		if err != nil {
			last = err
			out.Failed++
			continue
		}
		seen[name] = true
		out.Files++
		out.Skipped += snap.Skipped
		out.Duplicates += snap.Duplicates
		out.Rows = append(out.Rows, snap.Rows...)
		if len(out.Rows) > 10000 {
			return nil, errors.New("本次合计超过一万条记录，请减少选择")
		}
		// 额度窗口可能被多个文件重复报告，只展示时间最新的一份。
		if snap.At > out.At {
			out.At = snap.At
			out.Limits = snap.Limits
		}
	}
	if out.Files == 0 {
		return nil, last
	}
	for _, r := range out.Rows {
		out.Totals.Add(r)
	}
	sort.SliceStable(out.Rows, func(i, j int) bool { return out.Rows[i].At > out.Rows[j].At })
	return out, nil
}
func readSnapshot(path string, size int64) (*rollout.Snapshot, error) {
	f, e := os.Open(path)
	if e != nil {
		return nil, errors.New("无法读取所选文件")
	}
	defer f.Close()
	snap, e := rollout.Read(io.LimitReader(f, size), filepath.Base(path))
	return &snap, e
}
