package insight

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestMeasure(t *testing.T) {
	for _, raw := range []string{
		`{"instructions":"private","tools":[{}],"input":["你好",{"type":"function_call_output","output":"private"}]}`,
		`{"tools":[{}],"messages":[{"role":"system","content":"private"},{"role":"user"},{"role":"tool","content":"private"}]}`,
		`{"system":"private","tools":[{}],"messages":[{"role":"user","content":[{"type":"text"},{"type":"tool_result","content":"private"}]}]}`,
	} {
		s := Measure([]byte(raw))
		if s == nil || s.Total != len(raw) || s.Instructions == 0 || s.Tools != 4 || s.Messages == 0 || s.Results == 0 || s.Other <= 0 || s.Total != s.Instructions+s.Tools+s.Messages+s.Results+s.Other {
			t.Fatal(s)
		}
		b, _ := json.Marshal(s)
		if strings.Contains(string(b), "private") {
			t.Fatal("body leaked")
		}
	}
	if Measure([]byte("{")) != nil || Measure([]byte(strings.Repeat(" ", 2<<20)+"{}")) != nil {
		t.Fatal("invalid or oversized sample")
	}
	if Measure([]byte(`{"input":"你好"}`)).Messages != 8 {
		t.Fatal("count JSON bytes")
	}
}
