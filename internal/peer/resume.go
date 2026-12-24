package peer

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/x509"
	"errors"
	"github.com/google/uuid"
	"net/http"
	"net/netip"
	"time"
)

// Checkpoint is private process state. Never expose this through a UI or peer API.
// Only created on graceful shutdown and consumed before the next listener starts.
type Checkpoint struct {
	Address           string
	Certificate, Seed []byte
	Grants            map[string]Grant
}

type Dispatch = func(Grant, http.ResponseWriter, *http.Request)

func ListenPersistent(addr string, dispatch Dispatch) (*Host, error) {
	return createHost(addr, dispatch, 30*24*time.Hour)
}
func (h *Host) Expires() time.Time { return h.expires }

func (h *Host) Suspend() Checkpoint {
	h.mu.Lock()
	c := Checkpoint{h.addr, h.cert, h.key.Seed(), map[string]Grant{}}
	for token, g := range h.active {
		if !g.Scope.Tasks && g.Scope.Review == "" && g.ctx.Err() == nil {
			c.Grants[token] = g.Grant
		}
		g.cancel()
	}
	clear(h.active)
	clear(h.pending)
	h.mu.Unlock()
	h.server.Close()
	return c
}

func Resume(c Checkpoint, dispatch Dispatch, valid func(Scope) bool) (*Host, error) {
	bad := errors.New("共享状态无效或已到期，请重新开启共享")
	a, e := netip.ParseAddrPort(c.Address)
	if e != nil || !allowed(a.Addr()) || a.Port() < 1024 || len(c.Seed) != ed25519.SeedSize || dispatch == nil || valid == nil {
		return nil, bad
	}
	key := ed25519.NewKeyFromSeed(c.Seed)
	cert, e := x509.ParseCertificate(c.Certificate)
	if e != nil || cert.IsCA || cert.VerifyHostname(a.Addr().String()) != nil || !time.Now().Before(cert.NotAfter) || time.Now().Before(cert.NotBefore) || time.Until(cert.NotAfter) > 30*24*time.Hour {
		return nil, bad
	}
	pub, ok := cert.PublicKey.(ed25519.PublicKey)
	if !ok || !bytes.Equal(pub, key.Public().(ed25519.PublicKey)) {
		return nil, bad
	}
	ids := map[string]bool{}
	for token, g := range c.Grants {
		if uuid.Validate(token) != nil || uuid.Validate(g.ID) != nil || ids[g.ID] || g.Scope.Tasks || g.Scope.Review != "" || !valid(g.Scope) || g.Scope.Limit < 0 || g.Used < 0 || g.Scope.Limit > 0 && g.Used > g.Scope.Limit {
			return nil, bad
		}
		ids[g.ID] = true
	}
	return serve(c.Address, dispatch, c.Certificate, key, cert.NotAfter, c.Grants)
}

func restoreGrant(g Grant, until time.Time) activeGrant {
	ctx, cancel := context.WithDeadline(context.Background(), until)
	return activeGrant{g, ctx, cancel}
}
