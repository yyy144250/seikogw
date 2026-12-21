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
