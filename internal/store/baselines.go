package store

import (
	"encoding/json"
	"errors"
	"strings"

	"github.com/yyy144250/seikogw/internal/insight"
)

// v1 pins a single immutable observation, never a copy of the event or an
// inferred global setting. Deleting a call also forgets its baseline.
type Baseline struct {
	ID                                              int64
	Name, Request, Client, Entry, Target, ProjectID string
	At                                              int64
}

func (s *Store) ensureBaselines() error {
	_, err := s.db.Exec(`CREATE TABLE IF NOT EXISTS request_baselines_v1 (
 id INTEGER PRIMARY KEY AUTOINCREMENT,
 name TEXT NOT NULL UNIQUE,
 request TEXT NOT NULL REFERENCES calls(id) ON DELETE CASCADE
 )`)
	return err
}

func (s *Store) Baselines() ([]Baseline, error) {
	if err := s.ensureBaselines(); err != nil {
		return nil, err
	}
	rows, err := s.db.Query(`SELECT b.id,b.name,c.id,c.at,json_extract(c.event,'$.Client'),json_extract(c.event,'$.Model'),json_extract(c.event,'$.Upstream'),coalesce(p.project_id,'')
 FROM request_baselines_v1 b JOIN calls c ON c.id=b.request ` + projectJoin + ` ORDER BY c.at DESC,b.id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Baseline{}
	for rows.Next() {
		var b Baseline
		if err := rows.Scan(&b.ID, &b.Name, &b.Request, &b.At, &b.Client, &b.Entry, &b.Target, &b.ProjectID); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

func validReference(e *insight.Event) bool {
	return outlet(e) && e.Client != "" && e.Model != "" && e.Upstream != "" && e.Attempts > 0 &&
		e.StreamRequested != nil && ((*e.StreamRequested && e.StreamEnd == insight.Completed) || (!*e.StreamRequested && e.StreamEnd == insight.NonStream)) &&
		e.Result() == "success" && e.Incident() == ""
}

// SaveBaseline only accepts an ID. Read and validate the actual persisted
// observation, including completion evidence, inside the write transaction.
func (s *Store) SaveBaseline(id int64, name, request string) (int64, error) {
	name = strings.TrimSpace(name)
	if !validProjectName(name) || id < 0 || request == "" {
		return 0, errors.New("请填写 1–80 字的名称，不能包含路径")
	}
	if err := s.ensureBaselines(); err != nil {
		return 0, err
	}
	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	var raw []byte
	var e insight.Event
	if err = tx.QueryRow("SELECT event FROM calls WHERE id=?", request).Scan(&raw); err != nil || json.Unmarshal(raw, &e) != nil || e.ID != request || !validReference(&e) {
		return 0, errors.New("请选择已确认响应完成、无异常且来自已识别客户端的网关请求")
	}
	if id == 0 {
		err = tx.QueryRow(`INSERT INTO request_baselines_v1(name,request) SELECT ?,? WHERE (SELECT count(*) FROM request_baselines_v1)<100 RETURNING id`, name, request).Scan(&id)
	} else {
		err = tx.QueryRow(`UPDATE request_baselines_v1 SET name=?,request=? WHERE id=? RETURNING id`, name, request, id).Scan(&id)
	}
	if err != nil {
		return 0, errors.New("未保存，请检查名称是否重复、基线是否已删除或已达 100 条上限")
	}
	return id, tx.Commit()
}

func (s *Store) DeleteBaseline(id int64) error {
	if err := s.ensureBaselines(); err != nil {
		return err
	}
	_, err := s.db.Exec("DELETE FROM request_baselines_v1 WHERE id=?", id)
	return err
}
