package insight

import (
	"net/http"
	"testing"
)

func TestLink(t *testing.T) {
	h := http.Header{}
	h.Set("session_id", "private")
	s := Session(h)
	r := []Event{{Parent: "b"}, {Parent: "a", Response: "b"}, {Session: s, Response: "a"}, {}}
	Link(r)
	if s == "" || s == "private" || r[0].Session != s || r[3].Session != "" {
		t.Fatal(r)
	}
}

func TestSessionRejectsConflictingHeaders(t *testing.T) {
	for _, values := range []struct {
		headers map[string][]string
		want    string
	}{
		{map[string][]string{"Session_id": {"first", "second"}}, ""},
		{map[string][]string{"Session_id": {"first"}, "Session-Id": {"second"}}, ""},
		{map[string][]string{"X-Seiko-Session": {"first"}, "X-Claude-Code-Session-Id": {"second"}}, ""},
		{map[string][]string{"Session-Id": {"first, second"}}, ""},
		{map[string][]string{"Session-Id": {" first ", "first"}, "Session_id": {"first"}}, "first"},
	} {
		h := http.Header{}
		for name, xs := range values.headers {
			for _, x := range xs {
				h.Add(name, x)
			}
		}
		if got := Session(h); got != Fingerprint(values.want) {
			t.Errorf("unexpected session for %v: %q", h, got)
		}
	}
}
