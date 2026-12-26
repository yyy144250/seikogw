package store

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/metering"
	"strings"
)

type SessionReview struct {
	Context                                   ContextReport
	Carriage                                  Carriage
	Attribution                               []metering.Spend
	Handoffs                                  insight.HandoffReport
	Findings                                  []SessionFinding
	Opportunity                               *CostOpportunity
	ComparablePairs                           int64
	Billing                                   metering.SessionBilling
	Groups                                    map[string][]SessionGroup
	Totals, Subscription                      metering.Totals
	Attempts, Failures, Unconfirmed           int
	Unmetered, Unpriced                       int64
	Purposes, Models                          map[string]int
	FirstSamples, Canceled, Protected, Linked int
	MeanFirst                                 float64
	PeakTokens                                int64
	PeakID, Revision                          string
	InputStart, InputEnd                      int64
	Carried                                   int
}

// The revision covers only the reviewed set and current associations.
// Changing labels or receiving a late parent invalidates a pending edit.
func reviewSession(tx *sql.Tx, key string, snapshot int64, collect bool) (SessionReview, []string, error) {
	var r SessionReview
	if key == "" || snapshot <= 0 {
		return r, nil, errors.New("请重新选择会话")
	}
	rows, err := tx.Query(sessionMembers+`
 SELECT c.event,coalesce(p.task,''),coalesce(p.project,'')
 FROM members m CROSS JOIN calls c ON c.rowid=m.seq `+projectJoin+`
 ORDER BY c.at,c.rowid`, sql.Named("snapshot", snapshot), sql.Named("sid", key))
	if err != nil {
		return r, nil, err
	}
	defer rows.Close()
	groups := sessionGroups{}
	spend := metering.Attribution{}
	var evidence sessionEvidence
	var tools insight.Handoffs
	r.Models = map[string]int{}
	r.Purposes = map[string]int{}
	h := sha256.New()
	var ids []string
	for rows.Next() {
		var raw []byte
		var link, project string
		if err = rows.Scan(&raw, &link, &project); err != nil {
			return r, nil, err
		}
		var e insight.Event
		if err = json.Unmarshal(raw, &e); err != nil {
			return r, nil, err
		}

		fmt.Fprintf(h, "%q|%q|%q\n", e.ID, link, project)
		if link != "" && !strings.HasPrefix(link, "session:") {
			r.Protected++
		} else {
			if link != "" {
				r.Linked++
			}
			if collect {
				ids = append(ids, e.ID)
			}
		}
		r.Totals.Add(e)
		r.Billing.Add(&e)
		evidence.add(&e)
		tools.Observe(&e)
		r.Attempts += e.Attempts
		if e.SourceKind == "subscription" || e.Provider == -2 {
			r.Subscription.Add(e)
		}
		r.Purposes[usageKind(&e)]++
		groups.add(&e)
		spend.Observe(&e)
		target := sessionField("model", &e)
		if _, ok := r.Models[target]; !ok && len(r.Models) >= 24 {
			target = "其他模型"
		}
		r.Models[target]++
		switch e.Result() {
		case "failure":
			r.Failures++
		case "unknown":
			r.Unconfirmed++
		case "canceled":
			r.Canceled++
		}
		if e.Known {
			if r.Totals.Known == 1 {
				r.InputStart = e.Input
			}
			r.InputEnd = e.Input
			if n := e.Input + e.Output; n > r.PeakTokens || r.PeakID == "" {
				r.PeakTokens = n
				r.PeakID = e.ID
			}
		}
		if e.FirstMS > 0 {
			r.FirstSamples++
			r.MeanFirst += (e.FirstMS - r.MeanFirst) / float64(r.FirstSamples)
		}
	}
	if err = rows.Err(); err != nil {
		return r, nil, err
	}
	if r.Totals.Requests == 0 {
		return r, nil, errors.New("会话没有可复盘记录")
	}
	r.Carriage = evidence.carriage.report()
	r.Context = evidence.context(r.Carriage)
	r.Carried = r.Carriage.Count
	r.Groups = groups.report(r.Totals)
	r.Attribution = spend.Report()
	r.Findings = evidence.observations.report()
	r.Opportunity = chooseOpportunity(r.Findings, r.Carriage)
	r.Handoffs = tools.Report()
	r.ComparablePairs = evidence.observations.growth.Samples
	r.Unmetered = r.Totals.Requests - r.Totals.Known
	// Subscription requests can lack metering too, but never require a per-request price.
	r.Unpriced = r.Totals.Requests - r.Totals.Subscription - r.Totals.Priced
	r.Revision = hex.EncodeToString(h.Sum(nil))
	return r, ids, nil
}

func (s *Store) SessionReview(key string, snapshot int64) (SessionReview, error) {
	snapshot, err := s.indexSessions(snapshot)
	if err != nil {
		return SessionReview{}, err
	}
	tx, err := s.db.Begin()
	if err != nil {
		return SessionReview{}, err
	}
	defer tx.Rollback()
	r, _, err := reviewSession(tx, key, snapshot, false)
	return r, err
}

// Only reviewed historical IDs are bound. Subsequent requests with the
// same client-supplied session ID never acquire this manual association.
func (s *Store) LinkSession(key string, snapshot int64, revision, id string) error {
	if id != "" && !projectID.MatchString(id) {
		return errors.New("请重新选择项目")
	}
	latest, err := s.indexSessions(0)
	if err != nil {
		return err
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	r, ids, err := reviewSession(tx, key, latest, true)
	if err != nil {
		return err
	}
	if snapshot <= 0 || snapshot > latest || r.Revision != revision || len(ids) == 0 {
		return errors.New("会话或项目已变化，请刷新后重新核对")
	}
	var label string
	if id != "" {
		if err = tx.QueryRow("SELECT name||' / '||short_id FROM project_identities WHERE short_id=?", id).Scan(&label); err != nil {
			return errors.New("请重新选择本机项目")
		}
	}
	for _, req := range ids {
		if id == "" {
			_, err = tx.Exec("DELETE FROM project_links WHERE task=?", "session:"+req)
		} else {
			_, err = tx.Exec("INSERT INTO project_links VALUES(?,?,'') ON CONFLICT(task) DO UPDATE SET project=excluded.project", "session:"+req, label)
		}
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}
