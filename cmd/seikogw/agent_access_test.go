//go:build darwin || linux

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/pelletier/go-toml/v2"
)

func TestAgentConfig(t *testing.T) {
	path := "/Applications/Seiko GW \"测试\".app/Contents/MacOS/SeikoGW"
	codex, claude := agentConfigs(path)
	type command struct {
		Command string
		Args    []string
	}
	var a struct {
		Servers map[string]command `toml:"mcp_servers"`
	}
	var b struct{ MCPServers map[string]command }
	if toml.Unmarshal([]byte(codex), &a) != nil || json.Unmarshal([]byte(claude), &b) != nil {
		t.Fatal(codex, claude)
	}
	for _, spec := range []command{a.Servers["seikogw"], b.MCPServers["seikogw"]} {
		if spec.Command != path || len(spec.Args) != 1 || spec.Args[0] != "mcp" {
			t.Fatal(spec)
		}
	}
}

func TestAgentAccess(t *testing.T) {
	home, err := os.MkdirTemp("/tmp", "sgw-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(home)
	t.Setenv("HOME", home)
	t.Setenv("SEIKOGW_DB_PATH", filepath.Join(home, "db"))
	d := new(Desktop)
	defer d.agent.shutdown()
	if v := d.AgentAccess(); v.Enabled || v.Amounts || v.Codex == "" {
		t.Fatal(v)
	}
	for _, p := range [][2]bool{{true, false}, {true, true}, {false, true}} {
		v, err := d.SetAgentAccess(p[0], p[1])
		if err != nil || v.Enabled != p[0] || v.Amounts != (p[0] && p[1]) {
			t.Fatal(v, err)
		}
	}
	if v, err := d.SetAgentAmounts(true); err == nil || v.Enabled || v.Amounts {
		t.Fatal("stale form reopened access", v, err)
	}
	d.agent.shutdown()
	if _, err = d.SetAgentAccess(true, true); err == nil {
		t.Fatal("enabled after shutdown")
	}
}
