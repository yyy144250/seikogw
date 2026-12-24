// Package peer handles explicitly paired, short-lived device connections.
// A listener has its own TLS identity and never exposes the desktop control API.
package peer

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
)

type Scope struct {
	Review string
	Tasks  bool
	Limit  int
	Usage  bool
	Models []string
}
type Grant struct {
	PairedAt, SeenAt, LastCall int64 `json:",omitempty"`
	Paused                     bool  `json:",omitempty"`
	TaskExpiry                 int64 `json:",omitempty"`
	Used                       int
	Origin                     string // Informational pairing label only. Never used for authorization.
	ID                         string
	Scope                      Scope
}
type invitation struct {
	Purpose     string `json:",omitempty"`
	Address     string
	Certificate []byte
	Code        string
}
type Host struct {
	key      ed25519.PrivateKey
	mu       sync.Mutex
	server   *http.Server
	expires  time.Time
	addr     string
	cert     []byte
	pending  map[string]offer
	active   map[string]activeGrant
	dispatch func(Grant, http.ResponseWriter, *http.Request)
}
type activeGrant struct {
	Grant
	ctx    context.Context
	cancel context.CancelFunc
}
type offer struct {
	until time.Time
	grant Grant
}

func allowed(ip netip.Addr) bool { return ip.Is4() && (ip.IsLoopback() || ip.IsPrivate()) }
func Listen(addr string, dispatch func(Grant, http.ResponseWriter, *http.Request)) (*Host, error) {
	return createHost(addr, dispatch, 24*time.Hour)
}
func createHost(addr string, dispatch Dispatch, ttl time.Duration) (*Host, error) {
	a, e := netip.ParseAddrPort(addr)
	if e != nil || !allowed(a.Addr()) || dispatch == nil {
		return nil, errors.New("请选择本机私网 IPv4 地址")
	}
	pub, key, e := ed25519.GenerateKey(rand.Reader)
	if e != nil {
		return nil, e
	}
	now := time.Now()
	leaf := &x509.Certificate{SerialNumber: big.NewInt(1), NotBefore: now.Add(-5 * time.Minute), NotAfter: now.Add(ttl).Truncate(time.Second), IPAddresses: []net.IP{a.Addr().AsSlice()}, KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
	der, e := x509.CreateCertificate(rand.Reader, leaf, leaf, pub, key)
	if e != nil {
		return nil, e
	}
	return serve(addr, dispatch, der, key, leaf.NotAfter, nil)
}
func serve(addr string, dispatch Dispatch, der []byte, key ed25519.PrivateKey, expires time.Time, grants map[string]Grant) (*Host, error) {
	cfg := &tls.Config{MinVersion: tls.VersionTLS13, Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: key}}}
	l, e := tls.Listen("tcp4", addr, cfg)
	if e != nil {
		return nil, e
	}
	h := &Host{key: key, expires: expires, addr: l.Addr().String(), cert: der, pending: map[string]offer{}, active: map[string]activeGrant{}, dispatch: dispatch}
	for token, g := range grants {
		h.active[token] = restoreGrant(g, expires)
	}
	h.server = &http.Server{Handler: h, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 45 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 16 << 10}
	go h.server.Serve(l)
	return h, nil
}
func (h *Host) Address() string { return h.addr }
func (h *Host) Close() error {
	h.mu.Lock()
	for _, g := range h.active {
		g.cancel()
	}
	clear(h.active)
	clear(h.pending)
	h.mu.Unlock()
	return h.server.Close()
}
func (h *Host) Invite(s Scope) (string, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if time.Until(h.expires) < 5*time.Minute {
		return "", errors.New("请关闭后重新开启共享")
	}
	if (s.Review != "" && (!s.Tasks || uuid.Validate(s.Review) != nil)) || s.Limit < 0 || s.Limit > 100000000 || s.Usage && s.Tasks || (s.Usage || s.Tasks) && (s.Limit != 0 || len(s.Models) > 0) || !s.Usage && !s.Tasks && len(s.Models) == 0 {
		return "", errors.New("请选择授权范围")
	}
	// Only the most recent invitation may be redeemed.
	code := uuid.NewString()
	h.pending = map[string]offer{code: {time.Now().Add(5 * time.Minute), Grant{ID: uuid.NewString(), Scope: s}}}
	purpose := "model"
	switch {
	case s.Review != "":
		purpose = "review"
	case s.Tasks:
		purpose = "tasks"
	case s.Usage:
		purpose = "usage"
	}
	b, e := json.Marshal(invitation{purpose, h.addr, h.cert, code})
	return base64.RawURLEncoding.EncodeToString(b), e
}
func (h *Host) Grants() []Grant {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := []Grant{}
	for _, g := range h.active {
		if g.ctx.Err() == nil {
			out = append(out, g.Grant)
		}
	}
	return out
}
func (h *Host) Revoke(id string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for k, g := range h.active {
		if g.ID == id {
			g.cancel()
			delete(h.active, k)
		}
	}
}

