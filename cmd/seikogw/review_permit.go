package main

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"github.com/yyy144250/seikogw/internal/peer"
)

// The directory never leaves the owner. New invitations invalidate older permits for this run.
type reviewPermit struct {
	ID, Root, Revision string
	status, result     string
	cancel             context.CancelFunc
}

func (d *Desktop) ReviewInvitation(id string) (string, error) {
	if d.chooseRepo == nil {
		return "", errors.New("请在共享电脑选择仓库")
	}
	root, e := d.chooseRepo()
	if e != nil || root == "" {
		return "", errors.New("未选择仓库")
	}
	_, rev, e := checkoutRevision(root)
	if e != nil {
		return "", e
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	r := d.runs[id]
	if r == nil || r.handoff != nil || (r.review != nil && r.review.cancel != nil) || r.launch.Name != "codex" || r.tracker.Current().Limit <= 0 || r.paused() {
		return "", errors.New("请选择设置次数上限的可用 Codex 任务")
	}
	h := &d.devices
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.host == nil {
		return "", errors.New("请先在设备共享页面开启共享")
	}
	p := &reviewPermit{ID: uuid.NewString(), Root: root, Revision: rev}
	raw, e := h.host.Invite(peer.Scope{Tasks: true, Review: p.ID})
	if e == nil {
		r.review = p
	}
	return raw, e
}
func (d *Desktop) PairReview(raw string) error { return d.pairDevice(raw, "review") }
