package store

import (
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
)

// 使用第 10 课的原始建表语句，确保测试起点是一份尚未带版本号的旧数据库。
func TestMigrateLegacyProviders(t *testing.T) {
	path := filepath.Join(t.TempDir(), "legacy.db")
	old, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer old.Close()
	_, err = old.Exec(`CREATE TABLE providers (name TEXT PRIMARY KEY NOT NULL,url TEXT NOT NULL,key_env TEXT NOT NULL);
 INSERT INTO providers VALUES ('personal','https://example.com/v1','SEIKOGW_PROVIDER_PERSONAL')`)
	if err != nil {
		t.Fatal(err)
	}
	if err := old.Close(); err != nil {
		t.Fatal(err)
	}
	// 第二次打开时不应再次执行已经提交的迁移。
	for i := 1; i <= 2; i++ {
		s, err := Open(path)
		if err != nil {
			t.Fatal(err)
		}
		defer s.Close()
		var version int
		if err := s.db.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
			t.Fatal(err)
		}
		if version != len(migrations) {
			t.Fatalf("升级后版本为 %d，期望 %d", version, len(migrations))
		}
		ps, err := s.Providers(t.Context())
		if err != nil || len(ps) != 1 || ps[0].Name != "personal" || ps[0].URL != "https://example.com/v1" || ps[0].KeyEnv != "SEIKOGW_PROVIDER_PERSONAL" {
			t.Fatalf("旧配置未保留 %v", err)
		}
		t.Logf("第 %d 次打开，版本 %d，原有服务商 personal 完整保留", i, version)
		if err := s.Close(); err != nil {
			t.Fatal(err)
		}
	}
}

// 模拟未来第二步写了一半时出错。第一步的建表和两个步骤里的写入都不能残留。
func TestMigrationRollback(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	failed := func(tx *sql.Tx) error {
		if _, err := tx.Exec("CREATE TABLE unfinished (id INTEGER)"); err != nil {
			t.Fatal(err)
		}
		return errors.New("simulated failure")
	}
	if err := migrate(db, []migration{baselineProviders, failed}); err == nil {
		t.Fatal("迁移应失败")
	}
	var count, version int
	if err := db.QueryRow("SELECT count(*) FROM sqlite_master WHERE type='table'").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		t.Fatal(err)
	}
	if count != 0 || version != 0 {
		t.Fatalf("回滚后表数 %d，版本 %d", count, version)
	}
	if err := migrate(db, migrations); err != nil {
		t.Fatal(err)
	}
}

// 旧程序不能把新版本数据库降级，未知旧表也不应被当成合法的 v1。
func TestMigrationRejectsUnsupported(t *testing.T) {
	for _, tc := range []struct {
		name, setup string
		want        int
	}{
		{"future", "PRAGMA user_version = 999", 999},
		{"wrong_table", "CREATE TABLE providers (name TEXT)", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "db")
			db, err := sql.Open("sqlite", path)
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			if _, err := db.Exec(tc.setup); err != nil {
				t.Fatal(err)
			}
			if s, err := Open(path); err == nil {
				s.Close()
				t.Fatal("应拒绝不支持的数据库")
			}
			var v int
			if err := db.QueryRow("PRAGMA user_version").Scan(&v); err != nil || v != tc.want {
				t.Fatalf("版本被改动 %d %v", v, err)
			}
		})
	}
}
