package main

import (
	"github.com/yyy144250/seikogw/internal/metering"
	"time"
)

func (d *Desktop) ProviderHealth(days int) (metering.HealthReport, error) {
	db, err := openStore()
	if err != nil {
		return metering.HealthReport{}, err
	}
	defer db.Close()
	return db.ProviderHealth(days, time.Now())
}
