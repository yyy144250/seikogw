package config

import "testing"

func TestSourceIdentity(t *testing.T) {
	p := SavedProvider{ID: 2, URL: "https://example.org", Enabled: true}
	for _, id := range []int64{5, 6} {
		p.Keys = append(p.Keys, KeyRef{ID: id, Enabled: true, Source: "local"}.WithLocalValue("same", p.URL))
	}
	c, e := DesktopRoute([]SavedProvider{p}, 2, "m")
	if e != nil {
		t.Fatal(e)
	}
	a := c.Policy.Targets
	if len(a) != 2 || a[0].Source != APISource(2, 5) || a[1].Source != APISource(2, 6) || PlanSource("one") == PlanSource("two") {
		t.Fatal("source collision")
	}
}
