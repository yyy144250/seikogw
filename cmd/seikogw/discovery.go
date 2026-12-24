package main

import (
	"errors"
	"github.com/yyy144250/seikogw/internal/discovery"
	"github.com/yyy144250/seikogw/internal/peer"
)

func (h *deviceHub) unpublish() {
	if h.withdraw != nil {
		h.withdraw()
		h.withdraw = nil
	}
}
func (d *Desktop) AdvertiseSharing(enabled bool) error {
	h := &d.devices
	h.mu.Lock()
	if !enabled {
		h.unpublish()
		h.mu.Unlock()
		return nil
	}
	host := h.host
	if host == nil || h.withdraw != nil || h.publishing {
		h.mu.Unlock()
		return errors.New("请检查共享状态")
	}
	h.publishing = true
	h.mu.Unlock()
	stop, e := discovery.Publish(host.Address(), host.ServiceID())
	h.mu.Lock()
	defer h.mu.Unlock()
	h.publishing = false
	if e != nil {
		return e
	}
	if h.host != host {
		stop()
		return errors.New("共享已变更")
	}
	h.withdraw = stop
	return nil
}
func (d *Desktop) NearbyShares() ([]string, error) {
	h := &d.devices
	h.mu.Lock()
	var exclude string
	if h.host != nil {
		exclude = h.host.ServiceID()
	}
	h.mu.Unlock()
	return discovery.Browse(exclude)
}
func (d *Desktop) VerifyNearby(raw, id string) error {
	if !peer.MatchesService(raw, id) {
		return errors.New("邀请与所选设备不匹配，请核对发现编号")
	}
	return nil
}
