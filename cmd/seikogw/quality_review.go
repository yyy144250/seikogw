package main

import (
	"github.com/yyy144250/seikogw/internal/doctor"
	"github.com/yyy144250/seikogw/internal/metering"
)

func (d *Desktop) QualityReview(q metering.QualityQuery) (metering.QualityReview, error) {
	db, err := openStore()
	if err != nil {
		return metering.QualityReview{}, err
	}
	defer db.Close()
	return db.QualityReview(q)
}

func (d *Desktop) QualityDifference(before, after string, snapshot int64) (doctor.Environment, error) {
	db, err := openStore()
	if err != nil {
		return doctor.Environment{}, err
	}
	defer db.Close()
	return db.QualityDifference(before, after, snapshot)
}
