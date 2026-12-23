package plan

import (
	"net/http"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

func TestQuotaIsolation(t *testing.T) {
	s := &Store{Path: filepath.Join(t.TempDir(), "plans")}
	if e := s.save(state{Host: "test", Profiles: []registration{{Account: Account{ID: "a"}}, {Account: Account{ID: "b"}}}}); e != nil {
		t.Fatal(e)
	}
	d := Driver{s, "a"}
	h := http.Header{}
	for _, value := range []string{"0", "25", "NaN", "105"} {
		h.Set("x-codex-primary-used-percent", value)
		d.ObserveResponse(h)
	}
	a, e := s.History("a")
	if e != nil || len(a) != 1 || a[0].Primary.Used != 25 || a[0].Secondary != nil {
		t.Fatal(a, e)
	}
	b, e := s.History("b")
	if e != nil || len(b) != 0 {
		t.Fatal(b, e)
	}
	if _, e := s.History("unknown"); e == nil {
		t.Fatal("unregistered")
	}
}
func TestPartialQuota(t *testing.T) {
	s := &Store{Path: filepath.Join(t.TempDir(), "plans")}
	if e := s.save(state{Host: "test", Profiles: []registration{{Account: Account{ID: "a"}}}}); e != nil {
		t.Fatal(e)
	}
	d := Driver{s, "a"}
	h := http.Header{}
	h.Set("x-codex-secondary-used-percent", "35")
	h.Set("x-codex-secondary-reset-at", strconv.FormatInt(time.Now().Unix()+600, 10))
	d.ObserveResponse(h)
	first, e := s.History("a")
	if e != nil || len(first) != 1 || first[0].Secondary == nil {
		t.Fatal(first, e)
	}
	h = http.Header{}
	h.Set("x-codex-primary-used-percent", "12")
	d.ObserveResponse(h)
	a, e := s.History("a")
	if e != nil || len(a) == 0 {
		t.Fatal(a, e)
	}
	v := a[len(a)-1]
	if v.Primary == nil || v.Secondary == nil || v.Secondary.Used != 35 || v.Secondary.Observed != first[0].At {
		t.Fatal(v)
	}
}
func TestProfileStatus(t *testing.T) {
	s := &Store{Path: filepath.Join(t.TempDir(), "a")}
	p := registration{Scope: "chatgpt.tokens.use.direct", Access: "private", Refresh: "refresh"}
	if err := s.save(state{Host: "test", Profiles: []registration{{}, p}}); err != nil {
		t.Fatal(err)
	}
	v, e := s.Profiles()
	if e != nil || len(v) != 2 || v[0].Health != "需重新授权" || v[1].Health != "下次调用时续期" {
		t.Fatal(v, e)
	}
}
func TestQuotaDeadline(t *testing.T) {
	v := Sample{Primary: &Window{Used: 100, Reset: 42}, Secondary: &Window{Used: 99, Reset: 50}}
	if v.until() != 42 {
		t.Fatal(v.until())
	}
}
