package main

import (
	"crypto/sha256"
	"fmt"
	"github.com/yyy144250/seikogw/internal/codebuddy"
	"github.com/yyy144250/seikogw/internal/localfile"
	"strings"
	"time"
)

// Keep usage credentials separate from model grants. A rotated key starts a new series.
type TencentSample struct {
	At    int64
	Used  float64
	Total *float64
}
type TencentReport struct {
	Quota   codebuddy.Quota
	History []TencentSample
}

func (d *Desktop) TencentUsage(key string) (TencentReport, error) {
	q, e := d.CodeBuddyQuota(key)
	if e != nil {
		return TencentReport{}, e
	}
	ref := fmt.Sprintf("%x", sha256.Sum256([]byte(strings.TrimSpace(key))))
	return d.recordTencent(ref, q, time.Now())
}
func (d *Desktop) recordTencent(ref string, q codebuddy.Quota, now time.Time) (TencentReport, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	r := TencentReport{Quota: q}
	path, e := databasePath()
	if e != nil {
		return r, e
	}
	path += ".tencent-usage.json"
	var all map[string][]TencentSample
	if e = localfile.Read(path, &all); e != nil {
		return r, e
	}
	if all == nil {
		all = make(map[string][]TencentSample)
	}
	a := all[ref]
	if q.Used != nil {
		if n := len(a); n > 0 && now.Unix()-a[n-1].At < 60 {
			a = a[:n-1]
		}
		a = append(a, TencentSample{now.Unix(), *q.Used, q.Total})
		if len(a) > 720 {
			a = a[len(a)-720:]
		}
		all[ref] = a
		e = localfile.Write(path, all)
	}
	r.History = a
	return r, e
}
