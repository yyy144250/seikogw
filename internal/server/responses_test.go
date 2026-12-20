package server

import (
	"testing"
	"time"
)

func TestResponsesTiming(t *testing.T) {
	r := record{path: responsesPath, start: time.Now().Add(-time.Second)}
	r.readResponsesEvent([]byte(`{"type":"response.created"}`))
	r.readResponsesEvent([]byte(`{"type":"response.output_text.delta","delta":""}`))
	if r.first != 0 {
		t.Fatal("空事件提前开始计时")
	}
	r.readResponsesEvent([]byte(`{"type":"response.output_text.delta","delta":"ok"}`))
	first := r.first
	r.readResponsesEvent([]byte(`{"type":"response.output_text.delta","delta":"more"}`))
	r.readResponsesEvent([]byte(`{"type":"response.completed","response":{"usage":{"input_tokens":7,"output_tokens":3}}}`))
	if first <= 0 || r.first != first || r.input != 7 || r.output != 3 {
		t.Fatal("首段计时或用量不正确")
	}
}
