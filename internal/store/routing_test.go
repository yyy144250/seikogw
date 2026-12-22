package store

import (
	"github.com/yyy144250/seikogw/internal/config"
	"testing"
)

func TestRouteStorage(t *testing.T) {
	s := testStore(t)
	s.AddProvider(t.Context(), config.Provider{Name: "home", URL: "http://localhost"})
	r := Route{Provider: 1, Alias: "code", Model: "real", Weight: 1}
	if err := s.SaveRoute(r); err != nil {
		t.Fatal(err)
	}
	r.Weight = 2
	s.SaveRoute(r)
	ts, e := s.Targets()
	if e != nil || len(ts) != 1 || ts[0].Weight != 2 || ts[0].UpstreamModel != "real" {
		t.Fatal(ts, e)
	}
	s.DeleteRoute(1)
	if ts, _ = s.Targets(); len(ts) != 0 {
		t.Fatal(ts)
	}
}

func TestPinnedRouteFallback(t *testing.T) {
	s := testStore(t)
	if e := s.AddProvider(t.Context(), config.Provider{Name: "home", URL: "http://localhost"}); e != nil {
		t.Fatal(e)
	}
	if _, e := s.db.Exec("INSERT INTO api_keys(provider_id,name,source,ref) VALUES(1,'a','env','a'),(1,'b','env','b')"); e != nil {
		t.Fatal(e)
	}
	p := config.SavedProvider{ID: 1, URL: "http://localhost", Enabled: true}
	for i := int64(1); i <= 2; i++ {
		if e := s.SaveRoute(Route{Provider: 1, Account: i, Alias: "code", Model: "real", Priority: int(i), Weight: 1}); e != nil {
			t.Fatal(e)
		}
		p.Keys = append(p.Keys, config.KeyRef{ID: i, Source: "local", Enabled: true}.WithLocalValue("value", p.URL))
	}
	targets, e := s.Targets()
	if e != nil || len(targets) != 2 {
		t.Fatal(e)
	}
	p.Keys[0].Enabled = false
	c, e := config.MappedRoutes([]config.SavedProvider{p}, targets)
	if e != nil || len(c.Policy.Targets) != 1 || c.Policy.Targets[0].AccountID != 2 {
		t.Fatal("disabled primary did not yield to explicit backup", e)
	}
	p.Keys = nil
	c, e = config.MappedRoutes([]config.SavedProvider{p}, targets)
	if e != nil || len(c.Policy.Targets) != 0 {
		t.Fatal("deleted account fell back to anonymous")
	}
}
