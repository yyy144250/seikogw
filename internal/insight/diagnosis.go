package insight

import (
	"fmt"
	"strings"
)

// Problem is a local view. Only a closed code is persisted. Neither Failure
// nor user-supplied data may be interpolated into the shareable explanation.
type Problem struct {
	Code, Stage, Title, Hint string
	UpstreamStatus           int
}

type finding struct{ stage, title, hint string }

var findings = map[string]finding{
	"dns":                {"连接服务", "找不到服务地址", "检查供应商地址是否拼对，以及当前网络能否解析这个域名。"},
	"timeout":            {"连接服务", "等待服务响应超时", "先看同一线路后面的请求有没有成功。反复超时再检查网络代理。"},
	"tls":                {"连接服务", "无法验证服务的证书", "核对服务地址和代理证书，保留证书校验。"},
	"connection":         {"连接服务", "网关没等到服务回复，连接就出了问题", "先看原对话是否还在继续。如果已经继续，就不用重发。"},
	"refused_connection": {"连接服务", "连接被拒绝", "反复出现时，核对供应商地址和端口，以及本机代理是否在运行。"},
	"reset_connection":   {"连接服务", "收到回复前，连接被重置", "先看原对话是否还在继续。仅凭这次断开无法判断是哪一端造成的。"},
	"early_eof":          {"连接服务", "还没收到完整的回复状态，连接就断开了", "先看原对话是否还在继续。如果已经继续，就不用重发。"},
	"first_timeout":      {"读取回复", "等了太久，仍没收到有效的回复", "检查这条线路的响应时间和代理的超时设置。"},
	"html":               {"读取回复", "收到了网页，没收到模型回复", "检查代理是否拦截了请求，或是否需要在网络登录页登录。"},
	"json_stream":        {"读取回复", "收到了整段数据，客户端需要逐段回复", "检查这条线路是否支持流式回复。"},
	"empty":              {"读取回复", "服务返回了空内容", "先核对后续调用，看看这个问题是否重复出现。"},
	"stream_format":      {"读取回复", "无法识别服务返回的流式内容", "检查供应商的接口类型和流式支持。"},
	"invalid_body":       {"读取回复", "网关无法读取完整的回复", "核对接口类型，再检查代理是否中途断开。"},
	"conversion":         {"转换回复", "网关没能转换这次回复", "检查所选线路是否支持客户端使用的接口。"},
	"stream_error":       {"接收回复", "服务在回复过程中报告了错误", "查看同一线路后面的请求是否仍然失败。"},
	"stream_break":       {"接收回复", "回复没有正常传完", "先回到客户端确认收到了多少内容，避免重复执行已经完成的操作。"},
	"stream_processing":  {"接收回复", "网关没能处理完这次流式回复", "核对这条线路的流式格式和连接状态。"},
	"redirect":           {"服务响应", "请求被重定向，网关没有跟随", "检查供应商的接口地址是否正确。"},
	"upstream":           {"服务响应", "服务返回了错误", "先看同一线路后面的请求是否正常。如果反复失败，再查看供应商健康。"},
	"auth":               {"服务响应", "服务拒绝了当前授权", "检查账号是否需要重新登录，以及是否有权使用这个模型。"},
	"limit":              {"服务响应", "服务限制了请求或额度已用完", "先检查账号额度，避免连续重试。"},
	"unsupported":        {"服务响应", "服务不支持这个接口", "核对供应商支持的接口类型。"},
	"endpoint":           {"准备请求", "网关无法创建转发请求", "检查供应商的接口地址。"},
	"unknown_502":        {"原因待查", "这次请求失败了，现有记录无法确定原因", "先核对后续调用，看看还有没有遇到相同问题。"},
}

// Older recordings used fixed gateway labels. Match exactly, never search
// arbitrary text or expose provider error bodies.
var recordedLabels = map[string]string{
	"上游域名解析失败": "dns", "上游连接或响应超时": "timeout", "上游 TLS 证书不受信任": "tls", "上游连接失败或在响应头之前中断": "connection",
	"上游返回网页，请检查网络代理或登录拦截": "html", "上游响应体为空": "empty", "等待上游首个有效事件超时": "first_timeout",
	"上游返回 JSON，未收到事件流": "json_stream", "上游返回完整 JSON 响应，缺少流式事件": "json_stream",
	"上游缺少 Content-Type，未识别到事件流": "stream_format", "上游响应格式异常，未识别到 Responses 事件流": "stream_format",
	"事件流中断，未收到 response.completed": "stream_break", "上游流返回失败事件": "stream_error",
	"流式请求处理异常，请核对响应格式或连接状态": "stream_processing", "Responses 转换未完成": "conversion",
	"订阅额度或请求速率受限": "limit", "上游授权失效，请重新授权": "auth", "当前授权无权访问": "auth",
}

// FinalHTTP is the last external HTTP response, not the gateway result.
// A truncated trace cannot establish which attempt was last.
func (e *Event) FinalHTTP() int {
	w := e.Wire
	if e.RelayOnly || w == nil || w.Truncated || e.Attempts < 1 || len(w.Attempts) != e.Attempts {
		return 0
	}
	a := w.Attempts[e.Attempts-1]
	if a.Relay || a.Status < 100 || a.Status > 599 {
		return 0
	}
	return a.Status
}

func (e *Event) failureClass(status int) string {
	switch status {
	case 401, 403:
		return "auth"
	case 429:
		return "limit"
	case 405, 501:
		return "unsupported"
	}
	if status >= 500 {
		return "upstream"
	}
	if status >= 300 && status < 400 && e.Status == 502 {
		return "redirect"
	}
	if status >= 300 {
		return ""
	}
	// Prefer a stored, recognized discriminator over wording. An upstream
	// status must always come from a complete trace.
	if code := e.FailureCode; code != "upstream" && code != "redirect" && code != "unsupported" && code != "unknown_502" && findings[code].title != "" {
		return code
	}
	label := e.Failure
	if status >= 200 && strings.HasPrefix(label, "HTTP ") {
		label = strings.TrimPrefix(label, fmt.Sprintf("HTTP %d · ", status))
	}
	if code := recordedLabels[label]; code != "" {
		return code
	}
	if e.Status == 502 {
		return "unknown_502"
	}
	return ""
}

func (e *Event) Explain() *Problem {
	if e.RelayOnly || e.Result() != "failure" || e.GenerationLimited() {
		return nil
	}
	status := e.FinalHTTP()
	code := e.failureClass(status)
	f, ok := findings[code]
	if !ok {
		return nil
	}
	if code == "upstream" {
		f.title = fmt.Sprintf("上游服务返回了 HTTP %d", status)
	}
	return &Problem{Code: code, Stage: f.stage, Title: f.title, Hint: f.hint, UpstreamStatus: status}
}
