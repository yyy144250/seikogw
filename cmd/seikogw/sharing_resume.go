package main

import (
	"errors"
	"github.com/yyy144250/seikogw/internal/localfile"
	"github.com/yyy144250/seikogw/internal/peer"
	"os"
)

func (d *Desktop) suspendSharing() error {
	h := &d.devices
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.host == nil {
		return nil
	}
	h.expiry.Stop()
	h.unpublish()
	host := h.host
	h.host = nil
	if !h.persistent {
		return host.Close()
	}
	saved := host.Suspend()
	path, e := databasePath()
	if e != nil {
		return e
	}
	return localfile.Write(path+".sharing.json", saved)
}

// Consume before binding so a stale checkpoint cannot resurrect revoked grants.
func (d *Desktop) restoreSharing() (err error) {
	defer func() {
		if err != nil {
			d.devices.mu.Lock()
			d.devices.resumeProblem = "未恢复共享，请检查原私网地址和端口，重新开启并配对。"
			d.devices.mu.Unlock()
		}
	}()
	path, e := databasePath()
	if e != nil {
		return e
	}
	path += ".sharing.json"
	var saved peer.Checkpoint
	if e = localfile.Read(path, &saved); e != nil {
		return e
	}
	if saved.Address == "" {
		return nil
	}
	if e = os.Remove(path); e != nil {
		return errors.New("未能清除旧共享状态，已取消恢复")
	}
	return d.startHost("", true, &saved)
}
