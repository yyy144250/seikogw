package main

import (
	"github.com/yyy144250/seikogw/internal/store"
	"time"
)

func (d *Desktop) RecentAlerts(snapshot int64) (*store.AlertPage, error) {
	db, err := openStore()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	return db.Alerts(snapshot, time.Now())
}
