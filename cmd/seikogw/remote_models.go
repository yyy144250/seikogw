package main

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	models "github.com/yyy144250/seikogw/internal/catalog"
	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/peer"
	"github.com/yyy144250/seikogw/internal/server"
)

// One explicit API target per grant. Never publish another device, a
// subscription, or a group that could silently change the billed account.
var validShare = regexp.MustCompile("^api/[1-9][0-9]*/[1-9][0-9]*/[a-zA-Z0-9_./:@+][a-zA-Z0-9_./:@+-]*$")

func (d *Desktop) ModelInvitation(id string) (string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.srv == nil || d.route != unifiedRoute {
		return "", errors.New("请先启动统一网关")
	}
	i, ms, _, e := d.directory()
	if e != nil {
		return "", e
	}
	for _, m := range ms {
		if m.ID != id || i.Hidden[id] || !m.Responses || !validShare.MatchString(id) || len(id) > 118 {
			continue
		}
		h := &d.devices
		h.mu.Lock()
		defer h.mu.Unlock()
		if h.host == nil {
			return "", errors.New("请开启共享")
		}
		return h.host.Invite(peer.Scope{Models: []string{id}})
	}
	return "", errors.New("请选择可用的本机 Responses API 模型，ID 最长 118 字符")
}

func (d *Desktop) remoteModels() []models.Model {
	h := &d.devices
	h.mu.Lock()
	defer h.mu.Unlock()
	var ms []models.Model
	for id, l := range h.links {
		if len(l.Grant.Scope.Models) != 1 {
			continue
		}
		mid := l.Grant.Scope.Models[0]
		name := strings.SplitN(mid, "/", 4)[3]
		label := h.names[l.Address()]
		if label == "" {
			label = l.Address()
		}
		ms = append(ms, models.Model{ID: "peer/" + id + "/" + mid, Name: name, Upstream: mid, Kind: "对话", Source: models.Source{Label: "远端 · " + label + " · " + id[:8]}, Responses: true})
	}
	sort.Slice(ms, func(i, j int) bool { return ms[i].ID < ms[j].ID })
	return ms
}

func (d *Desktop) remoteLink(id string) *peer.Link {
	h := &d.devices
	h.mu.Lock()
	defer h.mu.Unlock()
	parts := strings.SplitN(id, "/", 3)
	if len(parts) == 3 && parts[0] == "peer" {
		l := h.links[parts[1]]
		if l != nil && len(l.Grant.Scope.Models) == 1 && l.Grant.Scope.Models[0] == parts[2] {
			return l
		}
	}
	return nil
}

// Resolve against the current local catalog on every call, so disabling a
// key or hiding a model takes effect even for an already paired device.
func (d *Desktop) serveSharedModel(g peer.Grant, w http.ResponseWriter, r *http.Request) {
	if len(g.Scope.Models) == 1 && g.Scope.Models[0] == demoModel {
		serveDemo(w, r)
		return
	}
	if len(g.Scope.Models) != 1 || !validShare.MatchString(g.Scope.Models[0]) {
		w.WriteHeader(403)
		return
	}
	d.mu.Lock()
	if d.srv == nil || d.route != unifiedRoute || d.journal == nil {
		d.mu.Unlock()
		w.WriteHeader(503)
		return
	}
	cfg, e := d.unified()
	journal := d.journal
	d.mu.Unlock()
	if e != nil {
		w.WriteHeader(503)
		return
	}
	grant := clientGrant{Token: uuid.NewString(), IDs: g.Scope.Models}
	cfg = grant.scoped(cfg)
	if len(cfg.Policy.Targets) != 1 || cfg.Policy.Targets[0].Relay != nil || cfg.Policy.Targets[0].Driver != nil {
		w.WriteHeader(403)
		return
	}
	if r.URL.Path == "/model/status" {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	handler, _, _ := server.NewTrackedFor(cfg, originSink{journal, g.Origin}, "peer/"+g.ID)
	r.Header.Set("Authorization", "Bearer "+grant.Token)
	r.Header.Set("Content-Type", "application/json")
	handler.ServeHTTP(w, r)
}

// CheckRemoteModel checks the grant and current route without sending a prompt
// or contacting the provider. Network I/O happens outside both desktop locks.
func (d *Desktop) CheckRemoteModel(model string) string {
	l := d.remoteLink(model)
	if l == nil {
		return "removed"
	}
	if l.ExpiresAt() <= time.Now().Unix() {
		return "revoked"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	res, e := l.Do(ctx, http.MethodGet, "/model/status", nil)
	if e != nil {
		return "offline"
	}
	defer res.Body.Close()
	if d.remoteLink(model) != l {
		return "removed"
	}
	switch res.StatusCode {
	case http.StatusNoContent:
		return "ready"
	case http.StatusUnauthorized:
		return "revoked"
	case http.StatusForbidden:
		return "unavailable"
	case http.StatusServiceUnavailable:
		return "paused"
	default:
		return "unknown"
	}
}

type originSink struct {
	sink   insight.Sink
	origin string
}

func (s originSink) Record(e insight.Event) { e.OriginDevice = s.origin; s.sink.Record(e) }
