package main

import "time"
import "github.com/yyy144250/seikogw/internal/insight"
import "github.com/yyy144250/seikogw/internal/store"

func (d *Desktop) Activity(q store.ActivityQuery) (store.ActivityPage, error) {
	db, err := openStore()
	if err != nil {
		return store.ActivityPage{}, err
	}
	defer db.Close()
	return db.Activity(q)
}

type Overview struct {
	Day, Until int64
	Today      store.ActivityPage
	Recent     []insight.Event
}

// The UI passes its last watermark. Idle refreshes only check the tail.
func (d *Desktop) Overview(snapshot, day int64) (*Overview, error) {
	db, err := openStore()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	q := store.Today(time.Now())
	q.Snapshot, err = db.ActivitySnapshot()
	if err != nil {
		return nil, err
	}
	if snapshot == q.Snapshot && day == q.From {
		return nil, nil
	}
	q.Limit = 8
	today, err := db.Activity(q)
	if err != nil {
		return nil, err
	}
	recent := today.Rows
	if len(recent) < q.Limit {
		recent, err = db.Recent(q.Limit, q.Snapshot)
		if err != nil {
			return nil, err
		}
	}
	today.Rows = nil
	return &Overview{q.From, q.Until, today, recent}, nil
}

// FollowUp reads only on explicit request. The original is loaded by ID.
func (d *Desktop) FollowUp(id string) (store.FollowUp, error) {
	db, err := openStore()
	if err != nil {
		return store.FollowUp{}, err
	}
	defer db.Close()
	return db.FollowUp(id)
}

func (d *Desktop) HomeActivity(snapshot, day int64) (*store.HomeReport, error) {
	db, err := openStore()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	return db.HomeActivity(snapshot, day, time.Now())
}
