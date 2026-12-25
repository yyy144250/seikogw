package store

// history.go 异步批量写入用量事件，并按时间倒序读出最近记录。

import (
	"database/sql"
	"encoding/json"
	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/metering"
	"log"
	"sync"
	"time"
)

func history(tx *sql.Tx) error {
	_, e := tx.Exec("CREATE TABLE calls(id TEXT PRIMARY KEY,at INTEGER NOT NULL,event TEXT NOT NULL); CREATE INDEX by_time ON calls(at DESC)")
	return e
}

// 写队列有界。队列满时只丢弃统计，不阻塞模型输出。关闭时排空再关闭专用连接。
type Journal struct {
	mu     sync.RWMutex       // 保护关闭状态，避免关闭后继续入队
	closed bool               // 是否已停止接收新事件
	db     *Store             // 专用数据库连接
	ch     chan insight.Event // 有界写入队列
	done   chan struct{}      // 后台循环退出信号
}

// Journal 启动有界写入队列。调用方结束时必须 Close。
func (s *Store) Journal() *Journal {
	j := &Journal{db: s, ch: make(chan insight.Event, 2048), done: make(chan struct{})}
	go j.loop()
	return j
}

// Record 把用量事件放入队列。队列已满时丢弃该条统计。
func (j *Journal) Record(e insight.Event) {
	j.mu.RLock()
	defer j.mu.RUnlock()
	if j.closed {
		return
	}
	select {
	case j.ch <- e:
	default:
		log.Print("usage queue full, record dropped")
	}
}

// Close 停止接收新事件，排空队列后关闭专用数据库连接。
func (j *Journal) Close() {
	j.mu.Lock()
	if !j.closed {
		j.closed = true
		close(j.ch)
	}
	j.mu.Unlock()
	<-j.done
}
func (j *Journal) loop() {
	defer close(j.done)
	defer j.db.Close()
	timer := time.NewTicker(250 * time.Millisecond)
	defer timer.Stop()
	batch := make([]insight.Event, 0, 64)
	flush := func() {
		if len(batch) == 0 {
			return
		}
		if err := j.db.write(batch); err != nil {
			log.Printf("usage batch lost: %v", err)
		}
		batch = batch[:0]
	}
	for {
		select {
		case e, ok := <-j.ch:
			if !ok {
				flush()
				return
			}
			batch = append(batch, e)
			if len(batch) == 64 {
				flush()
			}
		case <-timer.C:
			// 即使没攒满 64 条，也定期落盘，避免少量请求长时间留在内存里。
			flush()
		}
	}
}
func (s *Store) write(batch []insight.Event) error {
	tx, e := s.db.Begin()
	if e != nil {
		return e
	}
	defer tx.Rollback()
	for _, v := range batch {
		data, e := json.Marshal(v)
		if e != nil {
			return e
		}
		if _, e = tx.Exec("INSERT INTO calls VALUES(?,?,?)", v.ID, v.At, string(data)); e != nil {
			return e
		}
	}
	return tx.Commit()
}

// History 返回最近的用量事件，并补上项目关联和会话串联。
func (s *Store) History(limit int) ([]insight.Event, error) {
	snapshot, err := s.ActivitySnapshot()
	if err != nil {
		return nil, err
	}
	return s.rangeRows(limit, 0, 1<<62, snapshot, 0)
}

type UsagePage struct {
	Density                                map[string]metering.DensityAlert `json:",omitempty"`
	Rows                                   []insight.Event
	Snapshot, Count, Known, Tokens, Priced int64
	Cost                                   float64
}

func (s *Store) Usage(from, until, snapshot int64, offset int) (UsagePage, error) {
	var density metering.DensityWindow
	a, err := s.activity(ActivityQuery{From: from, Until: until, Snapshot: snapshot, Offset: offset, Limit: 1000}, 1000, &density)
	if err != nil {
		return UsagePage{}, err
	}
	return UsagePage{Density: density.Alerts(), Rows: a.Rows, Snapshot: a.Snapshot, Count: int64(a.Count), Known: a.Totals.Known, Tokens: a.Totals.Input + a.Totals.Output, Priced: a.Totals.Priced, Cost: a.Totals.Cost}, nil
}
func (s *Store) rangeRows(limit int, from, until, snapshot int64, offset int) ([]insight.Event, error) {
	events, err := s.rangeObservations(limit, from, until, snapshot, offset)
	if err != nil {
		return nil, err
	}
	return events, s.resolveSessionParents(events, snapshot)
}

// Background alerts need bounded observations only. Resolve historical
// parent chains on demand when the user opens a request or session.
func (s *Store) rangeObservations(limit int, from, until, snapshot int64, offset int) ([]insight.Event, error) {
	rows, e := s.db.Query(`SELECT c.event,`+projectFields+` FROM
 (SELECT id,event,at,rowid AS seq FROM calls WHERE at>=? AND at<? AND rowid<=? ORDER BY at DESC,rowid DESC LIMIT ? OFFSET ?) c
 `+projectJoin+`
 ORDER BY c.at DESC,c.seq DESC`, from, until, snapshot, limit, offset)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	events := []insight.Event{}
	for rows.Next() {
		var v insight.Event
		var data, project, revision, id, source string
		if e = rows.Scan(&data, &project, &revision, &id, &source); e != nil {
			return nil, e
		}
		// 项目归属以查询时的绑定为准，切勿使用事件中的缓存值。
		if e = json.Unmarshal([]byte(data), &v); e != nil {
			return nil, e
		}
		v.Session = insight.SessionKey(&v)
		v.Problem = v.Explain()
		v.Outcome = v.Result()
		v.Project, v.Revision, v.ProjectID, v.ProjectSource = project, revision, id, source
		events = append(events, v)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return events, nil
}
