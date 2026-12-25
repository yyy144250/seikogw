package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/yyy144250/seikogw/internal/doctor"
	"github.com/yyy144250/seikogw/internal/insight"
)

type EnvironmentCheck struct {
	Request    string
	At         int64
	Difference doctor.Environment
}

// With no explicit second request, select the latest recorded call in a
// bounded window. This is an observation, not a claim about recovery.
func (s *Store) environmentPair(id int64, request, other string) (a, b insight.Event, err error) {
	var raw []byte
	err = s.db.QueryRow(`SELECT c.event FROM request_baselines_v1 b JOIN calls c ON c.id=b.request WHERE b.id=? AND b.request=?`, id, request).Scan(&raw)
	if err != nil || json.Unmarshal(raw, &a) != nil || !validReference(&a) {
		return a, b, errors.New("基线已失效，请重新选择")
	}
	if other == "" {
		now := time.Now()
		err = s.db.QueryRow(`SELECT event FROM calls WHERE at>? AND at<=?
 AND json_extract(event,'$.Client')=? AND json_extract(event,'$.Model')=?
 AND coalesce(json_extract(event,'$.Purpose'),'')=?
 AND coalesce(json_extract(event,'$.OriginDevice'),'')=?
 AND coalesce(json_extract(event,'$.CodexBuiltin'),0)=?
 AND coalesce(json_extract(event,'$.RelayOnly'),0)=0
 ORDER BY at DESC,rowid DESC LIMIT 1`, max(a.At, now.Add(-7*24*time.Hour).UnixMilli()), now.UnixMilli(), a.Client, a.Model, a.Purpose, a.OriginDevice, a.CodexBuiltin).Scan(&raw)
		if errors.Is(err, sql.ErrNoRows) {
			return a, b, nil
		}
	} else {
		err = s.db.QueryRow("SELECT event FROM calls WHERE id=?", other).Scan(&raw)
	}
	if err != nil || json.Unmarshal(raw, &b) != nil || !outlet(&b) || b.ID == a.ID {
		return a, b, errors.New("无法核对选中请求")
	}
	return a, b, nil
}

func (s *Store) CompareBaseline(id int64, request, other string) (EnvironmentCheck, error) {
	a, b, err := s.environmentPair(id, request, other)
	if err != nil || b.ID == "" {
		return EnvironmentCheck{}, err
	}
	return EnvironmentCheck{Request: b.ID, At: b.At, Difference: doctor.CompareEnvironment(&a, &b)}, nil
}
