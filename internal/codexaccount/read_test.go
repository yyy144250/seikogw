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
func TestSubscription(t *testing.T) {
	const login = `{"id":1,"result":{}}
{"id":2,"result":{"account":{"type":"chatgpt","email":"test@example.org","planType":"plus","workspaceName":"Demo"}}}
`
	var w strings.Builder
	s, e := read(&w, strings.NewReader(login+`{"id":3,"result":{"rateLimits":{"primary":{"usedPercent":0,"windowDurationMins":300,"resetsAt":500},"secondary":{"usedPercent":58,"windowDurationMins":10080}},"rateLimitResetCredits":{"availableCount":1}}}`))
	if e != nil || s.Identity.Email != "test@example.org" || s.Identity.PlanType != "plus" || s.Limits == nil || *s.Limits.Primary.UsedPercent != 0 || *s.Limits.Secondary.UsedPercent != 58 || *s.Resets != 1 || !strings.Contains(w.String(), "account/rateLimits/read") {
		t.Fatal("subscription")
	}
	s, e = read(&w, strings.NewReader(login+`{"id":3,"error":{"message":"private"}}`))
	if e != nil || s.Identity.WorkspaceName != "Demo" || s.Limits != nil || s.Resets != nil {
		t.Fatal("quota failure lost identity")
	}
}

func TestNativeModels(t *testing.T) {
	var w strings.Builder
	s, e := read(&w, strings.NewReader(`{"id":1,"result":{}}
{"id":2,"result":{"account":{"type":"chatgpt"}}}
{"id":3,"error":{"message":"unavailable"}}
{"id":4,"result":{"data":[{"model":"a","hidden":true},{"model":"b","isDefault":true}],"nextCursor":"next"}}
{"id":5,"result":{"data":[{"model":"b"},{"model":"c"}]}}
`))
	if e != nil || len(s.Models) != 2 || !s.Models[0].IsDefault || s.Models[1].Model != "c" || !strings.Contains(w.String(), `"cursor":"next"`) || !strings.Contains(w.String(), `"modelProvider":"openai"`) {
		t.Fatal("unexpected native model catalog", s.Models)
	}
}
