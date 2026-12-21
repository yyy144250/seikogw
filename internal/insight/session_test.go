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
