package main

import (
	"os"
	"strings"
	"testing"
)

func TestStopWithReportDrainsAllTasksOnArchiveFailure(t *testing.T) {
	d, _, model := buddyFixture(t, "http://127.0.0.1:12345")
	if err := d.StartUnified(freeCatalogPort(t)); err != nil {
		t.Fatal(err)
	}
	var paths []string
	for _, name := range []string{"a", "b"} {
		id, err := d.CreateRun(name, "codex", model, 2, 0)
		if err != nil {
			t.Fatal(err)
		}
		paths = append(paths, d.runs[id].launch.path)
	}
	// A malformed history must not prevent the next launcher being revoked.
	_, path, err := readRunHistory()
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(path, []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	err = d.StopWithReport()
	if err == nil || !strings.Contains(err.Error(), "网关已停止，2 个任务入口") || strings.Contains(err.Error(), path) {
		t.Fatalf("unexpected warning: %v", err)
	}
	if d.AccessKey() != "" || len(d.runs) != 0 {
		t.Fatal("gateway or tasks still active")
	}
	for _, p := range paths {
		if _, err := os.Stat(p); !os.IsNotExist(err) {
			t.Fatal("launcher retained")
		}
	}
	if b, err := os.ReadFile(path); err != nil || string(b) != "{" {
		t.Fatal("corrupt history overwritten")
	}
	if err = d.StopWithReport(); err != nil {
		t.Fatal(err)
	}
}
