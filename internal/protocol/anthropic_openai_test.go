package protocol

import (
	"encoding/json"
	"reflect"
	"testing"
)

// TestToOpenAITextRequest 验证系统指令、消息顺序和输出上限能编码为 OpenAI 请求 JSON。
func TestToOpenAITextRequest(t *testing.T) {
	input := `{
        "model": "mock",
        "system": "请用中文回答",
        "messages": [{"role": "user", "content": "你好"}],
        "max_tokens": 100
    }`

	// 模拟从收到的 JSON 解析出 Anthropic 请求。
	var src AnthropicTextRequest
	if err := json.Unmarshal([]byte(input), &src); err != nil {
		t.Fatal(err)
	}

	params, err := ToOpenAITextRequest(src)
	if err != nil {
		t.Fatal(err)
	}

	// 转成 OpenAI 请求，然后编码为将来发给上游的 JSON。
	got, err := json.Marshal(params)
	if err != nil {
		t.Fatal(err)
	}

	want := `{"model":"mock","messages":[{"role":"system","content":"请用中文回答"},{"role":"user","content":"你好"}],"max_completion_tokens":100}`
	var gotJSON, wantJSON map[string]any

	if err := json.Unmarshal(got, &gotJSON); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(want), &wantJSON); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(gotJSON, wantJSON) {
		t.Fatalf("转换结果 = %s\n预期结果 = %s", got, want)
	}
}
