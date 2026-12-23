// Package store 管理本地 SQLite 文件，供命令行和桌面端共用。
package store

// providers.go 打开 SQLite，并保留早期按名称管理服务商的接口。

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/yyy144250/seikogw/internal/config"
	// 匿名导入让驱动注册到 database/sql，下面就能用名字 sqlite 打开数据库。
	_ "modernc.org/sqlite"
)

// Store 持有数据库连接池。使用完毕后由调用方调用 Close。
// db 是 SQLite 连接池。
type Store struct{ db *sql.DB }

// Open 首次使用时创建服务商表，再次打开时保留已有记录。
func Open(path string) (*Store, error) {
	if path == "" {
		return nil, errors.New("database path is required")
	}
	// SQLite 外键开关按连接生效。让驱动在每次建连时开启，级联删除才能可靠工作。
	sep := "?"
	if strings.Contains(path, "?") {
		sep = "&"
	}
	db, err := sql.Open("sqlite", path+sep+"_pragma=foreign_keys(1)&_pragma=busy_timeout(3000)")
	if err != nil {
		return nil, fmt.Errorf("open SQLite: %w", err)
	}
	// 本地工具先用一个连接串行执行读写，避免多个写操作争用文件。
	db.SetMaxOpenConns(1)
	// 在交给业务代码之前完成升级，失败时释放连接并阻止启动。
	if err := migrate(db, migrations); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate SQLite: %w", err)
	}
	return &Store{db: db}, nil
}

// Close 释放数据库连接，保留磁盘上的数据。
func (s *Store) Close() error { return s.db.Close() }

// AddProvider 和 UpdateProvider 保留旧接口，只管理 default 环境变量槽位。
func (s *Store) AddProvider(ctx context.Context, p config.Provider) error {
	return s.saveProvider(ctx, p, true)
}

// UpdateProvider 按名称更新已有服务商，只管理 default 环境变量槽位。
func (s *Store) UpdateProvider(ctx context.Context, p config.Provider) error {
	return s.saveProvider(ctx, p, false)
}

var ErrProviderNotFound = errors.New("provider not found")

// 服务商信息和默认凭证一起提交。若名称或引用冲突，整次修改回滚。
func (s *Store) saveProvider(ctx context.Context, p config.Provider, create bool) error {
	if err := p.Validate(); err != nil {
		return err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	query := "UPDATE providers SET url=? WHERE name=? RETURNING id"
	if create {
		query = "INSERT INTO providers(url,name) VALUES(?,?) RETURNING id"
	}
	var id int64
	err = tx.QueryRowContext(ctx, query, p.URL, p.Name).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrProviderNotFound
	}
	if err != nil {
		return fmt.Errorf("save provider: %w", err)
	}
	if p.KeyEnv == "" {
		_, err = tx.ExecContext(ctx, "DELETE FROM api_keys WHERE provider_id=? AND name='default' AND source='env'", id)
	} else {
		_, err = tx.ExecContext(ctx, `INSERT INTO api_keys(provider_id,name,source,ref) VALUES(?,'default','env',?)
 ON CONFLICT(provider_id,name) DO UPDATE SET ref=excluded.ref`, id, p.KeyEnv)
	}
	if err != nil {
		return fmt.Errorf("save default key: %w", err)
	}
	return tx.Commit()
}

// Providers 保留第八课的简化视图。启动时使用 Catalog 取回完整清单。
func (s *Store) Providers(ctx context.Context) ([]config.Provider, error) {
	all, err := s.Catalog(ctx)
	if err != nil {
		return nil, err
	}
	var result []config.Provider
	for _, row := range all {
		p := config.Provider{Name: row.Name, URL: row.URL}
		for _, k := range row.Keys {
			if k.Name == "default" && k.Source == "env" {
				p.KeyEnv = k.Ref
			}
		}
		result = append(result, p)
	}
	return result, nil
}

// DeleteProvider 只删除数据库中的配置，不会修改系统环境变量。
func (s *Store) DeleteProvider(ctx context.Context, name string) error {
	result, err := s.db.ExecContext(ctx, `DELETE FROM providers WHERE name = ?`, name)
	if err != nil {
		return fmt.Errorf("delete provider: %w", err)
	}
	return checkProviderAffected(result)
}

// checkProviderAffected 检查本次写操作的结果。SQL 执行成功时也可能没有匹配的记录。
// name 有唯一约束，一次最多匹配一行，无需提前再做一次 SELECT。
func checkProviderAffected(result sql.Result) error {
	count, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("read affected provider count: %w", err)
	}
	if count == 0 {
		return ErrProviderNotFound
	}
	return nil
}
