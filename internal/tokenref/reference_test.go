package tokenref

import (
	"strings"
	"testing"
)

func TestTextOnly(t *testing.T) {
	for _, raw := range []string{`{"input":"hello world"}`, `{"messages":[{"role":"user","content":"hello world"}],"tools":[]}`, `{"instructions":"hello","input":[{"role":"user","content":[{"type":"input_text","text":"world"}]}]}`} {
		if n := Count([]byte(raw)); n != 2 {
			t.Fatal(raw, n)
		}
	}
	for _, raw := range []string{`{"input":"x","previous_response_id":"abc"}`, `{"tools":[{}],"input":"x"}`, `{"input":[{"role":"user","content":[{"type":"input_text","text":"hello"},{"type":"input_image"}]}]}`, `{"messages":[{"role":"user","content":"hi"},{"role":"tool","content":"ok"}]}`, `{"input":"` + strings.Repeat("a", 131072) + `"}`} {
		if n := Count([]byte(raw)); n != 0 {
			t.Fatal(n)
		}
	}
}
