package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/yyy144250/seikogw/internal/config"
)

// Never serialize KeyRef, environment variable names or OAuth identities here.
type AccountConfig struct {
	Name, URL string
	Labels    []string
}

func (s *Store) AccountConfigs() ([]AccountConfig, error) {
	rows, e := s.Catalog(context.Background())
	if e != nil {
		return nil, e
	}
	out := []AccountConfig{}
	for _, p := range rows {
		v := AccountConfig{Name: p.Name, URL: p.URL, Labels: []string{}}
		for _, k := range p.Keys {
			v.Labels = append(v.Labels, k.Name)
		}
		out = append(out, v)
	}
	return out, nil
}
func (s *Store) ImportConfigs(rows []AccountConfig) error {
	tx, e := s.db.Begin()
	if e != nil {
		return e
	}
	defer tx.Rollback()
	for _, p := range rows {
		if e = (config.Provider{Name: p.Name, URL: p.URL}).Validate(); e != nil {
			return e
		}
		var id int64
		if e = tx.QueryRow("INSERT INTO providers(name,url,enabled) VALUES(?,?,0) RETURNING id", p.Name, p.URL).Scan(&id); e != nil {
			return errors.New("供应商重名或写入失败，已取消整批导入")
		}
		for _, label := range p.Labels {
			if strings.TrimSpace(label) != label || label == "" {
				return errors.New("无效账号备注")
			}
			if _, e = tx.Exec("INSERT INTO api_keys(provider_id,name,source,ref) VALUES(?,?,'pending',?)", id, label, uuid.NewString()); e != nil {
				return errors.New("账号备注重复或写入失败")
			}
		}
	}
	return tx.Commit()
}

// Preserve the high-water mark so a stale grant cannot point at a reused slot.
func pendingSlots(tx *sql.Tx) error {
	_, e := tx.Exec(`
CREATE TABLE slots (
id INTEGER PRIMARY KEY AUTOINCREMENT, provider_id INTEGER NOT NULL REFERENCES providers(id) ON DELETE CASCADE,
name TEXT NOT NULL, source TEXT NOT NULL CHECK(source IN ('env','local','pending')),
ref TEXT NOT NULL CHECK(ref<>''),enabled INTEGER NOT NULL DEFAULT 1 CHECK(enabled IN (0,1)),
local_value TEXT NOT NULL DEFAULT '',local_url TEXT NOT NULL DEFAULT '',
CHECK((source='local' AND local_value<>'' AND local_url<>'') OR (source<>'local' AND local_value='' AND local_url='')),
UNIQUE(provider_id,name), UNIQUE(provider_id,source,ref));
INSERT INTO slots SELECT id,provider_id,name,CASE WHEN source='keychain' THEN 'pending' ELSE source END,ref,enabled,local_value,local_url FROM api_keys;
UPDATE sqlite_sequence SET seq=max(seq,coalesce((SELECT seq FROM sqlite_sequence WHERE name='api_keys'),0)) WHERE name='slots';
DROP TABLE api_keys;
ALTER TABLE slots RENAME TO api_keys;`)
	return e
}
