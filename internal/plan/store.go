// Package plan owns ChatGPT plan registrations. Only Account crosses the UI boundary.
package plan

// store.go 把订阅注册信息写入用户目录下的 plans.json，页面只能看到账号展示字段。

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

// Account 是可以交给页面展示的订阅账号信息。
type Account struct {
	ID    string // 本地注册 ID
	Email string // 登录邮箱
}
type registration struct {
	Account
	Client  string    // 授权服务器签发的客户端 ID
	Subject string    // 身份令牌中的账号主体
	Hint    string    // 重新授权时使用的 id_token 提示
	Access  string    // 访问令牌
	Refresh string    // 续期令牌
	Scope   string    // 已授予的权限范围
	Expiry  time.Time // 访问令牌过期时间
}
type state struct {
	Host     string         // 本机安装标识，授权时交给服务器
	Profiles []registration // 已保存的订阅注册
}
type Store struct {
	Path    string
	mu      sync.Mutex
	login   sync.Mutex
	blocked sync.Map
	retry   map[string]time.Time
	renewed map[string]time.Time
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

// Accounts 返回可展示的订阅账号列表。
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
	return s.accessAfter(ctx, id, "")
}

// A 401 from the read-only catalog may precede local expiry. Recheck the
// registration under the same lock so concurrent callers share a renewal.
func (s *Store) accessAfter(ctx context.Context, id, rejected string) (string, error) {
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
	if p.Access != rejected && time.Until(p.Expiry) >= time.Minute {
		return p.Access, nil
	}
	if p.Refresh == "" {
		return "", denied
	}
	if rejected != "" && p.Access == rejected && time.Since(s.renewed[id]) < 30*time.Second {
		return "", catalogUnauthorized
	}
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
	if s.renewed == nil {
		s.renewed = make(map[string]time.Time)
	}
	s.renewed[id] = time.Now()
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
		health := "本地凭证未过期"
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
