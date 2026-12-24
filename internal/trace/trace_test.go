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

func TestNumericLimitsOnly(t *testing.T) {
	for input, want := range map[string]string{`{}`: "unset", `{"max_output_tokens":500}`: "500", `{"max_output_tokens":"private"}`: "unknown"} {
		if got := OutputLimit("/v1/responses", []byte(input)); got != want {
			t.Fatal(got)
		}
	}
	if _, err := Inspect(strings.NewReader(`{"Version":1,"OutputLimit":"text","Inbound":"high","Attempts":[{"Protocol":"/v1/responses","Effort":"high","Status":200}]}`)); err == nil {
		t.Fatal("unexpected output label")
	}
}
