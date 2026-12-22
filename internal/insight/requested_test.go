package insight

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestRequested(t *testing.T) {
	item := `{"type":"custom_tool_call","name":"patch","call_id":"private","input":"private"}`
	v := Requested(nil, []byte(`{"type":"response.output_item.done","item":`+item+`}`))
	v = Requested(v, []byte(`{"type":"response.completed","response":{"output":[`+item+`]}}`))
	out := Tools([]byte(`{"input":[` + item + `,{"type":"custom_tool_call_output","call_id":"private","output":"private"}]}`))
	b, _ := json.Marshal([][]Tool{v, out})
	if len(v) != 1 || len(out) != 1 || v[0].ID != out[0].ID || out[0].Name != "patch" || strings.Contains(string(b), "private") {
		t.Fatal(string(b))
	}
}
