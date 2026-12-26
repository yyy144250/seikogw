package main

import (
	"time"

	"github.com/yyy144250/seikogw/internal/store"
)

// Load the ranking separately. Only open the per-session indexes when
// the user expands the corresponding evidence.
func (d *Desktop) ProjectHealth(days int) (store.ProjectHealth, error) {
	db, err := openStore()
	if err != nil {
		return store.ProjectHealth{}, err
	}
	defer db.Close()
	return db.ProjectHealth(time.Now(), days)
}

func (d *Desktop) ProjectDrivers(q store.ProjectSelection) (store.ProjectDrivers, error) {
	db, err := openStore()
	if err != nil {
		return store.ProjectDrivers{}, err
	}
	defer db.Close()
	return db.ProjectDrivers(q)
}

func (d *Desktop) ProjectContext(q store.ProjectSelection) (store.ProjectContext, error) {
	db, err := openStore()
	if err != nil {
		return store.ProjectContext{}, err
	}
	defer db.Close()
	return db.ProjectContext(q)
}

// Followups deliberately use the latest eligible requests across days.
func (d *Desktop) ProjectFollowups(id string) (store.ProjectFollowups, error) {
	db, err := openStore()
	if err != nil {
		return store.ProjectFollowups{}, err
	}
	defer db.Close()
	return db.ProjectFollowups(id)
}
