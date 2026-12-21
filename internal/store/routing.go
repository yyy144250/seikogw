package store

import (
	"database/sql"
	"errors"
	"github.com/yyy144250/seikogw/internal/config"
	"strings"
)

// 每条线路显式指定上游名称，同一别名可有多条不同优先级的线路。
type Route struct {
	ID, Provider     int64
	Alias, Model     string
	Priority, Weight int
}

func routing(tx *sql.Tx) error {
	_, e := tx.Exec(`CREATE TABLE routes(id INTEGER PRIMARY KEY AUTOINCREMENT,provider INTEGER NOT NULL REFERENCES providers(id) ON DELETE CASCADE,alias TEXT NOT NULL,model TEXT NOT NULL,priority INTEGER NOT NULL,weight INTEGER NOT NULL,UNIQUE(provider,alias,model))`)
	return e
}
func (s *Store) SaveRoute(r Route) error {
	if strings.TrimSpace(r.Alias) == "" || strings.TrimSpace(r.Model) == "" || strings.ContainsAny(r.Alias+r.Model, " \t\n\r") || r.Weight < 1 || r.Weight > 100 || r.Priority < 0 || r.Priority > 100 {
		return errors.New("请填写模型和别名，优先级 0–100，权重 1–100")
	}
	_, e := s.db.Exec("INSERT INTO routes(provider,alias,model,priority,weight) VALUES(?,?,?,?,?) ON CONFLICT(provider,alias,model) DO UPDATE SET priority=excluded.priority,weight=excluded.weight", r.Provider, r.Alias, r.Model, r.Priority, r.Weight)
	return e
}
func (s *Store) DeleteRoute(id int64) error {
	_, e := s.db.Exec("DELETE FROM routes WHERE id=?", id)
	return e
}
func (s *Store) Routes() ([]Route, error) {
	rows, e := s.db.Query("SELECT id,provider,alias,model,priority,weight FROM routes ORDER BY alias,priority,id")
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []Route{}
	for rows.Next() {
		var r Route
		if e = rows.Scan(&r.ID, &r.Provider, &r.Alias, &r.Model, &r.Priority, &r.Weight); e != nil {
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
		out = append(out, config.Target{ProviderID: r.Provider, Model: r.Alias, UpstreamModel: r.Model, Priority: r.Priority, Weight: r.Weight})
	}
	return out, e
}
