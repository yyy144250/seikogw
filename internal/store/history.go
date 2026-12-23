package store

// history.go 异步批量写入用量事件，并按时间倒序读出最近记录。

import (
	"database/sql"
	"encoding/json"
	"github.com/yyy144250/seikogw/internal/insight"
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
	return s.rangeRows(limit, 0, 1<<62, 1<<62, 0)
}

type UsagePage struct {
	Rows                                   []insight.Event
	Snapshot, Count, Known, Tokens, Priced int64
	Cost                                   float64
}

func (s *Store) Usage(from, until, snapshot int64, offset int) (UsagePage, error) {
	var p UsagePage
	if snapshot == 0 {
		if e := s.db.QueryRow("SELECT coalesce(max(rowid),0) FROM calls").Scan(&snapshot); e != nil {
			return p, e
		}
	}
	p.Snapshot = snapshot
	e := s.db.QueryRow(`SELECT count(*),coalesce(sum(json_extract(event,'$.Known')),0),
coalesce(sum(CASE WHEN json_extract(event,'$.Known') THEN json_extract(event,'$.Input')+json_extract(event,'$.Output') END),0),
coalesce(sum(json_extract(event,'$.Priced')),0),coalesce(sum(CASE WHEN json_extract(event,'$.Priced') THEN json_extract(event,'$.Cost') END),0)
FROM calls WHERE at>=? AND at<? AND rowid<=?`, from, until, snapshot).Scan(&p.Count, &p.Known, &p.Tokens, &p.Priced, &p.Cost)
	if e != nil {
		return p, e
	}
	p.Rows, e = s.rangeRows(1000, from, until, snapshot, offset)
	return p, e
}
func (s *Store) rangeRows(limit int, from, until, snapshot int64, offset int) ([]insight.Event, error) {
	rows, e := s.db.Query(`SELECT c.event,coalesce(p.project,''),coalesce(p.revision,'') FROM
 (SELECT event,at,rowid AS seq FROM calls WHERE at>=? AND at<? AND rowid<=? ORDER BY at DESC,rowid DESC LIMIT ? OFFSET ?) c
 LEFT JOIN project_links p ON p.task=json_extract(c.event,'$.Task.ID')
 ORDER BY c.at DESC,c.seq DESC`, from, until, snapshot, limit, offset)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	events := []insight.Event{}
	for rows.Next() {
		var v insight.Event
		var data string
		if e = rows.Scan(&data, &v.Project, &v.Revision); e != nil {
			return nil, e
		}
		// 事件 JSON 里没有项目字段。先记下关联结果，反序列化后再写回去，避免被空值覆盖。
		project, revision := v.Project, v.Revision
		if e = json.Unmarshal([]byte(data), &v); e != nil {
			return nil, e
		}
		v.Project, v.Revision = project, revision
		events = append(events, v)
	}
	insight.Link(events)
	return events, rows.Err()
}
