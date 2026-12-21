package protocol

import (
	"bytes"
	"testing"
)

func TestAgentMetadata(t *testing.T) {
	b, e := MessagesToChat([]byte(`{"model":"demo","max_tokens":128,"messages":[{"role":"user","content":"hi"}],"metadata":{"user_id":"private-id"},"cache_control":{"type":"ephemeral"}}`))
	if e != nil || bytes.Contains(b, []byte("private-id")) {
		t.Fatal(e)
	}
}
