package store

// catalog.go 按稳定 ID 读取服务商和密钥清单，并处理改名与独立开关。

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/yyy144250/seikogw/internal/config"
)

// RenameProvider 只改显示名称。按 ProviderID 绑定的路由和关联密钥继续指向原记录。
func (s *Store) RenameProvider(ctx context.Context, id int64, name string) error {
	if strings.TrimSpace(name) != name || name == "" {
		return errors.New("invalid provider name")
	}
	result, err := s.db.ExecContext(ctx, "UPDATE providers SET name=? WHERE id=?", name, id)
	if err != nil {
		return err
	}
	return checkProviderAffected(result)
}

// Catalog 用一次左连接取回服务商与所有 Key，保留免密服务以及手动停用的记录。
func (s *Store) Catalog(ctx context.Context) ([]config.SavedProvider, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT p.id,p.name,p.url,p.enabled,k.id,k.name,k.source,k.ref,k.enabled,k.local_value,k.local_url
 FROM providers p LEFT JOIN api_keys k ON k.provider_id=p.id ORDER BY p.name,k.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var all []config.SavedProvider
	for rows.Next() {
		var p config.SavedProvider
		// 左连接中没有匹配 Key 时，右侧列均为 NULL。
		var id sql.NullInt64
		var name, source, ref, value, url sql.NullString
		var enabled sql.NullBool
		if err := rows.Scan(&p.ID, &p.Name, &p.URL, &p.Enabled, &id, &name, &source, &ref, &enabled, &value, &url); err != nil {
			return nil, err
		}
		if len(all) == 0 || all[len(all)-1].ID != p.ID {
			if err := (config.Provider{Name: p.Name, URL: p.URL}).Validate(); err != nil {
				return nil, err
			}
			all = append(all, p)
		}
		if id.Valid {
			// 旧版本仅保存外部引用；保留备注与开关，等待用户重新填写。
			if source.String == "keychain" {
				source.String = "pending"
				ref.String = ""
			}
			current := &all[len(all)-1]
			current.Keys = append(current.Keys, config.KeyRef{ID: id.Int64, Name: name.String, Source: source.String, Ref: ref.String, Enabled: enabled.Bool}.WithLocalValue(value.String, url.String))
		}
	}
	return all, rows.Err()
}

// AddEnvKey 保存额外的环境变量引用。default 留给第八课的兼容接口。
func (s *Store) AddEnvKey(ctx context.Context, id int64, name, ref string) error {
	if !config.ValidKeyEnv(ref) {
		return errors.New("invalid provider key reference")
	}
	return s.addKey(ctx, id, name, "env", ref)
}
func (s *Store) addKey(ctx context.Context, id int64, name, source, ref string) error {
	if name == "" || name == "default" || name != strings.TrimSpace(name) {
		return errors.New("invalid or reserved key name")
	}
	_, err := s.db.ExecContext(ctx, "INSERT INTO api_keys(provider_id,name,source,ref) VALUES(?,?,?,?)", id, name, source, ref)
	return err
}

// SetProviderEnabled 不改变各把 Key 自己的开关。
func (s *Store) SetProviderEnabled(ctx context.Context, id int64, on bool) error {
	result, err := s.db.ExecContext(ctx, "UPDATE providers SET enabled=? WHERE id=?", on, id)
	if err != nil {
		return err
	}
	return checkProviderAffected(result)
}

var ErrKeyNotFound = errors.New("API key not found")

// SetKeyEnabled 同时核对父记录和 Key ID，避免误操作另一家服务商的凭证。
func (s *Store) SetKeyEnabled(ctx context.Context, providerID, keyID int64, on bool) error {
	r, err := s.db.ExecContext(ctx, "UPDATE api_keys SET enabled=? WHERE provider_id=? AND id=?", on, providerID, keyID)
	if err != nil {
		return err
	}
	n, err := r.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrKeyNotFound
	}
	return nil
}
