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

func TestCachePresence(t *testing.T) {
	r := record{}
	r.meter([]byte(`{"usage":{"input_tokens":25,"output_tokens":1,"input_tokens_details":{"cached_tokens":0}}}`))
	if !r.cacheReported || r.cached != 0 {
		t.Fatal("explicit zero lost")
	}
	r.meter([]byte(`{"usage":{"input_tokens":25,"output_tokens":1}}`))
	if r.cacheReported {
		t.Fatal("missing read interpreted as zero")
	}
	r = record{path: messagesPath}
	r.meter([]byte(`{"message":{"usage":{"input_tokens":2,"cache_read_input_tokens":3,"cache_creation_input_tokens":60}}}`))
	r.meter([]byte(`{"usage":{"output_tokens":11}}`))
	if !r.known || !r.cacheReported || r.input != 65 || r.cached != 3 || r.cacheWrite == nil || *r.cacheWrite != 60 {
		t.Fatal(r)
	}
}

func TestReasoningPresence(t *testing.T) {
	var r record
	r.meter([]byte(`{"usage":{"prompt_tokens":1,"completion_tokens":2,"completion_tokens_details":{"reasoning_tokens":0}}}`))
	if !r.reasoningReported || r.reasoning != 0 {
		t.Fatal("explicit zero lost")
	}
	r.meter([]byte(`{"usage":{"input_tokens":1,"output_tokens":2}}`))
	if r.reasoningReported {
		t.Fatal("missing interpreted as zero")
	}
}
