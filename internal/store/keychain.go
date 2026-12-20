package store

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"strings"
)

// 凭证库和 SQLite 没有共同的事务。保留删除能力以便插入失败时补偿。
type Vault interface {
	Put(ref, url, value string) error
	Delete(ref, url string) error
}

func (s *Store) AddKeychainKey(ctx context.Context, v Vault, id int64, name, value string) error {
	if v == nil || strings.TrimSpace(value) == "" {
		return errors.New("missing vault or secret")
	}
	var url string
	if err := s.db.QueryRowContext(ctx, "SELECT url FROM providers WHERE id=?", id).Scan(&url); err != nil {
		return err
	}
	ref := uuid.NewString()
	if err := v.Put(ref, url, value); err != nil {
		return err
	}
	if err := s.addKey(ctx, id, name, "keychain", ref); err != nil {
		return errors.Join(err, v.Delete(ref, url))
	}
	return nil
}
