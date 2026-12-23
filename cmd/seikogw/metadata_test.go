package main

import (
	"fmt"
	models "github.com/yyy144250/seikogw/internal/catalog"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestModelRefreshPrice(t *testing.T) {
	u := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"data":[{"id":"demo","context_window":65000,"version":"v3","pricing":{"currency":"USD","input_per_million":2,"output_per_million":4}}]}`)
	}))
	defer u.Close()
	d, _, id := buddyFixture(t, u.URL)
	for _, cost := range []float64{2, 5, 2} {
		if e := d.SyncSource(1, 1, ""); e != nil {
			t.Fatal(e)
		}
		a, e := d.Directory()
		if e != nil || len(a) != 1 || a[0].Context != 65000 || a[0].Meta.Version != "v3" {
			t.Fatal(a, e)
		}
		c, e := d.unified()
		if e != nil || len(c.Policy.Targets) != 1 || c.Policy.Targets[0].InputPerMillion != cost {
			t.Fatal(e, cost)
		}
		if e = d.SetModelPrice(id, models.Price{Input: 5, Output: 7}, cost == 5); e != nil {
			t.Fatal(e)
		}
	}
}
