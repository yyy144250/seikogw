package store

// migrations.go 按固定顺序升级数据库。已发布步骤只追加，不修改、不重排。

import (
	"database/sql"
	"fmt"
	"sync"
)

// 版本号等于步骤在列表中的位置加一。已发布的步骤不修改、不重排，只在末尾追加。
type migration func(*sql.Tx) error

var migrations = []migration{baselineProviders, providerIDs, splitKeys, switches, routing, history, prices, projects, localKeys, routeAccounts, pendingSlots}

// 每次 Open 都创建独立连接池。首启时让进程内的升级依次执行，
// 避免多个事务同时读取旧版本后争用 SQLite 写锁。
var migrationMu sync.Mutex

// migrate 把版本号和表结构放进同一事务，失败时一起撤销。
func migrate(db *sql.DB, steps []migration) error {
	// 已经是当前版本时只读一次，正常打开不等待升级锁。
	var current int
	if err := db.QueryRow("PRAGMA user_version").Scan(&current); err != nil {
		return fmt.Errorf("read database version: %w", err)
	}
	if current == len(steps) {
		return nil
	}
	migrationMu.Lock()
	defer migrationMu.Unlock()
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin migration: %w", err)
	}
	// 提前返回时回滚。Commit 成功后事务已结束，Rollback 不会撤销提交。
	defer tx.Rollback()

	// 等待期间其他调用可能已经完成升级，必须在事务内重读。
	if err := tx.QueryRow("PRAGMA user_version").Scan(&current); err != nil {
		return fmt.Errorf("read database version: %w", err)
	}
	if current < 0 || current > len(steps) {
		return fmt.Errorf("unsupported database version %d (supported 0..%d)", current, len(steps))
	}
	for i := current; i < len(steps); i++ {
		version := i + 1
		if err := steps[i](tx); err != nil {
			return fmt.Errorf("apply v%d: %w", version, err)
		}
		// SQLite 的这条 PRAGMA 不接受占位符。version 仅由程序内的步骤序号生成。
		if _, err := tx.Exec(fmt.Sprintf("PRAGMA user_version = %d", version)); err != nil {
			return fmt.Errorf("record v%d: %w", version, err)
		}
	}
	return tx.Commit()
}

// baselineProviders 是第一个正式版本。新库建表，第 10 课的旧库复用原表和记录。
func baselineProviders(tx *sql.Tx) error {
	if _, err := tx.Exec(`CREATE TABLE IF NOT EXISTS providers (
  name TEXT PRIMARY KEY NOT NULL,
  url TEXT NOT NULL,
  key_env TEXT NOT NULL
 )`); err != nil {
		return err
	}

	// IF NOT EXISTS 不检查已有表的字段。列、主键或非空约束不符合时拒绝标记为 v1。
	var compatible bool
	err := tx.QueryRow(`SELECT count(*) = 3 AND
  sum(type = 'TEXT' COLLATE NOCASE AND "notnull" = 1 AND
      ((name = 'name' AND pk = 1) OR (name IN ('url','key_env') AND pk = 0))) = 3
  FROM pragma_table_info('providers')`).Scan(&compatible)
	if err != nil {
		return err
	}
	if !compatible {
		return fmt.Errorf("incompatible providers table")
	}
	return nil
}

// v2：把允许修改的名字与稳定身份分开。AUTOINCREMENT 避免删除后复用旧路由引用的 ID。
func providerIDs(tx *sql.Tx) error {
	_, err := tx.Exec(`
 CREATE TABLE providers_v2 (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT UNIQUE NOT NULL,
  url TEXT NOT NULL,
  key_env TEXT NOT NULL
 );
 INSERT INTO providers_v2(name,url,key_env) SELECT name,url,key_env FROM providers ORDER BY name;
 DROP TABLE providers;
 ALTER TABLE providers_v2 RENAME TO providers;`)
	return err
}

// v3：一行密钥只归属一家服务商。旧引用进入 default 槽位，本地免密服务保留零行。
func splitKeys(tx *sql.Tx) error {
	_, err := tx.Exec(`
 CREATE TABLE api_keys (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  provider_id INTEGER NOT NULL REFERENCES providers(id) ON DELETE CASCADE,
  name TEXT NOT NULL,
  source TEXT NOT NULL CHECK (source IN ('env','keychain')),
  ref TEXT NOT NULL CHECK (ref <> ''),
  UNIQUE(provider_id,name),
  UNIQUE(provider_id,source,ref)
 );
 INSERT INTO api_keys(provider_id,name,source,ref)
 SELECT id,'default','env',key_env FROM providers WHERE key_env <> '';
 ALTER TABLE providers DROP COLUMN key_env;`)
	return err
}

// v4：分别记录用户对服务商和单把凭证的选择，旧记录升级后维持启用。
func switches(tx *sql.Tx) error {
	_, err := tx.Exec(`
 ALTER TABLE providers ADD COLUMN enabled INTEGER NOT NULL DEFAULT 1 CHECK(enabled IN (0,1));
 ALTER TABLE api_keys ADD COLUMN enabled INTEGER NOT NULL DEFAULT 1 CHECK(enabled IN (0,1));`)
	return err
}
