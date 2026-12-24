package store

import (
	"encoding/json"
	"github.com/yyy144250/seikogw/internal/insight"
	"time"
)

type FollowUp struct {
	Until  int64
	State  string
	Reason string
	Later  *insight.Event
}

// FollowUp compares the latest persisted request in the same client/task/device
// and logical model. Do not skip newer unfavorable or ambiguous observations.
func (s *Store) FollowUp(id string) (FollowUp, error) {
	var out FollowUp
	var raw []byte
	if err := s.db.QueryRow("SELECT event FROM calls WHERE id=?", id).Scan(&raw); err != nil {
		return out, err
	}
	var original insight.Event
	if err := json.Unmarshal(raw, &original); err != nil {
		return out, err
	}
	out.Until = original.At + int64(7*24*time.Hour/time.Millisecond)
	out.State = "unknown"
	if !original.CanCompare() {
		out.Reason = "原记录缺少可比的入口、账号、版本或协议证据。"
		return out, nil
	}
	rows, err := s.db.Query(`SELECT event FROM calls WHERE at>=? AND at<? AND id<>?
 AND json_extract(event,'$.Client')=? AND json_extract(event,'$.Model')=?
 AND coalesce(json_extract(event,'$.Task.ID'),'')=?
 AND coalesce(json_extract(event,'$.OriginDevice'),'')=?
 ORDER BY at DESC,rowid DESC`, original.At, out.Until, id, original.Client, original.Model, original.Task.ID, original.OriginDevice)
	if err != nil {
		return out, err
	}
	defer rows.Close()
	for rows.Next() {
		if err = rows.Scan(&raw); err != nil {
			return out, err
		}
		var e insight.Event
		if err = json.Unmarshal(raw, &e); err != nil {
			return out, err
		}
		if out.Later == nil {
			e.Outcome = e.Result()
			out.Later = &e
			if float64(e.At-original.At) <= original.DurationMS {
				out.Reason = "两次请求可能重叠，无法判断先后。"
				return out, nil
			}
		} else if float64(out.Later.At-e.At) <= e.DurationMS {
			out.Reason = "后续请求互相重叠，无法确认最新结果。"
			return out, nil
		}
	}
	if err := rows.Err(); err != nil {
		return out, err
	}
	if out.Later == nil {
		out.Reason = "此范围内还没有同入口、任务、设备及请求模型的后续记录。"
		return out, nil
	}
	out.State, out.Reason = original.CompareLater(out.Later)
	return out, nil
}
