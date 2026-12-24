package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/yyy144250/seikogw/internal/localfile"
	"github.com/yyy144250/seikogw/internal/peer"
)

// The device listener and the inference gateway have independent lifetimes.
type deviceHub struct {
	withdraw      func()
	publishing    bool
	cacheDirty    bool
	persistent    bool
	resumeProblem string
	remembered    map[string]bool
	names         map[string]string // local aliases per sharing service
	guests        map[string]string // local labels for grants issued this session
	pull          sync.Mutex
	cache         map[string]map[string]cachedUsage
	expiry        *time.Timer
	mu            sync.Mutex
	host          *peer.Host
	links         map[string]*peer.Link
}
type DeviceView struct {
	LocalName     string
	Details       map[string]DeviceGrant
	ServiceID     string
	Advertised    bool
	Persistent    bool
	Until         int64
	ResumeProblem string
	Reviews       map[string]bool
	Tasks         map[string]bool
	Requests      map[string]string
	Expires       map[string]int64
	Remembered    map[string]bool
	Names         map[string]string
	Address       string
	IPs, Granted  []string
	Sources       map[string]string
	Models        map[string]string
}

func (d *Desktop) Devices() DeviceView {
	v := DeviceView{
		LocalName: localDeviceName(), Details: map[string]DeviceGrant{},
		Reviews: map[string]bool{}, Tasks: map[string]bool{}, Requests: map[string]string{},
		Expires: map[string]int64{}, Remembered: map[string]bool{}, Names: map[string]string{},
		Models: map[string]string{}, IPs: []string{}, Granted: []string{}, Sources: map[string]string{},
	}
	addresses, _ := net.InterfaceAddrs()
	for _, a := range addresses {
		if p, ok := a.(*net.IPNet); ok && p.IP.To4() != nil && p.IP.IsPrivate() {
			v.IPs = append(v.IPs, p.IP.String())
		}
	}
	sort.Strings(v.IPs)
	h := &d.devices
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.host != nil {
		v.ServiceID = h.host.ServiceID()
		v.Advertised = h.withdraw != nil
		v.Persistent = h.persistent
		v.Until = h.host.Expires().Unix()
		v.Address = h.host.Address()
		for _, g := range h.host.Grants() {
			v.Reviews[g.ID] = g.Scope.Review != ""
			v.Tasks[g.ID] = g.Scope.Tasks
			v.Granted = append(v.Granted, g.ID)
			v.Expires[g.ID] = v.Until
			if g.TaskExpiry > 0 {
				v.Expires[g.ID] = min(v.Until, g.TaskExpiry)
			}
			v.Names[g.ID] = h.guests[g.ID]
			v.Details[g.ID] = DeviceGrant{
				Connection: peer.Connection{SeenAt: g.SeenAt, Used: &g.Used},
				Origin:     g.Origin, Models: g.Scope.Models, Limit: g.Scope.Limit,
				PairedAt: g.PairedAt, LastCall: g.LastCall, Paused: g.Paused,
			}
			if len(g.Scope.Models) > 0 {
				v.Requests[g.ID] = fmt.Sprintf("已受理 %d 次", g.Used)
				if g.Scope.Limit > 0 {
					v.Requests[g.ID] = fmt.Sprintf("已受理 %d / %d 次", g.Used, g.Scope.Limit)
				}
				v.Models[g.ID] = strings.Join(g.Scope.Models, "、")
			}
		}
		sort.Strings(v.Granted)
	}
	v.ResumeProblem = h.resumeProblem
	for id, l := range h.links {
		v.Reviews[id] = l.Grant.Scope.Review != ""
		v.Tasks[id] = l.Grant.Scope.Tasks
		v.Remembered[id] = h.remembered[id]
		v.Expires[id] = l.ExpiresAt()
		v.Sources[id] = l.Address()
		v.Details[id] = h.remoteGrant(l)
		v.Names[id] = h.names[l.ServiceID()]
		if len(l.Grant.Scope.Models) > 0 {
			v.Models[id] = l.Grant.Scope.Models[0]
		}
	}
	return v
}

