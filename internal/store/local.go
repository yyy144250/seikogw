package store

// local.go 把本地明文密钥写入 SQLite。重新填写时保留原编号和开关。

import (
	"database/sql"
	"errors"
	"strings"

	"github.com/google/uuid"
)

// v9 扩展来源约束。保留旧 ID 和自增水位，避免复用已经删除的密钥编号。
func localKeys(tx *sql.Tx) error {
	_, err := tx.Exec(`
 CREATE TABLE keys_v9 (
 id INTEGER PRIMARY KEY AUTOINCREMENT,
 provider_id INTEGER NOT NULL REFERENCES providers(id) ON DELETE CASCADE,
 name TEXT NOT NULL,
 source TEXT NOT NULL CHECK(source IN ('env','keychain','local')),
 ref TEXT NOT NULL CHECK(ref <> ''),
 enabled INTEGER NOT NULL DEFAULT 1 CHECK(enabled IN (0,1)),
 local_value TEXT NOT NULL DEFAULT '',
 local_url TEXT NOT NULL DEFAULT '',
 CHECK((source='local' AND local_value<>'' AND local_url<>'') OR
       (source<>'local' AND local_value='' AND local_url='')),
 UNIQUE(provider_id,name), UNIQUE(provider_id,source,ref)
 );
 INSERT INTO keys_v9(id,provider_id,name,source,ref,enabled)
 SELECT id,provider_id,name,source,ref,enabled FROM api_keys;
 UPDATE sqlite_sequence SET seq=max(seq,coalesce((SELECT seq FROM sqlite_sequence WHERE name='api_keys'),0)) WHERE name='keys_v9';
 DROP TABLE api_keys;
 ALTER TABLE keys_v9 RENAME TO api_keys;`)
	return err
}

// 重新填写时只替换指定行的来源，保留开关和备注，不操作原钥匙串条目。
func (s *Store) SaveLocalKey(id, key int64, name, value string) error {
	if value == "" || strings.TrimSpace(value) != value || strings.ContainsAny(value, "\r\n\x00") {
		return errors.New("请检查密钥是否为空或含有换行、首尾空格")
	}
	var result sql.Result
	var err error
	if key == 0 {
		if name == "" || name == "default" || strings.TrimSpace(name) != name {
			return errors.New("请检查密钥备注")
		}
		result, err = s.db.Exec(`INSERT INTO api_keys(provider_id,name,source,ref,local_value,local_url)
 SELECT id,?,'local',?,?,url FROM providers WHERE id=?`, name, uuid.NewString(), value, id)
	} else {
		result, err = s.db.Exec(`UPDATE api_keys SET source='local',ref=?,local_value=?,local_url=(SELECT url FROM providers WHERE id=?)
 WHERE provider_id=? AND id=? AND source IN ('keychain','local')`, uuid.NewString(), value, id, id, key)
	}
	if err != nil {
		return err
	}
	return checkProviderAffected(result)
}
