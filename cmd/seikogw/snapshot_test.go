package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSnapshotConsent(t *testing.T) {
	d := new(Desktop)
	if _, e := d.CodexSnapshot(); e == nil {
		t.Fatal("未授权")
	}
	path := ""
	d.chooseRollout = func() (string, error) { return path, nil }
	if s, e := d.CodexSnapshot(); s != nil || e != nil {
		t.Fatal("取消选择")
	}
	path = filepath.Join(t.TempDir(), "one.jsonl")
	if e := os.WriteFile(path, []byte(`{"type":"event_msg","timestamp":"2026-01-01T00:00:00Z","payload":{"type":"token_count","info":{"total_token_usage":{"input_tokens":9,"output_tokens":3},"last_token_usage":{"input_tokens":9,"output_tokens":3}}}}`), 0600); e != nil {
		t.Fatal(e)
	}
	if s, e := d.CodexSnapshot(); e != nil || len(s.Rows) != 1 {
		t.Fatal(e)
	}
	if e := os.Symlink(path, path+".jsonl"); e != nil {
		t.Fatal(e)
	}
	path += ".jsonl"
	if _, e := d.CodexSnapshot(); e == nil {
		t.Fatal("不应跟随符号链接")
	}
}
