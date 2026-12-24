package trace

import (
	"strings"
	"testing"
)

func TestEvidence(t *testing.T) {
	for raw, want := range map[string]string{`{"reasoning":{"effort":"none"}}`: "none", `{}`: "unset", `{"reasoning":{"effort":"private"}}`: "other", `bad`: "unknown", strings.Repeat(" ", MaxBytes) + "{}": "unknown"} {
		if got := Effort("/v1/responses", []byte(raw)); got != want {
			t.Fatal(got, want)
		}
	}
	var v Trace
	for i := 0; i < 33; i++ {
		v.Add(Attempt{Status: i})
	}
	if !v.Truncated || len(v.Attempts) != 32 || v.Attempts[31].Status != 31 {
		t.Fatal(v)
	}
}
