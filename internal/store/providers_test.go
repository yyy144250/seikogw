package store

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/yyy144250/seikogw/internal/config"
)

// 关闭再打开同一个文件，排除数据只存在内存里的可能。
func TestProviderSurvivesReopen(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "seikogw.db")
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	want := config.Provider{Name: "personal", URL: "https://example.com/v1", KeyEnv: "SEIKOGW_PROVIDER_PERSONAL"}
	if err := db.AddProvider(ctx, want); err != nil {
		db.Close()
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	t.Log("已写入 personal 并关闭数据库")

	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	got, err := reopened.Providers(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0] != want {
		t.Fatalf("读回的数据不匹配 %v", got)
	}
	t.Log("重新打开文件，读回服务商", got[0].Name)
}

// 验证错误输入和重名不会破坏已保存的配置。
func TestProviderValidationAndDuplicate(t *testing.T) {
	ctx := context.Background()
	db, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	local := config.Provider{Name: "Sam's local", URL: "http://127.0.0.1:11434"}
	if err := db.AddProvider(ctx, local); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []config.Provider{
		{Name: local.Name, URL: "https://example.com"},
		{Name: "invalid", URL: local.URL, KeyEnv: "sk-fake-key"},
	} {
		if err := db.AddProvider(ctx, bad); err == nil {
			t.Fatal("应拒绝重复名称或无效密钥引用")
		}
	}
	got, err := db.Providers(ctx)
	if err != nil || len(got) != 1 || got[0] != local {
		t.Fatalf("原始配置未保留 %v %v", got, err)
	}
}

// 同时放入两条记录，才能发现 UPDATE 或 DELETE 忘记加 WHERE 的错误。
func TestUpdateAndDeleteProvider(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "providers.db")
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	personal := config.Provider{Name: "personal", URL: "https://example.com", KeyEnv: "SEIKOGW_PROVIDER_OLD"}
	local := config.Provider{Name: "local", URL: "http://localhost:11434"}
	for _, p := range []config.Provider{personal, local} {
		if err := db.AddProvider(ctx, p); err != nil {
			t.Fatal(err)
		}
	}
	personal.URL = "https://example.com/v1"
	personal.KeyEnv = "SEIKOGW_PROVIDER_NEW"
	if err := db.UpdateProvider(ctx, personal); err != nil {
		t.Fatal(err)
	}
	invalid := personal
	invalid.URL = "invalid"
	if err := db.UpdateProvider(ctx, invalid); err == nil {
		t.Fatal("应拒绝无效地址")
	}
	got, err := db.Providers(ctx)
	if err != nil || len(got) != 2 || got[0] != local || got[1] != personal {
		t.Fatalf("更新后的记录不符合预期 %v %v", got, err)
	}
	t.Log("更新 personal 成功，local 保持原样，无效更新被拒绝")

	if err := db.DeleteProvider(ctx, local.Name); err != nil {
		t.Fatal(err)
	}
	if err := db.DeleteProvider(ctx, local.Name); !errors.Is(err, ErrProviderNotFound) {
		t.Fatalf("重复删除应提示不存在，收到 %v", err)
	}
	if err := db.UpdateProvider(ctx, local); !errors.Is(err, ErrProviderNotFound) {
		t.Fatalf("修改已删除记录应提示不存在，收到 %v", err)
	}
	t.Log("删除 local 成功，再次删除或更新都返回服务商不存在")
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	got, err = reopened.Providers(ctx)
	if err != nil || len(got) != 1 || got[0] != personal {
		t.Fatalf("重开后记录不符合预期 %v %v", got, err)
	}
	t.Log("重开数据库后只剩更新后的 personal")
}
