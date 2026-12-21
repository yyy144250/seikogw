package store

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
	mu     sync.RWMutex
	closed bool
	db     *Store
	ch     chan insight.Event
	done   chan struct{}
}

func (s *Store) Journal() *Journal {
	j := &Journal{db: s, ch: make(chan insight.Event, 2048), done: make(chan struct{})}
	go j.loop()
	return j
}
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
func (s *Store) History(limit int) ([]insight.Event, error) {
	rows, e := s.db.Query(`SELECT c.event,coalesce(p.project,''),coalesce(p.revision,'') FROM
 (SELECT event FROM calls ORDER BY at DESC,rowid DESC LIMIT ?) c
 LEFT JOIN project_links p ON p.task=json_extract(c.event,'$.Task.ID')
 ORDER BY json_extract(c.event,'$.At') DESC`, limit)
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
