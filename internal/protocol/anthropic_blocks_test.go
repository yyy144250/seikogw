package protocol

import (
	"encoding/json"
	"testing"

	"github.com/anthropics/anthropic-sdk-go"
)

// TestSDKDecodesToolUse 验证 SDK 能从 Anthropic 内容块里读出一次工具调用。
func TestSDKDecodesToolUse(t *testing.T) {
	// 这里只取请求里的 content 数组，和 blocks() 收到的数据一样。
	raw := []byte(`[
        {
            "type": "tool_use",
            "id": "toolu_123",
            "name": "get_weather",
            "input": {"city": "北京",  "order_id": 9007199254740993}
        }
    ]`)

	var blocks []anthropic.ContentBlockParamUnion
	if err := json.Unmarshal(raw, &blocks); err != nil {
		t.Fatal(err)
	}
	if len(blocks) != 1 || blocks[0].OfToolUse == nil {
		t.Fatalf("期望解码出一个工具调用块，实际得到 %+v", blocks)
	}

	// SDK 把 tool_use 的具体字段放进了 OfToolUse。
	tool := blocks[0].OfToolUse
	if tool.ID != "toolu_123" || tool.Name != "get_weather" {
		t.Fatalf("工具调用信息不符，ID=%q，Name=%q", tool.ID, tool.Name)
	}

	// SDK 的 Input 是 any，先确认这份请求解码出来的是一个对象。
	input, ok := tool.Input.(map[string]any)
	if !ok || input["city"] != "北京" {
		t.Fatalf("工具参数不符，得到 %#v", tool.Input)
	}

	t.Logf("解码后的块类型：%T", blocks[0].OfToolUse)
	t.Logf("工具 ID：%s", tool.ID)
	t.Logf("工具名称：%s", tool.Name)
	t.Logf("工具参数：%#v", input)
}

// TestMessagesToChatPreservesToolArguments 验证网关转换后仍保留大整数参数。
func TestMessagesToChatPreservesToolArguments(t *testing.T) {
    input := []byte(`{
        "model": "demo",
        "max_tokens": 100,
        "messages": [{
            "role": "assistant",
            "content": [{
                "type": "tool_use",
                "id": "toolu_123",
                "name": "get_weather",
                "input": {"city": "北京", "order_id": 9007199254740993}
            }]
        }]
    }`)

    output, err := MessagesToChat(input)
    if err != nil {
        t.Fatal(err)
    }

    // 先拆开 OpenAI 请求的外层 JSON，取出 arguments 字符串。
    var request struct {
        Messages []struct {
            ToolCalls []struct {
                Function struct {
                    Arguments string `json:"arguments"`
                } `json:"function"`
            } `json:"tool_calls"`
        } `json:"messages"`
    }
    if err := json.Unmarshal(output, &request); err != nil {
        t.Fatal(err)
    }
    if len(request.Messages) != 1 || len(request.Messages[0].ToolCalls) != 1 {
        t.Fatalf("预期一条消息包含一次工具调用，实际结果为 %s", output)
    }

    arguments := request.Messages[0].ToolCalls[0].Function.Arguments
    t.Logf("网关发往 OpenAI 的 arguments：%s", arguments)

    // 用 RawMessage 读出订单号的原始文本，避免测试本身把它转成 float64。
    var params struct {
        OrderID json.RawMessage `json:"order_id"`
    }
    if err := json.Unmarshal([]byte(arguments), &params); err != nil {
        t.Fatal(err)
    }
    if string(params.OrderID) != "9007199254740993" {
        t.Fatalf("订单号发生了变化：%s", params.OrderID)
    }
}
