package main

import "github.com/yyy144250/seikogw/internal/store"

func (d *Desktop) Baselines() ([]store.Baseline, error) {
	db, err := openStore()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	return db.Baselines()
}

func (d *Desktop) SaveBaseline(id int64, name, request string) (int64, error) {
	db, err := openStore()
	if err != nil {
		return 0, err
	}
	defer db.Close()
	return db.SaveBaseline(id, name, request)
}

func (d *Desktop) DeleteBaseline(id int64) error {
	db, err := openStore()
	if err != nil {
		return err
	}
	defer db.Close()
	return db.DeleteBaseline(id)
}

func (d *Desktop) CompareBaseline(id int64, request, other string) (store.EnvironmentCheck, error) {
	db, err := openStore()
	if err != nil {
		return store.EnvironmentCheck{}, err
	}
	defer db.Close()
	return db.CompareBaseline(id, request, other)
}

func (d *Desktop) BaselineMetrics(id int64, request, other string) (store.EnvironmentMetrics, error) {
	db, err := openStore()
	if err != nil {
		return store.EnvironmentMetrics{}, err
	}
	defer db.Close()
	return db.BaselineMetrics(id, request, other)
}
