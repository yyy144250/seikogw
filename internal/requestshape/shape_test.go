package requestshape

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func TestNativeToolOutputs(t *testing.T) {
	for _, kind := range []string{"function_call_output", "custom_tool_call_output", "shell_call_output", "local_shell_call_output", "apply_patch_call_output", "tool_result"} {
		t.Run(kind, func(t *testing.T) {
			item := fmt.Sprintf(`{"type":%q,"output":"private"}`, kind)
			message := `{"role":"user","content":"你好"}`
			body := `{"input":[` + message + "," + item + `]}`
			got := Measure([]byte(body))
			if got == nil || got.Results != len(item) || got.Messages != len(message) {
				t.Fatal(got)
			}
			b, _ := json.Marshal(got)
			if strings.Contains(string(b), "private") {
				t.Fatal("unexpected body")
			}
		})
	}
}

func TestShapeValidation(t *testing.T) {
	legacy := Shape{Total: 12, Messages: 10, Other: 2}
	if !legacy.Valid() {
		t.Fatal("legacy record missing")
	}
	for _, s := range []*Shape{nil, {}, {Total: 12, Other: 11}, {Total: 12, Messages: -1, Results: 13}, {Total: 12, Other: int(^uint(0) >> 1)}, {Total: MaxBytes + 1, Other: MaxBytes + 1}, {Version: Version + 1, Total: 4, Other: 4}} {
		if s.Valid() {
			t.Fatal(s)
		}
	}
	for _, body := range []string{
		`{"messages":[{"role":"user","content":[{"type":"text","text":"hi"},{"type":"tool_result","content":"ok"}]}]}`,
		`{"input":[{"type":"shell_call","action":{}},{"type":"unrecognized_output"}]}`,
		`{"input":"` + strings.Repeat("x", MaxBytes-12) + `"}`,
	} {
		s := Measure([]byte(body))
		if !s.Valid() || s.Version != Version || s.Total != len(body) {
			t.Fatal(s)
		}
		if strings.Contains(body, "shell_call") && s.Results != 0 {
			t.Fatal("call classified as output")
		}
	}
}
