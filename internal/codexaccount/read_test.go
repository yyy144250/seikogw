package codexaccount

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRead(t *testing.T) {
	var w strings.Builder
	s, e := read(&w, strings.NewReader(`{"id":1,"result":{}}
{"method":"account/updated"}
{"id":2,"result":{"account":{"type":"apiKey","secret":"private"}}}
`))
	b, _ := json.Marshal(s)
	if e != nil || s.Identity == nil || s.Identity.Type != "apiKey" || strings.Contains(string(b), "private") || strings.Contains(w.String(), "rateLimits") {
		t.Fatal("unexpected account response")
	}
}
func TestIsolatedCLI(t *testing.T) {
	if testing.Short() || os.Getenv("SEIKO_TEST_CLI") != "1" {
		t.Skip()
	}
	home := t.TempDir()
	t.Setenv("CODEX_HOME", home)
	t.Setenv("HOME", home)
	t.Setenv("OPENAI_API_KEY", "")
	t.Setenv("CODEX_API_KEY", "")
	if err := os.WriteFile(filepath.Join(home, "config.toml"), []byte("cli_auth_credentials_store = 'file'\n"), 0600); err != nil {
		t.Fatal(err)
	}
	s, e := Read()
	if e != nil || s.Identity != nil {
		t.Fatal("isolated login state", e)
	}
}
