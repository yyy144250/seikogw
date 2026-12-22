package plan

import (
	"net/http"
	"path/filepath"
	"testing"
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
