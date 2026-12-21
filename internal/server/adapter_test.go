package server

import (
	"strings"
	"testing"
)

func TestIndependentPlan(t *testing.T) {
	b := []byte(`{"model":"alias"}`)
	a := new(target)
	a.UpstreamModel = "real"
	p, _ := adapt(a, responsesPath, b, false)
	q, _ := adapt(new(target), responsesPath, b, false)
	if !strings.Contains(string(p.body), "real") || string(q.body) != string(b) {
		t.Fatal("retry polluted")
	}
}
func TestNativeMessages(t *testing.T) {
	a := new(target)
	a.URL = "https://api.anthropic.com/v1"
	b := []byte(`{"model":"claude","thinking":{"type":"enabled"}}`)
	p, e := adapt(a, messagesPath, b, true)
	if e != nil || p.kind != native || p.path != messagesPath || string(b) != string(p.body) {
		t.Fatal(e)
	}
	r := record{path: messagesPath}
	r.meter([]byte(`{"message":{"usage":{"input_tokens":3,"cache_read_input_tokens":10,"output_tokens":1}}}`))
	r.meter([]byte(`{"usage":{"output_tokens":5}}`))
	if !r.known || r.input != 13 || r.output != 5 || r.cached != 10 {
		t.Fatal(r)
	}
}
