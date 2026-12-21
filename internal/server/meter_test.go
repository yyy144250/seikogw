package server

import "testing"

func TestMeter(t *testing.T) {
	r := record{}
	r.meter([]byte(`{"usage":{}}`))
	if r.known {
		t.Fatal("missing")
	}
	for _, s := range []string{`{"usage":{"prompt_tokens":7,"completion_tokens":0}}`, `{"response":{"usage":{"input_tokens":7,"output_tokens":0}}}`} {
		r.meter([]byte(s))
		if !r.known || r.input != 7 || r.output != 0 {
			t.Fatal(r)
		}
	}
}
func TestSubtotals(t *testing.T) {
	r := record{}
	r.meter([]byte(`{"usage":{"input_tokens":100,"output_tokens":15,"input_tokens_details":{"cached_tokens":80},"output_tokens_details":{"reasoning_tokens":5}}}`))
	if r.cached != 80 || r.reasoning != 5 || r.input != 100 || r.output != 15 {
		t.Fatal(r)
	}
}
