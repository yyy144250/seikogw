package protocol

import (
	"strings"
	"testing"
)

func TestResponseText(t *testing.T) {
	b, e := ResponsesToChat([]byte(`{"model":"m","instructions":"be helpful","input":[{"role":"developer","content":[{"type":"input_text","text":"rules"}]},{"role":"user","content":"hi"}]}`))
	if e != nil || strings.Count(string(b), "system") != 2 {
		t.Fatal(string(b), e)
	}
	out, e := ChatResponse([]byte(`{"choices":[{"message":{"content":"hello"}}]}`), "alias")
	if e != nil || out["model"] != "alias" {
		t.Fatal(out, e)
	}
}
func TestToolHistory(t *testing.T) {
	b, e := ResponsesToChat([]byte(`{"input":[{"type":"function_call","name":"read","arguments":"{}","call_id":"x"},{"type":"function_call_output","call_id":"x","output":"ok"}]}`))
	if e != nil || !strings.Contains(string(b), `"tool_call_id":"x"`) {
		t.Fatal(string(b), e)
	}
	for _, v := range []string{`{"input":"hi","previous_response_id":"r"}`, `{"input":[{"type":"function_call_output","call_id":"y","output":"hi"}]}`} {
		if _, e := ResponsesToChat([]byte(v)); e == nil {
			t.Fatal("lost history")
		}
	}
}
