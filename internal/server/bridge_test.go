package server

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestBridgeStream(t *testing.T) {
	for _, end := range []bool{true, false} {
		w := httptest.NewRecorder()
		r := &record{path: responsesPath, start: time.Now()}
		b := "data: " + `{"choices":[{"delta":{"content":"yes"},"finish_reason":"stop"}],"usage":{"prompt_tokens":2,"completion_tokens":1}}` + "\n\n"
		if end {
			b += "data: [DONE]\n\n"
		}
		e := bridgeStream(w, strings.NewReader(b), r, "alias")
		if end != (e == nil) || strings.Contains(w.Body.String(), "response.completed") != end || end && (!r.known || r.input != 2) {
			t.Fatal(w.Body.String(), e)
		}
	}
}
