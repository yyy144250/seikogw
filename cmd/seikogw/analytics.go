package main

import "github.com/yyy144250/seikogw/internal/insight"

// 桌面报告只读最近一千次，限制一次跨 WebView 序列化的体积。
func (d *Desktop) History() ([]insight.Event, error) {
	db, e := openStore()
	if e != nil {
		return nil, e
	}
	defer db.Close()
	return db.History(1000)
}
