package main

// analytics.go 向桌面页返回最近的用量记录，并允许用户开启带预算的任务。

import "errors"
import "github.com/yyy144250/seikogw/internal/store"
import "github.com/yyy144250/seikogw/internal/insight"

// 桌面报告只读最近一千次，限制一次跨 WebView 序列化的体积。
func (d *Desktop) History() ([]insight.Event, error) {
	db, e := openStore()
	if e != nil {
		return nil, e
	}
	defer db.Close()
	rows, e := db.History(1000)
	insight.Diagnose(rows)
	return rows, e
}

// Task 开启、更新或结束当前任务。名称为空表示结束任务。
func (d *Desktop) Task(name string, limit int, usd float64) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.tracker == nil {
		return errors.New("请先启动桌面网关")
	}
	return d.tracker.Budget(name, limit, usd)
}
func (d *Desktop) UsagePage(from, until, snapshot int64, offset int) (store.UsagePage, error) {
	if offset < 0 || snapshot < 0 {
		return store.UsagePage{}, errors.New("无效页码")
	}
	db, e := openStore()
	if e != nil {
		return store.UsagePage{}, e
	}
	defer db.Close()
	page, e := db.Usage(from, until, snapshot, offset)
	insight.Diagnose(page.Rows)
	return page, e
}
