package plan

// auth.go 用系统浏览器完成订阅登录，并校验回调中的 state、签名和账号主体。

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/google/uuid"
	"golang.org/x/oauth2"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const issuer = "https://auth.openai.com"
const resource = "https://api.openai.com/v1"
const dynamic = "dynamic_agent_client"

var client = &http.Client{Timeout: 20 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

type token struct {
	ID      string `json:"id_token"`      // 身份令牌，用于校验登录主体
	Access  string `json:"access_token"`  // 调用订阅接口的访问令牌
	Refresh string `json:"refresh_token"` // 续期令牌
	Type    string `json:"token_type"`    // 必须为 Bearer
	Seconds int64  `json:"expires_in"`    // 访问令牌有效秒数
	Scope   string // 实际授予的权限
}

func (p *registration) update(t token) {
	p.Access = t.Access
	p.Expiry = time.Now().Add(time.Duration(t.Seconds) * time.Second)
	if t.Refresh != "" {
		p.Refresh = t.Refresh
	}
}
func exchange(ctx context.Context, id string, fields map[string]string) (token, error) {
	var t token
	form := url.Values{"resource": {resource}, "client_id": {id}}
	for k, v := range fields {
		form.Set(k, v)
	}
	req, _ := http.NewRequestWithContext(ctx, "POST", issuer+"/api/accounts/oauth/token", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, e := client.Do(req)
	if e != nil {
		return t, errors.New("无法连接 OpenAI 授权服务")
	}
	defer res.Body.Close()
	if res.StatusCode == 429 || res.StatusCode >= 500 {
		return token{}, errors.New("授权服务繁忙，请稍后重试")
	}
	if res.StatusCode != 200 || json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&t) != nil || t.Access == "" || !strings.EqualFold(t.Type, "Bearer") || t.Seconds <= 0 {
		return token{}, denied
	}
	return t, nil
}
func callback(q url.Values, state, previous string) (string, string, error) {
	id := q.Get("client_id")
	if id == "" {
		id = previous
	}
	if q.Get("state") != state || q.Get("error") != "" || q.Get("code") == "" || id == "" || id == dynamic || previous != "" && id != previous {
		return "", "", denied
	}
	return id, q.Get("code"), nil
}

// Login 启动本机回调并打开浏览器，完成订阅授权后写入本地注册信息。
func (s *Store) Login(ctx context.Context, previous string, open func(string) error) error {
	if !s.login.TryLock() {
		return errors.New("已有授权正在进行")
	}
	defer s.login.Unlock()
	s.mu.Lock()
	v, e := s.load()
	if e == nil {
		e = s.save(v)
	}
	s.mu.Unlock()
	if e != nil {
		return e
	}
	p := registration{Account: Account{ID: uuid.NewString()}}
	if previous != "" {
		old := v.find(previous)
		if old == nil {
			return denied
		}
		p = *old
	}
	// 回调只监听回环地址和随机端口，避免把授权码暴露到局域网。
	l, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		return e
	}
	redirect := "http://" + l.Addr().String() + "/auth/callback"
	// state 防 CSRF，nonce 绑定身份令牌，verifier 做 PKCE，三者都只在本次登录有效。
	state, nonce, verifier := rand.Text(), rand.Text(), oauth2.GenerateVerifier()
	q := url.Values{"response_type": {"code"}, "redirect_uri": {redirect}, "resource": {resource}, "state": {state}, "nonce": {nonce}, "code_challenge": {oauth2.S256ChallengeFromVerifier(verifier)}, "code_challenge_method": {"S256"}, "scope": {"openid profile email offline_access resource.invoke chatgpt.tokens.use.direct"}, "ext_agent_host_id": {v.Host}}
	if previous == "" {
		q.Set("client_id", dynamic)
		q.Set("agent_name_hint", "SeikoGW")
	} else {
		q.Set("client_id", p.Client)
		q.Set("id_token_hint", p.Hint)
	}
	result := make(chan url.Values, 1)
	srv := http.Server{ReadHeaderTimeout: 5 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.Host != l.Addr().String() || r.URL.Path != "/auth/callback" || r.URL.Query().Get("state") != state {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		io.WriteString(w, "Return to SeikoGW to check the authorization result.")
		select {
		case result <- r.URL.Query():
		default:
		}
	})}
	go srv.Serve(l)
	defer srv.Close()
	if open(issuer+"/api/accounts/authorize?"+q.Encode()) != nil {
		return errors.New("无法打开授权页面")
	}
	select {
	case <-ctx.Done():
		return errors.New("授权已超时")
	case reply := <-result:
		id, code, e := callback(reply, state, p.Client)
		if e != nil {
			return e
		}
		t, e := exchange(ctx, id, map[string]string{"grant_type": "authorization_code", "code": code, "redirect_uri": redirect, "code_verifier": verifier})
		if e != nil {
			return e
		}
		if !allowed(t.Scope) || t.Refresh == "" {
			return denied
		}
		ctx = oidc.ClientContext(ctx, client)
		provider, e := oidc.NewProvider(ctx, issuer)
		if e != nil {
			return errors.New("无法读取 OpenAI 身份验证信息")
		}
		identity, e := provider.Verifier(&oidc.Config{ClientID: id}).Verify(ctx, t.ID)
		// 重新授权必须仍是同一账号主体，防止把别人的登录写进原注册。
		if e != nil || identity.Nonce != nonce || identity.Subject == "" || previous != "" && identity.Subject != p.Subject {
			return denied
		}
		var claims struct{ Email string }
		if identity.Claims(&claims) != nil {
			return denied
		}
		p.Email, p.Client, p.Subject, p.Hint, p.Scope = claims.Email, id, identity.Subject, t.ID, t.Scope
		p.update(t)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	current, e := s.load()
	if e != nil || current.Host != v.Host {
		return denied
	}
	if previous != "" {
		old := current.find(previous)
		if old == nil {
			return denied
		}
		*old = p
	} else {
		for _, a := range current.Profiles {
			if a.Client == p.Client {
				return errors.New("授权已存在，请选择重新授权")
			}
		}
		current.Profiles = append(current.Profiles, p)
	}
	if err := s.save(current); err != nil {
		return err
	}
	delete(s.retry, p.ID)
	delete(s.renewed, p.ID)
	return nil
}
