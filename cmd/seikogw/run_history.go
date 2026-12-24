package main

import (
	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/localfile"
	"github.com/yyy144250/seikogw/internal/server"
	"path/filepath"
	"time"
)

// Explicit fields keep launcher paths, credentials and raw command lines out of history.
type ClosedRun struct {
	Task            insight.Task
	Client, Model   string
	Started, Closed int64
	Usage           server.Summary
	Process         ProcessView
}

func readRunHistory() ([]ClosedRun, string, error) {
	p, e := databasePath()
	if e != nil {
		return nil, "", e
	}
	p += ".closed-runs.json"
	var rows []ClosedRun
	e = localfile.Read(p, &rows)
	return rows, p, e
}
func (d *Desktop) RunHistory() ([]ClosedRun, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	rows, _, e := readRunHistory()
	return rows, e
}
func archiveRun(r *taskRun) error {
	rows, path, e := readRunHistory()
	if e != nil {
		return e
	}
	closed := ClosedRun{Task: r.tracker.Current(), Client: r.launch.Name, Model: r.launch.Model, Started: r.started, Closed: time.Now().UnixMilli(), Usage: r.stats(), Process: processView(filepath.Dir(r.launch.path))}
	return localfile.Write(path, append([]ClosedRun{closed}, rows[:min(len(rows), 99)]...))
}
