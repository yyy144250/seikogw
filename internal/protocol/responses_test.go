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
