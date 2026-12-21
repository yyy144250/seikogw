package insight

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestTools(t *testing.T) {
	for _, raw := range []string{
		`{"input":[{"type":"function_call","name":"Read","call_id":"1","arguments":"secret"},{"type":"function_call_output","call_id":"1","output":"secret"}]}`,
		`{"messages":[{"role":"assistant","tool_calls":[{"id":"1","function":{"name":"Read","arguments":"secret"}}]},{"role":"tool","tool_call_id":"1","content":"secret"}]}`,
		`{"messages":[{"content":[{"type":"tool_use","id":"1","name":"Read","input":{"path":"secret"}}]},{"content":[{"type":"tool_result","tool_use_id":"1","content":"secret"}]}]}`,
	} {
		tools := Tools([]byte(raw))
		b, _ := json.Marshal(tools)
		if len(tools) != 1 || tools[0].Name != "Read" || bytes.Contains(b, []byte("secret")) {
			t.Fatal(tools)
		}
	}
}
