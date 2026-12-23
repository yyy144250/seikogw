package main

import (
	"github.com/yyy144250/seikogw/internal/codebuddy"
	"testing"
	"time"
)

func TestTencentSeries(t *testing.T) {
	tempDB(t)
	d := new(Desktop)
	now := time.Now()
	for i := range 3 {
		v := float64(i)
		r, e := d.recordTencent("one", codebuddy.Quota{Used: &v}, now.Add(time.Duration(i)*35*time.Second))
		if e != nil || len(r.History) != 1 || r.History[0].Used != v {
			t.Fatal(r, e)
		}
	}
	r, e := d.recordTencent("two", codebuddy.Quota{}, now)
	if e != nil || len(r.History) != 0 {
		t.Fatal(r, e)
	}
	v := 10.
	r, e = d.recordTencent("one", codebuddy.Quota{Used: &v}, now.Add(5*time.Minute))
	if e != nil || len(r.History) != 2 {
		t.Fatal(r, e)
	}
}
