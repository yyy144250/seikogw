package main

import (
	"time"

	"github.com/yyy144250/seikogw/internal/store"
)

func (d *Desktop) CostCheck(key string) (*store.CostCheck, error) {
	db, err := openStore()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	return db.CostCheck(key)
}

// Start at the current journal tail, even when opened from an older report.
func (d *Desktop) StartCostCheck(key string) (store.CostCheck, error) {
	db, err := openStore()
	if err != nil {
		return store.CostCheck{}, err
	}
	defer db.Close()
	return db.StartCostCheck(key, time.Now())
}

func (d *Desktop) StartContextCheck(key, target string) (store.CostCheck, error) {
	db, err := openStore()
	if err != nil {
		return store.CostCheck{}, err
	}
	defer db.Close()
	return db.StartContextCheck(key, target, time.Now())
}

func (d *Desktop) ClearCostCheck(key string, cutAt int64) error {
	db, err := openStore()
	if err != nil {
		return err
	}
	defer db.Close()
	return db.ClearCostCheck(key, cutAt)
}

func (d *Desktop) CostWatches() ([]store.CostWatch, error) {
	db, err := openStore()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	return db.CostWatches()
}
