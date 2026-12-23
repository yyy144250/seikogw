package routegroup

import (
	"github.com/yyy144250/seikogw/internal/catalog"
	"github.com/yyy144250/seikogw/internal/config"
	"testing"
)

func TestAccounts(t *testing.T) {
	a := catalog.Build(catalog.Source{Plan: "a"}, []string{"x"})[0]
	b := catalog.Build(catalog.Source{Plan: "b"}, []string{"x"})[0]
	g := Group{Name: "both", IDs: []string{a.ID, b.ID}}
	ms := []catalog.Model{a, b}
	if m, e := g.Model(ms, nil); e != nil || m.Messages {
		t.Fatal(m, e)
	}
	if _, e := g.Model(ms, map[string]bool{a.ID: true}); e == nil {
		t.Fatal("hidden")
	}
	base := []config.Target{{Model: a.ID, UpstreamModel: "x"}, {Model: b.ID, UpstreamModel: "x"}}
	if ts := g.Targets(base); len(ts) != 2 || ts[1].Model != "group/both" || base[1].Model != b.ID || g.Targets(base[:1]) != nil {
		t.Fatal(ts)
	}
}
func TestPaidOptIn(t *testing.T) {
	g := Group{Name: "x", IDs: []string{"a", "b"}}
	base := []config.Target{{Model: "a", ProviderID: 1}, {Model: "b", ProviderID: config.PlanProvider}}
	if g.Targets(base) != nil {
		t.Fatal("unexpected paid fallback")
	}
	g.AllowPaid = true
	if v := g.Targets(base); v[0].Priority <= v[1].Priority {
		t.Fatal(v)
	}
}
func TestTemplate(t *testing.T) {
	g := Group{Name: "x", IDs: []string{"a", "b"}, Template: "ordered"}
	base := []config.Target{{Model: "a"}, {Model: "b"}}
	if g.Targets(base)[1].Priority != 1 {
		t.Fatal("order")
	}
	ms := []catalog.Model{catalog.Build(catalog.Source{Plan: "a"}, []string{"x"})[0], catalog.Build(catalog.Source{Plan: "b"}, []string{"y"})[0]}
	g.IDs = []string{ms[0].ID, ms[1].ID}
	if _, err := g.Model(ms, nil); err != nil {
		t.Fatal(err)
	}
	g.Template = "primary"
	if _, err := g.Model(ms, nil); err == nil {
		t.Fatal("cross-model weighting")
	}
	g.IDs = []string{"a", "b"}
	if g.Targets(base)[0].Weight != 3 {
		t.Fatal("weight")
	}
}
func TestGroupPrices(t *testing.T) {
	g := Group{AllowPaid: true, Name: "x", IDs: []string{"a", "b"}, Prices: map[string]Price{"a": {2, 1, 4}}}
	v := g.Targets([]config.Target{{Model: "a", ProviderID: 1}, {Model: "b", ProviderID: 1}})
	if v[0].CachePerMillion != 1 || v[1].InputPerMillion != 0 {
		t.Fatal(v)
	}
}
