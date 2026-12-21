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
