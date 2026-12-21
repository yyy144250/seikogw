package rollout

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestSnapshot(t *testing.T) {
	const line = `{"type":"event_msg","timestamp":"2026-01-01T00:00:00Z","payload":{"type":"token_count","info":{"total_token_usage":{"input_tokens":100,"output_tokens":8},"last_token_usage":{"input_tokens":100,"cached_input_tokens":42,"output_tokens":8,"reasoning_output_tokens":4}},"rate_limits":{"primary":{"used_percent":0,"window_minutes":300,"resets_at":100}}}}` + "\n"
	s, e := Read(strings.NewReader(`{"type":"turn_context","payload":{"model":"demo","cwd":"secret"}}`+"\n"+line+line+strings.ReplaceAll(line, "100", "150")+"{"), "secret.jsonl")
	if e != nil || len(s.Rows) != 2 || s.Rows[0].Growth != 50 || s.Rows[0].Cached != 42 || s.Rows[0].Reasoning != 4 || s.Rows[0].Model != "demo" || s.Limits.Primary == nil || s.Skipped != 1 {
		t.Fatal(s, e)
	}
	b, _ := json.Marshal(s)
	if strings.Contains(string(b), "secret") {
		t.Fatal("出现原始路径")
	}
	if _, e = Read(strings.NewReader(strings.Replace(line, "42", "101", 1)), "x"); e != nil {
		t.Fatal("仍应保留额度快照")
	}
	if _, e = Read(strings.NewReader("{}"), "x"); e == nil {
		t.Fatal("非会话文件")
	}
}
