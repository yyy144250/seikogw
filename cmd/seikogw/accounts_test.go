package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAccountPin(t *testing.T) {
	tempDB(t)
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer second" {
			t.Error("wrong account")
		}
		w.Write([]byte(`{"data":[{"id":"demo"}]}`))
	}))
	defer s.Close()
	d := new(Desktop)
	for _, e := range []error{d.Add("a", s.URL), d.SaveLocalKey(1, 0, "a", "first"), d.SaveLocalKey(1, 0, "b", "second")} {
		if e != nil {
			t.Fatal(e)
		}
	}
	if m, e := d.AccountModels(1, 2); e != nil || len(m) != 1 {
		t.Fatal(e)
	}
	d.route, d.account = 1, 2
	if m, e := d.Models(1); e != nil || len(m) != 1 {
		t.Fatal(e)
	}
	if _, e := accountConfig(2, "", 2); e == nil {
		t.Fatal("cross provider")
	}
	c, e := accountConfig(1, "", 2)
	if e != nil || len(c.Policy.Targets) != 1 || c.Policy.Targets[0].UpstreamKey() != "second" {
		t.Fatal("pin")
	}
	if e = d.Toggle(1, 2, false); e != nil {
		t.Fatal(e)
	}
	if _, err := d.Models(1); err == nil {
		t.Fatal("discovery fallback")
	}
	if _, e = accountConfig(1, "", 2); e == nil {
		t.Fatal("unexpected fallback")
	}
}
