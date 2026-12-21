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
func TestParallelCalls(t *testing.T) {
	var args []string
	s := ResponseStream{Send: func(o Object) error {
		if o["type"] == "response.function_call_arguments.done" {
			args = append(args, o["arguments"].(string))
		}
		return nil
	}}
	for _, v := range []string{`{"choices":[{"delta":{"tool_calls":[{"index":0,"id":"A","function":{"name":"a","arguments":"{"}},{"index":1,"id":"B","function":{"name":"b","arguments":"{}"}}]}}]}`, `{"choices":[{"delta":{"tool_calls":[{"index":0,"function":{"arguments":"}"}}]},"finish_reason":"tool_calls"}]}`} {
		if e := s.Push([]byte(v)); e != nil {
			t.Fatal(e)
		}
	}
	if s.End() != nil || len(args) != 2 || args[0] != "{}" {
		t.Fatal(args)
	}
}
