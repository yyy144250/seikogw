package main

import (
	"errors"
	"github.com/yyy144250/seikogw/internal/localfile"
	"github.com/yyy144250/seikogw/internal/peer"
)

func validDeviceScope(s peer.Scope) bool {
	if s.Usage || s.Tasks {
		return s.Tasks != s.Usage && len(s.Models) == 0 && s.Limit == 0
	}
	if len(s.Models) == 1 && s.Models[0] == demoModel {
		return true
	}
	if len(s.Models) == 0 || len(s.Models) > 32 {
		return false
	}
	seen := map[string]bool{}
	for _, id := range s.Models {
		if seen[id] || len(id) > 118 || !validShare.MatchString(id) {
			return false
		}
		seen[id] = true
	}
	return true
}

func (d *Desktop) RememberDevice(id string, on bool) error {
	h := &d.devices
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.remember(id, on)
}

// Callers hold the hub mutex. Keep the checkbox and file consistent on I/O failure.
func (h *deviceHub) remember(id string, on bool) error {
	if h.links[id] == nil {
		return errors.New("连接已移除")
	}
	if h.remembered == nil {
		h.remembered = map[string]bool{}
	}
	old := h.remembered[id]
	if old == on {
		return nil
	}
	if on {
		h.remembered[id] = true
	} else {
		delete(h.remembered, id)
	}
	if e := h.persistLinks(); e != nil {
		if old {
			h.remembered[id] = true
		} else {
			delete(h.remembered, id)
		}
		return e
	}
	return nil
}
func (h *deviceHub) persistLinks() error {
	path, e := databasePath()
	if e != nil {
		return e
	}
	saved := []savedConnection{}
	for id := range h.remembered {
		l := h.links[id]
		row := savedConnection{SavedLink: l.Save(h.names[l.ServiceID()])}
		if l.Grant.Scope.Usage {
			row.Days = h.cache[id]
		}
		saved = append(saved, row)
	}
	return localfile.Write(path+".links.json", saved)
}

// Called before the gateway is started. Restoring a local reference never redeems an invitation.
func (d *Desktop) restoreLinks() error {
	path, e := databasePath()
	if e != nil {
		return e
	}
	var saved []savedConnection
	if e = localfile.Read(path+".links.json", &saved); e != nil {
		return e
	}
	if len(saved) > 32 {
		return errors.New("保存的连接数量异常")
	}
	h := &d.devices
	h.mu.Lock()
	defer h.mu.Unlock()
	h.links = map[string]*peer.Link{}
	h.cache = map[string]map[string]cachedUsage{}
	h.remembered = map[string]bool{}
	h.names = map[string]string{}
	for _, s := range saved {
		if !validDeviceScope(s.Grant.Scope) || h.links[s.Grant.ID] != nil {
			continue
		}
		l, e := s.Restore()
		if e != nil {
			continue
		}
		h.links[l.Grant.ID] = l
		if l.Grant.Scope.Usage && validDays(s.Days) {
			h.cache[l.Grant.ID] = s.Days
		}
		h.remembered[l.Grant.ID] = true
		h.names[l.ServiceID()] = s.Name
	}
	if len(h.links) != len(saved) {
		return h.persistLinks()
	}
	return nil
}
