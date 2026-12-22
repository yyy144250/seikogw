package plan

import (
	"context"
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCallback(t *testing.T) {
	q := url.Values{"state": {"ok"}, "code": {"code"}}
	if _, _, e := callback(q, "ok", ""); e == nil {
		t.Fatal("missing issued id")
	}
	if id, _, e := callback(q, "ok", "old"); e != nil || id != "old" {
		t.Fatal(e)
	}
	q.Set("client_id", "other")
	if _, _, e := callback(q, "ok", "old"); e == nil {
		t.Fatal("changed registration")
	}
	if _, _, e := callback(q, "wrong", ""); e == nil {
		t.Fatal("state mismatch")
	}
	q.Set("error", "access_denied")
	if _, _, e := callback(q, "ok", ""); e == nil {
		t.Fatal("declined")
	}
}
func TestProfiles(t *testing.T) {
	s := Store{Path: filepath.Join(t.TempDir(), "profiles")}
	v, _ := s.load()
	p := registration{Account: Account{ID: "a"}, Access: "private", Expiry: time.Now().Add(time.Hour), Scope: "chatgpt.tokens.use.direct"}
	v.Profiles = append(v.Profiles, p)
	p.ID = "b"
	p.Scope = "openid"
	v.Profiles = append(v.Profiles, p)
	if e := s.save(v); e != nil {
		t.Fatal(e)
	}
	st, _ := os.Stat(s.Path)
	if st.Mode().Perm() != 0600 {
		t.Fatal("permissions")
	}
	accounts, e := s.Accounts()
	b, _ := json.Marshal(accounts)
	if e != nil || len(accounts) != 2 || strings.Contains(string(b), "private") {
		t.Fatal("display projection")
	}
	if _, e = s.access(context.Background(), "b"); e == nil {
		t.Fatal("missing permission")
	}
	if tok, e := s.access(context.Background(), "a"); e != nil || tok != "private" {
		t.Fatal("profile")
	}
}
