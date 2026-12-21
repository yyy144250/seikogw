package main

import (
	"fmt"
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
	d.chooseRollout = func() ([]string, error) {
		if path == "" {
			return nil, nil
		}
		return []string{path}, nil
	}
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

func TestMultiSnapshot(t *testing.T) {
	dir := t.TempDir()
	a, b := filepath.Join(dir, "a.jsonl"), filepath.Join(dir, "b.jsonl")
	for i, path := range []string{a, b} {
		line := fmt.Sprintf(`{"type":"event_msg","timestamp":"2026-01-0%dT00:00:00Z","payload":{"type":"token_count","info":{"total_token_usage":{"input_tokens":9,"output_tokens":3},"last_token_usage":{"input_tokens":9,"output_tokens":3}},"rate_limits":{"primary":{"used_percent":%d,"window_minutes":300}}}}`, i+1, i+1)
		if err := os.WriteFile(path, []byte(line+"\n"+line), 0600); err != nil {
			t.Fatal(err)
		}
	}
	d := Desktop{chooseRollout: func() ([]string, error) { return []string{a, b, a, "missing.jsonl"}, nil }}
	s, err := d.CodexSnapshot()
	if err != nil || s.Files != 2 || s.Failed != 2 || s.Duplicates != 2 || len(s.Rows) != 2 || s.Rows[0].At <= s.Rows[1].At || s.Rows[0].Session == s.Rows[1].Session || *s.Limits.Primary.Used != 2 {
		t.Fatal(s, err)
	}
}
