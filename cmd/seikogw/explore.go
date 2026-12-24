package main

import (
	"github.com/yyy144250/seikogw/internal/metering"
	"github.com/yyy144250/seikogw/internal/store"
)

func (d *Desktop) Diagnose(q store.Scope) (store.Diagnosis, error) {
	db, err := openStore()
	if err != nil {
		return store.Diagnosis{}, err
	}
	defer db.Close()
	return db.Diagnose(q)
}

func (d *Desktop) Portfolio(q store.Scope) (metering.Portfolio, error) {
	db, err := openStore()
	if err != nil {
		return metering.Portfolio{}, err
	}
	defer db.Close()
	return db.Portfolio(q)
}
func (d *Desktop) Drivers(q store.Scope, before, until int64) (metering.DriverReport, error) {
	db, err := openStore()
	if err != nil {
		return metering.DriverReport{}, err
	}
	defer db.Close()
	return db.Drivers(q, before, until)
}
func (d *Desktop) Variants(q store.Scope, left, right string) (metering.VariantReport, error) {
	db, err := openStore()
	if err != nil {
		return metering.VariantReport{}, err
	}
	defer db.Close()
	return db.Variants(q, left, right)
}

func (d *Desktop) ProjectOptions() ([]store.ProjectOption, error) {
	db, err := openStore()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	return db.ProjectOptions()
}
