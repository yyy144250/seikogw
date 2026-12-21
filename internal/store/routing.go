package store

import (
	"database/sql"
	"errors"
	"github.com/yyy144250/seikogw/internal/config"
	"strings"
)

// 每条线路显式指定上游名称，同一别名可有多条不同优先级的线路。
type Route struct {
	Input, Cache, Output float64
	ID, Provider         int64
	Alias, Model         string
	Priority, Weight     int
}

func routing(tx *sql.Tx) error {
	_, e := tx.Exec(`CREATE TABLE routes(id INTEGER PRIMARY KEY AUTOINCREMENT,provider INTEGER NOT NULL REFERENCES providers(id) ON DELETE CASCADE,alias TEXT NOT NULL,model TEXT NOT NULL,priority INTEGER NOT NULL,weight INTEGER NOT NULL,UNIQUE(provider,alias,model))`)
	return e
}
func (s *Store) SaveRoute(r Route) error {
	if min(r.Input, r.Cache, r.Output) < 0 || max(r.Input, r.Cache, r.Output) > 1000000 {
		return errors.New("单价超出范围")
	}
	if strings.TrimSpace(r.Alias) == "" || strings.TrimSpace(r.Model) == "" || strings.ContainsAny(r.Alias+r.Model, " \t\n\r") || r.Weight < 1 || r.Weight > 100 || r.Priority < 0 || r.Priority > 100 {
		return errors.New("请填写模型和别名，优先级 0–100，权重 1–100")
	}
	if r.ID != 0 {
		result, e := s.db.Exec("UPDATE routes SET provider=?,alias=?,model=?,priority=?,weight=?,pin=?,pc=?,pout=? WHERE id=?", r.Provider, r.Alias, r.Model, r.Priority, r.Weight, r.Input, r.Cache, r.Output, r.ID)
		if e != nil {
			return e
		}
		if checkProviderAffected(result) != nil {
			return errors.New("线路已移除，请刷新")
		}
		return nil
	}
	_, e := s.db.Exec("INSERT INTO routes(provider,alias,model,priority,weight,pin,pc,pout) VALUES(?,?,?,?,?,?,?,?) ON CONFLICT(provider,alias,model) DO UPDATE SET priority=excluded.priority,weight=excluded.weight,pin=excluded.pin,pc=excluded.pc,pout=excluded.pout", r.Provider, r.Alias, r.Model, r.Priority, r.Weight, r.Input, r.Cache, r.Output)
	return e
}
func (s *Store) DeleteRoute(id int64) error {
	_, e := s.db.Exec("DELETE FROM routes WHERE id=?", id)
	return e
}
func (s *Store) Routes() ([]Route, error) {
	rows, e := s.db.Query("SELECT id,provider,alias,model,priority,weight,pin,pc,pout FROM routes ORDER BY alias,priority,id")
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []Route{}
	for rows.Next() {
		var r Route
		if e = rows.Scan(&r.ID, &r.Provider, &r.Alias, &r.Model, &r.Priority, &r.Weight, &r.Input, &r.Cache, &r.Output); e != nil {
			return nil, e
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
func (s *Store) Targets() ([]config.Target, error) {
	rows, e := s.Routes()
	var out []config.Target
	for _, r := range rows {
		out = append(out, config.Target{ProviderID: r.Provider, Model: r.Alias, UpstreamModel: r.Model, Priority: r.Priority, Weight: r.Weight, InputPerMillion: r.Input, OutputPerMillion: r.Output, CachePerMillion: r.Cache})
	}
	return out, e
}
func prices(tx *sql.Tx) error {
	_, e := tx.Exec("ALTER TABLE routes ADD COLUMN pin REAL DEFAULT 0;ALTER TABLE routes ADD COLUMN pc REAL DEFAULT 0;ALTER TABLE routes ADD COLUMN pout REAL DEFAULT 0")
	return e
}
