package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestModelProbe(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/messages" {
			http.Error(w, "secret", 401)
			return
		}
		fmt.Fprint(w, `{"choices":[{"message":{"content":"ok"}}]}`)
	}))
	defer s.Close()
	if e := probe(t.Context(), s.URL, "", "m", "Chat"); e != nil {
		t.Fatal(e)
	}
	for _, k := range []string{"Responses", "Chat Tools", "Messages", "Chat SSE"} {
		if e := probe(t.Context(), s.URL, "", "m", k); e == nil || strings.Contains(e.Error(), "secret") {
			t.Fatal(k, e)
		}
	}
}
