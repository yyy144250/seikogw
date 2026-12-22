// Package plan owns ChatGPT plan registrations. Only Account crosses the UI boundary.
package plan

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

type Account struct{ ID, Email string }
type registration struct {
	Account
	Client, Subject, Hint, Access, Refresh, Scope string
	Expiry                                        time.Time
}
type state struct {
	Host     string
	Profiles []registration
}
type Store struct {
	Path    string
	mu      sync.Mutex
	login   sync.Mutex
	blocked sync.Map
	retry   map[string]time.Time
}

func (s *Store) load() (state, error) {
	var v state
	b, e := os.ReadFile(s.Path)
	if os.IsNotExist(e) {
		return state{Host: "urn:uuid:" + uuid.NewString()}, nil
	}
	if e != nil || json.Unmarshal(b, &v) != nil || v.Host == "" {
		return state{}, errors.New("无法读取订阅授权文件")
	}
	return v, nil
}
func (s *Store) save(v state) error {
	dir := filepath.Dir(s.Path)
	if e := os.MkdirAll(dir, 0700); e != nil {
		return e
	}
	f, e := os.CreateTemp(dir, ".plan-*")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	e = json.NewEncoder(f).Encode(v)
	if e == nil {
		e = f.Sync()
	}
	if err := f.Close(); e == nil {
		e = err
	}
	if e != nil {
		return e
	}
	return os.Rename(f.Name(), s.Path)
}
func (s *Store) Accounts() ([]Account, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, e := s.load()
	out := []Account{}
	for _, p := range v.Profiles {
		out = append(out, p.Account)
	}
	return out, e
}
func (v state) find(id string) *registration {
	for i := range v.Profiles {
		if v.Profiles[i].ID == id {
			return &v.Profiles[i]
		}
	}
	return nil
}

var denied = errors.New("订阅权限不可用，请重新授权")

func allowed(scope string) bool {
	return slices.Contains(strings.Fields(scope), "chatgpt.tokens.use.direct")
}
func (s *Store) access(ctx context.Context, id string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, e := s.load()
	if e != nil {
		return "", e
	}
	p := v.find(id)
	if p == nil || !allowed(p.Scope) || p.Access == "" {
		return "", denied
	}
	if time.Until(p.Expiry) < time.Minute {
		if time.Now().Before(s.retry[id]) {
			return "", errors.New("订阅续期暂缓，请稍后重试或重新授权")
		}
		if s.retry == nil {
			s.retry = make(map[string]time.Time)
		}
		// 同一账号并发请求只允许一次续期，失败后避免排队请求反复刷新。
		s.retry[id] = time.Now().Add(30 * time.Second)
		tok, e := exchange(ctx, p.Client, map[string]string{"grant_type": "refresh_token", "refresh_token": p.Refresh})
		if e != nil {
			return "", e
		}
		if tok.Scope != "" {
			p.Scope = tok.Scope
		}
		if !allowed(p.Scope) {
			return "", denied
		}
		p.update(tok)
		if e = s.save(v); e != nil {
			return "", errors.New("无法保存续期凭证，请重新授权")
		}
	}
	delete(s.retry, id)
	return p.Access, nil
}

// Profile carries local readiness only. No credential or remote probe is needed.
type Profile struct {
	Account
	Health string
}

func (s *Store) Profiles() ([]Profile, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, e := s.load()
	var out []Profile
	for _, p := range v.Profiles {
		health := "本地凭证有效"
		switch {
		case !allowed(p.Scope) || p.Access == "" || time.Until(p.Expiry) < time.Minute && p.Refresh == "":
			health = "需重新授权"
		case time.Now().Before(s.retry[p.ID]):
			health = "续期失败，稍后重试"
		case time.Until(p.Expiry) < time.Minute:
			health = "下次调用时续期"
		}
		out = append(out, Profile{p.Account, health})
	}
	return out, e
}