func (d *Desktop) StartSharing(ip string) error           { return d.startHost(ip, false, nil) }
func (d *Desktop) StartPersistentSharing(ip string) error { return d.startHost(ip, true, nil) }
func (d *Desktop) startHost(ip string, persistent bool, saved *peer.Checkpoint) error {
	h := &d.devices
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.host != nil {
		return errors.New("本机已开启共享")
	}
	// Bound simultaneous reads independently of the gateway.
	slot := make(chan struct{}, 1)
	dispatch := func(g peer.Grant, w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/responses" || r.URL.Path == "/model/status" {
			d.serveSharedModel(g, w, r)
			return
		}
		if g.Scope.Review != "" && r.Method == "POST" {
			if d.changeReview(g.Scope.Review, r.URL.Path == "/review/start") != nil {
				w.WriteHeader(409)
			} else {
				w.WriteHeader(204)
			}
			return
		}
		if g.Scope.Tasks && r.URL.Path == "/tasks" {
			json.NewEncoder(w).Encode(d.taskBriefs(g.Scope.Review))
			return
		}
		if !g.Scope.Usage || r.URL.Path != "/usage" {
			w.WriteHeader(403)
			return
		}
		select {
		case slot <- struct{}{}:
			defer func() { <-slot }()
		case <-r.Context().Done():
			return
		case <-time.After(2 * time.Second):
			w.WriteHeader(429)
			return
		}
		report, e := d.OfflineUsage(r.URL.Query().Get("day"), nil)
		if e != nil {
			w.WriteHeader(400)
			return
		}
		writeDay(w, r, report.Export)
	}
	var host *peer.Host
	var e error
	if saved != nil {
		host, e = peer.Resume(*saved, dispatch, validDeviceScope)
	} else {
		listen := peer.Listen
		if persistent {
			listen = peer.ListenPersistent
		}
		host, e = listen(net.JoinHostPort(ip, "0"), dispatch)
	}
	if e != nil {
		return e
	}
	h.persistent = persistent
	h.resumeProblem = ""
	h.host = host
	h.guests = map[string]string{}
	h.expiry = time.AfterFunc(time.Until(host.Expires()), func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		if h.host == host {
			h.unpublish()
			host.Close()
			h.host = nil
		}
	})
	return nil
}
func (d *Desktop) StopSharing() {
	h := &d.devices
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.host != nil {
		h.expiry.Stop()
		h.unpublish()
		h.host.Close()
		h.host = nil
	}
}
func (d *Desktop) UsageInvitation() (string, error) {
	h := &d.devices
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.host == nil {
		return "", errors.New("请先开启共享")
	}
	return h.host.Invite(peer.Scope{Usage: true})
}
func (d *Desktop) RevokeDevice(id string) {
	h := &d.devices
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.host != nil {
		h.host.Revoke(id)
		delete(h.guests, id)
	}
}
func (d *Desktop) PairUsage(raw string) error { return d.pairDevice(raw, "usage") }
func (d *Desktop) PairModel(raw string) error { return d.pairDevice(raw, "model") }
func (d *Desktop) pairDevice(raw string, purpose string) error {
	model := purpose == "model"
	h := &d.devices
	h.mu.Lock()
	full := len(h.links) >= 32
	h.mu.Unlock()
	if full {
		return errors.New("最多连接 32 个来源")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	var origin string
	if model {
		var err error
		origin, err = usageOrigin()
		if err != nil {
			return err
		}
	}
	l, e := peer.PairFrom(ctx, raw, origin)
	if e != nil {
		return e
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	h.mu.Lock()
	scope := l.Grant.Scope
	valid := validDeviceScope(scope) && (scope.Usage == (purpose == "usage") && scope.Tasks == (purpose == "tasks" || purpose == "review") && (scope.Review != "") == (purpose == "review"))
	if len(h.links) >= 32 || !valid || h.links[l.Grant.ID] != nil ||
		(h.host != nil && h.host.Address() == l.Address()) {
		h.mu.Unlock()
		l.Close()
		return errors.New("邀请与所选用途不符、来源重复或已达到连接上限，请重新生成邀请")
	}
	if h.links == nil {
		h.links = map[string]*peer.Link{}
	}
	h.links[l.Grant.ID] = l
	h.mu.Unlock()
	if model {
		return d.reloadUnified()
	}
	return nil
}
func (d *Desktop) ForgetDevice(id string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, r := range d.runs {
		if strings.HasPrefix(r.launch.Model, "peer/"+id+"/") {
			return errors.New("请先在任务中心结束使用此连接的任务入口")
		}
	}
	h := &d.devices
	h.mu.Lock()
	l := h.links[id]
	if l != nil {
		if h.remembered[id] {
			if e := h.remember(id, false); e != nil {
				h.mu.Unlock()
				return e
			}
		}
		l.Close()
		delete(h.links, id)
		delete(h.cache, id)
		remaining := false
		for _, link := range h.links {
			if link.ServiceID() == l.ServiceID() {
				remaining = true
				break
			}
		}
		if !remaining {
			delete(h.names, l.ServiceID())
		}
	}
	h.mu.Unlock()
	if l != nil && len(l.Grant.Scope.Models) > 0 {
		return d.reloadUnified()
	}
	return nil
}

// NameDevice changes local presentation only. Do not reuse
// a friendly name as a routing key or write it into an invitation.
func (d *Desktop) NameDevice(id, name string) error {
	name = strings.TrimSpace(name)
	if !validAlias(name) {
		return errors.New("设备备注最多 32 个字符，请使用单行文本")
	}
	h := &d.devices
	h.mu.Lock()
	defer h.mu.Unlock()
	if id == "local" {
		path, err := databasePath()
		if err != nil || localfile.Write(path+".device-name.json", name) != nil {
			return errors.New("无法保存本机名称，请检查本机存储")
		}
		return nil
	}
	if grant, ok := strings.CutPrefix(id, "guest/"); ok && h.host != nil {
		for _, g := range h.host.Grants() {
			if g.ID == grant {
				h.guests[grant] = name
				return nil
			}
		}
		return errors.New("此授权已失效")
	}
	l := h.links[id]
	if l == nil {
		return errors.New("连接已移除")
	}
	if h.names == nil {
		h.names = map[string]string{}
	}
	old := h.names[l.ServiceID()]
	h.names[l.ServiceID()] = name
	if len(h.remembered) > 0 {
		if e := h.persistLinks(); e != nil {
			h.names[l.ServiceID()] = old
			return e
		}
	}
	return nil
}
