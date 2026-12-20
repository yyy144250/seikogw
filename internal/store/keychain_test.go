package store

import (
	"bytes"
	"fmt"
	"github.com/yyy144250/seikogw/internal/config"
	"os"
	"path/filepath"
	"testing"
)

// 测试密钥只留在内存，测试不会访问用户的系统钥匙串。
type fakeVault map[string]string

func (v fakeVault) Put(ref, url, value string) error    { v[ref+"@"+url] = value; return nil }
func (v fakeVault) Get(ref, url string) (string, error) { return v[ref+"@"+url], nil }
func (v fakeVault) Delete(ref, url string) error        { delete(v, ref+"@"+url); return nil }

func TestKeychainKey(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "keys.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := s.AddProvider(ctx, config.Provider{Name: "home", URL: "https://example.org"}); err != nil {
		t.Fatal(err)
	}
	rows, err := s.Catalog(ctx)
	if err != nil || len(rows) != 1 {
		t.Fatal(err)
	}
	id := rows[0].ID
	v := fakeVault{}
	const secret = "only-in-memory-test-value"
	if err := s.AddKeychainKey(ctx, v, id, "work", secret); err != nil {
		t.Fatal(err)
	}
	// 重名触发 SQLite 唯一约束，检查新增的凭证已清除，原凭证仍可用。
	if err := s.AddKeychainKey(ctx, v, id, "work", "duplicate"); err == nil || len(v) != 1 {
		t.Fatal("expected cleanup")
	}
	rows, err = s.Catalog(ctx)
	if err != nil || len(rows) != 1 || len(rows[0].Keys) != 1 {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil || bytes.Contains(data, []byte(secret)) {
		t.Fatal("database check failed", err)
	}
	t.Setenv("SEIKOGW_POLICY", fmt.Sprintf(`{"Targets":[{"ProviderID":%d,"Model":"demo"}]}`, id))
	cfg, err := config.LoadCatalog(rows, v)
	if err != nil || len(cfg.Policy.Targets) != 1 || cfg.Policy.Targets[0].UpstreamKey() != secret {
		t.Fatal("credential lookup failed", err)
	}
	rows[0].URL = "https://other.example.org"
	if _, err := config.LoadCatalog(rows, v); err == nil {
		t.Fatal("unexpected credential reuse")
	}
	rows[0].Keys[0].Enabled = false
	if _, err := config.LoadCatalog(rows, nil); err != nil {
		t.Fatal(err)
	}
}
