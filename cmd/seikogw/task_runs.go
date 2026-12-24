package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/yyy144250/seikogw/internal/config"
	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/server"
)

// One grant per run, independent of the default launcher and its client name.
type taskRun struct {
	review  *reviewPermit
	handoff *Handoff
	card    *taskCard
	launch  launcher
	tracker *insight.Tracker
	stats   func() server.Summary
	started int64
}
type RunView struct {
	ReviewState, ReviewResult string
	Handoff                   *Handoff
	CardActive, CardApplied   bool
	Process                   ProcessView
	Task                      insight.Task
	Client, Model, Command    string
	Paused                    bool
	Started                   int64
	Usage                     server.Summary
}

func (d *Desktop) runViews() []RunView {
	out := make([]RunView, 0, len(d.runs))
	for _, r := range d.runs {
		l := r.launch
		v := RunView{Process: processView(filepath.Dir(l.path)), Task: r.tracker.Current(), Client: l.Name, Model: l.Model, Command: l.Command, Paused: l.Paused, Started: r.started, Usage: r.stats()}
		if p := r.review; p != nil {
			v.ReviewState = p.status
			v.ReviewResult = p.result
		}
		if r.card != nil {
			v.CardActive = true
			v.CardApplied = r.card.applied
		}
		if r.handoff != nil {
			snapshot := *r.handoff
			v.Handoff = &snapshot
		}
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Started == out[j].Started {
			return out[i].Task.ID < out[j].Task.ID
		}
		return out[i].Started > out[j].Started
	})
	return out
}

func (l launcher) runConfig(cfg config.Config) config.Config {
	return (clientGrant{Token: l.token, IDs: []string{l.Model}}).scoped(cfg)
}

func (d *Desktop) refreshRuns(cfg config.Config) {
	for _, r := range d.runs {
		c := r.launch.runConfig(cfg)
		r.launch.Paused = len(c.Policy.Targets) == 0
		r.launch.replace(c)
	}
}

func (d *Desktop) CreateRun(name, client, model string, limit int, usd float64) (string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.srv == nil || d.route != unifiedRoute {
		return "", errors.New("请先启动统一网关")
	}
	if len(d.runs) >= 64 {
		return "", errors.New("请先结束不再使用的任务入口")
	}
	tr, err := insight.NewRun(d.journal, name, limit, usd)
	if err != nil {
		return "", err
	}
	if err = d.validateLaunch(client, model); err != nil {
		return "", err
	}
	body, err := launchBody(client, model, d.address)
	if err != nil {
		return "", err
	}
	if client == "codex" {
		body = strings.Replace(body, `wire_api="responses"`, `wire_api="responses",request_max_retries=0,stream_max_retries=0`, 1)
	}
	cfg, err := d.unified()
	if err != nil {
		return "", err
	}
	l := launcher{Name: client, Model: model, token: uuid.NewString()}
	cfg = l.runConfig(cfg)
	if len(cfg.Policy.Targets) == 0 {
		return "", errors.New("该模型没有可用线路")
	}
	if usd > 0 {
		for _, target := range cfg.Policy.Targets {
			if target.InputPerMillion <= 0 || target.OutputPerMillion <= 0 {
				return "", errors.New("费用阈值需要所有线路均已计价。请先设置单价，或只使用请求上限")
			}
		}
	}
	dir, err := os.MkdirTemp("", "SeikoGW-task-")
	if err != nil {
		return "", err
	}
	l.path = filepath.Join(dir, client)
	l.Command = quote(l.path)
	l.access = filepath.Join(dir, "access")
	l.content = monitoredScript(dir, l.access, body)
	if err = os.WriteFile(l.access, []byte(l.token), 0600); err == nil {
		err = atomicWrite(l.path, l.content)
	}
	if err != nil {
		os.RemoveAll(dir)
		return "", err
	}
	h, replace, stats := server.NewTrackedFor(cfg, tr, client)
	l.replace = replace
	id := tr.Current().ID
	if d.runs == nil {
		d.runs = map[string]*taskRun{}
	}
	d.runs[id] = &taskRun{launch: l, tracker: tr, stats: stats, started: time.Now().UnixMilli()}
	d.clients.entries.Store(l.token, h)
	return id, nil
}

func (d *Desktop) ExtendRun(id string, expected, delta int) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	r := d.runs[id]
	if r == nil {
		return errors.New("任务入口已失效")
	}
	return r.tracker.Extend(id, expected, delta)
}

func (d *Desktop) EndRun(id string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.dropRun(id)
}

// Revoke first. Existing requests keep their original tracker until settlement.
func (d *Desktop) dropRun(id string) error {
	r := d.runs[id]
	if r == nil {
		return nil
	}
	l := r.launch
	if r.review != nil && r.review.cancel != nil {
		r.review.cancel()
	}
	if h := r.handoff; h != nil && h.stop != nil {
		h.stop()
	}
	r.closeCard()
	d.clients.entries.Delete(l.token)
	delete(d.runs, id)
	err := archiveRun(r)
	cleanup := os.RemoveAll(filepath.Dir(l.path))
	if err != nil {
		return errors.Join(fmt.Errorf("入口已结束，未能记录历史：%w", err), cleanup)
	}
	return cleanup
}
