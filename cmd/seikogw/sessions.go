package main

import (
	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/store"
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
