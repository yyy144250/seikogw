package plan

import (
	"context"
	"errors"
	"github.com/coreos/go-oidc/v3/oidc"
	"net/http"
	"net/url"
	"strings"
)

func (s *Store) Revoke(ctx context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, e := s.load()
	if e != nil {
		return e
	}
	p := v.find(id)
	if p == nil {
		return denied
	}
	fail := errors.New("无法确认撤销，请稍后重试")
	provider, e := oidc.NewProvider(oidc.ClientContext(ctx, client), issuer)
	if e != nil {
		return fail
	}
	var meta struct {
		Endpoint string `json:"revocation_endpoint"`
	}
	if provider.Claims(&meta) != nil || !strings.HasPrefix(meta.Endpoint, issuer+"/") {
		return fail
	}
	form := url.Values{"token": {p.Refresh}, "token_type_hint": {"refresh_token"}, "client_id": {p.Client}}
	req, e := http.NewRequestWithContext(ctx, "POST", meta.Endpoint, strings.NewReader(form.Encode()))
	if e != nil {
		return fail
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, e := client.Do(req)
	if e != nil {
		return fail
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return fail
	}
	for i, a := range v.Profiles {
		if a.ID == id {
			v.Profiles = append(v.Profiles[:i], v.Profiles[i+1:]...)
			break
		}
	}
	return s.save(v)
}
