package main

import (
	"github.com/yyy144250/seikogw/internal/codexaccount"
	"strings"
	"testing"
)

func TestNativeCommand(t *testing.T) {
	s := codexaccount.Snapshot{Identity: &codexaccount.Identity{Type: "chatgpt"}, Models: []codexaccount.Model{{Model: "demo"}}}
	cmd, err := nativeCommand(s, "demo", "/path with spaces/codex", "/home/test", []byte("model_provider='seikogw'"))
	if err != nil || !strings.Contains(cmd, `model_provider="openai"`) || strings.Contains(cmd, "seikogw") || !strings.Contains(cmd, "-u OPENAI_API_KEY") {
		t.Fatal(cmd, err)
	}
	for _, test := range []struct{ m, c string }{{"other", ""}, {"-x", ""}, {"demo", "openai_base_url='http://localhost'"}, {"demo", "[model_providers.openai]"}} {
		if _, err := nativeCommand(s, test.m, "codex", "home", []byte(test.c)); err == nil {
			t.Fatal(test)
		}
	}
	s.Identity.Type = "apiKey"
	if _, err := nativeCommand(s, "demo", "codex", "home", nil); err == nil {
		t.Fatal("unexpected API key fallback")
	}
}
