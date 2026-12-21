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
