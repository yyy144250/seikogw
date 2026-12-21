package protocol

import "testing"

func TestResponseStream(t *testing.T) {
	var events []Object
	s := ResponseStream{Send: func(o Object) error { events = append(events, o); return nil }}
	if s.End() == nil {
		t.Fatal("early end")
	}
	for _, v := range []string{`{"choices":[{"delta":{"content":"hello"}}]}`, `{"choices":[{"delta":{},"finish_reason":"stop"}]}`, `{"choices":[],"usage":{"prompt_tokens":2,"completion_tokens":1}}`} {
		if e := s.Push([]byte(v)); e != nil {
			t.Fatal(e)
		}
	}
	if s.End() != nil || len(events) != 8 || events[3]["type"] != "response.output_text.delta" || events[7]["type"] != "response.completed" || s.End() == nil {
		t.Fatal(events)
	}
}
