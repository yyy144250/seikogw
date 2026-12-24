package main

import (
	"context"
	"encoding/json"
	"errors"
	exp "github.com/yyy144250/seikogw/internal/bench/experiment"
	"github.com/yyy144250/seikogw/internal/bench/local"
	"github.com/yyy144250/seikogw/internal/localfile"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

type checkpoint struct {
	Version    int
	Finished   bool
	Experiment exp.Experiment
}

type progress struct {
	ID                               string
	Finished, Failed, Waiting, Total int
	Active                           []exp.Result
	Stopping                         bool
}
type history struct {
	Items       []exp.Report
	Active      *progress
	Interrupted []string
	Warning     string
}

func (b *benchmarkSession) persist() error {
	data, err := json.Marshal(b.job)
	if err != nil {
		return err
	}
	return localfile.Replace(filepath.Join(b.dir, b.job.Experiment.Plan.ID+".json"), data)
}
func (d *Desktop) BenchStart(id string, allowCLI bool) (string, error) {
	b := &d.bench
	p, repo, err := b.take(id, allowCLI)
	if err != nil {
		return "", err
	}
	ctx, stop := context.WithTimeout(local.WithInstalledTools(context.Background()), time.Minute)
	defer stop()
	if err = benchPreflight(ctx, repo, p.Config); err != nil {
		return "", err
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.cancel != nil || b.dir == "" {
		return "", errors.New("实验正在运行或存储不可用")
	}
	now := time.Now().UTC()
	b.job = checkpoint{Version: 1, Experiment: exp.Experiment{Identity: 1, Started: &now, Plan: p, ElapsedNS: new(int64)}}
	for _, t := range p.Trials {
		b.job.Experiment.Results = append(b.job.Experiment.Results, exp.Result{Trial: t, State: exp.Planned})
	}
	b.warning = ""
	if err = b.persist(); err != nil {
		return "", errors.New("无法创建本地实验记录")
	}
	work, cancel := context.WithCancel(local.WithInstalledTools(context.Background()))
	b.cancel = cancel
	b.stopping = false
	b.done = make(chan struct{})
	go b.run(work, repo, p)
	return p.ID, nil
}
func (b *benchmarkSession) run(ctx context.Context, repo string, p exp.Plan) {
	start := time.Now()
	e, err := exp.ExecuteWithProgress(ctx, repo, p, benchRunner(p), func(i int, r exp.Result) {
		b.mu.Lock()
		defer b.mu.Unlock()
		b.job.Experiment.Results[i] = r
		*b.job.Experiment.ElapsedNS = time.Since(start).Nanoseconds()
		if b.persist() != nil {
			b.warning = "保存进度失败，已请求停止"
			b.cancel()
		}
	})
	b.mu.Lock()
	defer b.mu.Unlock()
	defer close(b.done)
	b.cancel()
	b.cancel = nil
	if err != nil {
		b.warning = "实验中断，请检查本地记录"
		return
	}
	b.job.Experiment = e
	b.job.Finished = true
	if b.persist() != nil {
		b.warning = "无法写入最终结果，请检查存储空间"
	}
}
func (d *Desktop) BenchCancel(id string) {
	b := &d.bench
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.rechecking {
		if id == "recheck" {
			b.cancel()
		}
		return
	}
	if b.cancel != nil && id == b.job.Experiment.Plan.ID {
		b.stopping = true
		b.cancel()
	}
}
func (b *benchmarkSession) shutdown() {
	b.mu.Lock()
	if b.cancel == nil {
		b.mu.Unlock()
		return
	}
	done := b.done
	b.cancel()
	b.mu.Unlock()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
	}
}
func (b *benchmarkSession) progress() *progress {
	if b.cancel == nil || b.rechecking {
		return nil
	}
	e := b.job.Experiment
	p := &progress{ID: e.Plan.ID, Total: len(e.Results), Stopping: b.stopping}
	for _, r := range e.Results {
		switch r.State {
		case exp.Planned:
			p.Waiting++
		case exp.Preparing, exp.Generating, exp.Evaluating:
			p.Active = append(p.Active, r)
		default:
			p.Finished++
			if r.State == exp.Failed || r.State == exp.Timeout {
				p.Failed++
			}
		}
	}
	return p
}

func readCheckpoint(path string) (exp.Report, bool, error) {
	var c checkpoint
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 4<<20 || localfile.Read(path, &c) != nil || c.Version != 1 || filepath.Base(path) != c.Experiment.Plan.ID+".json" || c.Experiment.Started == nil {
		return exp.Report{}, false, errors.New("记录格式无效")
	}
	if !c.Finished {
		for i, r := range c.Experiment.Results {
			switch r.State {
			case exp.Preparing, exp.Generating, exp.Evaluating:
				c.Experiment.Results[i].State = exp.Failed
				c.Experiment.Results[i].Generation.Problem = "interrupted"
			}
		}
	}
	r, err := exp.Summarize(c.Experiment)
	return r, !c.Finished, err
}

// Poll only the active experiment. Reload history on entry and completion.
func (d *Desktop) BenchHistory(full bool) (string, error) {
	b := &d.bench
	b.mu.Lock()
	h := history{Active: b.progress(), Warning: b.warning}
	dir := b.dir
	b.mu.Unlock()
	if full && dir != "" {
		files, err := os.ReadDir(dir)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return "", errors.New("实验目录不可读")
		}
		for _, f := range files {
			if !strings.HasSuffix(f.Name(), ".json") || h.Active != nil && f.Name() == h.Active.ID+".json" {
				continue
			}
			r, partial, err := readCheckpoint(filepath.Join(dir, f.Name()))
			if err != nil {
				h.Warning = "已跳过无法核对的本机记录"
				continue
			}
			if partial {
				h.Interrupted = append(h.Interrupted, r.Experiment.Plan.ID)
			}
			h.Items = append(h.Items, r)
		}
		slices.SortFunc(h.Items, func(a, b exp.Report) int { return b.Experiment.Started.Compare(*a.Experiment.Started) })
	}
	data, err := json.Marshal(h)
	return string(data), err
}
func (d *Desktop) BenchExport(id string) (bool, error) {
	b := &d.bench
	if b.save == nil || len(id) != 26 || strings.Trim(id, "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567") != "" {
		return false, errors.New("仅支持导出本机完成的实验")
	}
	r, partial, err := readCheckpoint(filepath.Join(b.dir, id+".json"))
	if err != nil || partial {
		return false, errors.New("实验未结束或记录不可用")
	}
	path, err := b.save("experiment-" + id + ".json")
	if err != nil || path == "" {
		return false, err
	}
	if !strings.HasSuffix(path, ".json") || filepath.Dir(path) == b.dir {
		return false, errors.New("请选择实验目录以外的 JSON 文件")
	}
	if err = localfile.Write(path, r); err != nil {
		return false, errors.New("写入报告失败")
	}
	return true, nil
}
