package provider

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/option"
)

// NewOpenAIClient 校验上游地址，并用指定的 API Key 创建 OpenAI SDK 客户端。
// 它统一配置 /v1/ 路径、关闭 SDK 重试，并允许本地 mock 使用 HTTP。
func NewOpenAIClient(baseURL, key string) (openai.Client, error) {
	endpoint, err := url.Parse(baseURL)

	// 检查配置里的上游地址 baseURL。比如你填 http://127.0.0.1:9090/v1，url.Parse 会把它拆成协议 http、主机 127.0.0.1、端口 9090 和路径 /v1，然后代码逐项检查
	if err != nil || endpoint.Hostname() == "" || endpoint.User != nil ||
		endpoint.RawQuery != "" || endpoint.ForceQuery || endpoint.Fragment != "" {
		return openai.Client{}, fmt.Errorf("invalid upstream URL")
	}

	// 支持配置上游地址时带或省略 /v1。
	baseURL = strings.TrimRight(baseURL, "/")
	if !strings.HasSuffix(baseURL, "/v1") {
		baseURL += "/v1"
	}

	opts := []option.RequestOption{
		option.WithBaseURL(baseURL + "/"),
		option.WithAPIKey(key),
		option.WithMaxRetries(0),
	}

	switch {
	case endpoint.Scheme == "https":
		// HTTPS 使用 SDK 的默认连接配置，直接走到下面的 return。

	case endpoint.Scheme == "http" && endpoint.Hostname() == "127.0.0.1":
		// 本机 mock 使用 HTTP，允许 SDK 向它发送测试用的假 Key。
		opts = append(opts, option.WithUnsafeAllowHTTP())

	default:
		// 其他地址必须使用 HTTPS。
		return openai.Client{}, fmt.Errorf("upstream URL must use HTTPS or local HTTP")
	}

	return openai.NewClient(opts...), nil
}
