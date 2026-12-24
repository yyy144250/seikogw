package main

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/yyy144250/seikogw/internal/peer"
	"io"
	"net/http"
	"time"
)

type TaskBrief struct {
	Review           string
	ID, Name, Client string
	Started          int64
	Used, Limit      int
	Tokens           int64
	Process          ProcessView
}

func (d *Desktop) TaskInvitation() (string, error) {
	h := &d.devices
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.host == nil {
		return "", errors.New("请开启共享")
	}
	return h.host.Invite(peer.Scope{Tasks: true})
}
func (d *Desktop) PairTasks(raw string) error { return d.pairDevice(raw, "tasks") }
func (d *Desktop) taskBriefs(review string) []TaskBrief {
	d.mu.Lock()
	defer d.mu.Unlock()
	out := []TaskBrief{}
	for _, v := range d.runViews() {
		status := ""
		if review != "" {
			p := d.runs[v.Task.ID].review
			if p != nil {
				status = p.status
				if status == "" {
					status = "待启动"
				}
			}
			if p == nil || p.ID != review {
				continue
			}
		}
		out = append(out, TaskBrief{status, v.Task.ID, v.Task.Name, v.Client, v.Started, v.Task.Used, v.Task.Limit, v.Usage.Input + v.Usage.Output, v.Process})
	}
	return out
}
func (d *Desktop) PeerTasks(id string) ([]TaskBrief, error) {
	h := &d.devices
	h.mu.Lock()
	l := h.links[id]
	h.mu.Unlock()
	if l == nil || !l.Grant.Scope.Tasks {
		return nil, errors.New("请单独配对任务授权")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	res, e := l.Do(ctx, "GET", "/tasks", nil)
	if e != nil {
		return nil, errors.New("连接已离线")
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, errors.New("授权已失效或版本不兼容")
	}
	var rows []TaskBrief
	raw, e := io.ReadAll(io.LimitReader(res.Body, 131073))
	if e != nil || len(raw) > 131072 || json.Unmarshal(raw, &rows) != nil || len(rows) > 64 {
		return nil, errors.New("任务摘要无效")
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.links[id] != l {
		return nil, errors.New("连接已移除")
	}
	return rows, nil
}
