package main

import "github.com/yyy144250/seikogw/internal/store"

func (d *Desktop) Activity(q store.ActivityQuery) (store.ActivityPage, error) {
	db, err := openStore()
	if err != nil {
		return store.ActivityPage{}, err
	}
	defer db.Close()
	return db.Activity(q)
}
