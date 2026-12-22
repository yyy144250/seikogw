package store

// manage.go 修改服务商地址或删除密钥。已有凭证时禁止直接换地址。

import (
	"errors"
	"github.com/yyy144250/seikogw/internal/config"
)

// 地址决定凭证发往哪里。已有凭证时禁止直接换地址。
func (s *Store) Edit(id int64, name, url string) error {
	if err := (config.Provider{Name: name, URL: url}).Validate(); err != nil {
		return err
	}
	r, err := s.db.Exec("UPDATE providers SET name=?,url=? WHERE id=? AND (url=? OR NOT EXISTS(SELECT 1 FROM api_keys WHERE provider_id=?))", name, url, id, url, id)
	if err != nil {
		return err
	}
	if checkProviderAffected(r) != nil {
		return errors.New("请确认供应商仍然存在，并先移除凭证再修改地址")
	}
	return nil
}

// 删除最后一把密钥时同时停用供应商，避免意外切换为匿名访问。
func (s *Store) Remove(id, key int64) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if key == 0 {
		r, e := tx.Exec("DELETE FROM providers WHERE id=? AND NOT EXISTS(SELECT 1 FROM api_keys WHERE provider_id=?)", id, id)
		if e != nil {
			return e
		}
		if checkProviderAffected(r) != nil {
			return errors.New("请先逐一移除凭证")
		}
		return tx.Commit()
	}
	result, err := tx.Exec("DELETE FROM api_keys WHERE provider_id=? AND id=?", id, key)
	if err != nil {
		return err
	}
	if checkProviderAffected(result) != nil {
		return ErrKeyNotFound
	}
	if _, err = tx.Exec("UPDATE providers SET enabled=0 WHERE id=? AND NOT EXISTS(SELECT 1 FROM api_keys WHERE provider_id=?)", id, id); err != nil {
		return err
	}
	return tx.Commit()
}
