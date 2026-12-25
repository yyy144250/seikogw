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
	// The store uses an exclusive upper bound. Include the current millisecond
	// so a completed local probe is visible even on an immediate refresh.
	r, err := db.ProviderHealth(days, time.Now().Add(time.Millisecond))
	if err == nil {
		attachAssessments(&r)
	}
	return r, err
}
