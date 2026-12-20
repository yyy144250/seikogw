package store

import (
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/yyy144250/seikogw/internal/config"
)

func testStore(t *testing.T) *Store {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

// 第 12 课：从已发布的 v1 升级，改名保留身份，删除再添加则分配新身份。
func TestProviderIdentity(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "old.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := migrate(db, migrations[:1]); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("INSERT INTO providers VALUES ('personal','https://example.org','SEIKOGW_PROVIDER_MAIN')"); err != nil {
		t.Fatal(err)
	}
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	rows, err := s.Catalog(ctx)
	if err != nil || len(rows) != 1 || rows[0].ID <= 0 {
		t.Fatal("无法读取旧记录", err)
	}
	id := rows[0].ID
	if err := s.RenameProvider(ctx, id, "work"); err != nil {
		t.Fatal(err)
	}
	rows, err = s.Catalog(ctx)
	if err != nil || len(rows) != 1 || rows[0].ID != id || rows[0].Name != "work" || len(rows[0].Keys) != 1 || rows[0].Keys[0].Ref != "SEIKOGW_PROVIDER_MAIN" {
		t.Fatal("改名或密钥迁移失败", err)
	}
	if err := s.DeleteProvider(ctx, "work"); err != nil {
		t.Fatal(err)
	}
	if err := s.AddProvider(ctx, config.Provider{Name: "work", URL: "https://example.org"}); err != nil {
		t.Fatal(err)
	}
	rows, err = s.Catalog(ctx)
	if err != nil || len(rows) != 1 || rows[0].ID == id || len(rows[0].Keys) != 0 {
		t.Fatal("旧 ID 或密钥被复用", err)
	}
}

// 第 13 课：两把密钥属于同一供应商，重复引用与不存在的父记录均应被拒绝。
func TestMultipleKeys(t *testing.T) {
	ctx := t.Context()
	s := testStore(t)
	p := config.Provider{Name: "home", URL: "https://example.org", KeyEnv: "SEIKOGW_PROVIDER_A"}
	if err := s.AddProvider(ctx, p); err != nil {
		t.Fatal(err)
	}
	rows, err := s.Catalog(ctx)
	if err != nil || len(rows) != 1 {
		t.Fatal(err)
	}
	id := rows[0].ID
	if err := s.AddEnvKey(ctx, id, "backup", "SEIKOGW_PROVIDER_B"); err != nil {
		t.Fatal(err)
	}
	if s.AddEnvKey(ctx, id, "duplicate", p.KeyEnv) == nil || s.AddEnvKey(ctx, id+1, "ghost", p.KeyEnv) == nil {
		t.Fatal("重复或孤立密钥不应保存")
	}
	p.KeyEnv = "SEIKOGW_PROVIDER_C"
	if err := s.UpdateProvider(ctx, p); err != nil {
		t.Fatal(err)
	}
	rows, err = s.Catalog(ctx)
	if err != nil || len(rows[0].Keys) != 2 || rows[0].Keys[0].Ref != p.KeyEnv || rows[0].Keys[1].Name != "backup" {
		t.Fatal("默认 Key 更新影响了备用 Key", err)
	}
	if err := s.DeleteProvider(ctx, "home"); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := s.db.QueryRow("SELECT count(*) FROM api_keys").Scan(&n); err != nil || n != 0 {
		t.Fatal("仍有孤立记录", err)
	}
}
