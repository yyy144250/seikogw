package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/yyy144250/seikogw/internal/config"
	"github.com/yyy144250/seikogw/internal/credential"
	"github.com/yyy144250/seikogw/internal/store"
)

// databasePath 让桌面端和命令行可以共用用户目录，测试时可指定独立文件。
func databasePath() (string, error) {
	if path := os.Getenv("SEIKOGW_DB_PATH"); path != "" {
		return path, nil
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("locate user configuration directory: %w", err)
	}
	return filepath.Join(dir, "SeikoGW", "seikogw.db"), nil
}

// loadConfig 在启动时读取一次配置。由入口同时调用 store 和 config，避免两个包循环导入。
func loadConfig(ctx context.Context) (config.Config, error) {
	path, err := databasePath()
	if err != nil {
		return config.Config{}, err
	}
	// SQLite 能创建文件，但父目录需要提前准备。新建的目录只允许当前用户访问。
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return config.Config{}, fmt.Errorf("create database directory: %w", err)
	}
	db, err := store.Open(path)
	if err != nil {
		return config.Config{}, err
	}
	// Catalog 返回的是内存中的结构体切片。后续处理 HTTP 请求不需要保持数据库连接。
	defer db.Close()
	saved, err := db.Catalog(ctx)
	if err != nil {
		return config.Config{}, fmt.Errorf("read saved providers: %w", err)
	}
	return config.LoadCatalog(saved, credential.Keychain{})
}