type ticket struct {
	Grant Grant
	Token string
}

func (h *Host) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	key, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !time.Now().Before(h.expires) || !ok || key == "" {
		w.WriteHeader(401)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	if r.URL.Path == "/pair" && r.Method == "POST" {
		h.mu.Lock()
		o, ok := h.pending[key]
		delete(h.pending, key)
		if !ok || !time.Now().Before(o.until) {
			h.mu.Unlock()
			w.WriteHeader(401)
			return
		}
		if len(o.grant.Scope.Models) > 0 {
			origin, err := uuid.Parse(r.Header.Get("Seiko-Origin"))
			if err == nil && origin != uuid.Nil {
				o.grant.Origin = origin.String()
			} else {
				o.grant.Origin = o.grant.ID
			}
		}
		token := uuid.NewString()
		until := h.expires
		if o.grant.Scope.Tasks && time.Until(until) > 24*time.Hour {
			until = time.Now().Add(24 * time.Hour)
			o.grant.TaskExpiry = until.Unix()
		}
		o.grant.PairedAt = time.Now().UnixMilli()
		o.grant.SeenAt = o.grant.PairedAt
		h.active[token] = restoreGrant(o.grant, until)
		h.mu.Unlock()
		json.NewEncoder(w).Encode(ticket{o.grant, token})
		return
	}
	h.mu.Lock()
	g, ok := h.active[key]
	if ok && g.ctx.Err() != nil {
		ok = false
	}
	if ok {
		g.SeenAt = time.Now().UnixMilli()
		h.active[key] = g
	}
	// The admission counter belongs to the grant, independent of client tasks.
	if ok && len(g.Scope.Models) > 0 {
		if r.Method == http.MethodGet && r.URL.Path == "/model/status" {
			w.Header().Set("Seiko-Grant-Used", strconv.Itoa(g.Used))
		}
		if g.Paused && (r.URL.Path == "/model/status" || r.URL.Path == "/v1/responses") {
			h.mu.Unlock()
			w.WriteHeader(http.StatusLocked)
			return
		}
		if g.Scope.Limit > 0 && g.Used >= g.Scope.Limit && (r.URL.Path == "/model/status" || r.URL.Path == "/v1/responses") {
			h.mu.Unlock()
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		if r.Method == http.MethodPost && r.URL.Path == "/v1/responses" {
			g.Used++
			g.LastCall = g.SeenAt
			h.active[key] = g
		}
	}
	lifetime := g.ctx
	h.mu.Unlock()
	if !ok {
		w.WriteHeader(401)
		return
	}
	switch {
	case r.Method == "POST" && g.Scope.Review != "" && (r.URL.Path == "/review/start" || r.URL.Path == "/review/stop"):
	case r.Method == "GET" && r.URL.Path == "/tasks" && g.Scope.Tasks:
	case r.Method == "GET" && r.URL.Path == "/usage" && g.Scope.Usage:
	case r.Method == "GET" && r.URL.Path == "/model/status" && len(g.Scope.Models) > 0:
	case r.Method == "POST" && r.URL.Path == "/v1/responses" && len(g.Scope.Models) > 0:
	default:
		w.WriteHeader(403)
		return
	}
	r.Header = make(http.Header)
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	stop := context.AfterFunc(lifetime, cancel)
	defer stop()
	if lifetime.Err() != nil {
		w.WriteHeader(401)
		return
	}
	h.dispatch(g.Grant, w, r.WithContext(ctx))
}

type Link struct {
	mu             sync.Mutex
	previous       time.Time
	observed       Connection
	certificate    []byte
	Grant          Grant
	address, token string
	client         *http.Client
}

func Pair(ctx context.Context, raw string) (*Link, error) {
	return PairFrom(ctx, raw, "")
}
func PairFrom(ctx context.Context, raw, origin string) (*Link, error) {
	var i invitation
	if len(raw) > 8192 {
		return nil, errors.New("邀请过长")
	}
	b, e := base64.RawURLEncoding.DecodeString(strings.TrimSpace(raw))
	if e != nil || json.Unmarshal(b, &i) != nil || uuid.Validate(i.Code) != nil {
		return nil, errors.New("无效邀请")
	}
	l, e := connect(i)
	if e != nil {
		return nil, e
	}
	res, e := l.send(ctx, http.MethodPost, "/pair", nil, origin)
	if e != nil {
		l.Close()
		return nil, errors.New("未连接到共享端，请确认两台电脑在同一私网、共享已开启并重新获取邀请")
	}
	defer res.Body.Close()
	var t ticket
	if res.StatusCode != 200 || json.NewDecoder(io.LimitReader(res.Body, 65536)).Decode(&t) != nil || uuid.Validate(t.Token) != nil || uuid.Validate(t.Grant.ID) != nil {
		l.Close()
		return nil, errors.New("配对失败，请检查邀请是否过期或已被使用")
	}
	l.token, l.Grant = t.Token, t.Grant
	return l, nil
}
func (l *Link) Address() string { return l.address }
func (l *Link) Close()          { l.client.CloseIdleConnections() }
func (l *Link) Do(ctx context.Context, method, path string, data []byte) (*http.Response, error) {
	return l.send(ctx, method, path, data, "")
}
func (l *Link) send(ctx context.Context, method, path string, data []byte, origin string) (*http.Response, error) {
	r, e := http.NewRequestWithContext(ctx, method, "https://"+l.address+path, bytes.NewReader(data))
	if e != nil {
		return nil, e
	}
	if origin != "" {
		r.Header.Set("Seiko-Origin", origin)
	}
	r.Header.Set("Authorization", "Bearer "+l.token)
	start := time.Now()
	res, err := l.client.Do(r)
	l.observe(start, r, res, err)
	return res, err
}

// Forward sends only the normalized inference body over the pinned connection.
func (l *Link) Forward(ctx context.Context, path string, data []byte) (*http.Response, error) {
	if path != "/v1/responses" || len(l.Grant.Scope.Models) != 1 {
		return nil, errors.New("invalid model scope")
	}
	return l.Do(ctx, http.MethodPost, path, data)
}

func connect(i invitation) (*Link, error) {
	a, e := netip.ParseAddrPort(i.Address)
	if e != nil || !allowed(a.Addr()) || a.Port() < 1024 {
		return nil, errors.New("无效共享地址")
	}
	leaf, e := x509.ParseCertificate(i.Certificate)
	if e != nil || leaf.IsCA || leaf.VerifyHostname(a.Addr().String()) != nil {
		return nil, errors.New("设备证书不匹配")
	}
	roots := x509.NewCertPool()
	roots.AddCert(leaf)
	tr := &http.Transport{TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS13, RootCAs: roots}, ResponseHeaderTimeout: 60 * time.Second, IdleConnTimeout: 60 * time.Second}
	l := &Link{certificate: i.Certificate, address: a.String(), token: i.Code, client: &http.Client{Transport: tr, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
	return l, nil
}

// SavedLink is private application state. Never expose it through desktop bindings.
type SavedLink struct {
	Address     string
	Certificate []byte
	Token       string
	Grant       Grant
	Name        string
}

func (l *Link) Save(name string) SavedLink {
	return SavedLink{l.address, l.certificate, l.token, l.Grant, name}
}
func (s SavedLink) Restore() (*Link, error) {
	if uuid.Validate(s.Token) != nil || uuid.Validate(s.Grant.ID) != nil {
		return nil, errors.New("无效连接")
	}
	l, e := connect(invitation{"", s.Address, s.Certificate, s.Token})
	if e != nil {
		return nil, e
	}
	cert, e := x509.ParseCertificate(s.Certificate)
	if e != nil || !time.Now().Before(cert.NotAfter) {
		return nil, errors.New("连接到期")
	}
	l.Grant = s.Grant
	return l, nil
}

func (l *Link) ExpiresAt() int64 {
	leaf, err := x509.ParseCertificate(l.certificate)
	if err != nil {
		return 0
	}
	if l.Grant.TaskExpiry > 0 {
		return min(l.Grant.TaskExpiry, leaf.NotAfter.Unix())
	}
	return leaf.NotAfter.Unix()
}

// ReviewContext ends on revocation, expiry or host shutdown, independently
// of the short-lived request that starts a review.
func (h *Host) ReviewContext(permit string) context.Context {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, g := range h.active {
		if permit != "" && g.Scope.Review == permit {
			return g.ctx
		}
	}
	return nil
}
