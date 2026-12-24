package main

import (
	"errors"
	"strings"
	"unicode"

	"github.com/yyy144250/seikogw/internal/localfile"
	"github.com/yyy144250/seikogw/internal/peer"
)

// Public projection of one authorization, never an invitation or saved link.
// Observations and pair times are in milliseconds. Expires retains seconds.
type DeviceGrant struct {
	peer.Connection
	ServiceID, Origin            string
	Models                       []string
	Limit                        int
	PairedAt, LastCall, SyncedAt int64
	Paused                       bool
}

func (h *deviceHub) remoteGrant(l *peer.Link) DeviceGrant {
	g := l.Grant
	v := DeviceGrant{Connection: l.Connection(), ServiceID: l.ServiceID(), Models: g.Scope.Models, Limit: g.Scope.Limit, PairedAt: g.PairedAt}
	for _, day := range h.cache[g.ID] {
		v.SyncedAt = max(v.SyncedAt, day.At)
	}
	return v
}

func localDeviceName() string {
	var name string
	path, err := databasePath()
	if err != nil || localfile.Read(path+".device-name.json", &name) != nil || !validAlias(name) {
		return ""
	}
	return name
}
func validAlias(name string) bool {
	return len([]rune(name)) <= 32 && strings.IndexFunc(name, unicode.IsControl) < 0
}

// Pause a single resource grant, not the gateway or any other device.
func (d *Desktop) PauseDevice(id string, paused bool) error {
	h := &d.devices
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.host == nil {
		return errors.New("本机共享已关闭，请重新开启并配对")
	}
	return h.host.PauseModel(id, paused)
}
