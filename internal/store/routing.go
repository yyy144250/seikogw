package store

// routing.go 保存别名路由、单价和绑定账号，并转换成网关可选的目标列表。

import (
	"database/sql"
	"errors"
	"github.com/yyy144250/seikogw/internal/config"
	"strings"
)

// 每条线路显式指定上游名称，同一别名可有多条不同优先级的线路。
type Route struct {
	Input    float64 // 每百万输入 Token 的美元单价。0 表示未配置
	Cache    float64 // 每百万缓存读取 Token 的美元单价
	Output   float64 // 每百万输出 Token 的美元单价
	ID       int64   // 线路稳定 ID
	Provider int64   // 所属供应商 ID
	Account  int64   // 绑定的密钥 ID。0 表示使用全部启用密钥
	Alias    string  // 客户端请求时使用的模型别名
	Model    string  // 发给上游的真实模型名
	Priority int     // 优先级，数字越小越先使用
	Weight   int     // 同优先级内的流量权重
}

func routing(tx *sql.Tx) error {
	_, e := tx.Exec(`CREATE TABLE routes(id INTEGER PRIMARY KEY AUTOINCREMENT,provider INTEGER NOT NULL REFERENCES providers(id) ON DELETE CASCADE,alias TEXT NOT NULL,model TEXT NOT NULL,priority INTEGER NOT NULL,weight INTEGER NOT NULL,UNIQUE(provider,alias,model))`)
	return e
}

// SaveRoute 新增或更新路由。指定账号必须属于该供应商。
func (s *Store) SaveRoute(r Route) error {
	if r.Account != 0 {
		var ok int
		if e := s.db.QueryRow("SELECT 1 FROM api_keys WHERE id=? AND provider_id=?", r.Account, r.Provider).Scan(&ok); e != nil {
			return errors.New("账号不属于此供应商或已删除")
		}
	}
	if min(r.Input, r.Cache, r.Output) < 0 || max(r.Input, r.Cache, r.Output) > 1000000 {
		return errors.New("单价超出范围")
	}
	if strings.TrimSpace(r.Alias) == "" || strings.TrimSpace(r.Model) == "" || strings.ContainsAny(r.Alias+r.Model, " \t\n\r") || r.Weight < 1 || r.Weight > 100 || r.Priority < 0 || r.Priority > 100 {
		return errors.New("请填写模型和别名，优先级 0–100，权重 1–100")
	}
	if r.ID != 0 {
		result, e := s.db.Exec("UPDATE routes SET provider=?,alias=?,model=?,priority=?,weight=?,pin=?,pc=?,pout=?,account=? WHERE id=?", r.Provider, r.Alias, r.Model, r.Priority, r.Weight, r.Input, r.Cache, r.Output, r.Account, r.ID)
		if e != nil {
			return e
		}
		if checkProviderAffected(result) != nil {
			return errors.New("线路已移除，请刷新")
		}
		return nil
	}
	_, e := s.db.Exec("INSERT INTO routes(provider,alias,model,priority,weight,pin,pc,pout,account) VALUES(?,?,?,?,?,?,?,?,?) ON CONFLICT(provider,alias,model,account) DO UPDATE SET priority=excluded.priority,weight=excluded.weight,pin=excluded.pin,pc=excluded.pc,pout=excluded.pout", r.Provider, r.Alias, r.Model, r.Priority, r.Weight, r.Input, r.Cache, r.Output, r.Account)
	return e
}

// DeleteRoute 按 ID 删除一条路由。
func (s *Store) DeleteRoute(id int64) error {
	_, e := s.db.Exec("DELETE FROM routes WHERE id=?", id)
	return e
}

// Routes 按别名和优先级返回全部路由。
func (s *Store) Routes() ([]Route, error) {
	rows, e := s.db.Query("SELECT id,provider,alias,model,priority,weight,pin,pc,pout,account FROM routes ORDER BY alias,priority,id")
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []Route{}
	for rows.Next() {
		var r Route
		if e = rows.Scan(&r.ID, &r.Provider, &r.Alias, &r.Model, &r.Priority, &r.Weight, &r.Input, &r.Cache, &r.Output, &r.Account); e != nil {
			return nil, e
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// Targets 把已保存路由转换成网关选路目标。
func (s *Store) Targets() ([]config.Target, error) {
	rows, e := s.Routes()
	var out []config.Target
	for _, r := range rows {
		out = append(out, config.Target{AccountID: r.Account, ProviderID: r.Provider, Model: r.Alias, UpstreamModel: r.Model, Priority: r.Priority, Weight: r.Weight, InputPerMillion: r.Input, OutputPerMillion: r.Output, CachePerMillion: r.Cache})
	}
	return out, e
}
func prices(tx *sql.Tx) error {
	_, e := tx.Exec("ALTER TABLE routes ADD COLUMN pin REAL DEFAULT 0;ALTER TABLE routes ADD COLUMN pc REAL DEFAULT 0;ALTER TABLE routes ADD COLUMN pout REAL DEFAULT 0")
	return e
}

// A missing pinned account must never turn into "all keys". Keep its numeric
// reference after deletion so the route remains inactive until explicitly edited.
func routeAccounts(tx *sql.Tx) error {
	_, err := tx.Exec(`
 CREATE TABLE routes_v10(
 id INTEGER PRIMARY KEY AUTOINCREMENT, provider INTEGER NOT NULL REFERENCES providers(id) ON DELETE CASCADE,
 alias TEXT NOT NULL, model TEXT NOT NULL, priority INTEGER NOT NULL, weight INTEGER NOT NULL,
 pin REAL DEFAULT 0, pc REAL DEFAULT 0, pout REAL DEFAULT 0,
 account INTEGER NOT NULL DEFAULT 0 CHECK(account>=0), UNIQUE(provider,alias,model,account));
 INSERT INTO routes_v10(id,provider,alias,model,priority,weight,pin,pc,pout)
 SELECT id,provider,alias,model,priority,weight,pin,pc,pout FROM routes;
 UPDATE sqlite_sequence SET seq=max(seq,coalesce((SELECT seq FROM sqlite_sequence WHERE name='routes'),0)) WHERE name='routes_v10';
 DROP TABLE routes;
 ALTER TABLE routes_v10 RENAME TO routes;`)
	return err
}
