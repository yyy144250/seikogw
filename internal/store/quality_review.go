package store

import (
	"encoding/json"
	"errors"

	"github.com/yyy144250/seikogw/internal/doctor"
	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/metering"
)

func (s *Store) QualityReview(q metering.QualityQuery) (metering.QualityReview, error) {
	var empty metering.QualityReview
	const day = 86400000
	span := q.Until - q.From
	if q.From < 0 || q.Until <= q.From || (span != day && span != 7*day && span != 30*day) || q.Model == "" || q.Snapshot <= 0 {
		return empty, errors.New("请从健康报告选择有效的复核范围")
	}
	last, err := s.ActivitySnapshot()
	if err != nil {
		return empty, err
	}
	if q.Snapshot > last {
		return empty, errors.New("健康报告已失效，请刷新")
	}
	// Created on demand. Subsequent reviews only decode the selected line.
	if _, err = s.db.Exec(`CREATE INDEX IF NOT EXISTS by_health_route_v1 ON calls(json_extract(event,'$.Provider'),json_extract(event,'$.Upstream'),at)`); err != nil {
		return empty, err
	}
	rows, err := s.db.Query(`SELECT event FROM calls WHERE json_extract(event,'$.Provider')=? AND json_extract(event,'$.Upstream')=? AND at>=? AND at<? AND rowid<=? ORDER BY at DESC,rowid DESC`, q.Provider, q.Model, q.From-span, q.Until, q.Snapshot)
	if err != nil {
		return empty, err
	}
	defer rows.Close()
	w := metering.QualityWindow{Query: q}
	for rows.Next() {
		var raw []byte
		var e insight.Event
		if err = rows.Scan(&raw); err != nil {
			return empty, err
		}
		if err = json.Unmarshal(raw, &e); err != nil {
			return empty, err
		}
		w.Add(&e)
	}
	if err = rows.Err(); err != nil {
		return empty, err
	}
	return w.Report(), nil
}

// QualityDifference compares only a pair the user chooses to inspect.
func (s *Store) QualityDifference(before, after string, snapshot int64) (doctor.Environment, error) {
	var empty doctor.Environment
	rows, err := s.db.Query("SELECT event FROM calls WHERE id IN (?,?) AND rowid<=?", before, after, snapshot)
	if err != nil {
		return empty, err
	}
	defer rows.Close()
	var a, b insight.Event
	for rows.Next() {
		var raw []byte
		var e insight.Event
		if err = rows.Scan(&raw); err != nil {
			return empty, err
		}
		if err = json.Unmarshal(raw, &e); err != nil {
			return empty, err
		}
		if e.ID == before {
			a = e
		} else if e.ID == after {
			b = e
		}
	}
	if err = rows.Err(); err != nil {
		return empty, err
	}
	if a.ID == "" || b.ID == "" || a.At >= b.At {
		return empty, errors.New("请求样本不可用，请刷新后重试")
	}
	return doctor.CompareEnvironment(&a, &b), nil
}
