package main

import (
	"bytes"
	"context"
	"path/filepath"
	"strings"
	"testing"
)

// 每次调用都重新构建命令树，模拟多次独立运行 CLI。
func cli(t *testing.T, input string, fail bool, args ...string) string {
	t.Helper()
	cmd := newRootCommand(func(context.Context) error { t.Fatal("意外启动网关"); return nil })
	var b bytes.Buffer
	cmd.SetIn(strings.NewReader(input))
	cmd.SetOut(&b)
	cmd.SetArgs(args)
	if err := cmd.ExecuteContext(t.Context()); (err != nil) != fail {
		t.Fatalf("%v: %v", args, err)
	}
	return b.String()
}
func tempDB(t *testing.T) { t.Setenv("SEIKOGW_DB_PATH", filepath.Join(t.TempDir(), "test.db")) }
func TestProviderCLI(t *testing.T) {
	tempDB(t)
	cli(t, "", false, "provider", "add", "home", "http://localhost", "SEIKOGW_PROVIDER_HOME")
	cli(t, "", false, "provider", "rename", "1", "local")
	cli(t, "", false, "provider", "disable", "1")
	if got := cli(t, "", false, "provider", "list"); got != "1\t\"local\"\tenabled=false\tkeys=1\n" {
		t.Fatal(got)
	}
	cli(t, "", false, "provider", "enable", "1")
	cli(t, "", true, "provider", "enable", "0")
	cli(t, "", true, "provider", "disable", "9")
}
