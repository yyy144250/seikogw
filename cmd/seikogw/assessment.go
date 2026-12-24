package main

import (
	"errors"
	"github.com/yyy144250/seikogw/internal/evaluation"
	"github.com/yyy144250/seikogw/internal/localfile"
	"github.com/yyy144250/seikogw/internal/metering"
	"sync"
	"time"
)

var assessments sync.Mutex

const maxAssessments = 500

type assessment struct {
	Provider int64
	Model    string
	metering.Assessment
}

func updateAssessments(add *assessment) ([]assessment, error) {
	assessments.Lock()
	defer assessments.Unlock()
	path, err := databasePath()
	if err != nil {
		return nil, err
	}
	path += ".evaluations.json"
	var rows []assessment
	if err = localfile.Read(path, &rows); err != nil {
		return nil, err
	}
	if add == nil {
		return rows, nil
	}
	rows = append([]assessment{*add}, rows...)
	rows = rows[:min(len(rows), maxAssessments)]
	return rows, localfile.Write(path, rows)
}

func saveAssessment(id int64, model, kind string, start time.Time, err error) error {
	state := "通过"
	if errors.Is(err, evaluation.Incorrect) {
		state = "未通过"
	} else if err != nil {
		state = "未完成"
	}
	_, e := updateAssessments(&assessment{id, model, metering.Assessment{At: start.UnixMilli(), Kind: kind, State: state, MS: time.Since(start).Milliseconds(), Version: 1}})
	return e
}

func attachAssessments(report *metering.HealthReport) {
	rows, err := updateAssessments(nil)
	if err != nil {
		report.AssessmentWarning = "无法读取本机质量抽查记录"
		return
	}
	index := map[metering.RouteKey]*metering.Line{}
	for _, l := range report.Lines {
		index[metering.RouteKey{Provider: l.Provider, Model: l.Model}] = l
	}
	for _, r := range rows {
		if r.At < 2*report.From-report.Until || r.At >= report.Until {
			continue
		}
		key := metering.RouteKey{Provider: r.Provider, Model: r.Model}
		l := index[key]
		if l == nil {
			l = &metering.Line{Provider: r.Provider, Model: r.Model}
			index[key] = l
			report.Lines = append(report.Lines, l)
		}
		l.Checks = append(l.Checks, r.Assessment)
	}
}
