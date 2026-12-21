package store

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"path/filepath"
	"testing"
)

func TestLocalKeyUpgrade(t *testing.T) {
	path := filepath.Join(t.TempDir(), "local.db")
	ctx := t.Context()
	check := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	db, e := sql.Open("sqlite", path)
	check(e)
	check(migrate(db, migrations[:8]))
	_, e = db.Exec(`INSERT INTO providers(name,url) VALUES('demo','https://example.org');
 INSERT INTO api_keys(provider_id,name,source,ref,enabled) VALUES(1,'work','keychain','old',0),(1,'second','env','TEST_KEY',1);
 DELETE FROM api_keys WHERE id=2;`)
	check(e)
	check(db.Close())
	s, e := Open(path)
	check(e)
	defer s.Close()
	old, e := s.Catalog(ctx)
	check(e)
	if old[0].Keys[0].Source != "pending" {
		t.Fatal("legacy key must require re-entry")
	}
	old[0].Keys[0].Enabled = true
	if _, e = old[0].DiscoveryKey(); e == nil {
		t.Fatal("legacy key must not allow anonymous access")
	}
	const secret = "fake-test-only"
	if s.SaveLocalKey(2, 1, "", secret) == nil {
		t.Fatal("wrong provider")
	}
	check(s.SaveLocalKey(1, 1, "", secret))
	check(s.SaveLocalKey(1, 0, "new", "second-test-value"))
	rows, e := s.Catalog(ctx)
	check(e)
	keys := rows[0].Keys
	if len(keys) != 2 || keys[0].Enabled || keys[0].Name != "work" || keys[1].ID != 3 {
		t.Fatal("metadata mismatch")
	}
	data, e := json.Marshal(rows)
	check(e)
	if bytes.Contains(data, []byte(secret)) {
		t.Fatal("secret in catalog JSON")
	}
	old[0].Keys = append(old[0].Keys, keys[1])
	if got, err := old[0].DiscoveryKey(); err != nil || got != "second-test-value" {
		t.Fatal("pending key blocked local credential")
	}
	check(s.SetKeyEnabled(ctx, 1, 1, true))
	rows, e = s.Catalog(ctx)
	check(e)
	key, e := rows[0].DiscoveryKey()
	check(e)
	if key != secret {
		t.Fatal("missing local key")
	}
	rows[0].URL = "https://other.example.org"
	if _, e = rows[0].DiscoveryKey(); e == nil {
		t.Fatal("wrong URL")
	}
	check(s.Remove(1, 1))
}
