// Package tracedb is the local, standalone SeikoTrace journal. It has no
// access to SeikoGW accounts, conversation history or gateway configuration.
package tracedb

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"net/url"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"

	"github.com/yyy144250/seikogw/pkg/apptrace"
)

var (
	ErrDenied   = errors.New("无效的应用写入凭证")
	ErrConflict = errors.New("运行或网关请求编号已被使用")
	ErrExists   = errors.New("应用与环境已注册，更新写入凭证请显式使用 -rotate")
	ErrScope    = errors.New("请先注册应用与环境")
)

type Store struct{ db *sql.DB }

func Path() (string, error) {
	if path := os.Getenv("SEIKO_TRACE_DB"); path != "" {
		return path, nil
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "SeikoGW", "traces.db"), nil
}

const schema = `
CREATE TABLE IF NOT EXISTS apps (
 id INTEGER PRIMARY KEY, app TEXT NOT NULL, env TEXT NOT NULL,
 digest BLOB NOT NULL UNIQUE, UNIQUE(app,env)
);
CREATE TABLE IF NOT EXISTS prices (
 scope INTEGER NOT NULL REFERENCES apps(id), provider TEXT NOT NULL, model TEXT NOT NULL,
 pin REAL NOT NULL, pcache REAL NOT NULL, pout REAL NOT NULL, PRIMARY KEY(scope,provider,model)
);
CREATE TABLE IF NOT EXISTS runs (
 id INTEGER PRIMARY KEY AUTOINCREMENT, scope INTEGER NOT NULL REFERENCES apps(id),
 trace TEXT NOT NULL, name TEXT NOT NULL, status TEXT NOT NULL,
 started INTEGER NOT NULL, duration INTEGER NOT NULL, dropped INTEGER NOT NULL,
 digest BLOB NOT NULL, UNIQUE(scope,trace)
);
CREATE INDEX IF NOT EXISTS recent_runs ON runs(scope, started DESC, id DESC);
CREATE TABLE IF NOT EXISTS spans (
 run INTEGER NOT NULL REFERENCES runs(id) ON DELETE CASCADE, pos INTEGER NOT NULL,
 scope INTEGER NOT NULL REFERENCES apps(id), span TEXT NOT NULL, parent TEXT NOT NULL,
 kind TEXT NOT NULL, name TEXT NOT NULL, status TEXT NOT NULL, start INTEGER NOT NULL, duration INTEGER NOT NULL,
 provider TEXT NOT NULL, model TEXT NOT NULL, request TEXT NOT NULL,
 input INTEGER, output INTEGER, cached INTEGER, reasoning INTEGER,
 pin REAL, pcache REAL, pout REAL, cost REAL, PRIMARY KEY(run,pos)
);
CREATE UNIQUE INDEX IF NOT EXISTS own_request ON spans(scope,request) WHERE request <> '';
PRAGMA application_id=1398035011;
PRAGMA user_version=1;`

func Open(path string) (*Store, error) {
	path, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	if err = os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return nil, err
	}
	// Create the database owner-only even on machines with a permissive umask.
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	if err = file.Close(); err != nil {
		return nil, err
	}
	u := url.URL{Scheme: "file", Path: filepath.ToSlash(path)}
	db, err := sql.Open("sqlite", u.String()+"?_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(4)
	if err = initialize(db); err != nil {
		db.Close()
		return nil, err
	}
	return &Store{db}, nil
}

func initialize(db *sql.DB) error {
	var version, app, tables int
	// Read the schema and identity together, including on simultaneous first opens.
	err := db.QueryRow(`SELECT user_version,application_id,
 (SELECT count(*) FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%')
 FROM pragma_user_version,pragma_application_id`).Scan(&version, &app, &tables)
	if err != nil {
		return err
	}
	if version == 1 && app == 1398035011 {
		return nil
	}
	if version != 0 || app != 0 || tables != 0 {
		return errors.New("请选择空文件或兼容的 SeikoTrace 数据库")
	}
	if _, err = db.Exec("PRAGMA journal_mode=WAL"); err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.Exec(schema); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) Close() error { return s.db.Close() }

// Register returns a random write-only secret once. Rotation preserves scope,
// historical prices and traces. The journal stores only the token digest.
func (s *Store) Register(ctx context.Context, scope apptrace.Scope, rotate bool) (string, error) {
	var token string
	err := s.Issue(ctx, scope, rotate, func(k string) error { token = k; return nil })
	if err != nil {
		return "", err
	}
	return token, nil
}

// Issue changes the active credential only if the caller can deliver it. The
// callback must not use this store or wait on a user prompt while writing.
func (s *Store) Issue(ctx context.Context, scope apptrace.Scope, rotate bool, deliver func(string) error) error {
	if deliver == nil {
		return ErrDenied
	}
	if !scope.Valid() {
		return apptrace.ErrInvalid
	}
	var secret [32]byte
	if _, err := rand.Read(secret[:]); err != nil {
		return err
	}
	key := hex.EncodeToString(secret[:])
	digest := sha256.Sum256([]byte(key))
	query := "INSERT INTO apps(app,env,digest) VALUES(?,?,?) ON CONFLICT(app,env) DO NOTHING"
	if rotate {
		query = "INSERT INTO apps(app,env,digest) VALUES(?,?,?) ON CONFLICT(app,env) DO UPDATE SET digest=excluded.digest"
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, query, scope.App, scope.Environment, digest[:])
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrExists
	}
	if err = deliver(key); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) Apps(ctx context.Context) ([]apptrace.Scope, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT app,env FROM apps ORDER BY app,env")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []apptrace.Scope{}
	for rows.Next() {
		var a apptrace.Scope
		if err = rows.Scan(&a.App, &a.Environment); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (s *Store) SetPrice(ctx context.Context, scope apptrace.Scope, provider, model string, p apptrace.Price) error {
	if !scope.Valid() || !apptrace.ValidID(provider) || !apptrace.ValidName(model) || !p.Valid() {
		return apptrace.ErrInvalid
	}
	res, err := s.db.ExecContext(ctx, `INSERT INTO prices(scope,provider,model,pin,pcache,pout)
 SELECT id,?,?,?,?,? FROM apps WHERE app=? AND env=?
 ON CONFLICT(scope,provider,model) DO UPDATE SET pin=excluded.pin,pcache=excluded.pcache,pout=excluded.pout`, provider, model, p.Input, p.Cached, p.Output, scope.App, scope.Environment)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrScope
	}
	return nil
}

type Rate struct {
	Provider string `json:"provider"`
	Model    string `json:"model"`
	apptrace.Price
}

func (s *Store) Prices(ctx context.Context, a apptrace.Scope) ([]Rate, error) {
	if !a.Valid() {
		return nil, apptrace.ErrInvalid
	}
	rows, err := s.db.QueryContext(ctx, `SELECT provider,model,pin,pcache,pout FROM prices p JOIN apps a ON a.id=p.scope
 WHERE a.app=? AND a.env=? ORDER BY provider,model`, a.App, a.Environment)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Rate{}
	for rows.Next() {
		var rate Rate
		if err = rows.Scan(&rate.Provider, &rate.Model, &rate.Input, &rate.Cached, &rate.Output); err != nil {
			return nil, err
		}
		out = append(out, rate)
	}
	return out, rows.Err()
}
