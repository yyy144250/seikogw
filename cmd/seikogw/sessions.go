package main

import (
	"errors"
	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/store"
	"time"
)

func (d *Desktop) Sessions(q store.SessionQuery) (store.SessionList, error) {
	db, err := openStore()
	if err != nil {
		return store.SessionList{}, err
	}
	defer db.Close()
	return db.Sessions(q)
}
func (d *Desktop) SessionCalls(key string, snapshot int64, offset int) ([]insight.Event, error) {
	db, err := openStore()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	return db.SessionCalls(key, snapshot, offset)
}
func (d *Desktop) RenameSession(key, name string) error {
	db, err := openStore()
	if err != nil {
		return err
	}
	defer db.Close()
	return db.RenameSession(key, name)
}

func (d *Desktop) SessionReview(key string, snapshot int64) (store.SessionReview, error) {
	db, err := openStore()
	if err != nil {
		return store.SessionReview{}, err
	}
	defer db.Close()
	return db.SessionReview(key, snapshot)
}

// PickSessionProject only registers a directory. A separate, explicit
// confirmation is needed to change attribution of the displayed calls.
func (d *Desktop) PickSessionProject() (string, error) {
	pick := d.chooseProject
	if pick == nil {
		pick = d.chooseRepo
	}
	if pick == nil {
		return "", errors.New("请从桌面端选择项目")
	}
	dir, err := pick()
	if err != nil || dir == "" {
		return "", err
	}
	label, _, err := identifyProject(dir)
	return label, err
}

func (d *Desktop) LinkSession(key string, snapshot int64, revision, id string) error {
	db, err := openStore()
	if err != nil {
		return err
	}
	defer db.Close()
	return db.LinkSession(key, snapshot, revision, id)
}

// SessionProgress only reads local evidence. Looking again gets a new snapshot.
func (d *Desktop) SessionProgress(id string, snapshot int64) (store.SessionProgress, error) {
	db, err := openStore()
	if err != nil {
		return store.SessionProgress{}, err
	}
	defer db.Close()
	return db.SessionProgress(id, snapshot)
}

func (d *Desktop) DailySpend(asOf, snapshot int64) (store.DailySpend, error) {
	db, err := openStore()
	if err != nil {
		return store.DailySpend{}, err
	}
	defer db.Close()
	return db.DailySpend(time.UnixMilli(asOf), snapshot)
}

func (d *Desktop) SessionGrowth(key string, snapshot int64, index int) (store.GrowthPage, error) {
	db, err := openStore()
	if err != nil {
		return store.GrowthPage{}, err
	}
	defer db.Close()
	return db.SessionGrowth(key, snapshot, index)
}

func (d *Desktop) SessionCarryTrail(key string, snapshot int64, id string) (store.CarryTrail, error) {
	db, err := openStore()
	if err != nil {
		return store.CarryTrail{}, err
	}
	defer db.Close()
	return db.SessionCarryTrail(key, snapshot, id)
}
