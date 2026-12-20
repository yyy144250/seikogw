package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestModelsCLI(t *testing.T) {
	tempDB(t)
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/models" || r.Header.Get("Authorization") != "Bearer fake" {
			t.Error("查询地址或凭证错误")
		}
		if calls.Add(1) == 2 {
			http.Redirect(w, r, "/other", 302)
			return
		}
		fmt.Fprint(w, `{"data":[{"id":"z"},{"id":"a"},{"id":"z"}]}`)
	}))
	defer srv.Close()
	t.Setenv("SEIKOGW_PROVIDER_TEST", "fake")
	cli(t, "", false, "provider", "add", "home", srv.URL+"/v1/", "SEIKOGW_PROVIDER_TEST")
	if got := cli(t, "", false, "models", "1"); got != "\"a\"\n\"z\"\n" {
		t.Fatal(got)
	}
	cli(t, "", true, "models", "1")
	cli(t, "", false, "key", "disable", "1", "1")
	cli(t, "", true, "models", "1")
	if calls.Load() != 2 {
		t.Fatal("停用或重定向仍产生额外请求")
	}
}
