package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestBudget(t *testing.T) {
	dir := t.TempDir()
	a, b := filepath.Join(dir, "a"), filepath.Join(dir, "b")
	for path, s := range map[string]string{a: "private", b: "private新增"} {
		if err := os.WriteFile(path, []byte(`{"model":"x","input":"hi","instructions":"`+s+`"}`), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for limit, want := range map[string]int{"6": 0, "5": 1, "-2": 2} {
		var output bytes.Buffer
		code := run([]string{"-json", "-max-growth", limit, a, b}, &output, &output)
		if code != want || bytes.Contains(output.Bytes(), []byte("private")) {
			t.Fatal(code, output.String())
		}
	}
}
