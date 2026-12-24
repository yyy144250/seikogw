package main

import "github.com/yyy144250/seikogw/internal/metering"

func (d *Desktop) CompareUsage(before, after, dimension string) (metering.Comparison, error) {
	db, e := openStore()
	if e != nil {
		return metering.Comparison{}, e
	}
	defer db.Close()
	return db.CompareUsage(before, after, dimension)
}
