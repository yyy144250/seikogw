package protocol

import (
	"bufio"
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	anthropic "github.com/anthropics/anthropic-sdk-go"
	"github.com/openai/openai-go/v4"
)

// TestSDKRequestCompatibility 验证整体替换后字符串简写、工具结果和零值选项仍被正确转换。
func TestSDKRequestCompatibility(t *testing.T) {
	input := []byte(`{"model":"demo","max_tokens":50,"stream":true,"system":"系统指令","temperature":0,"top_p":0,"stop_sequences":["结束"],"tools":[{"name":"lookup","input_schema":{"type":"object","properties":{"id":{"type":"integer"}}}}],"tool_choice":{"type":"tool","name":"lookup","disable_parallel_tool_use":true},"messages":[{"role":"assistant","content":[{"type":"tool_use","id":"call-1","name":"lookup","input":{"id":9007199254740993}}]},{"role":"user","content":[{"type":"tool_result","tool_use_id":"call-1","content":"查到了"}]}]}`)
	output, err := MessagesToChat(input)
	if err != nil {
		t.Fatal(err)
	}
	var request openai.ChatCompletionNewParams
	if err := json.Unmarshal(output, &request); err != nil {
		t.Fatal(err)
	}
	if len(request.Messages) != 3 || request.Messages[0].OfSystem == nil || request.Messages[2].OfTool == nil || request.Messages[2].OfTool.ToolCallID != "call-1" {
		t.Fatalf("消息映射错误：%s", output)
	}
	if !request.Temperature.Valid() || request.Temperature.Value != 0 || !request.TopP.Valid() || request.TopP.Value != 0 {
		t.Fatal("零值选项丢失")
	}
	if request.Messages[1].OfAssistant.ToolCalls[0].OfFunction.Function.Arguments != `{"id":9007199254740993}` {
		t.Fatal("工具参数精度丢失")
	}
	if len(request.Tools) != 1 || request.ToolChoice.OfFunctionToolChoice == nil || request.ParallelToolCalls.Value {
		t.Fatalf("工具选项映射错误：%s", output)
	}
	if !strings.Contains(string(output), `"stream":true`) || !request.StreamOptions.IncludeUsage.Value {
		t.Fatal("流式选项丢失")
	}
}

// TestSDKStreamAccumulatesTools 用官方 Anthropic 累积器验证文本、交错工具片段和大整数参数。
func TestSDKStreamAccumulatesTools(t *testing.T) {
	chunks := []string{
		`{"id":"reply-1","model":"demo","choices":[{"delta":{"content":"你好"}}]}`,
		`{"choices":[{"delta":{"tool_calls":[{"index":0,"id":"call-1","function":{"name":"lookup","arguments":"{\"id\":"}},{"index":1,"id":"call-2","function":{"name":"lookup","arguments":"{\"city\":"}}]}}]}`,
		`{"choices":[{"delta":{"tool_calls":[{"index":1,"function":{"arguments":"\"北京\"}"}},{"index":0,"function":{"arguments":"9007199254740993}"}}]},"finish_reason":"tool_calls"}]}`,
		`{"choices":[],"usage":{"prompt_tokens":12,"completion_tokens":6}}`,
	}
	var output bytes.Buffer
	stream := Stream{Writer: &output, Flush: func() {}}
	for _, raw := range chunks {
		var chunk openai.ChatCompletionChunk
		if err := json.Unmarshal([]byte(raw), &chunk); err != nil {
			t.Fatal(err)
		}
		if err := stream.Push(chunk); err != nil {
			t.Fatal(err)
		}
	}
	if err := stream.End(); err != nil {
		t.Fatal(err)
	}
	var message anthropic.Message
	reader := bufio.NewScanner(&output)
	for reader.Scan() {
		line := reader.Text()
		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		var event anthropic.MessageStreamEventUnion
		if err := json.Unmarshal([]byte(strings.TrimPrefix(line, "data: ")), &event); err != nil {
			t.Fatal(err)
		}
		if err := message.Accumulate(event); err != nil {
			t.Fatal(err)
		}
	}
	if err := reader.Err(); err != nil {
		t.Fatal(err)
	}
	if len(message.Content) != 3 || message.Content[0].Text != "你好" || string(message.Content[1].Input) != `{"id":9007199254740993}` || string(message.Content[2].Input) != `{"city":"北京"}` {
		t.Fatalf("流式回复内容错误：%+v", message.Content)
	}
	if message.StopReason != "tool_use" || message.Usage.InputTokens != 12 || message.Usage.OutputTokens != 6 {
		t.Fatalf("结束信息错误：%+v", message)
	}
}

// TestSDKReplyPreservesArguments 验证普通回复的官方类型转换及 JSON 编码能保住工具参数精度。
func TestSDKReplyPreservesArguments(t *testing.T) {
	var source openai.ChatCompletion
	if err := json.Unmarshal([]byte(`{"id":"reply-1","model":"demo","choices":[{"message":{"role":"assistant","tool_calls":[{"id":"call-1","type":"function","function":{"name":"lookup","arguments":"{\"id\":9007199254740993}"}}]},"finish_reason":"tool_calls"}]}`), &source); err != nil {
		t.Fatal(err)
	}
	result, err := MessageFromChat(source)
	if err != nil {
		t.Fatal(err)
	}
	data, err := MarshalMessage(result)
	if err != nil {
		t.Fatal(err)
	}
	var message anthropic.Message
	if err := json.Unmarshal(data, &message); err != nil {
		t.Fatal(err)
	}
	if len(message.Content) != 1 || string(message.Content[0].Input) != `{"id":9007199254740993}` || message.StopReason != "tool_use" {
		t.Fatalf("普通工具回复错误：%s", data)
	}
	if !bytes.Contains(data, []byte(`"stop_sequence":null`)) {
		t.Fatal("停止序列应为空值")
	}
}

// TestSDKRequestRejectsUnsupportedInput 验证 SDK 类型接入后仍拒绝无法转换的内容和无效工具参数。
func TestSDKRequestRejectsUnsupportedInput(t *testing.T) {
	for _, input := range []string{
		`{"model":"demo","max_tokens":10,"messages":[{"role":"assistant","content":[{"type":"tool_use","id":"x","name":"f","input":null}]}]}`,
		`{"model":"demo","max_tokens":10,"messages":[{"role":"assistant","content":[{"type":"tool_use","id":"x","name":"f","input":[]}]}]}`,
		`{"model":"demo","max_tokens":10,"messages":[{"role":"user","content":[{"type":"image","source":{}}]}]}`,
		`{"model":"demo","max_tokens":10,"messages":[{"role":"user","content":"你好"}],"tools":[{"name":"f"}]}`,
		`{"model":"demo","max_tokens":10,"messages":[{"role":"user","content":"你好"}],"tool_choice":{"type":"unknown"}}`,
	} {
		if _, err := MessagesToChat([]byte(input)); err == nil {
			t.Errorf("应拒绝请求：%s", input)
		}
	}
}
